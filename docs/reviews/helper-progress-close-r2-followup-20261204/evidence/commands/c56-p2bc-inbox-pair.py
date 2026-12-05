from pathlib import Path
import subprocess,json,time,datetime
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-r2-followup-20261204');R=Path('/tmp/wt-coder56-delivery-backlog-p2bc-20261203');B=Path('/tmp/wt-c56-p2bc-baseline-1d-20261204')
while not (E/'POST_PG_DONE').exists():time.sleep(5)
env=json.loads((E/'env.json').read_text());rows=[]
for n in range(1,4):
 for name,root in [('candidate',R),('main1d',B)]:
  assert subprocess.check_output(['git','status','--porcelain'],cwd=root)==b''
  source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
  cmd=['node','--require','/tmp/c56-p2bc-inbox-preload.cjs','view-service/inbox-lag-regression.js'];label='inbox-paired-'+name+'-'+str(n)
  start=datetime.datetime.now(datetime.timezone.utc).isoformat();print('START',label,start,flush=True)
  with (E/(label+'.log')).open('w')as f:rc=subprocess.call(cmd,cwd=root,env=env|{'SOURCE_COMMIT':source},stdout=f,stderr=subprocess.STDOUT)
  rows.append({'label':label,'source':source,'cmd':cmd,'rc':rc,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()})
  (E/'inbox-paired-results.json').write_text(json.dumps(rows,indent=2)+'\n');print('END',label,rc,flush=True)
(E/'INBOX_PAIRED_DONE').write_text(datetime.datetime.now(datetime.timezone.utc).isoformat()+'\n')
