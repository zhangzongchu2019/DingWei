from pathlib import Path
import subprocess,json,datetime
W=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204');B=Path('/data/ai-dev-data/wt-coder56-l03-baseline-main');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204');env=json.loads((E/'env.json').read_text());env.update(PG_TEST_STRICT='1',GOMAXPROCS='4');rows=[]
for label,root in [('candidate',W),('main',B)]:
 source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip();assert not subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True)
 cmd=['go','test','-json','-count=3','-timeout=8m','./internal/m8','-run','^(TestDesktopMCPRoundTripAcrossRealHub|TestExternalTargetOldAndNewHelperPG)$'];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
 with(E/('bridge-'+label+'-count3.log')).open('w')as out:r=subprocess.run(cmd,cwd=root,env=env,stdout=out,stderr=subprocess.STDOUT)
 row={'source':source,'label':label,'cmd':cmd,'rc':r.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'TMPDIR':env['TMPDIR'],'status_after':subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True)};(E/('bridge-'+label+'-count3.RUN.json')).write_text(json.dumps(row,indent=2)+'\n');rows.append(row);print(json.dumps(row),flush=True)
(E/'bridge-comparison.json').write_text(json.dumps(rows,indent=2)+'\n')
