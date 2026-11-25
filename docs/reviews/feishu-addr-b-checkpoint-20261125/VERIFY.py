from pathlib import Path
import hashlib,json,re,subprocess,sys,gzip
D=Path(__file__).resolve().parent;R=D.parents[2];base='5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7'
subprocess.run([sys.executable,str(D/'CHECK_COORDS.py')],cwd=R,check=True)
for args in [('diff','--name-only',base),('ls-files','--others','--exclude-standard')]:
 paths=subprocess.check_output(['git',*args],cwd=R,text=True).splitlines()
 assert all(p.startswith(str(D.relative_to(R))+'/') for p in paths),paths
assert subprocess.run(['git','diff','--exit-code',base,'--','tools/sessionhelper','VERSION','internal','cmd','scripts','deploy','openspec'],cwd=R,capture_output=True).returncode==0
anchors=json.loads((D/'raw/SOURCE-ANCHORS.json').read_text())
for x in anchors['files'].values():assert hashlib.sha256((R/x['path']).read_bytes()).hexdigest()==x['sha256']
spec=(D/'openspec-draft/changes/external-send-result-b/specs/external-send-result/spec.md').read_text()
reqs=re.findall(r'### Requirement: (FRB-\d{3})[^\n]*\n(.*?)(?=\n### Requirement:|\Z)',spec,re.S)
assert [k for k,_ in reqs]==[f'FRB-{i:03d}' for i in range(1,11)]
for k,body in reqs:
 assert 'MUST' in body and '#### Scenario:' in body and '**WHEN**' in body and '**THEN**' in body,k
 assert len(body.split('#### Scenario:')[0])<=500,k
for p in D.rglob('*.md'):
 for target in re.findall(r'(?:\.\./)+[A-Za-z0-9._/-]+\.md',p.read_text()):assert (p.parent/target).exists(),(p,target)
gate=json.loads((D/'raw/run-build-tests.json').read_text());assert gate['rc']==0 and gate['uid']==1001
log=gzip.decompress((D/'raw/run-build-tests.log.gz').read_bytes()).decode()
assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in log
profiles=[json.loads(s) for s in re.findall(r'HELPER_GATE_RESULT (\{[^\n]+\})',log)]
assert len(profiles)==2 and {p['profile'] for p in profiles}=={'claude','codex'}
assert all(p['rc']==0 and p['actual']==p['expected']==1344 and p['files']==99 for p in profiles)
count=0
for line in (D/'SHA256SUMS').read_text().splitlines():
 h,p=line.split('  ',1);assert hashlib.sha256((D/p).read_bytes()).hexdigest()==h,p;count+=1
print(f'CHECKPOINT_VERIFY rc=0 files={count} requirements=10 product_delta=0 helper_profiles=2x1344 inventory=99')
