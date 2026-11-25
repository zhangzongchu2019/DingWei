from pathlib import Path
import gzip,hashlib,json,subprocess
D=Path(__file__).resolve().parent;R=D.parents[2];E=D/'evidence'
def read(n):return json.loads((E/n).read_text())
for name in ['full-go','run-build-tests','strict','restored']:
 assert read(name+'.json')['rc']==0,name
matrix=read('knives/MATRIX.json');assert len(matrix)==20
assert all(x['replacement_count']>=1 and x['rc']!=0 and x['business_red'] for x in matrix)
assert read('knives/NOOP-GUARD.json')['action']=='rejected_before_execution'
audit=read('SOURCE-AUDIT.json');assert not audit['helper_delta'] and not audit['version_delta']
assert read('full-go.json')['source']==audit['tested_source']
assert read('run-build-tests.json')['source']==audit['tested_source']
env=read('ENV.json');assert env['HUB_TEST_PG_STRICT']=='1' and env['HUB_TEST_PG_SKIP_OK']=='0'
assert not any(k.startswith(('SH_','DINGWEI_')) for k in env)
helper=read('HELPER-SUMMARY.json');assert helper['complete_script_rc']==0
assert {x['profile'] for x in helper['profiles']}=={'claude','codex'}
assert all(x['rc']==0 and x['actual']==x['expected']==1344 and x['files']==99 for x in helper['profiles'])
actual=set(subprocess.check_output(['git','diff','--name-only',audit['base'],'HEAD','--',':!docs',':!openspec'],cwd=R,text=True).splitlines())
expected={x['path'] for x in audit['files'] if not x['path'].startswith(('docs/','openspec/'))}
assert actual==expected,(actual,expected)
for x in audit['files']:
 if not x['path'].startswith('openspec/'):
  assert hashlib.sha256((R/x['path']).read_bytes()).hexdigest()==x['sha256'],x['path']
for x in read('OLD-TEST-ASSERTION-AUDIT.json'):
 assert set(x['old_test_functions'])<=set(x['new_test_functions'])
 assert x['old_failure_assertions']==x['new_failure_assertions']
assert not subprocess.check_output(['git','diff','--name-only',audit['base'],'HEAD','--','tools/sessionhelper','VERSION','internal/version'],cwd=R).strip()
summary=read('GO-SUMMARY.json');assert summary['fail']==0 and summary['pass']>0
assert len(summary['packages'])==4 and all(x['status']=='pass' for x in summary['packages'])
assert read('FOCUSED-SUMMARY.json')['including_subtests']==44
count=0
for line in (D/'SHA256SUMS').read_text().splitlines():
 sha,p=line.split('  ',1);assert hashlib.sha256((D/p).read_bytes()).hexdigest()==sha,p;count+=1
print('VERIFY rc0 files='+str(count)+' knives=20 business_red=20 helper_delta=0 version_delta=0')
