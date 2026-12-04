"""One leased writer for the durable, ordinary-send responsibility journal."""
import asyncio
import fcntl
import json
import os
import re
import sqlite3
import time
import uuid

from .outbound_queue import OutboundQueue, QueueRejected, QueueCommitUnknown
from .outbound_receipt import OutboundRejected, OutboundReceiptError
from .protocol import envelope
from .external_target_fast import resolve_external_target, bypass_external_classifier


class OutboundRecovery:
    CAPABILITY_WAIT = 10.0
    def __init__(self, path, broker, source_address, refresh=None, *, retention=None, require_writer=False):
        self._require_writer=require_writer
        self.queue = OutboundQueue(path, **({'retention':retention} if retention is not None else {}))
        self.broker, self.source_address = broker, source_address
        self.refresh=refresh
        self._last_catalog_refresh=time.monotonic()
        self._needs_catalog_refresh=False
        self.owner = uuid.uuid4().hex
        self._catalog_generation = None
        self._cap_ws=None
        self._cap_wait_started=0.0
        self._unsupported_ws=None
        self._last_storage_error = 0.0
        self.storage_error = False
        self._writer_fd = None
        self._writer_generation = 0

    def handler(self):
        async def send(to, body, meta=None):
            # An old IPC caller with no durable caller ID cannot receive the
            # stronger guarantee. Never silently give it a new retry identity.
            return {'phase':'rejected','accepted_by':'none','outcome':'definitive_failure',
                    'reason':'request_id_required','retryable':False}
        async def submit(to, body, meta, request_id):
            try:
                old=await asyncio.to_thread(self.queue.has_request,request_id)
                resolver=getattr(self.broker,'resolver',None)
                cap=self.broker.recovery
                targets=cap.get('targets',[]) if cap and cap.get('targets_available',True) else []
                negotiated=resolver is not None and resolver.negotiated
                # A negotiated Agent miss never downgrades to legacy lookup or external_send.
                agent_input=negotiated and isinstance(to,str) and '#' not in to
                display_input=isinstance(to,str) and ' ' in to and '#' not in to
                legacy_agent=not negotiated and bypass_external_classifier(to,targets)
                if not old and not agent_input and not display_input and not legacy_agent:
                    if self.queue.external_target(to):
                        return await self.send_external(to,body,meta,request_id)
                accept_new=not (self.broker.connection is not None and self._unsupported_ws is self.broker.connection and not cap)
                if not old and negotiated:
                    binding,sender=await resolver.resolve(to)
                    if not self.broker.recovery or self.broker.recovery['sender_id']!=sender:
                        raise QueueRejected('sender_identity_changed',True)
                    cap=self.broker.recovery
                    accept_new=not (self.broker.connection is not None and self._unsupported_ws is self.broker.connection and not cap)
                    return await asyncio.to_thread(self.queue.submit,request_id,to,body,meta,actor_id=cap['sender_id'],resolved_binding=binding,accept_new=accept_new)
                try:
                    return await asyncio.to_thread(self.queue.submit,request_id,to,body,meta,actor_id=cap['sender_id'] if cap else None,accept_new=accept_new)
                except QueueRejected as error:
                    if old or error.reason not in ('target_identity_unavailable','invalid_target') or not isinstance(to,str) or '#' in to or to.startswith('@') or re.fullmatch(r'[A-Za-z0-9_][A-Za-z0-9_-]{0,127}\.[A-Za-z0-9_][A-Za-z0-9_-]{0,127}',to):
                        raise
                    # Retain the r691b helper-only path on old, unnegotiated Hubs.
                    binding=resolve_external_target(to,targets)
                    if self.broker.recovery is not cap:
                        raise QueueRejected('target_identity_unavailable',True)
                    return await asyncio.to_thread(self.queue.submit,request_id,to,body,meta,actor_id=cap['sender_id'] if cap else None,accept_new=accept_new,resolved_binding=binding)
            except (QueueCommitUnknown,sqlite3.Error,OSError):
                return {'phase':'unknown','accepted_by':'unknown','outcome':'unknown','reason':'local_queue_unavailable','request_id':request_id,'status_ref':request_id,'retryable':False}
            except QueueRejected as exc:
                candidates=getattr(exc,'candidates',None)
                total=getattr(exc,'candidate_total',len(candidates) if candidates is not None else 0)
                return {'phase':'rejected','accepted_by':'none','outcome':'definitive_failure',
                        'reason':exc.reason,'retryable':exc.retryable,'request_id':request_id,
                        **({'candidates':candidates,'candidate_total':total,'candidates_truncated':total>len(candidates)} if candidates is not None else {})}
        async def status(request_id):
            if not isinstance(request_id,str) or not 0<len(request_id)<=128:
                return {'phase':'rejected','accepted_by':'none','outcome':'definitive_failure','reason':'invalid_request_id','retryable':False}
            try:
                cap=self.broker.recovery
                external=getattr(self.broker,'external',None)
                if external is not None and external.ready(self.broker.connection):
                    fence=await asyncio.to_thread(self.queue.external_fence,request_id,self.external_source())
                    if fence is not None:return await self.query_external(request_id,fence)
                result=await asyncio.to_thread(self.queue.status,request_id,actor_id=cap['sender_id'] if cap else None,sender_address=self.external_source())
                delivery_id=result.get('delivery_id')
                query=getattr(self.broker,'query_status',None)
                # P2d: an explicit request-id status may enrich an already
                # journalled internal delivery. The original local outcome is
                # authoritative for acceptance and is never replaced by RPC.
                if (isinstance(delivery_id,str) and re.fullmatch(r'dw-dlv_[0-9a-f]{32}',delivery_id)
                        and self.broker.connection is not None and callable(query)):
                    try:
                        remote=await query(self.broker.connection,delivery_id)
                    except Exception:
                        remote=None
                    if isinstance(remote,dict):
                        from .outbound_receipt import checked_delivery_status, checked_receiver_backlog
                        projection=checked_delivery_status(remote,delivery_id)
                        if projection is not None:result.update(projection)
                        backlog=checked_receiver_backlog(remote.get('receiver_backlog'))
                        if backlog is not None:
                            result['receiver_backlog']=backlog
                            if remote.get('receiver_backlog_level') in ('normal','notice','alert','unknown'):
                                result['receiver_backlog_level']=remote['receiver_backlog_level']
                return result
            except (QueueCommitUnknown,QueueRejected,sqlite3.Error,OSError):
                return {'phase':'unknown','accepted_by':'unknown','outcome':'unknown','request_id':request_id,'status_ref':request_id,'reason':'local_queue_unavailable','retryable':False}
        # Original local acceptance remains immediate. Explicit durable status
        # may do only the bounded, already-connected Hub query above; denial or
        # transport failure cannot undo acceptance or replay the body.
        send.submit_request, send.status = submit, status
        return send

    def external_source(self):
        source=self.source_address().split('#')
        if len(source)!=2 or not all(source):return None
        # Enrolled clients deliberately configure SH_KEY_ID=enrolled. Only a
        # nonce/current-WS validated Hub capability supplies their real owner.
        key=getattr(self.broker,'authenticated_key_id','')
        if not key and source[1]!='enrolled':key=source[1]
        return source[0]+'#'+key if key else None

    def _external_generation_valid(self,generation):
        return generation==(self._writer_generation,self._writer_fd) and (not self._require_writer or self._writer_fd is not None)

    async def send_external(self, to, body, meta, request_id):
        generation=(self._writer_generation,self._writer_fd)
        if not self._external_generation_valid(generation):raise QueueRejected('external_transport_unavailable',True)
        ws=self.broker.connection
        external=getattr(self.broker,'external',None)
        if self._require_writer and external is not None:
            await external.wait_capability(ws)
            if not self._external_generation_valid(generation) or self.broker.connection is not ws:
                raise QueueRejected('external_transport_unavailable',True)
        source=self.external_source()
        if source is None:raise QueueRejected('external_transport_unavailable',True)
        outcome,fresh=await asyncio.to_thread(self.queue.reserve_external,request_id,to,body,meta,source,connected=ws is not None)
        external=getattr(self.broker,'external',None)
        if not self._external_generation_valid(generation):return outcome
        if external is not None and external.ready(ws):
            if not fresh:
                fence=await asyncio.to_thread(self.queue.external_fence,request_id,source)
                return await self.query_external(request_id,fence)
            sender=external.sender_id
            outcome=await asyncio.to_thread(self.queue.record_external_result,request_id,source,sender)
            fence=await asyncio.to_thread(self.queue.external_fence,request_id,source)
            if not self._external_generation_valid(generation) or ws is not self.broker.connection or source!=self.external_source() or sender!=external.sender_id:return outcome
            try:
                result=await external.request(ws,fence['source_id'],fence['digest'],source,to=to,body=body,meta=dict(meta or {}))
                if not self._external_generation_valid(generation) or ws is not self.broker.connection or sender!=external.sender_id or source!=self.external_source():return outcome
                return await asyncio.to_thread(self.queue.record_external_result,request_id,source,sender,result)
            except Exception:
                return outcome  # A failed confirmation cannot license another body.
        if not fresh:return outcome
        # The durable fence precedes any write. It is intentionally never
        # claimed by run()/step(), including after cancellation or a restart.
        if not self._external_generation_valid(generation) or self.broker.connection is not ws or self.external_source()!=source:
            return outcome
        metadata=dict(meta)
        if external is not None and external.connection is ws:
            # A late capability response must not reopen a legacy send on a
            # B-capable Hub. Old Hubs ignore this false transport marker.
            metadata['external_send_receipt_v1']=False
        frame=envelope(to,body,source,metadata)
        frame['id']=outcome['source_message_id']
        try:
            await asyncio.wait_for(ws.send(json.dumps(frame,ensure_ascii=False)),5)
        except Exception:
            pass  # A failed WS write may already have committed. Never replay.
        return outcome

    async def query_external(self,request_id,fence):
        generation=(self._writer_generation,self._writer_fd)
        ws=self.broker.connection
        source=self.external_source()
        external=getattr(self.broker,'external',None)
        if not self._external_generation_valid(generation) or fence is None or external is None or not external.ready(ws):
            return await asyncio.to_thread(self.queue.status,request_id,sender_address=source)
        sender=external.sender_id
        cached=await asyncio.to_thread(self.queue.read_external_result,request_id,source,sender)
        outcome=cached or self.queue.external_outcome(fence)
        if outcome.get('phase') in ('external_sent','rejected'):return outcome
        try:
            if not self._external_generation_valid(generation):return outcome
            result=await external.request(ws,fence['source_id'],fence['digest'],source,timeout=2)
            if not self._external_generation_valid(generation) or ws is not self.broker.connection or sender!=external.sender_id or source!=self.external_source():return outcome
            # A query rejection is not evidence that the old business send failed.
            # An old, unbound fence may be bound only by a durable matching Hub fact.
            if result.get('state')=='rejected':return outcome
            if cached is None and result.get('durable') is not True:
                if result.get('reason') in ('external_result_expired','external_result_unavailable'):outcome['reason']=result['reason']
                return outcome
            return await asyncio.to_thread(self.queue.record_external_result,request_id,source,sender,result)
        except Exception:
            return outcome

    async def run(self):
        # The process lock complements per-row leases: no second helper can
        # operate this outbox concurrently, even for different pending rows.
        # r64a REWORK-3: each run owns one generation. release_writer_lock
        # revokes the current generation before closing the fd, so a writer
        # that survives the supervisor's bounded cancels is fenced before any
        # replacement can acquire the flock. Old generations stay revoked.
        self._writer_generation += 1
        generation = self._writer_generation
        fd=os.open(self.queue.path+'.writer',os.O_CREAT|os.O_RDWR|os.O_NOFOLLOW,0o600)
        self._writer_fd=fd
        try:
            try: fcntl.flock(fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
            except BlockingIOError: raise RuntimeError('outbound writer already active') from None
            while True:
                if self._writer_generation != generation:
                    return
                try:
                    await self.step()
                except (sqlite3.Error,OSError):
                    now=time.monotonic()
                    self.storage_error=True
                    self._last_storage_error=now
                    await asyncio.sleep(1)
                if self._writer_generation != generation:
                    return
                await asyncio.sleep(0.2)
        finally:
            # r64a REWORK-4 RR4-1: fd integers are naturally reused after a
            # release/re-run on the same instance (old and new both 6). Guard on
            # the generation this run acquired, not the fd integer alone, so an
            # old in-flight finally cannot release a newer generation's lock.
            if self._writer_generation == generation and self._writer_fd == fd:
                self.release_writer_lock()

    def release_writer_lock(self):
        # r64a REWORK-2: idempotent exit-path release. The supervisor's bounded
        # re-cancel normally ends run() and releases here; run_forever also calls
        # this so the flock is freed even if a loop survives the bounded cancels.
        # Single-threaded check-and-null avoids a double close of a reused fd.
        # r64a REWORK-3: revoke before release. Bump the generation first so a
        # still-live old writer is fenced before the flock becomes acquirable;
        # the close then frees the lock for the replacement.
        self._writer_generation += 1
        fd=self._writer_fd
        if fd is not None:
            self._writer_fd=None
            os.close(fd)

    async def step(self):
        # r64a REWORK-3: fence checkpoints. Capture the generation at entry;
        # run()'s loop check covers a release before entry (no await separates
        # the two). Any release (generation bump) between awaits aborts before
        # the next claim, send or metadata write.
        generation = self._writer_generation
        broker=self.broker
        ws,cap=broker.connection,broker.recovery
        await asyncio.to_thread(self.queue.expire)
        if self._writer_generation != generation:
            return
        if ws is None:
            self._cap_ws=None;self._unsupported_ws=None
            return
        if self._cap_ws is not ws:
            self._cap_ws=ws;self._cap_wait_started=time.monotonic();self._unsupported_ws=None
        if not broker.negotiated:
            if time.monotonic()-self._cap_wait_started >= self.CAPABILITY_WAIT:
                self._unsupported_ws=ws
                await asyncio.to_thread(self.queue.unsupported_peer)
            return
        if not cap:
            self._unsupported_ws=ws
            await asyncio.to_thread(self.queue.unsupported_peer)
            return  # Old Hub: no body write and an explicit local result.
        self._unsupported_ws=None
        if self.refresh is not None and (self._needs_catalog_refresh or time.monotonic()-self._last_catalog_refresh>=60):
            if self._writer_generation != generation:
                return
            self._needs_catalog_refresh=False
            self._last_catalog_refresh=time.monotonic()
            try:
                if broker.connection is ws:
                    await asyncio.wait_for(ws.send(json.dumps(self.refresh(),ensure_ascii=False)),5)
            except Exception:
                return  # Metadata-only failure cannot turn into a body send.
        if self._writer_generation != generation:
            return
        if self._catalog_generation is not cap:
            await asyncio.to_thread(self.queue.update_peer,cap['sender_id'],cap['targets'] if cap.get('targets_available',True) else None)
            self._catalog_generation=cap
        if self._writer_generation != generation:
            return
        row=await asyncio.to_thread(self.queue.claim,self.owner,cap['sender_id'])
        if not row:return
        phase,reason,delivery='unknown','outbound_confirmation_unavailable',''
        error_type=''
        try:
            if self._writer_generation != generation:
                # The claim is released as durable unknown by the finally below;
                # no body write happens under a revoked generation.
                return
            meta=json.loads(row['meta']);meta.setdefault('type','agent_route')
            result=await broker.send(ws,row['target']+'#enrolled',row['body'],self.source_address(),meta,
                                     source_id=row['source_id'],recovery=row,timeout=10)
            phase,reason,delivery='hub_durable_queued','',result['delivery_id']
        except OutboundRejected as exc:
            if row['attempts'] > 1:
                # Current permission/protocol refusal is not proof that a prior
                # write with a lost receipt never committed. Keep the original
                # identity and body; only a later authorized same-ID receipt can
                # resolve that uncertainty. Never invite a new-ID business retry.
                phase,reason='unknown','outbound_rejected_after_uncertainty'
            else:
                phase,reason='rejected',getattr(exc,'reason','outbound_rejected')
        except OutboundReceiptError as exc:
            reason=getattr(exc,'reason','outbound_confirmation_unavailable')
            error_type=getattr(exc,'error_type','')
            # Same source ID is recovered on a negotiated generation only.
        except asyncio.CancelledError:
            # Keep the same durable unknown intent; cancellation is not rejection.
            raise
        finally:
            # Cancellation can race a committed Hub receipt. Unknown is honest;
            # the next writer recovers its existing receipt with the same ID.
            await asyncio.to_thread(self.queue.finish,row['request_id'],self.owner,
                                    phase=phase,reason=reason,delivery_id=delivery,error_type=error_type)
