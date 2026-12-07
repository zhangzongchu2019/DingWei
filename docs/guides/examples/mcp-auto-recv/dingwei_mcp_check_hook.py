#!/usr/bin/env python3
"""Read-only DingWei MCP inbox probe hook for Claude Code / Codex CLI / Gemini CLI.

Calls ONLY POST /api/external/check (read-only, no lease, no body, no auto-ACK).
- Pending messages (count > 0): prints client-specific JSON injecting ONLY count + metadata summary.
- No pending messages (count == 0): zero stdout, zero stderr, exit 0.
- Any network, timeout, auth, or credential error: silent fail-open (zero output, exit 0).
- Hard HTTP timeout cap: <= 3.0 seconds.
- Credentials: loaded into memory ONLY from OS keychain or a 0600 regular file outside the repo.
  Never accepted via CLI flags, never written to config, never logged.
"""

from __future__ import annotations

import argparse
import json
import os
import stat
import subprocess
import sys
import urllib.parse
import urllib.request
from typing import Any

DEFAULT_BASE_URL = os.environ.get("DW_PUBLIC_ORIGIN", "").strip()
DEFAULT_TOKEN_FILE = "~/.config/dingwei-mcp/token"
DEFAULT_KEYCHAIN_SERVICE = "dingwei-mcp"
DEFAULT_TIMEOUT_SECONDS = 2.5
MAX_TIMEOUT_SECONDS = 3.0
KEYCHAIN_TIMEOUT_SECONDS = 1.5
MAX_SUMMARY_ITEMS = 5
MAX_RESPONSE_BYTES = 262144  # 256 KiB safety cap for summary JSON


def _clamp_timeout(raw: float) -> float:
    if raw <= 0:
        return DEFAULT_TIMEOUT_SECONDS
    return min(float(raw), MAX_TIMEOUT_SECONDS)


def _is_allowed_base_url(base_url: str) -> bool:
    parsed = urllib.parse.urlparse(base_url)
    if parsed.scheme == "https" and bool(parsed.netloc):
        return True
    if parsed.scheme == "http" and parsed.hostname in ("127.0.0.1", "::1", "localhost"):
        return True
    return False


def _sanitize_field(value: Any, max_len: int = 80) -> str:
    text = str(value if value is not None else "")
    cleaned = "".join(ch if (32 <= ord(ch) != 127) else " " for ch in text).strip()
    cleaned = " ".join(cleaned.split())
    if len(cleaned) > max_len:
        return cleaned[: max_len - 3] + "..."
    return cleaned


def _load_token_from_file(path: str) -> str | None:
    expanded = os.path.expanduser(path)
    try:
        st = os.lstat(expanded)
    except OSError:
        return None
    # Reject symlinks and non-regular files.
    if not stat.S_ISREG(st.st_mode):
        return None
    # On POSIX, require owner == current user and permissions no wider than 0600.
    if hasattr(os, "getuid") and st.st_uid != os.getuid():
        return None
    if (st.st_mode & 0o077) != 0:
        return None
    try:
        with open(expanded, "r", encoding="utf-8") as fh:
            token = fh.read(4096).strip()
    except OSError:
        return None
    if not token or "\n" in token or "\r" in token:
        return None
    return token


def _load_token_from_keychain(service: str, account: str) -> str | None:
    if not service or not account:
        return None
    if sys.platform == "darwin":
        cmd = [
            "security",
            "find-generic-password",
            "-s",
            service,
            "-a",
            account,
            "-w",
        ]
    else:
        cmd = [
            "secret-tool",
            "lookup",
            "service",
            service,
            "account",
            account,
        ]
    try:
        # Capture keychain stdout strictly in memory; never echo or log it.
        proc = subprocess.run(
            cmd,
            capture_output=True,
            text=True,
            timeout=KEYCHAIN_TIMEOUT_SECONDS,
            check=False,
        )
    except (OSError, subprocess.SubprocessError):
        return None
    if proc.returncode != 0:
        return None
    token = proc.stdout.strip()
    if not token or "\n" in token or "\r" in token:
        return None
    return token


