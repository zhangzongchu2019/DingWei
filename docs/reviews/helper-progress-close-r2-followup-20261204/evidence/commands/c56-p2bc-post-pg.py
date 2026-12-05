from pathlib import Path
import subprocess,json,datetime,os
R=Path('/tmp/wt-coder56-delivery-backlog-p2bc-20261203');B=Path('/tmp/wt-c56-p2bc-baseline-1d-20261204')
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-r2-followup-20261204')
assert (E/'ALL_GATES_DONE').exists(),'do not overlap the full browser gate'
base=json.loads((E/'env.json').read_text());base['TMPDIR']='/tmp/cb3pg'
source=base['SOURCE_COMMIT'];failed=set()
for line in (E/'pg-three-packages.log').open():
    try:j=json.loads(line)
    except ValueError:continue
    if j.get('Action')=='fail' and not j.get('Test'):failed.add(j['Package'])
rows=[]
def run(label,root,cmd,tmp=None):
    assert subprocess.check_output(['git','status','--porcelain'],cwd=root)==b''
    pin=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip()
    env=base|{'SOURCE_COMMIT':pin,'PYTHONPATH':str(root/'tools/sessionhelper')+':'+str(root/'tools/sessionhelper/tests')+':'+str(root/'view-service')}
    if tmp is not None:env['TMPDIR']=str(tmp)
    start=datetime.datetime.now(datetime.timezone.utc).isoformat();print('START',label,start,flush=True)
    with (E/(label+'.log')).open('w')as f:rc=subprocess.call(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT)
    j={'label':label,'source':pin,'cmd':cmd,'rc':rc,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'TMPDIR':env['TMPDIR'],'status_after':subprocess.check_output(['git','status','--porcelain'],cwd=root,text=True).strip()}
    rows.append(j);(E/'post-pg-results.json').write_text(json.dumps(rows,indent=2)+'\n');print('END',label,rc,flush=True)
if any(x.endswith('/internal/m8')for x in failed):
    cmd=['go','test','./internal/m8','-run','^TestDesktopMCPRoundTripAcrossRealHub$/^enrolled_stop_hook$','-count=3','-timeout=5m','-json']
    run('mcp-child-candidate-count3',R,cmd)
    run('mcp-child-main1d-count3',B,cmd)
real_tmp=Path('/tmp/cb3pgr');real_tmp.mkdir()
(E/'post-pg-owned-temp.json').write_text(json.dumps({'path':str(real_tmp),'created_for':'49745281 followup','note':'real short directory, not symlink; do not weaken test assertions'},indent=2)+'\n')
if any(x['rc']for x in rows):
    run('mcp-child-candidate-real-tmp-count3',R,cmd,real_tmp)
    run('mcp-child-main1d-real-tmp-count3',B,cmd,real_tmp)
for pkg in sorted(failed):
    rel=pkg.removeprefix('github.com/zhangzongchu2019/dingwei/')
    assert rel in ('internal/m8','internal/store','cmd/workpulse'),rel
    run('pg-recheck-'+rel.replace('/','-'),R,['go','test','./'+rel,'-count=1','-timeout=45m','-json'],real_tmp)
(E/'POST_PG_DONE').write_text(datetime.datetime.now(datetime.timezone.utc).isoformat()+'\n')
