"""DeepSeek Harness headless JSON 驱动；每次投递独占一个原生执行区间。"""
from __future__ import annotations

from collections import deque
from dataclasses import asdict
import fcntl
import json
import math
import os
from pathlib import Path
import selectors
import signal
import sqlite3
import subprocess
import tempfile
import threading
import time

from .contract import Capabilities, DeliveryReceipt, SessionEvent
from .config import env_get, env_snapshot


class DeepSeekHarnessDriver:
    caps = Capabilities(
        protocol_ack=True, replayable_events=True, human_attach=False,
        interrupt=True, resumable=True, unattended=True,
        session_survives_helper_restart=False, platforms=frozenset({"linux"}),
    )

    def __init__(self, *, store_path, cwd, cmd=None, timeout=1800, patch_path=None):
        self.cwd = str(Path(cwd).resolve())
        self.home = Path(env_get("DSH_HOME", str(Path.home() / ".dsh"))).resolve()
        self.cmd = list(cmd or ["dsh"])
        self.patch_path = patch_path
        self.timeout = max(.1, float(timeout))
        self._lock = threading.RLock()
        self._proc = None
        self._worker = None
        self._active = ""
        self._running = False
        self._cancel = threading.Event()
        self._owner = None
        self._events = deque(maxlen=10000)
        self._cursor = 0
        self._emitted = 0
        self.on_activity = lambda: None
        path = Path(store_path)
        path.parent.mkdir(parents=True, exist_ok=True)
        self._db = sqlite3.connect(path, check_same_thread=False, isolation_level=None)
        os.chmod(path, 0o600)
        self._db.row_factory = sqlite3.Row
        self._db.executescript("""
            PRAGMA journal_mode=WAL;
            PRAGMA synchronous=FULL;
            CREATE TABLE IF NOT EXISTS binding (key TEXT PRIMARY KEY, value TEXT NOT NULL);
            CREATE TABLE IF NOT EXISTS deliveries (
              id TEXT PRIMARY KEY, state TEXT NOT NULL, turn TEXT NOT NULL DEFAULT '',
              detail TEXT NOT NULL DEFAULT '', terminal_cursor INTEGER NOT NULL DEFAULT 0,
              started_at REAL, ended_at REAL);
            CREATE TABLE IF NOT EXISTS events (seq INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL);
        """)

    def start(self):
        with self._lock:
            if self._running:
                return
            self.home.mkdir(parents=True, exist_ok=True, mode=0o700)
            owner = (self.home / "sessionhelper-owner.lock").open("a+")
            os.chmod(owner.name, 0o600)
            try:
                fcntl.flock(owner, fcntl.LOCK_EX | fcntl.LOCK_NB)
                for key, value in (("cwd", self.cwd), ("home", str(self.home))):
                    old = self._binding(key)
                    if old and old != value:
                        raise RuntimeError("deepseek_binding_mismatch:" + key)
                    self._db.execute("INSERT OR IGNORE INTO binding VALUES (?,?)", (key, value))
                # 上次写出后崩溃的任务不能自动重放，也不能静默换新会话。
                self._db.execute("UPDATE deliveries SET state='unknown', detail='restart_after_submission' "
                                 "WHERE state IN ('submitted','processing')")
            except BaseException:
                owner.close()
                raise
            self._owner = owner
            self._running = True

    def _binding(self, key):
        row = self._db.execute("SELECT value FROM binding WHERE key=?", (key,)).fetchone()
        return row[0] if row else ""

    def health(self):
        return self._running

    healthy = health

    def stop(self):
        with self._lock:
            self._running = False
            self._cancel.set()
            worker = self._worker
        if worker and worker is not threading.current_thread():
            worker.join(5)
        with self._lock:
            if worker and worker.is_alive():
                raise RuntimeError("deepseek_child_not_reaped")
            if self._owner:
                self._owner.close()
                self._owner = None

    def deliver(self, envelope_id, body):
        with self._lock:
            if not self._running:
                self.start()
            if self._db.execute("SELECT 1 FROM deliveries WHERE id=?", (envelope_id,)).fetchone():
                return self.poll_receipt(envelope_id)
            if self._active or self._db.execute("SELECT 1 FROM deliveries WHERE state='unknown'").fetchone():
                return DeliveryReceipt(envelope_id, "failed", "protocol",
                                       "session_unavailable: previous delivery unresolved")
            self._db.execute("INSERT INTO deliveries(id,state) VALUES (?,'submitted')", (envelope_id,))
            self._active = envelope_id
            self._cancel.clear()
            self._worker = threading.Thread(target=self._run, args=(envelope_id, body), daemon=True)
            self._worker.start()
            return DeliveryReceipt(envelope_id, "processing", "protocol", "submitted")

    def poll_receipt(self, envelope_id):
        with self._lock:
            row = self._db.execute("SELECT * FROM deliveries WHERE id=?", (envelope_id,)).fetchone()
            if row is None:
                return DeliveryReceipt(envelope_id, "unknown", "protocol", "not_recorded")
            state = row["state"]
            if state == "submitted":
                state = "processing"
            if state in ("done", "failed") and row["terminal_cursor"] > self._emitted:
                return DeliveryReceipt(envelope_id, "processing", "protocol",
                                       "draining events" + (" turn=" + row["turn"] if row["turn"] else ""))
            detail = row["detail"]
            if row["turn"] and state in ("processing", "done", "failed"):
                detail += " turn=" + row["turn"]
            return DeliveryReceipt(envelope_id, state, "protocol", detail)

    def _emit(self, ident, kind, text="", data=None, *, notify=True):
        with self._lock:
            row = self._db.execute("SELECT turn FROM deliveries WHERE id=?", (ident,)).fetchone()
            event = SessionEvent(kind, text, data or {}, self._binding("session"),
                                 delivery_id=ident, turn_id=row[0] if row else "")
            cursor = self._db.execute("INSERT INTO events(payload) VALUES (?)",
                                      (json.dumps(asdict(event), ensure_ascii=False),)).lastrowid
        if notify:
            self.on_activity()
        return cursor

    def events(self, since=None):
        with self._lock:
            if since is not None:
                rows = self._db.execute("SELECT seq,payload FROM events WHERE seq>? ORDER BY seq",
                                        (int(since),)).fetchall()
                result = []
                for row in rows:
                    obj = json.loads(row["payload"])
                    obj["cursor"] = str(row["seq"])
                    result.append(SessionEvent(**obj))
            else:
                rows = self._db.execute("SELECT seq,payload FROM events WHERE seq>? ORDER BY seq LIMIT 256",
                                        (self._cursor,)).fetchall()
                for row in rows:
                    obj = json.loads(row["payload"])
                    obj["cursor"] = str(row["seq"])
                    self._events.append(SessionEvent(**obj))
                    self._cursor = row["seq"]
                result = list(self._events)
        for event in result:
            yield event
            with self._lock:
                self._emitted = max(self._emitted, int(event.cursor))

    def _parse(self, ident, event, context):
        if not isinstance(event, dict):
            raise ValueError("invalid_event_shape")
        kind = event.get("type")
        if kind == "session":
            sid = event.get("sessionId")
            if not isinstance(sid, str) or not sid or len(sid) > 512:
                raise ValueError("invalid_session_id")
            with self._lock:
                previous = self._binding("session")
                if previous and previous != sid:
                    raise ValueError("unexpected_session_change")
                # 在首个原生 session 事件即保存，后续失败也保留。
                self._db.execute("INSERT OR REPLACE INTO binding VALUES ('session',?)", (sid,))
            context["session"] = sid
        elif kind == "dingwei_native":
            if event.get('sessionId') != context.get('session'):
                return  # 子 Agent 的原生事件不属于本次根投递。
            stamp, turn = event.get('time'), event.get('turn')
            if (isinstance(stamp, bool) or not isinstance(stamp, (int, float))
                    or not math.isfinite(stamp) or stamp <= 0
                    or not isinstance(turn, (str, int)) or isinstance(turn, bool)):
                raise ValueError('invalid_native_event')
            stamp = stamp / 1000
            if stamp > time.time() + 1:
                raise ValueError('future_native_event')
            if stamp + .001 < context['submitted_at']:
                raise ValueError('stale_native_event')
            if event.get('phase') == 'turn/start':
                if not context.get('turn'):
                    context['turn'] = str(turn)
                    context['started_at'] = stamp
                    with self._lock:
                        self._db.execute("UPDATE deliveries SET state='processing',turn=?,detail='accepted',started_at=? WHERE id=?",
                                         (str(turn), stamp, ident))
                context['last_turn'] = str(turn)
                context.pop('ended_at', None)
                context.pop('native_reason', None)
            elif event.get('phase') == 'turn/end':
                if str(turn) != context.get('last_turn') or stamp < context.get('started_at', math.inf):
                    raise ValueError('native_interval_mismatch')
                context['ended_at'] = stamp
                context['native_reason'] = event.get('reason')
        elif kind == "status":
            phase = event.get("phase")
            turn = event.get("turn")
            # 原生旁路负责入场；投影事件只提供进度。
            self._emit(ident, "state_change", data={"change": "harness_" + str(phase),
                                                   "usage": event.get("usage")})
        elif kind == "tool_call":
            self._emit(ident, "tool_call", data={"name": event.get("tool"), "input": event.get("input"),
                                                "id": event.get("callId"), "truncated": event.get("truncated", False)})
        elif kind == "tool_result":
            self._emit(ident, "tool_call", data={"name": event.get("tool"), "id": event.get("callId"),
                                                "phase": "result", "result": event.get("result"),
                                                "error": event.get("error"), "status": event.get("status"),
                                                "truncated": event.get("truncated", False)})
        elif kind == "final":
            if event.get("sessionId") != context.get("session") or context.get("final") is not None:
                raise ValueError("invalid_final")
            context["final"] = event
        elif kind == "error":
            context["error"] = True
            self._emit(ident, "error", "DeepSeek Harness 执行出错；详情保存在本席运行记录。")
        # thinking 不转发；文本在 final 中完整输出一次，避免截断与重复。

    @staticmethod
    def _terminate(process):
        if process is None:
            return
        try:
            os.killpg(process.pid, signal.SIGTERM)
        except ProcessLookupError:
            pass
        try:
            process.wait(timeout=2)
        except subprocess.TimeoutExpired:
            pass
        # 父进程退出不代表工具子进程已退出；总是清理本次创建的进程组。
        try:
            os.killpg(process.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        process.wait(timeout=2)

    def _run(self, ident, body):
        context = {'submitted_at': time.time(),
                   'dispatch_context': getattr(self, 'reconcile_context', lambda _: None)(ident)}
        process = None
        status = None
        fault = ""
        try:
            with self._lock:
                sid = self._binding("session")
                owner_fd = self._owner.fileno()
            command = self.cmd + ["--profile", "headless"]
            if self.patch_path:
                command += ["--patch", self.patch_path]
            command += ["--json"]
            if sid:
                command += ["--session-id", sid]
            command += ["-"]
            env = dict(env_snapshot(), DSH_HOME=str(self.home))
            stderr_path = self.home / "sessionhelper-stderr.log"
            fd = os.open(stderr_path, os.O_WRONLY | os.O_APPEND | os.O_CREAT, 0o600)
            os.chmod(stderr_path, 0o600)
            with os.fdopen(fd, "ab") as errors, tempfile.TemporaryFile() as prompt:
                prompt.write(body.encode("utf-8")); prompt.seek(0)
                process = subprocess.Popen(command, stdin=prompt, stdout=subprocess.PIPE, stderr=errors,
                                           cwd=self.cwd, env=env, start_new_session=True,
                                           pass_fds=(owner_fd,))
                with self._lock:
                    self._proc = process
                deadline = time.monotonic() + self.timeout
                buffer = b""
                with selectors.DefaultSelector() as selector:
                    selector.register(process.stdout, selectors.EVENT_READ)
                    eof = False
                    while not eof:
                        if self._cancel.is_set() or time.monotonic() >= deadline:
                            fault = "interrupted" if self._cancel.is_set() else "timeout"
                            self._terminate(process)
                            break
                        for key, _ in selector.select(.1):
                            chunk = os.read(key.fd, 65536)
                            if not chunk:
                                eof = True
                                break
                            buffer += chunk
                            if len(buffer) > 16 * 1024 * 1024:
                                raise ValueError("event_too_large")
                            while b"\n" in buffer:
                                line, buffer = buffer.split(b"\n", 1)
                                if line.strip():
                                    self._parse(ident, json.loads(line), context)
                    if buffer.strip() and not fault:
                        self._parse(ident, json.loads(buffer), context)
                status = process.wait(timeout=3)
        except Exception as exc:
            fault = type(exc).__name__
            self._terminate(process)
        finally:
            # Headless 每轮结束后不保留工具后台进程；定时调度由平台负责。
            self._terminate(process)
            if process and process.stdout:
                process.stdout.close()
            final = context.get("final")
            reason = (final.get("reason") or {}) if isinstance(final, dict) else {}
            kind = reason.get("kind") if isinstance(reason, dict) else None
            native_complete = context.get('ended_at') is not None and context.get('native_reason') == reason
            if not fault and native_complete and kind == "completed" and status == 0 and not context.get("error"):
                state, detail, outcome = "done", "completed", "completed"
            elif not fault and native_complete and kind in ("error", "aborted", "interrupted"):
                outcome = "failed" if kind == "error" else "interrupted"
                state, detail = "failed", "turn failed: native_error" if outcome == "failed" else "interrupted (error_during_execution)"
            elif context.get("error") and not context.get("turn"):
                state, detail, outcome = "failed", "session_unavailable: harness startup failed", "failed"
            else:
                state, detail, outcome = "unknown", "harness_outcome_unknown:" + (fault or "missing_terminal"), "unknown"
            with self._lock:
                self._db.execute('BEGIN IMMEDIATE')
                try:
                    if isinstance(final, dict) and isinstance(final.get("text"), str) and final["text"]:
                        self._emit(ident, "assistant_text", final["text"], notify=False)
                    cursor = self._emit(ident, "state_change", data={
                        "change": "turn_completed" if outcome != "unknown" else "delivery_transport_unknown",
                        "status": outcome, "outcome": outcome, "reason": detail,
                        **({"admitted_at": context['started_at'], "processed_at": context['ended_at']}
                           if native_complete and outcome != 'unknown' else {}),
                        **({'native_evidence': {'client_id': ident, 'thread_id': context.get('session'),
                             'turn_id': context.get('turn'), 'context': context['dispatch_context']}}
                           if context['dispatch_context'] is not None else {}),
                    }, notify=False)
                    self._db.execute("UPDATE deliveries SET state=?,detail=?,terminal_cursor=?,ended_at=? WHERE id=?",
                                     (state, detail, cursor, context.get('ended_at') if native_complete else None, ident))
                    self._db.execute('COMMIT')
                except Exception:
                    self._db.execute('ROLLBACK')
                    self._db.execute("UPDATE deliveries SET state='unknown',detail='terminal_commit_failed' WHERE id=?", (ident,))
                self._active = ""
                self._proc = None
            self.on_activity()

    def native_admission_time(self, ident, turn):
        with self._lock:
            row = self._db.execute('SELECT started_at FROM deliveries WHERE id=? AND turn=?', (ident, turn)).fetchone()
            return row[0] if row else None

    def reject_terminal(self, ident):
        """Keep invalid ledger evidence quarantined across helper restarts."""
        with self._lock:
            self._db.execute("UPDATE deliveries SET state='unknown',detail='invalid_native_terminal' WHERE id=?", (ident,))

    def native_terminal_time(self, ident):
        with self._lock:
            row = self._db.execute('SELECT ended_at FROM deliveries WHERE id=?', (ident,)).fetchone()
            return row[0] if row else None

    def interrupt_delivery(self, envelope_id, turn_id):
        with self._lock:
            row = self._db.execute("SELECT turn FROM deliveries WHERE id=?", (envelope_id,)).fetchone()
            if self._active != envelope_id or not row or not turn_id or row[0] != turn_id:
                return False
            self._cancel.set()
            worker = self._worker
        worker.join(5)
        return not worker.is_alive()

    def interrupt(self):
        with self._lock:
            ident = self._active
            row = self._db.execute("SELECT turn FROM deliveries WHERE id=?", (ident,)).fetchone()
        return bool(row and self.interrupt_delivery(ident, row[0]))

    def human_input(self, data):
        raise RuntimeError("Use helper delivery queue for headless input")

    def resize(self, rows, cols):
        pass
