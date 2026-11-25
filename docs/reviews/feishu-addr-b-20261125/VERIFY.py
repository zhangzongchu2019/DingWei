#!/usr/bin/env python3
"""Recompute packet integrity and measured claims. Does not contact a live Hub/API."""
import collections,hashlib,json,math,pathlib,re,subprocess
P=pathlib.Path(__file__).resolve().parent
R=P.parents[2]

def need(ok,message):
    if not ok:raise SystemExit('VERIFY_FAIL '+message)
def read(rel):return json.loads((P/rel).read_text())
def git(*args):return subprocess.check_output(['git',*args],cwd=R,text=True).strip()
def quantiles(values):
    v=sorted(values)
    return {k:v[math.ceil(q*len(v))-1] for k,q in [('p50',.5),('p95',.95),('p99',.99),('max',1)]}
def events(rel):
    stats={}
    for line in (P/rel).read_text().splitlines():
        try:e=json.loads(line)
        except ValueError:continue
        if e.get('Test') and e['Action'] in ('pass','fail','skip'):
            stats.setdefault(e['Package'],collections.Counter())[e['Action']]+=1
    return stats

count=0
for line in (P/'SHA256SUMS').read_text().splitlines():
    digest,rel=line.split('  ',1)
    path=P/rel
    need(path.resolve().is_relative_to(P) and path.is_file() and not path.is_symlink(),'unsafe/missing checksum path '+rel)
    need(hashlib.sha256(path.read_bytes()).hexdigest()==digest,'SHA256 '+rel)
    count+=1
need(count>100,'evidence manifest unexpectedly small')
source=read('SOURCE-BLOBS.json')
need(git('rev-parse',source['source']+'^{tree}')==source['source_tree'],'source tree')
need(git('merge-base','--is-ancestor',source['base'],source['source'])=='','base ancestry')
for rel,record in source['files'].items():
    need(git('rev-parse',source['source']+':'+rel)==record['git_blob'],'Git blob '+rel)
    need(hashlib.sha256((R/rel).read_bytes()).hexdigest()==record['sha256'],'working source '+rel)
non_docs=[p for p in git('diff','--name-only',source['source'],'HEAD').splitlines() if not p.startswith(('docs/','openspec/'))]
need(not non_docs,'post-source code delta '+repr(non_docs))

G=read('GATES.json')
for rel in G['gate_metadata_files']+G['supplemental_gate_metadata_files']:
    need(read('evidence/'+rel)['rc']==0,'gate rc '+rel)
