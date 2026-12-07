"""独立公共 OAuth PKCE；不读取其它客户端凭据。"""
import base64
import ctypes
import getpass
import hashlib
from http.server import BaseHTTPRequestHandler, HTTPServer
import json
import os
from pathlib import Path
import secrets
import subprocess
import sys
import time
import urllib.parse
import webbrowser
from secure import LOOPBACK_V4, Refused, Transport, atomic, read_bytes, write_json

SCOPES = 'list_online send_message wait_for_messages ack'
SERVICE = 'dingwei-mcp-recv'


def mac_keychain(account, token=None):
    """Security.framework 避免 security -w 把密码放到 argv。"""
    cf = ctypes.CDLL('/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation')
    sec = ctypes.CDLL('/System/Library/Frameworks/Security.framework/Security')
    ptr = ctypes.c_void_p
    cf.CFStringCreateWithCString.argtypes = [ptr, ctypes.c_char_p, ctypes.c_uint32]
    cf.CFStringCreateWithCString.restype = ptr
    cf.CFDataCreate.argtypes = [ptr, ptr, ctypes.c_long]
    cf.CFDataCreate.restype = ptr
    cf.CFDictionaryCreateMutable.argtypes = [ptr, ctypes.c_long, ptr, ptr]
    cf.CFDictionaryCreateMutable.restype = ptr
    cf.CFDictionarySetValue.argtypes = [ptr, ptr, ptr]
    cf.CFDataGetLength.argtypes = [ptr]
    cf.CFDataGetLength.restype = ctypes.c_long
    cf.CFDataGetBytePtr.argtypes = [ptr]
    cf.CFDataGetBytePtr.restype = ptr
    cf.CFRelease.argtypes = [ptr]
    allocated = []
    def symbol(name):
        return ptr.in_dll(sec, name).value
    def string(s):
        v = cf.CFStringCreateWithCString(None, s.encode(), 0x08000100)
        allocated.append(v)
        return v
    def dictionary(values):
        d = cf.CFDictionaryCreateMutable(None, 0, None, None)
        allocated.append(d)
        for k, v in values.items():
            cf.CFDictionarySetValue(d, symbol(k), v)
        return d
    try:
        query = dictionary({'kSecClass': symbol('kSecClassGenericPassword'),
                            'kSecAttrService': string(SERVICE), 'kSecAttrAccount': string(account)})
        sec.SecItemUpdate.argtypes = [ptr, ptr]
        sec.SecItemAdd.argtypes = [ptr, ptr]
        sec.SecItemCopyMatching.argtypes = [ptr, ptr]
        if token is not None:
            raw = token.encode()
            data = cf.CFDataCreate(None, ctypes.cast(ctypes.c_char_p(raw), ptr), len(raw))
            allocated.append(data)
            attrs = dictionary({'kSecValueData': data})
            rc = sec.SecItemUpdate(query, attrs)
            if rc == -25300:
                cf.CFDictionarySetValue(query, symbol('kSecValueData'), data)
                rc = sec.SecItemAdd(query, None)
            if rc:
                raise Refused('keychain_unavailable')
            return None
        true = ptr.in_dll(cf, 'kCFBooleanTrue').value
        cf.CFDictionarySetValue(query, symbol('kSecReturnData'), true)
        out = ptr()
        if sec.SecItemCopyMatching(query, ctypes.byref(out)):
            raise Refused('keychain_locked_or_missing')
        allocated.append(out.value)
        return ctypes.string_at(cf.CFDataGetBytePtr(out), cf.CFDataGetLength(out)).decode()
    finally:
        for v in reversed(allocated):
            if v:
                cf.CFRelease(v)


