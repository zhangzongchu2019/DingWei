from pathlib import Path
import gzip,json,hashlib
r=Path(__file__).resolve().parent;e=r/'evidence'
for line in (r/'SHA256SUMS').read_text().splitlines():
 digest,name=line.split('  ',1);assert hashlib.sha256((r/name).read_bytes()).hexdigest()==digest,name
log=lambda key:gzip.open(e/(key+'.log.gz'),'rt').read()
m=json.loads((e/'MUTATIONS.json').read_text());assert [x['rc'] for x in m]==[1,0,1,1,1,1,0]
for key in ('baseline-red','withdraw-dispatch-red'):assert 'EXTERNAL_ONE_SHOT_NOT_RESTORED' in log(key)
for key in ('fixed-green','restored-green'):assert '\nOK\n' in log(key) or 'EXTERNAL_ONE_SHOT_PROBE_OK' in log(key)
for key in ('remove-no-replay-red','remove-generation-gate-red','remove-owner-key-gate-red'):assert 'FAIL:' in log(key) and 'ERROR:' not in log(key)
assert 'Ran 15 tests' in log('restored-green') and 'Ran 15 tests' in log('external310') and '\nOK\n' in log('external310')
assert 'Ran 63 tests' in log('focused') and '\nOK\n' in log('focused')
assert 'LEGACY_COMPARE_OK' in log('legacy-compare')
s=log('hub-controls');assert s.count('--- PASS: Test')==6 and 'FAIL' not in s
assert '57 passed, 0 failed' in log('openspec-strict')
can=json.loads((e/'CANONICAL.json').read_text());assert can['rc']==0 and can['uid']==1001
s=log('canonical');assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in s and 'HELPER_INVENTORY_OK files=97' in s
profiles=[json.loads(x.split(' ',1)[1]) for x in s.splitlines() if x.startswith('HELPER_GATE_RESULT ')]
assert len(profiles)==2 and all(x['rc']==0 and x['expected']==x['actual'] for x in profiles)
assert json.loads((e/'CANONICAL-BEFORE-ENROLLED-FIX.json').read_text())['rc']==143
print('FEISHU_OUT_FIX_EVIDENCE_OK external15 true310/312; mutations=all-business-red/restored; legacy-method=one-frame; canonical=0; no-real-Feishu')
