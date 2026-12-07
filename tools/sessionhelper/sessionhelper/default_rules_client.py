"""Authenticated control requests and a fail-closed native-launch barrier.

No received text is dispatched as a business turn. Native adapters receive only
verified, pinned context; download is never presented as proof of model obedience.
"""
from __future__ import annotations

import asyncio
import copy
import json
from pathlib import Path
import secrets
import threading
import time

from .default_rules import RulesError, RulesCache, SCHEMA, DENIAL_REASONS, strict_json, validate_offer
from .protocol import envelope

HEADER="X-DW-Default-Rules"
GET="rules_get_v1"
GET_RESULT="rules_get_result_v1"
REPORT="rules_report_v1"
REPORT_RESULT="rules_report_result_v1"
ERRORS=frozenset(("unavailable","integrity_failed","auth_failed","scope_changed","version_unknown","revoked","publish_conflict"))

def boot_identity():
    # Until separately validated, no cache downgrade on other OS boots.
    try:
        value=Path("/proc/sys/kernel/random/boot_id").read_text(encoding="ascii").strip()
        if len(value)==36 and all(c in "0123456789abcdef-" for c in value): return value
    except OSError: pass
    return ""

class RulesClient:
    def __init__(self, cache: RulesCache, project_ref="", *, budget=10.0, boot_id=None):
        self.cache=cache;self.project_ref=project_ref;self.budget=budget
        self.boot_id=boot_identity() if boot_id is None else boot_id
        self.helper_boot=secrets.token_hex(16);self.client_instance=secrets.token_hex(16)
        self.ws=None;self.loop=None;self.source="";self.self_addr="";self.pending={};self.epoch=0
        self.pin=None;self.path="";self.state="fetching";self.reason="";self.using_cache=False
        self.confidence="none";self.generation=0;self.pending_seq="";self.cache_age_sec=0
        self._launch_lock=threading.Lock();self._last_report=0.0
        self._state_lock=threading.RLock();self._denied_reason="";self._transport_error="unavailable"
        self._wire_lock=asyncio.Lock();self._last_send=0.0
        self._startup_event=None;self._startup_revision=0;self._startup_outcome=""

    def bind_loop(self):
        self.loop=asyncio.get_running_loop()
        if self._startup_event is None:self._startup_event=asyncio.Event()

    def _signal_startup(self,outcome):
        self._startup_outcome=outcome;self._startup_revision+=1
        if self._startup_event is not None:self._startup_event.set()

    async def wait_transport(self,after):
        self.bind_loop()
        while self._startup_revision<=after:
            self._startup_event.clear()
            await self._startup_event.wait()
        return self._startup_revision,self._startup_outcome

    def transport_failure(self,code):
        self.disconnect(code);self._signal_startup(code)

    def connect(self,ws,source,self_addr):
        self.bind_loop();self.disconnect();self.epoch+=1;self.ws=ws
        self._last_send=0.0
        self.source=source;self.self_addr=self_addr
        self._signal_startup("online")

    def disconnect(self,code="unavailable"):
        self._transport_error=code
        self.ws=None
        if code in DENIAL_REASONS:self.block(code)
        for _,future,_,_ in self.pending.values():
            if not future.done():future.set_exception(RulesError(code))
        self.pending.clear();self.ws=None

    def block(self,code):
        if code not in DENIAL_REASONS and code!="rate_limited":code="unavailable"
        with self._state_lock:
            self.state="blocked";self.reason=code;self.confidence="none"
            if code in DENIAL_REASONS:self._denied_reason=code
        if code in DENIAL_REASONS:
            try:self.cache.mark_denied(code)
            except RulesError:
                with self._state_lock:self.reason="local_write_failed";self._denied_reason="local_write_failed"

    def receive(self,ws,env,raw=None):
        meta=env.get("meta") if isinstance(env,dict) else None
        kind=meta.get("type","") if isinstance(meta,dict) else ""
        if not isinstance(kind,str) or not kind.startswith("rules_"):return False
        # Consume even unknown, forged or stale replies.
        nonce=meta.get("nonce");entry=self.pending.get(nonce) if isinstance(nonce,str) else None
        if entry is None:return True
        connection,future,epoch,expected=entry
        if connection is not ws or ws is not self.ws or epoch!=self.epoch or future.done():return True
        if env.get("from")!=self.source or env.get("to")!=self.self_addr:
            future.set_exception(RulesError("auth_failed"));return True
        try:
            if raw is not None:
                parsed=strict_json(raw.encode("utf-8") if isinstance(raw,str) else raw,300000)
                meta=parsed.get("meta",{})
            if kind!=expected or type(meta.get("ok")) is not bool:raise RulesError("integrity_failed")
            if not meta["ok"]:
                code=meta.get("code");raise RulesError(code if isinstance(code,str) and code in ERRORS else "integrity_failed")
            result=meta.get("result")
            if not isinstance(result,dict):raise RulesError("integrity_failed")
            future.set_result(result)
        except RulesError as exc:future.set_exception(exc)
        return True

    async def _request(self,kind,payload,timeout):
        ws=self.ws
        if ws is None:raise RulesError(self._denied_reason or self._transport_error)
        headers=getattr(getattr(ws,"response",None),"headers",{}) or {}
        if headers.get(HEADER)!=SCHEMA or not self.source:raise RulesError("adapter_unsupported")
        nonce=secrets.token_hex(16);future=asyncio.get_running_loop().create_future()
        self.pending[nonce]=(ws,future,self.epoch,GET_RESULT if kind==GET else REPORT_RESULT)
        try:
            frame=envelope(self.source,json.dumps(payload,ensure_ascii=False),self.self_addr,{"type":kind,"nonce":nonce,"no_mirror":True})
            async def exchange():
                async with self._wire_lock:
                    wait=1.05-(asyncio.get_running_loop().time()-self._last_send)
                    if wait>0:await asyncio.sleep(wait)
                    if ws is not self.ws:raise RulesError("unavailable")
                    self._last_send=asyncio.get_running_loop().time()
                    await ws.send(json.dumps(frame,ensure_ascii=False));return await future
            return await asyncio.wait_for(exchange(),timeout)
        except (asyncio.TimeoutError,ConnectionError,OSError):raise RulesError("unavailable") from None
        except Exception as exc:
            from websockets.exceptions import ConnectionClosed
            if isinstance(exc,ConnectionClosed):
                code=getattr(getattr(exc,"rcvd",None),"code",None)
                raise RulesError("auth_failed" if code in (1008,4001,4401,4403) else "unavailable") from None
            raise
        finally:self.pending.pop(nonce,None)

    async def acquire(self):
        deadline=asyncio.get_running_loop().time()+self.budget
        epoch=self.epoch;connection=self.ws
        for attempt in range(2):
            try:
                token=await asyncio.to_thread(self.cache.denial_token)
                remaining=deadline-asyncio.get_running_loop().time()
                if remaining<=0:raise RulesError("unavailable")
                value=await self._request(GET,{"project_ref":self.project_ref} if self.project_ref else {},remaining if attempt else remaining/2)
                value,_,_=validate_offer(value)
                if self.epoch!=epoch or self.ws is not connection:
                    raise RulesError(self._denied_reason or "unavailable")
                pin,path=await asyncio.to_thread(self.cache.install,value,boot_id=self.boot_id or "unknown-boot",expected_denial=token)
                if self.epoch!=epoch or self.ws is not connection:
                    raise RulesError(self._denied_reason or "unavailable")
                with self._state_lock:self._denied_reason=""
                return pin,path,False,0
            except RulesError as exc:
                if self.epoch!=epoch:exc=RulesError("auth_failed")
                if exc.code!="unavailable":
                    self.block(exc.code)
                    raise exc
                if attempt==0 and self.ws is not None:
                    # Respect the Hub's per-connection control admission budget.
                    await asyncio.sleep(min(1.05,max(0,deadline-asyncio.get_running_loop().time())))
                    continue
                if self._denied_reason:raise RulesError(self._denied_reason)
                pin,path,age=await asyncio.to_thread(self.cache.load,offline=True,boot_id=self.boot_id,include_age=True)
                return pin,path,True,age

    def acquire_sync(self):
        try:asyncio.get_running_loop()
        except RuntimeError:pass
        else:raise RulesError("adapter_unsupported") # never deadlock the receive loop
        with self._launch_lock:
            if self.loop is None or not self.loop.is_running() or self._startup_revision==0:raise RulesError("unavailable")
            future=asyncio.run_coroutine_threadsafe(self.acquire(),self.loop)
            try:
                pin,path,cached,age=future.result(timeout=self.budget+3)
                self.cache.verify_pin(pin,path)
            except Exception as exc:
                future.cancel();reason=exc.code if isinstance(exc,RulesError) else "unavailable"
                self.block(reason);raise RulesError(reason) from None
            with self._state_lock:
                self.pin=copy.deepcopy(pin);self.path=path;self.using_cache=cached
                self.state="verified";self.confidence="none";self.reason=""
                self.cache_age_sec=age # pinned startup age, not time spent in a running CLI
            return self.cache.verify_pin(pin,path)

    def configured(self):
        with self._state_lock:
            if self._denied_reason:raise RulesError(self._denied_reason)
            self.generation+=1;self.state="configured";self.confidence="adapter_configured";self.pending_seq=""

    def check_active(self):
        with self._state_lock:
            if self.state=="blocked" or self._denied_reason:raise RulesError(self._denied_reason or self.reason or "awaiting_rules")
            pin=copy.deepcopy(self.pin);path=self.path
        if pin is None:raise RulesError("awaiting_rules")
        try:return self.cache.verify_pin(pin,path)
        except RulesError as exc:
            self.block(exc.code);raise

    def report(self):
        with self._state_lock:return self._report_locked()

    def _report_locked(self):
        out=dict(client_instance=self.client_instance,helper_boot=self.helper_boot,cli_FAKE000000=str(max(1,self.generation)),
                 state=self.state,confidence=self.confidence,using_cache=self.using_cache,cache_age_sec=self.cache_age_sec)
        if self.reason:out["reason"]=self.reason
        if self.project_ref:out["project_ref"]=self.project_ref
        if self.state=="blocked":
            out.update(using_cache=False,cache_age_sec=0,confidence="none")
        elif self.pin:
            p=self.pin;out.update(version=p["manifest"]["version"],manifest_hash=p["manifest"]["manifest_sha256"],activation_seq=p["activation_seq"],cache_scope=p["cache_scope"])
            if p.get("overlay"):
                o=p["overlay"];out["overlay"]=dict(scope=o["scope"],version=o["manifest"]["version"],manifest_hash=o["manifest"]["manifest_sha256"],activation_seq=o["activation_seq"])
        if self.pending_seq:out["pending_seq"]=self.pending_seq
        return out

    async def poll_once(self):
        await self._request(REPORT,self.report(),4)
        # Control-only availability check. Never install or hot-reload it.
        with self._state_lock:current=copy.deepcopy(self.pin)
        if current:
            await asyncio.sleep(1.05)
            newest=await self._request(GET,{"project_ref":self.project_ref} if self.project_ref else {},4)
            newest,_,_=validate_offer(newest)
            with self._state_lock:
                if self.pin==current and (newest["activation_seq"]!=current["activation_seq"] or newest.get("overlay",{}).get("activation_seq")!=current.get("overlay",{}).get("activation_seq")):
                    if newest["activation_seq"]!=self.pending_seq:print("[default-rules] update available; next controlled CLI startup",flush=True)
                    self.pending_seq=newest["activation_seq"]
                    if self.confidence!="none":self.state="update_pending"

    async def monitor(self):
        while True:
            await asyncio.sleep(1)
            if self.ws is None or time.monotonic()-self._last_report<60:continue
            self._last_report=time.monotonic()
            try:await self.poll_once()
            except RulesError as exc:
                # Never hot-replace native context or alter business ACKs.
                if exc.code!="unavailable":self.block(exc.code)
