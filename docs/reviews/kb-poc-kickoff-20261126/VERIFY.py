#!/usr/bin/env python3
"""Offline evidence and scope verifier; does not run services or Git fetch."""
from pathlib import Path
import collections
import gzip
import hashlib
import json
import re
import subprocess

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
BASE = 'bce1e1ee2eba1dfd9a003d5886ebab37a78f1956'
SOURCE = 'f0f8655d7a23fec07e2c0b3e462c9e01f2534e25'

def git(*args):
    return subprocess.check_output(['git', *args], cwd=ROOT, text=True)

count = 0
for line in (HERE/'SHA256SUMS').read_text().splitlines():
    digest, name = line.split('  ', 1)
    p = (HERE/name).resolve()
    assert p.is_relative_to(HERE), name
    assert hashlib.sha256(p.read_bytes()).hexdigest() == digest, name
    count += 1
subprocess.run(['git', 'merge-base', '--is-ancestor', BASE, 'HEAD'], cwd=ROOT, check=True)
allowed = ['internal/kbpoc/', 'tools/kb-poc/', 'docs/design/KB-POC-KICKOFF-20261126.md',
           'openspec/specs/knowledge-base-poc/', 'openspec/changes/kb-poc-k1/',
           'docs/reviews/kb-poc-kickoff-20261126/']
for line in git('diff', '--name-status', BASE, 'HEAD').splitlines():
    status, name = line.split('\t', 1)
    assert status == 'A' and any(name.startswith(p) for p in allowed), line
assert not git('diff', SOURCE, 'HEAD', '--', 'internal', 'tools', 'go.mod', 'go.sum', 'VERSION')
for name in ['canonical-final', 'go-final-verified', 'mutations-final', 'strict-final', 'hidden-rollback-final']:
    m = json.loads((HERE/'evidence'/f'{name}.json').read_text())
    assert m['rc'] == 0 and m['head'] == SOURCE and m['uid'] == 1001 and not m['dirty'], name
log = gzip.decompress((HERE/'evidence/canonical-final.log.gz').read_bytes()).decode()
assert 'BUILD_TESTS_OK helper_profiles=2 python=27 shell=2' in log
profiles = [json.loads(l.split('HELPER_GATE_RESULT ', 1)[1]) for l in log.splitlines() if l.startswith('HELPER_GATE_RESULT ')]
assert len(profiles) == 2 and {p['profile'] for p in profiles} == {'claude','codex'}
assert all(p['rc'] == 0 and p['actual'] == p['expected'] == 1368 and p['files'] == 100 for p in profiles)
go = [json.loads(l) for l in (HERE/'evidence/go-final-verified.log').read_text().splitlines() if l.startswith('{')]
actions = collections.Counter(x['Action'] for x in go if x.get('Test') and x.get('Action') in ['pass','fail','skip'])
assert actions == {'pass':59,'skip':12}, actions
mut = (HERE/'evidence/mutations-final.log').read_text()
rows = json.loads(next(l.split('MUTATIONS_OK ',1)[1] for l in mut.splitlines() if l.startswith('MUTATIONS_OK ')))
assert len(rows) == 7 and all(r['rc'] == 1 for r in rows)
hidden = (HERE/'evidence/hidden-rollback-final.log').read_text()
assert 'HIDDEN_ROLLBACK_RC=1' in hidden and 'sensitive path admitted: openspec/.aws/README.md' in hidden and 'HIDDEN_ROLLBACK_OK red=1 restored=0' in hidden
assert 'Totals: 71 passed, 0 failed (71 items)' in (HERE/'evidence/strict-final.log').read_text()
a = json.loads((HERE/'evidence/source-audit.json').read_text())
assert a['base'] == BASE and not a['datad_diff_from_old_design'] and not a['specread_diff_from_old_design']
assert set(a['refs']) == {'main','preprod','review/opus50tc2k/rulings','tasks/v0.1-B'}
for sha in [BASE, SOURCE, a['design'], a['prestudy']]+[r['commit'] for r in a['refs'].values()]:
    subprocess.run(['git','cat-file','-e',sha+'^{commit}'], cwd=ROOT, check=True)
tasks = (ROOT/'openspec/changes/kb-poc-k1/tasks.md').read_text()
for n in range(1,6):
    assert re.search(rf'^- \[x\] T-{n:02d}\b', tasks, re.M)
for n in range(6,9):
    assert re.search(rf'^- \[ \] T-{n:02d}\b', tasks, re.M)
print(f'VERIFY PASS files={count} added-only=1 existing-changes=0 canonical=0 Go=59/0/12SKIP knives=7+1/7+1 strict=71/0 complete-K1=NO')
