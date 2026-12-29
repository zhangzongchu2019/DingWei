#!/usr/bin/env python3
"""跳过的登记与核对。

规矩：
  一、前提由这里的探针自己去核（看磁盘、看 git 入库清单），不读声明，也不只看某个变量设没设；
  二、理由只从 skips.tsv 取，不收自由文本；
  三、跑过与跳过分开计数，跳过的逐个点名，全绿也照印；
  四、认不出就按「该跑」算：没登记、条目不在册、探针核不出来，都不许跳；
  五、前提不成立却跳了，判红。

用法：
  skips.py probe SK-05                 前提成立回 0，不成立或核不出来回 1
  skips.py allow SK-05 DW05-CT-004-S04 前提成立且条目在册：印那一行 SKIP 并回 0；否则回 1
  skips.py audit 日志文件               核日志里每一行 SKIP，印计数，不合规矩回 1
  skips.py run 用例文件...              跑 unittest，核每一条跳过，印计数，有红或跳得不合规矩回 1
"""
import importlib.util
import json
import os
import pathlib
import re
import shutil
import subprocess
import sys
import unittest

HERE = pathlib.Path(__file__).resolve().parent
TABLE = HERE / 'skips.tsv'
RECORDS = ('RUN-STATUS.json', 'SUMMARY.md', 'MANIFEST.sha256', 'REPLACED-NOTE.json')


class Unknown(Exception):
    """前提核不出来。按「该跑」算。"""


def repo_root():
    for p in (HERE, *HERE.parents):
        if (p / '.git').exists():
            return p
    given = os.environ.get('DW05_REPO_ROOT')
    if given and (pathlib.Path(given) / '.git').exists():
        return pathlib.Path(given)
    raise Unknown('找不到仓根，核不了哪些件入过库')


def tracked(rel):
    out = subprocess.run(['git', '-C', str(repo_root()), 'ls-files', '--', rel],
                         capture_output=True, text=True)
    if out.returncode != 0:
        raise Unknown(f'git ls-files 没跑成：{out.stderr.strip()[:80]}')
    return bool(out.stdout.strip())


def records_dir():
    return HERE / 'mutations'


def run_records_absent():
    d = records_dir()
    if any((d / n).exists() for n in RECORDS):
        return False
    return not any(tracked(f'tests/dw05-acceptance/mutations/{n}') for n in RECORDS)


def round_in_progress():
    f = records_dir() / 'RUN-STATUS.json'
    if not f.exists():
        return False
    status = json.loads(f.read_text(encoding='utf-8')).get('status')
    if status not in ('in_progress', 'failed', 'complete'):
        raise Unknown(f'认不出的状态 {status!r}')
    return status != 'complete'


def no_previous_round():
    d = records_dir()
    note = json.loads((d / 'REPLACED-NOTE.json').read_text(encoding='utf-8'))
    status = json.loads((d / 'RUN-STATUS.json').read_text(encoding='utf-8'))
    return (status.get('previous_run_id') is None
            and all(note.get(k) is None for k in
                    ('replaced_run_id', 'replaced_status', 'replaced_manifest_sha256')))


def _given_or_held(env, rel):
    """给了目录，或仓里有（磁盘上或入库清单里），都算「有」。给错了目录也算给了，让判据去红。"""
    return bool(os.environ.get(env)) or (repo_root() / rel).exists() or tracked(rel)


def readings_absent():
    return not _given_or_held('DW05_READINGS_DIR', 'evidence')


def runbooks_absent():
    return not _given_or_held('DW05_RUNBOOK_DIR', 'docs/runbooks')


def tool_missing(name):
    return shutil.which(name) is None


PROBES = {f.__name__: f for f in (run_records_absent, round_in_progress, no_previous_round,
                                  readings_absent, runbooks_absent, tool_missing)}


def table():
    rows = {}
    for line in TABLE.read_text(encoding='utf-8').splitlines():
        if not line.strip() or line.startswith('#'):
            continue
        sid, probe, items, reason = line.split('\t')
        if sid in rows:
            raise ValueError(f'登记表里 {sid} 出现两次')
        rows[sid] = (probe, items.split(';'), reason)
    return rows


