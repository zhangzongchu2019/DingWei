from pathlib import Path,PurePosixPath
import hashlib,json,gzip,subprocess,sys
D=Path(__file__).resolve().parent;R=D.parents[2];REL=D.relative_to(R).as_posix();SOURCE='e10a7dbbfb1ff52b021a06af5cf18084efa4c742';BASE='1b267b16f757c103fb190484d49205fb610ae37d';TASKS='openspec/changes/ext-helper-lite-l05b/tasks.md'
def git(*args):return subprocess.check_output(['git',*args],cwd=R)
def sha(b):return hashlib.sha256(b).hexdigest()
def safe(s):
 p=PurePosixPath(s);assert not p.is_absolute() and '..' not in p.parts;return p.as_posix()
rows=json.loads((D/'MANIFEST.json').read_text())['files'];names={r['path'] for r in rows};actual={p.relative_to(D).as_posix() for p in D.rglob('*') if p.is_file()};assert len(names)==len(rows) and actual==names|{'MANIFEST.json','SHA256SUMS'}
for r in rows:
 b=(D/safe(r['path'])).read_bytes();assert sha(b)==r['sha256'] and len(b)==r['bytes'],r['path']
subprocess.run(['sha256sum','--strict','-c','SHA256SUMS'],cwd=D,check=True,stdout=subprocess.DEVNULL)
for r in json.loads((D/'RAW-LOGS.json').read_text()):
 b=gzip.decompress((D/safe(r['path'])).read_bytes());assert sha(b)==r['raw_sha256'] and len(b)==r['raw_bytes']
for a,b in [(BASE,SOURCE),(SOURCE,'HEAD')]:subprocess.run(['git','merge-base','--is-ancestor',a,b],cwd=R,check=True)
scope=json.loads((D/'SOURCE-SCOPE.json').read_text());assert git('rev-parse',SOURCE+'^{tree}').decode().strip()==scope['tree'];assert git('diff','--name-only',BASE,SOURCE).decode().splitlines()==scope['changed']
changed=git('diff','--name-only',SOURCE,'HEAD').decode().splitlines();assert all(n.startswith(REL+'/') or n==TASKS for n in changed),changed
baseline=git('show',SOURCE+':internal/m8/assets/lite-readonly-view.js').decode();cuts={r[0]:r for r in json.loads((D/'probes/CUTS.json').read_text())};mutants=json.loads((D/'evidence/MUTANTS.json').read_text());assert len(mutants)==26 and sum(bool(x['assertion']) for x in mutants)==22 and all(x['valid'] for x in mutants)
for x in mutants:
 if x['name'] in cuts:
  _,old,new,want=cuts[x['name']];assert baseline.count(old)==1;b=baseline.replace(old,new).encode();assert x['assertion']==want and x['rc']==1
 else:b=baseline.encode();assert x['rc']==0
 assert sha(b)==x['script_sha256']
if '--working' not in sys.argv:
 assert changed
 for n in actual:assert git('show','HEAD:'+REL+'/'+n)==(D/n).read_bytes(),n
print('VERIFY_PASS manifest=%d sha=%d raw_logs=PASS scope=PASS mutants22=PASS git_blobs=%s'%(len(rows),len(rows)+1,'SKIP_WORKING' if '--working' in sys.argv else 'PASS'))
