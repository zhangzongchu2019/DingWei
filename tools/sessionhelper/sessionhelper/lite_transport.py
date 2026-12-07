"""Fixed same-issuer HTTP foundation. Persistent delivery semantics belong to L04."""
from __future__ import annotations
import json
import urllib.request
import urllib.error
import urllib.parse
import time
from .default_rules import canonical, strict_json, RulesError
from .lite_config import LiteError, SCOPES, decode_object


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        raise LiteError('redirect_denied')


class HTTPClient:
    def __init__(self, config):
        self.config = config
        self.opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())

    def request(self, path, method='GET', data=None, *, form=False, bearer=None):
        allowed = {'/.well-known/oauth-protected-resource/mcp':'GET',
                   '/.well-known/oauth-authorization-server':'GET',
                   '/oauth/register':'POST', '/oauth/token':'POST',
                   **{'/api/external/'+name:'POST' for name in SCOPES}}
        if allowed.get(path) != method:
            raise LiteError('endpoint_denied')
        if bearer is not None and not path.startswith('/api/external/'):
            raise LiteError('credential_endpoint_denied')
        headers = {'Accept':'application/json', 'User-Agent':'DingWei-lite/1'}
        body = None
        if data is not None:
            body = urllib.parse.urlencode(data).encode('ascii') if form else canonical(data)
            headers['Content-Type'] = 'application/x-www-form-urlencoded' if form else 'application/json'
        if bearer is not None:
            headers['Authorization'] = 'Bearer ' + bearer
        limit = 8*1024*1024 if path.startswith('/api/external/') else 65536
        deadline = time.monotonic() + (30 if path.startswith('/api/external/') else 10)
        try:
            request = urllib.request.Request(self.config.issuer + path, data=body, method=method, headers=headers)
            with self.opener.open(request, timeout=30 if path.startswith('/api/external/') else 10) as response:
                if response.status not in (200,201):
                    raise LiteError('http_response_invalid')
                chunks, count = [], 0
                while True:
                    chunk = response.read1(min(65536, limit-count+1))
                    if time.monotonic() >= deadline:
                        raise LiteError('http_deadline')
                    count += len(chunk)
                    if count > limit:
                        raise LiteError('http_response_too_large')
                    if not chunk:
                        break
                    chunks.append(chunk)
                raw = b''.join(chunks)
            return decode_object(raw,limit) if path.startswith('/api/external/') else strict_json(raw, limit=limit)
        except urllib.error.HTTPError as error:
            if error.code in (401,403):
                raise LiteError('authorization_rejected') from None
            if error.code == 429:
                raise LiteError('rate_limited') from None
            raise LiteError('http_rejected') from None
        except (OSError, urllib.error.URLError, RulesError):
            raise LiteError('http_unavailable_or_invalid') from None


class ExternalTransport:
    def __init__(self, owner):
        owner.require_owner()
        self.owner = owner
        self.http = HTTPClient(owner.config)

    def call(self, name, arguments):
        self.owner.require_owner()
        if name not in SCOPES or not isinstance(arguments,dict):
            raise LiteError('operation_not_allowed')
        value = self.http.request('/api/external/'+name, 'POST', arguments, bearer=self.owner.bearer())
        return self.owner.safe_result(value)
