"""Replay documented cuts in a CLEAN, disposable worktree at the SOURCE."""
import argparse,json,os,subprocess,sys,tempfile
from pathlib import Path
p=argparse.ArgumentParser();p.add_argument('--root',type=Path,required=True);p.add_argument('--matrix',type=Path,default=Path(__file__).with_name('MUTATIONS-VALID.json'));p.add_argument('--out',type=Path,required=True);a=p.parse_args()
root=a.root.resolve();matrix=json.loads(a.matrix.read_text());a.out.mkdir(parents=True,exist_ok=True)
def git(*args):return subprocess.check_output(['git',*args],cwd=root,text=True).strip()
if git('rev-parse','HEAD')!=matrix['source'] or git('status','--porcelain'):raise SystemExit('requires clean disposable worktree at exact SOURCE')
for case in matrix['valid_cuts']:
 path=root/case['file'];original=path.read_text()
 if case['before'] not in original:raise SystemExit('cut source mismatch: '+case['cut'])
 path.write_text(original.replace(case['before'],case['after'],1))
 try:
  with tempfile.TemporaryDirectory(prefix='hcc-cut-') as tmp:
   home=Path(tmp)/'home';home.mkdir()
   env={k:v for k,v in os.environ.items() if k in ('PATH','GOCACHE','GOMODCACHE','GOPATH','GOTOOLCHAIN','GOFLAGS','GOMAXPROCS')}
   env.update(HOME=str(home),TMPDIR=tmp,LANG='C.UTF-8',TZ='UTC',WP_DB_PATH=str(home/'hub.db'),WP_ADDR='127.0.0.1:0',WP_INTERNAL_ADDR='127.0.0.1:0',PYTHONPATH=str(root/'tools/sessionhelper')+':'+str(root/'tools/sessionhelper/tests'))
   is_go=case['test']=='GO' or case['test'].startswith('GO:')
   go_test=case['test'][3:] if case['test'].startswith('GO:') else 'TestHelperControlOwnerConsoleAndForgedClaims'
   command=['go','test','./internal/m8','-run','^'+go_test+'$','-count=1','-v'] if is_go else [sys.executable,'-m','unittest','-v',case['test']]
   r=subprocess.run(command,cwd=root,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
   (a.out/(case['cut']+'.log')).write_text(r.stdout)
   business=('--- FAIL: '+go_test in r.stdout) if is_go else ('AssertionError:' in r.stdout and 'FAIL:' in r.stdout)
   if r.returncode==0 or not business or 'build failed' in r.stdout or 'ImportError:' in r.stdout:raise SystemExit('ineffective or invalid cut: '+case['cut'])
   print(case['cut'],'business assertion RED',flush=True)
 finally:path.write_text(original)
