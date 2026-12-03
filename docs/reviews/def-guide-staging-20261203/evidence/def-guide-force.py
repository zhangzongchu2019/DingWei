import os,sys,unittest,json
from sessionhelper.driver_adapter import DriverAdapter
import test_guide_staging
orig=DriverAdapter._deliver_regular_command
def diagnostic(self,command):
 store=getattr(self.driver,'_store',None);ledger=self.delivery_lifecycle;row=ledger.lifecycle(command.delivery_id) if ledger else None
 print('DIAG '+json.dumps({'profile':os.environ.get('SH_DRIVER'),'which':self._which,'driver':type(self.driver).__module__+'.'+type(self.driver).__name__,'store':type(store).__module__+'.'+type(store).__name__,'get_by_envelope':callable(getattr(store,'get_by_envelope',None)),'state':(row or {}).get('state'),'delivery':command.delivery_id}),flush=True)
 return orig(self,command)
DriverAdapter._deliver_regular_command=diagnostic
profile=sys.argv[1];os.environ['SH_DRIVER']=profile;os.environ['HELPER_TEST_DRIVER']=profile
# Force native result before stdin.flush returns; no CPU load or live CLI.
import inspect
module_source=inspect.getsource(test_guide_staging)
old='''            def flush(self):
                return None
        class FakeProc:'''
new='''            def flush(self):
                if len(self.frames) == 1:
                    assert self.driver._active.terminal_seen.wait(2), 'fixture result barrier'
                    threading.Event().wait(0.08)
                return None
        class FakeProc:'''
assert module_source.count(old)==1
module_source=module_source.replace(old,new)
import hashlib
print('FIXTURE_SOURCE_SHA256='+hashlib.sha256(module_source.encode()).hexdigest(),flush=True)
exec(compile(module_source,test_guide_staging.__file__,'exec'),test_guide_staging.__dict__)
suite=unittest.defaultTestLoader.loadTestsFromName('test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two')
r=unittest.TextTestRunner(verbosity=2).run(suite);sys.exit(not r.wasSuccessful())
