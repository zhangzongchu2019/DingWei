"""Actual CLI assembly against a loopback mock; never records prompts or headers."""
import argparse,hashlib,http.server,json,os,queue,subprocess,tempfile,threading,time,types
from pathlib import Path
from sessionhelper.default_rules_native import NativeRulesGuard,claude_argv

MARKERS={'platform':'DRD_SYNTHETIC_PLATFORM_972','private_global':'DRD_SYNTHETIC_PRIVATE_GLOBAL_972','private_project':'DRD_SYNTHETIC_PRIVATE_PROJECT_972','private_developer':'DRD_SYNTHETIC_PRIVATE_DEVELOPER_972','private_append':'DRD_SYNTHETIC_PRIVATE_APPEND_972','provider_context':'DRD_SYNTHETIC_PROVIDER_CONTEXT_972'}
def sha(raw):return hashlib.sha256(raw).hexdigest()
class Recorder:
 def __init__(self):self.phase='baseline';self.records={};self.event=threading.Event()
 def capture(self,body):
  value=json.loads(body);text=json.dumps(value,ensure_ascii=False)
  system=value.get('instructions',value.get('system',[]))
  chunks=[system] if isinstance(system,str) else [x.get('text','') for x in system if isinstance(x,dict)]
  if 'instructions' not in value and 'system' not in value:
   for item in value.get('input',[]):
    if not isinstance(item,dict) or item.get('role') not in ('system','developer'):continue
    content=item.get('content',[])
    if isinstance(content,str):chunks.append(content)
    elif isinstance(content,list):chunks.extend(x.get('text','') for x in content if isinstance(x,dict) and isinstance(x.get('text',''),str))
  builtin=[sha(x.encode()) for x in chunks if x and not any(v in x for v in MARKERS.values())]
  self.records[self.phase]={'markers':{k:v in text for k,v in MARKERS.items()},'builtin_hashes':builtin,'body_bytes':len(body),'phase':self.phase,'instruction_kind':type(system).__name__,'instruction_chunks':[{'bytes':len(x.encode()),'markers':[k for k,v in MARKERS.items() if v in x]} for x in chunks],'request_keys':sorted(value)}
  self.event.set()
rec=Recorder()
class Handler(http.server.BaseHTTPRequestHandler):
 def log_message(self,*args):pass
 def do_POST(self):
  size=int(self.headers.get('content-length','0'))
  if size>2_000_000:self.send_error(413);return
  body=self.rfile.read(size)
  try:rec.capture(body)
  except Exception:self.send_error(400);return
  result=json.dumps({'error':{'message':'synthetic local provider refusal','type':'invalid_request_error','code':'synthetic_refusal'}}).encode()
  self.send_response(400);self.send_header('content-type','application/json');self.send_header('content-length',str(len(result)));self.end_headers();self.wfile.write(result)
 def do_GET(self):self.send_error(404)

class RPC:
 def __init__(self,binary,cwd,env):
  self.proc=subprocess.Popen([binary,'app-server'],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True,cwd=cwd,env=env)
  self.responses={};self.events=queue.Queue();self.counter=0;self.cv=threading.Condition()
  threading.Thread(target=self.read,daemon=True).start()
 def read(self):
  for line in self.proc.stdout:
   try:v=json.loads(line)
   except ValueError:continue
   with self.cv:
    if 'id' in v and ('result' in v or 'error' in v):self.responses[v['id']]=v
    self.cv.notify_all()
 def request(self,method,params):
  self.counter+=1;i=self.counter;self.proc.stdin.write(json.dumps({'id':i,'method':method,'params':params})+'\n');self.proc.stdin.flush()
  deadline=time.monotonic()+25
  with self.cv:
   while i not in self.responses:
    left=deadline-time.monotonic()
    if left<=0 or self.proc.poll() is not None:raise AssertionError('native RPC response unavailable: '+method)
    self.cv.wait(min(left,.2))
   result=self.responses.pop(i)
  if 'error' in result:raise AssertionError('native RPC rejected method: '+method+' code='+str(result['error'].get('code')))
  return result.get('result',{})
 def close(self):
  self.proc.terminate()
  try:self.proc.wait(5)
  except subprocess.TimeoutExpired:self.proc.kill();self.proc.wait(5)

class Client:
 def __init__(self):
  self.pin={'synthetic':'fixed'};self.path='synthetic';self.calls=[]
  self.cache=types.SimpleNamespace(verify_pin=lambda *_:MARKERS['platform'])
 def acquire_sync(self):self.calls.append('verified');return MARKERS['platform']
 def configured(self):self.calls.append('configured')

