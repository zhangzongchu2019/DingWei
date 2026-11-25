from pathlib import Path
import json,hashlib,subprocess,re
D=Path(__file__).resolve().parent;R=D.parents[2];E=D/'evidence'
read=lambda n:json.loads((E/n).read_text())
for name in ['B-go','B-helper','B-strict','B-coords']:assert read(name+'.json')['rc']==0,name
s=read('GO-SUMMARY.json');assert s['fail']==0 and len(s['packages'])==8 and all(p['status']=='pass'for p in s['packages'])
h=read('HELPER-SUMMARY.json');assert {p['profile']for p in h['profiles']}=={'claude','codex'} and all(p['actual']==p['expected']==1344 and p['files']==99 and p['rc']==0 for p in h['profiles'])
env=read('ENV-B.json');assert env['HUB_TEST_PG_STRICT']=='1' and env['HUB_TEST_PG_SKIP_OK']=='0' and env['TZ']=='UTC' and not any(k.startswith(('SH_','DINGWEI_'))for k in env)
x=json.loads((D/'TASK-AUDIT.json').read_text());assert len(x['changes'])==17 and len(x['rows'])==191
assert sum(r['after']for r in x['rows'])==160
archive=[p['change']for p in x['changes']if p['archive']];assert archive==['r64-unknown-delivery-operations']
assert len(list((R/'openspec/changes').glob('*/tasks.md')))==16
for c in x['changes']:
 p=R/'openspec/changes'/c['change']/'tasks.md'
 if c['archive']:
  assert not p.exists();p=R/'openspec/changes/archive/2026-11-25-r64-unknown-delivery-operations/tasks.md';assert p.exists() and '- [ ]'not in p.read_text()
 else:assert p.exists()and'- [ ]'in p.read_text()
assert (R/'openspec/specs/unconfirmed-delivery-operations/context.md').exists()
purpose=(R/'openspec/specs/unconfirmed-delivery-operations/spec.md').read_text().split('## Purpose',1)[1].split('## Requirements',1)[0];assert len(purpose.strip())>50 and 'TBD'not in purpose
assert not subprocess.check_output(['git','diff','--name-only',x['base'],'HEAD','--',':!openspec',':!docs/reviews/r64b-closeout-20261125'],cwd=R).strip()
subprocess.run(['python3',str(D/'CHECK_COORDS.py')],cwd=R,check=True,stdout=subprocess.DEVNULL)
n=0
for line in(D/'SHA256SUMS').read_text().splitlines():
 sha,p=line.split('  ',1);assert hashlib.sha256((D/p).read_bytes()).hexdigest()==sha,p;n+=1
print('B VERIFY rc0 files='+str(n)+' changes=17 archived=1 retained=16 task_source=191/0-missing product_delta=0')
