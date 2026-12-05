from pathlib import Path
import subprocess,json,hashlib,gzip
D=Path(__file__).resolve().parent;R=D.parents[2];E=D/'raw';A='24b058e1974416d98e5b90ea5c3b44ef091d1e73';B='29657998e3a69abebd4da691dea9455948b5aa39';BS='3b8bd09f33403c02d8b4ca41b31465daddf8903f';BEFORE='5ae74bd02fc56397e157b54858503328af76eda8'
def git(*args):return subprocess.check_output(['git',*args],cwd=R)
def sha(b):return hashlib.sha256(b).hexdigest()
def read(name):
 p=E/name
 return p.read_bytes()if p.exists()else gzip.decompress((E/(name+'.gz')).read_bytes())
m=json.loads((D/'MANIFEST.json').read_text())
for row in m:
 p=D/row['path'];assert D in p.resolve().parents
 b=p.read_bytes();assert sha(b)==row['sha256'];raw=gzip.decompress(b)if row['gzip']else b;assert sha(raw)==row['original_sha256']
for line in(D/'SHA256SUMS').read_text().splitlines():
 h,name=line.split('  ',1);assert sha((D/name).read_bytes())==h,name
script='view-service/console-pwa-layout-regression.js';assert len({git('rev-parse',x+':'+script)for x in [A,'5c1c9cc6',BS,B]})==1
assert git('diff','--name-only',A,'5c1c9cc6').decode().splitlines()==['tools/run-browser-regressions.py']
subprocess.check_call(['git','merge-base','--is-ancestor',BS,B],cwd=R)
for path in git('diff','--name-only',BS,B).decode().splitlines():assert path.startswith(('docs/','openspec/')),path
for path in git('diff','--name-only',BEFORE).decode().splitlines()+git('ls-files','--others','--exclude-standard').decode().splitlines():assert path.startswith(('docs/','openspec/')),path
for path in ['internal/m8/console_pwa.go','internal/m8/console_pwa_test.go']:assert git('rev-parse','HEAD:'+path)==git('rev-parse',BS+':'+path)
rows=json.loads(read('exact-baseline-results.json'));assert len(rows)==2 and [x['rc']for x in rows]==[2,0]and[rows[0]['tested_tip'],rows[1]['tested_tip']]==[A,B]
assert all(x['source_status_after']==''for x in rows)and rows[1]['product_SOURCE']==BS
red=read('A-parent24.log');assert b'AssertionError'in red and b"'fixed' !== 'static'"in red
assert read('B-r71-frozen296.log').count(b'PASS pwa-layout')==4
j=json.loads(read('CLASSIFICATION.json'));assert j['classification']=='基线既有、r71 已修'and j['is_R2_introduced_regression']is False and j['new_product_change']is False
assert json.loads(read('strict-docs.RUN.json'))['rc']==0
cleanup=json.loads(read('CLEANUP.json'));assert cleanup['all_absent']and cleanup['cwd_occupied']==cleanup['cwd_permission_failures']==[]
assert all(x['status']==x['ignored']==x['remote_to_HEAD']==''for x in cleanup['checks'])
assert json.loads(read('strict-cleanup-tail.RUN.json'))['rc']==0
print('VERIFY_OK',len(m),'artifacts; exact parent2/r71-296(source3b)0, script identical, layout inherited/r71-fixed, docs-only change, existing cb36 state explicit')
