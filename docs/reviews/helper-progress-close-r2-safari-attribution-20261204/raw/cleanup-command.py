from pathlib import Path
import subprocess,json,datetime,os,shutil,time
R=Path('/tmp/wt-coder56-delivery-backlog-p2bc-20261203');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-safari-attribution-20261204');S=Path('/data/ai-dev-data/c56-p2bc-safari-attribution');A=Path('/tmp/wt-c56-p2bc-parent24-safari-20261204');B=Path('/tmp/wt-c56-r71-296-safari-20261204')
while not(E/'FIRST_REMOTE_PROOF.json').exists():time.sleep(2)
proof=json.loads((E/'FIRST_REMOTE_PROOF.json').read_text());assert proof['push_rc']==proof['ls_remote_rc']==0 and proof['status']==''
assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=R,text=True).strip()==proof['tip']and subprocess.check_output(['git','status','--porcelain'],cwd=R)==b''
ssh='core.sshCommand=ssh -o BatchMode=yes -o ConnectTimeout=15 -o ConnectionAttempts=1 -o IPQoS=none -o ServerAliveInterval=15 -o ServerAliveCountMax=8';cmd=['timeout','45s','git','-c',ssh,'fetch','origin','refs/heads/coder56solzzc/delivery-backlog-p2bc-20261203:refs/remotes/origin/coder56solzzc/delivery-backlog-p2bc-20261203','refs/heads/coder56solzzc/r71-integration-20261203:refs/remotes/origin/coder56solzzc/r71-integration-20261203']
with(E/'cleanup-live-fetch.log').open('w')as f:rc=subprocess.call(cmd,cwd=R,stdout=f,stderr=subprocess.STDOUT)
assert rc==0
ref_pairs=[(A,'origin/coder56solzzc/delivery-backlog-p2bc-20261203'),(B,'origin/coder56solzzc/r71-integration-20261203')];checks=[]
for root,ref in ref_pairs:
 assert root.resolve()==root and root.stat().st_uid==os.getuid()
 assert subprocess.check_output(['git','status','--porcelain','--untracked-files=all'],cwd=root)==b''and subprocess.check_output(['git','ls-files','--others','--ignored','--exclude-standard'],cwd=root)==b''
 remote=subprocess.check_output(['git','rev-parse',ref],cwd=R,text=True).strip();assert subprocess.check_output(['git','rev-list',remote+'..HEAD'],cwd=root)==b'';checks.append({'path':str(root),'remote_ref':ref,'remote_tip':remote,'status':'','ignored':'','remote_to_HEAD':''})
assert S.resolve()==S and S.stat().st_uid==os.getuid()
occupied=[];denied=[]
for p in Path('/proc').iterdir():
 if not p.name.isdigit():continue
 try:cwd=Path(os.readlink(p/'cwd'))
 except FileNotFoundError:continue
 except PermissionError:denied.append(int(p.name));continue
 if any(cwd==x or x in cwd.parents for x in [A,B,S]):occupied.append(int(p.name))
assert not occupied and not denied
sizes=subprocess.check_output(['du','-sxB1',str(S),str(A),str(B)],text=True);j={'start':datetime.datetime.now(datetime.timezone.utc).isoformat(),'first_pushed_tip':proof['tip'],'allocated_before':sizes,'checks':checks,'cwd_occupied':occupied,'cwd_permission_failures':denied,'fetch_cmd':cmd,'fetch_rc':rc,'before_df':subprocess.check_output(['df','-B1','/tmp','/data','/data/ai-dev-data'],text=True),'deleted':[]}
def save():(E/'CLEANUP.json').write_text(json.dumps(j,indent=2)+'\n')
save();shutil.rmtree(S);j['deleted'].append(str(S));save()
for root in [A,B]:subprocess.check_call(['git','worktree','remove',str(root)],cwd=R);j['deleted'].append(str(root));save()
j['end']=datetime.datetime.now(datetime.timezone.utc).isoformat();j['after_df']=subprocess.check_output(['df','-B1','/tmp','/data','/data/ai-dev-data'],text=True);j['all_absent']=all(not x.exists()for x in [A,B,S]);save();assert j['all_absent'];print(json.dumps({k:j[k] for k in ['end','allocated_before','deleted','all_absent','after_df']}),flush=True)
