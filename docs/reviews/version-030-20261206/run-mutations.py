from pathlib import Path
import os, subprocess, json, time
root=Path('/home/is3/work/k31-version-030-mutation')
out=Path('/home/is3/work/k31-version-030-evidence-20261206/mutations')
goenv={'PATH':os.environ['PATH'],'HOME':os.environ['HOME'],'LANG':'C.UTF-8','GOMAXPROCS':'2','HUB_TEST_PG_STRICT':'1','HUB_TEST_PG_SKIP_OK':'0','PGTEST_BIN':'/home/is3/work/k31-oss-r72-evidence-20261206/pgtest-cache-wrapper.sh','TMPDIR':'/tmp'}
pyenv={'PATH':os.environ['PATH'],'HOME':os.environ['HOME'],'LANG':'C.UTF-8','PYTHONDONTWRITEBYTECODE':'1'}
jsenv={'PATH':os.environ['PATH'],'HOME':os.environ['HOME'],'LANG':'C.UTF-8','NODE_PATH':'/tmp/k31-playwright/node_modules','PLAYWRIGHT_BROWSERS_PATH':'/home/is3/.cache/ms-playwright','PW_CHANNEL':'chrome'}
results=[]
def mutate(path,old,new):
    p=root/path;s=p.read_text();assert s.count(old)==1,(path,s.count(old));p.write_text(s.replace(old,new))
def restore(path): subprocess.run(['git','restore','--source=HEAD','--',path],cwd=root,check=True)
def knife(kid,path,old,new,cmd,env,markers):
    start=time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime());mutate(path,old,new)
    p=subprocess.run(cmd,cwd=root,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=180)
    (out/(kid+'.log')).write_text(p.stdout)
    (out/(kid+'.rc')).write_text(str(p.returncode)+'\n')
    found={m:(m in p.stdout) for m in markers}
    ok=p.returncode!=0 and all(found.values())
    results.append(dict(id=kid,source='1aacb38b1b9508bd637050acc47682d2bbc06386',start_utc=start,rc=p.returncode,markers=found,pass_=ok,command=cmd))
    print(kid,'rc',p.returncode,'markers',found,'PASS' if ok else 'FAIL',flush=True)
    restore(path)
    if not ok: raise SystemExit(1)

knife('K1-updater-minor-lock','internal/m8/console_helper_updates.go',
'''minimum := [4]int{0, 2, 3, 1}''','''minimum := [4]int{0, 2, 3, 1}
\tif nums[0] == 0 && nums[1] != 2 { return false }''',
['go','test','./internal/m8','-run','^TestConsoleHelperUpdaterVersionAndEligibility$','-count=1','-p=1'],goenv,
['VERSION030_UPDATER_SUPPORTED_REJECTED \"0.3.0.0\"'])
knife('K2-ws-forward-withdraw','internal/m8/hub.go',
'''return helper[0] == 0 && (helper[1] == 3 || (helper[1] == 2 && helper[2] == 3))''','''return helper[0] == 0 && helper[1] == 3''',
['go','test','./internal/m8','-run','^TestSessionEndpointVersion030(CompatibilityTable|EnforceAllows02357Helper)$','-count=1','-p=1'],goenv,
['VERSION030_HUB030_HELPER02357'])
knife('K3-ws-rollback-withdraw','internal/m8/hub.go',
'''\tif hub[0] == 0 && hub[1] == 2 && hub[2] == 3 {
\t\treturn helper[0] == 0 && (helper[1] == 2 || helper[1] == 3)
\t}
''','',
['go','test','./internal/m8','-run','^TestSessionEndpointVersion030CompatibilityTable$/^VERSION030_HUB02357_HELPER030_ROLLBACK$','-count=1','-p=1'],goenv,
['VERSION030_HUB02357_HELPER030_ROLLBACK'])
knife('K4-release-minor-withdraw','internal/m8/helper_update.go',
'''for i := range a {
\t\tif len(a[i]) < len(b[i]) {''','''for i := range a {
\t\tif i == 1 { continue }
\t\tif len(a[i]) < len(b[i]) {''',
['go','test','./internal/m8','-run','^TestHelperReleaseOrder(CatalogNewestAndDuplicatePackages|CrossMinorOffer)$','-count=1','-p=1'],goenv,
['VERSION030_RELEASE_ORDER','VERSION030_CROSS_MINOR_OFFER'])
knife('K5-helper-minor-withdraw','tools/sessionhelper/sessionhelper/self_update.py',
'''return tuple((list(map(int, v.split('.'))) + [0] * 4)[:4])''','''values = (list(map(int, v.split('.'))) + [0] * 4)[:4]
            values[1] = 0
            return tuple(values)''',
['/tmp/k31-feishu-build-venv/bin/python3','-m','unittest','tools.sessionhelper.tests.test_self_update_offer.OfferTests.test_cross_minor_self_update_accepts_030_and_rejects_downgrade','-v'],pyenv,
['VERSION030_HELPER_DOWNGRADE_ACCEPTED'])
knife('K6-console-minor-withdraw','internal/m8/console_helper_updates.js',
'''for(let i=0;i<a.length;i++){if(a[i]<b[i])return -1;if(a[i]>b[i])return 1;}return 0;''','''for(let i=0;i<a.length;i++){if(i===1)continue;if(a[i]<b[i])return -1;if(a[i]>b[i])return 1;}return 0;''',
['node','view-service/console-helper-update-regression.js'],jsenv,
['VERSION030_JS_OLD_HELPER_NOT_ELIGIBLE'])
(out/'results.json').write_text(json.dumps(results,ensure_ascii=False,indent=2)+'\n')
print('MUTATIONS_OK',len(results))
