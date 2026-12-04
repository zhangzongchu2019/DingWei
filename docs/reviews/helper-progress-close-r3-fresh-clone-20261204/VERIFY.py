from pathlib import Path
import subprocess,json,hashlib,gzip
D=Path(__file__).resolve().parent;W=D.parents[2]
def git(*a):return subprocess.check_output(['git',*a],cwd=W)
for r in json.loads((D/'MANIFEST.json').read_text()):
 b=(D/r['path']).read_bytes();assert len(b)==r['stored_bytes']and hashlib.sha256(b).hexdigest()==r['stored_sha256'];raw=gzip.decompress(b)if r['gzip']else b;assert len(raw)==r['raw_bytes']and hashlib.sha256(raw).hexdigest()==r['raw_sha256']
 assert git('show','HEAD:'+str((D/r['path']).relative_to(W)))==b
E=D/'evidence';a=json.loads((E/'scoped-audit.json').read_text());assert a['all_existing_raw_log_stanza_count']==7220 and a['raw_missing_from_Git']==a['raw_Git_blob_mismatch']==[]and len(a['own_evidence_checksums'])==9 and all(x['rc']==0 for x in a['own_evidence_checksums'])
for r in json.loads(gzip.decompress((E/'all-raw-log-stanza-Git-blobs.json.gz').read_bytes())):assert git('rev-parse','HEAD:'+r['file']).decode().strip()==r['git_blob']
f=json.loads((E/'fresh-results.json').read_text());assert f['clean']and len(f['results'])==13 and all(x['rc']==0 for x in f['results'])
h=json.loads((E/'historical-report-checksum-chain.json').read_text());assert hashlib.sha256((W/h['exact_original_archive']).read_bytes()).hexdigest()==h['historical_sha256']
assert all(x.startswith('docs/')for x in git('diff','--name-only','71880a9b73de5b81d2b16784541056d8774c3de0','HEAD').decode().splitlines())
subprocess.run(['sha256sum','-c','SHA256SUMS'],cwd=D,check=True,stdout=subprocess.DEVNULL)
print('VERIFY_OK raw7220 Git blobs; fresh clone13 gates; exact libsecret originals and historical report chain; docs only')
