from pathlib import Path
import hashlib,json,subprocess
D=Path(__file__).resolve().parent; W=D.parents[2]
def sha(b):return hashlib.sha256(b).hexdigest()
def git(*a):return subprocess.check_output(['git',*a],cwd=W)
for r in json.loads((D/'MANIFEST.json').read_text()):
 b=(D/r['path']).read_bytes();assert len(b)==r['size']and sha(b)==r['sha256'],r['path']
 assert git('show','HEAD:'+str((D/r['path']).relative_to(W)))==b
 assert git('show',':'+str((D/r['path']).relative_to(W)))==b
old=W/'docs/reviews/helper-progress-close-r2-followup-20261204'
for r in json.loads((old/'MANIFEST.json').read_text()):
 b=(old/r['path']).read_bytes();assert len(b)==r['size']and sha(b)==r['sha256'],r['path']
for line in (old/'SHA256SUMS').read_text().splitlines():
 h,p=line.split('  ',1);assert sha((old/p).read_bytes())==h,p
for r in json.loads((D/'evidence/restored-files.json').read_text())['files']:
 b=(W/r['path']).read_bytes();assert sha(b)==r['sha256']and len(b)==r['size']
 assert git('show',':'+r['path'])==b
 assert git('show','HEAD:'+r['path'])==b
assert b'FileNotFoundError'in (D/'evidence/before-verify.log').read_bytes()
assert b'DEPENDENCY_AUDIT_OK'in (D/'evidence/after-verify.log').read_bytes()
print('VERIFY_OK original272 manifest/SHA, two exact restored blobs tracked in index and HEAD; original failure retained')
