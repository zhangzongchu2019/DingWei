import pathlib,subprocess,json,os,time,hashlib
root=pathlib.Path('/tmp/wt-coder-r65-version-knives-20261125');out=pathlib.Path('/tmp/r65-integration-gates/version-knives');out.mkdir(exist_ok=True)
e=json.load(open('/tmp/feishu-addr-b-checkpoint-gates/ENV.json'));home=out/'home';home.mkdir(mode=0o700,exist_ok=True);e['HOME']=str(home)
cmd=['go','test','-count=1','./internal/version','-run','TestR60ReleasePins|TestHelperVersionMatchesGoVersion|TestExternalHelperPathsAndLockRemainBounded|TestHubOnlyHelperProductBlobsUnchanged'];cases=[
('helper-version','tools/sessionhelper/sessionhelper/__init__.py','0.2.3.47','0.2.3.46','release requires approved identical'),
('go-version','internal/version/version.go','const Version = "0.2.3.47"','const Version = "0.2.3.46"','release requires approved identical'),
('bundled-pin','internal/version/helper_0233_test.go','const bundledHelperVersion = "0.2.3.47"','const bundledHelperVersion = "0.2.3.46"','release requires approved identical'),
('version-file-extra','tools/sessionhelper/sessionhelper/__init__.py',None,'\n# unauthorised extra byte\n','helper version file changed beyond approved'),
('lock','tools/sessionhelper/requirements-runtime.lock',None,'\n','runtime lock changed'),
('lifecycle','tools/sessionhelper/sessionhelper/asyncio_compat.py',None,'\n# unauthorised lifecycle drift\n','out-of-scope helper blob changed'),
('history-anchor','internal/version/helper_0233_test.go','const frozen = "5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7"','const frozen = "48a4affa929038f4b71fc5c1cc36b9227af84340"','r64c immutable helper product drift')]
def run(label):
 start=time.time();r=subprocess.run(cmd,cwd=root,env=e,capture_output=True,text=True);text=r.stdout+r.stderr;(out/(label+'.log')).write_text(text);return r.returncode,text,time.time()-start
matrix=[]
rc,text,elapsed=run('positive');assert rc==0,text
for name,file,old,new,red in cases:
 p=root/file;original=p.read_bytes()
 try:
  text=original.decode()
  if old is not None:assert text.count(old)==1;(p).write_text(text.replace(old,new))
  else:p.write_text(text+new)
  rc,text,elapsed=run(name)
  assert rc!=0 and red in text and '[build failed]' not in text,(name,rc,text)
  matrix.append({'name':name,'rc':rc,'red':red,'elapsed_s':elapsed,'replacement_count':1})
 finally:p.write_bytes(original)
rc,text,elapsed=run('restored');assert rc==0,text
(out/'MATRIX.json').write_text(json.dumps({'source':'48a4affa929038f4b71fc5c1cc36b9227af84340','uid':os.getuid(),'command':cmd,'positive':0,'knives':matrix,'restored':rc},indent=2)+'\n')
assert not subprocess.check_output(['git','status','--porcelain'],cwd=root)
print('VERSION_KNIVES_PASS',len(matrix),'restore',rc)
