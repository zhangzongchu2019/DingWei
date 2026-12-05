from pathlib import Path
import hashlib,gzip,json,subprocess,collections,re
p=Path(__file__).resolve().parent;e=p/'evidence'
for x in json.loads((p/'MANIFEST.json').read_text()):
 b=(e/x['file']).read_bytes();assert len(b)==x['stored_bytes']and hashlib.sha256(b).hexdigest()==x['stored_sha256'];raw=gzip.decompress(b)if x['file'].endswith('.gz')else b;assert len(raw)==x['raw_bytes']and hashlib.sha256(raw).hexdigest()==x['raw_sha256']
def read(name):
 q=e/name
 return json.loads(q.read_text()if q.exists()else gzip.decompress((e/(name+'.gz')).read_bytes()))
s=read('SOURCE.json')['SOURCE']
for name in ('canonical','browser-final-chromium','browser-final-webkit','strict','old-binary-compat','old-hub-compat','mutation-restored','m8-candidate-retest'):
 r=read(name+'.RUN.json');assert r['rc']==0 and r['SOURCE']==s
rp=read('race-three.RUN.json');assert rp['SOURCE']==s and rp['kind'].startswith('derived')and rp['rc']in(0,1)and rp['all_shards_native_rc0']==(rp['rc']==0)and rp['all_shards_exactly_three_runs_each'];assert len(rp['native_complete_count3_package_PASS'])==5
for x in rp['inputs']:assert hashlib.sha256((gzip.decompress((e/(x['file']+'.gz')).read_bytes())if not(e/x['file']).exists()else(e/x['file']).read_bytes())).hexdigest()==x['sha256']
def raw(name):
 q=e/name
 return q.read_bytes()if q.exists()else gzip.decompress((e/(name+'.gz')).read_bytes())
plan=read('race-exhaustive-shard-plan.json');assert plan['SOURCE']==s
for pkg in plan['remaining_packages']:
 name='race-list-'+pkg.replace('/','-')+'.log';inventory=raw(name).decode().splitlines();assert not any(re.fullmatch(r'(Fuzz|Example)\w*',x)for x in inventory)
 expected={x for x in inventory if re.fullmatch(r'Test\w+',x)};parts=[p for p in plan['plans']if p['package']==pkg];actual=[n for p in parts for n in p['tests']];assert set(actual)==expected and len(actual)==len(expected)
for part in plan['plans']:
 name='race-shard-'+part['name'];r=read(name+'.RUN.json');assert r['SOURCE']==s and r['rc']in(0,1)and r['coverage_exact_three']
 rows=[json.loads(x)for x in raw(name+'.log').splitlines()if x.startswith(b'{')]
 runs=collections.Counter(x['Test']for x in rows if x.get('Action')=='run'and'Test'in x and'/'not in x['Test'])
 ends=collections.Counter(x['Test']for x in rows if x.get('Action')in('pass','fail','skip')and'Test'in x and'/'not in x['Test'])
 assert dict(runs)==dict(ends)=={n:3 for n in part['tests']}
 terminal=[x['Action']for x in rows if x.get('Action')in('pass','fail')and'Test'not in x];assert terminal==['pass'if r['rc']==0 else'fail']
original=raw('standard-tmp-race-three.log').splitlines(keepends=True);selected=[]
for line in original:
 try:x=json.loads(line)
 except ValueError:continue
 if x.get('Package')in rp['native_complete_count3_package_PASS']:selected.append(line)
for pkg in rp['native_complete_count3_package_PASS']:
 rows=[json.loads(l)for l in selected if json.loads(l).get('Package')==pkg];assert len([x for x in rows if x.get('Action')=='pass'and'Test'not in x])==1;assert not any(x.get('Action')=='fail'for x in rows)
 runs=collections.Counter(x['Test']for x in rows if x.get('Action')=='run'and'Test'in x and'/'not in x['Test']);ends=collections.Counter(x['Test']for x in rows if x.get('Action')in('pass','skip')and'Test'in x and'/'not in x['Test']);assert runs and runs==ends and set(runs.values())=={3}
derived=b''.join(selected)+b''.join(raw('race-shard-'+x['name']+'.log')for x in plan['plans']);assert derived==raw('race-three.log')and hashlib.sha256(derived).hexdigest()==rp['derived_log_sha256']
pg=read('pg-full.RUN.json');assert pg['SOURCE']==s and pg['rc']==1;assert read('pg-final-per-package-proof.json')['all_eight_packages_have_complete_PASS']
m=read('mutation-results.json');assert len(m)==11 and all(x['business_red']for x in m[:-1])and m[-1]['rc']==0
assert hashlib.sha256((p/'0126_extconsole_session.sql').read_bytes()).hexdigest()==read('migration-additive.json')['raw_ddl_sha256']
subprocess.run(['sha256sum','-c','SHA256SUMS'],cwd=p,check=True,stdout=subprocess.DEVNULL)
print('VERIFY_OK artifacts='+str(len(json.loads((p/'MANIFEST.json').read_text())))+' SOURCE='+s)
