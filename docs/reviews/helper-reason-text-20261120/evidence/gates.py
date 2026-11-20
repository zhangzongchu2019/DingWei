from pathlib import Path
import subprocess,json,datetime,hashlib,difflib,os
A=Path(__file__).parent;W=Path('/data/ai-dev-data/wt-coder-r63-helper-release-order');e=json.loads((A/'env.json').read_text());source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=W,text=True).strip();e['SOURCE_COMMIT']=source;e['HOME']='/data/hrt56h';e['TMPDIR']='/data/hrt56t'
for k in ['HOME','TMPDIR']:Path(e[k]).mkdir(exist_ok=True)
(A/'SOURCE.json').write_text(json.dumps({'source':source,'tree':subprocess.check_output(['git','rev-parse','HEAD^{tree}'],cwd=W,text=True).strip()},indent=2)+'\n');rows=[]
def run(n,cmd):
 start=datetime.datetime.now(datetime.timezone.utc).isoformat();p=A/(n+'.log')
 with p.open('w') as f:r=subprocess.run(cmd,cwd=W,env=e,stdout=f,stderr=subprocess.STDOUT)
 b=p.read_bytes();x={'name':n,'command':cmd,'source':source,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'rc':r.returncode,'sha256':hashlib.sha256(b).hexdigest(),'passed':[],'failed':[],'skipped':[]}
 for l in b.splitlines():
  try:j=json.loads(l)
  except:continue
  if isinstance(j,dict) and j.get('Test') and j.get('Action') in ('pass','fail','skip'):x[{'pass':'passed','fail':'failed','skip':'skipped'}[j['Action']]].append(j['Test'])
 rows.append(x);(A/'GATES.json').write_text(json.dumps(rows,indent=2)+'\n');print(n,'rc='+str(r.returncode),'failed='+str(x['failed']),flush=True);return x,b

go=['go','test','./internal/m8/','-json','-run','^TestHelperUpdateReasonTextCoversKnownVocabulary$','-count=1','-p','1','-timeout','10m'];browser=['node','view-service/console-helper-update-regression.js']
for n,cmd in [('targeted-green',go),('browser-green',browser)]:
 x,b=run(n,cmd);assert x['rc']==0
p=W/'internal/m8/console_helper_updates.js';orig=p.read_bytes();line=next(l for l in orig.decode().splitlines(True) if l.startswith(' download_failed:'));mut=orig.decode().replace(line,'',1).encode();(A/'M1-delete-download-failed.diff').write_text(''.join(difflib.unified_diff(orig.decode().splitlines(True),mut.decode().splitlines(True),fromfile='a/internal/m8/console_helper_updates.js',tofile='b/internal/m8/console_helper_updates.js')))
try:
 p.write_bytes(mut)
 for n,cmd,marker in [('M1-go-red',go,b'missing Chinese Console reason text for "download_failed"'),('M1-browser-red',browser,b'AssertionError')]:
  x,b=run(n,cmd);assert x['rc']!=0 and (marker in b or marker in b.replace(bytes([92,34]),bytes([34]))) and b'[build failed]' not in b
finally:p.write_bytes(orig)
for n,cmd in [('M1-go-restored',go),('M1-browser-restored',browser)]:
 x,b=run(n,cmd);assert x['rc']==0
(A/'MUTATION.json').write_text(json.dumps({'mutation':'delete download_failed mapping','original_sha256':hashlib.sha256(orig).hexdigest(),'restored_sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'both_go_and_browser_business_red':True},indent=2)+'\n')
assert subprocess.check_output(['git','status','--porcelain'],cwd=W)==b''
for n,cmd in [('canonical',['bash','scripts/run-build-tests.sh']),('m8-targeted',['go','test','./internal/m8/','-json','-run','TestHelperUpdate|TestHelperReleaseOrder|TestConsoleHelper','-count=1','-p','1','-timeout','10m']),('m8-full',['go','test','./internal/m8/','-json','-count=1','-p','1','-timeout','30m']),('browser-all',['python3','tools/run-browser-regressions.py','--receipt',str(A/'browser-receipt.json')]),('strict',['/tmp/coder56solzzc-openspec-1.16.0/node_modules/.bin/openspec','validate','--all','--strict','--no-interactive'])]:
 x,b=run(n,cmd)
 if x['rc']!=0:
  (A/'STOP.json').write_text(json.dumps({'gate':n,'rc':x['rc']},indent=2)+'\n');raise SystemExit(1)
(A/'COMPLETE.json').write_text(json.dumps({'source':source,'complete':True},indent=2)+'\n')
