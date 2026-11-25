#!/usr/bin/env python3
"""Offline Git/byte/evidence verification. Never access production or send messages."""
import gzip,hashlib,json,re,subprocess
from pathlib import Path
D=Path(__file__).resolve().parent
ROOT=D.parents[2]
SOURCE='48a4affa929038f4b71fc5c1cc36b9227af84340'
TREE='99b02a4b5dd9d3414def2eeb5b378807ed9d9bbb'
BASE='adbd9451bc8104761832db27f4e775536c41cb12'
EXT='d6adb377bda558519828d01fac5047d16fade9af'
GUIDE='181d2464b227bbe502cbd2be339a4aa1b3f8a48c'
def git(*a):return subprocess.check_output(['git',*a],cwd=ROOT,text=True)
def check(label,ok):
 if not ok:raise AssertionError(label)
 print('PASS',label)
count=0
for l in (D/'SHA256SUMS').read_text().splitlines():
 h,n=l.split(None,1);p=(D/n).resolve();check('SHA '+n,p.is_relative_to(D) and hashlib.sha256(p.read_bytes()).hexdigest()==h);count+=1
for path,ref in re.findall(r'(docs/reviews/[A-Za-z0-9._/-]+)\s+@\s+([0-9a-f]{40})',(D/'COORDS.md').read_text()):
 check('coordinate '+ref+':'+path,subprocess.run(['git','cat-file','-e',ref+':'+path],cwd=ROOT).returncode==0)
check('source tree',git('rev-parse',SOURCE+'^{tree}').strip()==TREE)
for ref in [BASE,EXT,GUIDE,'d8b83ee440160e0dc82e1c3c74eb6283dba8e681',SOURCE]:
 check('ancestry '+ref,subprocess.run(['git','merge-base','--is-ancestor',ref,'HEAD'],cwd=ROOT).returncode==0)
for c,parents in [('7a886cfcd86cd1b2dba745c5782de4523d452472',[BASE,EXT]),('5241ce6ef02c528882fe7473f26b79096bae1103',['7a886cfcd86cd1b2dba745c5782de4523d452472',GUIDE])]:
 check('no-ff parents '+c,git('show','-s','--format=%P',c).split()==parents)
