"""Real writer re-entry after release: an old finally must not close a new fd.
No product patch; intentionally use the same writer instance and normal OS fd reuse.
"""
import asyncio,fcntl,json,os,sys,tempfile
sys.path.insert(0,os.path.join(os.environ['REVIEW_SOURCE_ROOT'],'tools/sessionhelper'))
from sessionhelper.outbound_receipt import OutboundReceiptBroker
from sessionhelper.outbound_recovery import OutboundRecovery
async def main():
 with tempfile.TemporaryDirectory() as temp:
  writes=[];b=OutboundReceiptBroker(['sender.owner'])
  class WS:
   async def send(self,data):writes.append(json.loads(data))
  ws=WS();b.prepare(ws);b.negotiated=True
  b.recovery={'sender_id':'sender','targets':[{'agent_id':'target','full_name':'target.owner','aliases':['target']}]}
  w=OutboundRecovery(os.path.join(temp,'out.db'),b,lambda:'sender.owner#enrolled')
  w.queue.update_peer('sender',b.recovery['targets'])
  for rid in ('one','two'):w.queue.submit(rid,'target','synthetic-body',{})
  old=asyncio.create_task(w.run());new=None
  try:
   for _ in range(400):
    if len(writes)==1:break
    await asyncio.sleep(.005)
   assert len(writes)==1
   old_fd=w._writer_fd;old_generation=w._writer_generation
   w.release_writer_lock()
   new=asyncio.create_task(w.run())
   for _ in range(400):
    if len(writes)==2:break
    await asyncio.sleep(.005)
   assert len(writes)==2,'new run must have acquired lock and started second intent'
   new_fd=w._writer_fd;new_generation=w._writer_generation
   _,_,future=b.pending[writes[0]['id']];future.set_result({'delivery_id':'dw-dlv_'+'a'*32})
   await asyncio.wait({old},timeout=1)
   same_fd=old_fd==new_fd
   owned_after=w._writer_fd
   probe=os.open(w.queue.path+'.writer',os.O_RDWR);lock_held=False
   try:
    try:fcntl.flock(probe,fcntl.LOCK_EX|fcntl.LOCK_NB)
    except BlockingIOError:lock_held=True
   finally:os.close(probe)
   data={'runtime':sys.version,'old_fd':old_fd,'new_fd':new_fd,'natural_fd_reuse':same_fd,'old_generation':old_generation,'new_generation':new_generation,'generation_after_old_finally':w._writer_generation,'old_done':old.done(),'new_alive':not new.done(),'writer_fd_after_old_finally':owned_after,'replacement_lock_still_held':lock_held,'writes':len(writes)}
   print(json.dumps(data),flush=True)
   assert old.done() and not new.done()
   assert owned_after==new_fd and lock_held,'OLD_FINALLY_CLOSED_REUSED_NEW_GENERATION_FD'
  finally:
   for task in (old,new):
    if task is not None and not task.done():task.cancel()
   await asyncio.gather(*[x for x in (old,new) if x is not None],return_exceptions=True)
asyncio.run(main())
