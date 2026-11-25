"""Optional, current-connection API result receipts. Query never submits a body."""
import asyncio
import hmac
import json
import re
import secrets
import time
import unicodedata
from .asyncio_compat import timeout as asyncio_timeout
from .protocol import envelope
from .send_dingwei import valid_external_message_id as valid_message_id

_HEX32 = re.compile(r'[0-9a-f]{32}')
_HEX64 = re.compile(r'[0-9a-f]{64}')
_REASON = re.compile(r'[a-z_]{1,64}')




class ExternalSendBroker:
    CAPABILITY_WAIT = 2.0
    def __init__(self, owner):
        self.owner = owner
        self.connection = None
        self.cap_nonce = ''
        self.sender_id = ''
        self.generation = 0
        self.pending = {}
        self.prepared_at = 0.0
        self.capability_event = None

    def prepare(self, ws, cap_nonce):
        if self.connection is not None:
            self.abort(self.connection)
        self.connection, self.cap_nonce = ws, cap_nonce
        self.sender_id = ''
        self.generation += 1
        self.prepared_at = time.monotonic()
        self.capability_event = asyncio.Event()
        return {'external_send_receipt_v1': True, 'external_send_cap_nonce': cap_nonce}

    def ready(self, ws):
        return self.connection is ws and self.owner.connection is ws and bool(self.sender_id)

    async def wait_capability(self,ws):
        if self.ready(ws):return True
        if self.connection is not ws or self.owner.connection is not ws:return False
        event=self.capability_event
        remaining=max(0,self.CAPABILITY_WAIT-(time.monotonic()-self.prepared_at))
        if event is not None and remaining:
            try:
                async with asyncio_timeout(remaining):await event.wait()
            except asyncio.TimeoutError:pass
        return self.ready(ws)

    def receive(self, ws, env):
        meta = env.get('meta') or {}
        if not isinstance(meta, dict):
            return False
        kind = meta.get('type')
        if kind == 'outbound_capabilities':
            sender = meta.get('external_sender_agent_id')
            if (self.connection is ws and self.owner.connection is ws
                    and self.owner.valid_hub_address(env)
                    and (not self.owner.authenticated_key_id or env['from'].split('#')[1]==self.owner.authenticated_key_id)
                    and meta.get('external_send_cap_nonce') == self.cap_nonce
                    and type(meta.get('version')) is int and meta['version'] == 1
                    and meta.get('external_send_receipt_v1') is True
                    and isinstance(sender, str) and 0 < len(sender) <= 256
                    and not any(c.isspace() or unicodedata.category(c) == 'Cc' for c in sender)):
                if self.sender_id and self.sender_id != sender:return False
                self.sender_id = sender
                self.capability_event.set()
                self.owner.authenticated_key_id = env['from'].split('#')[1]
            return False  # The existing Agent capability consumer must still run.
        if not isinstance(kind, str) or not kind.startswith('external_send_'):
            return False
        # Even malformed or late control frames must not reach inbox/the model.
        if kind not in ('external_send_receipt_v1', 'external_send_status_result_v1'):
            return True
        nonce = meta.get('nonce')
        pending = self.pending.get(nonce) if isinstance(nonce, str) else None
        if pending is None:
            return True
        connection, generation, source, digest, expected_kind, future = pending
        if (connection is not ws or not self.ready(ws) or generation != self.generation
                or future.done() or kind != expected_kind or not self.owner.valid_hub_address(env)
                or env['from'].split('#')[1] != self.owner.authenticated_key_id
                or type(meta.get('version')) is not int or meta['version'] != 1
                or meta.get('source_message_id') != source
                or not isinstance(meta.get('request_digest'), str)
                or _HEX64.fullmatch(meta['request_digest']) is None
                or not hmac.compare_digest(meta['request_digest'], digest)
                or type(meta.get('durable')) is not bool):
            return True
        state = meta.get('state')
        if state not in ('preparing', 'queued', 'sending', 'external_sent', 'rejected', 'unknown'):
            return True
        if state == 'external_sent' and (meta['durable'] is not True or not valid_message_id(meta.get('external_message_id'))):
            return True
        reason = meta.get('reason', '')
        if not isinstance(reason, str) or (reason and _REASON.fullmatch(reason) is None):
            reason = 'external_result_unknown'
        future.set_result({'state': state, 'durable': meta['durable'],
                           'external_message_id': meta.get('external_message_id', '') if state == 'external_sent' else '',
                           'reason': reason})
        return True

    async def request(self, ws, source, digest, from_address, *, to=None, body='', meta=None, timeout=3):
        if (not self.ready(ws) or not isinstance(source, str) or _HEX32.fullmatch(source) is None
                or not isinstance(digest, str) or _HEX64.fullmatch(digest) is None
                or not 0 < timeout <= 5 or len(self.pending) >= 32):
            raise RuntimeError('external_result_unavailable')
        nonce = secrets.token_hex(16)
        query = to is None
        if query and any(p[2] == source and p[4] == 'external_send_status_result_v1'
                         for p in self.pending.values()):
            raise RuntimeError('external_result_capacity')
        if query:
            frame = envelope('workpulse#' + self.owner.authenticated_key_id, '', from_address,
                             {'type': 'external_send_status_query_v1', 'version': 1,
                              'source_message_id': source, 'request_digest': digest,
                              'nonce': nonce, 'no_mirror': True})
        else:
            metadata = dict(meta or {})
            metadata.update({'external_send_receipt_v1': True, 'external_send_nonce': nonce,
                             'external_request_digest': digest})
            frame = envelope(to, body, from_address, metadata)
            frame['id'] = source
        future = asyncio.get_running_loop().create_future()
        pending = (ws, self.generation, source, digest,
                   'external_send_status_result_v1' if query else 'external_send_receipt_v1', future)
        self.pending[nonce] = pending  # Register before send: a receipt may arrive inline.
        try:
            async with asyncio_timeout(timeout):
                if not self.ready(ws) or pending[1] != self.generation:
                    raise RuntimeError('external_result_unavailable')
                await ws.send(json.dumps(frame, ensure_ascii=False, allow_nan=False))
                return await future
        finally:
            if self.pending.get(nonce) is pending:
                self.pending.pop(nonce, None)
            if not future.done():
                future.cancel()
            elif not future.cancelled():
                future.exception()

    def abort(self, ws):
        if self.connection is ws:
            if self.capability_event is not None:self.capability_event.set()
            self.connection, self.cap_nonce, self.sender_id = None, '', ''
            self.generation += 1
        for pending in list(self.pending.values()):
            if pending[0] is ws and not pending[-1].done():
                pending[-1].set_exception(RuntimeError('external_result_unknown'))
