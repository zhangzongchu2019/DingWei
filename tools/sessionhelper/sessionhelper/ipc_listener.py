"""Local IPC server that the MCP shim calls when an Agent invokes send_message.

Architecture:
  MCP shim --[stdio JSON-RPC]--> mcp_shim.py
  mcp_shim  --[Unix socket]---> ipc_listener.py  (this file)
  ipc_listener --[existing WSS]--> hub

The listener is a thin dispatch loop: receive, validate, hand to the
existing WSS send path, return outcome.  It does NOT open its own network
connections and does NOT manage authentication — the owning sessionHelper
is already authenticated.
"""

from __future__ import annotations

import array
import asyncio
import json
import os
import re
import socket
import sys
from typing import Any, Callable, Awaitable

from .file_upload import UploadRejected
from .ipc_limits import (IPC_CONTROL_MAX_BYTES, MESSAGE_BODY_MAX_BYTES, IPC_REQUEST_MAX_BYTES, IPC_BODY_ONLY_MAX_BYTES,
                         SPEC_WRITE_IPC_MAX_BYTES, size_rejection, spec_body_rejection, ipc_size_rejection)


# Filesystem AF_UNIX addresses require a terminating NUL: Linux sun_path is
# 108 bytes; use the existing setup contract's 103-byte portable budget elsewhere.
IPC_SOCKET_PATH_MAX_BYTES = 107 if sys.platform.startswith("linux") else 103


class IPCSocketPathError(ValueError):
    """The configured filesystem endpoint cannot be bound on this platform."""


def validate_socket_path(socket_path: str) -> None:
    actual = len(os.fsencode(socket_path))
    if actual > IPC_SOCKET_PATH_MAX_BYTES:
        # Do not log the path: a user-controlled state directory may contain
        # sensitive material. Do not silently relocate a configured endpoint.
        message = (f"IPC socket startup failed: path too long ({actual} bytes; "
                   f"maximum {IPC_SOCKET_PATH_MAX_BYTES} bytes)")
        print(f"[ipc_listener] ERROR {message}", file=sys.stderr, flush=True)
        raise IPCSocketPathError(message)


# ── message type ──────────────────────────────────────────────────────

IPC_SEND = "mcp_send"           # request: {type, to, body? , file? , request_id,
                                #           reply_to?, in_reply_to?, reply_policy?, kind?}
IPC_VSAPI = "vsapi_v1"         # request: {type, method, path, body?, request_id}
IPC_HEARTBEAT = "heartbeat_v1"  # request: {type, status, task?, eta?, blocker?, request_id}
IPC_FILE = "file_access_v1"    # request: {type, file_ref, method=HEAD|GET, range?}
IPC_UPLOAD = "file_upload_v1"  # request: {type, request_id, name?, media_type?} + exactly one fd (SCM_RIGHTS)
                               # R-V2-AGENT-FILE-UPLOAD：helper 不接受、不解析路径；文件由 Agent 进程自己打开后交 fd。
MAX_PASSED_FDS = 4

# reply-origin 契约(shence 08-03 定):shim IPC payload 顶层四个 optional key,
# 与 to/body 并列、无嵌套;存在才取,原样塞进出站 envelope.meta 同名 key。
REPLY_ORIGIN_KEYS = ("reply_to", "in_reply_to", "reply_policy", "kind")
SEND_META_KEYS = REPLY_ORIGIN_KEYS + ("ipc_body_amr_v1",)


def extract_reply_origin_meta(msg: dict[str, Any]) -> dict[str, Any]:
    """Pick the four optional top-level reply-origin keys out of an IPC
    request.  Present-and-non-null values only; nothing else is copied."""
    return {k: msg[k] for k in SEND_META_KEYS if msg.get(k) is not None}


# ── helpers ───────────────────────────────────────────────────────────

class _IPCError(Exception):
    """Non-fatal IPC protocol error — the connection is dropped but the
    server continues accepting new connections."""


class _IPCSizeError(_IPCError):
    def __init__(self, actual, limit, scope="ipc_request", *, lower_bound=False):
        self.result = size_rejection(actual, limit, scope)
        if lower_bound:
            # Stop reading at the hard frame cap; the rest of an unfinished
            # request is unknown, so never claim the observed count is its total.
            self.result["observed_bytes"] = self.result.pop("actual_bytes")
            self.result["message"] = f"{scope} exceeds {limit} bytes; observed at least {actual} bytes; request not dispatched"


