"""Bounded, local owner broker. No raw credential or unrestricted IPC forwarding."""
import json
import os
import socketserver
import stat
import threading
from .default_rules import strict_json, RulesError
from .lite_config import LiteError, decode_object
from .lite_shim import SCHEMAS, validate_arguments
from .ipc_limits import IPC_REQUEST_MAX_BYTES

SAFE_ERRORS = {'operation_not_allowed','invalid_arguments','component_not_ready','credential_in_response',
               'credential_in_request','authorization_rejected','rate_limited','login_required'}


class LocalBroker:
    def __init__(self, owner, handler=None):
        owner.require_owner()
        self.owner, self.handler = owner, handler
        self.server = self.thread = None

    def dispatch(self, request):
        self.owner.require_owner()
        try:
            if (not isinstance(request,dict) or set(request)-{'type','name','arguments','request_id'}
                    or request.get('type') != 'lite_tool_v1'):
                raise LiteError('operation_not_allowed')
            name, args = request.get('name'), request.get('arguments',{})
            validate_arguments(name,args)
            self.owner.safe_result(args)
            if name == 'lite_status':
                result = self.owner.public_status()
            elif self.handler is None:
                raise LiteError('component_not_ready')
            else:
                result = self.handler(name,args)
            if not isinstance(result,dict):
                raise LiteError('operation_failed')
            return self.owner.safe_result(result)
        except Exception as error:
            code = str(error) if isinstance(error,LiteError) and str(error) in SAFE_ERRORS else 'operation_failed'
            return {'error':code,'outcome':'none' if code in ('operation_not_allowed','invalid_arguments','component_not_ready')else 'unknown','retryable':False}

    def start(self):
        self.owner.require_owner()
        path = self.owner.config.socket_path
        if os.path.lexists(path):
            info = path.lstat()
            if not stat.S_ISSOCK(info.st_mode) or info.st_uid != os.getuid():
                raise LiteError('ipc_path_unsafe')
            path.unlink()
        broker = self
        class Handler(socketserver.StreamRequestHandler):
            def handle(self):
                self.connection.settimeout(3)
                try:
                    raw = self.rfile.readline(IPC_REQUEST_MAX_BYTES+2)
                    if not raw.endswith(b'\n') or len(raw)>IPC_REQUEST_MAX_BYTES+1:
                        raise LiteError('invalid_arguments')
                    result = broker.dispatch(decode_object(raw,IPC_REQUEST_MAX_BYTES+1))
                except Exception:
                    result = {'error':'invalid_arguments','outcome':'none','retryable':False}
                raw = json.dumps({'ok':True,'outcome':result},ensure_ascii=False).encode()+b'\n'
                if len(raw)>IPC_REQUEST_MAX_BYTES:
                    raw=b'{"ok":true,"outcome":{"error":"response_too_large","outcome":"unknown","retryable":false}}\n'
                try:self.wfile.write(raw)
                except OSError:pass
        class Server(socketserver.ThreadingMixIn,socketserver.UnixStreamServer):
            daemon_threads = False  # Keep the owner lock until all credential-using workers have joined.
            request_queue_size = 8
            slots = threading.BoundedSemaphore(8)
            def process_request(self, request, address):
                if not self.slots.acquire(blocking=False):
                    request.close();return
                try:super().process_request(request,address)
                except BaseException:self.slots.release();raise
            def process_request_thread(self, request, address):
                try:super().process_request_thread(request,address)
                finally:self.slots.release()
        self.server = Server(str(path),Handler)
        os.chmod(path,0o600)
        self.thread = threading.Thread(target=self.server.serve_forever,kwargs={'poll_interval':0.05},daemon=True)
        self.thread.start()
        return self

    def close(self):
        if self.server is not None:
            self.server.shutdown();self.server.server_close();self.thread.join(timeout=3)
            self.server = None
            self.owner.config.socket_path.unlink(missing_ok=True)

    def __enter__(self):return self.start()
    def __exit__(self,*args):self.close()
