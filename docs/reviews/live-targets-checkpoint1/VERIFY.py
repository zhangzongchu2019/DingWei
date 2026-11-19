#!/usr/bin/env python3
import gzip, hashlib, json, pathlib, subprocess
D=pathlib.Path(__file__).resolve().parent
R=D.parents[2]
E=D/'evidence'
for line in (D/'SHA256SUMS').read_text().splitlines():
 expected,relative=line.split('  ',1)
 assert hashlib.sha256((R/relative).read_bytes()).hexdigest()==expected,relative
for item in json.loads((E/'RAW-MANIFEST.json').read_text()):
 raw=gzip.decompress((E/item['file']).read_bytes())
 assert len(raw)==item['raw_bytes'] and hashlib.sha256(raw).hexdigest()==item['raw_sha256'],item['file']
records=json.loads((E/'checkpoint1-gates.json').read_text())
assert records[0]['name']=='policy3' and records[0]['rc']==0 and len(records[0]['pass'])==24
assert records[1]['name']=='migration3' and records[1]['rc']==0 and len(records[1]['pass'])==138
mutations=json.loads((E/'checkpoint1-mutations.json').read_text())
assert len(mutations)==6
source=json.loads((E/'environment.json').read_text())['source']
blob=subprocess.check_output(['git','show',source+':internal/consenttargets/store.go'],cwd=R)
original=hashlib.sha256(blob).hexdigest()
for item in mutations:
 assert item['original_sha256']==item['restored_sha256']==original
 negative=next(v for v in records if v['name']==item['name'])
 restored=next(v for v in records if v['name']==item['name']+'-restored')
 assert negative['rc']!=0 and negative['fail'] and not negative['build_failed']
 assert restored['rc']==0
 for v in [negative,restored]:
  raw=gzip.decompress((E/(v['name']+'.jsonl.gz')).read_bytes())
  assert hashlib.sha256(raw).hexdigest()==v['sha256']
print('LIVE_TARGETS_CHECKPOINT1_VERIFY_OK source='+source+' mutations=6 final_policy3=24 final_migration3=138; runtime_not_yet_wired')
