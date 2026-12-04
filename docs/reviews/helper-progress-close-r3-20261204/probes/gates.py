from pathlib import Path
import subprocess,json,datetime
W=Path('/tmp/wt-coder56-delivery-backlog-p2bc-20261203');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-r3-20261204');env=json.loads((E/'env.json').read_text());env['OPENSPEC_TELEMETRY']='0';source=json.loads((E/'SOURCE.json').read_text())['SOURCE'];rows=[]
for name,cmd in [('canonical',['bash','scripts/run-build-tests.sh']),('browser-full',['python3','tools/run-browser-regressions.py','--receipt',str(E/'browser-full.receipt.json')]),('strict',['/tmp/coder56solzzc-openspec-1.16.0/node_modules/.bin/openspec','validate','--all','--strict','--no-interactive'])]:
 assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=W,text=True).strip()==source
 df=subprocess.check_output(['df','-B1','/tmp','/data','/data/ai-dev-data'],text=True);(E/(name+'-df.txt')).write_text(df);assert min(int(x.split()[3])for x in df.splitlines()[1:])>=100_000_000_000
 start=datetime.datetime.now(datetime.timezone.utc).isoformat();print('START',name,start,flush=True)
 with(E/(name+'.log')).open('w')as f:r=subprocess.run(cmd,cwd=W,env=env,stdout=f,stderr=subprocess.STDOUT,timeout=10800)
 row={'SOURCE':source,'cmd':cmd,'rc':r.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'status_after':subprocess.check_output(['git','status','--porcelain'],cwd=W,text=True),'df_after':subprocess.check_output(['df','-B1','/tmp','/data','/data/ai-dev-data'],text=True)};(E/(name+'.RUN.json')).write_text(json.dumps(row,indent=2)+'\n');rows.append(row);print('END',name,r.returncode,row['end'],flush=True)
(E/'gate-results.json').write_text(json.dumps(rows,indent=2)+'\n');print('ALL_GATES_DONE',[(x['rc'])for x in rows],flush=True)
