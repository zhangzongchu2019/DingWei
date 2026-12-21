"""Qwen Code headless stream-JSON driver.

Each delivery uses a new headless process and resumes the exact session ID
reported by the preceding turn. The local ledger prevents a repeated envelope
from starting a second process. Qwen Code does not provide a prompt admission
acknowledgement in this mode, so receipts explicitly use ``pipe`` provenance.
"""
from __future__ import annotations

import hashlib
import json
import os
import shutil
import subprocess
import threading
import uuid
from pathlib import Path
from typing import Iterator

from .contract import Capabilities, DeliveryReceipt, SessionEvent
from .sqlite_utils import connection


class QwenProtocolDriver:
    caps = Capabilities(
        protocol_ack=False,
        replayable_events=False,
        human_attach=False,
        interrupt=True,
        resumable=True,
        unattended=True,
        session_survives_helper_restart=False,
        platforms=frozenset({"linux", "darwin", "windows"}),
    )

    def __init__(self, *, store_path: str, cwd: str, binary: str = "qwen", model: str | None = None):
        self.store_path = store_path
        self.cwd = cwd
        self.binary = binary
        self.model = model
        self._lock = threading.RLock()
        self._changed = threading.Condition(self._lock)
        self._events: list[SessionEvent] = []
        self._control_results: dict[str, dict] = {}
        self._active_id = ""
        self._proc: subprocess.Popen | None = None
        self._started = False
        Path(store_path).parent.mkdir(parents=True, exist_ok=True)
        with connection(store_path) as db:
            db.execute("CREATE TABLE IF NOT EXISTS qwen_deliveries (id TEXT PRIMARY KEY, body_hash TEXT NOT NULL, turn_id TEXT NOT NULL, state TEXT NOT NULL, detail TEXT NOT NULL, session_id TEXT NOT NULL DEFAULT '')")
            db.execute("CREATE TABLE IF NOT EXISTS qwen_meta (key TEXT PRIMARY KEY, value TEXT NOT NULL)")

    def _binary(self) -> str | None:
        return shutil.which(self.binary) if os.path.basename(self.binary) == self.binary else (self.binary if os.access(self.binary, os.X_OK) else None)

    def start(self) -> None:
        if not self._binary():
            raise FileNotFoundError(self.binary)
        if not os.path.isdir(self.cwd):
            raise FileNotFoundError(self.cwd)
        self._started = True

    def stop(self) -> None:
        with self._lock:
            self._started = False
            proc = self._proc
        if proc is not None and proc.poll() is None:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait(timeout=5)
        with self._changed:
            self._changed.notify_all()

    def abort_transport(self) -> None:
        """Stop an unresolved local writer before the adapter replaces us."""
        with self._lock:
            proc = self._proc
        if proc is not None and proc.poll() is None:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait(timeout=5)

    def health(self) -> bool:
        return self._started and self._binary() is not None and os.path.isdir(self.cwd)

    def _row(self, ident: str):
        with connection(self.store_path) as db:
            return db.execute("SELECT body_hash, turn_id, state, detail FROM qwen_deliveries WHERE id=?", (ident,)).fetchone()

    def _update(self, ident: str, state: str, detail: str, session_id: str = "") -> None:
        with connection(self.store_path) as db:
            db.execute("UPDATE qwen_deliveries SET state=?, detail=?, session_id=CASE WHEN ?='' THEN session_id ELSE ? END WHERE id=?", (state, detail, session_id, session_id, ident))
            if session_id:
                db.execute("INSERT INTO qwen_meta(key,value) VALUES ('session_id',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", (session_id,))

    def _session_id(self) -> str:
        with connection(self.store_path) as db:
            row = db.execute("SELECT value FROM qwen_meta WHERE key='session_id'").fetchone()
        return row[0] if row else ""

    def deliver(self, envelope_id: str, body: str) -> DeliveryReceipt:
        digest = hashlib.sha256(body.encode()).hexdigest()
        with self._lock:
            row = self._row(envelope_id)
            if row:
                if row[0] != digest:
                    return DeliveryReceipt(envelope_id, "failed", "pipe", "envelope id reused with different body")
                return DeliveryReceipt(envelope_id, row[2], "pipe", row[3])
            if not self.health():
                return DeliveryReceipt(envelope_id, "failed", "pipe", "Qwen Code binary or workdir unavailable")
            if self._active_id:
                return DeliveryReceipt(envelope_id, "queued", "local_queue", "previous Qwen turn active")
            turn_id = str(uuid.uuid4())
            argv = [self._binary(), "--output-format", "stream-json", "--yolo"]
            if self.model:
                argv += ["--model", self.model]
            prior_session = self._session_id()
            if prior_session:
                argv += ["--resume", prior_session]
            with connection(self.store_path) as db:
                db.execute("INSERT INTO qwen_deliveries(id,body_hash,turn_id,state,detail) VALUES (?,?,?,?,?)", (envelope_id, digest, turn_id, "processing", f"submitted locally turn={turn_id}"))
            try:
                proc = subprocess.Popen(argv, cwd=self.cwd, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, bufsize=1)
                proc.stdin.write(body)
                proc.stdin.close()
            except Exception as exc:
                if 'proc' in locals():
                    proc.terminate()
                    proc.wait(timeout=5)
                    self._update(envelope_id, "unknown", f"stdin submission outcome unknown: {type(exc).__name__}; do not replay")
                else:
                    self._update(envelope_id, "failed", f"process launch failed: {type(exc).__name__}")
                return self.poll_receipt(envelope_id)
            self._proc = proc
            self._active_id = envelope_id
            threading.Thread(target=self._consume, args=(envelope_id, turn_id, proc), daemon=True, name="qwen-stream-json").start()
            return DeliveryReceipt(envelope_id, "processing", "pipe", f"submitted locally turn={turn_id}")

    def deliver_control(self, envelope_id: str, name: str) -> DeliveryReceipt:
        native = {"/compact": "/compress", "/usage": "/stats"}.get(name)
        if native is None:
            return DeliveryReceipt(envelope_id, "failed", "pipe", "unsupported Qwen control")
        return self.deliver(envelope_id, native)

    def control_result(self, envelope_id: str) -> dict:
        return self._control_results.get(envelope_id, {})

    def _emit(self, event: SessionEvent) -> None:
        with self._changed:
            event.cursor = str(len(self._events) + 1)
            self._events.append(event)
            self._changed.notify_all()

    def _consume(self, ident: str, turn_id: str, proc: subprocess.Popen) -> None:
        session_id = ""
        got_text = False
        terminal = None
        def read_stderr():
            for line in proc.stderr:
                pass

        stderr_thread = threading.Thread(target=read_stderr, daemon=True)
        stderr_thread.start()
        try:
            for line in proc.stdout:
                try:
                    frame = json.loads(line)
                except json.JSONDecodeError:
                    continue
                session_id = frame.get("session_id") or session_id
                if frame.get("type") in ("assistant", "user"):
                    for part in (frame.get("message") or {}).get("content", []):
                        if frame.get("type") == "assistant" and part.get("type") == "text" and part.get("text"):
                            got_text = True
                            self._emit(SessionEvent("assistant_text", part["text"], session_id=session_id, delivery_id=ident, turn_id=turn_id))
                        elif part.get("type") == "tool_use":
                            self._emit(SessionEvent("tool_call", json.dumps(part, ensure_ascii=False), data=dict(part), session_id=session_id, delivery_id=ident, turn_id=turn_id))
                        elif part.get("type") == "tool_result":
                            self._emit(SessionEvent("tool_result", json.dumps(part, ensure_ascii=False), data=dict(part), session_id=session_id, delivery_id=ident, turn_id=turn_id))
                elif frame.get("type") == "result":
                    terminal = frame
                    if not got_text and frame.get("result"):
                        self._emit(SessionEvent("assistant_text", str(frame["result"]), session_id=session_id, delivery_id=ident, turn_id=turn_id))
                    break
            if terminal is None:
                code = proc.wait(timeout=5)
                detail = f"result frame missing; exit={code}"
                self._emit(SessionEvent("error", detail, session_id=session_id, delivery_id=ident, turn_id=turn_id))
                self._update(ident, "failed", detail, session_id)
            else:
                reason = str(terminal.get("terminal_reason") or terminal.get("subtype") or "unknown")
                self._control_results[ident] = {"is_error": bool(terminal.get("is_error")), "result": str(terminal.get("result") or ""), "terminal_reason": reason}
                ok = not terminal.get("is_error") and reason in ("completed", "success")
                state = "done" if ok else "failed"
                detail = ("turn completed" if ok else f"result failed: {reason}") + f" turn={turn_id}"
                self._emit(SessionEvent("state_change" if ok else "error", detail, {"change": "turn_completed" if ok else "turn_failed", "terminal_reason": reason}, session_id=session_id, delivery_id=ident, turn_id=turn_id))
                self._update(ident, state, detail, session_id)
        except Exception as exc:
            detail = f"stream read failed: {type(exc).__name__}"
            self._emit(SessionEvent("error", detail, session_id=session_id, delivery_id=ident, turn_id=turn_id))
            self._update(ident, "failed", detail, session_id)
        finally:
            if proc.poll() is None:
                try:
                    proc.wait(timeout=10)
                except subprocess.TimeoutExpired:
                    proc.terminate()
                    proc.wait(timeout=5)
            stderr_thread.join(timeout=1)
            proc.stdout.close()
            proc.stderr.close()
            with self._changed:
                if self._proc is proc:
                    self._proc = None
                if self._active_id == ident:
                    self._active_id = ""
                self._changed.notify_all()

    def poll_receipt(self, envelope_id: str) -> DeliveryReceipt:
        row = self._row(envelope_id)
        if row is None:
            return DeliveryReceipt(envelope_id, "unknown", "pipe", "no local record")
        if row[2] == "processing" and self._active_id != envelope_id:
            return DeliveryReceipt(envelope_id, "unknown", "pipe", "previous process outcome unknown; do not replay")
        return DeliveryReceipt(envelope_id, row[2], "pipe", row[3])

    def events(self, since: str | None = None) -> Iterator[SessionEvent]:
        index = int(since or 0)
        while self._started:
            with self._changed:
                if index >= len(self._events):
                    self._changed.wait(timeout=1)
                    continue
                event = self._events[index]
                index += 1
            yield event

    def interrupt(self) -> bool:
        with self._lock:
            proc = self._proc
        if proc is None or proc.poll() is not None:
            return False
        proc.terminate()
        try:
            proc.wait(timeout=5)
            return True
        except subprocess.TimeoutExpired:
            return False

    def interrupt_delivery(self, envelope_id: str, turn_id: str) -> bool:
        with self._lock:
            row = self._row(envelope_id)
            if self._active_id != envelope_id or row is None or row[1] != turn_id:
                return False
        return self.interrupt()

    def human_input(self, data: bytes) -> None:
        raise RuntimeError("Qwen headless driver has no interactive stdin")

    def resize(self, rows: int, cols: int) -> None:
        pass
