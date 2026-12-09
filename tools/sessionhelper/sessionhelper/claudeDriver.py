"""ClaudeProtocolDriver —— claude stream-json 双向管道 driver（P0-C）

契约: contract.py v3。实现要点全部实测:
- 驱动: claude -p --input-format stream-json --output-format stream-json --replay-user-messages
- 送达 ACK: claude 回吐的 user 帧带 isReplay:true
- 完成边界(终结事件): result 帧
- 中断: 往 stdin 写 {"type":"control_request","request":{"subtype":"interrupt"}}
        可观测副作用: result 帧 subtype=error_during_execution(正常完成是 success)
- 幂等: SQLite ledger(抄 codexDriver 的模式),keyed by envelope_id,跨 helper 重启成立
- 事件摄取: start() 起【常驻】后台线程读 stdout 并扇出(多消费者),不依赖 events() 被消费

claude 的结构性短板(如实填,不粉饰):
- 没有 HTTP API ⇒ 管道 1:1 独占 ⇒ human_attach=False、session_survives_helper_restart=False
- 进程死了流就没了 ⇒ replayable_events=False
这三条同源:没有 daemon、只有 1:1 管道。
"""
from __future__ import annotations

import base64
import hashlib
import json
import logging
import os
import queue
import shutil
import sqlite3
from contextlib import AbstractContextManager
import subprocess
import threading
import time
import uuid
from dataclasses import dataclass, field
from pathlib import Path
from typing import Iterator, Optional

from .sqlite_utils import connection as sqlite_connection
from .config import env_get
from .contract import (
    Capabilities,
    DeliveryReceipt,
    Driver,
    ReceiptState,
    SessionEvent,
)

log = logging.getLogger("claude-driver")

# claude 二进制:按 SH_CLI_BIN env → PATH 解析,别写死开发机路径(否则每台都挂)
_CLAUDE_BIN = env_get("SH_CLI_BIN") or shutil.which("claude") or "/home/ai-dev/.local/bin/claude"
DEFAULT_CMD = [
    _CLAUDE_BIN,
    "-p",
    "--input-format", "stream-json",
    "--output-format", "stream-json",
    "--replay-user-messages",
    # Flush the replay ACK while the model is running, not with its final
    # assistant message (verified with the actual CLI and a held model SSE).
    "--include-partial-messages",
    "--dangerously-skip-permissions",
    "--verbose",
]
def claude_command(command=None):
    """Resolve and normalize the Claude protocol argv; never alter caller/env data.

    The pipe driver requires stream-json in both directions. Explicit conflicting
    formats are rejected before Popen instead of silently rewriting user intent.
    Non-Claude executables (including test protocol fixtures) are left untouched.
    """
    import shlex
    if command is None:
        explicit = env_get("SH_CLI_CMD")
        if explicit:
            command = shlex.split(explicit)
        else:
            command = list(DEFAULT_CMD)
            command[0] = env_get("SH_CLI_BIN") or env_get("SH_CLAUDE_BIN") or _CLAUDE_BIN
    argv = list(command)
    if not argv:
        raise ValueError("Claude command is empty")
    executable = 0
    basename = lambda value: value.replace("\\", "/").rsplit("/", 1)[-1].lower()
    if basename(argv[0]) in ("env", "env.exe"):
        executable = 1
        while executable < len(argv):
            word = argv[executable]
            if word == "--":
                executable += 1
                break
            if word in ("-i", "--ignore-environment") or ("=" in word and not word.startswith("-")):
                executable += 1
                continue
            break
    if executable >= len(argv):
        raise ValueError("Claude env command has no executable")
    if basename(argv[executable]) in ("codex", "codex.exe", "opencode", "opencode.exe", "python", "python3"):
        return argv
    known = {value for value in (env_get("SH_CLI_BIN"), env_get("SH_CLAUDE_BIN"), _CLAUDE_BIN) if value}
    if basename(argv[executable]) not in ("claude", "claude.exe") and argv[executable] not in known:
        return argv
    prefix, options = argv[:executable + 1], argv[executable + 1:]
    # A '--' suffix is positional data, never a source of protocol flags.
    stop = options.index("--") if "--" in options else len(options)
    positional, options = options[stop:], options[:stop]
    booleans = {"--include-partial-messages", "--replay-user-messages", "--verbose"}
    formats = {"--input-format", "--output-format"}
    # Preserve option values even when their literal text resembles a protocol
    # flag (e.g. a system prompt containing exactly '--verbose').
    value_options = {"--model", "--settings", "--setting-sources", "--mcp-config",
                     "--system-prompt", "--append-system-prompt", "--append-system-prompt-file", "--system-prompt-file", "--agent", "--agents",
                     "--permission-mode", "--max-budget-usd", "--session-id", "--tools",
                     "--allowedTools", "--allowed-tools", "--disallowedTools", "--disallowed-tools",
                     "--output-schema", "--json-schema", "--fallback-model", "--debug-file"}
    normalized = []
    index = 0
    while index < len(options):
        option = options[index]
        name, equal, value = option.partition("=")
        if name in value_options:
            normalized.append(option)
            if not equal and index + 1 < len(options):
                index += 1
                normalized.append(options[index])
        elif name in formats:
            if not equal:
                index += 1
                value = options[index] if index < len(options) else ""
            if value != "stream-json":
                raise ValueError(f"Claude pipe requires {name} stream-json; refusing non-stream command")
        elif name in booleans:
            if equal:
                raise ValueError(f"Claude pipe requires standalone {name}; refusing conflicting option")
        else:
            normalized.append(option)
        index += 1
    if "-p" not in normalized and "--print" not in normalized:
        normalized.append("-p")
    normalized.extend(["--input-format", "stream-json", "--output-format", "stream-json",
                       "--replay-user-messages", "--verbose", "--include-partial-messages"])
    return prefix + normalized + positional


