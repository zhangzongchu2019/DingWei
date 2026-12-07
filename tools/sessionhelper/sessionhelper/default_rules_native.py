"""Per-context additions, preserving native private instruction discovery.

Only the explicitly tested entry points are enabled. Resume, tmux, Gemini and
unknown wrappers remain unsupported until their exact loader behavior is proved.
"""
from __future__ import annotations
import subprocess
import threading

from .default_rules import RulesError

CLAUDE_VERSION="2.1.215 (Claude Code)"
CODEX_VERSION="codex-cli 0.172.0"
ARGV_LIMIT=65536

def native_version(binary, expected):
    try:
        result=subprocess.run([binary,"--version"],stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,
                              timeout=5,check=False,text=True)
        if result.returncode!=0 or result.stdout.strip()!=expected:raise RulesError("adapter_unsupported")
    except (OSError,subprocess.SubprocessError,UnicodeError):raise RulesError("adapter_unsupported") from None

def claude_argv(original,defaults):
    """Combine append values without editing CLAUDE.md or changing other argv."""
    argv=list(original);out=[];private=[];i=0
    while i<len(argv):
        item=argv[i];name,sep,value=item.partition("=")
        if name in ("--resume","--continue","-r","-c","--fork-session"):
            raise RulesError("adapter_unsupported")
        if name in ("--append-system-prompt","--append-system-prompt-file"):
            if not sep:
                i+=1
                if i>=len(argv):raise RulesError("adapter_unsupported")
                value=argv[i]
            if private:raise RulesError("adapter_unsupported")
            if name.endswith("-file"):
                # Local-only input; never enters the rule manifest or reports.
                try:
                    with open(value,"rb") as f:raw=f.read(ARGV_LIMIT+1)
                    if len(raw)>ARGV_LIMIT:raise RulesError("adapter_unsupported")
                    value=raw.decode("utf-8")
                except (OSError,UnicodeError):raise RulesError("adapter_unsupported") from None
            private.append(value)
        else:out.append(item)
        i+=1
    combined=defaults+("\n\n席位原有追加指令（保留）：\n"+private[0] if private else "")
    if len(combined.encode("utf-8"))>ARGV_LIMIT:raise RulesError("adapter_unsupported")
    return out+["--append-system-prompt",combined]

class NativeRulesGuard:
    def __init__(self,client,cfg):self.client=client;self.cfg=cfg;self._lock=threading.RLock();self._known_threads={}

    def blocked(self):
        if hasattr(self.client,"block"):self.client.block("adapter_unsupported")
        else:self.client.state="blocked";self.client.reason="adapter_unsupported";self.client.confidence="none"
        raise RulesError("adapter_unsupported")

    def attach(self,driver,which):
        if which not in ("claude","codex"):self.blocked()
        driver.before_business_input=self.check_active
        if which=="claude":
            original=tuple(driver._cmd)
            def before():
                with self._lock:
                    native_version(original[0],CLAUDE_VERSION)
                    text=self.client.acquire_sync()
                    driver._cmd=claude_argv(original,text)
            driver.before_native_start=before
            driver.after_native_start=self.client.configured
        elif which=="codex":
            from .codexDriver import _CODEX_BIN
            def before():
                with self._lock:
                    if getattr(driver,"lane_id","") or getattr(driver,"_required_bound_thread_id","") and self.client.pin is None:self.blocked()
                    native_version(_CODEX_BIN,CODEX_VERSION)
                    if getattr(driver,"_thread_id",""):
                        # This hook is called for an actual native transport
                        # start, not a healthy transport's ongoing input.
                        self.blocked()
                    if getattr(driver,"_endpoint_mode","")=="private":
                        # Check for persisted context before ensure() can start
                        # a daemon. A previous helper's binding has no load proof.
                        from .private_endpoint import Spec,root_fd,exists
                        state,seat,home=driver._endpoint_options
                        if not state or not seat or not home:self.blocked()
                        spec=Spec(state,seat,home,driver._workdir,_CODEX_BIN,driver._daemon_expected_exe)
                        if spec.root.is_symlink():self.blocked()
                        if spec.root.exists():
                            with root_fd(spec) as fd:
                                if exists(fd,'binding.json'):self.blocked()
                    self.client.acquire_sync();driver._rules_prepared=True
            def check_thread():
                with self._lock:
                    known=self._known_threads.get(getattr(driver,"_thread_id",""))
                    if known is None:self.blocked()
                    if getattr(self.client,"state","")=="blocked":raise RulesError(self.client.reason or "adapter_unsupported")
                    if known!=(self.client.pin,self.client.path):self.blocked()
                    self.client.cache.verify_pin(*known)
            def context(params):
                with self._lock:
                    if getattr(driver,"_required_bound_thread_id",""):self.blocked()
                    if not getattr(driver,"_rules_prepared",False):self.client.acquire_sync()
                    driver._rules_prepared=False
                    defaults=self.client.cache.verify_pin(self.client.pin,self.client.path)
                    config=driver._request("config/read",{"cwd":driver._workdir,"includeLayers":True})
                    config=config.get("config") if isinstance(config,dict) else None
                    if not isinstance(config,dict):self.blocked()
                    original=config.get("developer_instructions")
                    if original is not None and not isinstance(original,str):self.blocked()
                    provided=params.get("developerInstructions","")
                    if not isinstance(provided,str):self.blocked()
                    params["developerInstructions"]=defaults+("\n\n原有效 developer 指令（保留）：\n"+original if original else "")+("\n\n既有运行上下文（保留）：\n"+provided if provided else "")
                    if len(params["developerInstructions"].encode("utf-8"))>262144:self.blocked()
            driver.before_native_start=before;driver.default_rules_context=context
            def confirmed():
                with self._lock:
                    self._known_threads[driver._thread_id]=(self.client.pin,self.client.path)
                    while len(self._known_threads)>64:self._known_threads.pop(next(iter(self._known_threads)))
                    self.client.configured()
            driver.default_rules_context_confirmed=confirmed
            driver.default_rules_thread_check=check_thread
        else:self.blocked()

    def check_active(self):
        if hasattr(self.client,"check_active"):return self.client.check_active()
        return self.client.cache.verify_pin(self.client.pin,self.client.path)

    def attach_adapter(self,adapter):
        if getattr(self.cfg,"sub_agents_v1",False):self.blocked()
        if self.cfg.mode=="driver":
            self.attach(adapter.driver,adapter._which)
            original=adapter._build_driver
            def build(which):
                driver=original(which);self.attach(driver,which);return driver
            adapter._build_driver=build
        elif self.cfg.mode=="cli":
            adapter.before_business_input=self.check_active
            original=tuple(adapter.command)
            def before():
                with self._lock:
                    if adapter.launch_mode=="tmux" or self.cfg.cli_FFFK!="claude":self.blocked()
                    native_version(original[0],CLAUDE_VERSION)
                    adapter.command=claude_argv(original,self.client.acquire_sync())
            adapter.before_native_start=before
            adapter.after_native_start=self.client.configured
        else:self.blocked()
