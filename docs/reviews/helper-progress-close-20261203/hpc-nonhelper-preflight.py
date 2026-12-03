from pathlib import Path
import subprocess,os,re,json,sys
script=Path('scripts/run-build-tests.sh').read_text()
os.environ['RBT_CALLER_TMPDIR']=os.environ['TMPDIR']
os.environ['RBT_EFFECTIVE_TMPDIR']=os.environ['TMPDIR']
rows=[]
for variable,prefix in [('PYTHON_TESTS',['python3','-m','unittest','-q']),('SHELL_TESTS',['bash'])]:
 block=re.search(r"^"+variable+r"='\n(.*?)\n'",script,re.M|re.S).group(1)
 for path in block.splitlines():
  print('ACTUAL_CANONICAL_TAIL_COMMAND',json.dumps(prefix+[path]),flush=True)
  rc=subprocess.run(prefix+[path]).returncode
  rows.append({'file':path,'rc':rc})
print('TAIL_PREFLIGHT_RESULTS',json.dumps(rows),flush=True)
sys.exit(1 if any(x['rc'] for x in rows) else 0)
