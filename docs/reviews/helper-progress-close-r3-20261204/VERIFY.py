from pathlib import Path
import json,hashlib,gzip,re,subprocess
p=Path(__file__).resolve().parent;e=p/'evidence'
for x in json.loads((p/'MANIFEST.json').read_text()):
 b=(e/x['file']).read_bytes();raw=gzip.decompress(b)if x['file'].endswith('.gz')else b;assert len(b)==x['stored_bytes']and hashlib.sha256(b).hexdigest()==x['stored_sha256'];assert len(raw)==x['raw_bytes']and hashlib.sha256(raw).hexdigest()==x['raw_sha256']
def raw(n):return(e/n).read_bytes()if(e/n).exists()else gzip.decompress((e/(n+'.gz')).read_bytes())
def read(n):return json.loads(raw(n))
s=read('SOURCE.json')['SOURCE'];assert read('SOURCE.json')['test_only']and read('SOURCE.json')['original_deadline_assertion_unchanged']
for n in ['canonical','browser-full','strict']:assert read(n+'.RUN.json')['SOURCE']==s
assert read('canonical.RUN.json')['rc']==read('strict.RUN.json')['rc']==0
r=raw('browser-full.receipt.json').decode();rcs={n:int(v)for n,v in re.findall(r'^suite\.(\w+)\.rc=(-?\d+)$',r,re.M)};names=re.findall(r'^=== browser suite: (\w+) ===$',raw('browser-full.log').decode(),re.M);assert len(rcs)==len(names)==96 and len(set(names))==96 and set(names)==set(rcs);assert 'commit_sha='+s+'\n'in r;assert int(re.search(r'^aggregate_rc=(\d+)$',r,re.M).group(1))==read('browser-full.RUN.json')['rc']
m=read('mutation-results.json');assert len(m)==6 and all(x['business_red']for x in m[:3])and all(x['named_null_failure_without_typeerror']for x in m[3:5])and m[-1]['rc']==0
assert len(read('F6-fixed-coordinates.json')['references'])==6
repo=Path(subprocess.check_output(['git','rev-parse','--show-toplevel'],cwd=p,text=True).strip())
meta=read('SOURCE.json');expected={'view-service/inbox-lag-probe-assertions.js','view-service/inbox-lag-probe-assertions.test.js','view-service/inbox-lag-regression.js','view-service/test_inbox_lag_resource.py'}
assert set(subprocess.check_output(['git','diff','--name-only',meta['parent']+'..'+s],cwd=repo,text=True).splitlines())==expected
for x in read('product-unchanged.json')['objects']:assert subprocess.check_output(['git','rev-parse',s+':'+x['path']],cwd=repo,text=True).strip()==x['original_product_object']==x['SOURCE_object']
old=subprocess.check_output(['git','show',meta['parent']+':view-service/inbox-lag-regression.js'],cwd=repo,text=True);new=subprocess.check_output(['git','show',s+':view-service/inbox-lag-regression.js'],cwd=repo,text=True)
old_asserts={l.strip()for l in old.splitlines()if re.search(r'\bassert[.(]',l)};new_asserts={l.strip()for l in new.splitlines()if re.search(r'\bassert[.(]',l)};assert old_asserts and old_asserts<=new_asserts

for x in read('F6-fixed-coordinates.json')['references']:
 b=subprocess.check_output(['git','show',x['commit']+':'+x['file']],cwd=repo);assert len(b)==x['bytes']and hashlib.sha256(b).hexdigest()==x['sha256'];assert subprocess.check_output(['git','rev-parse',x['commit']+':'+x['file']],cwd=repo,text=True).strip()==x['git_blob']
for x in m[:3]:
 t=raw(x['name']+'.log').decode();assert x['oracle']in t and 'AssertionError'in t and 'SyntaxError'not in t
for x in m[3:5]:
 t=raw(x['name']+'.log').decode();assert 'HPC_PROJECTION_RECORD_REQUIRED'in t and'TypeError'not in t

subprocess.run(['sha256sum','-c','SHA256SUMS'],cwd=p,check=True,stdout=subprocess.DEVNULL);print('VERIFY_OK artifacts='+str(len(json.loads((p/'MANIFEST.json').read_text())))+' SOURCE='+s)
