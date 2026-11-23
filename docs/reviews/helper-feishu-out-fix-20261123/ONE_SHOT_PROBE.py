"""Same public handler contract on baseline, fixed product, and withdrawal."""
import asyncio,json,os,sys,tempfile
sys.path.insert(0,os.path.join(os.environ['REVIEW_SOURCE_ROOT'],'tools/sessionhelper'))
from sessionhelper.outbound_receipt import OutboundReceiptBroker
from sessionhelper.outbound_recovery import OutboundRecovery
async def main():
 with tempfile.TemporaryDirectory() as temp:
  frames=[]
  class WS:
   async def send(self,data):frames.append(json.loads(data))
  ws=WS();broker=OutboundReceiptBroker(['sender.owner']);broker.prepare(ws);broker.negotiated=True
  broker.recovery={'sender_id':'sender','targets':[{'agent_id':'target','full_name':'target.owner','aliases':['target']}]}
  writer=OutboundRecovery(os.path.join(temp,'out.db'),broker,lambda:'sender.owner#u_owner')
  writer.queue.update_peer('sender',broker.recovery['targets'])
  out=await writer.handler().submit_request('ou_fixture#u_owner#UnifiedRobot','fixture-body',{},'same-request')
  print(json.dumps({'outcome':out,'ws_body_writes':len(frames)}),flush=True)
  assert out['phase']=='unknown' and len(frames)==1,'EXTERNAL_ONE_SHOT_NOT_RESTORED'
  with writer.queue.db() as db:assert db.execute('SELECT count(*) FROM outbound_request').fetchone()[0]==0
  prior=await writer.handler().submit_request('ou_fixture#u_owner#UnifiedRobot','fixture-body',{},'same-request')
  assert prior==out and len(frames)==1,'EXTERNAL_UNKNOWN_WAS_REPLAYED'
  print('EXTERNAL_ONE_SHOT_PROBE_OK',flush=True)
asyncio.run(main())