async def _read_one(reader: asyncio.StreamReader, timeout: float = 5.0, *,
                    request_limit=IPC_REQUEST_MAX_BYTES, allow_spec_write=True) -> dict[str, Any]:
    """Read one newline-delimited JSON object."""
    try:
        line = await asyncio.wait_for(reader.readline(), timeout)
    except asyncio.TimeoutError:
        raise _IPCError("read timeout") from None
    except ValueError:
        raise _IPCError("request too large") from None
    if not line:
        raise _IPCError("client disconnected")
    try:
        msg = json.loads(line.decode("utf-8"))
    except (json.JSONDecodeError, UnicodeDecodeError) as exc:
        raise _IPCError(f"bad json: {exc}") from exc
    limit = (SPEC_WRITE_IPC_MAX_BYTES if allow_spec_write and isinstance(msg, dict)
             and msg.get("type") == "spec_write_v1" else request_limit)
    if isinstance(msg, dict) and msg.get("type") not in (IPC_SEND, "spec_write_v1"):
        limit = min(limit, IPC_CONTROL_MAX_BYTES)
    actual = len(line) - int(line.endswith(b"\n"))
    if actual > limit:
        raise _IPCSizeError(actual, limit)
    return msg


async def _write_one(writer: asyncio.StreamWriter, payload: dict[str, Any]) -> None:
    """Write one newline-delimited JSON response."""
    data = json.dumps(payload, ensure_ascii=False).encode("utf-8") + b"\n"
    writer.write(data)
    await writer.drain()


# ── IPC server ─────────────────────────────────────────────────────────

_SendHandler = Callable[[str, str, dict[str, Any]], Awaitable[dict[str, Any]]]
_VsapiHandler = Callable[[str, str, dict[str, Any] | None], Awaitable[dict[str, Any]]]
_FileHandler = Callable[[str, str, str], Awaitable[dict[str, Any]]]
_UploadHandler = Callable[[int, str, str], Awaitable[dict[str, Any]]]
_SpecHandler = Callable[[dict[str, Any]], Awaitable[dict[str, Any]]]