def credential(profile, token=None):
    ref = profile['credential_ref']
    if ref['kind'] == 'file':
        if token is None:
            value = read_bytes(ref['path'], limit=16384).decode().strip()
        else:
            atomic(ref['path'], token.encode())
            return
    elif ref['kind'] == 'keychain' and sys.platform == 'darwin':
        value = mac_keychain(profile['id'], token)
        if token is not None:
            return
    elif ref['kind'] == 'secret-service' and sys.platform.startswith('linux'):
        cmd = ['secret-tool', 'lookup', 'service', SERVICE, 'account', profile['id']]
        if token is not None:
            cmd = ['secret-tool', 'store', '--label=DingWei MCP receive', 'service', SERVICE, 'account', profile['id']]
        r = subprocess.run(cmd, input=token, text=True, capture_output=True, timeout=10)
        if r.returncode:
            raise Refused('keychain_unavailable')
        if token is not None:
            return
        value = r.stdout.strip()
    else:
        raise Refused('credential_backend_unsupported')
    if not value or any(c in value for c in '\r\n'):
        raise Refused('credential_invalid')
    return value


def oauth(profile, client_id, port=49199, open_browser=True):
    transport = Transport(profile['origin'], test=profile.get('test', False))
    meta = transport.request('/.well-known/oauth-authorization-server', authenticated=False)
    if meta.get('issuer') != profile['origin'] or 'S256' not in meta.get('code_challenge_methods_supported', []):
        raise Refused('oauth_metadata')
    for field, path in [('authorization_endpoint', '/oauth/authorize'), ('token_endpoint', '/oauth/token')]:
        if meta.get(field) != profile['origin'] + path:
            raise Refused('oauth_origin')
    if not client_id.startswith('https://'):
        raise Refused('public_client_id_required')
    verifier, state = secrets.token_urlsafe(48), secrets.token_urlsafe(32)
    challenge = base64.urlsafe_b64encode(hashlib.sha256(verifier.encode()).digest()).decode().rstrip('=')
    redirect = 'http://' + LOOPBACK_V4 + ':' + str(port) + '/callback'
    result = {}
    class Callback(BaseHTTPRequestHandler):
        def log_message(self, *args):
            pass
        def do_GET(self):
            u = urllib.parse.urlsplit(self.path)
            q = urllib.parse.parse_qs(u.query, keep_blank_values=True)
            valid = (u.path == '/callback' and all(len(v) == 1 for v in q.values())
                     and secrets.compare_digest(q.get('state', [''])[0], state)
                     and q.get('iss') == [profile['origin']] and bool(q.get('code', [''])[0]))
            if valid:
                result['code'] = q['code'][0]
            self.send_response(200 if valid else 400)
            self.end_headers()
            self.wfile.write(b'Authorization received. Return to the installer.' if valid else b'Invalid callback.')
    with HTTPServer((LOOPBACK_V4, port), Callback) as server:
        server.timeout = 1
        redirect = 'http://' + LOOPBACK_V4 + ':' + str(server.server_port) + '/callback'
        url = profile['origin'] + '/oauth/authorize?' + urllib.parse.urlencode(dict(
            response_type='code', client_id=client_id, redirect_uri=redirect, resource=profile['resource'],
            scope=SCOPES, state=state, code_challenge_method='S256', code_challenge=challenge))
        # URL 只给本机浏览器，不记录 state/code 到日志。
        if not open_browser or not webbrowser.open(url):
            raise Refused('local_browser_required')
        deadline = time.monotonic() + 180
        while not result and time.monotonic() < deadline:
            server.handle_request()
    if not result:
        raise Refused('oauth_timeout')
    grant = transport.request('/oauth/token', dict(grant_type='authorization_code', code=result['code'],
        client_id=client_id, redirect_uri=redirect, resource=profile['resource'], code_verifier=verifier),
        form=True, authenticated=False)
    if set(grant.get('scope', '').split()) != set(SCOPES.split()) or grant.get('token_type', '').lower() != 'bearer':
        raise Refused('oauth_scope')
    token = grant.get('access_token')
    if not isinstance(token, str) or not token or '\n' in token or '\r' in token:
        raise Refused('oauth_token')
    # token 绑定只能由 self 或本人核对建立；换 token 后旧绑定立即失效。
    credential(profile, token)
    profile['binding'] = None
    profile['expires_at'] = time.time() + int(grant.get('expires_in', 0))
    return profile
