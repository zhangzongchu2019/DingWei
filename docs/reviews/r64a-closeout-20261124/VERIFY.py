"""r64a清账、归档、需求正文与产品边界复核；不连接生产。"""
from pathlib import Path
import subprocess,json,re,hashlib,gzip,sys
D=Path(__file__).resolve().parent;R=D.parents[2]
def git(*a):return subprocess.check_output(['git',*a],cwd=R).decode()
def boxes(t):return[(m.group(1)=='x',m.group(2))for l in t.splitlines()if(m:=re.match(r'^\s*- \[([ x])\]\s*(.*)$',l))]
m=json.loads((D/'MANIFEST.json').read_text());base=m['base'];archive=m['archive_candidates'];names=sorted(p.name for p in(R/'openspec/changes').iterdir()if p.is_dir()and p.name!='archive');assert len(names)==13 and set(names)==set(m['retained'])
rows=m['rows'];assert len(rows)==155 and sum(not x['before']and x['after']for x in rows)==1 and len(m['added_pending'])==2
pending=0
for name in sorted({x['change']for x in rows}):
 path='openspec/changes/'+name+'/tasks.md';old=boxes(git('show',base+':'+path));rr=[x for x in rows if x['change']==name];assert len(old)==len(rr)
 afterpath=R/path if name not in archive else R/'openspec/changes/archive'/('2026-11-24-'+name)/'tasks.md';now=boxes(afterpath.read_text());extra=[x for x in m['added_pending']if x['change']==name];assert len(now)==len(old)+len(extra)
 for before,row,after in zip(old,rr,now):
  assert before==(row['before'],row['description'])and after==(row['after'],row['description']);assert not before[0]or after[0]
  for p,sha in row['proofs']:subprocess.run(['git','cat-file','-e',sha+':'+p],cwd=R,check=True)
 for added in extra:assert added['task'].split('] ',1)[1]==now[-1][1]and not now[-1][0]
 pending+=sum(not b for b,_ in now)
 if name in archive:
  assert all(b for b,_ in now)
  original=git('ls-tree','-r','--name-only',base,'--','openspec/changes/'+name).splitlines()
  for p in original:
   if p.endswith('/tasks.md'):continue
   moved=R/'openspec/changes/archive'/('2026-11-24-'+name)/Path(p).relative_to('openspec/changes/'+name)
   assert moved.read_text()==git('show',base+':'+p),p
assert pending==28
for change,cap in [('helper-feishu-out-send','helper-outbound-recovery'),('r64a-reply-identity-archive-readonly','c5-delivery-archive'),('r64a-reply-identity-archive-readonly','r62-n6-failure-notice')]:
 old=git('show',base+':openspec/specs/'+cap+'/spec.md');new=(R/'openspec/specs'/cap/'spec.md').read_text();delta=(R/'openspec/changes/archive'/('2026-11-24-'+change)/'specs'/cap/'spec.md').read_text().split('## ADDED Requirements',1)[1].strip();assert new==old.rstrip()+'\n\n'+delta+'\n',cap
 assert(R/'openspec/specs'/cap/'context.md').exists()and'TBD'not in new.split('## Requirements',1)[0]
protected=['cmd','internal','view-service','tools','scripts','deploy','VERSION','build.sh','go.mod','go.sum'];assert not git('diff',base,'HEAD','--',*protected).strip()
print('RECONCILE_OK changes=16 original_tasks=155 newly_checked=1 pending_added=2 remaining_tasks=28 archived=3 retained=13 specs_updated=3 product_diff=0')
if '--gates'in sys.argv:
 E=D/'evidence';go=json.loads((E/'go.json').read_text());helper=json.loads((E/'helper.json').read_text());strict=json.loads((E/'strict.json').read_text());assert all(x['rc']==0 and x['uid']==1001 and x['source']=='d362a6cc52323b27b84e51741d861e21c482bbfc' for x in[go,helper,strict]);stats=json.loads((E/'GO-STATS-SKIPS.json').read_text());assert len(stats)==8 and all(x['package_rc']=='pass'for x in stats.values());assert'Totals: 58 passed, 0 failed'in gzip.decompress((E/'strict.log.gz').read_bytes()).decode();assert'SUMMARY checked=553 missing=0'in gzip.decompress((E/'check_coords.log.gz').read_bytes()).decode();assert'BUILD_TESTS_OK'in gzip.decompress((E/'helper.log.gz').read_bytes()).decode()
 text=gzip.decompress((E/'helper.log.gz').read_bytes()).decode();profiles=[json.loads(l.split('HELPER_GATE_RESULT ',1)[1])for l in text.splitlines()if'HELPER_GATE_RESULT 'in l];assert len(profiles)==2 and all(x['rc']==0 and x['actual']==x['expected']==1344 and x['files']==99 for x in profiles)
 for l in(D/'SHA256SUMS').read_text().splitlines():
  h,p=l.split('  ',1);assert hashlib.sha256((D/p).read_bytes()).hexdigest()==h,p
 print('GATES_OK packages=8/8 PG_STRICT=1 helper=0 strict=58/0 coords=553/0')
