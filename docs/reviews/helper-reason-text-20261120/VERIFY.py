from pathlib import Path
import hashlib,json,subprocess
D=Path(__file__).resolve().parent; E=D/'evidence'; W=D.parents[2]
for line in (D/'SHA256SUMS').read_text().splitlines():
 digest,rel=line.split('  ',1);assert hashlib.sha256((D/rel).read_bytes()).hexdigest()==digest,rel
source=json.loads((E/'SOURCE-BLOBS.json').read_text())
for row in source['files']:
 blob=subprocess.check_output(['git','rev-parse',source['source']+':'+row['path']],cwd=W,text=True).strip();assert blob==row['git_blob'],row['path']
 raw=subprocess.check_output(['git','show',source['source']+':'+row['path']],cwd=W);assert hashlib.sha256(raw).hexdigest()==row['sha256'],row['path']
for path in ['internal','view-service','tools','scripts','go.mod','go.sum','build.sh']:
 expected=subprocess.check_output(['git','rev-parse',source['source']+':'+path],cwd=W,text=True).strip()
 actual=subprocess.check_output(['git','rev-parse','HEAD:'+path],cwd=W,text=True).strip()
 assert expected==actual,'delivered code differs from tested source: '+path
rows=json.loads((E/'GATES.json').read_text());by={r['name']:r for r in rows}
for r in rows:
 assert hashlib.sha256((E/(r['name']+'.log')).read_bytes()).hexdigest()==r['sha256'],r['name']
 assert r['rc']==(1 if r['name'] in ('M1-go-red','M1-browser-red') else 0),r['name']
for name in ['canonical','m8-targeted','m8-full','browser-all','strict']:assert name in by,name
red=(E/'M1-go-red.log').read_text();assert 'missing Chinese Console reason text for' in red and 'download_failed' in red
red=(E/'M1-browser-red.log').read_text();assert 'AssertionError' in red and '原因未知' in red and '升级包下载失败' in red
m=json.loads((E/'MUTATION.json').read_text());assert m['original_sha256']==m['restored_sha256'] and m['both_go_and_browser_business_red']
print('HELPER_REASON_TEXT_VERIFY_OK source='+source['source'])
