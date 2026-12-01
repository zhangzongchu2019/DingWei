"""Loopback-only synthetic provider for real CLI protocol probes."""
import json
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler
requests=[]
INPUT_TOKENS=20
class Provider(BaseHTTPRequestHandler):
 protocol_version='HTTP/1.1'
 def log_message(self,*args):pass
 def do_GET(self):self.answer({'data':[],'is_allowed':True,'isAllowed':True,'supported':True})
 def answer(self,obj):
  raw=json.dumps(obj).encode();self.send_response(200);self.send_header('Content-Type','application/json');self.send_header('Content-Length',str(len(raw)));self.send_header('Connection','close');self.end_headers();self.wfile.write(raw)
 def do_POST(self):
  data=json.loads(self.rfile.read(int(self.headers.get('Content-Length',0))) or '{}')
  requests.append({'utc':datetime.now(timezone.utc).isoformat(),'path':self.path.split('?')[0],'stream':data.get('stream',False),'messages':len(data.get('messages',[]))})
  if 'count_tokens' in self.path:return self.answer({'input_tokens':42})
  if '/messages' not in self.path:return self.answer({'ok':True})
  model=data.get('model','fixture-model');n=len(requests)
  msg={'id':'msg_loopback_'+str(n),'type':'message','role':'assistant','model':model,'content':[{'type':'text','text':'LOCAL_STUB_OK'}],'stop_reason':'end_turn','stop_sequence':None,'usage':{'input_tokens':INPUT_TOKENS,'output_tokens':4,'cache_creation_input_tokens':0,'cache_read_input_tokens':0}}
  if not data.get('stream'):return self.answer(msg)
  first=dict(msg,content=[],stop_reason=None,usage=dict(msg['usage'],output_tokens=0))
  events=[{'type':'message_start','message':first},{'type':'content_block_start','index':0,'content_block':{'type':'text','text':''}},{'type':'content_block_delta','index':0,'delta':{'type':'text_delta','text':'LOCAL_STUB_OK'}},{'type':'content_block_stop','index':0},{'type':'message_delta','delta':{'stop_reason':'end_turn','stop_sequence':None},'usage':{'output_tokens':4}},{'type':'message_stop'}]
  wire=''.join('event: '+x['type']+'\ndata: '+json.dumps(x)+'\n\n' for x in events).encode()
  self.send_response(200);self.send_header('Content-Type','text/event-stream');self.send_header('Content-Length',str(len(wire)));self.send_header('Connection','close');self.end_headers();self.wfile.write(wire)
