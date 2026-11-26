#!/usr/bin/env python3
"""Offline reconciliation/gate evidence verifier; no production access."""
from pathlib import Path
import hashlib,json,re,subprocess,gzip
D=Path(__file__).resolve().parent;ROOT=D.parents[2];BASE='71f8a18d6995c379d067ac8d7468a7eb901ecd4c'
def git(*a):return subprocess.check_output(['git',*a],cwd=ROOT)
def check(name,ok):
 if not ok:raise AssertionError(name)
 print('PASS',name)
files=0
for line in (D/'SHA256SUMS').read_text().splitlines():
 h,n=line.split(None,1);p=(D/n).resolve();check('SHA '+n,p.is_relative_to(D) and not p.is_symlink() and hashlib.sha256(p.read_bytes()).hexdigest()==h);files+=1
check('release ancestry',subprocess.run(['git','merge-base','--is-ancestor',BASE,'HEAD'],cwd=ROOT).returncode==0)
check('docs/OpenSpec only',not git('diff',BASE,'HEAD','--','.',':!docs',':!openspec'))
changes=json.loads((D/'CHANGES.json').read_text());audit=json.loads((D/'TASK-AUDIT.json').read_text())
active=[p.name for p in (ROOT/'openspec/changes').iterdir() if p.is_dir() and p.name!='archive' and not p.name.startswith('.')];check('all20 active changes covered',len(changes)==20 and sorted(c['change'] for c in changes)==sorted(active) and all((ROOT/'openspec/changes'/n/'tasks.md').is_file() for n in active))
check('archive0 justified all have pending',all(c['open'] and not c['archive'] for c in changes) and json.loads((D/'ARCHIVE.json').read_text())['executed']==[])
check('archive original tree unchanged',git('ls-tree','-r',BASE,'--','openspec/changes/archive')==git('ls-tree','-r','HEAD','--','openspec/changes/archive'))
rows=done=0
for ch in audit:
 path='openspec/changes/'+ch['change']+'/tasks.md';old=git('show',BASE+':'+path).decode();cur=(ROOT/path).read_text()
 check('original bytes retained '+ch['change'],hashlib.sha256(old.encode()).hexdigest()==ch['original_sha256'] and cur.startswith(old))
 a=re.findall(r'^\s*- \[([ xX])\] (.+)$',old,re.M);b=re.findall(r'^\s*- \[([ xX])\] (.+)$',cur,re.M)
 check('same task states/text plus handoff '+ch['change'],a==b and 'S-R66-CLOSEOUT 交接' in cur and any(s==' ' for s,t in b))
 for i in ch['items']:
  rows+=1;done+=i['completed'];p,ref=i['coordinate'].split(' @ ');check('coordinate '+ch['change']+'/'+i['task'],subprocess.run(['git','cat-file','-e',ref+':'+p],cwd=ROOT).returncode==0)
check('206 tasks171 done35 pending',rows==206 and done==171)
check('Mac field task still unchecked','- [ ] T-04' in (ROOT/'openspec/changes/console-safari-ux/tasks.md').read_text())
for name in ('go-all','helper-all','strict','strict-delivery','coords-final','coords-global'):
 m=json.loads((D/'evidence'/(name+'.json')).read_text());check('gate '+name,m['rc']==0 and m['uid']==1001)
 e=m['env'];check('norm PG strict env '+name,e['HUB_TEST_PG_STRICT']=='1' and e['HUB_TEST_PG_SKIP_OK']=='0' and e['TZ']=='UTC' and not any(k.startswith(('SH_','DINGWEI_')) for k in e))
 if name in ('go-all','helper-all'):
  check('no spec/product drift after gate '+name,not git('diff',m['head'],'HEAD','--','.',':!docs'))
s=json.loads((D/'evidence/GO-SUMMARY.json').read_text());check('9 whole packages no failure',len(s['packages'])==9 and all(x['action']=='pass' for x in s['packages']) and s['failed_tests']==0)
with gzip.open(D/'evidence/helper-all.log.gz','rt') as f:text=f.read()
check('canonical complete','BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in text and 'HELPER_INVENTORY_OK files=100' in text)
h=json.loads((D/'evidence/HELPER-SUMMARY.json').read_text());check('profiles1368 each',len(h['profiles'])==2 and all(v['actual']==v['expected']==1368 and v['rc']==0 and v['files']==100 for v in h['profiles']))
check('strict69/0','69 passed, 0 failed' in (D/'evidence/strict-delivery.log').read_text())
check('global coords377/0','SUMMARY checked=377 missing=0' in (D/'evidence/coords-global.log').read_text())
check('own coords207/0','SUMMARY checked=207 missing=0' in (D/'evidence/coords-final.log').read_text())
check('parser byte-identical original', (D/'check_coords.py').read_bytes()==(ROOT/'docs/reviews/openspec-tasks-reconcile/check_coords.py').read_bytes())
release=(ROOT/'docs/runbooks/HUB-RELEASE-ORDER.template.md').read_text();rollback=(ROOT/'docs/runbooks/HUB-ROLLBACK-SYSTEMD.md').read_text()
check('read-only Console opening gate with no bypass','预发开场：先只读核拟用 Console 入口' in release and '不得自动改BasicAuth' in release and '不得以直连Hub200' in release and 'R66-O1根因仍未定' in release)
check('all process pins and full candidate diff after S1','S1恢复旧 Hub 后' in release and '相对冻结候选的完整逐行diff' in release and 'OPENING_HUB_PID' in release and '422876→738946' in rollback and 'reset-failed只清systemd失败态' in rollback)
print('VERIFY_PASS files='+str(files)+' tasks='+str(rows)+' archive0')