def load_token(args: argparse.Namespace) -> str | None:
    source = (
        args.token_source
        or os.environ.get("DW_MCP_TOKEN_SOURCE")
        or "file"
    ).strip().lower()
    if source == "keychain":
        service = (
            args.keychain_service
            or os.environ.get("DW_MCP_KEYCHAIN_SERVICE")
            or DEFAULT_KEYCHAIN_SERVICE
        ).strip()
        account = (
            args.keychain_account
            or os.environ.get("DW_MCP_KEYCHAIN_ACCOUNT")
            or ""
        ).strip()
        return _load_token_from_keychain(service, account)
    if source == "file":
        path = (
            args.credential_path
            or os.environ.get("DW_MCP_CREDENTIAL_PATH")
            or os.environ.get("DW_MCP_TOKEN_FILE")
            or DEFAULT_TOKEN_FILE
        )
        return _load_token_from_file(path)
    return None


def call_readonly_check(base_url: str, token: str, timeout: float) -> dict[str, Any] | None:
    if not _is_allowed_base_url(base_url):
        return None
    endpoint = base_url.rstrip("/") + "/api/external/check"
    req = urllib.request.Request(
        endpoint,
        data=b"{}",
        method="POST",
        headers={
            "Authorization": f"Bearer {token}",
            "Content-Type": "application/json",
            "Accept": "application/json",
            "User-Agent": "dingwei-mcp-check-hook/1.0",
        },
    )
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            if getattr(resp, "status", 200) != 200:
                return None
            raw = resp.read(MAX_RESPONSE_BYTES)
    except Exception:
        return None
    try:
        parsed = json.loads(raw.decode("utf-8"))
    except Exception:
        return None
    if not isinstance(parsed, dict):
        return None
    return parsed


def format_summary(payload: dict[str, Any]) -> str | None:
    messages = payload.get("messages")
    if not isinstance(messages, list):
        messages = []
    raw_count = payload.get("count")
    if isinstance(raw_count, int) and not isinstance(raw_count, bool):
        count = raw_count
    else:
        count = len(messages)
    if count <= 0:
        return None

    parts: list[str] = []
    for item in messages[:MAX_SUMMARY_ITEMS]:
        if not isinstance(item, dict):
            continue
        # Strictly metadata only: never read or emit any message body field.
        sender = _sanitize_field(item.get("from", "unknown"), 64)
        delivery_id = _sanitize_field(item.get("delivery_id", ""), 64)
        created_at = _sanitize_field(item.get("created_at", ""), 40)
        body_bytes = item.get("body_bytes")
        bytes_str = f"{body_bytes}B" if isinstance(body_bytes, int) and not isinstance(body_bytes, bool) else "?B"
        meta = f"from={sender} id={delivery_id} bytes={bytes_str}"
        if created_at:
            meta += f" at={created_at}"
        parts.append(meta)

    extra = count - len(parts)
    detail = "; ".join(parts)
    if extra > 0:
        detail = f"{detail}; ... (+{extra} more)" if detail else f"+{extra} items"
    return (
        f"[DingWei] 您有 {count} 条待收消息（{detail}）。"
        "请调用 DingWei MCP 工具 wait_for_messages 领取正文，并在处理完成后显式调用 ack 确认。"
    )


def build_hook_output(
    client: str,
    event_name: str,
    stop_hook_active: bool,
    summary: str,
) -> dict[str, Any] | None:
    if client in ("claude", "codex"):
        if event_name == "Stop":
            if stop_hook_active:
                return None
            return {"decision": "block", "reason": summary}
        if event_name in ("UserPromptSubmit", "SessionStart"):
            return {
                "hookSpecificOutput": {
                    "hookEventName": event_name,
                    "additionalContext": summary,
                }
            }
        return None

    if client == "gemini":
        if event_name == "AfterAgent":
            if stop_hook_active:
                return None
            return {"decision": "deny", "reason": summary}
        if event_name in ("BeforeAgent", "SessionStart"):
            return {
                "hookSpecificOutput": {
                    "hookEventName": event_name,
                    "additionalContext": summary,
                }
            }
        return None

    return None


