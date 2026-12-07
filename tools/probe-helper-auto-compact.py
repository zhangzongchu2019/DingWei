#!/usr/bin/env python3
"""Real native CLI auto-compaction; synthetic loopback provider; no slash commands."""
import argparse,json,os,queue,signal,subprocess,sys,tempfile,threading,time
from datetime import datetime,timezone
from pathlib import Path
from http.server import ThreadingHTTPServer
import helper_control_probe_provider as provider
ROOT=Path(__file__).resolve().parents[1]
sys.path[:0]=[str(ROOT/'tools/sessionhelper'),str(ROOT/'tools/sessionhelper/tests')]
from _smoke_isolation import isolated_helper_env,spawn_helper,real_ipc_state
p=argparse.ArgumentParser();p.add_argument('--out',required=True);p.add_argument('--pct',default='1');p.add_argument('--input-tokens',type=int,default=6000);p.add_argument('--rounds',type=int,default=8);p.add_argument('--model',default='claude-sonnet-4-6');a=p.parse_args()
out=Path(a.out).resolve();out.mkdir(parents=True,exist_ok=True);provider.INPUT_TOKENS=a.input_tokens
server=ThreadingHTTPServer(('127.0.0.1',0),provider.Provider);threading.Thread(target=server.serve_forever,daemon=True).start()
frames=[];inputs=[];before=real_ipc_state();failure=None;version='';summary={}
try:
 with tempfile.TemporaryDirectory(prefix='reader-auto-') as tmp:
  tmp=Path(tmp);work=tmp/'work';work.mkdir()
  old=dict(os.environ);os.environ.clear();os.environ.update(PATH='/usr/local/bin:/usr/bin:/bin',LANG='C.UTF-8',TERM='dumb',TZ='UTC')
  try:env=isolated_helper_env(tmp,'auto',{})
  finally:os.environ.clear();os.environ.update(old)
  env.update(DINGWEI_MCP_IPC_SOCK=env['SH_MCP_IPC_SOCK'],WP_DB_PATH=str(tmp/'hub.db'),WP_ADDR='127.0.0.1:0',WP_INTERNAL_ADDR='127.0.0.1:0',CLAUDE_CONFIG_DIR=str(tmp/'claude'),XDG_CONFIG_HOME=str(tmp/'xdg'),ANTHROPIC_API_KEY='synthetic-loopback-only',ANTHROPIC_BASE_URL='http://127.0.0.1:'+str(server.server_port),CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC='1',DISABLE_AUTOUPDATER='1',DISABLE_TELEMETRY='1',IS_SANDBOX='1',BROWSER='/bin/false',CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=a.pct)
  version=subprocess.check_output(['/usr/local/bin/claude','--version'],env=env,text=True).strip()
  cmd=['/usr/local/bin/claude','-p','--input-format','stream-json','--output-format','stream-json','--replay-user-messages','--include-partial-messages','--verbose','--dangerously-skip-permissions','--model',a.model,'--tools','']
  q=queue.Queue()
  with (out/'stderr.log').open('w') as err:
   proc=spawn_helper(cmd,tmp,env,cwd=work,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=err,text=True,bufsize=1,start_new_session=True)
   def reader():
    for line in proc.stdout:
     row={'utc':datetime.now(timezone.utc).isoformat(),'raw':line.rstrip('\n')};frames.append(row);q.put(row)
    q.put(None)
   worker=threading.Thread(target=reader,daemon=True);worker.start()
   try:
    for index in range(a.rounds):
     text='AUTO_COMPACT_ORDINARY_TEXT_'+str(index)+'\n'+(('synthetic context round '+str(index)+' ') * 2000)
     assert not text.strip().startswith('/')
     frame={'type':'user','message':{'role':'user','content':[{'type':'text','text':text}]}}
     raw=json.dumps(frame);inputs.append({'utc':datetime.now(timezone.utc).isoformat(),'raw':raw});proc.stdin.write(raw+'\n');proc.stdin.flush()
     end=time.monotonic()+30;result=False
     while time.monotonic()<end:
      try:row=q.get(timeout=.2)
      except queue.Empty:continue
      if row is None:break
      try:f=json.loads(row['raw'])
      except ValueError:continue
      if f.get('type')=='result':result=True;break
     if not result:raise RuntimeError('native result absent for ordinary round '+str(index))
     parsed=[json.loads(x['raw']) for x in frames]
     auto=[i for i,f in enumerate(parsed) if f.get('type')=='system' and f.get('subtype')=='compact_boundary' and (f.get('compact_metadata') or {}).get('trigger')=='auto']
     if auto and any(f.get('type')=='user' and not f.get('isReplay') and isinstance((f.get('message') or {}).get('content'),str) for f in parsed[auto[0]:]):break
   except Exception as exc:failure=type(exc).__name__+': '+str(exc)
   finally:
    try:os.killpg(proc.pid,signal.SIGTERM);proc.wait(timeout=5)
    except ProcessLookupError:pass
    except subprocess.TimeoutExpired:os.killpg(proc.pid,signal.SIGKILL);proc.wait()
    worker.join(2)
except Exception as exc:failure=type(exc).__name__+': '+str(exc)
finally:
 server.shutdown();server.server_close();after=real_ipc_state();assert before==after
 parsed=[]
 for r in frames:
  try:parsed.append(json.loads(r['raw']))
  except ValueError:pass
 auto=[i for i,f in enumerate(parsed) if f.get('type')=='system' and f.get('subtype')=='compact_boundary' and (f.get('compact_metadata') or {}).get('trigger')=='auto']
 strings=[{'frame_index':i,'isReplay':bool(f.get('isReplay')),'content_type':'str','role':f.get('type')} for i,f in enumerate(parsed) if f.get('type') in ('user','assistant') and isinstance(f.get('message'),dict) and isinstance(f['message'].get('content'),str)]
 risky=[x for x in strings if x['role']=='user' and not x['isReplay'] and auto and x['frame_index']>auto[0]]
 summary={'source':subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),'cli':version,'threshold_pct':a.pct,'synthetic_input_tokens':a.input_tokens,'ordinary_inputs_only':True,'rounds':len(inputs),'auto_boundaries':[parsed[i] for i in auto],'string_frames':strings,'auto_nonreplay_user_string':bool(risky),'probe_failure':failure,'scope':'actual Claude CLI native auto-compaction; synthetic loopback response/token accounting; no live helper or production inference','safety':{'before':before,'after':after,'same':before==after}}
 (out/'stdin.jsonl').write_text(''.join(json.dumps(x,ensure_ascii=False)+'\n' for x in inputs));(out/'stdout.jsonl').write_text(''.join(json.dumps(x,ensure_ascii=False)+'\n' for x in frames));(out/'RESULTS.json').write_text(json.dumps(summary,ensure_ascii=False,indent=2)+'\n');(out/'PROVIDER-METADATA.json').write_text(json.dumps(provider.requests,indent=2)+'\n');print(json.dumps(summary,ensure_ascii=False),flush=True)
if failure:sys.exit(1)
if not auto:sys.exit(2)
