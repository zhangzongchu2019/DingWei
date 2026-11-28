from pathlib import Path
import json,subprocess,sys
root=Path('/tmp/wt-coder-r67-version-knives-20261126');g=Path('/tmp/r67-integration-gates')
files=['VERSION','internal/version/version.go','internal/version/helper_0233_test.go','tools/sessionhelper/sessionhelper/__init__.py','tools/sessionhelper/requirements-runtime.lock'];original={f:(root/f).read_bytes() for f in files};rows=[]
for cut in ['root-lag','go-lag','helper-lag','bundled-lag','coherent-all-lag','lock-drift','restore']:
 try:
  for f,data in original.items():(root/f).write_bytes(data)
  def replace(f,a,b):
   s=(root/f).read_text();assert s.count(a)>=1;(root/f).write_text(s.replace(a,b,1))
  if cut in ('root-lag','coherent-all-lag'):replace('VERSION','0.2.3.49','0.2.3.48')
  if cut in ('go-lag','coherent-all-lag'):replace('internal/version/version.go','const Version = "0.2.3.49"','const Version = "0.2.3.48"')
  if cut in ('helper-lag','coherent-all-lag'):replace('tools/sessionhelper/sessionhelper/__init__.py','__version__ = "0.2.3.49"','__version__ = "0.2.3.48"')
  if cut=='bundled-lag':replace('internal/version/helper_0233_test.go','const bundledHelperVersion = "0.2.3.49"','const bundledHelperVersion = "0.2.3.48"')
  if cut=='lock-drift':(root/'tools/sessionhelper/requirements-runtime.lock').write_bytes(original['tools/sessionhelper/requirements-runtime.lock']+b'\n')
  label='version-knife-'+cut;p=subprocess.run(['python3','/tmp/run-r67-gate.py',label,str(root),'go','test','-count=1','-json','./internal/version'],cwd=root,capture_output=True,text=True);fails=[]
  for line in (g/(label+'.log')).read_text().splitlines():
   try:x=json.loads(line)
   except:continue
   if x.get('Action')=='fail' and x.get('Test'):fails.append(x['Test'])
  row={'knife':cut,'rc':p.returncode,'failed_tests':fails};rows.append(row);print(json.dumps(row),flush=True);(g/'VERSION-KNIVES.json').write_text(json.dumps(rows,indent=2)+'\n')
  assert (p.returncode==0 if cut=='restore' else p.returncode==1 and fails),row
 finally:
  for f,data in original.items():(root/f).write_bytes(data)
assert not subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True).strip()
print('VERSION_SIX_BUSINESS_RED_RESTORE_GREEN',flush=True)