def why_not(sid, item=None):
    """许跳回 None；不许跳回原因。"""
    row = table().get(sid)
    if row is None:
        return f'{sid} 没有登记'
    probe, items, _ = row
    if item is not None and item not in items:
        return f'{item} 不在 {sid} 的条目里'
    name, _, arg = probe.partition(':')
    if name not in PROBES:
        return f'{sid} 的前提 {probe} 没有对应的探针'
    try:
        holds = PROBES[name](*([arg] if arg else []))
    except Exception as exc:                      # 核不出来就按该跑算
        return f'{sid} 的前提核不出来：{type(exc).__name__}: {exc}'
    return None if holds is True else f'{sid} 的前提不成立（{probe}）'


def text(sid):
    return f'[{sid}] {table()[sid][2]}'


def skip_if_allowed(case, *sids):
    """用例里只用这一个入口。哪条都不许跳，就接着往下跑。"""
    for sid in sids:
        if why_not(sid, case._testMethodName) is None:
            case.skipTest(text(sid))


def judge(item, reason):
    m = re.match(r'\[(SK-\d+)\] ', reason)
    if not m:
        return '理由不是从登记表取的'
    bad = why_not(m.group(1), item)
    if bad:
        return bad
    return None if reason == text(m.group(1)) else f'理由与 {m.group(1)} 登记的不一致'


def report(label, ran, skips):
    """skips 是 [(条目, 理由)]。印计数与名单，回不合规矩的条数。"""
    print(f'SKIP_AUDIT {label} 跑过={ran} 跳过={len(skips)}')
    bad = 0
    for item, reason in skips:
        fault = judge(item, reason)
        bad += fault is not None
        print(f'  {"跳过" if fault is None else "不许跳"} {item} {reason}'
              + (f' —— {fault}' if fault else ''))
    return bad


def audit(path):
    ran, skips = 0, []
    for line in pathlib.Path(path).read_text(encoding='utf-8', errors='replace').splitlines():
        if re.match(r'(OK|SELFTEST_OK) ', line):
            ran += 1
        elif re.match(r'(SELFTEST_)?SKIP\b', line):
            m = re.match(r'SKIP (.+?) (\[SK-\d+\] .*)$', line)
            skips.append((m.group(1), m.group(2)) if m else (line[:80], line))
    if ran == 0:
        print('SKIP_AUDIT 一条都没跑到：空日志不算过')
        return 1
    return 1 if report(pathlib.Path(path).name, ran, skips) else 0


def run_files(files):
    red = 0
    for f in files:
        spec = importlib.util.spec_from_file_location(pathlib.Path(f).stem, f)
        mod = importlib.util.module_from_spec(spec)
        sys.modules[spec.name] = mod
        spec.loader.exec_module(mod)
        res = unittest.TextTestRunner(verbosity=1).run(
            unittest.defaultTestLoader.loadTestsFromModule(mod))
        skips = [(getattr(c, '_testMethodName', str(c)), r) for c, r in res.skipped]
        ran = res.testsRun - len(skips)
        bad = report(pathlib.Path(f).name, ran, skips)
        if not res.wasSuccessful() or bad or ran <= 0:
            red = 1
    return red


def main(argv):
    if len(argv) >= 2 and argv[0] == 'probe':
        return 0 if why_not(argv[1]) is None else 1
    if len(argv) == 3 and argv[0] == 'allow':
        bad = why_not(argv[1], argv[2])
        if bad:
            print(f'不许跳 {argv[2]}：{bad}', file=sys.stderr)
            return 1
        print(f'SKIP {argv[2]} {text(argv[1])}')
        return 0
    if len(argv) == 2 and argv[0] == 'audit':
        return audit(argv[1])
    if len(argv) >= 2 and argv[0] == 'run':
        return run_files(argv[1:])
    print(__doc__, file=sys.stderr)
    return 2


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
