#!/usr/bin/env python3
"""Independent reversible removals in a disposable checkout; no deployment."""
import json,os,subprocess,sys,tempfile
from pathlib import Path
root=Path(__file__).resolve().parents[1]
out=Path(sys.argv[1]).resolve();out.mkdir(parents=True,exist_ok=True)
source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
wt=Path(tempfile.mkdtemp(prefix='is-cuts-'))/'work'
subprocess.run(['git','worktree','add','--detach',str(wt),source],cwd=root,check=True,stdout=subprocess.DEVNULL)
python=[sys.executable,'-B','-m','unittest']
mutations=[
 ('idle-fast','tools/sessionhelper/sessionhelper/injection_safety.py','            if not self.view_active:', '            if False:',python+['test_inject_safety.InputSafetyTest.test_three_state_latency_and_authenticated_activity','-v'],'IS_IDLE_NO_GRANT_ROUNDTRIP'),
 ('draft-fast-bypass','tools/sessionhelper/sessionhelper/injection_safety.py','            if not self.view_active:', '            if True:',python+['test_inject_safety.InputSafetyTest.test_three_state_latency_and_authenticated_activity','-v'],'IS_DRAFT_REQUIRES_PREPARED'),
 ('tmux-budget','tools/sessionhelper/sessionhelper/cli.py','deadline = time.monotonic() + 0.18','deadline = time.monotonic() + 2.0',python+['test_inject_safety.InputSafetyTest.test_tmux_probe_timeout_unknown_with_total_budget','-v'],'IS_TMUX_CONFIGURED_BUDGET'),
 ('lease-age','view-service/renderer-canary-sse.html','-(performance.now()-began)','',['node','view-service/renderer-inject-safety-regression.js'],'IS_UI_LATE_REGISTRATION_NOT_READY'),
 ('readiness','view-service/renderer-canary-sse.html','      humanInput.readOnly=blocked;','      humanInput.readOnly=false;',['node','view-service/renderer-inject-safety-regression.js'],'IS_UI_STARTUP_NOT_READY'),
 ('modal','tools/sessionhelper/sessionhelper/injection_safety.py',"    text = plain(screen)\n    folded", "    return ''\n    text = plain(screen)\n    folded",python+['test_inject_safety.InputSafetyTest.test_permission_modal_after_start_sends_zero_bytes','-v'],'SAFETY_RUNTIME_MODAL'),
 ('tmux-draft','tools/sessionhelper/sessionhelper/injection_safety.py','def tmux_input_reason(screen, cli_FFFK, cursor=None, startup=False, configured=()):\n',"def tmux_input_reason(screen, cli_FFFK, cursor=None, startup=False, configured=()):\n    return ''\n",python+['test_inject_safety.TmuxDraftSafetyTest','-v'],'InjectionHeld not raised'),
 ('connection','tools/sessionhelper/sessionhelper/injection_safety.py','            return tx is None and not self.bound or bool(', '            return True or bool(',python+['test_inject_safety.InputSafetyTest.test_transaction_only_current_grant_and_disconnect_hold','-v'],'SAFETY_CONNECTION_CAS'),
 ('queue','view-service/renderer-canary-sse.html','      humanInput.value=queued.value;','      humanInput.value=tx.original.value;',['node','view-service/renderer-inject-safety-regression.js'],'IS_UI_NATIVE_QUEUE_NOT_INTERLEAVED'),
 ('clear','view-service/renderer-canary-sse.html',"humanInput.readOnly=true;humanInput.value='';",'humanInput.readOnly=true;',['node','view-service/renderer-inject-safety-regression.js'],'IS_UI_CLEAR_BEFORE_PREPARED'),
 ('notice','view-service/renderer-canary-sse.html','setTimeout(()=>restoreInjectionDraft(tx),1000)','setTimeout(()=>restoreInjectionDraft(tx),0)',['node','view-service/renderer-inject-safety-regression.js'],'IS_UI_ONE_SECOND_NOTICE'),
 ('epoch','internal/m8/injection_safety.go','op.epoch != req.Epoch || ','',['go','test','./internal/m8','-run','^TestInjectionSafetyViewBarrierAndConnectionScope$','-count=1','-v'],'IS_EPOCH_BINDING'),
]
results=[]
try:
 for name,rel,before,after,cmd,assertion in mutations:
  p=wt/rel;original=p.read_text();assert original.count(before)==1,(name,original.count(before));p.write_text(original.replace(before,after,1))
  env=dict(os.environ);env['PYTHONDONTWRITEBYTECODE']='1';env['PYTHONPATH']=str(wt/'tools/sessionhelper')+':'+str(wt/'tools/sessionhelper/tests')+':'+str(wt/'view-service')
  run=subprocess.run(cmd,cwd=wt,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,timeout=180)
  (out/(name+'.log')).write_text(run.stdout)
  valid=run.returncode!=0 and assertion in run.stdout and ('AssertionError' in run.stdout or 'IS_EPOCH_BINDING' in run.stdout)
  row={'knife':name,'source':source,'rc':run.returncode,'assertion':assertion,'business_red':valid};results.append(row);print(json.dumps(row),flush=True)
  p.write_text(original)
finally:
 subprocess.run(['git','worktree','remove','--force',str(wt)],cwd=root,check=True)
(out/'RESULTS.json').write_text(json.dumps(results,indent=2)+'\n')
sys.exit(0 if len(results)==len(mutations) and all(r['business_red'] for r in results) else 1)