check('delivery source unchanged',not git('diff',SOURCE,'HEAD','--','.',':!docs',':!openspec'))
allowed={'VERSION','internal/version/version.go','internal/version/helper_0233_test.go','internal/version/version_test.go','tools/sessionhelper/sessionhelper/__init__.py','tools/sessionhelper/tests/test_sessionhelper.py','tools/sessionhelper/tests/test_setup.py','tests/pilot-project-context/local_context_roundtrip.py'}
check('only approved eight version/test files over EXT',set(git('diff','--name-only',EXT,SOURCE,'--','.',':!docs',':!openspec').splitlines())==allowed)
check('View and lock unchanged',not git('diff',BASE,SOURCE,'--','view-service','tools/sessionhelper/requirements-runtime.lock'))
check('root .47',git('show',SOURCE+':VERSION').strip()=='0.2.3.47')
check('Go .47','const Version = "0.2.3.47"' in git('show',SOURCE+':internal/version/version.go'))
check('helper .47','__version__ = "0.2.3.47"' in git('show',SOURCE+':tools/sessionhelper/sessionhelper/__init__.py'))
b=json.loads((D/'evidence/build.json').read_text());check('official build',b['rc']==0 and b['uid']==1001 and b['source']==SOURCE and b['tree']==TREE and b['toolchain_written_before_build'])
fields=dict(l.split('=',1) for l in (D/'evidence/TOOLCHAIN.txt').read_text().splitlines())
check('official Go path/version','golang.org/toolchain@v0.0.1-go1.22.2' in fields['GO_READLINK'] and fields['GO_VERSION']=='go version go1.22.2 linux/amd64' and fields['GO_SHA256']=='0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4')
with gzip.open(D/'evidence/official-build.log.gz','rb') as f:raw=f.read()
check('full build log original hash',hashlib.sha256(raw).hexdigest()==fields['FULL_BUILD_LOG_SHA256'])
check('canonical actually completed',b'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in raw)
h=json.loads((D/'evidence/HELPER-SUMMARY.json').read_text())
check('two complete helper profiles',len(h['profiles'])==2 and all(x['rc']==0 and x['actual']==x['expected']==1368 and x['files']==100 for x in h['profiles']))
check('other complete Python/shell',h['python_files']==27 and h['python_cases']==313 and h['shell_files']==2)
check('compiled Hub actual version',(D/'evidence/hub-version.log').read_text().strip()=='0.2.3.47 '+SOURCE)
pkg=json.loads((D/'evidence/helper-package.json').read_text())
check('aligned allowlisted local package',pkg['rc']==0 and pkg['uid']==1001 and pkg['artifact']['commit']==SOURCE and pkg['artifact']['version']=='0.2.3.47' and pkg['root_version']=='0.2.3.47' and pkg['version_aligned'] and pkg['verified_members']==72 and not pkg['uploaded'] and not pkg['installed'])
check('package source tree/lock',pkg['artifact']['tree']==TREE and pkg['artifact']['lock_sha256']=='5ef8d5815239c3e165ae6ede14559fb545cce4f59cc144f49e20d8162453d2a0')
for name in ['go-all','go-feishureply','strict-final','coords','coords-integration','guide-tests','migration','compatibility-four-ordinary','browser-final']:
 m=json.loads((D/'evidence'/(name+'.json')).read_text());check('gate '+name,m['rc']==0 and m['uid']==1001)
 check('PG strict '+name,m['env']['HUB_TEST_PG_STRICT']=='1' and m['env']['HUB_TEST_PG_SKIP_OK']=='0' and m['env']['TZ']=='UTC')
g=json.loads((D/'evidence/GO-SUMMARY.json').read_text());check('all fourteen full packages green',len(g['packages'])==14 and all(p['action']=='pass' for p in g['packages']) and g['failed_tests']==0)
knives=json.loads((D/'evidence/version-knives/MATRIX.json').read_text());check('seven business-red version knives',len(knives['knives'])==7 and all(x['rc']==1 and x['replacement_count']==1 for x in knives['knives']) and knives['positive']==knives['restored']==0)
for x in knives['knives']:
 text=(D/'evidence/version-knives'/(x['name']+'.log')).read_text();check('knife target '+x['name'],x['red'] in text and '[build failed]' not in text)
phase={n:json.loads((D/'evidence/migration'/(n+'.json')).read_text()) for n in ['baseline','upgrade','repeat','rollback-old-engine','fresh']}
x,y=phase['baseline'],phase['upgrade']
check('migration opening83/2/23',(x['sqlite_count'],x['history_count'],x['pg_count'])==(83,2,23))
check('one additive0085',(y['sqlite_count'],y['history_count'],y['pg_count'])==(84,2,23) and set(y['sqlite_ledger'])-set(x['sqlite_ledger'])=={'0085_external_send_result.sql'})
check('all old digest/applied_at unchanged',all(y['sqlite_ledger'][k]==v for k,v in x['sqlite_ledger'].items()) and x['pg_ledger']==y['pg_ledger'] and x['history_ledger']==y['history_ledger'])
for n in ['repeat','rollback-old-engine']:
 z=phase[n];check('ledger stability '+n,all(z[k]==y[k] for k in ['sqlite_ledger','pg_ledger','history_ledger']))
check('fresh84/2/23',tuple(phase['fresh'][k] for k in ['sqlite_count','history_count','pg_count'])==(84,2,23))
compat=(D/'evidence/compatibility-four-ordinary.log').read_text()
for v in ['0.2.3.41','0.2.3.44','0.2.3.45','0.2.3.47']:
 check('actual helper '+v,'"actual_helper_version": "'+v+'"' in compat)
check('old prefix failure retained',all(s in (D/'evidence/compatibility-four.log').read_text() for s in ['FAIL: TestExternalTargetOldAndNewHelperPG/0.2.3.44','FAIL: TestExternalTargetOldAndNewHelperPG/0.2.3.45','invalid_external_target']))
receipt=(D/'evidence/browser-final.receipt').read_text();suite=re.findall(r'^suite\.(.*?)\.rc=(\d+)$',receipt,re.M)
check('68 unselected browser suites',len(suite)==68 and all(rc=='0' for _,rc in suite))
check('formal WebKit legs present',all((n,'0') in suite for n in ['console_pwa_webkit','console_pwa_real_webkit']))
check('strict68/0','68 passed, 0 failed' in (D/'evidence/strict-final.log').read_text())
check('coords377/0','SUMMARY checked=377 missing=0' in (D/'evidence/coords.log').read_text())
check('integration coords5/0','SUMMARY checked=5 missing=0' in (D/'evidence/coords-integration.log').read_text())
print('VERIFY_PASS files='+str(count))
