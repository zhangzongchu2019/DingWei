"""Local fake public identity provider. Synthetic test values only; no production account."""
import base64
import hashlib
import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
import sys
import threading
from urllib.parse import parse_qs, urlencode, urlsplit

ROOT=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT))
from sessionhelper.lite_config import LiteConfig, SCOPES, SCOPE_TEXT

FAKE_BEARER='synthetic-test-only-lite-bearer-not-a-real-credential'

class Provider:
    def __init__(self):
        self.registrations=[];self.exchanges=[];self.calls=[];self.codes={};self.metadata_change={};self.reflect=False
        provider=self
        class Handler(BaseHTTPRequestHandler):
            def log_message(self,*args):pass
            def respond(self,value,status=200):
                raw=json.dumps(value).encode();self.send_response(status)
                self.send_header('Content-Type','application/json');self.send_header('Content-Length',str(len(raw)));self.end_headers();self.wfile.write(raw)
            def do_GET(self):
                if self.path=='/.well-known/oauth-protected-resource/mcp':
                    return self.respond(dict(resource=provider.origin+'/mcp',authorization_servers=[provider.origin],scopes_supported=list(SCOPES),bearer_methods_supported=['header']))
                if self.path=='/.well-known/oauth-authorization-server':
                    value=dict(issuer=provider.origin,authorization_endpoint=provider.origin+'/oauth/authorize',token_endpoint=provider.origin+'/oauth/token',registration_endpoint=provider.origin+'/oauth/register',code_challenge_methods_supported=['S256'],token_endpoint_auth_methods_supported=['none'],grant_types_supported=['authorization_code'],scopes_supported=list(SCOPES),authorization_response_iss_parameter_supported=True)
                    value.update(provider.metadata_change);return self.respond(value)
                if self.path.startswith('/oauth/authorize?'):
                    query=parse_qs(urlsplit(self.path).query)
                    # Browser fixture consent page is deliberately separate from production code.
                    import html
                    location=provider.callback(provider.origin+self.path)
                    raw=('<!doctype html><title>Local fake consent</title><a id="approve" href="'+html.escape(location,quote=True)+'">Approve local test</a>').encode()
                    self.send_response(200);self.send_header('Content-Type','text/html');self.send_header('Content-Length',str(len(raw)));self.end_headers();self.wfile.write(raw);return
                self.respond({},404)
            def do_POST(self):
                raw=self.rfile.read(int(self.headers.get('Content-Length','0')))
                if self.path=='/oauth/register':
                    value=json.loads(raw);provider.registrations.append(value)
                    return self.respond(dict(value,client_id='dw-dcr-local-test'),201)
                if self.path=='/oauth/token':
                    value={k:v[0]for k,v in parse_qs(raw.decode()).items()};provider.exchanges.append(value)
                    original=provider.codes.pop(value.get('code'),None)
                    challenge=base64.urlsafe_b64encode(hashlib.sha256(value.get('code_verifier','').encode()).digest()).rstrip(b'=').decode()
                    valid=(original and value.get('grant_type')=='authorization_code' and original['code_challenge']==challenge and original['code_challenge_method']=='S256' and original['scope']==SCOPE_TEXT and all(value.get(k)==original[k]for k in ('client_id','redirect_uri','resource')))
                    if not valid:return self.respond({'error':'invalid_grant'},400)
                    return self.respond(dict(access_token=FAKE_BEARER,token_type='Bearer',expires_in=1296000,scope=SCOPE_TEXT))
                if self.path.startswith('/api/external/'):
                    provider.calls.append((self.path,self.headers.get('Authorization'),json.loads(raw)))
                    if self.headers.get('Authorization')!='Bearer '+FAKE_BEARER:return self.respond({},401)
                    return self.respond({'echo':FAKE_BEARER}if provider.reflect else {'ok':True,'fixture':True})
                self.respond({},404)
        self.server=ThreadingHTTPServer(('127.0.0.1',0),Handler);self.server.daemon_threads=True
        self.origin='http://127.0.0.1:'+str(self.server.server_port)
        self.thread=threading.Thread(target=self.server.serve_forever,kwargs={'poll_interval':0.02},daemon=True);self.thread.start()
    def config(self,home):return LiteConfig(self.origin,home,True)
    def callback(self,url,**overrides):
        query={k:v[0]for k,v in parse_qs(urlsplit(url).query).items()}
        code='synthetic_code_'+str(len(self.codes)+1);self.codes[code]=query
        values=dict(code=code,state=query['state'],iss=self.origin);values.update(overrides)
        return query['redirect_uri']+'?'+urlencode(values)
    def close(self):self.server.shutdown();self.server.server_close();self.thread.join(3)
    def __enter__(self):return self
    def __exit__(self,*args):self.close()
