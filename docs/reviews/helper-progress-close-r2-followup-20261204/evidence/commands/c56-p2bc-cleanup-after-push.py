from pathlib import Path
import subprocess,json,time,datetime,shutil,os
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-r2-followup-20261204');R=Path('/tmp/wt-coder56-delivery-backlog-p2bc-20261203');S=Path('/data/ai-dev-data/c56bc3');B=Path('/tmp/wt-c56-p2bc-baseline-1d-20261204');P=Path('/tmp/cb3pgr');A=Path('/tmp/cb3pg')
while not(E/'first-evidence-remote-proof.json').exists():time.sleep(2)
proof=json.loads((E/'first-evidence-remote-proof.json').read_text());assert proof['push_rc']==0 and proof['ls_remote_rc']==0 and proof['status']==''
assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=R,text=True).strip()==proof['tip']
assert subprocess.check_output(['git','status','--porcelain'],cwd=R)==b''
plan=json.loads((E/'cleanup-plan.json').read_text());assert S.resolve()==S and S.stat().st_uid==os.getuid()and A.is_symlink()and A.resolve()==S/'pg'
assert P.resolve()==P and P.stat().st_uid==os.getuid()and json.loads((E/'post-pg-owned-temp.json').read_text())['path']==str(P)
assert subprocess.check_output(['git','status','--porcelain','--untracked-files=all'],cwd=B)==b''
assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=B,text=True).strip()=='1d5941bc690182d7c54250833e665229f9614cb5'
assert subprocess.check_output(['git','rev-list',plan['remote_main']+'..HEAD'],cwd=B)==b''
ignored=subprocess.check_output(['git','ls-files','--others','--ignored','--exclude-standard'],cwd=B,text=True).splitlines();assert ignored==plan['baseline_ignored_own_generated_bytecode']
active=[]
for proc in Path('/proc').iterdir():
 if not proc.name.isdigit():continue
 try:argv=(proc/'cmdline').read_bytes().split(b'\0')
 except(OSError,PermissionError):continue
 if not argv or not argv[0]:continue
 executable=argv[0].decode(errors='replace');joined=b' '.join(argv).decode(errors='replace')
 if executable.startswith((str(S)+'/',str(P)+'/'))or(Path(executable).name in ['node','go','postgres','initdb']and any(x in joined for x in [str(S)+'/',str(P)+'/'])):active.append(int(proc.name))
assert not active,active
result={'start':datetime.datetime.now(datetime.timezone.utc).isoformat(),'first_pushed_tip':proof['tip'],'source':proof['source'],'before_df':subprocess.check_output(['df','-B1','/tmp','/data/ai-dev-data'],text=True),'deleted':[],'baseline_status':'','baseline_remote_to_HEAD':[],'active_own_runtime_pids':active,'preserved':'source worktree, old evidence, frozen worktrees, all other seats and shared caches; installed runtime libraries remain installed'}
def saved(): (E/'scratch-cleanup-followup.json').write_text(json.dumps(result,indent=2)+'\n')
saved();A.unlink();result['deleted'].append(str(A));saved();shutil.rmtree(P);result['deleted'].append(str(P));saved()
subprocess.check_call(['sudo','-n','rm','-rf','--',str(S/'apt')]);shutil.rmtree(S);result['deleted'].append(str(S));saved()
for name in ignored:
 p=B/name;assert p.is_file()and not p.is_symlink();p.unlink()
for d in sorted({(B/name).parent for name in ignored},key=lambda x:len(str(x)),reverse=True):d.rmdir()
assert subprocess.check_output(['git','status','--porcelain','--untracked-files=all'],cwd=B)==b''
assert subprocess.check_output(['git','ls-files','--others','--ignored','--exclude-standard'],cwd=B)==b''
subprocess.check_call(['git','worktree','remove',str(B)],cwd=R)
result['deleted'].append(str(B));result['end']=datetime.datetime.now(datetime.timezone.utc).isoformat();result['after_df']=subprocess.check_output(['df','-B1','/tmp','/data/ai-dev-data'],text=True);result['all_paths_absent']=all(not p.exists()and not p.is_symlink()for p in [A,P,S,B]);saved();assert result['all_paths_absent'];print('CLEANUP_DONE',result['deleted'],flush=True)
start=datetime.datetime.now(datetime.timezone.utc).isoformat();print('START after occupancy',start,flush=True)
with(E/'occupancy-after-final-cleanup.txt').open('w')as f:rc=subprocess.call(['du','-sxB1','/tmp','/data/ai-dev-data','/home/dev'],stdout=f,stderr=subprocess.STDOUT)
(E/'occupancy-after-final-cleanup.RUN.json').write_text(json.dumps({'cmd':['du','-sxB1','/tmp','/data/ai-dev-data','/home/dev'],'rc':rc,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()},indent=2)+'\n');print('END after occupancy',rc,flush=True)
