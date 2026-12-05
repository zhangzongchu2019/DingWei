from pathlib import Path
import asyncio,importlib.util,json,contextlib,io,sys,tempfile,subprocess
from unittest.mock import patch
from sessionhelper.ipc_listener import serve_ipc
W=Path.cwd();S=W.parent;DID='dw-dlv_'+'a'*32
cases=[('withdrawn',0),('already_withdrawn',0),('withdrawing',2),('not_withdrawable',1),('upgrade_required',1),('denied',1),('unsupported',1),('unknown',2)]
mods={}
for label,rev in [('old','b260fe257470d513870ab83734af9652bc3b7f4c'),('candidate','HEAD')]:
 p=S/(label+'-send-compat.py');p.write_bytes(subprocess.check_output(['git','show',rev+':tools/sessionhelper/sessionhelper/send_dingwei.py']))
 spec=importlib.util.spec_from_file_location(label+'_send_compat',p);m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);mods[label]=m
async def main():
 rows=[]
 async def sender(*a):raise AssertionError('P2DC_COMPAT_MUST_NOT_SEND_BODY')
 for label,m in mods.items():
  for status,rc in cases:
   with tempfile.TemporaryDirectory(prefix='p2dc-compat-') as root:
    sock=str(Path(root)/'ipc.sock');calls=[]
    async def handler(args):
     calls.append(args);terminal=status in ('withdrawn','already_withdrawn')
     return {'ok':terminal,'status':status,'delivery_id':DID,'withdrawn':terminal}
    bound=asyncio.Event();task=asyncio.create_task(serve_ipc(sock,sender,bound=bound,delivery_status_handler=handler));await asyncio.wait_for(bound.wait(),2)
    try:
     out,err=io.StringIO(),io.StringIO()
     with patch.object(m,'SOCK',sock),patch.object(m,'remember_request',side_effect=AssertionError('P2DC_COMPAT_CALLER_JOURNAL_USED')),patch.object(sys,'argv',['send.py','--withdraw',DID]),contextlib.redirect_stdout(out),contextlib.redirect_stderr(err):
      try:await asyncio.to_thread(m.main)
      except SystemExit as e:actual=e.code
     result=json.loads(out.getvalue());assert actual==rc,(label,status,actual,rc);assert result['status']==status,(label,result);assert calls==[{'type':'delivery_withdraw_v1','delivery_id':DID}],calls
     assert not (Path(root)/'.dingwei/outbound-caller.db').exists()
     row=dict(client=label,status=status,expected_rc=rc,native_cli_rc=actual,payload=result,stderr=err.getvalue(),calls=calls);rows.append(row);print(json.dumps(row,ensure_ascii=False))
    finally:
     task.cancel()
     try:await task
     except asyncio.CancelledError:pass
 assert len(rows)==16
 print('P2DC_OLD_NEW_FOUR_FIELD_CLI_PARITY_PASS cases=16')
asyncio.run(main())