DEFAULT_STORE = "/home/ai-dev/transport-v2/.claude-driver-delivery.sqlite3"
EVENT_DRAIN_TIMEOUT = 5.0        # 协议 done 后等终结事件排空的上限（契约 v3）
TURN_ACCEPT_TIMEOUT = 30.0       # 投递后等 isReplay ACK 的上限
CLAUDE_FRAME_BUDGET = 8 * 1024 * 1024
# T-094: 一级按可归属增量事件后的空闲时长判卡死，二级限制回合总时长。
STALL_TIMEOUT = 90.0             # 最后一次可归属增量事件后迟迟不 done ⇒ [delivery][STALLED]
ABSOLUTE_TURN_TIMEOUT = 900.0    # 即使持续产出，单回合也不得无限运行
FANOUT_QUEUE_MAX = 2000


# ---------------------------------------------------------------- 幂等 ledger（抄 codexDriver 的持久化模式）

@dataclass
class _DeliveryRecord:
    envelope_id: str
    turn_id: str
    body_hash: str
    state: str
    detail: str


class _DeliveryStore:
    """持久化幂等账本，keyed by envelope_id。

    claude 管道无服务端去重，也不像 codex 有 clientUserMessageId。
    所以幂等完全靠这个账本：同一 envelope_id 已投过（非 failed）就不再投第二次，
    helper 重启后账本还在，不会重复投递。
    """

    def __init__(self, path: str):
        self._path = path
        self._lock = threading.Lock()
        Path(path).parent.mkdir(parents=True, exist_ok=True)
        with self._connect() as db:
            db.execute(
                """
                CREATE TABLE IF NOT EXISTS deliveries (
                    envelope_id TEXT PRIMARY KEY,
                    turn_id TEXT NOT NULL,
                    body_hash TEXT NOT NULL,
                    state TEXT NOT NULL,
                    detail TEXT NOT NULL DEFAULT '',
                    created_at REAL NOT NULL,
                    updated_at REAL NOT NULL
                )
                """
            )

    def _connect(self) -> AbstractContextManager[sqlite3.Connection]:
        return sqlite_connection(self._path, timeout=10)

    def get(self, envelope_id: str) -> Optional[_DeliveryRecord]:
        with self._lock, self._connect() as db:
            row = db.execute(
                "SELECT envelope_id, turn_id, body_hash, state, detail FROM deliveries WHERE envelope_id=?",
                (envelope_id,),
            ).fetchone()
        if not row:
            return None
        return _DeliveryRecord(*row)

    def upsert(self, envelope_id: str, turn_id: str, body_hash: str, state: str, detail: str = "") -> None:
        now = time.time()
        with self._lock, self._connect() as db:
            db.execute(
                """
                INSERT INTO deliveries (envelope_id, turn_id, body_hash, state, detail, created_at, updated_at)
                VALUES (?,?,?,?,?,?,?)
                ON CONFLICT(envelope_id) DO UPDATE SET
                    turn_id=excluded.turn_id, state=excluded.state,
                    detail=excluded.detail, updated_at=excluded.updated_at
                """,
                (envelope_id, turn_id, body_hash, state, detail, now, now),
            )

    def update_state(self, envelope_id: str, state: str, detail: str = "") -> None:
        with self._lock, self._connect() as db:
            db.execute(
                "UPDATE deliveries SET state=?, detail=?, updated_at=? WHERE envelope_id=?",
                (state, detail, time.time(), envelope_id),
            )


