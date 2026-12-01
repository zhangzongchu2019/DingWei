"""Real helper process -> CLI adapter -> installed send.py -> IPC -> journal/Hub stub.

Only the model CLI and remote Hub contract are synthetic; no production endpoint.
"""
import asyncio
import json
import os
from pathlib import Path
import shlex
import socket
import sqlite3
import subprocess
import sys
import tempfile
import threading
import time
import unittest
from unittest.mock import patch
import websockets
try:
    from sessionhelper import ipc_discovery as discovery
except ImportError:
    discovery=None  # baseline injection runs only the real process cases
from sessionhelper.config import Config
from sessionhelper.cli import CLIAdapter

PKG=Path(__file__).resolve().parents[1]
CLI=r'''import os,sys,time,json,sqlite3,subprocess
from pathlib import Path
print('SOCK READY\n› ',flush=True)
root=Path.home();script=root/'.dingwei/send.py';result={'env_ok':all(os.environ.get(k)==os.environ['FAKE_EXPECTED_SOCK'] for k in ('SH_MCP_IPC_SOCK','DINGWEI_MCP_IPC_SOCK')),'runs':[]}
try:
 deadline=time.monotonic()+20
 while time.monotonic()<deadline:
  try:
   with sqlite3.connect('file:'+os.environ['FAKE_DB']+'?mode=ro',uri=True) as db:
    if db.execute("SELECT count(*) FROM outbound_target WHERE full_name='target.owner'").fetchone()[0]:break
  except sqlite3.Error:pass
  time.sleep(.05)
 else:raise RuntimeError('peer catalog not ready')
 for mode in ['inherited','no-socket-vars','no-ipc-vars']:
  env=dict(os.environ)
  if mode!='inherited':
   for k in ('SH_MCP_IPC_SOCK','DINGWEI_MCP_IPC_SOCK'):env.pop(k,None)
  if mode=='no-ipc-vars':env.pop('DINGWEI_MCP_IPC_DISCOVERY',None)
  guard="import os,socket,sys,runpy; original=socket.socket.connect\ndef connect(sock,address):\n if sock.family==socket.AF_UNIX and address!=os.environ['FAKE_EXPECTED_SOCK']: raise OSError('TEST_FOREIGN_SOCKET_BLOCKED')\n return original(sock,address)\nsocket.socket.connect=connect;sys.argv=sys.argv[1:];runpy.run_path(sys.argv[0],run_name='__main__')"
  p=subprocess.run([sys.executable,'-c',guard,str(script),'target.owner','--request-id','sock-'+mode,'SYNTHETIC SOCK '+mode],env=env,capture_output=True,text=True,timeout=10)
  result['runs'].append({'mode':mode,'rc':p.returncode,'stdout':p.stdout,'stderr':p.stderr})
except Exception as e:result['error']=type(e).__name__+': '+str(e)
Path(os.environ['FAKE_OUT']).write_text(json.dumps(result))
for line in sys.stdin:print('SOCK READY\n› ',flush=True)
'''


