from pathlib import Path
import hashlib,gzip,json,subprocess
p=Path(__file__).resolve().parent;e=p/'evidence';root=p.parents[2]
def read(name):
 path=e/name
 return json.loads(path.read_bytes() if path.is_file() else gzip.decompress((e/(name+'.gz')).read_bytes()))
manifest=json.loads((p/'MANIFEST.json').read_text())
assert set(x['file']for x in manifest)==set(x.name for x in e.iterdir())
for r in manifest:
 b=(e/r['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==r['stored_sha256']
 raw=gzip.decompress(b)if r['file'].endswith('.gz')else b
 assert len(raw)==r['raw_bytes']and hashlib.sha256(raw).hexdigest()==r['raw_sha256']
s=read('SOURCE.json');run=read('canonical.RUN.json');assert run['SOURCE']==s['SOURCE']and run['rc']==0 and not run['status_after']
profiles=read('profile-results.json');assert len(profiles)==2 and all(x['actual']==x['expected']and x['files']==114 and x['rc']==0 for x in profiles)
for name in ('browser-final-chromium','browser-final-webkit','strict'):
 r=read(name+'.RUN.json');assert r['rc']==0 and r['SOURCE']==s['SOURCE']and not r['status_after']
m=read('mutation-results.json');assert len(m)==9 and all(x['business_red']and x['rc']==1 for x in m[:-1])and m[-1]['rc']==0
assert read('actual-source-export.json')['SOURCE']==s['SOURCE']and read('actual-source-export.json')['rc']==0
changed=subprocess.check_output(['git','diff','--name-only',s['parent'],s['SOURCE']],cwd=root,text=True).splitlines();assert changed==s['changed'];assert not any(x.endswith(('.go','.sql'))or x=='VERSION'for x in changed)
# Freeze the L02 publication boundary; later L03/main changes are not L02 evidence.
checkpoint='4f836b667bb65dc1780a551565ea811c10b4d79c'
subprocess.run(['git','merge-base','--is-ancestor',checkpoint,'HEAD'],cwd=root,check=True)
post=subprocess.check_output(['git','diff','--name-only',s['SOURCE'],checkpoint],cwd=root,text=True).splitlines();assert all(x.startswith(('docs/','openspec/'))for x in post),post
for r in manifest:
 rel=str((e/r['file']).relative_to(root))
 assert subprocess.check_output(['git','show','HEAD:'+rel],cwd=root)==(e/r['file']).read_bytes(),rel
print('L02_VERIFY_OK artifacts='+str(len(manifest))+' profiles='+str(profiles[0]['actual'])+'/profile files=114 knives=8_business_red restored=43/0')
