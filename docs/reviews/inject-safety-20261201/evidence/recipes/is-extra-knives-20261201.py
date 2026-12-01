import os,sys,subprocess,tempfile,json
from pathlib import Path
root=Path('/tmp/wt-coder-inject-safety-fix-20261201');out=Path('/tmp/inject-safety-extra-knives-final3-20261201');out.mkdir(exist_ok=True)
source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip();wt=Path(tempfile.mkdtemp(prefix='is-red-'))/'w'
subprocess.run(['git','worktree','add','--detach',str(wt),source],cwd=root,check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
env=dict(os.environ);env['PYTHONPATH']=str(wt/'tools/sessionhelper')+':'+str(wt/'tools/sessionhelper/tests')+':'+str(wt/'view-service');results=[]
def run(name,cmd):
 r=subprocess.run(cmd,cwd=wt,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=180);(out/(name+'.log')).write_text(r.stdout);return r
try:
 p=wt/'tools/sessionhelper/sessionhelper/injection_safety.py';original=p.read_text();before='def tmux_input_reason(screen, cli_name, cursor=None, startup=False, configured=()):\n';assert original.count(before)==1;p.write_text(original.replace(before,before+"    return ''\n"))
 r=run('tmux-complete-cut',[sys.executable,'-m','unittest','test_inject_safety.TmuxDraftSafetyTest','-v']);results.append({'knife':'complete tmux input guard','rc':r.returncode,'business_red':r.returncode!=0 and 'InjectionHeld not raised' in r.stdout,'source':source});p.write_text(original)
 p=wt/'tools/sessionhelper/sessionhelper/cli.py';original=p.read_text();before='                reason = self.input_safety_reason()\n                if reason:';assert original.count(before)==1;p.write_text(original.replace(before,"                reason = ''\n                if reason:"))
 h=wt/'tools/verify-inject-safety-real-cli.py';script=h.read_text();script=script[:script.index("root=Path(tempfile.mkdtemp(prefix='is-cdx-draft-'))")]+"\n(output/'RESULTS.json').write_text(json.dumps(results,indent=2)+'\\n')\nprovider.shutdown();provider.server_close()\nsys.exit(0 if all(r['result']=='PASS' for r in results) else 1)\n";h.write_text(script)
 r=run('real-modal-tripwire-cut',[sys.executable,str(h),str(out/'real-cli')]);rows=json.loads((out/'real-cli/RESULTS.json').read_text());results.append({'knife':'remove final locked screen guard; four real CLI modal legs; physical tripwire prevents actual keys','rc':r.returncode,'business_red':r.returncode!=0 and len(rows)==4 and all(x['keys_attempted']==1 and x['result']=='FAIL' for x in rows),'source':source});p.write_text(original)
 p=wt/'view-service/view_service.py';original=p.read_text();assert original.count('if ok and not console_verified and safety is None:')==1;p.write_text(original.replace('if ok and not console_verified and safety is None:','if ok and not console_verified:'))
 r=run('expiry-cut',[sys.executable,'-m','unittest','test_view_service.InjectionSafetyAuthorizationTest.test_control_keeps_existing_page_expiry_and_authorization','-v']);results.append({'knife':'control renews user write lease','rc':r.returncode,'business_red':r.returncode!=0 and 'Expected' in r.stdout and 'record_successful_write' in r.stdout,'source':source});p.write_text(original)
finally:subprocess.run(['git','worktree','remove','--force',str(wt)],cwd=root,check=True)
(out/'RESULTS.json').write_text(json.dumps(results,indent=2)+'\n');print(json.dumps(results,indent=2));sys.exit(0 if all(x['business_red'] for x in results) else 1)
