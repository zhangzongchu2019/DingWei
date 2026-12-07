#!/usr/bin/env python3
from pathlib import Path
import gzip
import hashlib
import json
import subprocess
import sys

D = Path(__file__).resolve().parent
R = Path(subprocess.check_output(['git', 'rev-parse', '--show-toplevel'], cwd=D, text=True).strip())
manifest = json.loads((D / 'MANIFEST.json').read_text())
for row in manifest:
    path = D / row['path']
    raw = path.read_bytes()
    assert len(raw) == row['size']
    assert hashlib.sha256(raw).hexdigest() == row['sha256'], path
    if 'original_sha256' in row:
        assert hashlib.sha256(gzip.decompress(raw)).hexdigest() == row['original_sha256'], path
    if '--git-head' in sys.argv:
        assert subprocess.check_output(['git', 'show', 'HEAD:' + path.relative_to(R).as_posix()], cwd=R) == raw, path
expected = {row['path'] for row in manifest} | {'MANIFEST.json', 'SHA256SUMS'}
assert {p.relative_to(D).as_posix() for p in D.rglob('*') if p.is_file()} == expected
if '--git-head' in sys.argv:
    for name in ['MANIFEST.json', 'SHA256SUMS']:
        path = D / name
        assert subprocess.check_output(['git', 'show', 'HEAD:' + path.relative_to(R).as_posix()], cwd=R) == path.read_bytes()
    source = 'd1b45325ced511132447e5c83dff33cf4fad7e79'
    subprocess.run(['git', 'merge-base', '--is-ancestor', source, 'HEAD'], cwd=R, check=True)
    changed = subprocess.check_output(['git', 'diff', '--name-only', source, 'HEAD'], cwd=R, text=True).splitlines()
    assert all(p.startswith('docs/reviews/lite-l05a-raw-timeout-a-20261206/') or
               p in ('openspec/changes/ext-helper-lite-l05a/tasks.md', 'openspec/changes/ext-helper-lite-l05a/context.md', 'openspec/changes/ext-helper-lite-l05a/design.md') for p in changed), changed
    print('SOURCE_TO_TIP_ZERO_PRODUCT_DIFF')
print('VERIFY_OK files=' + str(len(manifest)) + ' gzip_original_sha=checked git_head=' + str('--git-head' in sys.argv))