async def _handle_connection(
    reader: asyncio.StreamReader,
    writer: asyncio.StreamWriter,
    send_handler: _SendHandler,
    vsapi_handler: _VsapiHandler | None = None,
    file_handler: _FileHandler | None = None,
    *,
    allowed_socket_dir: str | None = None,
    upload_handler: _UploadHandler | None = None,
    passed_fds: list[int] | None = None,
    upload_only: bool = False,
    send_body_only: bool = False,
    inbox_handler=None,
    spec_handler: _SpecHandler | None = None,
    task_handler: _SpecHandler | None = None,
    project_context_handler: _SpecHandler | None = None,
    delivery_status_handler: _SpecHandler | None = None,
    heartbeat_handler: _SpecHandler | None = None,
) -> None:
    """Serve a single Unix-socket connection: read one request, dispatch by type, ack.

    *passed_fds* are descriptors received with the request (SCM_RIGHTS); the caller owns and closes them.
    """
    try:
        request_limit = IPC_BODY_ONLY_MAX_BYTES if send_body_only and not upload_only else IPC_REQUEST_MAX_BYTES
        msg = await _read_one(reader, request_limit=request_limit,
                             allow_spec_write=not (send_body_only or upload_only))
    except _IPCSizeError as exc:
        await _write_one(writer, {"ok": False, "error": "invalid_request"} if send_body_only else ipc_size_rejection(exc.result))
        return
    except _IPCError as exc:
        await _write_one(writer, {"ok": False, "error": "invalid_request" if send_body_only else str(exc)})
        return

    if not isinstance(msg, dict):
        await _write_one(writer, {"ok": False, "error": "invalid_request"})
        return
    msg_type = msg.get("type", "")

    if msg_type == IPC_UPLOAD:
        return await _handle_upload(writer, msg, upload_handler, passed_fds or [])
    if upload_only:
        # 托管席（组长 R-V2-IMAGE-R5-UPLOAD-ONLY）：本 socket 只为上传而开；发信／vsapi／读文件不经此提供。
        await _write_one(writer, {"ok": False, "error": "unavailable: this socket accepts file_upload_v1 only"})
        return
    if msg_type == "mcp_send_status":
        status = getattr(send_handler, 'status', None)
        if status is None or set(msg)-{'type','request_id'}:
            return await _write_one(writer, {"ok":False,"error":"outbound_status_unsupported"})
        # request_id status is the acceptance/recovery polling contract. Fresh
        # authoritative delivery-RPC reads use delivery_status_v1 instead.
        status = getattr(send_handler, 'status_local', status)
        outcome=await status(msg.get('request_id'))
        return await _write_one(writer, {"ok":True,"outcome":outcome,"request_id":msg.get('request_id')})
    if send_body_only:
        return await _handle_body_send(writer, msg, send_handler, passed_fds or [])
    if passed_fds:
        await _write_one(writer, {"ok": False, "error": "file descriptors are only accepted for file_upload_v1"})
        return
    if msg_type in ('delivery_status_v1', 'delivery_withdraw_v1'):
        if (set(msg) - {'type', 'request_id', 'delivery_id'} or
                not isinstance(msg.get('delivery_id'), str) or
                not re.fullmatch(r'dw-dlv_[0-9a-f]{32}', msg['delivery_id'])):
            return await _write_one(writer, {'ok': False, 'error': 'invalid_delivery_status_request'})
        if delivery_status_handler is None:
            return await _write_one(writer, {'ok': False, 'error': 'delivery_status_unsupported'})
        try:
            result = await asyncio.wait_for(delivery_status_handler(msg), 12 if msg_type == 'delivery_withdraw_v1' else 3)
        except (TimeoutError, OSError):
            result = {'ok': False, 'status': 'unknown'}
        return await _write_one(writer, {'ok': True, 'outcome': result})
    if msg_type == IPC_HEARTBEAT:
        if set(msg) - {'type', 'request_id', 'status', 'task', 'eta', 'blocker'}:
            return await _write_one(writer, {'ok': False, 'error': 'invalid_heartbeat_request'})
        # The handler always answers with a definite outcome; wrapping keeps a
        # deterministic negative (unsupported/invalid/throttled) from being
        # folded into helper_rejected by the shim (R60-③).
        result = {'ok': False, 'status': 'unsupported'}
        if heartbeat_handler is not None:
            try:
                result = await asyncio.wait_for(heartbeat_handler(msg), 5)
            except (TimeoutError, OSError):
                result = {'ok': False, 'status': 'unknown'}
            except (ValueError, TypeError):
                result = {'ok': False, 'status': 'invalid'}
        return await _write_one(writer, {'ok': True, 'outcome': result})
    if msg_type == "project_context_v1":
        if project_context_handler is None:
            return await _write_one(writer, {"ok":False,"error":"project_context_unsupported"})
        if set(msg)-{"type","request_id","body"}:
            return await _write_one(writer, {"ok":False,"error":"invalid_context_request"})
        from .project_context import validate_args
        try:
            validate_args(msg.get("body"))
            result=await asyncio.wait_for(project_context_handler(msg),timeout=15)
        except (ValueError,TypeError):
            result={"status":"error","error":"invalid_context_request","retryable":False}
        except (asyncio.TimeoutError,OSError):
            result={"status":"error","error":"project_context_read_failed","retryable":False}
        return await _write_one(writer,{"ok":True,"outcome":result})
    if msg_type in ("task_flow_v1","coordinate_review_v1","spec_review_v1","pm_spec_flow_v1","blocker_v1", "pilot_question_v1", "pilot_template_v1", "spec_clarification_v1"):
        if task_handler is None:
            return await _write_one(writer, {"ok": False, "error": "task_flow_unavailable"})
        allowed={"type","request_id","action","body"}
        if msg_type in ("task_flow_v1","blocker_v1", "pilot_question_v1"): allowed.add("task_id")
        if msg_type=="blocker_v1": allowed.add("blocker_id")
        if msg_type in ("pilot_question_v1","spec_clarification_v1"):allowed.add("question_id")
        if msg_type=="pilot_template_v1":allowed.add("draft_id")
        if set(msg)-allowed:
            return await _write_one(writer, {"ok":False,"error":"invalid_task_request"})
        try:
            result = await asyncio.wait_for(task_handler(msg), timeout=18)
        except asyncio.TimeoutError:
            result = {"status":"error","error":"task_outcome_unknown","outcome":"unknown","retryable":False}
        except (ValueError, TypeError):
            return await _write_one(writer, {"ok": False, "error": "invalid_task_request"})
        return await _write_one(writer, {"ok":True,"outcome":result})
    if msg_type == "desktop_inbox_v1":
        if inbox_handler is None:
            await _write_one(writer, {"ok": False, "error": "desktop_inbox_unavailable"})
            return
        try:
            result = await inbox_handler(msg)
        except (ValueError, TypeError):
            result = {"ok": False, "error": "invalid_inbox_request"}
        await _write_one(writer, result)
        return
    if msg_type == IPC_VSAPI:
        return await _handle_vsapi(writer, msg, vsapi_handler)
    if msg_type == IPC_FILE:
        return await _handle_file(writer, msg, file_handler)
    if msg_type == "spec_write_v1":
        return await _handle_spec_write(writer, msg, spec_handler)
    if msg_type != IPC_SEND:
        await _write_one(writer, {"ok": False, "error": f"unknown type {msg_type!r}"})
        return

    to = (msg.get("to") or "").strip()
    body = (msg.get("body") or "")
    file_path = (msg.get("file") or "").strip()
    request_id = msg.get("request_id", "")
    meta = extract_reply_origin_meta(msg)

    if not to:
        await _write_one(writer, {"ok": False, "error": "to is required"})
        return
    if not body and not file_path:
        await _write_one(writer, {"ok": False, "error": "body or file is required"})
        return
    if body and file_path:
        await _write_one(writer, {"ok": False, "error": "exactly one of body or file"})
        return

    if file_path:
        resolved = os.path.abspath(file_path)
        if allowed_socket_dir and not resolved.startswith(allowed_socket_dir.rstrip("/") + "/"):
            await _write_one(writer, {"ok": False, "error": "file path not in allowed directory"})
            return
        try:
            with open(resolved, encoding="utf-8") as fh:
                body = fh.read()
        except OSError as exc:
            await _write_one(writer, {"ok": False, "error": f"cannot read file: {exc}"})
            return

    try:
        actual = len(body.encode("utf-8"))
    except (AttributeError, UnicodeEncodeError):
        return await _write_one(writer, {"ok": False, "error": "invalid_request"})
    if actual > MESSAGE_BODY_MAX_BYTES:
        return await _write_one(writer, {"ok": False, "error": "body_too_large", "actual_bytes": actual, "limit_bytes": MESSAGE_BODY_MAX_BYTES})
    try:
        submit=getattr(send_handler,'submit_request',None)
        outcome = await submit(to,body,meta,request_id) if submit else await send_handler(to, body, meta)
    except Exception as exc:
        await _write_one(writer, {"ok": False, "error": f"send failed: {exc}"})
        return

    await _write_one(writer, {"ok": True, "outcome": outcome, "request_id": request_id})


