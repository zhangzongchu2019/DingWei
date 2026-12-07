#!/usr/bin/env python3
"""真实 SessionHelper/DriverAdapter/Claude 管道，合成 WS 与 loopback provider；不连接 Hub。"""
import argparse,asyncio,json,os,sys,tempfile,threading,time,subprocess
from pathlib import Path
from http.server import ThreadingHTTPServer
from helper_control_probe_provider import Provider
ROOT=Path(__file__).resolve().parents[1]
sys.path[:0]=[str(ROOT/'tools/sessionhelper'),str(ROOT/'tools/sessionhelper/tests')]
from _smoke_isolation import isolated_helper_env,check_helper_env_isolated,real_ipc_state
p=argparse.ArgumentParser();p.add_argument('--out',required=True);p.add_argument('--attested',action='store_true');a=p.parse_args();out=Path(a.out).resolve();out.mkdir(parents=True,exist_ok=True)
WRAPPER='''import subprocess,sys,threading,json,time,os,signal
from pathlib import Path
out=Path(sys.argv[1]);p=subprocess.Popen(sys.argv[2:],stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True,bufsize=1)
def stop(*args):
 p.terminate()
 try:p.wait(timeout=3)
 except subprocess.TimeoutExpired:p.kill();p.wait()
 sys.exit(0)
signal.signal(signal.SIGTERM,stop)
def pump():
 with (out/'stdin.jsonl').open('w') as f:
  for line in sys.stdin:
   f.write(json.dumps({'utc_epoch':time.time(),'raw':line.rstrip('\\n')})+'\\n');f.flush();p.stdin.write(line);p.stdin.flush()
threading.Thread(target=pump,daemon=True).start()
with (out/'stdout.jsonl').open('w') as f:
 for line in p.stdout:
  f.write(json.dumps({'utc_epoch':time.time(),'raw':line.rstrip('\\n')})+'\\n');f.flush();sys.stdout.write(line);sys.stdout.flush()
'''
server=ThreadingHTTPServer(('127.0.0.1',0),Provider);threading.Thread(target=server.serve_forever,daemon=True).start();before=real_ipc_state();results=[]
try:
 for name in ('compact','clear','usage','cost'):
  d=out/name;d.mkdir(exist_ok=True)
  with tempfile.TemporaryDirectory(prefix='hctrl-path-') as tmp:
   tmp=Path(tmp);original=dict(os.environ);os.environ.clear();os.environ.update(PATH='/usr/local/bin:/usr/bin:/bin',LANG='C.UTF-8',TZ='UTC',TERM='dumb')
   env=isolated_helper_env(tmp,name,{})
   env.update(SH_DRIVER='claude',SH_CLI_CWD=str(tmp),SH_STATE_DIR=str(tmp/'state'),DINGWEI_MCP_IPC_SOCK=env['SH_MCP_IPC_SOCK'],WP_DB_PATH=str(tmp/'hub.db'),WP_ADDR='127.0.0.1:0',WP_INTERNAL_ADDR='127.0.0.1:0',CLAUDE_CONFIG_DIR=str(tmp/'claude'),XDG_CONFIG_HOME=str(tmp/'xdg'),ANTHROPIC_API_KEY='synthetic-loopback-only',ANTHROPIC_BASE_URL='http://127.0.0.1:'+str(server.server_port),CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC='1',DISABLE_AUTOUPDATER='1',DISABLE_TELEMETRY='1',IS_SANDBOX='1',BROWSER='/bin/false')
   os.environ.clear();os.environ.update(env);check_helper_env_isolated(env,tmp)
   from sessionhelper.app import SessionHelper
   from sessionhelper.config import Config
   wrapper=tmp/'claude-proxy.py';wrapper.write_text(WRAPPER)
   cmd=[sys.executable,str(wrapper),str(d),'/usr/local/bin/claude','-p','--input-format','stream-json','--output-format','stream-json','--replay-user-messages','--include-partial-messages','--verbose','--dangerously-skip-permissions','--model','fixture-model','--tools','']
   cfg=Config(session_name=name,key_id='FB-synthetic-2642',secret='synthetic-local-only',owner='fixture',mode='driver',cli_FFE=str(tmp),state_dir=str(tmp/'state'),inbox_db=str(tmp/'inbox.db'),mcp_ipc_sock=env['SH_MCP_IPC_SOCK'],cli_FFA=cmd,collect=False,admission_timeout_seconds=4)
   helper=None;start=time.time()
   class WS:
    async def send(self,raw):
     with (d/'helper-outbound.jsonl').open('a') as f:f.write(raw+'\n')
   async def submit(body,i):
    item={'id':name+'-'+str(i),'from':'workpulse#FB-synthetic-2642','to':helper.book.self_addr,'body':body,'meta':{'source_kind':'user','source_display_name':'View','console_principal_id':'fixture','reply_policy':'no_reply'}}
    if i == 9 and a.attested:
     item['meta']['helper_control_v1']={'command':body,'channel':'view_v2_attested','owner':cfg.owner,'key_id':cfg.key_id,'session':cfg.session_name}
    await helper.process_inbound_message(WS(),item,enrich_files=False)
    limit=time.monotonic()+10
    while time.monotonic()<limit:
     q=helper.adapter._commands
     if q.current is None and not q.pending:return
     await asyncio.sleep(.02)
    raise RuntimeError('helper command did not settle within 10s')
   try:
    helper=SessionHelper(cfg)
    for i in range(8):asyncio.run(submit('LOCAL_BASELINE_SEED_'+str(i),i))
    start=time.time();asyncio.run(submit('/'+name,9));reply=helper.adapter.next_control_result(.2) if a.attested else None;results.append({'command':'/'+name,'settled':True,'elapsed_seconds':time.time()-start,'control_reply':reply['body'] if reply else None})
   except Exception as exc:results.append({'command':'/'+name,'error':type(exc).__name__+': '+str(exc)})
   finally:
    if helper is not None:helper.adapter.close_lane()
    os.environ.clear();os.environ.update(original)
   rows=[]
   if (d/'stdout.jsonl').exists():
    for line in (d/'stdout.jsonl').read_text().splitlines():
     row=json.loads(line)
     if row['utc_epoch']>=start:
      try:rows.append(json.loads(row['raw']))
      except ValueError:pass
   results[-1]['end_frames']=[f for f in rows if f.get('type')=='result'];results[-1]['isReplay']=any(f.get('isReplay') for f in rows);print(json.dumps(results[-1]),flush=True)
finally:
 server.shutdown();server.server_close();after=real_ipc_state();assert before==after
 (out/'SAFETY.json').write_text(json.dumps({'before':before,'after':after,'equal':True,'scope':'real SessionHelper + real Claude; synthetic websocket sink and loopback provider; no Hub or live IPC connection'},indent=2)+'\n')
 (out/'RESULTS.json').write_text(json.dumps(results,indent=2)+'\n')

if any(row.get('error') for row in results):
 sys.exit(1)
