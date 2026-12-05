#!/usr/bin/env python3
from pathlib import Path
import json,hashlib,gzip,subprocess,sys
D=Path(__file__).resolve().parent
manifest=json.loads((D/'MANIFEST.json').read_text())
for row in manifest:
 p=D/row['path'];raw=p.read_bytes();assert hashlib.sha256(raw).hexdigest()==row['sha256'],p
 if 'original_sha256' in row:assert hashlib.sha256(gzip.decompress(raw)).hexdigest()==row['original_sha256'],p
 if '--git-head' in sys.argv:
  root=Path(subprocess.check_output(['git','rev-parse','--show-toplevel'],cwd=D,text=True).strip());rel=p.relative_to(root).as_posix();assert subprocess.check_output(['git','show','HEAD:'+rel],cwd=root)==raw,rel
for rel in ['MANIFEST.json','SHA256SUMS']:
 if '--git-head' in sys.argv:
  root=Path(subprocess.check_output(['git','rev-parse','--show-toplevel'],cwd=D,text=True).strip());p=D/rel;assert subprocess.check_output(['git','show','HEAD:'+p.relative_to(root).as_posix()],cwd=root)==p.read_bytes(),rel
print('VERIFY_OK files='+str(len(manifest))+' gzip_original_sha=checked git_head='+str('--git-head' in sys.argv))

assert {p.relative_to(D).as_posix() for p in D.rglob('*') if p.is_file()} == {r['path']for r in manifest}|{'MANIFEST.json','SHA256SUMS'}
if '--git-head' in sys.argv:
 root=Path(subprocess.check_output(['git','rev-parse','--show-toplevel'],cwd=D,text=True).strip())
 changes=subprocess.check_output(['git','diff','--name-only','b790d6d6b4a729a72d18a2037fb4d5b6332eaf28','HEAD'],cwd=root,text=True).splitlines()
 assert all(p.startswith('docs/reviews/lite-ext-routes-conditional-20261205/')or p=='openspec/changes/ext-helper-lite-l03/tasks.md'for p in changes),changes
 print('SOURCE_TO_TIP_ZERO_PRODUCT_DIFF')