def _read_stdin_json() -> dict[str, Any]:
    if sys.stdin is None or sys.stdin.isatty():
        return {}
    try:
        raw = sys.stdin.read(MAX_RESPONSE_BYTES)
    except OSError:
        return {}
    if not raw.strip():
        return {}
    try:
        data = json.loads(raw)
        return data if isinstance(data, dict) else {}
    except Exception:
        return {}


class _SilentArgumentParser(argparse.ArgumentParser):
    """Suppress stderr usage/error banners so bad flags never leak values or pollute hooks."""

    def error(self, message: str) -> None:
        raise SystemExit(2)


def main(argv: list[str] | None = None) -> int:
    parser = _SilentArgumentParser(
        prog="dingwei_mcp_check_hook.py",
        description="Read-only DingWei /api/external/check hook probe.",
        add_help=False,
    )
    parser.add_argument(
        "--client",
        choices=("claude", "codex", "gemini"),
        default=None,
        help="Target CLI client hook JSON schema.",
    )
    parser.add_argument(
        "--event",
        default=None,
        help="Override hook event name (defaults to stdin hook_event_name).",
    )
    parser.add_argument(
        "--base-url",
        default=None,
        help=f"DingWei gateway origin (default: env DW_MCP_BASE_URL or {DEFAULT_BASE_URL}).",
    )
    parser.add_argument(
        "--token-source",
        choices=("file", "keychain"),
        default=None,
        help="Credential source: 0600 file or OS keychain (never CLI token).",
    )
    parser.add_argument(
        "--credential-path",
        default=None,
        help=f"Path to 0600 token file (default: env DW_MCP_CREDENTIAL_PATH or {DEFAULT_TOKEN_FILE}).",
    )
    parser.add_argument(
        "--keychain-service",
        default=None,
        help=f"OS keychain service name (default: {DEFAULT_KEYCHAIN_SERVICE}).",
    )
    parser.add_argument(
        "--keychain-account",
        default=None,
        help="OS keychain account/seat name (or env DW_MCP_KEYCHAIN_ACCOUNT).",
    )
    parser.add_argument(
        "--timeout",
        type=float,
        default=None,
        help=f"HTTP timeout in seconds, hard-capped at {MAX_TIMEOUT_SECONDS}s.",
    )

    try:
        args = parser.parse_args(argv)
    except SystemExit:
        # Fail-open silently if invoked with bad flags in a hook.
        return 0

    hook_in = _read_stdin_json()
    event_name = args.event or str(hook_in.get("hook_event_name") or "")
    stop_hook_active = bool(hook_in.get("stop_hook_active", False))

    client = args.client
    if not client:
        if event_name in ("BeforeAgent", "AfterAgent"):
            client = "gemini"
        elif event_name in ("UserPromptSubmit", "Stop", "SessionStart"):
            client = "claude"
        else:
            return 0
    if not event_name:
        event_name = "BeforeAgent" if client == "gemini" else "UserPromptSubmit"

    if event_name in ("Stop", "AfterAgent") and stop_hook_active:
        return 0

    raw_timeout = args.timeout
    if raw_timeout is None:
        env_t = os.environ.get("DW_MCP_CHECK_TIMEOUT")
        try:
            raw_timeout = float(env_t) if env_t else DEFAULT_TIMEOUT_SECONDS
        except ValueError:
            raw_timeout = DEFAULT_TIMEOUT_SECONDS
    timeout = _clamp_timeout(raw_timeout)

    base_url = (
        args.base_url
        or os.environ.get("DW_MCP_BASE_URL")
        or DEFAULT_BASE_URL
    ).strip()

    token = load_token(args)
    if not token:
        return 0

    payload = call_readonly_check(base_url, token, timeout)
    if not payload:
        return 0

    summary = format_summary(payload)
    if not summary:
        return 0

    output = build_hook_output(client, event_name, stop_hook_active, summary)
    if not output:
        return 0

    sys.stdout.write(json.dumps(output, ensure_ascii=False) + "\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
