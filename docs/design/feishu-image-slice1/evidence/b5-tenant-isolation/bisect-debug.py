import os, sys, unittest
from pathlib import Path
ROOT = Path('/home/is3/dw-imgslice1')
sys.path.insert(0, str(ROOT / 'tools/sessionhelper/tests'))
sys.path.insert(0, str(ROOT / 'tools/sessionhelper'))
from _suite_isolation import isolated_environment, assert_isolated, isolate_test_cases
import sessionhelper.codexDriver as cd
orig_start = cd.CodexProtocolDriver.start
def dbg_start(self):
    print(f"DBG_START id={id(self)} transport={getattr(self,'_transport_mode',None)} manage={getattr(self,'_manage_daemon',None) if hasattr(self,'_manage_daemon') else getattr(self,'_manage_daemon',None)} init={cd.StdioJsonRpc.__init__}", flush=True)
    try:
        return orig_start(self)
    except Exception as exc:
        print(f"DBG_START_FAIL {type(exc).__name__}: {exc}", flush=True)
        raise
cd.CodexProtocolDriver.start = dbg_start
mods = sys.argv[1:]
with isolated_environment('codex') as directory:
    assert_isolated(directory, 'codex')
    sys.path[:0] = [str(ROOT / 'tools/sessionhelper'), str(ROOT / 'view-service')]
    os.environ['PYTHONPATH'] = os.pathsep.join(sys.path[:2])
    os.chdir(ROOT)
    loader = unittest.TestLoader()
    suite = unittest.TestSuite()
    for name in mods:
        suite.addTests(loader.loadTestsFromName(name))
    with isolate_test_cases('codex'):
        result = unittest.TextTestRunner(verbosity=2).run(suite)
    sys.exit(0 if result.wasSuccessful() else 1)
