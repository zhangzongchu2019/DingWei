#!/usr/bin/env python3
from pathlib import Path
import hashlib,gzip,json,subprocess,re
D=Path(__file__).resolve().parent;W=D.parents[2];E=D/'evidence';B=E/'round2'
def sha(b):return hashlib.sha256(b).hexdigest()
for l in (D/'SHA256SUMS').read_text().splitlines():
 h,p=l.split(maxsplit=1);assert sha((W/p).read_bytes())==h,p
for x in json.loads((E/'RAW-MANIFEST.json').read_text()):
 b=gzip.decompress((E/x['file']).read_bytes());assert len(b)==x['raw_bytes'] and sha(b)==x['sha256']
source=json.loads((E/'SOURCE.json').read_text())['source'];assert source=='12c3a1b20ceaeb5ff6c82d7accd75b8ba26951b5'
rows={x['name']:x for x in json.loads((B/'GATES.json').read_text())}
def raw(n):return gzip.decompress((B/(n+'.log.gz')).read_bytes())
for n,x in rows.items():assert x['source']==source and sha(raw(n))==x['sha256'],n
for n in ['canonical','pg-workpulse','m8','browser-all','strict']:assert rows[n]['rc']==0,n
assert b'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in raw('canonical')
assert 'TestR53WiringPG' in rows['pg-workpulse']['passed']
assert 'TestHelperReleaseOrderUnknownKeepsOfflineBehavior/empty' in rows['m8']['passed']
assert 'TestHelperReleaseOrderUnknownKeepsOfflineBehavior/invalid' in rows['m8']['passed']
assert b'aggregate_rc=0' in (B/'browser-receipt.json').read_bytes()
ms=json.loads((B/'MUTATIONS.json').read_text());assert len(ms)==5
for m in ms:
 n=m['name'];assert m['original_sha256']==m['restored_sha256']
 assert rows[n+'-red']['rc']!=0 and rows[n+'-restored']['rc']==0
 b=raw(n+'-red');assert b'panic:' not in b and b'[build failed]' not in b
 if m['path'].endswith('.go'):assert rows[n+'-compile']['rc']==0 and rows[n+'-red']['failed']
 else:assert b'AssertionError' in b
 assert sha(subprocess.check_output(['git','show',source+':'+m['path']],cwd=W))==m['original_sha256']
assert json.loads((E/'exploratory/STOP-M8-UNKNOWN-FIXTURE.json').read_text())['source']=='6d9a333089b11413bc6d93a011ecb39888352881'
assert b'EXISTING_SQLITE_HASH_FRAGMENT_ALIAS' in gzip.decompress((E/'exploratory/existing-sqlite-path-diagnostic.log.gz').read_bytes())
for x in json.loads((E/'LOG-SCAN.json').read_text()):assert x['credential_pattern_hits']==0
page=subprocess.check_output(['git','show',source+':internal/m8/console_helper_updates.js'],cwd=W).decode();assert not re.search(r'\b\d+\.\d+\.\d+\.\d+\b',page)
print('HELPER_RELEASE_ORDER_VERIFY_OK source='+source+' mutations=5 full_gates=5')
