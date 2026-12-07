"""Native public OAuth code/S256. Browser handles code, never the seat bearer."""
from __future__ import annotations
import base64
import hashlib
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import secrets
import re
import threading
import time
from urllib.parse import urlencode, urlsplit, parse_qs

from .lite_config import LiteError, SCOPES, SCOPE_TEXT
from .lite_transport import HTTPClient


class OAuthFlow:
    def __init__(self, owner, timeout=180):
        owner.require_owner()
        if not 0 < timeout <= 300:
            raise LiteError('oauth_timeout_invalid')
        self.owner, self.config = owner, owner.config
        self.http = HTTPClient(self.config)
        self.timeout = timeout
        self._server = self._thread = None
        self._event = threading.Event()
        self._mutex = threading.Lock()
        self._consumed = False
        self._code = self._verifier = self._state = None
        self._failure = None
        self.authorization_url = None

    def __repr__(self):
        return '<LiteOAuthFlow>'

    def begin(self):
        self.owner.require_owner()
        if self._server is not None:
            raise LiteError('oauth_already_started')
        resource = self.http.request('/.well-known/oauth-protected-resource/mcp')
        if (resource.get('resource') != self.config.resource
                or resource.get('authorization_servers') != [self.config.issuer]
                or resource.get('scopes_supported') != list(SCOPES)):
            raise LiteError('resource_metadata_invalid')
        metadata = self.http.request('/.well-known/oauth-authorization-server')
        expected = dict(issuer=self.config.issuer, authorization_endpoint=self.config.issuer+'/oauth/authorize',
                        token_endpoint=self.config.issuer+'/oauth/token', registration_endpoint=self.config.issuer+'/oauth/register')
        if (any(metadata.get(k) != v for k,v in expected.items())
                or metadata.get('code_challenge_methods_supported') != ['S256']
                or metadata.get('token_endpoint_auth_methods_supported') != ['none']
                or metadata.get('grant_types_supported') != ['authorization_code']
                or metadata.get('scopes_supported') != list(SCOPES)
                or metadata.get('authorization_response_iss_parameter_supported') is not True):
            raise LiteError('authorization_metadata_invalid')
        self._verifier = secrets.token_urlsafe(32)
        self._state = secrets.token_urlsafe(32)
        path_nonce = secrets.token_urlsafe(24)
        self.callback_path = '/oauth/callback/' + path_nonce
        flow = self

        class Callback(BaseHTTPRequestHandler):
            def setup(self):
                super().setup()
                self.connection.settimeout(3)

            def log_message(self, *args):
                pass

            def do_GET(self):
                status = flow._callback(self.path, self.headers.get_all('Host', []))
                self.send_response(status)
                self.send_header('Content-Type','text/plain; charset=utf-8')
                self.send_header('Cache-Control','no-store')
                self.send_header('Content-Security-Policy',"default-src 'none'; frame-ancestors 'none'")
                self.send_header('Referrer-Policy','no-referrer')
                self.end_headers()
                self.wfile.write(('授权回调已收到，请返回终端。' if status == 200 else '授权回调未接受。').encode())

            def do_POST(self):
                self.send_error(405)

        self._server = ThreadingHTTPServer(('127.0.0.1',0), Callback)
        self._server.daemon_threads = True
        port = self._server.server_address[1]
        self.callback_host = '127.0.0.1:' + str(port)
        self.redirect_uri = 'http://' + self.callback_host + self.callback_path
        self._deadline = time.monotonic() + self.timeout
        self._thread = threading.Thread(target=self._server.serve_forever, kwargs={'poll_interval':0.05}, daemon=True)
        self._thread.start()
        client = self.http.request('/oauth/register','POST',
            dict(client_name='DingWei lite', redirect_uris=[self.redirect_uri],
                 token_endpoint_auth_method='none',grant_types=['authorization_code'],
                 response_types=['code'],scope=SCOPE_TEXT))
        if (not isinstance(client.get('client_id'),str) or not re.fullmatch(r'dw-dcr-[A-Za-z0-9_-]{1,128}',client['client_id'])
                or client.get('redirect_uris') != [self.redirect_uri]
                or client.get('token_endpoint_auth_method') != 'none'
                or client.get('grant_types') != ['authorization_code'] or client.get('response_types') != ['code']
                or client.get('scope') != SCOPE_TEXT
                or any(k in client for k in ('client_secret','registration_access_token','refresh_token'))):
            raise LiteError('registration_invalid')
        self.client_id = client['client_id']
        challenge = base64.urlsafe_b64encode(hashlib.sha256(self._verifier.encode()).digest()).rstrip(b'=').decode()
        query = dict(response_type='code',client_id=self.client_id,redirect_uri=self.redirect_uri,
                     resource=self.config.resource,scope=SCOPE_TEXT,state=self._state,
                     code_challenge=challenge,code_challenge_method='S256')
        self.authorization_url = self.config.issuer + '/oauth/authorize?' + urlencode(query)
        return self.authorization_url

    def _callback(self, target, hosts):
        with self._mutex:
            if self._consumed or self._failure is not None:
                return 409
            if time.monotonic() >= self._deadline:
                self._failure = 'oauth_timeout'
                self._event.set()
                return 410
            if len(target) > 8192 or hosts != [self.callback_host]:
                return 400
            try:
                parsed = urlsplit(target)
            except ValueError:
                return 400
            if parsed.scheme or parsed.netloc or parsed.fragment or parsed.path != self.callback_path:
                return 400
            try:
                query = parse_qs(parsed.query, keep_blank_values=True, strict_parsing=True, max_num_fields=8)
            except ValueError:
                return 400
            if any(len(v) != 1 for v in query.values()):
                return 400
            state = query.get('state',[''])[0]
            if not state.isascii() or not secrets.compare_digest(state, self._state):
                return 400
            if query.get('iss') != [self.config.issuer]:
                return 400
            if set(query) == {'error','state','iss'}:
                self._failure = 'oauth_cancelled'
                self._event.set()
                return 200
            code = query.get('code',[''])[0]
            if set(query) != {'code','state','iss'} or not re.fullmatch(r'[A-Za-z0-9_-]{1,128}',code):
                return 400
            self._consumed = True
            self._code = code
            self._event.set()
            return 200

    def finish(self):
        self.owner.require_owner()
        if self._server is None:
            raise LiteError('oauth_not_started')
        if not self._event.wait(max(0,self._deadline-time.monotonic())):
            raise LiteError('oauth_timeout')
        if self._failure:
            raise LiteError(self._failure)
        if time.monotonic() >= self._deadline or not self._code:
            raise LiteError('oauth_timeout')
        # Only the owner process calls this endpoint. Callback responses never contain this result.
        code, self._code = self._code, None
        response = self.http.request('/oauth/token','POST',
            dict(grant_type='authorization_code',client_id=self.client_id,redirect_uri=self.redirect_uri,
                 resource=self.config.resource,code=code,code_verifier=self._verifier),form=True)
        if time.monotonic() >= self._deadline:
            raise LiteError('oauth_timeout')
        self.owner.save(response)
        return self.owner.public_status()

    def cancel(self):
        with self._mutex:
            self._failure = 'oauth_cancelled'
            self._event.set()

    def close(self):
        self.cancel()
        if self._server is not None:
            self._server.shutdown()
            self._server.server_close()
            self._thread.join(timeout=3)
            self._server = None
        self._verifier = self._code = self._state = None

    def __enter__(self):
        return self

    def __exit__(self, *args):
        self.close()
