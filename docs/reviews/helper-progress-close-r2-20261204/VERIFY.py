from pathlib import Path
import hashlib,json,gzip,re,subprocess
D=Path(__file__).resolve().parent
R=D.parents[2]
SOURCE='5c1c9cc6b69fc14fa307ec290664842548d93898'
def git(*args):return subprocess.check_output(['git',*args],cwd=R)
def sha(data):return hashlib.sha256(data).hexdigest()
manifest=json.loads((D/'MANIFEST.json').read_text())
for item in manifest:
    p=D/item['path'];b=p.read_bytes()
    assert sha(b)==item['sha256'],p
    original=gzip.decompress(b) if item['gzip'] else b
    assert sha(original)==item['original_sha256'],p
old=D/'evidence/original-0036'
for name,item in json.loads((old/'ORIGINAL-HASHES.json').read_text()).items():
    p=old/name
    b=gzip.decompress((old/(name+'.gz')).read_bytes()) if name.endswith('.log') else p.read_bytes()
    assert len(b)==item['size'] and sha(b)==item['sha256'],name
for line in (D/'SHA256SUMS').read_text().splitlines():
    digest,name=line.split('  ',1)
    assert sha((D/name).read_bytes())==digest,name
assert git('rev-parse',SOURCE+'^').decode().strip()=='24b058e1974416d98e5b90ea5c3b44ef091d1e73'
assert git('diff','--name-only','24b058e1',SOURCE).decode().splitlines()==['tools/run-browser-regressions.py']
def patchid(ref):
    p=git('show',ref,'--','tools/run-browser-regressions.py')
    return subprocess.check_output(['git','patch-id','--stable'],input=p,cwd=R).split()[0]
assert patchid(SOURCE)==patchid('14f0b103')
for p in git('diff','--name-only',SOURCE).decode().splitlines():
    assert p.startswith(('docs/','openspec/')),p
for p in git('ls-files','--others','--exclude-standard').decode().splitlines():
    assert p.startswith(('docs/','openspec/')),p
names=json.loads((D/'evidence/suite-names.json').read_text())
raw=gzip.decompress((D/'evidence/browser-full-restored.log.gz').read_bytes()).decode()
actual=re.findall(r'^=== browser suite: (.*?) ===',raw,re.M)
receipt=(D/'evidence/browser-full-restored.receipt').read_text()
rcs=re.findall(r'^suite\.(.*?)\.rc=(-?\d+)$',receipt,re.M)
result=json.loads((D/'evidence/FINAL-RESULTS.json').read_text())
assert names==actual==[n for n,_ in rcs] and len(names)==96
assert result['suite_rcs']=={n:int(rc) for n,rc in rcs}
assert 'commit_sha='+SOURCE in receipt
assert 'aggregate_rc='+str(result['browser_rc']) in receipt
for name in ['build-restored','browser-full-restored','build-final-recheck']:
    p=D/'evidence'/(name+'.RUN.json')
    if p.exists():
        j=json.loads(p.read_text());assert j['source']==SOURCE and j['status_after']=='',name
diags=json.loads((D/'evidence/diagnostic-count3.json').read_text());assert len(diags)==18
assert all(sum(x['profile']==profile and x['case']==case for x in diags)==3 for profile in ('claude','codex')for case in ('deadline','sqlite','guide'))
print('VERIFY_OK artifacts='+str(len(manifest))+' executed=96; counts/rc/raw hashes/source scope match; no independent PASS implied')
