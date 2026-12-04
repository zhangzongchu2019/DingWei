from pathlib import Path
import json,hashlib,gzip
D=Path(__file__).resolve().parent
items=json.loads((D/'MANIFEST.json').read_text())
for x in items:
 p=D/x['file'];b=p.read_bytes();b=gzip.decompress(b) if p.suffix=='.gz' else b
 assert len(b)==x['raw_bytes'] and hashlib.sha256(b).hexdigest()==x['raw_sha256'],p
r=json.loads((D/'raw/exact-baseline-results.json').read_text());assert [x['rc'] for x in r]==[1,1,0,0]
for x in r:
 t=gzip.decompress((D/('raw/'+x['label']+'.log.gz')).read_bytes()).decode();a=json.loads(next(l for l in t.splitlines() if l.startswith('{"engine"')))
 assert (a['pass'],a['fail'])==((15,1) if x['rc'] else (16,0))
 if x['rc']:assert 'SU1 mobile help install and update remain hittable together' in t
assert [x['rc'] for x in json.loads((D/'raw/reused-layout/exact-baseline-results.json').read_text())]==[2,0]
p=json.loads((D/'raw/script-byte-proof.json').read_text());assert all(len(set(v.values()))==1 for v in p.values())
assert json.loads((D/'raw/CLASSIFICATION.json').read_text())['no_new_product_change']
print('VERIFY_OK',len(items),'artifacts; Safari parent1/1 r71=0/0; PWA parent2 r71=0; inherited/r71-fixed')

assert json.loads((D/'raw/strict-docs.RUN.json').read_text())['rc']==0
assert json.loads((D/'raw/scope-proof.json').read_text())['only_docs_spec_changes']

c=json.loads((D/'raw/CLEANUP.json').read_text());assert c['all_absent'] and c['fetch_rc']==0 and not c['cwd_occupied'];assert all(not x['status'] and not x['remote_to_HEAD'] for x in c['checks'])
