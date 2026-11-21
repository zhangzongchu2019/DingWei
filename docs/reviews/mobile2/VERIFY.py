#!/usr/bin/env python3
"""Verify committed source pins, complete gate receipts and exact evidence hashes."""
from pathlib import Path
import gzip,hashlib,json,re,struct,subprocess
D=Path(__file__).resolve().parent
W=D.parents[2]
# In the repository this file is docs/reviews/mobile2/VERIFY.py.
assert (W/'.git').exists(), 'run the Git version of this verifier'
def git(*args):return subprocess.check_output(['git',*args],cwd=W,text=True).strip()
def sha(b):return hashlib.sha256(b).hexdigest()
m=json.loads((D/'MANIFEST.json').read_text());F=m['source'];B=m['base'];E=D/'evidence'
assert git('merge-base','--is-ancestor',B,F)==''
assert git('rev-parse',F+'^{tree}')==m['source_tree']
assert git('rev-parse',m['drawer_first']+'^')==B
assert git('diff-tree','--no-commit-id','--name-only','-r',m['drawer_first'])=='internal/m8/console_auth.go'
for p,h in m['sources'].items():assert sha((W/p).read_bytes())==h,p
assert not git('diff','--name-only',F,'HEAD','--','internal','view-service','tools','scripts','VERSION')
assert not git('diff','--name-only',B,'HEAD','--','VERSION','internal/version','tools/sessionhelper','view-service/md-render-core.js')
# Every implementation commit must be separate from tests. Documentation is independent.
product={'internal/m8/console_auth.go','view-service/renderer-canary-sse.html'}
for c in git('rev-list','--reverse',B+'..'+F).splitlines():
 paths=git('diff-tree','--no-commit-id','--name-only','-r',c).splitlines()
 assert not (any(p in product for p in paths) and any(p.startswith('view-service/') and p not in product for p in paths)),c
checks=0
for line in (D/'SHA256SUMS').read_text().splitlines():
 h,p=line.split('  ',1);assert sha((D/p).read_bytes())==h,p;checks+=1
for n in ['canonical','m8','browser','webkit','r15-webkit','r15-mutations','strict']:
 j=json.loads((E/'gates'/(n+'.json')).read_text());raw=gzip.decompress((E/'gates'/(n+'.log.gz')).read_bytes())
 assert j['source']==F and j['rc']==0 and j['dirty_status']==[],n
 assert sha(raw)==j['sha256'],n
canonical=gzip.decompress((E/'gates/canonical.log.gz').read_bytes()).decode()
assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in canonical
# The required browser receipt contains exactly the registry, with no suite selection.
src=(W/'tools/run-browser-regressions.py').read_text();names=re.findall(r'^    \("([^"]+)", "(?:node|python3)", ROOT /',src,re.M)
r=(E/'gates/browser.receipt').read_text();actual=dict(re.findall(r'^suite\.([^.]+)\.rc=(-?\d+)$',r,re.M))
assert set(actual)==set(names) and len(actual)==len(names),(len(actual),len(names))
assert all(v=='0' for v in actual.values()) and '\naggregate_rc=0\n' in r
cmd=json.loads((E/'gates/browser.json').read_text())['command'];assert cmd[:2]==['python3','tools/run-browser-regressions.py'] and len(cmd)==4
assert 'ENGINE=webkit VERSION=' in gzip.decompress((E/'gates/webkit.log.gz').read_bytes()).decode()
assert 'passed=38 failed=0 mutation=none' in gzip.decompress((E/'gates/webkit.log.gz').read_bytes()).decode()
assert 'short_page_gestures=wheel,touch,empty tap_does_not_page=true' in gzip.decompress((E/'gates/r15-webkit.log.gz').read_bytes()).decode()
ks=json.loads((E/'knives/summary.json').read_text());assert len(ks)==30
for k in ks:
 name='knife-'+k['engine']+'-'+k['name'];j=json.loads((E/'knives'/(name+'.json')).read_text());raw=gzip.decompress((E/'knives'/(name+'.log.gz')).read_bytes())
 assert k['business_red'] and k['source']==F and k['rc']==1 and j['rc']==1 and sha(raw)==j['sha256'] and k['expected'] in raw.decode(),name
r15=gzip.decompress((E/'gates/r15-mutations.log.gz').read_bytes()).decode();assert len(re.findall(r'^PASS mutant=',r15,re.M))==6
standalone=json.loads((E/'drawer-standalone/summary.json').read_text())
assert standalone['product_commit']==m['drawer_first'] and standalone['positive_rc']==0 and standalone['viewport']=={'width':393,'height':852,'dpr':3} and standalone['engine']=='webkit'
assert standalone['console_blob']==git('rev-parse',m['drawer_first']+':internal/m8/console_auth.go')
assert standalone['registered_test_sha256']==sha((W/'view-service/console-mobile-regression.js').read_bytes())
for k in standalone['mutations']:
 name='drawer-standalone-'+k['name'];raw=gzip.decompress((E/'drawer-standalone'/(name+'.log.gz')).read_bytes());j=json.loads((E/'drawer-standalone'/(name+'.json')).read_text())
 assert k['business_red'] and j['rc']==k['rc']==1 and k['expected'] in raw.decode() and sha(raw)==j['sha256']
j=json.loads((E/'drawer-standalone/drawer-standalone-positive.json').read_text());raw=gzip.decompress((E/'drawer-standalone/drawer-standalone-positive.log.gz').read_bytes())
assert j['rc']==0 and sha(raw)==j['sha256'] and all(x in raw for x in [b'ENGINE=webkit VERSION=26.0',b'STANDALONE_WIDTH_PASS',b'STANDALONE_CLOSE_PASS',b'STANDALONE_MASK_PASS'])
actions=json.loads((E/'actions/assertions.json').read_text())
assert sha(gzip.decompress((D/actions['diff_gzip']).read_bytes()))==actions['diff_uncompressed_sha256']
for a in actions['suites']:
 path='view-service/'+a['suite'];old=subprocess.check_output(['git','show',B+':'+path],cwd=W);new=(W/path).read_bytes();old=b'\n'.join(l for l in old.splitlines() if b'assert' in l);new=b'\n'.join(l for l in new.splitlines() if b'assert' in l);assert old==new and sha(old)==a['assertion_lines_sha256']
public=json.loads((E/'gates/PUBLIC_ENV.json').read_text());assert public['SOURCE_COMMIT']==F and public['HUB_TEST_PG_STRICT']=='1'
imgs=json.loads((E/'visual/images.json').read_text())
for j in imgs:
 b=(E/j['path']).read_bytes();w,h=struct.unpack('>II',b[16:24]);assert min(w,h)>=64 and [w,h]==[j['width'],j['height']] and sha(b)==j['sha256']
pc=json.loads((E/'visual/pixel-compare.json').read_text());assert len(pc)==4
for j in pc:assert j['changed_pixels']==0 and j['png_identical'] and (E/j['before']).read_bytes()==(E/j['after']).read_bytes(),j['page']
repeat=json.loads((E/'pc-stable-repeat/summary.json').read_text());assert all(j['repeat_png_identical'] and j['previous_sha256']==j['repeat_sha256'] for j in repeat)
print(f'VERIFY_OK source={F} evidence={checks} browser_suites={len(actual)} mobile_knives={len(ks)} r15_knives=6 png={len(imgs)} pc_pairs=4')
