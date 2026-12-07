from pathlib import Path
import subprocess,json,hashlib,gzip
D=Path(__file__).resolve().parent
W=Path(subprocess.check_output(['git','rev-parse','--show-toplevel'],cwd=D,text=True).strip())
def git(*a):return subprocess.check_output(['git',*a],cwd=W)
for r in json.loads((D/'MANIFEST.json').read_text()):
 b=(D/r['path']).read_bytes();assert len(b)==r['stored_bytes']and hashlib.sha256(b).hexdigest()==r['stored_sha256'];raw=gzip.decompress(b)if r['gzip']else b;assert len(raw)==r['raw_bytes']and hashlib.sha256(raw).hexdigest()==r['raw_sha256']
 assert git('show','HEAD:'+str((D/r['path']).relative_to(W)))==b
j=json.loads((D/'fresh-clone-results.json').read_text());assert j['clean']and not j['alternates']and len(j['results'])==4 and all(x['rc']==0 for x in j['results'])
b=json.loads((D/'canonical.RUN.json').read_text());assert b['rc']==0 and b['status_after']==''and b['tip']==j['tip']
s=json.loads((D/'scope-audit.json').read_text());assert s['l02_original_manifest_unchanged']and s['l03_entire_report_directory_unchanged']and s['non_document_changes']==[]
# Freeze this completed evidence-only boundary; later product slices are not L02 evidence.
checkpoint='2995607f5592f9ec25d718d8d394ddef42b44672'
subprocess.run(['git','merge-base','--is-ancestor',checkpoint,'HEAD'],cwd=W,check=True)
assert all(x.startswith(('docs/','openspec/'))for x in git('diff','--name-only',s['before'],checkpoint).decode().splitlines())
for r in json.loads((D/'preflight.json').read_text())['l02']['manifest_missing_in_Git']:
 assert hashlib.sha256(git('show','HEAD:'+r['file'])).hexdigest()==r['sha256']
assert json.loads((D/'preflight.json').read_text())['l03']['manifest_missing_in_Git']==[]
subprocess.run(['sha256sum','-c','SHA256SUMS'],cwd=D,check=True,stdout=subprocess.DEVNULL)
print('VERIFY_OK missing27 exact Git blobs, fresh-clone4 gates, build0; frozen docs+openspec boundary 2995607f, original L03 unchanged')
