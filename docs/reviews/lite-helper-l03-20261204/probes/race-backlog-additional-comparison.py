from pathlib import Path
import subprocess,json,datetime
W=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204');B=Path('/data/ai-dev-data/wt-coder56-l03-baseline-main');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204');env=json.loads((E/'env.json').read_text());env.update(PG_TEST_STRICT='1',GOMAXPROCS='4');rows=[]
for label,root in [('candidate',W),('main',B)]:
 cmd=['go','test','-race','-json','-count=3','-timeout=15m','./internal/m8','-run','^(TestReceiverBacklogSenderOwnDeliveryImmutableIdentityAndCurrentACL|TestReceiverBacklogAuthenticatedWireReceiptAndQuery)$'];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
 with(E/('race-backlog-additional-'+label+'-count3.log')).open('w')as f:r=subprocess.run(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT)
 row={'SOURCE':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'label':label,'cmd':cmd,'rc':r.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()};(E/('race-backlog-additional-'+label+'-count3.RUN.json')).write_text(json.dumps(row,indent=2)+'\n');rows.append(row);print(json.dumps(row),flush=True)
(E/'race-backlog-additional-comparison.json').write_text(json.dumps(rows,indent=2)+'\n')