p=argparse.ArgumentParser();p.add_argument('engine',choices=['codex','claude']);args=p.parse_args()
server=http.server.ThreadingHTTPServer(('127.0.0.1',0),Handler);threading.Thread(target=server.serve_forever,daemon=True).start();port=server.server_port
with tempfile.TemporaryDirectory(prefix='native-rules-fixture-',dir=os.environ['TMPDIR']) as tmp:
 root=Path(tmp);home=root/'home';home.mkdir();work=root/'project';work.mkdir();env=dict(os.environ);env.update(HOME=str(home),CLAUDE_CONFIG_DIR=str(home/'.claude'),CODEX_HOME=str(home/'.codex'))
 files=[]
 if args.engine=='codex':
  binary='/home/dev/.local/bin/codex';config=home/'.codex';config.mkdir()
  (config/'config.toml').write_text('model = "synthetic-model"\nmodel_provider = "synthetic"\ndeveloper_instructions = "'+MARKERS['private_developer']+'"\n[model_providers.synthetic]\nname = "Synthetic loopback only"\nbase_url = "http://127.0.0.1:'+str(port)+'/v1"\nwire_api = "responses"\nrequires_openai_auth = false\nrequest_max_retries = 0\nstream_max_retries = 0\n[projects.'+json.dumps(str(work))+']\ntrust_level = "trusted"\n')
  for file,marker in [(config/'AGENTS.md','private_global'),(work/'AGENTS.md','private_project')]:file.write_text(MARKERS[marker]+'\n');files.append(file)
  before={str(f):sha(f.read_bytes()) for f in files}
  version=subprocess.check_output([binary,'--version'],env=env,cwd=work,stderr=subprocess.DEVNULL,text=True).strip();assert version=='codex-cli 0.172.0', 'unexpected native binary version'
  rpc=RPC(binary,str(work),env)
  try:
   rpc.request('initialize',{'clientInfo':{'name':'synthetic-default-rules-proof','version':'1'},'capabilities':{'experimentalApi':True}})
   rpc.proc.stdin.write('{"method":"initialized"}\n');rpc.proc.stdin.flush()
   cfg=rpc.request('config/read',{'cwd':str(work),'includeLayers':True})
   assert cfg.get('config',{}).get('developer_instructions')==MARKERS['private_developer'],'effective private developer config must remain'
   for phase in ['baseline','candidate']:
    rec.phase=phase;rec.event.clear()
    params={'cwd':str(work),'model':'synthetic-model','modelProvider':'synthetic','approvalPolicy':'never','sandbox':'read-only','ephemeral':True}
    if phase=='candidate':
     from sessionhelper import codexDriver
     codexDriver._CODEX_BIN=binary
     client=Client();guard=NativeRulesGuard(client,types.SimpleNamespace())
     driver=types.SimpleNamespace(_required_bound_thread_id='',_thread_id='',lane_id='',_endpoint_mode='stdio',_workdir=str(work),_request=rpc.request)
     guard.attach(driver,'codex');guard_cfg=driver.before_native_start;guard_cfg()
     params['developerInstructions']=MARKERS['provider_context'];driver.default_rules_context(params)
    created=rpc.request('thread/start',params);thread=created.get('thread',{}).get('id');assert thread,'native thread must be created'
    if phase=='candidate':driver._thread_id=thread;driver.default_rules_context_confirmed()
    rpc.request('turn/start',{'threadId':thread,'input':[{'type':'text','text':'EXPLICIT_SYNTHETIC_ASSEMBLY_TEST_ONLY'}]})
    assert rec.event.wait(20),'synthetic native provider request must reach loopback mock'
    time.sleep(.3)
   assert client.calls==['verified','configured'],'native barrier and context confirmation must execute once'
  finally:rpc.close()
 else:
  binary='/usr/local/bin/claude';config=home/'.claude';config.mkdir()
  for file,marker in [(config/'CLAUDE.md','private_global'),(work/'CLAUDE.md','private_project')]:file.write_text(MARKERS[marker]+'\n');files.append(file)
  before={str(f):sha(f.read_bytes()) for f in files}
  env.update(ANTHROPIC_BASE_URL='http://127.0.0.1:'+str(port),ANTHROPIC_API_KEY='synthetic-not-a-real-credential',CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC='1',DISABLE_AUTOUPDATER='1')
  version=subprocess.check_output([binary,'--version'],env=env,cwd=work,stderr=subprocess.DEVNULL,text=True).strip();assert version=='2.1.215 (Claude Code)','unexpected native binary version'
  for phase in ['baseline','candidate']:
   rec.phase=phase;rec.event.clear();cmd=[binary,'-p','EXPLICIT_SYNTHETIC_ASSEMBLY_TEST_ONLY','--model','synthetic-model','--output-format','json','--max-turns','1','--tools','','--append-system-prompt',MARKERS['private_append']]
   if phase=='candidate':cmd=claude_argv(cmd,MARKERS['platform'])
   result=subprocess.run(cmd,cwd=work,env=env,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,timeout=45)
   assert result.returncode!=0,'mock provider must refuse actual inference'
   assert rec.event.wait(1),'synthetic native provider request must reach loopback mock'
 after={str(f):sha(f.read_bytes()) for f in files};assert before==after,'private instruction files must remain byte-identical'
 baseline=rec.records.get('baseline',{});candidate=rec.records.get('candidate',{})
 required=['platform','private_global','private_project']+(['private_developer','provider_context'] if args.engine=='codex' else ['private_append'])
 for key in required:assert candidate.get('markers',{}).get(key),'native candidate omitted marker category: '+key
 print(json.dumps({'native_structural_readings':rec.records},sort_keys=True),flush=True)
 assert baseline.get('builtin_hashes'),'native baseline must contain built-in system instructions'
 assert baseline['builtin_hashes']==candidate.get('builtin_hashes'),'native default additions must preserve built-in system instruction bytes'
 print(json.dumps({'engine':args.engine,'version':version,'checks':rec.records,'private_files_unchanged':True,'builtin_unchanged':True,'real_model_inference':False,'provider':'synthetic_loopback_only','explicit_synthetic_turns':2},sort_keys=True))
server.shutdown();server.server_close()