actual=events('evidence/go-full-attempt1.log')
for label in ['cmd-final','store-final','externalsend-version-final','scope-final-packages']:actual.update(events('evidence/'+label+'.log'))
need({k:dict(v) for k,v in actual.items()}==G['packages'],'package counts')
need({k:sum(v[k] for v in actual.values()) for k in ['pass','fail','skip']}==G['total'],'Go totals')
need(len(actual)==13 and G['total']=={'pass':3268,'fail':0,'skip':43},'whole package gate coverage')
canonical=(P/'evidence/canonical-scope-retry.log').read_text()
profiles=[json.loads(m) for m in re.findall(r'HELPER_GATE_RESULT (\{[^\n]+\})',canonical)]
need(len(profiles)==2 and {r['profile'] for r in profiles}=={'claude','codex'},'both canonical profiles')
need(all(r['rc']==0 and r['actual']==r['expected']==1361 and r['files']==100 for r in profiles),'canonical counts/inventory')
need('BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in canonical,'whole canonical gate')
receipt=(P/'evidence/browser-full-attempt1.receipt').read_text()
rows=re.findall(r'^suite\.([^.]+)\.rc=(\d+)$',receipt,re.M)
need(len(rows)==68 and all(rc=='0' for _,rc in rows) and 'aggregate_rc=0' in receipt,'whole browser runner')
need({'console_pwa_webkit','console_pwa_real_webkit'}<={n for n,_ in rows},'formal WebKit legs')
need(read('BROWSERS.json')['webkit']['version']=='26.6','actual WebKit version')
need('Totals: 67 passed, 0 failed' in (P/'evidence/openspec-delivery.log').read_text(),'OpenSpec strict')
need('SUMMARY checked=377 missing=0' in (P/'evidence/coords-delivery.log').read_text(),'coordinates')
for label in ['helper310-scope-retry','helper312-scope-retry']:
    text=(P/('evidence/'+label+'.log')).read_text()
    need('Ran 83 tests' in text and text.rstrip().endswith('OK'),'true Python related/lifecycle cases '+label)
need(read('RUNTIME.json')['py310_realpath_sha256']==read('PY310-SOURCE.json')['executable_sha256'],'true3.10 origin/binary')

N=read('evidence/normal-final.data.json')
k=N['api_real_success_K']
need(k>=10000 and len(N['raw_window_ns'])==len(N['raw_first_transaction_ns'])==k,'normal denominator/sample lengths')
need(N['unknown_post_return']==N['unknown_response_lost']==N['duplicate_api_acceptances']==0,'normal unknown/replay')
need(N['concurrent_workers']==50 and N['owned_disk_pressure'] and not N['live_feishu'],'normal test conditions')
need(N['window_ns']==quantiles(N['raw_window_ns']) and N['first_result_transaction_ns']==quantiles(N['raw_first_transaction_ns']),'normal quantiles')
upper=1-math.pow(.05,1/k)
need(abs(upper-N['zero_failure_95pct_upper'])<1e-14 and upper<=.001,'95% normal upper bound')
F=read('evidence/random-final.data.json')
trials=F['raw_trials'];accepted=sum(r['api_acceptances']>0 for r in trials)
u_response=sum(r['api_acceptances']>0 and r['recovered']=='unknown' and r['point'] in ('api_response_lost','post_api_before_return') for r in trials)
u_post=sum(r['api_acceptances']>0 and r['recovered']=='unknown' and r['point']=='post_return_before_result' for r in trials)
need(accepted==F['api_real_success_K']>=10000 and u_response==F['unknown_response_lost']==207 and u_post==F['unknown_post_return']==91,'random independent denominator/categories')
need(sum(max(0,r['api_acceptances']-1) for r in trials)==F['duplicate_api_acceptances']==0,'random replay')
need(dict(collections.Counter(r['point'] for r in trials))==F['point_trials'],'random point counts')
need(not F['normal_SLO_claimed'] and (u_response+u_post)/accepted>.001,'do not hide high fault unknown rate')
fixed=re.findall(r'condition=(\w+) independent_api_success_K=(\d+) unknown_intents=(\d+) recovered=(\w+) duplicate_API=0',(P/'evidence/conditional-crash100.log').read_text())
need(collections.Counter(r[0] for r in fixed)=={p:100 for p in ['after_sending_before_api','api_response_lost','after_api_before_result','after_result_before_ack']},'100 real fixed-boundary trials each')
for point,api,u,state in fixed:
    need(api==('0' if point=='after_sending_before_api' else '1'),'fixed API count')
    need((u,state)==(('0','external_sent') if point=='after_result_before_ack' else ('1','unknown')),'fixed outcome')
retry=read('evidence/retry-timing/summary.json')
need(retry['samples']==len(retry['raw_window_ns'])==100 and retry['window_ns']==quantiles(retry['raw_window_ns']),'retry windows')
need(retry['api_calls_per_trial']==1 and retry['result_calls_per_trial']==3,'retry writes only')

foot=read('evidence/feishu-addr-b-footprint-1000000.json')
need(foot['entries']==1000000 and foot['columns']==['key_hash','state'] and foot['logical_payload_bytes_per_entry']==45,'permanent tombstone shape')
need(foot['table_bytes']/foot['entries']==foot['table_bytes_per_entry'] and foot['table_bytes']==57106432,'actual million table size')
need(foot['migration_sha256']==source['files']['internal/store/migrations/0085_external_send_result.sql']['sha256'],'footprint schema provenance')
before=read('evidence/migration/baseline.json');after=read('evidence/migration/upgrade.json')
need(before['sqlite_count']==83 and after['sqlite_count']==84,'real app upgrade')
need(all(after['sqlite_ledger'].get(k)==v for k,v in before['sqlite_ledger'].items()),'old migration rows untouched')
for rel in ['repeat','rollback-old-engine']:
    x=read('evidence/migration/'+rel+'.json')
    for domain in ['sqlite_ledger','pg_ledger','history_ledger']:need(x[domain]==after[domain],'ledger repeated/old-engine '+rel+'/'+domain)
for domain in ['pg_ledger','history_ledger']:need(before[domain]==after[domain],'no extra domain migration '+domain)
need(after['pg_count']==23 and after['history_count']==2 and read('evidence/migration/fresh.json')['sqlite_count']==84,'PG/history/fresh ledger')

M=read('KNIVES.json')
need(M['unique_knives']==23 and M['red_runs']==M['restored_runs']==30,'knife cardinality')
for r in M['entries']:
    if r.get('restored'):need(r['rc']==0,'restored positive '+r['knife']);continue
    need(r['rc']!=0 and r['business_red'] and r['replacements']==1,'knife business red '+r['knife'])
    need(hashlib.sha256((R/r['source_file']).read_bytes()).hexdigest()==r['source_sha256'],'knife source drift '+r['knife'])
    need((R/r['source_file']).read_text().count(r['target'])==1,'knife target not unique '+r['knife'])
for folder in ['knives-scope-final']:
    need(read('evidence/'+folder+'/missing-target-selftest.json')['absent_target_rejected'],'absent target did not fail')
need((P/'evidence/old-c-fallback-attempt2.log').read_text().count('FROZEN_C_FALSE_FALLBACK_PASS')==30,'actual old C compatibility trials')
need('EXTERNAL_REAL_ROUNDTRIP_PASS' in (P/'evidence/roundtrip-true310.log').read_text(),'true3.10 MCP roundtrip')
print(json.dumps({'result':'VERIFY_PASS','files':count,'source':source['source'],'Go':G['total'],'canonical_each':1361,'browser_suites':68,'knives':23,'knife_runs':30,'normal_K':k,'normal_upper95':upper,'random_K':accepted,'random_unknown':u_response+u_post,'tombstone_bytes_per_entry':foot['table_bytes_per_entry']}))
