#!/usr/bin/env python3
"""核验此次测试增量及原冻结交件，不把历史日志当成本次读数。"""
from pathlib import Path
import gzip,hashlib,json,re,subprocess,tempfile
D=Path(__file__).resolve().parent
W=D.parents[2]
def git(*args):return subprocess.check_output(['git',*args],cwd=W,text=True).strip()
def rawgit(*args):return subprocess.check_output(['git',*args],cwd=W)
def sha(raw):return hashlib.sha256(raw).hexdigest()
M=json.loads((D/'SUMMARY.json').read_text());S=M['source'];B=M['base_tip'];V=M['viewport_commit']
assert git('merge-base','--is-ancestor',B,S)==''
assert git('diff','--name-only',B,S)=='view-service/console-mobile-regression.js'
assert not git('diff','--name-only',S,'--','internal','view-service','tools','scripts','VERSION')
p='view-service/console-mobile-regression.js'
assert (W/p).read_bytes()==rawgit('show',S+':'+p)
a=rawgit('show',B+':'+p).decode().splitlines();b=rawgit('show',V+':'+p).decode().splitlines()
assert len(b)==len(a)+8
# 八行新增，不删去或更改任何既有语句。
it=iter(b);assert all(any(x==y for y in it) for x in a)
old=rawgit('show',V+':'+p).decode()
line="      if(vp.width===393)assert.strictEqual(await page.evaluate(()=>devicePixelRatio),3,'iPhone target must use DPR3');\n"
expected=old.replace(line,'').replace("        await page.goto(`${base}/console/login`);\n","        await page.goto(`${base}/console/login`);\n        // Read DPR after viewport meta is active; about:blank may use a scaled 980px layout.\n"+line.replace('      if','        if'))
assert rawgit('show',S+':'+p).decode()==expected
checks=0
for line in (D/'SHA256SUMS').read_text().splitlines():
 h,p=line.split('  ',1);assert sha((D/p).read_bytes())==h,p;checks+=1
records={}
for p in (D/'evidence').glob('*.json'):
 j=json.loads(p.read_text());log=gzip.decompress(p.with_suffix('.log.gz').read_bytes())
 assert sha(log)==j['sha256'] and j['source']==(V if p.stem=='canonical' else S) and j['dirty_status']==[],p.name
 records[p.stem]=(j,log.decode())
for e in M['engines']:
 n=e['name'];j,pos=records[n+'-positive'];k,knife=records[n+'-knife']
 assert j['rc']==0 and k['rc']==1
 expected=f"ENGINE={e['engine']} VERSION={e['version']}"
 assert expected in pos and expected in knife
 assert 'passed=38 failed=0 mutation=none' in pos
 assert 'passed=35 failed=3 mutation=m2-viewport' in knife
 assert sum('FAIL M2-8' in l and e['red_assertion'] in l for l in knife.splitlines())==3
 assert all(round(float(v['css'][:-2]))==round(v['height']) for v in e['positive_values'])
 assert len(e['positive_values'])==len(e['knife_values'])==3
 assert j['command'][1]=='view-service/console-mobile-regression.js'
 assert k['command'][1:] in ([j['command'][1],'--mutate=m2-viewport'],j['command'][1:]+['--mutate=m2-viewport'])
 if n=='webkit266':continue
 login=records[n+'-login'][1];els=json.loads(login[login.index('{'):])['elements']
 old=[x['id'] for x in els if x['oldIncluded']];new=[x['id'] for x in els if x['newIncluded']]
 assert old==new==['pwUser','pwPass','pwGo','fsUser','fsGo']
 assert all(x['height']==44 for x in els if x['newIncluded'])
records_dev={}
for p in (D/'development').glob('*.json'):
 j=json.loads(p.read_text());raw=gzip.decompress(p.with_suffix('.log.gz').read_bytes());assert sha(raw)==j['sha256'];records_dev[p.stem]=(j,raw.decode())
j,old=records_dev['original153-knife'];assert j['rc']==0 and 'VERSION=153.0.8010.12' in old and 'passed=38 failed=0 mutation=m2-viewport' in old
j,canonical=records['canonical'];assert j['rc']==0 and 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in canonical
assert canonical.count('HELPER_GATE_RESULT ')==2 and canonical.count('"actual": 1299')==2
assert records['strict'][0]['rc']==0
# 原 VERIFY 有“工作树=原固定源”约束，保留其原文，放回原 tip 独立核；不放宽原闸。
with tempfile.TemporaryDirectory(prefix='mobile2-historical-') as t:
 temp=Path(t)/'worktree'
 subprocess.run(['git','worktree','add','--detach','--quiet',str(temp),B],cwd=W,check=True)
 try:subprocess.run(['python3','docs/reviews/mobile2/VERIFY.py','--git'],cwd=temp,check=True)
 finally:subprocess.run(['git','worktree','remove',str(temp)],cwd=W,check=True)
print(f'FOLLOWUP_VERIFY_OK source={S} hashes={checks} engines=4 registered_positive=38x4 registered_knife=35pass3failx4 historical_original_verified=true')
