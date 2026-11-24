#!/usr/bin/env python3
"""Historical 0aed gate collector; REWORK-1 uses rework1/COLLECT.py.
Refuse partial receipts and secret-bearing logs. Do not overwrite old evidence
with a later source run.
"""
import datetime,gzip,hashlib,json,os,pathlib,re,shutil,subprocess
HERE=pathlib.Path(__file__).resolve().parent
ROOT=HERE.parents[2]
RUN=pathlib.Path('/tmp/fr1-gates')
OUT=HERE/'evidence'
SOURCE='0aedbd05d5caed4c55cf7d19e8316ab5e1b9dfdf'
BASE='2c16b482f210a4a454032aff9353a113cf5510fc'

def archive(name,path):
    data=path.read_bytes()
    for key,value in os.environ.items():
        if re.search(r'(SECRET|PASSWORD|TOKEN|API_KEY)',key) and len(value)>=12:
            assert value.encode() not in data,'redaction needed: '+name
    with gzip.GzipFile(filename=str(OUT/(name+'.gz')),mode='wb',mtime=0) as f:f.write(data)

def go_summary(path):
    packages={};skips=[];outputs={}
    for line in path.read_text().splitlines():
        try:o=json.loads(line)
        except json.JSONDecodeError:
            assert not line.startswith('# '),'Go compile failure: '+line
            continue
        name=o['Package'].rsplit('/',1)[-1]
        p=packages.setdefault(name,dict(rc=None,pass_events=0,skip_events=0,failed_tests=[]))
        action=o.get('Action');test=o.get('Test');key=(name,test)
        if action=='output':outputs.setdefault(key,[]).append(o.get('Output','').strip())
        if test and action=='pass':p['pass_events']+=1
        if test and action=='fail':p['failed_tests'].append(test)
        if test and action=='skip':
            p['skip_events']+=1
            reason=[s for s in outputs.get(key,[]) if s and not s.startswith(('=== RUN','--- SKIP'))]
            skips.append(dict(package=name,test=test,reason=reason[-3:]))
        if not test and action in ('pass','fail'):p['rc']=int(action=='fail')
    assert len(packages)==6 and all(p['rc'] is not None for p in packages.values()),'Go gate still running'
    return packages,skips

def main():
    OUT.mkdir(exist_ok=True)
    go_rc=int((RUN/'go-release.rc').read_text());helper_rc=int((RUN/'helper-release.rc').read_text())
    packages,skips=go_summary(RUN/'go-release.jsonl')
    assert helper_rc==0,'canonical helper gate failed'
    helper=(RUN/'helper-release.log').read_text()
    assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in helper
    profiles=[json.loads(s.split('HELPER_GATE_RESULT ',1)[1]) for s in helper.splitlines() if s.startswith('HELPER_GATE_RESULT ')]
    assert len(profiles)==2 and all(p['rc']==0 and p['actual']==p['expected'] for p in profiles)
    browser=dict(line.split('=',1) for line in (RUN/'browser.json').read_text().splitlines() if '=' in line)
    suites={k[6:-3]:int(v) for k,v in browser.items() if k.startswith('suite.') and k.endswith('.rc')}
    assert len(suites)==59 and all(v==0 for v in suites.values())
    mutations=json.loads((RUN/'mutations-review/MUTATIONS.json').read_text())
    assert len(mutations)==27 and all(m['effective'] and m['revision']==SOURCE for m in mutations)
    assert 'RESTORED_RC=0' in (RUN/'mutations-review-run.log').read_text()
    strict=(RUN/'openspec.log').read_text();match=re.search(r'Totals: (\d+) passed, (\d+) failed',strict);assert match and match[2]=='0'
    old=subprocess.check_output(['git','show',BASE+':internal/version/helper_0233_test.go'],cwd=ROOT)
    unchanged=old==(ROOT/'internal/version/helper_0233_test.go').read_bytes()
    gates=dict(source_commit=SOURCE,utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),uid=os.getuid(),
      go=dict(rc=go_rc,command='HUB_TEST_PG_STRICT=1 go test -p 1 ./cmd/workpulse ./internal/m8 ./internal/store ./internal/version ./internal/feishu ./internal/feishureply -count=1 -json',HOME='/tmp/fr1-gates/release-home',TMPDIR='/tmp/f1release',packages=packages),
      helper=dict(rc=helper_rc,command='sh scripts/run-build-tests.sh',profiles=profiles,complete_marker=True),
      browser=dict(rc=int(browser['aggregate_rc']),receipt_commit=browser['commit_sha'],suites=suites,engine=(RUN/'browser-engine.txt').read_text().splitlines()),
      openspec=dict(passed=int(match[1]),failed=int(match[2])),
      mutations=dict(total=len(mutations),business_red=sum(m['effective'] for m in mutations)),restored=dict(rc=0),
      baseline_version=dict(rc=1,commit=BASE,test_unchanged=unchanged),
      live=dict(status='SKIP',cases=['FR1-LIVE-01 reply hit','FR1-LIVE-02 M0 miss no body','FR1-LIVE-03 selector before parent'],reason='no leader authorization for real Feishu traffic'))
    (OUT/'GATES.json').write_text(json.dumps(gates,ensure_ascii=False,indent=2)+'\n')
    (OUT/'SKIPS.json').write_text(json.dumps(skips,ensure_ascii=False,indent=2)+'\n')
    for name,path in [('go-release.jsonl',RUN/'go-release.jsonl'),('helper-release.log',RUN/'helper-release.log'),('restored.log',RUN/'mutations-review/RESTORED.log')]:archive(name,path)
    shutil.copyfile(RUN/'mutations-review/MUTATIONS.json',OUT/'MUTATIONS.json')
    (OUT/'mutations').mkdir(exist_ok=True)
    for p in (RUN/'mutations-review').glob('*.log.gz'):shutil.copyfile(p,OUT/'mutations'/p.name)
    print('COLLECTED source='+SOURCE+' go_rc='+str(go_rc)+' helper_rc='+str(helper_rc)+' browser=59/0 mutants=27/27')
if __name__=='__main__':main()
