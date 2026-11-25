#!/usr/bin/env python3
"""Offline closeout verification; requires referenced Git objects, never production."""
import gzip,hashlib,json,re,subprocess,sys
from pathlib import Path
D=Path(__file__).resolve().parent
ROOT=D.parents[2]
BASE='5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7'
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT)
def check(name,condition):
 if not condition:raise AssertionError(name)
 print('PASS',name)
count=0
for line in (D/'SHA256SUMS').read_text().splitlines():
 h,f=line.split(None,1);p=(D/f).resolve();check('SHA '+f,p.is_relative_to(D) and hashlib.sha256(p.read_bytes()).hexdigest()==h);count+=1
check('base ancestor',subprocess.run(['git','merge-base','--is-ancestor',BASE,'HEAD'],cwd=ROOT).returncode==0)
changed=git('diff','--name-only',BASE,'HEAD').decode().splitlines()
check('docs/openspec only',all(p.startswith(('docs/','openspec/')) for p in changed))
check('source/test/helper/version zero diff',not git('diff',BASE,'HEAD','--','.',':!docs',':!openspec'))
changes=json.loads((D/'CHANGES.json').read_text())
actual=sorted(p.parent.name for p in (ROOT/'openspec/changes').glob('*/tasks.md'))
check('all 17 active changes represented',actual==sorted(r['change'] for r in changes) and len(actual)==17)
original_archive=git('ls-tree','-r',BASE,'--','openspec/changes/archive')
check('archive remains unchanged: zero eligible',original_archive==git('ls-tree','-r','HEAD','--','openspec/changes/archive'))
for change in changes:
 text=(ROOT/'openspec/changes'/change['change']/'tasks.md').read_text()
 tasks=re.findall(r'^\s*- \[([xX ])\].*$',text,re.M)
 check('pending keeps '+change['change'],len(tasks)==change['total'] and sum(x.lower()=='x' for x in tasks)==change['completed'] and ' ' in tasks and not change['archive'])
 check('handoff '+change['change'],'## r64c清账交接（2026-11-25）' in text)
audit=json.loads((D/'TASK-AUDIT.json').read_text());rows=audit['rows']
for row in rows:
 if row['original'] is not None:
  src=git('show',row['source_commit']+':'+row['source_path']).decode().splitlines()
  check('source '+row['change']+'/'+row['task'],src[row['source_line']-1]==row['original'] and row['before']==row['after'])
 check('evidence '+row['change']+'/'+row['task'],subprocess.run(['git','cat-file','-e',row['evidence_commit']+':'+row['evidence_path']],cwd=ROOT).returncode==0)
check('191 tasks, 32 open',len(rows)==191 and sum(not r['after'] for r in rows)==32)
check('FRA owner live still open','- [ ] T-07' in (ROOT/'openspec/changes/feishu-visible-return-address-a/tasks.md').read_text())
for name in ('go-all','helper-all','strict','coords','coords-global'):
 m=json.loads((D/'evidence'/(name+'.json')).read_text())
 check('gate '+name,m['rc']==0 and m['uid']==1001)
 check('isolated strict env '+name,m['env']['HUB_TEST_PG_STRICT']=='1' and m['env']['HUB_TEST_PG_SKIP_OK']=='0' and m['env']['TZ']=='UTC' and not any(k.startswith(('SH_','DINGWEI_')) for k in m['env']))
summary=json.loads((D/'evidence/GO-SUMMARY.json').read_text())
check('all nine packages PASS',len(summary['packages'])==9 and all(x['action']=='pass' for x in summary['packages']))
check('no Go fails',summary['failed_tests']==0)
check('strict 66/0','66 passed, 0 failed' in (D/'evidence/strict.log').read_text())
check('coordinates 195/0','SUMMARY checked=195 missing=0' in (D/'evidence/coords.log').read_text())
check('global coordinates 377/0','SUMMARY checked=377 missing=0' in (D/'evidence/coords-global.log').read_text())
check('canonical completed','BUILD_TESTS_OK' in (D/'evidence/helper-all.log').read_text())
print('VERIFY_PASS files='+str(count))
