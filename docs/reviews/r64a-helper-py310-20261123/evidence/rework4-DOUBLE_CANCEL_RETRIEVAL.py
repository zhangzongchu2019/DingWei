"""A second parent cancellation during cleanup must not drop child ownership."""
import asyncio,contextlib,gc,io,json,os,sys
sys.path.insert(0,os.path.join(os.environ['REVIEW_SOURCE_ROOT'],'tools/sessionhelper'))
from sessionhelper.app import supervise_connection_loops
async def main():
 ready=asyncio.Event();cleaning=asyncio.Event();finish=asyncio.Event();children=[];events=[];capture=io.StringIO()
 loop=asyncio.get_running_loop();prior=loop.get_exception_handler()
 class FixtureCleanupError(Exception):pass
 async def child():
  ready.set()
  try:await asyncio.Event().wait()
  finally:
   cleaning.set();await finish.wait();raise FixtureCleanupError('DO-NOT-LOG-BODY')
 async def owned():
  children.append(asyncio.current_task());await child()
 loop.set_exception_handler(lambda loop,ctx:events.append({'message':ctx.get('message'),'error_type':type(ctx.get('exception')).__name__}))
 try:
  with contextlib.redirect_stdout(capture):
   parent=asyncio.create_task(supervise_connection_loops([owned()]))
   await ready.wait();parent.cancel('first-parent-stop');await cleaning.wait()
   parent.cancel('second-parent-stop');await asyncio.gather(parent,return_exceptions=True)
   finish.set();await asyncio.wait(children,timeout=1)
   children.clear();del parent
   gc.collect();await asyncio.sleep(0);gc.collect()
  print(json.dumps({'runtime':sys.version,'unretrieved_events':events,'captured':capture.getvalue()}),flush=True)
  assert not events,'SECOND_PARENT_CANCEL_DROPS_CHILD_TERMINAL_RETRIEVAL'
  assert 'DO-NOT-LOG-BODY' not in capture.getvalue()
 finally:
  finish.set()
  for task in children:
   if not task.done():task.cancel()
  if children:await asyncio.gather(*children,return_exceptions=True)
  loop.set_exception_handler(prior)
asyncio.run(main())