# ---------------------------------------------------------------- 每个 delivery 的运行时状态

@dataclass
class _TurnState:
    envelope_id: str
    turn_id: str
    accepted: threading.Event          # 看到 isReplay:true 的 user 帧
    terminal_seen: threading.Event     # 看到 result 帧（= 终结事件已发出）
    state: ReceiptState = "processing"
    detail: str = ""
    interrupted: bool = False
    admitted_at: float | None = None  # first native isReplay observation (wall clock)
    submitted_at: float = 0.0
    last_event_at: float = 0.0
    pending_tool_ids: set[str] = field(default_factory=set)
    stalled_logged: bool = False
    control_command: str = ""
    compact_boundary: bool = False
    conversation_reset: bool = False


class ClaudeProtocolDriver(Driver):
    """通过 claude -p stream-json 管道驱动一个 AI 会话。"""

    def __init__(
        self,
        *,
        cmd: list[str] | None = None,
        cwd: str = "/home/ai-dev/p1-realcli-evidence/work",
        env: dict[str, str] | None = None,
        store_path: str = DEFAULT_STORE,
    ):
        self._cmd = claude_command(cmd)
        self._cwd = cwd
        self._env = env
        self._store = _DeliveryStore(store_path)
        self._stall_timeout = STALL_TIMEOUT   # 实例属性，conformance 可设短以验 STALLED 路径
        self._absolute_timeout = ABSOLUTE_TURN_TIMEOUT

        self._proc: Optional[subprocess.Popen] = None
        self._session_id = ""
        self._stop = threading.Event()
        self._write_lock = threading.Lock()      # 串行化 stdin 写（FIFO/exactly-once）
        self._turn_lock = threading.Lock()        # 一次只有一个 active turn

        # —— 常驻事件摄取 + 多消费者扇出（从一开始就避免单消费者耦合）——
        self._reader_thread: Optional[threading.Thread] = None
        self._consumers: list[queue.Queue] = []
        self._consumers_lock = threading.Lock()
        self._event_seq = 0
        self._frame_errors = 0
        self._history: list[SessionEvent] = []    # 供 events(since=) 重放（同进程内）
        self._history_lock = threading.Lock()

        # —— turn 归属：claude 管道是串行的，任一时刻至多一个 active turn ——
        from .busy_admission import BusyAdmission
        self._busy_admission = BusyAdmission()
        self._submission_started = {}
        self._write_started = None
        self._active: Optional[_TurnState] = None
        self._active_lock = threading.Lock()
        self._control_results = {}
        self._usage_started_at = time.time()
        self._usage_totals = {}
        self._usage_results = 0

    # ---------------------------------------------------------------- 能力（如实填）

    caps = Capabilities(
        protocol_ack=True,                      # isReplay ACK + result 帧
        replayable_events=False,                # 进程死流就没了，补不了断线期间的事件
        human_attach=False,                     # 管道 1:1 独占，人挂不上去
        interrupt=True,                         # control_request interrupt，实测有可观测副作用
        resumable=True,                         # 同进程内多轮上下文保持（实测）
        unattended=True,                        # 无需配对/登录
        session_survives_helper_restart=False,  # helper 死会话陪葬
        platforms=frozenset({"linux", "darwin", "windows"}),
    )

    # ---------------------------------------------------------------- 生命周期

    def start(self) -> None:
        if self._proc is not None and self._proc.poll() is None:
            return
        guard=getattr(self,"before_native_start",None)
        if callable(guard):guard()
        env = dict(os.environ)
        env.setdefault("IS_SANDBOX", "1")  # claude 以 root 跑 --dangerously-skip-permissions 需要,否则拒启动=僵尸
        if self._env:
            env.update(self._env)
        self._proc = subprocess.Popen(
            self._cmd,
            cwd=self._cwd,
            env=env,
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.DEVNULL,
            text=True,
            bufsize=1,
        )
        confirmed=getattr(self,"after_native_start",None)
        if callable(confirmed):confirmed()
        self._stop.clear()
        # 常驻后台读线程：一直读 stdout、更新状态、扇出。不依赖有人消费 events()。
        self._reader_thread = threading.Thread(target=self._read_loop, daemon=True)
        self._reader_thread.start()

    def abort_transport(self) -> None:
        """Kill before closing buffered stdin: close can wait on a stuck writer."""
        self._stop.set()
        proc = self._proc
        if proc is not None:
            if proc.poll() is None:
                proc.kill()
            proc.wait(timeout=2)
        reader = self._reader_thread
        if reader is not None and reader is not threading.current_thread():
            reader.join(timeout=2)
            if reader.is_alive():
                raise RuntimeError('Claude reader did not exit after process termination')

    def stop(self) -> None:
        self._stop.set()
        if self._proc is not None:
            try:
                self._proc.stdin.close()
            except Exception:
                pass
            try:
                self._proc.terminate()
                self._proc.wait(timeout=5)
            except Exception:
                try:
                    self._proc.kill()
                except Exception:
                    pass
        # 唤醒所有消费者
        with self._consumers_lock:
            for q in self._consumers:
                try:
                    q.put_nowait(None)
                except Exception:
                    pass

    def health(self) -> bool:
        # 以可观测状态取证：进程活着 + 读线程活着。reader 退出 ⇒ 立即 False（不假健康）。
        proc_ok = self._proc is not None and self._proc.poll() is None
        reader_ok = self._reader_thread is not None and self._reader_thread.is_alive()
        return proc_ok and reader_ok

    def submission_started(self, envelope_id):
        return self._submission_started.get(envelope_id)

    def transport_recovery_required(self, timeout):
        writing = self._write_started
        return not self.health() or (writing is not None and time.monotonic() - writing >= timeout)

    # ---------------------------------------------------------------- 投递

    feishu_image_input_ok = True
    feishu_frame_budget = CLAUDE_FRAME_BUDGET

    def _image_blocks(self, body: str, media):
        """Ordered base64 image blocks from the helper private cache only (B3).

        Bytes are re-read and re-hashed at submit time under the adapter read
        lease; the combined frame is budget-checked before any turn state is
        created, never split across turns to bypass the limit.
        """
        from .feishu_media import sha256_hex, MAX_IMAGE_BYTES
        blocks = []
        for item in media:
            path = str(item.get("path") or "")
            root = str(item.get("cache_root") or "")
            if not path or not root:
                return None, "media_path_invalid"
            real = os.path.realpath(path)
            root_real = os.path.realpath(root)
            if not real.startswith(root_real + os.sep) or not os.path.isfile(real):
                return None, "media_path_invalid"
            try:
                with open(real, "rb") as handle:
                    data = handle.read(MAX_IMAGE_BYTES + 1)
            except OSError:
                return None, "media_path_invalid"
            if len(data) > MAX_IMAGE_BYTES or sha256_hex(data) != str(item.get("sha256") or ""):
                return None, "media_integrity_mismatch"
            media_type = str(item.get("media_type") or "")
            if media_type not in ("image/png", "image/jpeg"):
                return None, "media_format_invalid"
            blocks.append({"type": "image", "source": {
                "type": "base64", "media_type": media_type,
                "data": base64.b64encode(data).decode("ascii")}})
        content = [{"type": "text", "text": body}] + blocks
        if len(json.dumps(content, ensure_ascii=False).encode("utf-8")) > CLAUDE_FRAME_BUDGET:
            return None, "frame_budget_exceeded"
        return blocks, ""

    def deliver_control(self, envelope_id: str, body: str) -> DeliveryReceipt:
        from .helper_control import command_name
        if not command_name(body):
            raise ValueError("unsupported control command")
        return self.deliver(envelope_id, body.strip(), _control=True)

    def control_result(self, envelope_id):
        return self._control_results.get(envelope_id)

    def usage_summary(self):
        with self._active_lock:
            return {"since_epoch": self._usage_started_at, "result_frames": self._usage_results,
                    "tokens": dict(self._usage_totals), "scope": "current helper pipe-driver instance ordinary and control native result frames, including error terminals; missing usage is not inferred; not account quota"}

    def deliver(self, envelope_id: str, body: str, *, media=None, _control=False) -> DeliveryReceipt:
        if not self.health():
            self.start()

        from .feishu_media import logical_body_hash
        body_hash = logical_body_hash(body, media)

        # 幂等：已投过且非 failed ⇒ 直接返回已知状态（跨 helper 重启也成立）
        existing = self._store.get(envelope_id)
        if media and existing is not None and existing.body_hash and existing.body_hash != body_hash:
            return DeliveryReceipt(
                id=envelope_id, state="failed", source="pipe",
                detail="media_swap_rejected: logical digest mismatch for same delivery",
            )
        if existing is not None and existing.state != "failed":
            return DeliveryReceipt(
                id=envelope_id, state=self._coerce_state(existing.state), source="pipe",
                detail=f"idempotent hit: turn={existing.turn_id} state={existing.state}",
            )

        # 串行化：claude 管道一次只处理一个 turn。**实测**快速连发多帧会串味
        # （AAA/BBB/CCC → BBB 那轮答成 CCC），和 codex turn 合并同类。
        # 所以必须【串行到 turn 完成】：投下一条前，等上一个 turn 的 result 帧。
        with self._turn_lock:
            with self._active_lock:
                prev = self._active
            if prev is not None and prev.envelope_id != envelope_id and not prev.terminal_seen.is_set():
                self._busy_admission.waiting(envelope_id)
                while not prev.terminal_seen.is_set() and not self._stop.is_set():
                    if self._busy_admission.cancelled(envelope_id) or not self.health():
                        return DeliveryReceipt(id=envelope_id, state="unknown", source="pipe", detail="busy wait cancelled or transport lost; no submission")
                    self._stop.wait(.05)
                if self._stop.is_set():
                    return DeliveryReceipt(id=envelope_id,state="unknown",source="pipe",detail="transport aborted while waiting for previous turn")

            if not self._busy_admission.before_submit(envelope_id):
                return DeliveryReceipt(id=envelope_id, state="unknown", source="pipe", detail="busy wait cancelled; no submission")

            rules_check=getattr(self,"before_business_input",None)
            if callable(rules_check):rules_check()

            image_blocks = []
            if media:
                image_blocks, media_error = self._image_blocks(body, media)
                if media_error:
                    self._store.upsert(envelope_id, "", body_hash, "failed", media_error)
                    return DeliveryReceipt(id=envelope_id, state="failed", source="pipe", detail=media_error)

            turn_id = uuid.uuid4().hex
            ts = _TurnState(
                envelope_id=envelope_id, turn_id=turn_id,
                accepted=threading.Event(), terminal_seen=threading.Event(),
                control_command=body if _control else "",
            )
            ts.submitted_at = time.monotonic()
            with self._active_lock:
                self._active = ts
            self._store.upsert(envelope_id, turn_id, body_hash, "processing", "sent")

            frame = {
                "type": "user",
                "message": {"role": "user", "content": [{"type": "text", "text": body}] + image_blocks},
            }
            try:
                with self._write_lock:
                    assert self._proc is not None and self._proc.stdin is not None
                    self._submission_started.setdefault(envelope_id, time.monotonic())
                    self._write_started = time.monotonic()
                    try:
                        self._proc.stdin.write(json.dumps(frame, ensure_ascii=False) + "\n")
                        self._proc.stdin.flush()
                    finally:
                        self._write_started = None
            except Exception as exc:
                self._store.update_state(envelope_id, "failed", f"stdin write failed: {exc}")
                return DeliveryReceipt(id=envelope_id, state="failed", source="pipe", detail=str(exc))

            if _control:
                # Writing is not admission. Only the subsequent native result
                # establishes completion; ordinary message ACK rules stay intact.
                return self.poll_receipt(envelope_id)

            # 等 isReplay ACK（协议级送达确认）
            accept_deadline = time.monotonic() + TURN_ACCEPT_TIMEOUT
            while not ts.accepted.is_set() and not self._stop.is_set() and time.monotonic() < accept_deadline:
                ts.accepted.wait(min(0.05, max(0, accept_deadline - time.monotonic())))
            if self._stop.is_set():
                return DeliveryReceipt(id=envelope_id, state="unknown", source="pipe", detail="transport aborted; admission unknown")
            if ts.accepted.is_set():
                self._store.update_state(envelope_id, "accepted", "isReplay ack")
                return DeliveryReceipt(
                    id=envelope_id, state="accepted", source="pipe",
                    detail=f"isReplay ack, turn={turn_id}",
                )
            # 没等到 ACK ⇒ unknown（不谎报成功；L3 会走超时逻辑）
            self._store.update_state(envelope_id, "processing", "no isReplay ack yet")
            return DeliveryReceipt(
                id=envelope_id, state="processing", source="pipe",
                detail=f"submitted, awaiting ack, turn={turn_id}",
            )

    def poll_receipt(self, envelope_id: str) -> DeliveryReceipt:
        rec = self._store.get(envelope_id)
        if rec is None:
            return DeliveryReceipt(id=envelope_id, state="unknown", source="pipe", detail="no record")
        if rec.state == "failed":
            return DeliveryReceipt(id=envelope_id, state="failed", source="pipe", detail=rec.detail)

        # 找 active turn（可能已切走）
        with self._active_lock:
            active = self._active
        is_active = active is not None and active.envelope_id == envelope_id

        if is_active and active is not None:
            if active.interrupted:
                self._store.update_state(envelope_id, "failed", "interrupted")
                return DeliveryReceipt(id=envelope_id, state="failed", source="pipe", detail="turn interrupted")
            # 契约 v3 的 done 语义：协议 done + 终结事件(result 帧)已发出，才算 done
            if active.terminal_seen.is_set():
                self._store.update_state(envelope_id, "done", "result frame drained")
                return DeliveryReceipt(id=envelope_id, state="done", source="pipe", detail="result drained")
            # 两级闸门：增量事件刷新空闲计时；总时长另受绝对上限约束。
            now = time.monotonic()
            total_elapsed = now - (active.submitted_at or now)
            idle_elapsed = now - (active.last_event_at or active.submitted_at or now)
            if total_elapsed > self._absolute_timeout:
                active.stalled_logged = True
                detail = f"absolute turn timeout after {total_elapsed:.0f}s (limit {self._absolute_timeout:.0f}s)"
                log.warning("[delivery][ABSOLUTE_TIMEOUT] id=%s total_elapsed=%.0fs; turn exceeded hard limit",
                            envelope_id, total_elapsed)
                self._store.update_state(envelope_id, "failed", detail)
                return DeliveryReceipt(id=envelope_id, state="failed", source="pipe",
                                       detail=f"[ABSOLUTE_TIMEOUT] total runtime {total_elapsed:.0f}s")
            if not active.pending_tool_ids and idle_elapsed > self._stall_timeout:
                if not active.stalled_logged:
                    active.stalled_logged = True
                    log.warning("[delivery][STALLED] id=%s idle_elapsed=%.0fs no progress event; "
                                "turn appears hung", envelope_id, idle_elapsed)
                self._store.update_state(envelope_id, "failed", f"idle stalled after {idle_elapsed:.0f}s")
                return DeliveryReceipt(id=envelope_id, state="failed", source="pipe",
                                       detail=f"[STALLED] no progress event for {idle_elapsed:.0f}s")
            if active.accepted.is_set():
                return DeliveryReceipt(id=envelope_id, state="processing", source="pipe",
                                       detail="accepted, draining events")
            return DeliveryReceipt(id=envelope_id, state="processing", source="pipe", detail="submitted")

        # 不是 active（turn 已结束并切走）⇒ ledger 里的终态就是结论
        return DeliveryReceipt(id=envelope_id, state=self._coerce_state(rec.state), source="pipe", detail=rec.detail)

    # ---------------------------------------------------------------- 事件流（多消费者扇出）

    def events(self, since: str | None = None) -> Iterator[SessionEvent]:
        q: queue.Queue = queue.Queue(maxsize=FANOUT_QUEUE_MAX)
        # 先补历史（同进程内的 replay；replayable_events=False，跨重启补不了，如实）
        if since is not None:
            try:
                start_seq = int(since)
            except ValueError:
                start_seq = 0
            with self._history_lock:
                backlog = [e for e in self._history if int(e.cursor or "0") > start_seq]
            for e in backlog:
                yield e
        with self._consumers_lock:
            self._consumers.append(q)
        try:
            while not self._stop.is_set():
                try:
                    item = q.get(timeout=0.5)
                except queue.Empty:
                    continue
                if item is None:
                    break
                yield item
        finally:
            with self._consumers_lock:
                if q in self._consumers:
                    self._consumers.remove(q)

    # ---------------------------------------------------------------- 人机通道

    def interrupt(self) -> bool:
        """control_request interrupt。可观测副作用: result 帧 subtype=error_during_execution。"""
        with self._active_lock:
            active = self._active
        if active is None:
            return False
        return self.interrupt_delivery(active.envelope_id, active.turn_id)

    def interrupt_delivery(self, envelope_id: str, turn_id: str) -> bool:
        """Fail closed unless the serial pipe is executing this exact delivery/turn."""
        with self._active_lock:
            active = self._active
            if active is None or active.envelope_id != envelope_id or active.turn_id != turn_id:
                return False
        frame = {"type": "control_request", "request": {"subtype": "interrupt"}}
        try:
            with self._write_lock:
                assert self._proc is not None and self._proc.stdin is not None
                self._proc.stdin.write(json.dumps(frame) + "\n")
                self._proc.stdin.flush()
        except Exception as exc:
            log.warning("interrupt write failed: %s", exc)
            return False
        # 取证：等 result 帧 subtype=error_during_execution（被打断），不以"没报错"取证
        deadline = time.monotonic() + 10.0
        while time.monotonic() < deadline:
            if active.interrupted:
                return True
            if active.terminal_seen.is_set() and not active.interrupted:
                # turn 正常结束了（打断太晚）⇒ 保守返回 False，不谎报
                return False
            time.sleep(0.2)
        return False

    def human_input(self, data: bytes) -> None:
        # 人的输入走这里；外部消息走 deliver()，不碰这条路（P2 的解法）。
        if not data:
            return
        try:
            with self._write_lock:
                assert self._proc is not None and self._proc.stdin is not None
                self._proc.stdin.write(data.decode("utf-8", errors="replace"))
                self._proc.stdin.flush()
        except Exception as exc:
            log.warning("human_input write failed: %s", exc)

    def resize(self, rows: int, cols: int) -> None:
        # 管道无终端尺寸概念，no-op。
        return

    # ---------------------------------------------------------------- 内部：常驻读线程

    def _read_loop(self) -> None:
        assert self._proc is not None and self._proc.stdout is not None
        for line in self._proc.stdout:
            if self._stop.is_set():
                break
            line = line.strip()
            if not line:
                continue
            try:
                d = json.loads(line)
                self._handle_frame(d)
            except Exception as exc:
                # Isolate protocol frames, not the reader lifetime. Never log
                # payloads or exception text (both may contain private content).
                self._frame_errors += 1
                if self._frame_errors == 1 or self._frame_errors % 100 == 0:
                    log.warning("Claude frame rejected count=%d error_type=%s",
                                self._frame_errors, type(exc).__name__)
                continue
        # stdout 结束 ⇒ 进程退出。唤醒消费者。
        with self._consumers_lock:
            for q in self._consumers:
                try:
                    q.put_nowait(None)
                except Exception:
                    pass

    @staticmethod
    def _content_blocks(message):
        """Normalize native text/block variants; ignore unknown list members."""
        if not isinstance(message, dict):
            return []
        content = message.get("content", [])
        if isinstance(content, (str, dict)):
            content = [content]
        if not isinstance(content, list):
            return []
        return [({"type": "text", "text": item} if isinstance(item, str) else item)
                for item in content if isinstance(item, (str, dict))]

    def _handle_frame(self, d: dict) -> None:
        if not isinstance(d, dict):
            return
        t = d.get("type")
        with self._active_lock:
            active = self._active
        turn_id = active.turn_id if active else ""
        delivery_id = active.envelope_id if active else ""

        if active is not None and active.control_command:
            if t == "system" and d.get("subtype") == "compact_boundary":
                active.compact_boundary = True
            if t == "conversation_reset":
                active.conversation_reset = True

        if t == "system" and d.get("subtype") == "init":
            self._session_id = d.get("session_id", self._session_id)
            return

        if t == "user" and d.get("isReplay"):
            # 送达 ACK：claude 回吐了我们的 user 帧
            if active is not None and not active.control_command and not active.accepted.is_set():
                active.admitted_at = time.time()
                active.accepted.set()
            return

        if t == "user":
            # Claude stream-json sends tool results back as non-replay user frames.
            # A tool is in-flight from tool_use until its matching tool_result.
            for c in self._content_blocks(d.get("message")):
                if c.get("type") == "tool_result" and active is not None:
                    tool_use_id = c.get("tool_use_id", "")
                    if isinstance(tool_use_id, str) and tool_use_id:
                        active.pending_tool_ids.discard(tool_use_id)
                    active.last_event_at = time.monotonic()
                    active.stalled_logged = False
            return

        if t == "stream_event":
            # Partial chunks provide progress only. They never synthesize an
            # admission/terminal receipt or duplicate the final assistant text.
            if active is not None and (d.get("event") or {}).get("type") in ("message_start", "content_block_start", "content_block_delta", "content_block_stop", "message_delta", "message_stop"):
                active.last_event_at = time.monotonic()
                active.stalled_logged = False
            return

        if t == "assistant":
            for c in self._content_blocks(d.get("message")):
                if c.get("type") == "text" and isinstance(c.get("text"), str) and c["text"].strip():
                    if active is not None:
                        active.last_event_at = time.monotonic()
                        active.stalled_logged = False
                    self._emit(SessionEvent(
                        kind="assistant_text", text=c["text"], data={},
                        session_id=self._session_id, delivery_id=delivery_id, turn_id=turn_id,
                    ))
                elif c.get("type") == "tool_use":
                    if active is not None:
                        active.last_event_at = time.monotonic()
                        active.stalled_logged = False
                        tool_use_id = c.get("id", "")
                        if isinstance(tool_use_id, str) and tool_use_id:
                            active.pending_tool_ids.add(tool_use_id)
                    self._emit(SessionEvent(
                        kind="tool_call", text="", data={"name": c.get("name"), "input": c.get("input")},
                        session_id=self._session_id, delivery_id=delivery_id, turn_id=turn_id,
                    ))
            return

        if t == "result":
            if active is not None:
                # Driver-instance totals include ordinary and control terminals alike.
                with self._active_lock:
                    self._usage_results += 1
                    for key, value in (d.get("usage") or {}).items():
                        if isinstance(value, (int, float)) and not isinstance(value, bool) and value >= 0:
                            self._usage_totals[key] = self._usage_totals.get(key, 0) + value
                if active.control_command:
                    # This is an observed terminal, not a fabricated replay ACK.
                    active.admitted_at = time.time()
                    self._control_results[active.envelope_id] = {
                        "command": active.control_command, "result": str(d.get("result") or ""),
                        "subtype": str(d.get("subtype") or "unknown"),
                        "is_error": bool(d.get("is_error")) or str(d.get("subtype", "")).startswith("error_"),
                        "compact_boundary": active.compact_boundary,
                        "conversation_reset": active.conversation_reset,
                    }
            # 终结事件：这一轮结束。subtype=error_during_execution ⇒ 被打断。
            interrupted = d.get("subtype") == "error_during_execution" or (
                d.get("is_error") and "interrupt" in json.dumps(d).lower()
            )
            self._emit(SessionEvent(
                kind="state_change", text="", data={"change": "turn_completed", "subtype": d.get("subtype"),
                                                     "is_error": d.get("is_error"), "num_turns": d.get("num_turns"),
                                                     "cost_usd": d.get("total_cost_usd"),
                                                     "admitted_at": active.admitted_at if active else None,
                                                     "processed_at": time.time()},
                session_id=self._session_id, delivery_id=delivery_id, turn_id=turn_id,
            ))
            if active is not None:
                active.pending_tool_ids.clear()
                if interrupted:
                    active.interrupted = True
                    active.state = "failed"
                    self._store.update_state(active.envelope_id, "failed", "interrupted (error_during_execution)")
                elif d.get("is_error"):
                    active.state = "failed"
                    self._store.update_state(active.envelope_id, "failed", "result failed: " + str(d.get("subtype") or "error"))
                else:
                    active.state = "done"
                    self._store.update_state(active.envelope_id, "done", "result frame")
                active.terminal_seen.set()   # 终结事件已发出 ⇒ done 可以返回了（契约 v3）
                with self._active_lock:
                    if self._active is active:
                        self._active = None
            return

        if t == "control_response":
            return

    def _emit(self, ev: SessionEvent) -> None:
        self._event_seq += 1
        ev.cursor = str(self._event_seq)
        with self._history_lock:
            self._history.append(ev)
            if len(self._history) > 5000:
                self._history = self._history[-4000:]
        with self._consumers_lock:
            dead = []
            for q in self._consumers:
                try:
                    q.put_nowait(ev)
                except queue.Full:
                    dead.append(q)   # 慢消费者：不阻塞摄取（诚实的背压，宁丢慢消费者不卡全局）
            # 慢消费者留给它自己超时；这里不移除，避免误杀
            _ = dead

    # ---------------------------------------------------------------- helpers

    @staticmethod
    def _coerce_state(s: str) -> ReceiptState:
        if s in ("accepted", "queued", "processing", "done", "failed", "unknown"):
            return s  # type: ignore[return-value]
        return "unknown"
