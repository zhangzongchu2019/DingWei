from pathlib import Path
import subprocess,json,os,hashlib,datetime
A=Path(__file__).parent; W=Path('/tmp/wt-coder-mobile2')
env=json.loads(Path('/tmp/coder56-mobile2-artifacts-20261121/env.json').read_text())
env={k:v for k,v in env.items() if not k.startswith(('SH_','DINGWEI_'))}
env.pop('MOBILE_SHOT_DIR',None)
source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=W,text=True).strip()
def run(name,cmd,updates=None):
 e=env.copy();e.update(updates or {}); start=datetime.datetime.now(datetime.timezone.utc).isoformat()
 with (A/(name+'.log')).open('w') as f:r=subprocess.run(cmd,cwd=W,env=e,stdout=f,stderr=subprocess.STDOUT)
 raw=(A/(name+'.log')).read_bytes(); rec=dict(name=name,source=source,command=cmd,start=start,end=datetime.datetime.now(datetime.timezone.utc).isoformat(),rc=r.returncode,sha256=hashlib.sha256(raw).hexdigest(),dirty_status=subprocess.check_output(['git','status','--porcelain'],cwd=W,text=True).splitlines())
 (A/(name+'.json')).write_text(json.dumps(rec,indent=2)+'\n'); print(name,r.returncode,flush=True);return rec
if __name__=='__main__':
 import sys
 mode=sys.argv[1]
 if mode=='canonical':run(mode,['bash','scripts/run-build-tests.sh'])
 else:
  updates={'NODE_PATH':'/tmp/coder-mobile2-pw163/node_modules'} if mode=='chromium153' else {}
  extra=['--webkit','--webkit-executable=/tmp/coder56-mobile2-artifacts-20261121/webkit-run.sh'] if mode=='webkit26' else []
  script='view-service/console-mobile-regression.js'
  for suffix,args in [('positive',[]),('knife',['--mutate=m2-viewport'])]:run(mode+'-'+suffix,['node',script]+extra+args,updates)
  run(mode+'-login',['node',str(A/'login-probe.js')]+(['--webkit'] if mode=='webkit26' else []),updates)
