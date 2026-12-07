from pathlib import Path
import json,subprocess,sys
E=Path(__file__).resolve().parent
W=Path('/data/ai-dev-data/c56-lite-l05a-whole-scratch/knives')
P=W/'tools/sessionhelper/sessionhelper/lite_terminal.py'
original=P.read_bytes();source=original.decode()
CASES=json.loads((E/'MUTANT-CASES.json').read_text())
(E/'MUTANT-CASES-NOPYC.json').write_text(json.dumps(CASES,indent=2)+'\n')
env={'PYTHONDONTWRITEBYTECODE':'1','PYTHONPYCACHEPREFIX':str(E/'isolated-bytecode-never-written'),'PYTHONPATH':str(E)+':'+str(W/'tools/sessionhelper')+':'+str(W/'tools/sessionhelper/tests')}
def run(label,args):
 (E/(label+'.extra.json')).write_text(json.dumps(env))
 subprocess.run([sys.executable,str(E/'run.py'),label,'knives','python3','-m','unittest','-v']+args,check=True)
 return json.loads((E/(label+'.RUN.json')).read_text())['rc'],(E/(label+'.log')).read_text()
assert run('v3-independent-probes-source',['raw_a_review_probe.RawAProbe','whole_review_probe.WholeProbe'])[0]==0
results=[]
try:
 for name,replacements,test,marker in CASES:
  mutated=source
  for old,new,count in replacements:
   assert mutated.count(old)==count,(name,mutated.count(old),count)
   mutated=mutated.replace(old,new)
  P.write_text(mutated)
  rc,log=run('v3-mutant-'+name,[test])
  valid=rc==1 and marker in log and 'AssertionError' in log and 'FAILED (errors=' not in log
  results.append({'name':name,'test':test,'marker':marker,'rc':rc,'business_red':valid})
  P.write_bytes(original)
  if not valid:raise RuntimeError('invalid mutant '+name)
finally:
 P.write_bytes(original)
 (E/'MUTANTS-V3.json').write_text(json.dumps(results,indent=2)+'\n')
assert len(results)==19
assert run('v3-restored-all-source',['test_lite_terminal','raw_a_review_probe.RawAProbe','whole_review_probe.WholeProbe'])[0]==0
