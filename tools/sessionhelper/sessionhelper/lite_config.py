"""External profile configuration; never reads an internal enrollment credential."""
from __future__ import annotations
from dataclasses import dataclass
from pathlib import Path
from urllib.parse import urlsplit
import os
import json
import math

SCOPES = ('list_online', 'send_message', 'wait_for_messages', 'ack')
SCOPE_TEXT = ' '.join(SCOPES)


class LiteError(ValueError):
    """Only fixed codes cross IPC/stdout; never wrap a remote error body."""


def decode_object(raw, limit):
    """Generic tool JSON permits finite numeric waits; OAuth metadata remains integer-only."""
    def pairs(items):
        result = {}
        for key,value in items:
            if key in result:raise ValueError()
            result[key] = value
        return result
    def number(text):
        value = float(text)
        if not math.isfinite(value):raise ValueError()
        return value
    def constant(_):raise ValueError()
    try:
        if not isinstance(raw,bytes) or not 0 < len(raw) <= limit:raise ValueError()
        value=json.loads(raw.decode('utf-8'),object_pairs_hook=pairs,parse_float=number,parse_constant=constant)
        if not isinstance(value,dict):raise ValueError()
        return value
    except (ValueError,TypeError,UnicodeError,RecursionError):
        raise LiteError('invalid_json') from None


def issuer_origin(value, local_test=False):
    try:
        if not isinstance(value, str) or not value.isascii() or any(ord(x) <= 32 or ord(x) == 127 for x in value):
            raise ValueError()
        parsed = urlsplit(value)
        if (not parsed.hostname or parsed.username is not None or parsed.password is not None
                or parsed.query or parsed.fragment or parsed.path not in ('', '/')):
            raise ValueError()
        _ = parsed.port
        if local_test:
            if parsed.scheme != 'http' or parsed.hostname not in ('127.0.0.1', '::1'):
                raise ValueError()
        elif parsed.scheme != 'https':
            raise ValueError()
        return value.rstrip('/')
    except (TypeError, ValueError):
        raise LiteError('issuer_invalid') from None


@dataclass(frozen=True)
class LiteConfig:
    issuer: str
    home: Path
    local_test: bool = False

    def __post_init__(self):
        object.__setattr__(self, 'issuer', issuer_origin(self.issuer, self.local_test))
        object.__setattr__(self, 'home', Path(self.home))

    @property
    def resource(self):
        return self.issuer + '/mcp'

    @property
    def state_dir(self):
        return self.home / '.dingwei-lite' / 'identity'

    @property
    def socket_path(self):
        path = self.state_dir / 'ipc.sock'
        if len(os.fsencode(path)) > 100:
            raise LiteError('ipc_path_too_long')
        return path
