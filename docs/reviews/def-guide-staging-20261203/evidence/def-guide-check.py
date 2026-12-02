import os,sys,unittest,json,subprocess,hashlib,inspect
from pathlib import Path
mode, profile, repeats=sys.argv[1],sys.argv[2],int(sys.argv[3])
os.environ['SH_DRIVER']=profile
os.environ['HELPER_TEST_DRIVER']=profile
import test_guide_staging as mod
source=inspect.getsource(mod)
if mode=='baseline':
 source=subprocess.check_output(['git','show','b8f440c39ef91dd6362839ec9bcbf96afa8fca80:tools/sessionhelper/tests/test_guide_staging.py'],text=True)
 old="            def flush(self):\n                return None\n        class FakeProc:"
 new="            def flush(self):\n                if len(self.frames) == 1:\n                    assert self.driver._active.terminal_seen.wait(2), 'fixture result barrier'\n                    threading.Event().wait(0.08)\n                return None\n        class FakeProc:"
 assert source.count(old)==1
 source=source.replace(old,new)
elif mode=='mutant':
 old='self.make_driver_helper(tmp, driver, profile="claude")'
 assert source.count(old)==1
 source=source.replace(old,'self.make_driver_helper(tmp, driver)')
assert mode in ('baseline','fixed','mutant')
print(json.dumps(dict(mode=mode,profile=profile,repeats=repeats,input_sha256=hashlib.sha256(source.encode()).hexdigest())),flush=True)
exec(compile(source,mod.__file__,'exec'),mod.__dict__)
rows=[]
for n in range(repeats):
 suite=unittest.defaultTestLoader.loadTestsFromName('test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two')
 result=unittest.TextTestRunner(verbosity=2).run(suite)
 failures=[str(err) for _,err in result.failures]
 row=dict(round=n+1,success=result.wasSuccessful(),tests=result.testsRun,errors=len(result.errors),failures=len(result.failures),business_red=any('GUIDE_CONSUMED_AFTER_NATIVE_ADMISSION' in x or 'timed out waiting for adapter boundary' in x for x in failures))
 rows.append(row)
 print('ROUND '+json.dumps(row),flush=True)
print('MATRIX '+json.dumps(rows),flush=True)
if mode=='fixed' or profile=='claude':
 ok=all(x['success'] for x in rows)
else:
 ok=all(not x['success'] and x['business_red'] and x['errors']==0 for x in rows)
raise SystemExit(0 if ok else 1)
