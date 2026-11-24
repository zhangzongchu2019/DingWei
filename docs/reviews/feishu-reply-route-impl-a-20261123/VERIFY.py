#!/usr/bin/env python3
"""Check immutable source, evidence digests, scope and recorded gate outcomes.
Does not substitute for an independent test run or production authorization.
"""
import hashlib,json,pathlib,subprocess,sys
HERE=pathlib.Path(__file__).resolve().parent
ROOT=HERE.parents[2]
# The initial source manifest stays immutable as historical evidence.
manifest=HERE/'rework1/SOURCE.json'
source=json.loads((manifest if manifest.exists() else HERE/'evidence/SOURCE.json').read_text())
for path,want in source['source_sha256'].items():
    assert hashlib.sha256((ROOT/path).read_bytes()).hexdigest()==want, 'source drift: '+path
for line in (HERE/'SHA256SUMS').read_text().splitlines():
    want,path=line.split('  ',1)
    assert hashlib.sha256((HERE/path).read_bytes()).hexdigest()==want, 'evidence drift: '+path
mutants=json.loads((HERE/'evidence/MUTATIONS.json').read_text())
assert len(mutants)==27 and all(m['effective'] and m['rc']!=0 for m in mutants), 'business mutation matrix incomplete'
assert {m['requirement'] for m in mutants}=={f'FR1-{n:03d}' for n in range(1,11)}, 'requirement coverage incomplete'
gates=json.loads((HERE/'evidence/GATES.json').read_text())
assert gates['helper']['rc']==0 and gates['browser']['rc']==0 and gates['openspec']['failed']==0
for package in ('workpulse','m8','store','feishu','feishureply'):
    assert gates['go']['packages'][package]['rc']==0, 'Go regression: '+package
assert gates['go']['packages']['version']['failed_tests']==['TestR60ReleasePins'], 'unexpected version failure'
assert gates['baseline_version']['rc']==1 and gates['baseline_version']['test_unchanged'], 'baseline version failure not proved'
assert gates['restored']['rc']==0, 'withdrawal restoration did not turn green'
subprocess.run([sys.executable,str(HERE/'SCOPE_VERIFY.py')],cwd=ROOT,check=True)
print(f'VERIFY_OK files={len((HERE/"SHA256SUMS").read_text().splitlines())} mutants={len(mutants)}; version=KNOWN_BASELINE_RED; live=SKIP')

if manifest.exists():
    subprocess.run([sys.executable,str(HERE/'rework1/VERIFY.py')],cwd=ROOT,check=True)
