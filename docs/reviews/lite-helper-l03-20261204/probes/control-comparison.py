from pathlib import Path
import subprocess,json,datetime,tempfile
W=Path('/data/ai-dev-data/wt-coder56-lite-helper-impl-20261204');B=Path('/data/ai-dev-data/wt-coder56-l03-baseline-main');E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/lite-helper-l03-20261204');base=json.loads((E/'env.json').read_text());rows=[]
for label,root in [('candidate',W),('main',B)]:
 for n in range(1,4):
  with tempfile.TemporaryDirectory(prefix='control-'+label+'-',dir='/tmp/c56l03')as home:
   env=dict(base,HOME=home,PYTHONPATH=str(root/'tools/sessionhelper')+':'+str(root/'tools/sessionhelper/tests'),SH_DRIVER='claude',HELPER_TEST_DRIVER='claude',SH_PROVISION_NO_EXIT='1');cmd=['/tmp/coder-0232-locked-venv/bin/python3','-m','unittest','-v','test_helper_control_commands.HelperControlTest.test_codex_unsupported_does_not_send_turn'];start=datetime.datetime.now(datetime.timezone.utc).isoformat()
   name='control-'+label+'-'+str(n)
   with(E/(name+'.log')).open('w')as f:r=subprocess.run(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT)
   row={'SOURCE':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'label':label,'iteration':n,'cmd':cmd,'rc':r.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'profile':'claude'};rows.append(row);(E/(name+'.RUN.json')).write_text(json.dumps(row,indent=2)+'\n');print(label,n,r.returncode,flush=True)
(E/'control-result-comparison.json').write_text(json.dumps(rows,indent=2)+'\n')
