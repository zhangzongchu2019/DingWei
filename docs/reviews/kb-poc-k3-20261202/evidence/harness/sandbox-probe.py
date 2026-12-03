import pathlib,tempfile,os,subprocess,json,shutil
root=pathlib.Path.cwd();out=pathlib.Path('/tmp/kb-k3-evidence-20261202/sandbox');out.mkdir(parents=True,exist_ok=True);temp=pathlib.Path(tempfile.mkdtemp(prefix='kb3-negative-'));binary=temp/'demo';rows=[]
try:
 subprocess.run(['go','build','-o',str(binary),'./tools/kb-poc/k3-demo'],check=True)
 for name in ['nonempty0700','symlink','permission0755']:
  p=temp/name
  if name=='symlink':
   target=temp/'target';target.mkdir(mode=0o700);p.symlink_to(target,target_is_directory=True)
  else:p.mkdir(mode=0o700 if name=='nonempty0700' else 0o755)
  if name=='nonempty0700':(p/'sentinel').write_text('unchanged')
  before=sorted(str(v.relative_to(temp)) for v in temp.rglob('*'))
  r=subprocess.run([str(binary),'--sandbox',str(p)],capture_output=True,text=True,timeout=3)
  assert r.returncode==1 and not r.stdout,'sandbox rejection must precede listening'
  assert sorted(str(v.relative_to(temp)) for v in temp.rglob('*'))==before,'rejected root changed'
  if name=='nonempty0700':assert (p/'sentinel').read_text()=='unchanged'
  rows.append({'case':name,'rc':r.returncode,'stdout':r.stdout,'stderr':r.stderr,'unchanged':True})
finally:
 shutil.rmtree(temp)
 (out/'RESULT.json').write_text(json.dumps({'cases':rows,'cleanup':not temp.exists()},indent=2)+'\n')
print(json.dumps(rows))
