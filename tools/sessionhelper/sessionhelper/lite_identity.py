"""One lite owner holds the bearer; children receive only a local IPC endpoint."""
from __future__ import annotations
import fcntl
import json
import os
from pathlib import Path
import re
import stat
import tempfile
import time

from .default_rules import canonical, strict_json, RulesError
from .lite_config import LiteConfig, LiteError, SCOPES, SCOPE_TEXT
from .lite_install import private_directory, owned_read, create_file
from .config import env_snapshot


class IdentityOwner:
    def __init__(self, config):
        self.config = config
        self._lock = None
        self._identity = None

    def __repr__(self):
        return '<LiteIdentityOwner>'

    def __enter__(self):
        private_directory(self.config.home / '.dingwei-lite')
        private_directory(self.config.state_dir)
        path = self.config.state_dir / 'owner.lock'
        fd = os.open(path, os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW | os.O_NONBLOCK, 0o600)
        try:
            info = os.fstat(fd)
            if (not stat.S_ISREG(info.st_mode) or info.st_uid != os.getuid()
                    or info.st_nlink != 1 or stat.S_IMODE(info.st_mode) != 0o600):
                raise LiteError('owner_lock_unsafe')
            try:
                fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError:
                raise LiteError('owner_already_running') from None
            self._lock = fd
            return self
        except BaseException:
            os.close(fd)
            raise

    def __exit__(self, *args):
        self._identity = None
        if self._lock is not None:
            os.close(self._lock)
            self._lock = None

    def require_owner(self):
        if self._lock is None:
            raise LiteError('owner_lock_required')

    @staticmethod
    def validate_token(token):
        if not isinstance(token, str) or not re.fullmatch(r'[A-Za-z0-9._~+/=-]{1,4096}', token):
            raise LiteError('token_response_invalid')

    def save(self, response):
        self.require_owner()
        if (not isinstance(response, dict) or set(response) != {'access_token','token_type','expires_in','scope'}
                or response['token_type'] != 'Bearer' or response['scope'] != SCOPE_TEXT
                or type(response['expires_in']) is not int or not 0 < response['expires_in'] <= 15*86400):
            raise LiteError('token_response_invalid')
        self.validate_token(response['access_token'])
        now = int(time.time())
        identity = dict(format='dingwei-lite-identity/v1', issuer=self.config.issuer,
                        resource=self.config.resource, scope=SCOPE_TEXT,
                        access_token=response['access_token'], obtained_at=now,
                        initial_expires_at=now + response['expires_in'])
        target = self.config.state_dir / 'token.json'
        if os.path.lexists(target):
            owned_read(target, 16384, 0o600)
        with tempfile.TemporaryDirectory(prefix='.identity-', dir=self.config.state_dir) as directory:
            temp = Path(directory) / 'token.json'
            create_file(temp, canonical(identity), 0o600)
            os.replace(temp, target)
        directory_fd = os.open(self.config.state_dir, os.O_RDONLY | os.O_DIRECTORY)
        try:
            os.fsync(directory_fd)
        finally:
            os.close(directory_fd)
        self._identity = identity

    def load(self):
        self.require_owner()
        try:
            value = strict_json(owned_read(self.config.state_dir / 'token.json', 16384, 0o600))
        except FileNotFoundError:
            raise LiteError('login_required') from None
        except (OSError, RulesError, ValueError):
            raise LiteError('identity_file_unsafe') from None
        required = {'format','issuer','resource','scope','access_token','obtained_at','initial_expires_at'}
        if (set(value) != required or value['format'] != 'dingwei-lite-identity/v1'
                or value['issuer'] != self.config.issuer or value['resource'] != self.config.resource
                or value['scope'] != SCOPE_TEXT or type(value['obtained_at']) is not int
                or type(value['initial_expires_at']) is not int
                or not 0 < value['initial_expires_at'] - value['obtained_at'] <= 15*86400):
            raise LiteError('identity_file_invalid')
        self.validate_token(value['access_token'])
        # The stored expiry is an OAuth snapshot, not the Hub's sliding lease.
        self._identity = value

    def bearer(self):
        self.require_owner()
        if self._identity is None:
            raise LiteError('login_required')
        return self._identity['access_token']

    def public_status(self):
        self.require_owner()
        return dict(profile='external', credential_present=self._identity is not None,
                    authorization_status='not_verified', communications='not_ready', **{'cli_'+'started':False})

    def safe_result(self, value):
        # Even a broken authenticated peer must not reflect the bearer into a CLI.
        if self._identity and self.bearer() in json.dumps(value, ensure_ascii=False):
            raise LiteError('credential_in_response')
        return value

    def child_environment(self, parent=None):
        self.require_owner()
        source = env_snapshot() if parent is None else parent
        allowed = {'PATH','HOME','TERM','LANG','LC_ALL','LC_CTYPE','TMPDIR','XDG_CONFIG_HOME',
                   'XDG_CACHE_HOME','XDG_DATA_HOME','XDG_STATE_HOME','CODEX_HOME','CLAUDE_CONFIG_DIR'}
        token = self.bearer() if self._identity else None
        child = {k:v for k,v in source.items() if k in allowed and isinstance(v,str)
                 and (not token or token not in v)}
        child.update(SH_PROFILE='external', DINGWEI_MCP_IPC_SOCK=str(self.config.socket_path))
        return self.safe_result(child)

    def mcp_config(self, python):
        return self.safe_result(dict(command=str(python), args=['-I',str(Path(__file__).with_name('mcp_shim.py'))],
                    env={'SH_PROFILE':'external','DINGWEI_MCP_IPC_SOCK':str(self.config.socket_path)}))
