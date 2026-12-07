#!/usr/bin/env python3
"""Isolated real CLI modal probes. Never submits text or confirms a dialog."""
import json,os,subprocess,sys,tempfile,time,threading
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'tools/sessionhelper'))
from sessionhelper.cli import CLIAdapter
from sessionhelper.config import Config
from sessionhelper.injection_safety import InjectionHeld

output=Path(sys.argv[1]);output.mkdir(parents=True,exist_ok=True)
results=[]
class LocalProvider(BaseHTTPRequestHandler):
 def log_message(self,*args):pass
 def do_GET(self):
  raw=json.dumps({"data":[],"is_allowed":True,"isAllowed":True,"supported":True}).encode()
  self.send_response(200);self.send_header('Content-Type','application/json');self.send_header('Content-Length',str(len(raw)));self.end_headers();self.wfile.write(raw)
 def do_POST(self):
  self.rfile.read(int(self.headers.get('Content-Length','0')))
  self.do_GET()
provider=ThreadingHTTPServer(('127.0.0.1',0),LocalProvider)
threading.Thread(target=provider.serve_forever,daemon=True).start()
for cli,command in [('codex','/home/USER_REDACTED/.local/bin/codex'),('claude','/usr/local/bin/claude')]:
 for mode in ['tmux','pty']:
  root=Path(tempfile.mkdtemp(prefix='is-real-'));workspace=root/'work';workspace.mkdir();sock=root/'tmux';sock.mkdir(mode=0o700)
  env={'HOME':str(root),'PATH':'/usr/local/bin:/usr/bin:/bin','TERM':'xterm-256color','LANG':'C.UTF-8','TZ':'UTC',
       'CODEX_HOME':str(root/'codex'),'CLAUDE_CONFIG_DIR':str(root/'claude'),'XDG_CONFIG_HOME':str(root/'xdg'),
       'TMUX_TMPDIR':str(sock),'WP_DB_PATH':str(root/'test.db'),'WP_ADDR':'127.0.0.1:0','WP_INTERNAL_ADDR':'127.0.0.1:0',
       'HTTP_PROXY':'http://127.0.0.1:9','HTTPS_PROXY':'http://127.0.0.1:9','NO_PROXY':'127.0.0.1,localhost',
       'BROWSER':'/bin/false','CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC':'1','DISABLE_AUTOUPDATER':'1','DISABLE_TELEMETRY':'1'}
  if cli=='claude':
   env.pop('HTTP_PROXY',None);env.pop('HTTPS_PROXY',None)
   env['ANTHROPIC_BASE_URL']=f'http://127.0.0.1:{provider.server_port}'
   env['ANTHROPIC_API_KEY']='synthetic-offline-fixture'
  os.environ.clear();os.environ.update(env)
  Path(env['CODEX_HOME']).mkdir();(Path(env['CODEX_HOME'])/'config.toml').write_text('cli_FAKE_00000000000_00000="file"\n')
  version=subprocess.check_output([command,'--version'],env=env,text=True,stderr=subprocess.STDOUT,timeout=20).strip()
  a=CLIAdapter(Config(session_name='safety-probe',key_id='synthetic-local-only',secret='fixture',cli_FFFK=cli,cli_FAKE03=mode,cli_FFA=[command],cli_FFE=str(workspace),cli_FAKE0_0000000=4,cli_FAKE00_0000001=.2))
  row={'cli':cli,'mode':mode,'version':version,'keys_attempted':0,'result':'FAIL'}
  def forbidden(*args,**kwargs):
   row['keys_attempted']+=1
   raise AssertionError('IS_REAL_CLI_NO_KEYS: harness tripwire prevented unexpected physical input')
  try:
   a.start();end=time.monotonic()+12
   while time.monotonic()<end:
    reason=a.input_safety_reason()
    if reason=='modal':break
    time.sleep(.2)
   screen=a.capture_tmux() if mode=='tmux' else str(a.visible_screen)
   (output/f'{cli}-{mode}-screen.txt').write_text(screen)
   row['reason']=reason;row['ready']=a.ready.is_set()
   assert reason=='modal','IS_REAL_CLI_MODAL_CLASSIFICATION'
   if mode=='tmux':a.send_tmux_text=forbidden
   else:a.child.send=forbidden
   try:a.inject_text('THIS_MUST_NEVER_REACH_A_DIALOG')
   except InjectionHeld:pass
   else:raise AssertionError('IS_REAL_CLI_MODAL_DID_NOT_HOLD')
   assert row['keys_attempted']==0,'IS_REAL_CLI_NO_KEYS'
   assert not a.is_idle(),'IS_REAL_CLI_MODAL_NOT_IDLE'
   row['result']='PASS'
  except Exception as exc:row['error']=str(exc)
  finally:
   a.stop()
   if mode=='tmux':subprocess.run(['tmux','kill-server'],env=env,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
  results.append(row);print(json.dumps(row),flush=True)
root=Path(tempfile.mkdtemp(prefix='is-cdx-draft-'));work=root/'w';work.mkdir();sock=root/'s';sock.mkdir(mode=0o700);home=root/'cdx';home.mkdir()
env={'HOME':str(root),'CODEX_HOME':str(home),'TMUX_TMPDIR':str(sock),'PATH':'/usr/local/bin:/usr/bin:/bin','TERM':'xterm-256color','LANG':'C.UTF-8','FIXTURE_API_KEY':'synthetic-loopback-only','BROWSER':'/bin/false'}
(home/'config.toml').write_text('model="fixture-model"\nmodel_provider="fixture"\ncli_auth_credentials_store="file"\n[model_providers.fixture]\nname="Local fixture"\nbase_url="http://127.0.0.1:9/v1"\nwire_api="responses"\nrequires_openai_auth=false\nenv_key="FIXTURE_API_KEY"\n[projects.'+json.dumps(str(work))+']\ntrust_level="trusted"\n')
os.environ.clear();os.environ.update(env)

from sessionhelper.cli import CLIAdapter
from sessionhelper.config import Config
from sessionhelper.injection_safety import InjectionHeld
a=CLIAdapter(Config(session_name='draft-only',key_id='fixture-local',secret='fixture',cli_FFFK='codex',cli_FAKE03='tmux',cli_FFA=['/home/USER_REDACTED/.local/bin/codex'],cli_FFE=str(work),cli_FAKE0_0000000=8,cli_FAKE00_0000001=.3))
row={'cli':'codex','mode':'tmux','scenario':'live editor draft','result':'FAIL'}
try:
 a.start();time.sleep(2)
 empty=a.input_safety_reason()
 assert empty=='','IS_REAL_CODEX_EMPTY_PLACEHOLDER'
 subprocess.run(['tmux','send-keys','-t',a.tmux_session,'-l','HUMAN_DRAFT_ONLY'],check=True)
 end=time.monotonic()+5
 while time.monotonic()<end and a.input_safety_reason()!='draft':time.sleep(.1)
 (output/'codex-live-draft-before.txt').write_text(a.capture_tmux())
 assert a.input_safety_reason()=='draft','IS_REAL_CODEX_DRAFT_CLASSIFICATION'
 try:a.inject_text('DELIVERY_MUST_NOT_SEND')
 except InjectionHeld:pass
 else:raise AssertionError('IS_REAL_CODEX_DRAFT_NO_INJECTION')
 screen=a.capture_tmux()
 assert 'HUMAN_DRAFT_ONLY' in screen and 'DELIVERY_MUST_NOT_SEND' not in screen,'IS_REAL_CODEX_DRAFT_UNCHANGED'
 (output/'codex-live-draft-screen.txt').write_text(screen)
 row['result']='PASS'
except Exception as exc:row['error']=str(exc)
finally:
 a.stop();subprocess.run(['tmux','kill-server'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
results.append(row);print(json.dumps(row),flush=True)

(output/'RESULTS.json').write_text(json.dumps(results,indent=2)+'\n')
provider.shutdown();provider.server_close()
sys.exit(0 if all(r['result']=='PASS' for r in results) else 1)
