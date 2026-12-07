from pathlib import Path
import json,os,sys,subprocess,datetime
E=Path(__file__).resolve().parent;S=Path('/data/ai-dev-data/c56-lite-l05a-whole-scratch');name=sys.argv[1];target=sys.argv[2];W=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204') if target=='lite' else S/target;env=json.loads((E/'env.json').read_text());extra={}
if (E/(name+'.extra.json')).exists():extra=json.loads((E/(name+'.extra.json')).read_text());env.update(extra)
assert not (E/(name+'.log')).exists() and not (E/(name+'.RUN.json')).exists(), 'immutable existing run label: '+name
args=sys.argv[3:];source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=W,text=True).strip();start=datetime.datetime.now(datetime.timezone.utc).isoformat();(E/(name+'-df.txt')).write_bytes(subprocess.check_output(['df','-B1','/tmp','/data','/data/ai-dev-data']))
with(E/(name+'.log')).open('wb')as f:r=subprocess.run(args,cwd=W,env=env,stdout=f,stderr=subprocess.STDOUT)
j={'SOURCE':source,'cwd':str(W),'cmd':args,'extra_env':extra,'rc':r.returncode,'uid':os.getuid(),'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'status_after':subprocess.check_output(['git','status','--porcelain'],cwd=W,text=True)};(E/(name+'.RUN.json')).write_text(json.dumps(j,indent=2)+'\n');print(name,json.dumps(j),flush=True)
