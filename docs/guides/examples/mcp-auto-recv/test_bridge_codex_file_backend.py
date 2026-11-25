#!/usr/bin/env python3
# 改编自 e64e5786647b8ce5875ba62e80bfb3c6d6ee0fa1，差异：服务地址改环境变量 DW_MCP_SERVER_URL 与虚构夹具地址，新增未设与非法环境变量用例
"""Fake-credential checks for bridge_codex_file_backend.py only."""
from __future__ import annotations

import json
import os
import pathlib
import stat
import subprocess
import sys
import tempfile

SCRIPT = pathlib.Path(__file__).with_name("bridge_codex_file_backend.py")
URL = "https://mcp.example.invalid/mcp"
FAKE = "FAKE_ONLY_NOT_A_REAL_BEARER_20261125"
EXPIRES = 1_800_000_000_000
EXPECTED = "written expires_at_utc=2027-01-15T08:00:00Z\n"


def run_case(
    name: str,
    entries: dict[str, dict],
    want_success: bool,
    server_url_env: str | None = URL,
) -> str:
    with tempfile.TemporaryDirectory(prefix="codex-bridge-fake-") as root:
        base = pathlib.Path(root)
        codex_home = base / "fake-codex-home"
        target_home = base / "fake-target-home"
        codex_home.mkdir(mode=0o700)
        target_home.mkdir(mode=0o700)
        (codex_home / ".credentials.json").write_text(
            json.dumps(entries), encoding="utf-8"
        )
        env = os.environ.copy()
        env["CODEX_HOME"] = str(codex_home)
        env["HOME"] = str(target_home)
        env.pop("CODEX_INTERNAL_ORIGINATOR_OVERRIDE", None)
        if server_url_env is None:
            env.pop("DW_MCP_SERVER_URL", None)
        else:
            env["DW_MCP_SERVER_URL"] = server_url_env
        result = subprocess.run(
            [sys.executable, str(SCRIPT)],
            env=env,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            check=False,
        )
        assert FAKE not in result.stdout and FAKE not in result.stderr
        target = target_home / ".config" / "dingwei-mcp" / "token"
        if want_success:
            assert result.returncode == 0
            assert result.stdout == EXPECTED
            assert result.stderr == ""
            assert target.read_text(encoding="utf-8") == FAKE + "\n"
            assert stat.S_IMODE(target.stat().st_mode) == 0o600
            assert stat.S_IMODE(target.parent.stat().st_mode) == 0o700
            return f"{name}: rc=0 stdout={result.stdout.strip()} stderr_bytes=0 token_leak=no mode=0600 dir_mode=0700"
        assert result.returncode != 0
        assert result.stdout == "" and result.stderr == ""
        assert not target.exists()
        return f"{name}: rc={result.returncode} stdout_bytes=0 stderr_bytes=0 token_file=absent"


def entry(url: str = URL) -> dict:
    return {
        "server_name": "dingwei",
        "server_url": url,
        "client_id": "fake-client",
        "access_token": FAKE,
        "expires_at": EXPIRES,
    }


def main() -> int:
    print(run_case("one_match", {"one": entry()}, True))
    print(run_case("zero_match", {"other": entry("https://other.example.invalid/mcp")}, False))
    print(run_case("two_matches", {"one": entry(), "two": entry()}, False))
    print(run_case("missing_env", {"one": entry()}, False, server_url_env=None))
    print(run_case("invalid_env_http", {"one": entry("http://mcp.example.invalid/mcp")}, False, server_url_env="http://mcp.example.invalid/mcp"))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
