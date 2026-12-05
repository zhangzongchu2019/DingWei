from pathlib import Path
import subprocess,json,gzip,hashlib,collections
D=Path(__file__).resolve().parent;W=D.parents[2];E=D/'evidence'
def git(*a):return subprocess.check_output(['git','-C',str(W),*a])
def data(name):
 p=E/name
 if not p.exists():p=E/(name+'.gz')
 b=p.read_bytes();return gzip.decompress(b)if p.suffix=='.gz'else b
def j(name):return json.loads(data(name))
def events(name):
 out=[]
 for line in data(name+'.log').decode().splitlines():
  try:out.append(json.loads(line))
  except ValueError:pass
 return out
for r in json.loads((D/'MANIFEST.json').read_text()):
 b=(D/r['path']).read_bytes();assert len(b)==r['stored_bytes']and hashlib.sha256(b).hexdigest()==r['stored_sha256'];a=gzip.decompress(b)if r['gzip']else b;assert len(a)==r['raw_bytes']and hashlib.sha256(a).hexdigest()==r['raw_sha256']
for line in(D/'SHA256SUMS').read_text().splitlines():
 h,p=line.split('  ',1);assert hashlib.sha256((D/p).read_bytes()).hexdigest()==h,p
s=j('SOURCE.json')['SOURCE'];main='c3423c47eb96ea5a8cce83d4105c3cddf7793b6c';f='internal/m8/external_send_test.go'
assert git('show','-s','--format=%P',s).decode().strip()==main
assert git('diff','--name-only',main,s).decode().splitlines()==[f]
assert git('rev-parse',s+'^{tree}').decode().strip()==j('SOURCE.json')['tree']
name='func TestExternalCapabilitySurvivesDirectoryOutageWithoutLegacyFallback'
tails=[]
for ref in [main,s]:
 text=git('show',ref+':'+f).decode();part=text[text.index(name):text.index('\ntype externalFactJournal')];tails.append(part[part.index('\tw.send('):])
assert tails[0]==tails[1];assert hashlib.sha256(tails[0].encode()).hexdigest()==j('business-assertion-parity.json')['tail_sha256']
target='TestExternalCapabilitySurvivesDirectoryOutageWithoutLegacyFallback'
for name in ['baseline-race-three','fixed-race-three','knife-restore-old-fixture','knife-setup-after-ws','knife-fault-disabled','restored-external-family-race-three']:
 row=j(name+'.RUN.json');rs=events(name);c=collections.Counter(r['Action']for r in rs if r.get('Test')==target and r['Action']in['run','pass','fail','skip']);assert c['run']==3 and c['skip']==0,name
 text=data(name+'.log').decode();assert 'build failed'not in text
 if name in ['baseline-race-three','knife-restore-old-fixture']:assert row['rc']==1 and c['fail']>=1 and 'WARNING: DATA RACE'in text
 elif name in ['fixed-race-three','restored-external-family-race-three']:assert row['rc']==0 and c['pass']==3 and c['fail']==0 and 'WARNING: DATA RACE'not in text
 else:
  assert row['rc']==1 and c['fail']==3
  assert ('EXT_CAP_OUTAGE_PROXY_MUST_PRECEDE_WS'if name=='knife-setup-after-ws'else'outage failed open')in text
for name in ['fixed-race-three','restored-external-family-race-three','canonical','m8-complete','strict']:
 row=j(name+'.RUN.json');assert row['SOURCE']==s and row['rc']==0
row=j('m8-complete.RUN.json');assert '-run'not in row['cmd']and '-race'not in row['cmd'];assert any(r['Action']=='pass'and 'Test'not in r for r in events('m8-complete'))
for r in j('mutation-product-parity.json'):assert r['SOURCE']==s and r['non_test_blobs_identical']and r['checked_blobs']==3862 and r['changed_files']==[f]
for r in j('L03-fixed-coordinates.json'):
 b=git('show',r['commit']+':'+r['path']);copied=data(r['stored_file']);stored=(E/r['stored_file']).read_bytes();assert b==stored;assert hashlib.sha256(b).hexdigest()==r['stored_sha256'];raw=gzip.decompress(b)if r['path'].endswith('.gz')else b;assert hashlib.sha256(raw).hexdigest()==r['raw_sha256'];assert git('rev-parse',r['commit']+':'+r['path']).decode().strip()==r['blob']
print('VERIFY_OK source test-only; original business tail; exact-three/race/named knives; original L03 Git objects; lossless raw/stored SHA')
