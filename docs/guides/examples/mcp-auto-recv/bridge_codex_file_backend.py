#!/usr/bin/env python3
# Source commit: e64e5786647b8ce5875ba62e80bfb3c6d6ee0fa1
"""Copy only the exact DingWei Codex MCP access token into the hook file.

This script is intentionally silent unless it succeeds. Never add debugging or
credential dumps. The target URL and the two destination paths are fixed.
"""
from __future__ import annotations

import datetime as dt
import json
import os
import pathlib
import stat
import tempfile

SERVER_URL = "https://dw123.cmjrt.com/mcp"
MAX_CREDENTIALS_BYTES = 2 * 1024 * 1024


def _read_codex_credentials() -> object:
    codex_home_value = os.environ.get("CODEX_HOME")
    codex_home = (
        pathlib.Path(os.path.expanduser(codex_home_value)).absolute()
        if codex_home_value
        else pathlib.Path.home() / ".codex"
    )
    path = codex_home / ".credentials.json"
    before = os.lstat(path)
    if not stat.S_ISREG(before.st_mode):
        raise ValueError
    flags = os.O_RDONLY | getattr(os, "O_NOFOLLOW", 0)
    fd = os.open(path, flags)
    with os.fdopen(fd, "rb") as stream:
        after = os.fstat(stream.fileno())
        if not stat.S_ISREG(after.st_mode) or after.st_ino != before.st_ino:
            raise ValueError
        raw = stream.read(MAX_CREDENTIALS_BYTES + 1)
    if len(raw) > MAX_CREDENTIALS_BYTES:
        raise ValueError
    return json.loads(raw.decode("utf-8"))


def _matching_record(document: object) -> tuple[str, int]:
    if not isinstance(document, dict):
        raise ValueError
    matches = [
        value
        for value in document.values()
        if isinstance(value, dict) and value.get("server_url") == SERVER_URL
    ]
    if len(matches) != 1:
        raise ValueError
    record = matches[0]
    token = record.get("access_token")
    expires_at = record.get("expires_at")
    if (
        not isinstance(token, str)
        or not token
        or token != token.strip()
        or any(ch in token for ch in "\r\n")
        or not isinstance(expires_at, int)
        or isinstance(expires_at, bool)
        or expires_at <= 0
    ):
        raise ValueError
    # Codex stores expires_at as milliseconds since Unix epoch.
    expiration = dt.datetime.fromtimestamp(expires_at / 1000, tz=dt.timezone.utc)
    return token, int(expires_at)


def _write_hook_token(token: str) -> None:
    home = pathlib.Path.home()
    config = home / ".config"
    directory = config / "dingwei-mcp"
    for candidate in (config, directory):
        try:
            candidate_stat = os.lstat(candidate)
        except FileNotFoundError:
            candidate.mkdir(mode=0o700)
            candidate_stat = os.lstat(candidate)
        if not stat.S_ISDIR(candidate_stat.st_mode) or stat.S_ISLNK(candidate_stat.st_mode):
            raise ValueError
        if hasattr(os, "getuid") and candidate_stat.st_uid != os.getuid():
            raise ValueError
    os.chmod(directory, 0o700)

    destination = directory / "token"
    try:
        existing = os.lstat(destination)
    except FileNotFoundError:
        existing = None
    if existing is not None:
        if not stat.S_ISREG(existing.st_mode) or stat.S_ISLNK(existing.st_mode):
            raise ValueError
        if hasattr(os, "getuid") and existing.st_uid != os.getuid():
            raise ValueError

    fd, temp_name = tempfile.mkstemp(prefix=".token.", dir=directory)
    try:
        os.fchmod(fd, 0o600)
        with os.fdopen(fd, "w", encoding="utf-8") as stream:
            stream.write(token + "\n")
            stream.flush()
            os.fsync(stream.fileno())
        os.replace(temp_name, destination)
        os.chmod(destination, 0o600)
    except BaseException:
        try:
            os.close(fd)
        except OSError:
            pass
        try:
            os.unlink(temp_name)
        except OSError:
            pass
        raise


def main() -> int:
    try:
        document = _read_codex_credentials()
        token, expires_at_ms = _matching_record(document)
        _write_hook_token(token)
        expires_at = dt.datetime.fromtimestamp(
            expires_at_ms / 1000, tz=dt.timezone.utc
        ).isoformat(timespec="seconds").replace("+00:00", "Z")
    except Exception:
        # Deliberately emit neither exception text nor any credential field.
        return 1
    print(f"written expires_at_utc={expires_at}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
