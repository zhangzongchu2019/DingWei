#!/usr/bin/env python3
"""Recompute delivery evidence; does not substitute for independent live tests."""
import collections,hashlib,json,pathlib,re,subprocess
r=pathlib.Path(__file__).resolve().parent
root=r.parents[2]
def load(p):return json.loads((r/p).read_text())
def git(*args):return subprocess.check_output(['git',*args],cwd=root,text=True).strip()
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
manifest={}
for line in (r/'SHA256SUMS').read_text().splitlines():
 digest,p=line.split('  ',1)
 assert not pathlib.Path(p).is_absolute() and '..' not in pathlib.Path(p).parts
 assert p not in manifest and not (r/p).is_symlink()
 assert sha(r/p)==digest,p
 manifest[p]=digest
assert set(manifest)=={str(p.relative_to(r)) for p in r.rglob('*') if p.is_file() and p!=r/'SHA256SUMS'}
s=load('SOURCE.json');src=s['source'];base=s['base']
assert git('rev-parse',src+'^{tree}')==s['tree']
subprocess.run(['git','merge-base','--is-ancestor',base,src],cwd=root,check=True)
assert [p for p in git('diff','--name-only',base,src).splitlines() if not p.startswith(('docs/','openspec/'))]==[f['path'] for f in s['files']]
for row in s['files']:
 assert git('rev-parse',src+':'+row['path'])==row['blob']
 assert hashlib.sha256(subprocess.check_output(['git','show',src+':'+row['path']],cwd=root)).hexdigest()==row['sha256']
 assert sha(root/row['path'])==row['sha256']
for p in git('diff','--name-only',src,'HEAD').splitlines():assert p.startswith(('docs/','openspec/')),p
for p in ['VERSION','internal/version/version.go','tools/sessionhelper/sessionhelper/__init__.py','tools/sessionhelper/requirements-runtime.lock','internal/extshared/external_reply.go','internal/m8/reply_to_origin.go']:
 assert not git('diff',base,src,'--',p),p
assert not git('diff','--name-only',base,src,'--','internal/store')
assert set(git('diff','--name-only',base,src,'--','tools/sessionhelper').splitlines())=={
 'tools/sessionhelper/sessionhelper/outbound_receipt.py','tools/sessionhelper/sessionhelper/send_dingwei.py','tools/sessionhelper/tests/test_outbound_receipt.py','tools/sessionhelper/sessionhelper/outbound_queue.py','tools/sessionhelper/tests/test_outbound_queue.py'}
g=load('GATES.json');assert g['source']==src
def metadata(label):
 d=load('evidence/'+label+'.json')
 assert d['rc']==0 and d['uid']==1001,(label,d['rc'])
 e=d['env'];assert e['TZ']=='UTC' and e['HUB_TEST_PG_STRICT']=='1' and e['HUB_TEST_PG_SKIP_OK']=='0'
 assert not any(k.startswith(('SH_','DINGWEI_')) for k in e)
 assert e['HOME'].startswith('/tmp/') and 'locked-venv/bin' in e['PATH']
 return d
packages={};skips=[]
for label in ['go-final-other','go-prefix-final']:
 dmeta=metadata(label)
 outputs=collections.defaultdict(str)
 for line in (r/('evidence/'+label+'.log')).read_text().splitlines():
  try:d=json.loads(line)
  except json.JSONDecodeError:continue
  if not isinstance(d,dict) or 'Action' not in d:continue
  p=d.get('Package');test=d.get('Test');action=d['Action']
  assert action!='fail',(label,p,test)
  if test:
   if label=='go-final-other' and p.rsplit('/',1)[-1] in ('workpulse','version'):continue
   packages.setdefault(p,collections.Counter())
   if action in ('pass','skip'):packages[p][action]+=1
   if action=='output':outputs[p,test]+=d.get('Output','')
   if action=='skip':skips.append((p,test))
  elif action=='pass' and not (label=='go-final-other' and p.rsplit('/',1)[-1] in ('workpulse','version')):packages.setdefault(p,collections.Counter())['package_rc']=0
assert len(packages)==12,len(packages)
for row in g['go']['reuse_proof']:
 assert not git('diff','--name-only',row['prior_head'],src,'--',row['path']),row
assert metadata('go-prefix-final')['head']==src
actual={p:dict(c) for p,c in packages.items()}
assert actual==g['go']['packages'],(actual,g['go']['packages'])
assert len(skips)==g['go']['skip']
for suffix in ['cmd/workpulse','internal/changeflow','internal/coordinatereview','internal/specconfirm','internal/specread','internal/taskdispatch','internal/store','internal/m8']:
 assert any(p.endswith('/'+suffix) and c.get('package_rc')==0 for p,c in packages.items()),suffix
assert metadata('canonical-prefix-final')['head']==src
text=(r/'evidence/canonical-prefix-final.log').read_text()
rows=[json.loads(x) for x in re.findall(r'HELPER_GATE_RESULT (\{[^\n]+\})',text)]
assert {x['profile'] for x in rows}=={'claude','codex'}
assert all(x['rc']==0 and x['actual']==x['expected']==1368 and x['files']==100 for x in rows),rows
assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in text
for v in ['310','312']:
 metadata('helper-prefix'+v)
 t=(r/('evidence/helper-prefix'+v+'.log')).read_text()
 assert 'Ran 73 tests' in t and t.rstrip().endswith('OK')
 assert load('RUNTIME.json')[v]['version'].startswith('3.10.' if v=='310' else '3.12.')
metadata('browser-idle')
receipt=(r/'evidence/browser-idle.receipt').read_text()
rcs=re.findall(r'^suite\.([^=]+)\.rc=(\d+)$',receipt,re.M)
assert len(rcs)==68 and all(rc=='0' for _,rc in rcs),(len(rcs),rcs)
assert 'aggregate_rc=0' in receipt
assert {'console_pwa_webkit','console_pwa_real_webkit'} <= {n for n,_ in rcs}
for label in ['openspec-delivery','coords-delivery']:metadata(label)
assert 'Totals: 68 passed, 0 failed' in (r/'evidence/openspec-delivery.log').read_text()
assert 'SUMMARY checked=377 missing=0' in (r/'evidence/coords-delivery.log').read_text()
k=load('KNIVES.json');assert k['source']==src and k['missing_target_selfcheck']
assert len(k['rows'])==25 and len({x['knife'] for x in k['rows']})==16
for row in k['rows']:
 assert row['target_count']==1 and row['red']['rc']!=0 and row['restored']['rc']==0
 text=(r/'evidence'/row['evidence_group']/row['red']['log']).read_text()
 assert row['expected_red'] in text and 'build failed' not in text,row
m8=(r/'evidence/go-prefix-final.log').read_text()
for sentence in ['EXT_TARGET_HELPER_ROUNDTRIP 0.2.3.41','EXT_TARGET_HELPER_ROUNDTRIP current','hub_durable_queued']:
 assert sentence in m8,sentence
assert not (root/'internal/m8/ext_target_fix_test.go').is_symlink()
print(json.dumps({'result':'VERIFY_PASS','files':len(manifest),'source':src,'Go_packages':12,'Go_pass':sum(c['pass'] for c in packages.values()),'Go_skip':len(skips),'helper_each':1368,'helper_runtime_each':73,'browser_suites':68,'knives':16,'red_restored_runs':25}))
