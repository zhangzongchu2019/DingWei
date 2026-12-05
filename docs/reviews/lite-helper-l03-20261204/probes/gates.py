from pathlib import Path
import subprocess,json,datetime,sys
W=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204');env=json.loads((E/'env.json').read_text());env['PG_TEST_STRICT']='1';phase=sys.argv[1]
def git(*a):return subprocess.check_output(['git',*a],cwd=W,text=True).strip()
source=git('rev-parse','HEAD');assert not git('status','--porcelain')
packages=['./internal/extconsole','./internal/extseat','./internal/identity','./internal/store','./internal/m8','./internal/store/migrate','./internal/extwire','./cmd/workpulse']
if phase=='canonical':commands=[('canonical',['bash','scripts/run-build-tests.sh'])]
elif phase=='pg-full':commands=[('standard-tmp-pg-full',['go','test','-json','-p=4','-count=1','-timeout=30m',*packages])]
elif phase=='race':commands=[('standard-tmp-race-three',['go','test','-race','-json','-p=4','-count=3','-timeout=45m',*packages])]
elif phase=='strict':commands=[('strict',['/tmp/coder56solzzc-openspec-1.16.0/node_modules/.bin/openspec','validate','--all','--strict','--no-interactive'])]
elif phase=='browser':commands=[('browser-final-'+engine,['node','view-service/lite-external-console-regression.js',*args])for engine,args in [('chromium',[]),('webkit',['--webkit'])]]
else:raise ValueError(phase)
for name,cmd in commands:
 start=datetime.datetime.now(datetime.timezone.utc).isoformat();df=subprocess.check_output(['df','-B1','/tmp','/data','/data/ai-dev-data'],text=True);(E/(name+'-df.txt')).write_text(df)
 with (E/(name+'.log')).open('w')as out:r=subprocess.run(cmd,cwd=W,env=env,stdout=out,stderr=subprocess.STDOUT)
 row={'SOURCE':source,'tree':git('rev-parse','HEAD^{tree}'),'cmd':cmd,'rc':r.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'status_after':git('status','--porcelain')};(E/(name+'.RUN.json')).write_text(json.dumps(row,indent=2)+'\n');print(json.dumps(row),flush=True)
