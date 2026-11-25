#!/usr/bin/env python3
"""离线验证Git/任务/门证据，无网络或生产操作。"""
from pathlib import Path
import subprocess,re,json,hashlib,gzip
D=Path(__file__).resolve().parent;ROOT=D.parents[2];BASE='5439ddb112c65e38668d389c7df8f00d6193797f'
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT)
def check(n,x):
 if not x:raise AssertionError(n)
 print('PASS',n)
count=0
for l in (D/'SHA256SUMS').read_text().splitlines():
 h,n=l.split(None,1);p=(D/n).resolve();check('SHA '+n,p.is_relative_to(D) and hashlib.sha256(p.read_bytes()).hexdigest()==h);count+=1
check('base ancestry',subprocess.run(['git','merge-base','--is-ancestor',BASE,'HEAD'],cwd=ROOT).returncode==0)
check('runtime/test/version/migration zero diff',not git('diff',BASE,'HEAD','--','.',':!docs',':!openspec'))
changes=json.loads((D/'CHANGES.json').read_text());audit=json.loads((D/'TASK-AUDIT.json').read_text())
check('19 changes full coverage',len(changes)==19 and sorted(x['change'] for x in changes)==sorted(p.parent.name for p in (ROOT/'openspec/changes').glob('*/tasks.md')))
check('archive zero, original archive unchanged',all(not x['archive'] for x in changes) and git('ls-tree','-r',BASE,'--','openspec/changes/archive')==git('ls-tree','-r','HEAD','--','openspec/changes/archive'))
rows=0;done=0
for ch in audit:
 p='openspec/changes/'+ch['change']+'/tasks.md';old=git('show',BASE+':'+p).decode();current=(ROOT/p).read_text()
 check('original bytes retained '+ch['change'],hashlib.sha256(old.encode()).hexdigest()==ch['original_sha256'] and current.startswith(old))
 a=re.findall(r'^\s*- \[([ xX])\] (.+)$',old,re.M);b=re.findall(r'^\s*- \[([ xX])\] (.+)$',current,re.M)
 check('task states/text preserved '+ch['change'],a==b and any(st==' ' for st,_ in b) and 'S-R65-CLOSEOUT 交接' in current)
 for item in ch['items']:
  rows+=1;done+=item['completed'];coord=item['coordinate'];path,ref=coord.split(' @ ');check('Git evidence '+ch['change']+'/'+item['task'],subprocess.run(['git','cat-file','-e',ref+':'+path],cwd=ROOT).returncode==0)
check('202 tasks168 done34 pending',rows==202 and done==168)
for name,task in [('external-send-result-b','T-06'),('external-mcp-target-reply','T-05'),('feishu-visible-return-address-a','T-07')]:check('real window still unchecked '+name,('- [ ] '+task) in (ROOT/'openspec/changes'/name/'tasks.md').read_text())
for name in ['go-all','helper-all','strict','strict-delivery','coords-delivery','coords-global']:
 m=json.loads((D/'evidence'/(name+'.json')).read_text());check('gate '+name,m['rc']==0 and m['uid']==1001)
 e=m['env'];check('isolated PG strict env '+name,e['HUB_TEST_PG_STRICT']=='1' and e['HUB_TEST_PG_SKIP_OK']=='0' and e['TZ']=='UTC' and not any(k.startswith(('SH_','DINGWEI_')) for k in e))
s=json.loads((D/'evidence/GO-SUMMARY.json').read_text());check('9 whole packages rc0',len(s['packages'])==9 and all(p['action']=='pass' for p in s['packages']) and s['failed_tests']==0)
with gzip.open(D/'evidence/helper-all.log.gz','rt') as f:text=f.read()
check('full canonical completed','BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in text and 'HELPER_INVENTORY_OK files=100' in text)
h=json.loads((D/'evidence/HELPER-SUMMARY.json').read_text());check('two profiles1368 each and python27/313 shell2',len(h['profiles'])==2 and all(x['actual']==x['expected']==1368 and x['rc']==0 and x['files']==100 for x in h['profiles']) and h['python_files']==27 and h['python_cases']==313 and h['shell_files']==2)
check('strict68/0','68 passed, 0 failed' in (D/'evidence/strict.log').read_text())
check('original coords377/0','SUMMARY checked=377 missing=0' in (D/'evidence/coords-global.log').read_text())
check('new coords zero missing',bool(re.search(r'SUMMARY checked=\d+ missing=0',(D/'evidence/coords-delivery.log').read_text())))
release=(ROOT/'docs/runbooks/HUB-RELEASE-ORDER.template.md').read_text();rollback=(ROOT/'docs/runbooks/HUB-ROLLBACK-SYSTEMD.md').read_text()
check('official Go O-1 documented','Debian/Ubuntu' in release and 'golang.org/toolchain' in release and 'readlink -f' in release and '0c400948' in release)
check('reset-failed after evidence before approved restart','systemctl reset-failed <Hub unit>' in rollback and 'StartLimitBurst' in rollback and 'B隔离规则' in rollback)
print('VERIFY_PASS files='+str(count))
