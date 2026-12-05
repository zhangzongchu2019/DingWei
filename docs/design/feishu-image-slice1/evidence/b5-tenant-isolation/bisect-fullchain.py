import os, sys, unittest
from pathlib import Path
ROOT = Path('/home/is3/dw-imgslice1')
sys.path.insert(0, str(ROOT / 'tools/sessionhelper/tests'))
from _suite_isolation import isolated_environment, assert_isolated, isolate_test_cases
mods = sys.argv[1:]
with isolated_environment(os.environ.get('BISECT_PROFILE','codex')) as directory:
    assert_isolated(directory, os.environ.get('BISECT_PROFILE','codex'))
    sys.path[:0] = [str(ROOT / 'tools/sessionhelper'), str(ROOT / 'view-service')]
    os.environ['PYTHONPATH'] = os.pathsep.join(sys.path[:2])
    os.chdir(ROOT)
    loader = unittest.TestLoader()
    suite = unittest.TestSuite()
    for name in mods:
        suite.addTests(loader.loadTestsFromName(name))
    with isolate_test_cases(os.environ.get('BISECT_PROFILE','codex')):
        result = unittest.TextTestRunner(verbosity=2).run(suite)
    sys.exit(0 if result.wasSuccessful() else 1)