async def _handle_body_send(writer, msg, send_handler, passed_fds):
    """Upload is dispatched earlier; this path can never open a caller path."""
    allowed = {"type", "to", "body", "request_id", *REPLY_ORIGIN_KEYS}
    if msg.get("type") != IPC_SEND or set(msg) - allowed or passed_fds:
        await _write_one(writer, {"ok": False, "error": "operation_not_allowed"})
        return
    to, body, request_id = msg.get("to"), msg.get("body"), msg.get("request_id", "")
    try:
        body_bytes = len(body.encode("utf-8")) if isinstance(body, str) else -1
        for value in (to, request_id, *(msg[k] for k in REPLY_ORIGIN_KEYS if k in msg)):
            if isinstance(value, str):
                value.encode("utf-8")
    except UnicodeError:
        await _write_one(writer, {"ok": False, "error": "invalid_request"})
        return
    if (not isinstance(to, str) or not to.strip() or len(to) > 512 or
            not isinstance(body, str) or not body.strip() or body_bytes > MESSAGE_BODY_MAX_BYTES or
            not isinstance(request_id, str) or len(request_id) > 128 or
            any(not isinstance(msg[k], str) or len(msg[k]) > 512 for k in REPLY_ORIGIN_KEYS if k in msg)):
        await _write_one(writer, {"ok": False, "error": "invalid_request"})
        return
    try:
        # Exactly the existing authenticated send handler; Hub retains routing/group authorization.
        submit=getattr(send_handler,'submit_request',None)
        outcome = await submit(to.strip(),body,extract_reply_origin_meta(msg),request_id) if submit else await send_handler(to.strip(), body.strip(), extract_reply_origin_meta(msg))
    except Exception:
        # No exception text, caller path, credential or retry. A failed write may be ambiguous.
        await _write_one(writer, {"ok": False, "error": "send_failed"})
        return
    await _write_one(writer, {"ok": True, "outcome": outcome, "request_id": request_id})


