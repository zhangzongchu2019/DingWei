"""用户级私有存储、无重定向 HTTP 与原子文件事务。Python >= 3.10，标准库。"""
import contextlib
import fcntl
import hashlib
import json
import os
from pathlib import Path
import stat
import socket
import struct
import tempfile
import urllib.error
import urllib.parse
import urllib.request


LOOPBACK_V4 = socket.inet_ntoa(struct.pack("!I", socket.INADDR_LOOPBACK))
LOOPBACK_V6 = socket.inet_ntop(socket.AF_INET6, bytes(15) + b"\x01")


class Refused(Exception):
    pass


def digest(data):
    return hashlib.sha256(data).hexdigest()


def safe_path(path):
    p = Path(os.path.abspath(path))
    for part in [*reversed(p.parents), p]:
        if part.is_symlink():
            raise Refused('symlink_path')
    return p


def private_dir(path):
    p = safe_path(path)
    p.mkdir(mode=0o700, parents=True, exist_ok=True)
    st = p.stat()
    if st.st_uid != os.getuid() or stat.S_IMODE(st.st_mode) & 0o077:
        raise Refused('directory_permissions')
    return p


def read_bytes(path, limit=4 * 1024 * 1024, private=True):
    p = safe_path(path)
    fd = os.open(p, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    try:
        st = os.fstat(fd)
        if not stat.S_ISREG(st.st_mode) or st.st_uid != os.getuid():
            raise Refused('file_owner_or_type')
        if private and stat.S_IMODE(st.st_mode) & 0o077:
            raise Refused('file_permissions')
        with os.fdopen(fd, 'rb', closefd=False) as f:
            b = f.read(limit + 1)
        if len(b) > limit:
            raise Refused('file_size')
        return b
    finally:
        os.close(fd)


def current(path):
    return read_bytes(path, private=False) if safe_path(path).exists() else b''


def atomic(path, data, expected=None):
    p = safe_path(path)
    if expected is not None and digest(current(p)) != expected:
        raise Refused('configuration_conflict')
    p.parent.mkdir(parents=True, mode=0o700, exist_ok=True)
    fd, name = tempfile.mkstemp(prefix='.recv-', dir=p.parent)
    try:
        os.fchmod(fd, 0o600)
        with os.fdopen(fd, 'wb') as f:
            f.write(data)
            f.flush()
            os.fsync(f.fileno())
        if expected is not None and digest(current(p)) != expected:
            raise Refused('configuration_conflict')
        os.replace(name, p)
        d = os.open(p.parent, os.O_RDONLY | os.O_DIRECTORY)
        try:
            os.fsync(d)
        finally:
            os.close(d)
    finally:
        if os.path.exists(name):
            os.unlink(name)


def write_json(path, value):
    atomic(path, (json.dumps(value, ensure_ascii=False, indent=2) + '\n').encode())


def load_json(path, default=None):
    return json.loads(read_bytes(path)) if safe_path(path).exists() else default


@contextlib.contextmanager
def lock(path):
    p = safe_path(path)
    fd = os.open(p, os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
    try:
        st = os.fstat(fd)
        if not stat.S_ISREG(st.st_mode) or st.st_uid != os.getuid() or stat.S_IMODE(st.st_mode) & 0o077:
            raise Refused('lock_permissions')
        try:
            fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            raise Refused('busy') from None
        yield
    finally:
        os.close(fd)


def origin(value, test=False):
    u = urllib.parse.urlsplit(value)
    if u.username or u.password or u.query or u.fragment or u.path not in ('', '/'):
        raise Refused('origin_not_exact')
    if u.scheme != 'https' and not (test and u.scheme == 'http' and u.hostname in (LOOPBACK_V4, LOOPBACK_V6)):
        raise Refused('https_required')
    if not u.hostname:
        raise Refused('origin_missing')
    return urllib.parse.urlunsplit((u.scheme, u.netloc, '', '', ''))


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        raise Refused('redirect_refused')


class HTTPFailure(Refused):
    def __init__(self, code, retry=0):
        self.code, self.retry = code, retry
        super().__init__('http_' + str(code))


class Transport:
    def __init__(self, server, token='', test=False):
        self.origin = origin(server, test)
        self.token = token
        # 不继承 HTTP_PROXY，代理配置不得把凭据转交另一个 origin。
        self.opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())

    def request(self, path, payload=None, form=False, authenticated=True):
        if not path.startswith('/') or path.startswith('//') or '?' in path or '#' in path:
            raise Refused('endpoint')
        headers = {'Accept': 'application/json'}
        if authenticated:
            if not self.token or any(c in self.token for c in '\r\n'):
                raise Refused('credential_missing')
            headers['Authorization'] = 'Bearer ' + self.token
        data = None
        if payload is not None:
            data = urllib.parse.urlencode(payload).encode() if form else json.dumps(payload).encode()
            headers['Content-Type'] = 'application/x-www-form-urlencoded' if form else 'application/json'
        req = urllib.request.Request(self.origin + path, data=data, headers=headers)
        try:
            with self.opener.open(req, timeout=2.5) as r:
                b = r.read(262145)
                if len(b) > 262144:
                    raise Refused('response_size')
                return json.loads(b)
        except urllib.error.HTTPError as e:
            try:
                retry = min(900, max(0, int(e.headers.get('Retry-After', '0'))))
            except ValueError:
                retry = 900
            raise HTTPFailure(e.code, retry) from None
        except (OSError, ValueError, urllib.error.URLError):
            raise Refused('network_or_response') from None
