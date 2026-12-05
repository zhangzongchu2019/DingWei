from pathlib import Path
import subprocess,json,datetime,os,signal
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-layout-attribution-20261204');base=json.loads((E/'env.json').read_text());rows=[]
for label,root,tip,source in [('A-parent24',Path('/tmp/wt-c56-p2bc-parent24-layout-20261204'),'24b058e1974416d98e5b90ea5c3b44ef091d1e73','24b058e1974416d98e5b90ea5c3b44ef091d1e73'),('B-r71-frozen296',Path('/tmp/wt-c56-r71-296-layout-20261204'),'29657998e3a69abebd4da691dea9455948b5aa39','3b8bd09f33403c02d8b4ca41b31465daddf8903f')]:
 assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()==tip and subprocess.check_output(['git','status','--porcelain'],cwd=root)==b''
 env={k:v.replace('/tmp/wt-coder56-delivery-backlog-p2bc-20261203',str(root))for k,v in base.items()};env['SOURCE_COMMIT']=source
 free={p:os.statvfs(p).f_bavail*os.statvfs(p).f_frsize for p in ['/tmp','/data','/data/ai-dev-data']};assert min(free.values())>=100_000_000_000
 cmd=['node','view-service/console-pwa-layout-regression.js'];start=datetime.datetime.now(datetime.timezone.utc).isoformat();print('START',label,start,flush=True)
 with(E/(label+'.log')).open('w')as f:
  p=subprocess.Popen(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT,start_new_session=True)
  try:rc=p.wait(timeout=600)
  except subprocess.TimeoutExpired:os.killpg(p.pid,signal.SIGTERM);p.wait();rc=124
 row={'label':label,'tested_tip':tip,'product_SOURCE':source,'cmd':cmd,'cwd':str(root),'rc':rc,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'source_status_after':subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True).strip(),'free_bytes_before':free};rows.append(row);(E/'exact-baseline-results.json').write_text(json.dumps(rows,indent=2)+'\n');print('END',label,rc,flush=True)
 if label=='A-parent24'and rc==0:
  (E/'STOP_PARENT_GREEN').write_text('parent green, classify own regression and stop/report per ruling\n');break
(E/'BASELINES_DONE').write_text(datetime.datetime.now(datetime.timezone.utc).isoformat()+'\n')
