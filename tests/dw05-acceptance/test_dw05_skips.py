"""跳过登记制自己的判据：该跑而跳必红，伪造前提也必红。每条规矩各有一把刀。"""
import json
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile
import unittest
from concurrent.futures import ThreadPoolExecutor

HERE = pathlib.Path(__file__).resolve().parent
SRC = HERE / 'skips.py'
ENVS = ('DW05_REPO_ROOT', 'DW05_RUNBOOK_DIR', 'DW05_READINGS_DIR')
ON_DISK = 'test_summary_on_disk_uses_the_same_wording'


class SkipRules(unittest.TestCase):
    """每条都在一个临时造的小仓里跑，不碰本仓。"""

    src = SRC

    def setUp(self):
        self._tmp = tempfile.TemporaryDirectory(prefix='dw05-skips-')
        self.addCleanup(self._tmp.cleanup)
        self.root = pathlib.Path(self._tmp.name)
        self.dir = self.root / 'tests' / 'dw05-acceptance'
        (self.dir / 'mutations').mkdir(parents=True)
        shutil.copy2(self.src, self.dir / 'skips.py')
        shutil.copy2(HERE / 'skips.tsv', self.dir / 'skips.tsv')
        self.git('init', '-q')
        self.git('add', '-A')

    def git(self, *a):
        subprocess.run(['git', '-C', str(self.root), *a], check=True, capture_output=True)

    def call(self, *a, **env):
        e = {k: v for k, v in os.environ.items() if k not in ENVS}
        e.update(env, PYTHONDONTWRITEBYTECODE='1')
        return subprocess.run([sys.executable, str(self.dir / 'skips.py'), *a],
                              capture_output=True, text=True, env=e)

    def record(self, name, text='{"status": "complete"}'):
        (self.dir / 'mutations' / name).write_text(text, encoding='utf-8')

    def audit(self, *lines, ran=1, **env):
        log = self.root / 'log.txt'
        log.write_text('\n'.join(['OK DW05-X ok'] * ran + list(lines)) + '\n', encoding='utf-8')
        return self.call('audit', str(log), **env)

    def skip_line(self, sid, item):
        for row in (self.dir / 'skips.tsv').read_text(encoding='utf-8').splitlines():
            if row.startswith(sid + '\t'):
                return f'SKIP {item} [{sid}] {row.split(chr(9))[3]}'
        raise AssertionError(sid)

    def test_a_legitimate_skip_is_allowed_and_named(self):
        out = self.audit(self.skip_line('SK-05', 'DW05-CT-004-S04'))
        self.assertEqual(out.returncode, 0, out.stdout)
        self.assertIn('跑过=1 跳过=1', out.stdout)
        self.assertIn('跳过 DW05-CT-004-S04', out.stdout)

    def test_counts_are_printed_even_when_nothing_is_skipped(self):
        out = self.audit(ran=3)
        self.assertEqual(out.returncode, 0)
        self.assertIn('跑过=3 跳过=0', out.stdout)

    def test_an_empty_log_is_red(self):
        self.assertEqual(self.audit(ran=0).returncode, 1)

    def test_records_present_means_must_run(self):
        self.record('SUMMARY.md', 'x')
        self.assertEqual(self.call('allow', 'SK-01', ON_DISK).returncode, 1)
        self.assertEqual(self.audit(self.skip_line('SK-01', ON_DISK)).returncode, 1)

    def test_records_deleted_from_disk_but_still_tracked_means_must_run(self):
        self.record('RUN-STATUS.json')
        self.git('add', '-f', '-A')
        (self.dir / 'mutations' / 'RUN-STATUS.json').unlink()
        self.assertEqual(self.call('allow', 'SK-01', ON_DISK).returncode, 1)

    def test_a_finished_round_cannot_claim_to_be_in_progress(self):
        self.record('RUN-STATUS.json')
        self.assertEqual(self.call('allow', 'SK-02', ON_DISK).returncode, 1)
        self.record('RUN-STATUS.json', '{"status": "in_progress"}')
        self.assertEqual(self.call('allow', 'SK-02', ON_DISK).returncode, 0)

    def test_first_round_claim_needs_every_previous_field_empty(self):
        item = 'test_replaced_note_points_at_the_real_previous_round'
        self.record('RUN-STATUS.json', '{"status": "complete", "previous_run_id": null}')
        self.record('REPLACED-NOTE.json', '{}')
        self.assertEqual(self.call('allow', 'SK-03', item).returncode, 0)
        self.record('REPLACED-NOTE.json', json.dumps({'replaced_status': 'in_progress'}))
        self.assertEqual(self.call('allow', 'SK-03', item).returncode, 1)

    def test_runbooks_held_or_given_means_must_run(self):
        self.assertEqual(self.call('probe', 'SK-05').returncode, 0)
        self.assertEqual(self.call('probe', 'SK-05', DW05_RUNBOOK_DIR='/no/such').returncode, 1)
        (self.root / 'docs' / 'runbooks').mkdir(parents=True)
        self.assertEqual(self.call('probe', 'SK-05').returncode, 1)
        (self.root / 'docs' / 'runbooks' / 'a.md').write_text('x', encoding='utf-8')
        self.git('add', '-A')
        shutil.rmtree(self.root / 'docs')
        self.assertEqual(self.call('probe', 'SK-05').returncode, 1)

    def test_a_tool_that_exists_cannot_be_called_missing(self):
        line = self.skip_line('SK-06', 'check-loopback-only')
        with tempfile.TemporaryDirectory(prefix='dw05-bin-') as b:
            (pathlib.Path(b) / 'ss').write_text('#!/bin/sh\n', encoding='utf-8')
            (pathlib.Path(b) / 'ss').chmod(0o755)
            self.assertEqual(self.audit(line, PATH=b + os.pathsep + os.environ['PATH']).returncode, 1)

    def test_free_text_reason_is_red(self):
        self.assertEqual(self.audit('SKIP DW05-CT-004-S04 今天先不跑').returncode, 1)
        self.assertEqual(self.audit('SKIP DW05-CT-004-S04 [SK-05] 换了个说法').returncode, 1)

    def test_unregistered_id_and_item_are_red(self):
        out = self.audit('SKIP DW05-CT-004-S04 [SK-99] 没登记')
        self.assertEqual(out.returncode, 1)
        self.assertIn('SK-99 没有登记', out.stdout)
        self.assertEqual(self.audit(self.skip_line('SK-05', 'DW05-CT-003-S01')).returncode, 1)

    def test_an_unanswerable_probe_means_must_run(self):
        shutil.rmtree(self.root / '.git')
        self.assertEqual(self.call('probe', 'SK-05').returncode, 1)

    def test_run_mode_rejects_an_unregistered_skip_in_a_green_suite(self):
        f = self.root / 'test_x.py'
        body = ('import unittest\nclass T(unittest.TestCase):\n'
                '    def test_a(self): pass\n    def test_b(self): {}\n')
        f.write_text(body.format("self.skipTest('环境不合适')"), encoding='utf-8')
        out = self.call('run', str(f))
        self.assertEqual(out.returncode, 1, out.stdout)
        self.assertIn('不许跳 test_b', out.stdout)
        f.write_text(body.format('pass'), encoding='utf-8')
        out = self.call('run', str(f))
        self.assertEqual(out.returncode, 0, out.stdout + out.stderr)
        self.assertIn('跑过=2 跳过=0', out.stdout)