async def _handle_vsapi(
    writer: asyncio.StreamWriter,
    msg: dict[str, Any],
    vsapi_handler: _VsapiHandler,
) -> None:
    """Dispatch a vsapi_v1 request to datad via the helper pipe."""
    method = (msg.get("method") or "GET").strip().upper()
    path = (msg.get("path") or "").strip()
    body = msg.get("body")
    request_id = msg.get("request_id", "")
    if method not in ("GET", "POST", "PUT", "PATCH", "DELETE"):
        await _write_one(writer, {"ok": False, "error": f"unsupported method {method}"})
        return
    if not path.startswith("/"):
        await _write_one(writer, {"ok": False, "error": "path must start with /"})
        return
    try:
        result = await vsapi_handler(method, path, body)
    except Exception as exc:
        await _write_one(writer, {"ok": False, "error": f"vsapi call failed: {exc}"})
        return
    await _write_one(writer, {"ok": True, "result": result, "request_id": request_id})


_SPEC_HANDLER_TIMEOUT = 30.0  # grant10 + Agent HTTP15 + scheduling/cancellation5


async def _handle_spec_write(writer: asyncio.StreamWriter, msg: dict[str, Any], handler: _SpecHandler | None) -> None:
    """Direct writes accept only document data; retired shim calls fail without HTTP."""
    request_id = str(msg.get("request_id") or "")
    if handler is None:
        await _write_one(writer, {"ok": False, "error": "spec write unavailable"})
        return
    if set(msg) - {"type", "request_id", "action", "protocol", "grant_request_id", "spec_id", "body"}:
        await _write_one(writer, {"ok": False, "error": "invalid spec request"})
        return
    if msg.get("protocol") != "direct-v1" or "grant_request_id" in msg:
        await _write_one(writer, {"ok":True,"result":{"status":"upgrade_required","message":"请升级 helper 后直接创建或更新 spec"},"request_id":request_id})
        return
    action, spec_id, body = (str(msg.get("action") or "").strip(), str(msg.get("spec_id") or "").strip(), msg.get("body"))
    if action not in {"create", "update"} or len(spec_id) > 256 or (body is not None and not isinstance(body, dict)):
        await _write_one(writer, {"ok": False, "error": "invalid spec request"})
        return
    if action == "update" and not spec_id:
        await _write_one(writer, {"ok": False, "error": "invalid spec request"})
        return
    rejection = spec_body_rejection(body or {})
    if rejection is not None:
        await _write_one(writer, {**ipc_size_rejection(rejection), "request_id": request_id})
        return
    try:
        result = await asyncio.wait_for(
            handler({"action": action, "protocol":"direct-v1", "spec_id": spec_id, "body": body or {}}),
            timeout=_SPEC_HANDLER_TIMEOUT,
        )
    except asyncio.TimeoutError:
        # The HTTP write may already have committed. Never promise rollback or
        # blindly retry; return an explicit, non-secret outcome.
        await _write_one(writer, {"ok": True, "result": {
            "status": "error", "code": "spec_write_deadline_exceeded",
            "outcome": "unknown", "retryable": False,
            "message": "spec 操作超过 helper 总预算；写入结果未确认，请在 Console 核对，勿自动重试。",
        }, "request_id": request_id})
        return
    except Exception:
        await _write_one(writer, {"ok": False, "error": "spec write failed"})
        return
    # The capability must never traverse local IPC, even on a handler bug.
    if not isinstance(result, dict) or "capability" in result:
        await _write_one(writer, {"ok": False, "error": "unsafe spec response"})
        return
    await _write_one(writer, {"ok": True, "result": result, "request_id": request_id})


