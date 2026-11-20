from pathlib import Path
import subprocess,json,datetime,hashlib,difflib,re
A=Path(__file__).parent;W=Path('/data/ai-dev-data/wt-coder-r63-helper-release-order');e=json.loads((A/'env.json').read_text());source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=W,text=True).strip();e['SOURCE_COMMIT']=source;rows=[]
(A/'SOURCE.json').write_text(json.dumps({'source':source,'tree':subprocess.check_output(['git','rev-parse','HEAD^{tree}'],cwd=W,text=True).strip()},indent=2)+'\n')
def run(n,cmd):
 s=datetime.datetime.now(datetime.timezone.utc).isoformat();p=A/(n+'.log')
 with p.open('w') as f:r=subprocess.run(cmd,cwd=W,env=e,stdout=f,stderr=subprocess.STDOUT)
 b=p.read_bytes();passed=[];failed=[];skipped=[]
 for l in b.splitlines():
  try:j=json.loads(l)
  except:continue
  if not isinstance(j,dict):continue
  if j.get('Test'):
   if j.get('Action')=='pass':passed.append(j['Test'])
   if j.get('Action')=='fail':failed.append(j['Test'])
   if j.get('Action')=='skip':skipped.append(j['Test'])
 x=dict(name=n,command=cmd,source=source,start=s,end=datetime.datetime.now(datetime.timezone.utc).isoformat(),rc=r.returncode,sha256=hashlib.sha256(b).hexdigest(),passed=passed,failed=failed,skipped=skipped);rows.append(x);(A/'GATES.json').write_text(json.dumps(rows,indent=2)+'\n');print(n,r.returncode,failed,flush=True);return x,b

def go(pat):return ['go','test','./internal/m8/','-json','-run',pat,'-count=1','-p','1','-timeout','10m']
mutations=[
 ('M1-sha-order','internal/m8/console_helper_updates.go','return cmp > 0','return releases[i].SHA256 < releases[j].SHA256',go('^TestHelperReleaseOrderCatalogNewestAndDuplicatePackages$'),b'numeric release order'),
 ('M2-remove-disable','internal/m8/console_helper_updates.js',"return a.eligible===true&&!notNew(a);","return a.eligible===true;",['node','view-service/console-helper-update-regression.js'],b'AssertionError'),
 ('M3-remove-server-guard','internal/m8/helper_update.go','known && cmp <= 0','known && cmp < -1',go('^TestHelperReleaseOrderRejectsWithoutJobOrOffer$'),b'non-new version created offer'),
 ('M4-fold-visible-error','internal/m8/console_helper_updates.go','if err.Error() == "version_not_new" {','if false {',go('^TestHelperReleaseOrderRejectsWithoutJobOrOffer$'),b'Console lost fixed rejection'),
 ('M5-reset-user-selection','internal/m8/console_helper_updates.js','if([...select.options].some(o=>o.value===previous))select.value=previous;','if(false)select.value=previous;',['node','view-service/console-helper-update-regression.js'],b'AssertionError')]
ms=[]
assert subprocess.check_output(['git','status','--porcelain'],cwd=W)==b''
for n,file,old,new,cmd,marker in mutations:
 p=W/file;orig=p.read_bytes();assert old in orig.decode();mut=orig.decode().replace(old,new,1).encode();(A/(n+'.diff')).write_text(''.join(difflib.unified_diff(orig.decode().splitlines(True),mut.decode().splitlines(True),fromfile='a/'+file,tofile='b/'+file)))
 try:
  p.write_bytes(mut)
  if file.endswith('.go'):
   x,b=run(n+'-compile',go('^$'));assert x['rc']==0
  x,b=run(n+'-red',cmd);assert x['rc']!=0 and marker in b and b'panic:' not in b and b'[build failed]' not in b
 finally:p.write_bytes(orig)
 x,b=run(n+'-restored',cmd);assert x['rc']==0
 ms.append(dict(name=n,path=file,original_sha256=hashlib.sha256(orig).hexdigest(),restored_sha256=hashlib.sha256(p.read_bytes()).hexdigest()));(A/'MUTATIONS.json').write_text(json.dumps(ms,indent=2)+'\n')
assert subprocess.check_output(['git','status','--porcelain'],cwd=W)==b''
for n,cmd in [('canonical',['bash','build.sh','--test-only']),('pg-workpulse',['go','test','./cmd/workpulse/','-json','-count=1','-p','1','-timeout','30m']),('m8',['go','test','./internal/m8/','-json','-count=1','-p','1','-timeout','30m']),('browser-all',['python3','tools/run-browser-regressions.py','--receipt',str(A/'browser-receipt.json')]),('strict',['/tmp/coder56solzzc-openspec-1.16.0/node_modules/.bin/openspec','validate','--all','--strict','--no-interactive'])]:
 x,b=run(n,cmd)
 if x['rc']!=0:
  (A/'STOP.json').write_text(json.dumps({'source':source,'gate':n,'rc':x['rc'],'reason':'gate failed; requires review before continuation'},indent=2)+'\n');break
else:(A/'COMPLETE.json').write_text(json.dumps({'source':source,'complete':True},indent=2)+'\n')
