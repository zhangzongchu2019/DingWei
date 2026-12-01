#!/usr/bin/env python3
"""隔离真实Claude管道观测；仅loopback合成provider，无账号、真实Hub或外部推理。"""
import argparse,json,os,queue,shutil,signal,subprocess,sys,tempfile,threading,time
from pathlib import Path
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from datetime import datetime,timezone
ROOT=Path(__file__).resolve().parents[1]
sys.path[:0]=[str(ROOT/'tools/sessionhelper'),str(ROOT/'tools/sessionhelper/tests')]
from _smoke_isolation import isolated_helper_env,spawn_helper,real_ipc_state
p=argparse.ArgumentParser();p.add_argument('--out',required=True);p.add_argument('--claude',default='/usr/local/bin/claude');p.add_argument('--warmup-turns',type=int,default=1);a=p.parse_args();out=Path(a.out).resolve();out.mkdir(parents=True,exist_ok=True)
from helper_control_probe_provider import Provider, requests
server=ThreadingHTTPServer(('127.0.0.1',0),Provider);threading.Thread(target=server.serve_forever,daemon=True).start();before=real_ipc_state();results=[]
try:
 for command in ('/compact','/clear','/usage','/cost'):
  tag=command[1:];d=out/tag;d.mkdir(exist_ok=True)
  with tempfile.TemporaryDirectory(prefix='hcc-native-') as tmp:
   tmp=Path(tmp);work=tmp/'work';work.mkdir()
   minimal={'PATH':'/usr/local/bin:/usr/bin:/bin','LANG':'C.UTF-8','TERM':'dumb','TZ':'UTC'}
   # Do not inherit provider credentials or user config paths either.
   original=dict(os.environ);os.environ.clear();os.environ.update(minimal)
   try:env=isolated_helper_env(tmp,tag,{})
   finally:os.environ.clear();os.environ.update(original)
   env.update(DINGWEI_MCP_IPC_SOCK=env['SH_MCP_IPC_SOCK'],SH_INBOX_DB=str(tmp/'inbox.db'),SH_CLI_CWD=str(work),WP_DB_PATH=str(tmp/'hub.db'),WP_ADDR='127.0.0.1:0',WP_INTERNAL_ADDR='127.0.0.1:0',CLAUDE_CONFIG_DIR=str(tmp/'claude'),XDG_CONFIG_HOME=str(tmp/'xdg'),ANTHROPIC_API_KEY='synthetic-loopback-only',ANTHROPIC_BASE_URL='http://127.0.0.1:'+str(server.server_port),CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC='1',DISABLE_AUTOUPDATER='1',DISABLE_TELEMETRY='1',BROWSER='/bin/false',IS_SANDBOX='1')
   cmd=[a.claude,'-p','--input-format','stream-json','--output-format','stream-json','--replay-user-messages','--include-partial-messages','--verbose','--dangerously-skip-permissions','--model','fixture-model','--tools','']
   q=queue.Queue();frames=[];inputs=[]
   with (d/'stderr.log').open('w') as err:
    proc=spawn_helper(cmd,tmp,env,cwd=work,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=err,text=True,bufsize=1,start_new_session=True)
    def read():
     for line in proc.stdout:
      row={'utc':datetime.now(timezone.utc).isoformat(),'raw':line.rstrip('\n')};frames.append(row);q.put(row)
     q.put(None)
    reader=threading.Thread(target=read,daemon=True);reader.start()
    def send(text):
     f={'type':'user','message':{'role':'user','content':[{'type':'text','text':text}]}};raw=json.dumps(f,ensure_ascii=False);inputs.append({'utc':datetime.now(timezone.utc).isoformat(),'raw':raw});proc.stdin.write(raw+'\n');proc.stdin.flush()
    def drain(seconds):
     start=len(frames);end=time.monotonic()+seconds;seen=[]
     while time.monotonic()<end:
      try:r=q.get(timeout=min(.2,max(.001,end-time.monotonic())))
      except queue.Empty:continue
      if r is None:break
      try:f=json.loads(r['raw'])
      except Exception:continue
      seen.append(f)
      if f.get('type')=='result':break
     return seen
    try:
     
     for index in range(a.warmup_turns):
      send('LOCAL_BASELINE_SEED_'+str(index));warm=drain(25);assert any(f.get('type')=='result' for f in warm),'native warmup result missing'
     offset=len(frames);send(command);observed=drain(25)
     result={'command':command,'native_version':subprocess.check_output([a.claude,'--version'],env=env,text=True).strip(),'isReplay':any(f.get('type')=='user' and f.get('isReplay') for f in observed),'end_frames':[f for f in observed if f.get('type')=='result'],'compact_boundaries':[f for f in observed if 'compact' in str(f.get('subtype','')).lower()],'types':[(f.get('type'),f.get('subtype')) for f in observed],'provider':'loopback synthetic response; actual CLI native protocol only','command_frame_offset':offset}
     results.append(result);print(json.dumps(result,ensure_ascii=False),flush=True)
    except Exception as exc:
     results.append({'command':command,'probe_error':str(exc),'returncode':proc.poll()});print(json.dumps(results[-1]),flush=True)
    finally:
     try:os.killpg(proc.pid,signal.SIGTERM);proc.wait(timeout=5)
     except ProcessLookupError:pass
     except subprocess.TimeoutExpired:os.killpg(proc.pid,signal.SIGKILL);proc.wait(timeout=3)
     reader.join(2)
   (d/'stdin.jsonl').write_text(''.join(json.dumps(x,ensure_ascii=False)+'\n' for x in inputs));(d/'stdout.jsonl').write_text(''.join(json.dumps(x,ensure_ascii=False)+'\n' for x in frames))
finally:
 server.shutdown();server.server_close()
 after=real_ipc_state();assert before==after,'real IPC inode/mtime changed'
 (out/'SAFETY.json').write_text(json.dumps({'before':before,'after':after,'equal':before==after,'environment':'allowlist then smoke mechanical guard, temporaryHOME/IPC/DB/listen/cwd, no inherited auth/provider env; fake loopback key only','source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip()},indent=2)+'\n')
 (out/'PROVIDER-METADATA.json').write_text(json.dumps(requests,indent=2)+'\n');(out/'RESULTS.json').write_text(json.dumps(results,ensure_ascii=False,indent=2)+'\n')

if any(row.get('probe_error') for row in results):
 sys.exit(1)
