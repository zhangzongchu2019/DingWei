#!/usr/bin/env python3
"""核集成交件证据与固定锚，--git另核提交字节和七合并父链。"""
from pathlib import Path
import json,gzip,hashlib,subprocess,sys,re,ast
D=Path(__file__).resolve().parent;E=D/'evidence'
entries=[]
for l in (D/'SHA256SUMS').read_text().splitlines():
 h,p=l.split('  ',1);assert hashlib.sha256((D/p).read_bytes()).hexdigest()==h,p;entries.append((h,p))
records=json.loads((D/'COMMANDS.json').read_text());by={r['name']:r for r in records};source=json.loads((E/'GATE-SOURCE.json').read_text())['source']
for r in records:
 raw=gzip.decompress((E/(r['name']+'.log.gz')).read_bytes());assert hashlib.sha256(raw).hexdigest()==r['sha256'],r['name']
formal=['cmd-full','store-full','extseat-full','extshared-full','tempgroup-full','oauth-wire-full','browser-all-final','strict-all','official-build-1','official-build-2','ViewMentionRoute-count20','N6-driver-locked-runtime']+['m8-full-r'+str(i) for i in range(1,6)]
for n in formal:
 r=by[n];assert r['source']==source,(n,r['source']);assert not r['dirty_status'],(n,'dirty source');assert r['rc']==0,(n,r['rc'])
rounds=[by['m8-full-r'+str(i)] for i in range(1,6)]
for i,r in enumerate(rounds):
 assert not r['failed'] and not r['special'],('m8 round',i+1)
 assert r['counts'].get('pass_all')==1714 and r['counts'].get('skip_all')==29
 if i:assert rounds[i-1]['end']<=r['start'],'round windows overlap'
assert rounds[-1]['end']<=by['ViewMentionRoute-count20']['start']
assert by['ViewMentionRoute-count20']['end']<=by['N6-driver-locked-runtime']['start']
assert not by['N6-driver-locked-runtime']['skipped']
for k in ['LT-final-guard','LT-order-before-reuse','C5-N6-guard','migration-inventory']:
 assert by[k+'-compile']['rc']==0 and by[k+'-business']['rc']==1 and by[k+'-business']['failed'],k
 assert by[k+'-restored-count3']['rc']==0,k
cmp=json.loads((E/'BUILD-CMP.json').read_text());assert cmp['source']==source and set(cmp['artifacts'])=={'workpulse','fcs','file-service','nodeagent'}
assert all(x['cmp_rc']==0 and x['build1_sha256']==x['build2_sha256'] for x in cmp['artifacts'].values())
runtime=json.loads((E/'N6-RUNTIME-PIN.json').read_text());assert runtime['source']==source and runtime['DW_FAILURE_NOTICE_PYTHON_equals_locked_helper_runtime']
for i in [1,2]:
 r=by['official-build-'+str(i)];raw=gzip.decompress((E/(r['name']+'.log.gz')).read_bytes()).decode()
 profiles=[json.loads(l.split(' ',1)[1]) for l in raw.splitlines() if l.startswith('HELPER_GATE_RESULT ')]
 assert len(profiles)==2 and {p['profile'] for p in profiles}=={'claude','codex'}
 assert all(p['rc']==0 and p['actual']==p['expected'] for p in profiles)
 assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in raw
 assert 'commit='+source in raw
receipt=(E/'browser-receipt-final.txt').read_text();suite=[l for l in receipt.splitlines() if l.startswith('suite.') and l.split('=',1)[0].endswith('.rc')];assert suite and all(l.endswith('=0') for l in suite);assert 'aggregate_rc=0' in receipt and 'commit_sha='+source in receipt
first_receipt=(E/'browser-receipt.txt').read_text();assert by['browser-all']['rc']==2 and 'aggregate_rc=2' in first_receipt
first_red=[l for l in first_receipt.splitlines() if l.startswith('suite.') and l.split('=',1)[0].endswith('.rc') and not l.endswith('=0')];assert first_red==['suite.renderer_flood_stress.rc=1'],first_red
for n in ['flood-control-base03','flood-control-integration']:assert by[n]['rc']==0
expected_suites=json.loads((E/'BROWSER-REGISTERED-SUITES.json').read_text());assert len(suite)==len(expected_suites)==59
assert {l.split('=',1)[0][6:-3] for l in suite}==set(expected_suites)
identity=json.loads((E/'FROZEN-SOURCE-IDENTITY.json').read_text());assert identity['source']==source
merges=json.loads((D/'MERGES.json').read_text());assert [m['name'] for m in merges]==['N4','C6','HELPER','LT','DD','N6','C5']
if '--git' in sys.argv:
 root=Path(subprocess.check_output(['git','rev-parse','--show-toplevel'],cwd=D,text=True).strip());rel=D.relative_to(root)
 for h,p in entries:
  b=subprocess.check_output(['git','show','HEAD:'+str(rel/p)],cwd=root);assert hashlib.sha256(b).hexdigest()==h,p
 for obj in identity['objects']:
  actual=subprocess.check_output(['git','rev-parse',source+':'+obj['path']],cwd=root,text=True).strip();assert actual==obj['frozen_object']==obj['integration_object'],obj['path']
 first='03b248ba2a940ab4137da3ecb035b221c92bf7a0'
 for m in merges:
  parents=subprocess.check_output(['git','rev-list','--parents','-n','1',m['merge_commit']],cwd=root,text=True).split();assert parents==[m['merge_commit'],first,m['commit']],m['name'];first=m['merge_commit']
 for k in ['LT-final-guard','LT-order-before-reuse','C5-N6-guard','migration-inventory']:
  knife_source=by[k+'-restored-count3']['source'];changed=subprocess.check_output(['git','diff','--name-only',knife_source,source],cwd=root,text=True).splitlines();assert all(p.startswith('docs/') for p in changed),(k,changed)
 changed=subprocess.check_output(['git','diff','--name-only',source,'HEAD'],cwd=root,text=True).splitlines();assert all(p.startswith('docs/') for p in changed),changed
 assert subprocess.check_output(['git','show','03b248ba:VERSION'],cwd=root)==subprocess.check_output(['git','show',source+':VERSION'],cwd=root)
print('VERIFY_OK commands=%d sha_entries=%d fixed_source=%s seven_merges=True m8_five_serial=True cmp4=True'%(len(records),len(entries),source))
