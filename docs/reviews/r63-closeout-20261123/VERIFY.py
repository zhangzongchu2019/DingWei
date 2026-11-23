#!/usr/bin/env python3
"""只读复核r63清账覆盖、坐标、任务与归档正文；不连接生产。"""
import json,re,subprocess,sys
from pathlib import Path
ROOT=Path(__file__).resolve().parents[3]
HERE=Path(__file__).resolve().parent

def git(*args):
 return subprocess.check_output(['git',*args],cwd=ROOT,text=True)

def boxes(s):
 return [(n,m.group(1).lower()=='x',m.group(2).strip()) for n,line in enumerate(s.splitlines(),1) if (m:=re.match(r'^\s*- \[([ xX])\](.*)$',line))]

def main():
 m=json.loads((HERE/'MANIFEST.json').read_text());base=m['base'];rows=m['rows'];assert len(rows)==184
 paths=git('ls-tree','-r','--name-only',base,'openspec/changes').splitlines()
 paths=[p for p in paths if p.count('/')==3 and p.endswith('/tasks.md')]
 assert len(paths)==15
 expected=set();new=0;pending=0
 for path in paths:
  name=path.split('/')[2];old=git('show',base+':'+path);original=boxes(old)
  subset=[r for r in rows if r['source_path']==path]
  assert len(subset)==len(original),(path,'coverage')
  now=ROOT/path
  if name in m['archive_candidates']:
   assert not now.exists(),name
   now=ROOT/'openspec/changes/archive'/('2026-11-23-'+name)/'tasks.md'
  else:assert now.exists(),name
  current=boxes(now.read_text());assert len(current)==len(original),(name,'task loss/addition')
  for (line,checked,desc),row,(_,after,after_desc) in zip(original,subset,current):
   expected.add((path,line));assert row['baseline_line']==line and row['before']==checked and row['description']==desc
   assert row['after']==after and after_desc==desc,(name,line,'task changed except checkbox')
   assert not checked or after,(name,'unchecked completed task')
   new+=after and not checked;pending+=not after
  if name in m['archive_candidates']:assert all(x[1] for x in current),name
 assert expected=={(r['source_path'],r['baseline_line']) for r in rows}
 assert len(expected)==len(rows) and new==10 and pending==26
 for cap,change in [('c5-delivery-archive','c5-delivery-archive'),('extseat-dedup','extseat-dedup-a'),('helper-release-order','helper-release-order'),('r62-n6-failure-notice','r62-n6-failure-notice')]:
  old=git('show',f'{base}:openspec/changes/{change}/specs/{cap}/spec.md')
  new_spec=(ROOT/'openspec/specs'/cap/'spec.md').read_text()
  assert old[old.index('### Requirement:'):].strip()==new_spec[new_spec.index('### Requirement:'):].strip(),cap
  purpose=new_spec.split('## Purpose\n',1)[1].split('\n## Requirements',1)[0].strip()
  assert len(purpose)>=50 and 'TBD' not in purpose and '本变更把' in purpose,cap
  assert (ROOT/'openspec/specs'/cap/'context.md').exists(),cap
 for group in m['proofs'].values():
  for path,sha in group:subprocess.run(['git','cat-file','-e',sha+':'+path],cwd=ROOT,check=True)
 protected=['cmd','internal','view-service','tools','scripts','go.mod','go.sum','VERSION','build.sh']
 assert not git('diff',base,'--',*protected).strip(),'product/test drift'
 print('RECONCILE_OK changes=15 tasks=184 newly_checked=10 remaining=26 archive=4 retained=11 specs=4 exact_requirement_bodies=4')
 if '--gates' in sys.argv:
  gates=json.loads((HERE/'evidence/GATES.json').read_text());assert len(gates)==9 and all(g['rc']==0 for g in gates)
  assert 'Totals: 56 passed, 0 failed' in (HERE/'evidence/strict.log').read_text()
  print('GATES_OK canonical=0 packages=8/8 rc0 strict=56/0')
 return 0
if __name__=='__main__':raise SystemExit(main())
