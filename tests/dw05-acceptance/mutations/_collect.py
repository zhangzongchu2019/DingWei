#!/usr/bin/env python3
"""把判据单测的结果**结构化**吐出来：实际异常类型与**最内抛出位置**。

  一、**同类的包装异常**（在别处抛出、再用同类异常包一层）；
  二、**最内抛出点换了文件**、或同文件里**换了函数**；
  三、`ValueError` 的**多行消息**把尾行伪装成 `TypeError: ...`。

本件直接拿 `sys.exc_info()` 出来的对象说话：异常类的 `__name__`、回溯**最内那一帧**
的文件／函数／行号、以及它是不是**被包过**（`__cause__`／`__context__` 非空）。
文本再怎么伪装也改不了这几样。

用法：python3 -B mutations/_collect.py <测试文件路径> [...]
输出：一行 `DW05_COLLECT_JSON ` 前缀 ＋ 一段 JSON。"""
import importlib.util
import json
import os
import sys
import traceback
import unittest

MARKER = 'DW05_COLLECT_JSON '


def _mod_name(path):
    """按 unittest 的老规矩把路径转成模块名，使用例 id 与它那边一致。"""
    rel = os.path.normpath(path)
    if rel.endswith('.py'):
        rel = rel[:-3]
    return rel.replace(os.sep, '.')


def load(path):
    name = _mod_name(path)
    spec = importlib.util.spec_from_file_location(name, path)
    mod = importlib.util.module_from_spec(spec)
    sys.modules[name] = mod
    spec.loader.exec_module(mod)
    return unittest.defaultTestLoader.loadTestsFromModule(mod)


class StructuredResult(unittest.TextTestResult):
    """除了文本，还把异常对象本身的结构记下来。

    🔴 边界照实写明：这里只接 **unittest** 的结果通道。pytest 原生用例与插件
    （`pytest` 的 hook、参数化、xfail 等）不在本采集范围内——本仓的判据侧全部是
    unittest，所以够用；将来若混进 pytest 用例，这一套 MUST 先扩。"""

    def __init__(self, *a, **kw):
        super().__init__(*a, **kw)
        self.events = []

    def _record(self, test, err, kind, subtest=None):
        exc_type, exc, tb = err
        frames = traceback.extract_tb(tb)
        inner = frames[-1] if frames else None
        self.events.append({
            'kind': kind,
            'id': test.id(),
            'short': test.id().rsplit('.', 1)[-1],
            'subtest': (str(subtest) if subtest is not None else None),
            'exc_type': exc_type.__name__ if exc_type else None,
            'exc_module': getattr(exc_type, '__module__', ''),
            'exc_str': str(exc) if exc is not None else '',
            'chained': bool(getattr(exc, '__cause__', None)
                            or getattr(exc, '__context__', None)),
            'innermost': ({'file': os.path.normpath(inner.filename),
                           'func': inner.name, 'line': inner.lineno}
                          if inner else None),
            'frames': [{'file': os.path.normpath(f.filename), 'func': f.name,
                        'line': f.lineno} for f in frames],
            'text': (''.join(traceback.format_exception(exc_type, exc, tb))
                     if exc_type else ''),
        })

    def _note(self, test, kind, detail=''):
        self.events.append({
            'kind': kind, 'id': test.id(),
            'short': test.id().rsplit('.', 1)[-1], 'subtest': None,
            'exc_type': None, 'exc_module': '', 'exc_str': detail,
            'chained': False, 'innermost': None, 'frames': [],
            'text': detail,
        })

    def addFailure(self, test, err):
        super().addFailure(test, err)
        self._record(test, err, 'fail')

    def addError(self, test, err):
        super().addError(test, err)
        self._record(test, err, 'error')

    def addSubTest(self, test, subtest, err):
        super().addSubTest(test, subtest, err)
        if err is not None:
            kind = 'fail' if issubclass(err[0], test.failureException) \
                else 'error'
            self._record(test, err, kind, subtest=subtest)

    def addExpectedFailure(self, test, err):
        super().addExpectedFailure(test, err)
        self._record(test, err, 'expected_failure')

    def addUnexpectedSuccess(self, test):
        super().addUnexpectedSuccess(test)
        self._note(test, 'unexpected_success',
                   '这条用例被标成预期失败，却通过了')


def main(argv=None):
    paths = (argv if argv is not None else sys.argv[1:])
    suite = unittest.TestSuite(load(p) for p in paths)
    runner = unittest.TextTestRunner(stream=open(os.devnull, 'w'),
                                     resultclass=StructuredResult, verbosity=0)
    result = runner.run(suite)
    payload = {'total': result.testsRun,
               'skipped': [t.id() for t, _ in result.skipped],
               'results': result.events}
    print(MARKER + json.dumps(payload, ensure_ascii=False))
    return 0 if result.wasSuccessful() else 1


if __name__ == '__main__':
    sys.exit(main())
