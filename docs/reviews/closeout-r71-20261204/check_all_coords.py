#!/usr/bin/env python3
from pathlib import Path
import re, subprocess, sys
root=Path(__file__).resolve().parents[3]
table=(root/'docs/reviews/openspec-tasks-reconcile/TABLE.md').read_text(encoding='utf-8').split('## r71 结项新增变更逐任务坐标（2026-12-04）',1)[1]
texts=[('TABLE-r71',table)]
for name in ('def-guide-staging','delivery-backlog-p2a','feishu-contact-role-copy','r71-integration'):
 p=root/f'openspec/changes/archive/2026-12-04-{name}/tasks.md'
 texts.append((str(p.relative_to(root)),p.read_text(encoding='utf-8')))
pat=re.compile(r'(docs/(?:reviews|ops)/[A-Za-z0-9._/-]+)\s+@\s+([0-9a-f]{40})')
coords=set()
for label,text in texts:
 found=pat.findall(text)
 print(f'SCAN {label} coords={len(found)}')
 coords.update(found)
missing=[]
for path,commit in sorted(coords):
 r=subprocess.run(['git','-C',str(root),'cat-file','-e',f'{commit}:{path}'],capture_output=True,text=True)
 if r.returncode:
  missing.append((path,commit)); print(f'MISSING {commit}:{path}')
 else: print(f'OK {commit}:{path}')
print(f'SUMMARY unique_checked={len(coords)} missing={len(missing)}')
sys.exit(bool(missing))