_FILE_RESULT_KEYS = {
    "HEAD": {"file_ref", "size", "sha256", "media_type", "expires_at", "range"},
    "GET": {"file_ref", "content_base64", "content_range", "sha256", "total_size"},
}
_FILE_RESULT_REQUIRED = {
    "HEAD": {"file_ref", "size", "sha256"},
    "GET": {"file_ref", "content_base64", "content_range", "sha256", "total_size"},
}


async def _handle_file(
    writer: asyncio.StreamWriter,
    msg: dict[str, Any],
    file_handler: _FileHandler | None,
) -> None:
    """Run file access inside helper; raw bearer values never cross IPC."""
    file_ref = str(msg.get("file_ref") or "").strip()
    method = str(msg.get("method") or "").strip().upper()
    byte_range = str(msg.get("range") or "").strip()
    request_id = str(msg.get("request_id") or "")
    if file_handler is None:
        await _write_one(writer, {"ok": False, "error": "file access unavailable"})
        return
    if not file_ref.startswith("dwfile:") or len(file_ref) > 256 or method not in _FILE_RESULT_KEYS:
        await _write_one(writer, {"ok": False, "error": "invalid file request"})
        return
    if (method == "HEAD" and byte_range) or (method == "GET" and not _single_range(byte_range)):
        await _write_one(writer, {"ok": False, "error": "invalid file request"})
        return
    try:
        result = await file_handler(file_ref, method, byte_range)
    except Exception:
        # Handler errors may contain Authorization headers or backend URLs.
        await _write_one(writer, {"ok": False, "error": "file access failed"})
        return
    if (not isinstance(result, dict)
            or not _FILE_RESULT_REQUIRED[method].issubset(result)
            or not set(result).issubset(_FILE_RESULT_KEYS[method])
            or result.get("file_ref") != file_ref):
        await _write_one(writer, {"ok": False, "error": "unsafe file response"})
        return
    await _write_one(writer, {"ok": True, "result": result, "request_id": request_id})


_UPLOAD_RESULT_KEYS = {"url", "name", "size", "sha256", "expires_at"}


async def _handle_upload(
    writer: asyncio.StreamWriter,
    msg: dict[str, Any],
    upload_handler: _UploadHandler | None,
    passed_fds: list[int],
) -> None:
    """Upload the file behind the passed descriptor; tickets and backend details never cross IPC."""
    request_id = str(msg.get("request_id") or "")
    if upload_handler is None:
        await _write_one(writer, {"ok": False, "error": "file upload unavailable"})
        return
    if any(key in msg for key in ("path", "file", "file_path")):
        await _write_one(writer, {"ok": False, "error": "paths are not accepted; pass an open file descriptor"})
        return
    if len(passed_fds) != 1:
        await _write_one(writer, {"ok": False, "error": "exactly one file descriptor is required"})
        return
    name = str(msg.get("name") or "")
    media_type = str(msg.get("media_type") or "")
    if len(name) > 255 or "/" in name or "\0" in name or len(media_type) > 255:
        await _write_one(writer, {"ok": False, "error": "invalid file upload request"})
        return
    try:
        result = await upload_handler(passed_fds[0], name, media_type)
    except UploadRejected as exc:
        await _write_one(writer, {"ok": False, "error": "file upload rejected", "reason": exc.code})
        return
    except Exception:
        # Handler errors may contain the ticket, Authorization header or backend URL.
        await _write_one(writer, {"ok": False, "error": "file upload failed"})
        return
    if not isinstance(result, dict) or set(result) != _UPLOAD_RESULT_KEYS:
        await _write_one(writer, {"ok": False, "error": "unsafe file response"})
        return
    await _write_one(writer, {"ok": True, "result": result, "request_id": request_id})


def _single_range(value: str) -> bool:
    if not value.startswith("bytes=") or "," in value:
        return False
    bounds = value[6:].split("-")
    if len(bounds) != 2 or not any(bounds):
        return False
    return all(not part or (part.isascii() and part.isdigit()) for part in bounds)


