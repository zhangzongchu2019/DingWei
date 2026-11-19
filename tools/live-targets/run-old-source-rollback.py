#!/usr/bin/env python3
"""Isolated pre-LIVE production wiring fixture; never connects a deployed Hub."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import shutil

p = argparse.ArgumentParser()
p.add_argument('--old-ref', default='5248e813a11443f1f0a2948508337fd1e6ee5eec')
p.add_argument('--evidence-dir', type=Path, required=True)
a = p.parse_args()
root = Path(__file__).resolve().parents[2]
if not re.fullmatch('[0-9a-f]{40}', a.old_ref):
    p.error('old-ref must be an immutable forty-digit commit')
subprocess.run(['git', 'cat-file', '-e', a.old_ref+'^{commit}'], cwd=root, check=True)
old_wiring = subprocess.check_output(['git', 'show', a.old_ref+':cmd/workpulse/r53_extseat.go'], cwd=root)
if b'LiveTargets:' in old_wiring or b'consenttargets.Store' in old_wiring:
    p.error('old-ref already includes LIVE policy wiring')
if subprocess.check_output(['git', 'status', '--porcelain'], cwd=root).strip():
    p.error('current source must be committed and clean')
fixture = Path(__file__).resolve().parent/'fixtures'/'old_source_rollback_test.go.txt'
migration = root/'internal/store/migrate/migrations/0117_live_consent_targets.sql'
allowed = ['PATH', 'HOME', 'TMPDIR', 'LANG', 'USER', 'LOGNAME', 'GOPATH', 'GOMODCACHE', 'GOCACHE', 'GOPROXY', 'GOFLAGS']
env = {k: os.environ[k] for k in allowed if k in os.environ}
env.update(HUB_TEST_PG_STRICT='1', GOPROXY='off', SOURCE_COMMIT=a.old_ref, LIVE_TARGETS_MIGRATION_FILE=str(migration))
a.evidence_dir = a.evidence_dir.resolve()
a.evidence_dir.mkdir(parents=True, exist_ok=True)
scratch = Path(tempfile.mkdtemp(prefix='live-rollback-', dir=env.get('TMPDIR')))
tree = scratch/'old'
subprocess.run(['git', 'worktree', 'add', '--detach', str(tree), a.old_ref], cwd=root, check=True, stdout=subprocess.DEVNULL)
probe = tree/'cmd/workpulse/live_targets_rollback_fixture_test.go'
fixture_bytes = fixture.read_bytes()
injected = False
try:
    with probe.open('xb') as out:
        out.write(fixture_bytes)
    injected = True
    command = ['go', 'test', '-json', './cmd/workpulse/', '-run', '^TestLiveTargetsOldSourceRollbackConfigPG$', '-count=1', '-p', '1', '-timeout', '15m']
    log = a.evidence_dir/'old-source.jsonl'
    with log.open('w') as out:
        result = subprocess.run(command, cwd=tree, env=env, stdout=out, stderr=subprocess.STDOUT)
    if probe.read_bytes() != fixture_bytes:
        raise RuntimeError('preserving changed fixture at '+str(probe))
    probe.unlink()
    injected = False
    clean = not subprocess.check_output(['git', 'status', '--porcelain'], cwd=tree).strip()
    record = {'old_ref': a.old_ref, 'current_ref': subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=root, text=True).strip(), 'command': command, 'rc': result.returncode, 'old_worktree_clean': clean, 'migration_sha256': hashlib.sha256(migration.read_bytes()).hexdigest(), 'fixture_sha256': hashlib.sha256(fixture_bytes).hexdigest(), 'log_sha256': hashlib.sha256(log.read_bytes()).hexdigest(), 'method': 'one owned test file temporarily injected; hash-checked and removed; tracked production source unchanged', 'scope': 'old-source Go test process, actual production wiring and HTTP handlers, isolated real PG; no deployed Hub or real Feishu'}
    (a.evidence_dir/'result.json').write_text(json.dumps(record, indent=2))
    if not clean:
        raise RuntimeError('old worktree changed; refusing cleanup')
finally:
    if injected:
        if probe.read_bytes() != fixture_bytes:
            raise RuntimeError('preserving changed fixture at '+str(probe))
        probe.unlink()
    if subprocess.check_output(['git', 'status', '--porcelain'], cwd=tree).strip():
        raise RuntimeError('preserving changed test worktree at '+str(tree))
    subprocess.run(['git', 'worktree', 'remove', str(tree)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    shutil.rmtree(scratch)
print('OLD_SOURCE_ROLLBACK_OK' if result.returncode == 0 else 'OLD_SOURCE_ROLLBACK_FAILED')
raise SystemExit(result.returncode)
