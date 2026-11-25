from pathlib import Path
import argparse,gzip,hashlib,json,re,subprocess,importlib.util
D=Path(__file__).resolve().parent;R=D.parents[2];E=D/'evidence'
arg=argparse.ArgumentParser();arg.add_argument('--artifacts',type=Path);args=arg.parse_args()
read=lambda n:json.loads((E/n).read_text())
source='21952da1ea9401c0ff8697dda4a2870953170fe9'
for name in ['go','helper','official-build','browser','migration','strict']:
 x=read(name+'.json');assert x['rc']==0,(name,x);assert x['source']==source,(name,x)
for name in ['go','helper','browser','official-build']:assert read(name+'.json')['uid']==1001,name
for name in ['go-ENV.json','helper-ENV.json','browser-ENV.json','BUILD-ENV.json']:
 env=read(name);assert env['HUB_TEST_PG_STRICT']=='1'and env['HUB_TEST_PG_SKIP_OK']=='0'and env['TZ']=='UTC'
 assert not any(k.startswith(('SH_','DINGWEI_'))for k in env),name
assert read('BUILD-ENV.json')['SOURCE_COMMIT']==source
assert 'DW_DESKTOP_INTEGRATION_PYTHON'in read('go-ENV.json')
assert '-run'not in read('go.json')['cmd']
s=read('GO-SUMMARY.json');assert len(s['packages'])==9 and s['fail']==0 and all(p['status']=='pass'for p in s['packages'])
h=read('HELPER-SUMMARY.json');assert h['script_rc']==0 and h['complete'] and h['python_module_count']==27 and h['python_case_count']==313 and len(h['shell_scripts'])==2
assert {p['profile']for p in h['profiles']}=={'claude','codex'}and all(p['actual']==p['expected']==1344 and p['files']==99 and p['rc']==0 for p in h['profiles'])
m=importlib.util.spec_from_file_location('browser_registry',R/'tools/run-browser-regressions.py');b=importlib.util.module_from_spec(m);m.loader.exec_module(b)
lines=(E/'browser.receipt').read_text().splitlines();suite={l.split('.rc=')[0][6:]:int(l.split('.rc=')[1])for l in lines if l.startswith('suite.')and'.rc='in l}
assert set(suite)=={n for n,_,_ in b.SUITES}and len(suite)==68 and all(v==0 for v in suite.values())
assert 'aggregate_rc=0'in lines and 'commit_sha='+source in lines
raw=lambda n:gzip.decompress((E/(n+'.gz')).read_bytes()).decode()if(E/(n+'.gz')).exists()else(E/n).read_text()
assert 'R-V2-0105 flood stress: ALL PASS'in raw('browser.log')
assert 'Totals: 66 passed, 0 failed'in raw('strict.log')
assert 'golang.org/toolchain@v0.0.1-go1.22.2'in(E/'TOOLCHAIN.txt').read_text()
assert '0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4'in(E/'TOOLCHAIN.txt').read_text()
art=read('official-build.json')['artifacts'];assert set(art)=={'workpulse','fcs','file-service','nodeagent'}
for name,x in art.items():
 assert re.fullmatch('[0-9a-f]{64}',x['sha256'])and x['bytes']>0
 assert x['sha256']in raw('official-build.log')
 if args.artifacts:assert hashlib.sha256((args.artifacts/name).read_bytes()).hexdigest()==x['sha256'],name
v=read('HUB-VERSION.json');assert v['rc']==0 and v['uid']==1001 and not v['stderr']and v['stdout'].strip()=='0.2.3.46 '+source
ks=read('version-knives/MATRIX.json');assert len(ks)==4 and all(x['rc']!=0 and x['business_red']and x['replacements']>=1 for x in ks)
assert read('version-knives/RESTORE.json')['rc']==0
assert read('mcp-before.json')['rc']!=0 and read('mcp-after.json')['rc']==0
assert [x['rc']for x in read('MCP-NEGATIVE.json')]==[0,1,0]
states=[read('migration/'+n+'.json')for n in ['baseline','upgrade','repeat']]
for x in states:assert (x['sqlite_count'],x['history_count'],x['pg_count'])==(83,2,23)and x['pg_canary']==x['history_canary']=='old-row'and x['sqlite_canary']=='{"preserve":"old-row"}'
for x in states[1:]:
 assert x['pg_applied']in([],None)
 for k in ['sqlite_ledger','history_ledger','pg_ledger']:assert x[k]==states[0][k],k
sc=read('SCOPE-FINAL.json');assert sc['source']==source and sc['conflicts']==[]
git=lambda *a:subprocess.check_output(['git',*a],cwd=R,text=True)
assert git('show','-s','--format=%P',sc['merge']).split()==sc['merge_parents']
actual=git('diff','--name-only',sc['base'],'HEAD','--',':!docs',':!openspec').splitlines()
assert set(actual)==set(sc['frozen_A_product_and_test_paths'])|set(sc['allowed_release_paths'])
assert not git('diff','--name-only',sc['frozen_A'],'HEAD','--',*sc['frozen_A_product_and_test_paths']).strip()
expected=['tools/sessionhelper/tests/test_sessionhelper.py','tools/sessionhelper/tests/test_setup.py']
assert git('diff','--name-only','434e151837100ff262ccfa994677940f6bafb2da','HEAD','--','tools/sessionhelper').splitlines()==expected
after=git('diff','--name-only',source,'HEAD').splitlines()
assert all(p.startswith('docs/reviews/r64c-integration-20261125/')or p=='openspec/changes/feishu-visible-return-address-a/tasks.md'for p in after),after
assert not git('diff','--name-only','HEAD','--',':!docs',':!openspec').strip()
assert(R/'VERSION').read_text().strip()=='0.2.3.46'
assert '__version__ = "0.2.3.45"'in(R/'tools/sessionhelper/sessionhelper/__init__.py').read_text()
subprocess.run(['python3',str(D/'CHECK_COORDS.py')],cwd=R,check=True,stdout=subprocess.DEVNULL)
payload=set()
for line in(D/'SHA256SUMS').read_text().splitlines():
 sha,p=line.split('  ',1);assert hashlib.sha256((D/p).read_bytes()).hexdigest()==sha,p;payload.add(p)
actual={str(p.relative_to(D))for p in D.rglob('*')if p.is_file()and p.name!='SHA256SUMS'and'__pycache__'not in p.parts}
assert actual==payload,(actual-payload,payload-actual)
print('R64C VERIFY rc0 files='+str(len(payload))+' go9=0 helper=0 browser68=0 strict66/0 coords0 migrations83/2/23 source='+source)
