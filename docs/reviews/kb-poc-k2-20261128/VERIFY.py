#!/usr/bin/env python3
"""离线核本件证据、源blob、门与新增范围；不调用网络或测试数据库。"""
import gzip,hashlib,json,pathlib,subprocess
HERE=pathlib.Path(__file__).resolve().parent
ROOT=HERE.parents[2]
for line in (HERE/'SHA256SUMS').read_text().splitlines():
 expected,path=line.split('  ',1);assert hashlib.sha256((HERE/path).read_bytes()).hexdigest()==expected,path
 data=subprocess.check_output(['git','show','HEAD:'+str((HERE/path).relative_to(ROOT))],cwd=ROOT)
 assert hashlib.sha256(data).hexdigest()==expected,'Git evidence unavailable or changed: '+path
g=json.loads((HERE/'GATES.json').read_text());assert g['canonical']['rc']==0 and g['strict']=={'pass':73,'fail':0}
assert g['pg']['counts']=={'pass':126,'fail':0,'skip':0} and g['pg']['private_root_removed'] and not g['pg']['remaining_owned_postgres_pids']
assert g['race']['counts']=={'pass':18,'fail':0,'skip':1} and g['race']['data_races']==0
assert len(g['mutations'])==9 and all(r['baseline']==0 and r['mutant']!=0 and r['restore']==0 and r['assertion_red'] for r in g['mutations'])
manifest=json.loads((HERE/'SOURCE-FILES.json').read_text())
for row in manifest['files']:
 data=subprocess.check_output(['git','show',manifest['commit']+':'+row['path']],cwd=ROOT)
 assert hashlib.sha256(data).hexdigest()==row['sha256'],row['path']
 assert (ROOT/row['path']).read_bytes()==data,row['path']
changes=subprocess.check_output(['git','diff','--name-status',g['scope_base'],'HEAD'],cwd=ROOT,text=True).splitlines()
assert all(r.startswith('A\t') for r in changes),changes
raw=gzip.decompress((HERE/'evidence/canonical.log.gz').read_bytes()).decode();assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in raw
assert all(r['rc']==0 and r['actual']==r['expected']==1368 for r in g['helper_profiles'])
print('VERIFY_OK source_files='+str(len(manifest['files']))+' evidence_sha=all scope=additions_only')
