import os,sys,json,types,unittest,threading,ast,time
from pathlib import Path
root=Path(sys.argv[1]);mode=sys.argv[2];cpu=int(sys.argv[3]);
sys.path[:0]=[str(root/'tools/sessionhelper/tests'),str(root/'tools/sessionhelper')]
p=root/'tools/sessionhelper/tests/test_guide_staging.py';s=p.read_text()
if mode in ('A','Aplain'):
 old='if not admitted.wait(2):\n                        raise AssertionError("fixture admission barrier was not released")';assert s.count(old)==1;s=s.replace(old,'threading.Event().wait(0.08)')
if mode in ('B','Bplain'):
 old='                    admitted.set()';assert s.count(old)==1;s=s.replace(old,'                    pass # independent mutation: no admission signal')
m=types.ModuleType('independent_guide_fixture');m.__file__=str(p);sys.modules[m.__name__]=m;exec(compile(s,str(p),'exec'),m.__dict__)
from sessionhelper.driver_adapter import DriverAdapter
from sessionhelper.claudeDriver import ClaudeProtocolDriver
returned=set();trace=[];orig_admit=DriverAdapter._admit_from_receipt;orig_deliver=ClaudeProtocolDriver.deliver
lock=threading.Lock()
def deliver(self,ident,*a,**kw):
 try:return orig_deliver(self,ident,*a,**kw)
 finally:
  with lock:returned.add(ident);trace.append({'event':'deliver_return','id':ident,'mono':time.monotonic()})
def admit(self,command,receipt):
 result=orig_admit(self,command,receipt)
 if result:
  with lock:trace.append({'event':'admitted','id':command.delivery_id,'before_deliver_return':command.delivery_id not in returned,'mono':time.monotonic()})
 return result
if not mode.endswith('plain'):DriverAdapter._admit_from_receipt=admit;ClaudeProtocolDriver.deliver=deliver
os.sched_setaffinity(0,{cpu})
m.setUpModule()
try:
 suite=unittest.TestSuite([m.GuideRealAdapterBoundaryTest('test_claude_stream_json_user_frame_boundary_counts_zero_one_two')]);result=unittest.TextTestRunner(verbosity=2).run(suite)
 print('INDEPENDENT_ORDER_TRACE '+json.dumps(trace),flush=True)
 if result.wasSuccessful() and not mode.endswith('plain'):assert any(x.get('before_deliver_return') for x in trace),'REVIEW_ADMISSION_BEFORE_RETURN_MISSING'
 sys.exit(0 if result.wasSuccessful() else 1)
finally:m.tearDownModule()