KNIVES = [
    ('不看磁盘上的记录', "    if any((d / n).exists() for n in RECORDS):\n        return False\n", ''),
    ('不看入库清单里的记录', "return not any(tracked(f'tests/dw05-acceptance/mutations/{n}') for n in RECORDS)", 'return True'),
    ('跑完了也说没跑完', "return status != 'complete'", 'return True'),
    ('首轮只看一个字段', "and all(note.get(k) is None for k in\n                    ('replaced_run_id', 'replaced_status', 'replaced_manifest_sha256'))", ''),
    ('给了目录也当没有', 'bool(os.environ.get(env)) or ', ''),
    ('不看磁盘上的手册', '(repo_root() / rel).exists() or tracked(rel)', 'tracked(rel)'),
    ('不看入库清单里的手册', '(repo_root() / rel).exists() or tracked(rel)', '(repo_root() / rel).exists()'),
    ('工具在也说不在', 'return shutil.which(name) is None', 'return True'),
    ('核不出来就放行', "return f'{sid} 的前提核不出来：{type(exc).__name__}: {exc}'", 'return None'),
    ('不核前提', 'return None if holds is True else', 'return None if True else'),
    ('不核条目', 'if item is not None and item not in items:', 'if False:'),
    ('没登记也放行', "return f'{sid} 没有登记'", 'return None'),
    ('理由收自由文本', "return '理由不是从登记表取的'", 'return None'),
    ('不核理由原文', 'return None if reason == text(m.group(1)) else', 'return None if True else'),
    ('空日志算过', '        return 1\n    return 1 if report(', '        return 0\n    return 1 if report('),
    ('审计不拦', 'return 1 if report(pathlib.Path(path).name, ran, skips) else 0', 'report(pathlib.Path(path).name, ran, skips); return 0'),
    ('跑用例时不拦', 'if not res.wasSuccessful() or bad or ran <= 0:', 'if not res.wasSuccessful():'),
    ('不点名', '    for item, reason in skips:\n        fault', '    for item, reason in []:\n        fault'),
    ('绿的时候不印计数', "    print(f'SKIP_AUDIT {label} 跑过={ran} 跳过={len(skips)}')\n", ''),
]


class Knives(unittest.TestCase):
    """把 skips.py 逐处改坏，上面那组必须转红；原件与空刀必须绿。"""

    def test_every_knife_turns_the_rules_red(self):
        src = SRC.read_text(encoding='utf-8')
        cases = [('原件', '', ''), ('空刀', None, None)] + KNIVES
        with tempfile.TemporaryDirectory(prefix='dw05-skipknife-') as tmp:
            def cut(n):
                name, old, new = cases[n]
                if old and src.count(old) != 1:
                    return f'下刀处找到 {src.count(old)} 处，刀是钝的', None
                f = pathlib.Path(tmp) / f'{n}.py'
                f.write_text(src + '\n# 空刀\n' if old is None
                             else (src.replace(old, new) if old else src), encoding='utf-8')
                res = unittest.TestResult()
                rules = type('Rules', (SkipRules,), {'src': f})
                unittest.defaultTestLoader.loadTestsFromTestCase(rules).run(res)
                return None, res
            with ThreadPoolExecutor(4) as pool:
                results = list(pool.map(cut, range(len(cases))))
        for (name, old, _), (blunt, res) in zip(cases, results):
            with self.subTest(knife=name):
                self.assertIsNone(blunt, name)
                self.assertEqual(res.errors, [], f'刀「{name}」把工具改崩了，不算红在判据上')
                if old:
                    self.assertTrue(res.failures, f'刀「{name}」之下全绿：那条规矩没人看着')
                else:
                    self.assertEqual(res.failures, [], f'{name} 不该红')


if __name__ == '__main__':
    unittest.main()
