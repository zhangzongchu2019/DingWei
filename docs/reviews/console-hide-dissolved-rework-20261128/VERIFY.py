#!/usr/bin/env python3
"""检查返工产品锚、撤修读数及Git内证据，不启动服务。"""
from pathlib import Path
import hashlib,json,subprocess,gzip
r=Path(__file__).resolve().parent;root=r.parents[2]
def git(*args):return subprocess.check_output(['git',*args],cwd=root)
source='fec4f5a31d9fadb40739e119dd2d6c1e920c82e3';base='7a9293d84d4cf329ecabdbb2a1f218872a7dffa5'
subprocess.run(['git','merge-base','--is-ancestor',source,'HEAD'],cwd=root,check=True)
for p in ['internal/m8/console_auth.go','view-service/console-hide-dissolved-regression.js','tools/run-browser-regressions.py','VERSION']:
 assert git('rev-parse',source+':'+p)==git('rev-parse','HEAD:'+p),p
for row in git('diff','--name-status',source,'HEAD').decode().splitlines():
 status,p=row.split('\t',1);assert p.startswith(('docs/reviews/console-hide-dissolved-rework-20261128/','openspec/changes/console-hide-dissolved-rework/')),(status,p)
code=[p for p in git('diff','--name-only',base,'HEAD').decode().splitlines() if not p.startswith(('docs/','openspec/'))];assert sorted(code)==['internal/m8/console_auth.go','view-service/console-hide-dissolved-regression.js'],code
assert git('rev-parse',base+':VERSION')==git('rev-parse','HEAD:VERSION')
rows=json.loads((r/'evidence/BROWSER-KNIVES.json').read_text());assert len(rows)==10 and all(x['rc']==2 and x['business_failures'] for x in rows)
go=json.loads((r/'evidence/GO-KNIVES.json').read_text());assert len(go['results'])==5 and all(x['rc']==1 and x['business_failures'] for x in go['results'])
for name in ['restored-chromium','restored-webkit','canonical','strict','go-focused']:
 meta=json.loads((r/'evidence'/name/'RUN.json').read_text());assert meta['rc']==0 and meta['source']==source and not meta['dirty'],(name,meta)
for name in ['restored-chromium','restored-webkit']:
 s=(r/'evidence'/name/'raw.log').read_text();assert s.count('PASS HD')==7 and '"agentStillOnline":true' in s and '"panePointerEvents":"none"' in s
for name,entry in json.loads((r/'evidence/LOG-HASHES.json').read_text()).items():
 p=r/'evidence'/name;raw=gzip.decompress(p.read_bytes()) if entry['compression']=='gzip' else p.read_bytes();assert hashlib.sha256(raw).hexdigest()==entry['original_sha256'] and len(raw)==entry['original_bytes'],name
for line in (r/'SHA256SUMS').read_text().splitlines():
 sha,name=line.split('  ',1);p=(r/name).resolve();assert p.is_relative_to(r) and hashlib.sha256(p.read_bytes()).hexdigest()==sha,name
 assert git('hash-object',str(p))==git('rev-parse','HEAD:'+p.relative_to(root).as_posix()),name
print('VERIFIED source= fec4f5a31; only2 runtime/test files; browser10+PG5 business-red; canonical/strict/restored green; SHA and Git objects OK')
