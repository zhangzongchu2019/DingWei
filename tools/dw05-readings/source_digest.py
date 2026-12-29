#!/usr/bin/env python3
"""给一份读数印出「它是哪一版源码跑出来的」。

自测与变异在开头和结尾各印一行，生成报告的一方按同一口径自己重算，对不上就不生成。
这样判据改过之后，旧日志就用不了了。

用法：source_digest.py container|entry start|end
"""
import hashlib
import os
import pathlib
import sys
import time

ROOT = pathlib.Path(__file__).resolve().parents[2]
SCOPES = {
    'container': ('deploy/dw05', 'scripts/dw05', 'tests/dw05-acceptance/skips.py',
                  'tests/dw05-acceptance/skips.tsv', 'tools/dw05-readings', 'go.mod',
                  'openspec/changes/dingwei-05-container-deploy/specs'),
    'entry': ('tools/dw05-entry', 'tools/dw05-readings', 'internal', 'cmd', 'go.mod', 'go.sum', '.go-version'),
}
# 刀的说明不参与判定；site.env 是各处自己的配置，不进仓。
SKIP = ('deploy/dw05/checks/knives.tsv', 'deploy/dw05/site.env')


def digest(root, scope):
    files = []
    for rel in SCOPES[scope]:
        p = pathlib.Path(root) / rel
        if not p.exists():
            raise FileNotFoundError(rel)
        files += [p] if p.is_file() else [f for f in p.rglob('*') if f.is_file()]
    h, n = hashlib.sha256(), 0
    for rel, f in sorted((f.relative_to(root).as_posix(), f) for f in files):
        if rel in SKIP or '__pycache__' in rel:
            continue
        h.update(f'{rel}\0{hashlib.sha256(f.read_bytes()).hexdigest()}\n'.encode())
        n += 1
    return h.hexdigest(), n


def line(scope, when):
    d, n = digest(ROOT, scope)
    return (f'READING_{when.upper()} scope={scope} source_sha256={d} files={n} '
            f'env={",".join(sorted(k for k in os.environ if k.startswith("DW05_"))) or "-"} '
            f'at={time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())}')


if __name__ == '__main__':
    if len(sys.argv) != 3 or sys.argv[1] not in SCOPES or sys.argv[2] not in ('start', 'end'):
        sys.exit(__doc__)
    print(line(sys.argv[1], sys.argv[2]), flush=True)
