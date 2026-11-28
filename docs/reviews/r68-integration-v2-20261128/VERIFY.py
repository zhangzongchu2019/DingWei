#!/usr/bin/env python3
"""独立重算合并/版本范围、整门计数、跳过差集、SHA与Git证据。"""
from pathlib import Path
import json,hashlib,subprocess,gzip,collections,re
r=Path(__file__).resolve().parent;root=r.parents[2]
def git(*a):return subprocess.check_output(['git',*a],cwd=root).decode().strip()
def raw(name):
 p=r/'evidence'/name
 if p.exists():return p.read_bytes()
 return gzip.decompress(p.with_name(p.name+'.gz').read_bytes())
s=json.loads((r/'evidence/STRUCTURE.json').read_text());source='a9b8023dfa06253d43dac7400aa3bfadcb8810ed';assert s['source']==source
for ref in [s['base'],s['first'],s['second'],source]:subprocess.run(['git','merge-base','--is-ancestor',ref,'HEAD'],cwd=root,check=True)
assert git('show','-s','--format=%P',s['merge1']).split()==[s['base'],s['first']]
assert git('show','-s','--format=%P',s['merge2']).split()==[s['merge1'],s['second']]
for p in git('diff','--name-only',source,'HEAD').splitlines():assert p.startswith(('docs/reviews/r68-integration-v2-20261128/','openspec/changes/r68-integration-v2/')),p
paths=[p for p in git('diff','--name-only',s['old_tip'],'HEAD').splitlines() if not p.startswith(('docs/','openspec/'))];assert paths==s['old_non_doc_differences']==['internal/m8/console_auth.go','view-service/console-hide-dissolved-regression.js']
def names(a,b):return set(git('diff','--name-only',a,b).splitlines())
a=names(s['base'],s['first']);b=names(s['base'],s['second']);assert not a&b and a|b==names(s['base'],s['merge2'])
for ref,paths in [(s['first'],a),(s['second'],b)]:
 for name in paths:assert git('rev-parse',ref+':'+name)==git('rev-parse',s['merge2']+':'+name),name
assert sorted(names(s['merge2'],source))==s['version_files'] and len(s['version_files'])==8
for p in s['version_files']:assert git('rev-parse','HEAD:'+p)==git('rev-parse','f38efec3:'+p),p
assert git('show','HEAD:VERSION')=='0.2.3.50' and not git('diff','--name-only',s['base'],'HEAD','--','*.sql')
for label in ['build','coords','package']:
 m=json.loads((r/'evidence'/label/'RUN.json').read_text());assert m['rc']==0 and m['source']==source and not m['dirty'],(label,m)
strict=json.loads((r/'evidence/strict-final/RUN.json').read_text());assert strict['rc']==0 and '72 passed, 0 failed' in raw('strict-final/raw.log').decode()
canon=raw('build/raw.log').decode();assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in canon
profiles=[json.loads(l.split('HELPER_GATE_RESULT ',1)[1]) for l in canon.splitlines() if l.startswith('HELPER_GATE_RESULT ')];assert len(profiles)==2 and all(x['rc']==0 and x['actual']==1368 for x in profiles)
def parse(name):
 counts=collections.Counter();skip=set()
 for l in raw(name).decode().splitlines():
  try:x=json.loads(l)
  except ValueError:continue
  if x.get('Test') and x.get('Action') in ['pass','fail','skip']:
   counts[x['Action']]+=1
   if x['Action']=='skip':skip.add((x['Package'],x['Test']))
 return counts,skip
cleanmeta=json.loads((r/'evidence/go-clean/RUN.json').read_text());assert cleanmeta['rc']==0 and not cleanmeta['dirty'] and cleanmeta['status_before']==cleanmeta['status_after']=='' and cleanmeta['source']==source
cg,cs=parse('go-clean/raw.log');bg,bs=parse('base-go-full/raw.log');assert not cg['fail'] and not bg['fail'];assert cs==bs
oldmeta=json.loads((r/'evidence/SKIP-DIFF.json').read_text())['old_evidence'];oldraw=subprocess.check_output(['git','show',oldmeta['tip']+':'+oldmeta['path']],cwd=root);assert hashlib.sha256(oldraw).hexdigest()==oldmeta['sha256']
oldskip=set()
for line in gzip.decompress(oldraw).decode().splitlines():
 try:row=json.loads(line)
 except ValueError:continue
 if row.get('Test') and row.get('Action')=='skip':oldskip.add((row['Package'],row['Test']))
assert oldskip==cs
summary=json.loads((r/'evidence/go-clean/PARSED.json').read_text());assert dict(cg)==summary['all_test_events']
bm=json.loads((r/'evidence/browser-clean/RUN.json').read_text());assert bm['rc']==0 and not bm['dirty'] and bm['status_before']==bm['status_after']=='' and bm['source']==source
receipt=(r/'evidence/browser-clean.receipt').read_text();assert 'commit_sha='+source in receipt and 'aggregate_rc=0' in receipt;lines=[l for l in receipt.splitlines() if l.startswith('suite.') and '.rc=' in l];assert len(lines)==76 and all(l.endswith('.rc=0') for l in lines)
browser=raw('browser-clean/raw.log').decode();walls=re.findall(r'IDLE_WALL_MS (\d+)',browser);assert len(walls)==4 and all(int(x)>=180000 for x in walls);assert browser.count('PASS HD7 dissolved snapshot overrides stale online')==2
p=json.loads((r/'evidence/PACKAGE-VERIFIED.json').read_text());assert p['verified'] and p['members']==73 and p['manifest']['commit']==source and p['manifest']['version']=='0.2.3.50' and not p['uploaded']
for name,entry in json.loads((r/'evidence/LOG-HASHES.json').read_text()).items():
 p=r/'evidence'/name;b=p.read_bytes();b=gzip.decompress(b) if entry['compression']=='gzip' else b;assert hashlib.sha256(b).hexdigest()==entry['original_sha256'] and len(b)==entry['original_bytes'],name
for line in (r/'SHA256SUMS').read_text().splitlines():
 sha,name=line.split('  ',1);p=(r/name).resolve();assert p.is_relative_to(r) and hashlib.sha256(p.read_bytes()).hexdigest()==sha,name
 assert git('hash-object',str(p))==git('rev-parse','HEAD:'+p.relative_to(root).as_posix()),name
print('VERIFIED ordered merges/version8/old-runtime-diff2; build+PG+browser76 green; main SKIP diff0; lossless raw SHA and Git objects OK')
