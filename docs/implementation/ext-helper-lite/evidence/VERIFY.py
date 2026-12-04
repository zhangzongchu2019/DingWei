from pathlib import Path
import hashlib,json,gzip
p=Path(__file__).resolve().parent
for row in json.loads((p/'MANIFEST.json').read_text()):
 b=(p/row['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==row['stored_sha256']
 raw=gzip.decompress(b) if row['file'].endswith('.gz') else b
 assert hashlib.sha256(raw).hexdigest()==row['raw_sha256'] and len(raw)==row['raw_bytes']
for name in ('canonical.RUN.json','strict-final.RUN.json','structure-check.json'):
 assert json.loads((p/name).read_text())['rc']==0
assert json.loads((p/'canonical-source.json').read_text())['non_docs_diff']==''
r=json.loads((p/'helper-results.json').read_text());assert len(r)==2 and all(x['rc']==0 for x in r)
b=json.loads((p.parent/'BUDGET.json').read_text())
for src,pair in b['source_rows'].items():
 assert [sum(a.get(src,[0,0])[i] for a in b['allocation'].values()) for i in range(2)]==pair
assert [sum(t[i] for t in b['cut_totals'].values()) for i in range(2)]==b['total']==[31.5,53.5]
print('VERIFY_OK artifacts='+str(len(json.loads((p/'MANIFEST.json').read_text())))+' cuts=8 total=31.5..53.5')
