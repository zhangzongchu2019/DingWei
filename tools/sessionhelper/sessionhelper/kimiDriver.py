"""Kimi Code headless stream-JSON driver.

Each delivery uses a new headless process and resumes the exact session ID
reported by the preceding turn. The local ledger prevents a repeated envelope
from starting a second process. Kimi Code does not provide a prompt admission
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


class KimiProtocolDriver:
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

    def __init__(self, *, store_path: str, cwd: str, binary: str, node: str, wrapper: str, model: str, base_url: str):
        self.store_path = store_path
        self.cwd = cwd
        self.binary = binary
        self.node = node
        self.wrapper = wrapper
        self.model = model
        self.base_url = base_url
        self._lock = threading.RLock()
        self._changed = threading.Condition(self._lock)
        self._events: list[SessionEvent] = []
        self._control_results: dict[str, dict] = {}
        self._active_id = ""
        self._proc: subprocess.Popen | None = None
        self._started = False
        Path(store_path).parent.mkdir(parents=True, exist_ok=True)
        with connection(store_path) as db:
            db.execute("CREATE TABLE IF NOT EXISTS kimi_deliveries (id TEXT PRIMARY KEY, body_hash TEXT NOT NULL, turn_id TEXT NOT NULL, state TEXT NOT NULL, detail TEXT NOT NULL, session_id TEXT NOT NULL DEFAULT '')")
            db.execute("CREATE TABLE IF NOT EXISTS kimi_meta (key TEXT PRIMARY KEY, value TEXT NOT NULL)")

    def _binary(self) -> str | None:
        return shutil.which(self.binary) if os.path.basename(self.binary) == self.binary else (self.binary if os.access(self.binary, os.X_OK) else None)

    def start(self) -> None:
        if not self._binary() or not os.access(self.node, os.X_OK) or not os.path.isfile(self.wrapper):
            raise FileNotFoundError("Kimi Code CLI, Node, or stdin wrapper unavailable")
        if not os.path.isdir(self.cwd):
            raise FileNotFoundError(self.cwd)
        if not self.model or not self.base_url or not os.environ.get("KIMI_API_KEY"):
            raise RuntimeError("Kimi model, endpoint, or API key unavailable")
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
        return self._started and self._binary() is not None and os.access(self.node, os.X_OK) and os.path.isfile(self.wrapper) and os.path.isdir(self.cwd)

    def _row(self, ident: str):
        with connection(self.store_path) as db:
            return db.execute("SELECT body_hash, turn_id, state, detail FROM kimi_deliveries WHERE id=?", (ident,)).fetchone()

    def _update(self, ident: str, state: str, detail: str, session_id: str = "") -> None:
        with connection(self.store_path) as db:
            db.execute("UPDATE kimi_deliveries SET state=?, detail=?, session_id=CASE WHEN ?='' THEN session_id ELSE ? END WHERE id=?", (state, detail, session_id, session_id, ident))
            if session_id:
                db.execute("INSERT INTO kimi_meta(key,value) VALUES ('session_id',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", (session_id,))

    def _session_id(self) -> str:
        with connection(self.store_path) as db:
            row = db.execute("SELECT value FROM kimi_meta WHERE key='session_id'").fetchone()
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
                return DeliveryReceipt(envelope_id, "failed", "pipe", "Kimi Code binary or workdir unavailable")
            if self._active_id:
                return DeliveryReceipt(envelope_id, "queued", "local_queue", "previous Kimi turn active")
            turn_id = str(uuid.uuid4())
            argv = [self.node, self.wrapper]
            prior_session = self._session_id()
            if prior_session:
                argv += ["--session", prior_session]
            env = os.environ.copy()
            env.update(SH_KIMI_BIN=self._binary(), KIMI_MODEL_NAME=self.model,
                       KIMI_MODEL_API_KEY=env["KIMI_API_KEY"], KIMI_MODEL_BASE_URL=self.base_url,
                       KIMI_CODE_HOME=env.get("KIMI_CODE_HOME") or os.path.join(os.path.expanduser("~"), ".kimi-code"),
                       KIMI_CODE_TRUST_WORKSPACE="1", KIMI_DISABLE_TELEMETRY="1")
            with connection(self.store_path) as db:
                db.execute("INSERT INTO kimi_deliveries(id,body_hash,turn_id,state,detail) VALUES (?,?,?,?,?)", (envelope_id, digest, turn_id, "processing", f"submitted locally turn={turn_id}"))
            try:
                proc = subprocess.Popen(argv, cwd=self.cwd, env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, bufsize=1)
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
            threading.Thread(target=self._consume, args=(envelope_id, turn_id, proc), daemon=True, name="kimi-stream-json").start()
            return DeliveryReceipt(envelope_id, "processing", "pipe", f"submitted locally turn={turn_id}")

    def deliver_control(self, envelope_id: str, name: str) -> DeliveryReceipt:
        return DeliveryReceipt(envelope_id, "failed", "pipe", f"{name} requires interactive Kimi control protocol")

    def control_result(self, envelope_id: str) -> dict:
        return self._control_results.get(envelope_id, {})

    def _emit(self, event: SessionEvent) -> None:
        with self._changed:
            event.cursor = str(len(self._events) + 1)
            self._events.append(event)
            self._changed.notify_all()

    def _consume(self, ident: str, turn_id: str, proc: subprocess.Popen) -> None:
        session_id = ""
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
                if frame.get("type") == "session.resume_hint":
                    session_id = str(frame.get("session_id") or "")
                if frame.get("role") == "assistant":
                    for call in frame.get("tool_calls") or []:
                        function = call.get("function") or {}
                        raw = function.get("arguments") or "{}"
                        try:
                            arguments = json.loads(raw) if isinstance(raw, str) else raw
                        except json.JSONDecodeError:
                            arguments = {"raw_arguments": raw}
                        if not isinstance(arguments, dict):
                            arguments = {"value": arguments}
                        data = {"name": function.get("name") or "Tool", "input": arguments,
                                "tool_call_id": call.get("id") or ""}
                        self._emit(SessionEvent("tool_call", json.dumps(data, ensure_ascii=False), data=data,
                                                session_id=session_id, delivery_id=ident, turn_id=turn_id))
                    if frame.get("content"):
                        self._emit(SessionEvent("assistant_text", str(frame["content"]),
                                                session_id=session_id, delivery_id=ident, turn_id=turn_id))
                elif frame.get("role") == "tool":
                    data = {"tool_call_id": frame.get("tool_call_id") or "", "content": frame.get("content") or ""}
                    self._emit(SessionEvent("tool_result", "", data=data,
                                            session_id=session_id, delivery_id=ident, turn_id=turn_id))
            code = proc.wait(timeout=10)
            ok = code == 0 and bool(session_id)
            detail = ("turn completed" if ok else f"Kimi process exit={code}; resume hint={'present' if session_id else 'missing'}") + f" turn={turn_id}"
            self._emit(SessionEvent("state_change" if ok else "error", detail,
                                    {"change": "turn_completed" if ok else "turn_failed"},
                                    session_id=session_id, delivery_id=ident, turn_id=turn_id))
            self._update(ident, "done" if ok else "failed", detail, session_id)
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
        raise RuntimeError("Kimi headless driver has no interactive stdin")

    def resize(self, rows: int, cols: int) -> None:
        pass
