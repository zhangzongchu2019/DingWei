from pathlib import Path
import subprocess,json,datetime
W=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204');B=Path('/data/ai-dev-data/wt-coder56-l03-baseline-main');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204');env=json.loads((E/'env.json').read_text());env.update(PG_TEST_STRICT='1',GOMAXPROCS='4',TMPDIR='/data/c56l03-t');rows=[]
for label,root in [('candidate',W),('main',B)]:
 cmd=['go','test','-json','-count=3','-timeout=5m','./internal/m8','-run','^TestDesktopMCPRoundTripAcrossRealHub$/^enrolled_stop_hook$'];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
 with(E/('bridge-alias-'+label+'-count3.log')).open('w')as out:r=subprocess.run(cmd,cwd=root,env=env,stdout=out,stderr=subprocess.STDOUT)
 log=(E/('bridge-alias-'+label+'-count3.log')).read_text();row={'source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'label':label,'cmd':cmd,'rc':r.returncode,'expected_environment_red':r.returncode==1 and'BRIDGE_ERROR KeyError'in log,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'TMPDIR':env['TMPDIR']};(E/('bridge-alias-'+label+'-count3.RUN.json')).write_text(json.dumps(row,indent=2)+'\n');rows.append(row);print(json.dumps(row),flush=True)
(E/'bridge-alias-cause.json').write_text(json.dumps(rows,indent=2)+'\n')
