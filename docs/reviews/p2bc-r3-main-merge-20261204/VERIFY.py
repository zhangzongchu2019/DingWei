from pathlib import Path
import json,gzip,hashlib,subprocess
D=Path(__file__).resolve().parent; W=D.parents[2]
for r in json.loads((D/'MANIFEST.json').read_text()):
 b=(D/r['path']).read_bytes();assert len(b)==r['stored_bytes']and hashlib.sha256(b).hexdigest()==r['stored_sha256'];a=gzip.decompress(b)if r['gzip']else b;assert len(a)==r['raw_bytes']and hashlib.sha256(a).hexdigest()==r['raw_sha256']
for line in(D/'SHA256SUMS').read_text().splitlines():
 h,p=line.split('  ',1);assert hashlib.sha256((D/p).read_bytes()).hexdigest()==h,p
m=json.loads((D/'evidence/MERGE.json').read_text());s=m['p2bc']['merge_source']
def git(*a):return subprocess.check_output(['git','-C',str(W),*a],text=True).strip()
assert git('show','-s','--format=%P',s)==m['p2bc']['parents'];assert git('rev-parse',s+'^{tree}')==m['p2bc']['tree']==m['p2bc']['predicted_merge_tree']
for r in json.loads((D/'evidence/F4-merge-parity.json').read_text()):assert r['identical']and git('rev-parse',s+':'+r['file'])==r['F4_source_blob']==r['merge_blob']
assert subprocess.run(['git','-C',str(W),'merge-base','--is-ancestor',m['target_main'],s]).returncode==0
rows=json.loads((D/'evidence/gate-results.json').read_text());assert len(rows)==10 and all(r['SOURCE']==s and r['rc']==0 for r in rows)
assert 'engine\":\"webkit' in gzip.decompress((D/'evidence/inbox-lag-explicit-webkit.log.gz').read_bytes()).decode()
print('VERIFY_OK lossless raw/stored SHA; merge parents/tree; F4 parity')
