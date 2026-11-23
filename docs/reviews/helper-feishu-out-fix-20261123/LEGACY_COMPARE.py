"""Compare old .39 method and current handler with the same offline target."""
import ast,asyncio,json,os,subprocess,sys,tempfile,types
from pathlib import Path
root=Path(__file__).resolve().parents[3];sys.path.insert(0,str(root/'tools/sessionhelper'))
from sessionhelper.outbound_receipt import OutboundReceiptBroker
from sessionhelper.outbound_recovery import OutboundRecovery
from sessionhelper.protocol import envelope,session_addr
from sessionhelper.send_dingwei import checked_outcome
source=subprocess.check_output(['git','show','d26a342d08d28bcae7fb393d50dba12b8359ba8f:tools/sessionhelper/sessionhelper/app.py'],cwd=root).decode()
cls=next(x for x in ast.parse(source).body if isinstance(x,ast.ClassDef) and x.name=='SessionHelper')
f=next(x for x in cls.body if isinstance(x,ast.FunctionDef) and x.name=='_make_send_handler')
ns={'__name__':'sessionhelper.app','__package__':'sessionhelper','asyncio':asyncio,'json':json,'session_addr':session_addr,'envelope':envelope}
exec(compile(ast.Module(body=[f],type_ignores=[]),'frozen-39-method','exec'),ns)
async def main():
 frames=[]
 class WS:
  async def send(self,data):frames.append(json.loads(data))
 ws=WS();broker=OutboundReceiptBroker(['sender.owner']);broker.prepare(ws);broker.negotiated=True
 fake=types.SimpleNamespace(outbound_receipts=broker,book=types.SimpleNamespace(self_addr='sender.owner#u_owner',key_id='u_owner'))
 target='ou_fixture#u_owner#UnifiedRobot'
 old=await ns['_make_send_handler'](fake,ws)(target,'fixture-body',{})
 assert len(frames)==1 and frames[0]['to']==target
 with tempfile.TemporaryDirectory() as tmp:
  writer=OutboundRecovery(os.path.join(tmp,'out.db'),broker,lambda:fake.book.self_addr)
  new=await writer.handler().submit_request(target,'fixture-body',{},'fixture-new')
  assert len(frames)==2 and frames[1]['to']==target and frames[1]['body']==frames[0]['body']
  assert checked_outcome(new,'fixture-new')==new and new['phase']=='unknown'
  print(json.dumps({'old_39_method_only':old,'fixed_handler':new,'each_ws_writes':1,'no_hub_or_feishu_confirmation_simulated':True}),flush=True)
 print('LEGACY_COMPARE_OK no-real-send',flush=True)
asyncio.run(main())
