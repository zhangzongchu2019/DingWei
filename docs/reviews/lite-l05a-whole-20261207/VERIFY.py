#!/usr/bin/env python3
"""Strict evidence verification; use --git-head in a fresh delivery-tip checkout."""
from pathlib import Path
import gzip
import hashlib
import json
import subprocess
import sys

D = Path(__file__).resolve().parent
R = Path(subprocess.check_output(['git', 'rev-parse', '--show-toplevel'], cwd=D, text=True).strip())
SOURCE = 'e10a7dbbfb1ff52b021a06af5cf18084efa4c742'
manifest = json.loads((D/'MANIFEST.json').read_text())
assert len({row['path'] for row in manifest}) == len(manifest)
for row in manifest:
    p = D/row['path']
    assert p.resolve().is_relative_to(D.resolve())
    data = p.read_bytes()
    assert len(data) == row['size'] and hashlib.sha256(data).hexdigest() == row['sha256'], p
    if 'original_sha256' in row:
        assert hashlib.sha256(gzip.decompress(data)).hexdigest() == row['original_sha256'], p
expected = {row['path'] for row in manifest} | {'MANIFEST.json','SHA256SUMS'}
assert {p.relative_to(D).as_posix() for p in D.rglob('*') if p.is_file()} == expected
summary = json.loads((D/'evidence/SUMMARY.json').read_text())
assert summary['SOURCE'] == SOURCE and summary['canonical_rc'] == 0
assert len(summary['profiles']) == 2
assert {p['profile'] for p in summary['profiles']} == {'claude','codex'}
assert all(p['rc'] == 0 and p['actual'] == p['expected'] == 1581 for p in summary['profiles'])
assert len(summary['mutants']) == 19 and all(m['rc'] == 1 and m['business_red'] for m in summary['mutants'])
assert summary['restored_pass'] == 46 and summary['portable_pass'] == 46
assert summary['kernel_named_tests'] == 41 and summary['coverage_scenarios'] == 15
assert summary['independent_acceptance'] == 'PENDING_K31'
if '--git-head' in sys.argv:
    for rel in sorted(expected):
        p = D/rel
        assert subprocess.check_output(['git','show','HEAD:'+p.relative_to(R).as_posix()],cwd=R) == p.read_bytes(), rel
    subprocess.run(['git','merge-base','--is-ancestor',SOURCE,'HEAD'],cwd=R,check=True)
    changed = subprocess.check_output(['git','diff','--name-only',SOURCE,'HEAD'],cwd=R,text=True).splitlines()
    # Prior L05b evidence at opening tip is enumerated exactly; future files do not inherit an unrestricted docs exemption.
    opening = set(json.loads((D/'evidence/OPENING-DOCS-ALLOWLIST.json').read_text()))
    assert all(p in opening or p.startswith('docs/reviews/lite-l05a-whole-20261207/') or
               p in ('openspec/changes/ext-helper-lite-l05a/tasks.md',
                     'openspec/changes/ext-helper-lite-l05a/context.md') for p in changed), changed
    identity = json.loads((D/'evidence/SOURCE-IDENTITY.json').read_text())
    for row in identity['files']:
        for ref in (identity['accepted_raw_source'],SOURCE,'HEAD'):
            data = subprocess.check_output(['git','show',ref+':'+row['path']],cwd=R)
            assert hashlib.sha256(data).hexdigest() == row['sha256'], (ref,row['path'])
    print('SOURCE_TO_TIP_ZERO_PRODUCT_DIFF core_six_byte_identity=PASS')
print('VERIFY_OK files='+str(len(manifest))+' gzip_original_sha=checked git_head='+str('--git-head' in sys.argv))
