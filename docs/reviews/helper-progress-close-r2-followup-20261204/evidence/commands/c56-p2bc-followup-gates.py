from pathlib import Path
import subprocess,json,datetime,os
R=Path('/tmp/wt-coder56-delivery-backlog-p2bc-20261203')
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-r2-followup-20261204')
env=json.loads((E/'env.json').read_text());source=env['SOURCE_COMMIT']
def status():return subprocess.check_output(['git','status','--porcelain'],cwd=R,text=True).strip()
def run(name,cmd,extra=None):
    assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=R,text=True).strip()==source and not status()
    free={p:os.statvfs(p).f_bavail*os.statvfs(p).f_frsize for p in ['/tmp','/data/ai-dev-data']}
    assert free['/tmp']>=150_000_000_000 and free['/data/ai-dev-data']>=200_000_000_000,free
    start=datetime.datetime.now(datetime.timezone.utc).isoformat();actual=env|(extra or {})
    (E/(name+'.df-before.txt')).write_text(subprocess.check_output(['df','-B1','/tmp','/data/ai-dev-data'],text=True))
    (E/(name+'.START.json')).write_text(json.dumps({'source':source,'cmd':cmd,'start':start,'status':'','free_bytes':free,'TMPDIR':actual['TMPDIR']},indent=2)+'\n')
    print('START',name,start,flush=True)
    with (E/(name+'.log')).open('w')as f:rc=subprocess.call(cmd,cwd=R,env=actual,stdout=f,stderr=subprocess.STDOUT)
    j={'source':source,'cmd':cmd,'rc':rc,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'status_after':status(),'loadavg_end':os.getloadavg()};(E/(name+'.RUN.json')).write_text(json.dumps(j,indent=2)+'\n');print('END',name,rc,flush=True)
run('build-new-source',['bash','scripts/run-build-tests.sh'])
run('pg-three-packages',['go','test','./internal/m8','./internal/store','./cmd/workpulse','-count=1','-timeout=45m','-json'],{'TMPDIR':'/tmp/cb3pg'})
run('browser-full-new-source',['python3','tools/run-browser-regressions.py','--receipt',str(E/'browser-full-new-source.receipt')])
(E/'ALL_GATES_DONE').write_text(datetime.datetime.now(datetime.timezone.utc).isoformat()+'\n')