class _SocketWriter:
    """Minimal StreamWriter stand-in over a raw non-blocking socket (write + drain only)."""

    def __init__(self, loop: asyncio.AbstractEventLoop, conn: socket.socket):
        self._loop, self._conn, self._buf = loop, conn, bytearray()

    def write(self, data: bytes) -> None:
        self._buf.extend(data)

    async def drain(self) -> None:
        if self._buf:
            data, self._buf = bytes(self._buf), bytearray()
            await self._loop.sock_sendall(self._conn, data)


def _fds_from_ancillary(ancdata) -> list[int]:
    fds: list[int] = []
    for level, kind, data in ancdata:
        if level == socket.SOL_SOCKET and kind == socket.SCM_RIGHTS:
            arr = array.array("i")
            arr.frombytes(data[: len(data) - (len(data) % arr.itemsize)])
            fds.extend(arr)
    return fds


async def _recvmsg(loop: asyncio.AbstractEventLoop, conn: socket.socket):
    flags = getattr(socket, "MSG_CMSG_CLOEXEC", 0)
    while True:
        try:
            return conn.recvmsg(65536, socket.CMSG_SPACE(MAX_PASSED_FDS * array.array("i").itemsize), flags)
        except (BlockingIOError, InterruptedError):
            ready = loop.create_future()
            loop.add_reader(conn.fileno(), lambda: ready.done() or ready.set_result(None))
            try:
                await ready
            finally:
                loop.remove_reader(conn.fileno())


async def _recv_request(loop: asyncio.AbstractEventLoop, conn: socket.socket, fds: list[int]) -> bytes:
    """Read up to the first newline; every descriptor received on the way is appended to *fds*."""
    buf = bytearray()
    while b"\n" not in buf:
        data, ancdata, msg_flags, _ = await _recvmsg(loop, conn)
        fds.extend(_fds_from_ancillary(ancdata))
        if msg_flags & getattr(socket, "MSG_CTRUNC", 0):
            raise _IPCError("too many file descriptors")
        if not data:
            break
        buf.extend(data)
        # One bounded frame for Spec's 2 MiB HTTP body + 64 KiB envelope + LF.
        # Other operations retain their previous limits after JSON decoding.
        actual = len(buf.split(b"\n", 1)[0])
        if actual > SPEC_WRITE_IPC_MAX_BYTES:
            raise _IPCSizeError(actual, SPEC_WRITE_IPC_MAX_BYTES, lower_bound=b"\n" not in buf)
    return bytes(buf.split(b"\n", 1)[0] + b"\n") if b"\n" in buf else bytes(buf)


async def _serve_socket_connection(conn: socket.socket, dispatch, *, stream_limit: int = SPEC_WRITE_IPC_MAX_BYTES, send_body_only: bool = False) -> None:
    loop = asyncio.get_running_loop()
    fds: list[int] = []
    try:
        conn.setblocking(False)
        writer = _SocketWriter(loop, conn)
        try:
            line = await asyncio.wait_for(_recv_request(loop, conn, fds), 5.0)
        except asyncio.TimeoutError:
            await _write_one(writer, {"ok": False, "error": "read timeout"})
            return
        except _IPCSizeError as exc:
            await _write_one(writer, {"ok": False, "error": "invalid_request"} if send_body_only else ipc_size_rejection(exc.result))
            return
        except _IPCError as exc:
            await _write_one(writer, {"ok": False, "error": str(exc)})
            return
        reader = asyncio.StreamReader(limit=stream_limit)
        reader.feed_data(line)
        reader.feed_eof()
        try:
            parsed = json.loads(line)
        except (ValueError, UnicodeDecodeError):
            parsed = {}
        if not isinstance(parsed, dict): parsed = {}
        if parsed.get('type') == 'desktop_inbox_v1' and parsed.get('operation') == 'wait':
            # A cancelled MCP closes its IPC socket. Stop/join the wait rather
            # than holding a helper thread until the full timeout.
            work = asyncio.create_task(dispatch(reader, writer, fds))
            disconnect = asyncio.create_task(loop.sock_recv(conn, 1))
            try:
                done, _ = await asyncio.wait((work, disconnect), return_when=asyncio.FIRST_COMPLETED)
                if work in done:
                    await work
            finally:
                for task in (work, disconnect):
                    if not task.done(): task.cancel()
                await asyncio.gather(work, disconnect, return_exceptions=True)
        else:
            await dispatch(reader, writer, fds)
    except (OSError, ConnectionError):
        pass
    finally:
        for fd in fds:
            try:
                os.close(fd)
            except OSError:
                pass
        conn.close()


