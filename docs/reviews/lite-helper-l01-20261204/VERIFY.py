from pathlib import Path
import hashlib,gzip,json,subprocess,re
p=Path(__file__).resolve().parent;e=p/'evidence';root=p.parents[2]
for r in json.loads((p/'MANIFEST.json').read_text()):
 b=(e/r['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==r['stored_sha256']
 raw=gzip.decompress(b)if r['file'].endswith('.gz')else b
 assert len(raw)==r['raw_bytes'] and hashlib.sha256(raw).hexdigest()==r['raw_sha256']
s=json.loads((e/'SOURCE.json').read_text());run=json.loads((e/'canonical.RUN.json').read_text());assert run['SOURCE']==s['SOURCE']and run['rc']==0 and not run['status_after']
for r in json.loads((e/'profile-results.json').read_text()):assert r['actual']==r['expected']==1521 and r['files']==111 and r['rc']==0
export=json.loads((e/'actual-source-export.json').read_text());assert export['SOURCE']==s['SOURCE'] and export['rc']==0 and export['manifest_profile']=='lite' and not export['private_paths']
install=json.loads((e/'actual-source-install.json').read_text());assert install['SOURCE']==s['SOURCE']and install['rc']==0 and install['current_absent'] and install['private_test_seed_file_removed']
m=json.loads((e/'mutation-final-results.json').read_text());assert len(m)==7 and [r['rc']for r in m]==[1]*6+[0]
assert json.loads((e/'MUTATION-SCOPE.json').read_text())['SOURCE']==s['SOURCE']
assert json.loads((e/'strict-final.RUN.json').read_text())['rc']==0
changed=subprocess.check_output(['git','diff','--name-only','b88b31ac',s['SOURCE']],cwd=root,text=True).splitlines()
assert changed==s['changed'];assert not any(x.endswith(('.go','.sql','.js','.html'))or x=='VERSION'for x in changed)
post=subprocess.check_output(['git','diff','--name-only',s['SOURCE']],cwd=root,text=True).splitlines()+subprocess.check_output(['git','ls-files','--others','--exclude-standard'],cwd=root,text=True).splitlines()
assert all(x.startswith(('docs/','openspec/'))for x in post),post
print('L01_VERIFY_OK artifacts='+str(len(json.loads((p/'MANIFEST.json').read_text())))+' profiles=1521/1521 knives=6_business_red restored=24/0')
