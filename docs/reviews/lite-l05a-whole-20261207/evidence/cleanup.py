from pathlib import Path
import datetime,json,os,shutil,subprocess
E=Path(__file__).resolve().parent;S=Path('/data/ai-dev-data/c56-lite-l05a-whole-scratch');R=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204');branch='coder56solzzc/lite-helper-impl-20261204'
fresh=json.loads((E/'FRESH-FINAL.json').read_text());assert fresh['verify_rc']==fresh['sha_strict_rc']==0
remote=subprocess.check_output(['git','ls-remote','--heads','origin',branch],cwd=R,text=True).split()[0];assert remote==fresh['tip']
before=subprocess.check_output(['df','-h','/tmp','/data','/data/ai-dev-data'],text=True);size=subprocess.check_output(['du','-sk',str(S)],text=True)
checks=[]
for name in ['source','knives','fresh-first','fresh-final']:
 p=S/name;assert p.exists()
 status=subprocess.check_output(['git','status','--porcelain'],cwd=p,text=True);unpushed=subprocess.check_output(['git','rev-list','origin/'+branch+'..HEAD'],cwd=p,text=True)
 assert status==unpushed=='',(p,status,unpushed)
 checks.append({'path':str(p),'status':status,'remote_dotdot_HEAD':unpushed})
busy=[]
for proc in Path('/proc').iterdir():
 if not proc.name.isdigit():continue
 try:cwd=os.readlink(proc/'cwd')
 except (OSError,PermissionError):continue
 if cwd==str(S) or cwd.startswith(str(S)+'/'):busy.append({'pid':int(proc.name),'cwd':cwd})
assert not busy,busy
for name in ['source','knives']:subprocess.run(['git','worktree','remove',str(S/name)],cwd=R,check=True)
# All remaining content was created under this one task's scratch; clones were checked above.
shutil.rmtree(S)
(E/'env.json').unlink()
after=subprocess.check_output(['df','-h','/tmp','/data','/data/ai-dev-data'],text=True)
record={'tip':remote,'when':datetime.datetime.now(datetime.timezone.utc).isoformat(),'df_before':before,'scratch_du_before':size,'checks':checks,'busy_cwd':busy,'removed':[str(S)],'scratch_exists_after':S.exists(),'df_after':after,'kept':'implementation worktree, evidence, shared Go/PG caches, venv/toolchain, all other seats'}
(E/'CLEANUP.json').write_text(json.dumps(record,indent=2)+'\n');print(json.dumps(record,indent=2))
