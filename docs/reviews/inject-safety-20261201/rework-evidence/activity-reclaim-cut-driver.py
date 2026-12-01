from pathlib import Path
import subprocess,tempfile,json,os
root=Path.cwd();source=subprocess.check_output(['git','rev-parse','HEAD'],text=True).strip();out=Path('/tmp/inject-safety-rework-closed-activity-cut-20261201');out.mkdir(exist_ok=True);work=Path(tempfile.mkdtemp(prefix='is-activity-cut-'))/'work'
subprocess.run(['git','worktree','add','--detach',str(work),source],cwd=root,check=True,stdout=subprocess.DEVNULL)
try:
 p=work/'internal/m8/injection_safety.go';s=p.read_text();s=s.replace('delete(st.activity, id)','// mutation: retain expired activity',1);p.write_text(s)
 cmd=['go','test','./internal/m8','-run','^TestInjectionSafetyBackgroundActivityHints$','-count=1','-v','-timeout=3m']
 run=subprocess.run(cmd,cwd=work,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
 (out/'raw.log').write_text(run.stdout);valid=run.returncode!=0 and 'IS_EXPIRED_ACTIVITY_RECLAIMED' in run.stdout and '[build failed]' not in run.stdout
 row={'source':source,'command':cmd,'rc':run.returncode,'business_red':valid,'assertion':'IS_EXPIRED_ACTIVITY_RECLAIMED','mutation':'remove expired activity reclamation when registering next writer'};(out/'RESULT.json').write_text(json.dumps(row,indent=2)+'\n');print(json.dumps(row));assert valid
finally:subprocess.run(['git','worktree','remove','--force',str(work)],cwd=root,check=True)