class SelfhostSendSocket(unittest.TestCase):
    def _layout(self,container):
        with tempfile.TemporaryDirectory(prefix='sock-e2e-',dir='/tmp') as tmp:
            base=Path(tmp);home=base/'h';home.mkdir();state=home/'.dingwei-seat';state.mkdir()
            sock=base/'run/sessionhelper/dingwei-mcp.sock' if container else state/'dingwei-mcp.sock'
            sock.parent.mkdir(parents=True,exist_ok=True);cli=base/'cli.py';cli.write_text(CLI)
            loop=asyncio.new_event_loop();ready=threading.Event();frames=[];port=[];server=[]
            async def handling(ws):
                async for text in ws:
                    e=json.loads(text);m=e.get('meta',{});kind=m.get('type')
                    if kind=='session_capabilities' and m.get('outbound_receipt_cap_nonce'):
                        cap={'type':'outbound_capabilities','version':1,'nonce':m['outbound_receipt_cap_nonce'],'durable_agent_queue':True,'outbound_recovery_v1':True,'sender_agent_id':'sender','targets':[{'agent_id':'target','full_name':'target.owner','aliases':['target']}]}
                        await ws.send(json.dumps({'from':'workpulse#u_owner','to':'seat#u_owner','meta':cap}))
                    elif m.get('outbound_recovery_v1') and e.get('body','').startswith('SYNTHETIC SOCK'):
                        frames.append(e)
                        receipt={'type':'outbound_receipt','version':1,'nonce':m['outbound_receipt_nonce'],'source_message_id':e['id'],'state':'queued','durable':True,'delivery_id':'dw-dlv_'+e['id']}
                        await ws.send(json.dumps({'from':'workpulse#u_owner','to':'seat#u_owner','meta':receipt}))
            async def handler(ws):
                try:await handling(ws)
                except websockets.ConnectionClosed:pass
            async def start():
                s=await websockets.serve(handler,'127.0.0.1',0);server.append(s);port.append(s.sockets[0].getsockname()[1]);ready.set()
            def serving():loop.run_until_complete(start());loop.run_forever()
            thread=threading.Thread(target=serving,daemon=True);thread.start();self.assertTrue(ready.wait(5))
            env={'PATH':os.environ['PATH'],'HOME':str(home),'PYTHONPATH':str(PKG),'PYTHONDONTWRITEBYTECODE':'1','SH_WS_BASE':'ws://127.0.0.1:'+str(port[0]),'SH_SESSION_NAME':'seat','SH_KEY_ID':'u_owner','SH_SECRET':'SYNTHETIC_ONLY','SH_STATE_DIR':str(state),'SH_INBOX_DB':str(state/'inbox.db'),'DINGWEI_MCP_IPC_SOCK':str(sock),'SH_MODE':'cli','SH_CLI':'codex','SH_CLI_CMD':shlex.join([sys.executable,str(cli)]),'SH_CLI_CWD':str(home),'SH_CLI_READY_PATTERNS':'SOCK READY','SH_CLI_READY_TIMEOUT':'20','SH_PROVISION_NO_EXIT':'1','CODEX_HOME':str(home/'codex'),'FAKE_DB':str(state/'inbox.db.outbound.db'),'FAKE_EXPECTED_SOCK':str(sock),'FAKE_OUT':str(base/'result.json')}
            with (base/'helper.log').open('w') as log:
                process=subprocess.Popen([sys.executable,'-m','sessionhelper'],cwd=PKG,env=env,stdout=log,stderr=subprocess.STDOUT)
                try:
                    deadline=time.monotonic()+30;result_path=base/'result.json'
                    while not result_path.exists() and time.monotonic()<deadline and process.poll() is None:time.sleep(.05)
                    self.assertTrue(result_path.exists(),'SOCK_E2E CLI result missing; helper rc='+str(process.poll()))
                    result=json.loads(result_path.read_text());self.assertNotIn('error',result,'SOCK_E2E cli/send failed')
                    self.assertTrue(result['env_ok'],'SOCK_ENV both socket variables must equal configured self endpoint')
                    self.assertEqual(len(result['runs']),3)
                    for item in result['runs']:
                        self.assertEqual(item['rc'],0,'SOCK_DISCOVERY_BUSINESS '+item['mode']+' '+item['stderr'])
                        out=json.loads(item['stdout']);self.assertEqual(out['outcome'],'accepted','SOCK_DISCOVERY_BUSINESS accepted')
                        self.assertIn(out['phase'],('local_queued','hub_durable_queued'))
                    deadline=time.monotonic()+10
                    while len(frames)<3 and time.monotonic()<deadline:time.sleep(.05)
                    self.assertEqual(len(frames),3,'SOCK_E2E real IPC -> helper journal -> synthetic Hub')
                    self.assertEqual(len({e['id'] for e in frames}),3)
                    with sqlite3.connect(state/'inbox.db.outbound.db') as db:self.assertEqual(db.execute('SELECT count(*) FROM outbound_request').fetchone()[0],3)
                    print('SOCK_E2E '+json.dumps({'layout':'container' if container else 'selfhost','env_ok':True,'send_modes':3,'hub_frames':3}),flush=True)
                finally:
                    process.terminate()
                    try:process.wait(timeout=5)
                    except subprocess.TimeoutExpired:process.kill();process.wait()
                    async def close():
                        server[0].close();await server[0].wait_closed()
                    asyncio.run_coroutine_threadsafe(close(),loop).result(5);loop.call_soon_threadsafe(loop.stop);thread.join(5);loop.close()

    def test_selfhost_real_helper_cli_send(self):self._layout(False)
    def test_container_real_helper_cli_send(self):self._layout(True)

    def test_discovery_private_record_and_stale_or_other_process_rejected(self):
        with tempfile.TemporaryDirectory(dir='/tmp') as tmp:
            path=Path(tmp)/'ipc.sock';s=socket.socket(socket.AF_UNIX);s.bind(str(path))
            self.addCleanup(s.close);record=Path(discovery.publish(tmp,'seat',str(path)))
            self.assertEqual(discovery.resolve({'HOME':tmp}),str(path))
            original=json.loads(record.read_text());wrong=dict(original,helper_start='stale')
            record.write_text(json.dumps(wrong))
            with self.assertRaises(discovery.EndpointUnavailable,msg='SOCK_STALE_OR_PRIVATE'):discovery.resolve({'HOME':tmp})
            child=subprocess.Popen([sys.executable,'-c','import time;time.sleep(10)'])
            try:
                wrong=dict(original,helper_pid=child.pid,helper_start=discovery.process_identity(child.pid)[1]);record.write_text(json.dumps(wrong))
                with self.assertRaises(discovery.EndpointUnavailable,msg='SOCK_FOREIGN'):discovery.resolve({'HOME':tmp})
            finally:child.terminate();child.wait()
            record.write_text(json.dumps(original));record.chmod(0o644)
            with self.assertRaises(discovery.EndpointUnavailable,msg='SOCK_STALE_OR_PRIVATE'):discovery.resolve({'HOME':tmp})

    def test_no_unscoped_run_fallback_and_explicit_priority(self):
        with tempfile.TemporaryDirectory(dir='/tmp') as tmp:
            with self.assertRaisesRegex(discovery.EndpointUnavailable,'SH_MCP_IPC_SOCK'):discovery.resolve({'HOME':tmp})
            self.assertEqual(discovery.resolve({'SH_MCP_IPC_SOCK':'/explicit/a','DINGWEI_MCP_IPC_SOCK':'/explicit/b'}),'/explicit/a')
            self.assertEqual(discovery.resolve({'DINGWEI_MCP_IPC_SOCK':'/explicit/b'}),'/explicit/b')

    def test_ambiguous_and_symlink_records_do_not_pick_a_seat(self):
        with tempfile.TemporaryDirectory(dir='/tmp') as tmp:
            path=Path(tmp)/'sock';s=socket.socket(socket.AF_UNIX);s.bind(str(path));self.addCleanup(s.close)
            first=Path(discovery.publish(tmp,'seat-a',str(path)));second=Path(discovery.publish(tmp,'seat-b',str(path)))
            with self.assertRaises(discovery.EndpointUnavailable,msg='SOCK_STALE_OR_PRIVATE'):discovery.resolve({'HOME':tmp})
            self.assertEqual(discovery.resolve({'HOME':tmp,'DINGWEI_MCP_IPC_DISCOVERY':str(first)}),str(path))
            second.unlink();saved=first.with_suffix('.saved');first.rename(saved);first.symlink_to(saved)
            with self.assertRaises(discovery.EndpointUnavailable,msg='SOCK_STALE_OR_PRIVATE'):discovery.resolve({'HOME':tmp})

    def test_send_missing_socket_prints_help_and_keeps_unknown(self):
        with tempfile.TemporaryDirectory(dir='/tmp') as tmp:
            env={'PATH':os.environ['PATH'],'HOME':tmp,'PYTHONDONTWRITEBYTECODE':'1'}
            p=subprocess.run([sys.executable,str(PKG/'sessionhelper/send_dingwei.py'),'target.owner','--request-id','missing','SYNTHETIC'],env=env,capture_output=True,text=True)
            self.assertEqual(p.returncode,2)
            self.assertEqual(json.loads(p.stdout)['reason'],'ipc_confirmation_unavailable')
            self.assertIn('SH_MCP_IPC_SOCK',p.stderr,'SOCK_HELP');self.assertIn('DINGWEI_MCP_IPC_SOCK',p.stderr,'SOCK_HELP')

    def test_tmux_command_carries_only_endpoint_settings(self):
        cfg=Config(session_name='seat',key_id='owner',secret='SYNTHETIC',cli_name='codex',cli_cmd=['/bin/echo','SOCK READY'],cli_cwd='/tmp',cli_launch='tmux',cli_ready_timeout=.05)
        adapter=CLIAdapter(cfg);calls=[]
        def run(cmd,**kwargs):calls.append(cmd);return subprocess.CompletedProcess(cmd,0)
        with patch('sessionhelper.cli.subprocess.run',side_effect=run),patch('sessionhelper.cli.time.sleep'),patch.object(adapter,'capture_tmux',return_value=''):
            with self.assertRaises(RuntimeError):adapter.start_tmux()
        command=next(c[-1] for c in calls if 'new-session' in c)
        self.assertTrue(shlex.split(command)[0]=='env','SOCK_TMUX explicit env wrapper')
        self.assertTrue(any(x.startswith('SH_MCP_IPC_SOCK=') for x in shlex.split(command)),'SOCK_TMUX SH export')
        self.assertTrue(any(x.startswith('DINGWEI_MCP_IPC_SOCK=') for x in shlex.split(command)),'SOCK_TMUX DINGWEI export')
