"""Local source overlays/copies only; each deletion must fail a business assertion."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT=Path(__file__).resolve().parents[3]
OUT=Path(sys.argv[1]);OUT.mkdir(parents=True,exist_ok=True)
CASES=[
 ('scope','internal/identity/send_target.go','if !ok {\n\t\treturn nil, nil\n\t}', 'if false && !ok {\n\t\treturn nil, nil\n\t}', 'TestSendTargetFourFormsAndUnauthorizedNames','./internal/identity','SAR_AUTH_SCOPE'),
 ('unique','internal/identity/send_target.go','if len(out) == 1 {','if len(out) >= 1 {','TestSendTargetAmbiguityDedupAndInvalidFull','./internal/identity','SAR_UNIQUENESS'),
 ('transaction','internal/identity/communication.go','JOIN np_group_member t ON t.code=g.code AND t.agent_id=$2',"JOIN np_group_member t ON t.code=g.code AND (t.agent_id=$1 AND $2::text<>'')",'TestSendTargetMatrixPG','./internal/m8','SAR_TRANSACTION_REAUTHORIZE'),
 ('pin','tools/sessionhelper/sessionhelper/outbound_queue.py',"return self.outcome(old)\n            if not accept_new:","binding=db.execute('SELECT * FROM outbound_target_candidate WHERE alias=?',(target.lower(),)).fetchone()\n                if binding: db.execute('UPDATE outbound_request SET target_id=?,target=? WHERE request_id=?',(binding['agent_id'],binding['full_name'],request_id))\n                changed=db.execute('SELECT * FROM outbound_request WHERE request_id=?',(request_id,)).fetchone()\n                db.commit()\n                return self.outcome(changed)\n            if not accept_new:",'test_resolve_before_admission_and_reconnect_does_not_retarget',None,'SAR_PIN_STABLE_ID'),
 ('overwrite','tools/sessionhelper/sessionhelper/outbound_queue.py','if resolved_binding is None and len(bindings)>1:', 'if False and resolved_binding is None and len(bindings)>1:','test_same_alias_keeps_all_candidates_and_old_fence',None,'SAR_NO_AMBIGUOUS_OVERWRITE'),
]
results=[]
for name,file,old,new,test,pkg,marker in CASES:
 with tempfile.TemporaryDirectory(prefix='sar-cut.') as scratch:
  tmp=Path(scratch);source=(ROOT/file).read_text()
  if old not in source:raise SystemExit('mutation anchor absent: '+name)
  changed=source.replace(old,new,1)
  (OUT/(name+'.mutation.txt')).write_text(changed)
  env=dict(os.environ)
  if pkg:
   overlay=tmp/'mutated.go';overlay.write_text(changed)
   mapping=tmp/'overlay.json';mapping.write_text(json.dumps({'Replace':{str(ROOT/file):str(overlay)}}))
   command=['go','test','-overlay',str(mapping),'-count=1','-v','-run','^'+test+'$',pkg]
  else:
   shutil.copytree(ROOT/'tools/sessionhelper/sessionhelper',tmp/'sessionhelper',ignore=shutil.ignore_patterns('__pycache__','*.pyc'))
   (tmp/'sessionhelper'/Path(file).name).write_text(changed)
   env['PYTHONPATH']=str(tmp)+':'+str(ROOT/'tools/sessionhelper/tests')
   command=['python3','-m','unittest','test_target_resolver.TargetResolverTest.'+test]
  run=subprocess.run(command,cwd=ROOT,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
  (OUT/(name+'.raw.log')).write_text(run.stdout)
  valid=run.returncode!=0 and marker in run.stdout and ('--- FAIL:' in run.stdout if pkg else 'AssertionError' in run.stdout) and '[build failed]' not in run.stdout
  result={'name':name,'rc':run.returncode,'business_marker':marker,'valid':valid,'command':command}
  results.append(result);print(json.dumps(result),flush=True)
  if not valid:(OUT/'RESULT.json').write_text(json.dumps(results,indent=2)+'\n');raise SystemExit(1)
(OUT/'RESULT.json').write_text(json.dumps(results,indent=2)+'\n')
