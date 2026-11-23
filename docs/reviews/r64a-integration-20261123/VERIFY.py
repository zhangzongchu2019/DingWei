"""本地验证集成证据；不访问生产，不代表独立验收。"""
from pathlib import Path
import gzip,hashlib,json,re,subprocess
root=Path(__file__).resolve().parent;repo=root.parents[2];ev=root/'evidence'
for line in (root/'SHA256SUMS').read_text().splitlines():
 digest,name=line.split('  ',1);assert hashlib.sha256((root/name).read_bytes()).hexdigest()==digest,name
get=lambda name:json.loads((ev/name).read_text())
rows=get('GATES.json');assert len(rows)==4 and all(r['rc']==0 for r in rows)
assert get('BROWSER.json')['rc']==0
receipt=(ev/'browser.receipt').read_text();cases=re.findall(r'^suite\.([^=]+)\.rc=(\d+)$',receipt,re.M);assert len(cases)==59 and all(rc=='0' for _,rc in cases);assert 'aggregate_rc=0' in receipt
merges=get('MERGES.json');assert not merges['shared_changed_files'];assert not merges['ui_equal_frozen_mobile'];assert merges['helper_rework_excluded'];assert merges['version']=='0.2.3.43';assert not merges['unchanged_version_build_deps_helper']
for sha in merges['frozen_inputs']+[merges['base']]:subprocess.run(['git','merge-base','--is-ancestor',sha,'HEAD'],cwd=repo,check=True)
for name,digest in merges['source_sha256'].items():assert hashlib.sha256((repo/name).read_bytes()).hexdigest()==digest,name
matrix=get('WEBKIT.json');assert len(matrix)==23
assert all(r['rc']==r['expected'] for r in matrix);knives=[r for r in matrix if r.get('business_red')];assert len(knives)==19 and all(r['engine']==['ENGINE=webkit VERSION=26.6'] for r in knives)
assert all(r['rc']==0 for r in get('SCROLL_CONTROLS.json'))
for row in get('SCROLL_TIMING.json'):
 assert row['rc']==1
 assert row['timing'][0]['immediate']['scrollTop']==0 and row['timing'][0]['settled']['scrollTop']>0
assert '59 passed, 0 failed' in gzip.open(ev/'openspec-strict.log.gz','rt').read()
print('R64A_INT_EVIDENCE_OK merges=2 canonical+PG=4 browser=59/59 WebKit=19_business_red strict=59/0; first-log limitation preserved')