async def serve_ipc(
    socket_path: str,
    send_handler: _SendHandler,
    vsapi_handler: _VsapiHandler | None = None,
    file_handler: _FileHandler | None = None,
    *,
    allowed_socket_dir: str | None = None,
    upload_handler: _UploadHandler | None = None,
    bound: asyncio.Event | None = None,
    upload_only: bool = False,
    send_body_only: bool = False,
    inbox_handler=None,
    spec_handler: _SpecHandler | None = None,
    task_handler: _SpecHandler | None = None,
    project_context_handler: _SpecHandler | None = None,
    delivery_status_handler: _SpecHandler | None = None,
    heartbeat_handler: _SpecHandler | None = None,
    replace_existing: bool = True,
    on_FAKE3=None,
) -> None:
    """Start a Unix-domain socket server.

    *socket_path*    – filesystem path for the listening socket.
    *send_handler*   – async callable ``(to: str, body: str, meta: dict) -> dict``
                       that actually sends the message via the authenticated WSS;
                       *meta* carries the optional reply-origin fields
                       (reply_to / in_reply_to / reply_policy / kind).
    *vsapi_handler*  – async callable ``(method, path, body?) -> dict`` that
                       forwards a vsapi_v1 request to datad with auth token.
    *file_handler*   – async callable that obtains and consumes the short-lived
                       bearer inside helper, returning only bounded metadata/bytes.
    *upload_handler* – async callable ``(fd, name, media_type) -> dict`` for
                       file_upload_v1; *fd* arrives via SCM_RIGHTS.
    *upload_only*    – accept only file_upload_v1; every other type answers "unavailable"
                       (hosted seats, SH_IPC_UPLOAD_ONLY=1).
    *send_body_only* – upload plus text-only mcp_send, deny all other operations;
                       upload_only takes precedence if both flags are set.
    *bound*          – set once the socket is listening, cleared when the server stops
                       (a leftover socket file is not proof that anyone is listening).

    Connections are served on a raw socket (not asyncio streams) so that
    descriptors passed with SCM_RIGHTS are received instead of silently dropped.
    """
    # Validate before any unlink or socket side effects. Failed startup must
    # not leave a previously set readiness event suggesting a live listener.
    if bound is not None:
        bound.clear()
    validate_socket_path(socket_path)
    if replace_existing:
        if os.path.exists(socket_path):
            os.unlink(socket_path)
    elif os.path.lexists(socket_path):
        raise ValueError("existing IPC path must not be replaced")

    async def dispatch(reader, writer, fds):
        await _handle_connection(reader, writer, send_handler, vsapi_handler, file_handler,
                                 allowed_socket_dir=allowed_socket_dir,
                                 upload_handler=upload_handler, passed_fds=fds, upload_only=upload_only, send_body_only=send_body_only, inbox_handler=inbox_handler,
                                 spec_handler=spec_handler, task_handler=task_handler, project_context_handler=project_context_handler, delivery_status_handler=delivery_status_handler,
                                 heartbeat_handler=heartbeat_handler)

    loop = asyncio.get_running_loop()
    listener = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    tasks: set[asyncio.Task] = set()
    try:
        listener.bind(socket_path)
        listener.listen(64)
        listener.setblocking(False)
        print(f"[ipc_listener] listening on {socket_path}", flush=True)
        if on_FAKE3 is not None:
            on_FAKE3()
        if bound is not None:
            bound.set()
        while True:
            conn, _ = await loop.sock_accept(listener)
            task = asyncio.create_task(_serve_socket_connection(conn, dispatch, send_body_only=send_body_only))
            tasks.add(task)
            task.add_done_callback(tasks.discard)
    finally:
        if bound is not None:
            bound.clear()
        listener.close()
        for task in list(tasks):
            task.cancel()
        await asyncio.gather(*list(tasks), return_exceptions=True)
