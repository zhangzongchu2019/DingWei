#!/usr/bin/env python3
"""只读核验：源坐标、允许增量、Git证据对象、门、并发轮次与四刀。"""
import argparse
import hashlib
import json
import pathlib
import re
import subprocess

p = argparse.ArgumentParser()
p.add_argument('--worktree', action='store_true', help='交件前核验，不要求新增证据已入HEAD')
a = p.parse_args()
report = pathlib.Path(__file__).resolve().parent
root = report.parents[2]

def git(*args):
    return subprocess.check_output(['git', *args], cwd=root)

def sha(data):
    return hashlib.sha256(data).hexdigest()

def read(name):
    return json.loads((report / name).read_text())

cfg = read('FINAL.json')
source, base, phase1 = cfg['source'], cfg['base'], cfg['phase1']
for anchor in (source, base, phase1):
    subprocess.run(['git', 'merge-base', '--is-ancestor', anchor, 'HEAD'], cwd=root, check=True)

prefix = 'docs/reviews/hub-ingress-overflow-phase2-20261128/'
allowed_docs = {'openspec/changes/hub-ingress-overflow/' + n for n in ('tasks.md', 'context.md', 'design.md')}
for path in git('diff', '--name-only', source, 'HEAD').decode().splitlines():
    assert path.startswith(prefix) or path in allowed_docs, ('最终提交改了固定源输入', path)
for path in git('diff', '--name-only', phase1, 'HEAD').decode().splitlines():
    assert path.startswith(('internal/m8/', 'internal/store/', 'openspec/changes/hub-ingress-overflow/', prefix)) or path == 'tools/hub-ingress-overflow-mutate.py', ('第二段越界', path)

source_files = read('evidence/source-files-final.json')['files']
for path, digest in source_files.items():
    assert sha((root / path).read_bytes()) == digest, ('工作树源不一致', path)
    assert sha(git('show', source + ':' + path)) == digest, ('固定源Git对象不一致', path)

for line in (report / 'SHA256SUMS').read_text().splitlines():
    digest, name = line.split('  ', 1)
    file = (report / name).resolve()
    assert file.is_relative_to(report), '证据路径越界'
    assert sha(file.read_bytes()) == digest, ('证据SHA错误', name)
    if not a.worktree:
        path = file.relative_to(root).as_posix()
        assert git('hash-object', str(file)) == git('rev-parse', 'HEAD:' + path), ('证据Git对象不一致', path)

meta = {}
for role, name in cfg['required_gates'].items():
    row = read('evidence/' + name + '/RUN.json')
    assert row['source'] == source and row['dirty'] is False and row['rc'] == 0, (role, row)
    meta[role] = row

burst_name = cfg['required_gates']['burst20']
burst = (report / 'evidence' / burst_name / 'raw.log').read_text()
samples = [l for l in burst.splitlines() if 'HIO-S001 events=4096 business=3 ACK_generation=1 canonical_unique_ordered=4096' in l]
assert len(samples) == 20 and all('offered_rate=8000' in l for l in samples), '缺20轮真实读数'
assert burst.count('--- PASS: TestHIO4096EventsBusinessAndACKStayConnected') == 20
interval = meta['burst20']
for name in cfg['concurrent_with_burst20']:
    other = meta[name]
    assert other['start'] <= interval['start'] and interval['end'] <= other['end'], ('整门区间没有覆盖20轮', name)

baseline = read('evidence/baseline8000-final/RUN.json')
raw = (report / 'evidence/baseline8000-final/raw.log').read_text()
assert baseline['source'] == base and baseline['rc'] == 1
assert baseline['input_diff_sha256'] == sha(b'')
assert 'HIO-S001:' in raw and '[build failed]' not in raw and 'panic:' not in raw
fixture = (report / 'evidence/baseline-hio-test.go.txt').read_bytes()
assert sha(fixture) == baseline['extra_test_sha256']
fixed = (root / 'internal/m8/session_ingress_lanes_test.go').read_text()
assert fixture.decode().split('func laneHistory(', 1)[1] == fixed.split('func laneHistory(', 1)[1].split('type laneACKRepo struct', 1)[0]

mutations = read('evidence/mutations-final/RESULTS.json')
assert len(mutations) == 4
for row in mutations:
    assert row['source'] == source and row['assertion_red']
    assert [run['rc'] for run in row['runs']] == [0, 1, 0]
    assert sha(git('show', source + ':' + row['file'])) == row['original_sha256']
    for run in row['runs']:
        path = report / 'evidence/mutations-final' / run['log']
        assert sha(path.read_bytes()) == run['sha256']
    text = (report / 'evidence/mutations-final' / row['runs'][1]['log']).read_text()
    assert row['required_assertion'] in text and '[build failed]' not in text and 'panic:' not in text

measure_name = cfg['required_gates']['measure5']
text = (report / 'evidence' / measure_name / 'raw.log').read_text()
assert text.count('HIO_UNPACED ') == 5
for count in (1000, 2000, 4000):
    assert text.count('=== RUN   TestHIOReconnectBacklogCharacterization/backlog_' + str(count)) == 5
print('VERIFIED source=' + source + ' gates=' + str(len(meta)) + ' burst=20/20 mutations=4 sha_and_git_objects=OK')
