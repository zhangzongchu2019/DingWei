import os,subprocess,json,hashlib
from pathlib import Path
root=Path(__file__).resolve().parents[3];ev=Path(__file__).resolve().parent/'evidence'
wt=Path('/tmp/wt-coder-feishu-fix-withdraw-20261123');exe='/tmp/coder-0232-locked-venv/bin/python'
files=['tools/sessionhelper/sessionhelper/outbound_queue.py','tools/sessionhelper/sessionhelper/outbound_recovery.py','tools/sessionhelper/tests/test_outbound_queue.py','tools/sessionhelper/sessionhelper/outbound_receipt.py']
fixed={p:(root/p).read_bytes() for p in files};rows=[]
def run(name,args):
 env={k:v for k,v in os.environ.items() if not k.startswith(('SH_','DINGWEI_','WORKPULSE_','CLAUDE_','CODEX_'))};env['PYTHONPATH']=str(wt/'tools/sessionhelper');env['REVIEW_SOURCE_ROOT']=str(wt)
 with (ev/(name+'.log')).open('w') as f:r=subprocess.run([exe,*args],cwd=wt,env=env,stdout=f,stderr=subprocess.STDOUT)
 rows.append({'name':name,'rc':r.returncode,'args':args,'source_hashes':{p:hashlib.sha256((wt/p).read_bytes()).hexdigest() for p in files}});print(name,r.returncode,flush=True)
 (ev/'MUTATIONS.json').write_text(json.dumps(rows,indent=2)+'\n')
def restore():
 for p,data in fixed.items():(wt/p).write_bytes(data)
def mutate(path,old,new):
 p=wt/path;s=p.read_text();assert s.count(old)==1,(path,old);p.write_text(s.replace(old,new))
probe=[str(Path(__file__).resolve().with_name('ONE_SHOT_PROBE.py'))]
for path in files:
 (wt/path).write_bytes(subprocess.check_output(['git','show','2c16b482f210a4a454032aff9353a113cf5510fc:'+path],cwd=root))
run('baseline-red',probe)
restore();run('fixed-green',probe)
mutate(files[1],'                if self.queue.external_target(to):\n                    return await self.send_external(to,body,meta,request_id)\n','')
run('withdraw-dispatch-red',probe)
restore();mutate(files[1],'        if not fresh:return outcome\n','')
run('remove-no-replay-red',['-m','unittest','-v','tools.sessionhelper.tests.test_outbound_queue.ExternalSendCompatibilityTest.test_same_intent_concurrent_restart_and_background_step_never_resend'])
restore();mutate(files[1],'        if self.broker.connection is not ws or self.external_source()!=source:\n            return outcome\n','')
run('remove-generation-gate-red',['-m','unittest','-v','tools.sessionhelper.tests.test_outbound_queue.ExternalSendCompatibilityTest.test_generation_change_after_fence_cannot_write_on_old_ws'])
restore();mutate(files[0]," or target.split('#')[1]!=source[1]",'')
run('remove-owner-key-gate-red',['-m','unittest','-v','tools.sessionhelper.tests.test_outbound_queue.ExternalSendCompatibilityTest.test_identity_permission_and_directory_misses_do_not_fall_back'])
restore();run('restored-green',['-m','unittest','-v','tools.sessionhelper.tests.test_outbound_queue.ExternalSendCompatibilityTest'])
assert [r['rc'] for r in rows]==[1,0,1,1,1,1,0],rows
