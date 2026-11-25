from pathlib import Path
import json,subprocess,time,hashlib
import sys
R=Path(sys.argv[1]).resolve();E=json.loads(Path(sys.argv[2]).read_text());D=Path(sys.argv[3]).resolve();D.mkdir(parents=True,exist_ok=True);G=D.parent
cmd=['go','test','-json','./internal/version','-run','Test(R60ReleasePins|HelperVersionMatchesGoVersion|HubOnlyHelperProductBlobsUnchanged)$','-count=1'];matrix=[]
cases=[('helper-version','tools/sessionhelper/sessionhelper/__init__.py','__version__ = "0.2.3.45"','__version__ = "0.2.3.46"','TestR60ReleasePins'),('go-version','internal/version/version.go','const Version = "0.2.3.46"','const Version = "0.2.3.45"','TestR60ReleasePins'),('bundled-constant','internal/version/helper_0233_test.go','const bundledHelperVersion = "0.2.3.45"','const bundledHelperVersion = "0.2.3.46"','TestHelperVersionMatchesGoVersion'),('one-byte-product','tools/sessionhelper/sessionhelper/outbound_recovery.py',None,None,'TestHubOnlyHelperProductBlobsUnchanged')]
for name,path,old,new,expected in cases:
 p=R/path;b=p.read_bytes();mut=b+b'\n'if old is None else b.replace(old.encode(),new.encode());count=1 if old is None else b.count(old.encode());assert count==1,(name,count);p.write_bytes(mut);t=time.time()
 try:
  run=subprocess.run(cmd,cwd=R,env=E,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(D/(name+'.log')).write_text(run.stdout);rows=[]
  for line in run.stdout.splitlines():
   try:rows.append(json.loads(line))
   except ValueError:pass
  fails=[x['Test']for x in rows if x.get('Action')=='fail'and'Test'in x];assert run.returncode!=0 and expected in fails,(name,run.returncode,fails)
  x={'name':name,'path':path,'replacements':count,'bytes_changed':1 if old is None else None,'mutant_sha256':hashlib.sha256(mut).hexdigest(),'cmd':cmd,'rc':run.returncode,'business_red':True,'expected_red':expected,'failed_tests':fails,'seconds':time.time()-t};matrix.append(x);print(json.dumps(x),flush=True)
 finally:p.write_bytes(b)
run=subprocess.run(['go','test','-json','./internal/version','-count=1'],cwd=R,env=E,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(D/'restore.log').write_text(run.stdout);assert run.returncode==0,run.stdout[-3000:]
(D/'MATRIX.json').write_text(json.dumps(matrix,indent=2)+'\n');(D/'RESTORE.json').write_text(json.dumps({'rc':run.returncode,'source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=R,text=True).strip()},indent=2)+'\n');assert not subprocess.check_output(['git','status','--porcelain'],cwd=R).strip();print('VERSION_KNIVES 4/4 red restore0')
