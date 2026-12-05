"""Passive L05 input safety kernel; no network transport or CLI activation.

The runtime must provide a post-boot, authenticated binding. This library is
not a replacement for the L04 rules/first-injection authorization barrier.
Raw-key buffering follows the approved hard two-second timeout contract.
"""
from collections import OrderedDict
from dataclasses import dataclass
import hashlib
import threading


@dataclass(frozen=True)
class _LedgerDecision:
    state: str
    applied_seq: int


class InputLedger:
    def __init__(self, epoch, capacity=4096):
        if type(capacity) is not int or capacity < 1:
            raise ValueError('capacity')
        self._lock = threading.RLock()
        self._capacity = capacity
        self._epoch = None
        self.reset(epoch)

    def reset(self, epoch):
        with self._lock:
            if type(epoch) is not str or not epoch or epoch == self._epoch:
                raise ValueError('fresh_epoch_required')
            self._epoch = epoch
            self._rows = OrderedDict()
            self._last = self._applied = self._settled = 0

    def reserve(self, epoch, seq, payload):
        with self._lock:
            state = self._reserve(epoch, seq, payload)
            return _LedgerDecision(state, self._applied)

    def _reserve(self, epoch, seq, payload):
        if epoch != self._epoch:
            return 'stale_epoch'
        if type(seq) is not int or seq < 1 or type(payload) is not bytes:
            return 'invalid_input'
        digest = hashlib.sha256(payload).digest()
        if seq in self._rows:
            old, state = self._rows[seq]
            return state if old == digest else 'conflict'
        if seq <= self._last:
            return 'stale_seq'
        if seq != self._last + 1:
            return 'out_of_order'
        while len(self._rows) >= self._capacity:
            first, (_, state) = next(iter(self._rows.items()))
            if state not in ('applied', 'not_applied'):
                return 'receipt_limit'
            del self._rows[first]
        self._rows[seq] = (digest, 'prepared')
        self._last = seq
        return 'prepared'

    def claim_for_write(self, epoch, seq, payload):
        with self._lock:
            if (epoch != self._epoch or type(seq) is not int or
                    seq != self._settled + 1 or type(payload) is not bytes):
                return False
            row = self._rows.get(seq)
            if row != (hashlib.sha256(payload).digest(), 'prepared'):
                return False
            self._rows[seq] = (row[0], 'unknown')
            return True

    def confirm_applied(self, epoch, seq):
        with self._lock:
            if epoch != self._epoch or type(seq) is not int or seq != self._settled + 1:
                return False
            row = self._rows.get(seq)
            if row is None or row[1] != 'unknown':
                return False
            self._rows[seq] = (row[0], 'applied')
            self._advance()
            return True

    def _advance(self):
        while self._rows.get(self._settled + 1, (None, ''))[1] in ('applied', 'not_applied'):
            self._settled += 1
        # applied_seq never acknowledges a not-applied/unknown input as applied.
        while self._rows.get(self._applied + 1, (None, ''))[1] == 'applied':
            self._applied += 1

    def mark_not_applied(self, epoch, seq):
        with self._lock:
            if epoch != self._epoch or type(seq) is not int:
                return False
            row = self._rows.get(seq)
            if row is None or row[1] != 'prepared':
                return False
            self._rows[seq] = (row[0], 'not_applied')
            self._advance()
            return True

    @property
    def has_unknown(self):
        with self._lock:
            return any(state == 'unknown' for _, state in self._rows.values())

    @property
    def applied_seq(self):
        with self._lock:
            return self._applied

    @property
    def retained_receipts(self):
        with self._lock:
            return len(self._rows)


@dataclass(frozen=True)
class InputReceipt:
    epoch: str
    input_seq: int
    state: str
    applied_seq: int
    reason: str = ''


    def c1_result(self):
        messages = {
            'applied': '已应用。',
            'not_applied': '未应用，可由你决定重发。',
            'unknown': '未知，请先查看终端；勿自动重发。',
        }
        if self.state not in messages:
            raise ValueError('terminal_input_result_required')
        return {'epoch': self.epoch, 'input_seq': self.input_seq,
                'result': self.state, 'message': messages[self.state],
                'manual_resend_allowed': self.state == 'not_applied',
                'applied_seq': self.applied_seq}


@dataclass
class _RawInput:
    epoch: str
    seq: int
    digest: bytes
    payload: bytes | None
    state: str = 'held'
    reason: str = ''
    applied_seq: int = 0


class LiteTerminalInput:
    """Reuse a CLI adapter's actual coordinator and physical write lock.

    write_unlocked consumes exact bytes and must not reacquire write_lock or
    select a different live child while writing. new_connection serializes
    writer replacement with I/O. This class never calls adapter.start().
    """
    MAX_INPUT_BYTES = 32 * 1024
    MAX_SEQUENCE = (1 << 53) - 1
    RAW_HOLD_SECONDS = 2.0
    RAW_BUFFER_BYTES = 4096
    RAW_FINAL = frozenset(('applied', 'not_applied', 'unknown'))

    def __init__(self, adapter, *, raw_key_enabled=False, receipt_capacity=4096,
                 clock=None, schedule=None):
        from .injection_safety import InjectionCoordinator
        if not isinstance(adapter.injection_safety, InjectionCoordinator):
            raise TypeError('coordinator_required')
        if type(raw_key_enabled) is not bool:
            raise TypeError('raw_mode_boolean_required')
        if type(receipt_capacity) is not int or receipt_capacity < 1:
            raise ValueError('receipt_capacity')
        self.adapter = adapter
        self.coordinator = adapter.injection_safety
        self.write_lock = adapter.write_lock
        self.raw_key_enabled = raw_key_enabled
        self._capacity = receipt_capacity
        self._writer = self._ledger = None
        self._epoch = ''
        self._ready = self._snapshot_ready = False
        self._last_control_seq = 0
        import time
        self._clock = clock or time.monotonic
        self._schedule = schedule or self._timer
        self._raw_records = OrderedDict()
        self._raw_pending = OrderedDict()
        self._raw_bytes = 0
        self._raw_inflight = None
        self._raw_deadline = self._raw_timer = None
        self._raw_timer_generation = 0
        self._raw_refusing = False

    @staticmethod
    def _timer(delay, callback):
        timer = threading.Timer(delay, callback)
        timer.daemon = True
        timer.start()
        return timer

    def _same_binding(self):
        return (self.adapter.injection_safety is self.coordinator and
                self.adapter.write_lock is self.write_lock)

    @property
    def epoch(self):
        with self.coordinator.condition:
            return self._epoch if self._ready else ''

    @property
    def connected(self):
        with self.coordinator.condition:
            return bool(self._ready and self.coordinator.bound and
                        self.coordinator.connected and self.coordinator.epoch == self._epoch and
                        self._same_binding())

    def new_connection(self, write_unlocked=None, *, boot_ready=False):
        # This local flag is supplied by the future L04 assembly, never by a
        # browser request. No production caller is wired in this checkpoint.
        with self.write_lock:
            with self.coordinator.condition:
                self._close_raw_locked('connection_changed')
                self.coordinator.disconnect()
                self._raw_refusing = False
                self._ready = self._snapshot_ready = False
                self._writer = self._ledger = None
                self._epoch = ''
                if boot_ready is not True or not callable(write_unlocked) or not self._same_binding():
                    return None
                self.coordinator.connect()
                self._epoch = self.coordinator.epoch
                self._ledger = InputLedger(self._epoch, self._capacity)
                self._writer = write_unlocked
                self._last_control_seq = 0
                # Unknown external activity must take the original prepare
                # barrier, never the offline/fast-grant compatibility path.
                self.coordinator.view_active = True
                self._ready = True
                self.coordinator.emit('available', '')
                return self._epoch

    def disconnect(self):
        # Do not wait for the physical lock before invalidating an unclaimed
        # grant. An already claimed write remains unknown, on its old writer.
        with self.coordinator.condition:
            self._close_raw_locked('connection_lost')
            self.coordinator.disconnect()
            self._ready = self._snapshot_ready = False

    def _reply(self, epoch, seq, state, reason=''):
        with self.coordinator.condition:
            matched = self._ledger is not None and type(epoch) is str and epoch == self._epoch
            safe_seq = seq if type(seq) is int and 0 < seq <= self.MAX_SEQUENCE else 0
            return InputReceipt(self._epoch if matched else '', safe_seq, state,
                                self._ledger.applied_seq if matched else 0, reason)

    def receive_control(self, frame):
        if type(frame) is not dict:
            return False
        frame = dict(frame)
        seq, stage = frame.get('control_seq'), frame.get('stage')
        if (type(frame.get('epoch')) is not str or type(seq) is not int or not 0 < seq <= self.MAX_SEQUENCE or
                stage not in ('grant', 'abort', 'view_state')):
            return False
        if stage == 'view_state':
            if (type(frame.get('active')) is not bool or type(frame.get('version')) is not int or
                    not 0 < frame['version'] <= self.MAX_SEQUENCE):
                return False
        elif type(frame.get('transaction')) is not str or not 0 < len(frame['transaction']) <= 128:
            return False
        with self.coordinator.condition:
            if (not self.connected or frame.get('epoch') != self._epoch or
                    seq <= self._last_control_seq):
                return False
            if stage != 'view_state' and seq != self._last_control_seq + 1:
                self.disconnect()
                return False
            if not self.coordinator.receive(frame):
                return False
            self._last_control_seq = seq
            if stage == 'view_state':
                self._snapshot_ready = True
            return True

    def pop_safety_events(self, limit=32):
        import queue
        if type(limit) is not int or not 0 < limit <= 32:
            return ()
        with self.coordinator.condition:
            if not self.connected:
                return ()
            result = []
            for _ in range(limit):
                try:
                    event = self.coordinator.events.get_nowait()
                except queue.Empty:
                    break
                if event.get('data', {}).get('epoch') == self._epoch:
                    result.append(event)
            return tuple(result)

    def apply_human_input(self, epoch, seq, payload, *, raw=False):
        if (type(epoch) is not str or type(seq) is not int or not 0 < seq <= self.MAX_SEQUENCE or
                type(payload) is not bytes or not 0 < len(payload) <= self.MAX_INPUT_BYTES or
                type(raw) is not bool):
            return self._reply(epoch, seq, 'invalid_input')
        if raw:
            if not self.raw_key_enabled:
                return self._reply(epoch, seq, 'raw_mode_disabled')
            return self._accept_raw(epoch, seq, payload)
        with self.write_lock:
            with self.coordinator.condition:
                if not self._same_binding():
                    return self._reply(epoch, seq, 'binding_changed')
                if not self.connected or not self._snapshot_ready:
                    return self._reply(epoch, seq, 'not_ready')
                if epoch != self._epoch:
                    return self._reply(epoch, seq, 'stale_epoch')
                decision = self._ledger.reserve(epoch, seq, b'\x00' + payload)
                if decision.state != 'prepared':
                    return self._reply(epoch, seq, decision.state)
                if self.coordinator.current is not None:
                    return self._reply(epoch, seq, 'deferred', 'injection_pending')
            # As in inject_text, probes run under the shared physical lock but
            # not the coordinator condition, so late activity can revoke grants.
            try:
                reason = self.adapter.input_safety_reason()
            except Exception:
                reason = 'input_unknown'
            if reason:
                known = reason if reason in ('draft', 'modal', 'input_unknown') else 'input_unknown'
                return self._reply(epoch, seq, 'deferred', known)
            with self.coordinator.condition:
                if not self._same_binding():
                    return self._reply(epoch, seq, 'binding_changed')
                if not self.connected or epoch != self._epoch:
                    return self._reply(epoch, seq, 'stale_epoch')
                if self.coordinator.current is not None:
                    return self._reply(epoch, seq, 'deferred', 'injection_pending')
                if not self._ledger.claim_for_write(epoch, seq, b'\x00' + payload):
                    return self._reply(epoch, seq, 'deferred', 'earlier_input_unconfirmed')
                writer = self._writer
            # Claim linearizes before a possible disconnect, exactly as the
            # original delivery claim does. The captured old writer cannot be
            # replaced until this same write_lock is released.
            try:
                writer(payload)
            except Exception:
                return self._reply(epoch, seq, 'unknown', 'write_unconfirmed')
            with self.coordinator.condition:
                if not self.connected or epoch != self._epoch:
                    return self._reply(epoch, seq, 'unknown', 'connection_changed_after_claim')
                self._ledger.confirm_applied(epoch, seq)
                return self._reply(epoch, seq, 'applied')

    @staticmethod
    def _raw_receipt(record):
        return InputReceipt(record.epoch, record.seq, record.state,
                            record.applied_seq, record.reason)

    def _finish_raw_locked(self, record, state, reason=''):
        if record.state in self.RAW_FINAL:
            return
        if record.state == 'writing' and state == 'not_applied':
            state = 'unknown'
        if self._ledger is not None and record.epoch == self._epoch:
            if state == 'not_applied':
                if not self._ledger.mark_not_applied(record.epoch, record.seq):
                    raise RuntimeError('raw_outcome_state_conflict')
            elif state == 'applied':
                if not self._ledger.confirm_applied(record.epoch, record.seq):
                    raise RuntimeError('raw_outcome_state_conflict')
            record.applied_seq = self._ledger.applied_seq
        if self._raw_pending.get(record.seq) is record:
            self._raw_pending.pop(record.seq)
            self._raw_bytes -= len(record.payload)
        record.payload = None
        record.state, record.reason = state, reason

    def _cancel_raw_timer_locked(self):
        self._raw_timer_generation += 1
        if self._raw_timer is not None:
            self._raw_timer.cancel()
        self._raw_timer = self._raw_deadline = None

    def _close_raw_locked(self, reason):
        self._raw_refusing = True
        for record in tuple(self._raw_pending.values()):
            self._finish_raw_locked(record, 'not_applied', reason)
        if self._raw_inflight is not None:
            self._finish_raw_locked(self._raw_inflight, 'unknown', reason)
        self._cancel_raw_timer_locked()
        self.coordinator.condition.notify_all()

    def _expire_raw_locked(self):
        if (self._raw_pending or self._raw_inflight is not None) and not self.connected:
            self._close_raw_locked('connection_changed')
            return
        if self._raw_deadline is not None and self._clock() >= self._raw_deadline:
            self._close_raw_locked('raw_hold_timeout')

    def _arm_raw_locked(self):
        if self._raw_deadline is not None:
            return
        self._raw_deadline = self._clock() + self.RAW_HOLD_SECONDS
        self._raw_timer_generation += 1
        generation, epoch = self._raw_timer_generation, self._epoch
        def expire():
            with self.coordinator.condition:
                if generation != self._raw_timer_generation or epoch != self._epoch:
                    return
                self._expire_raw_locked()
                # A scheduler may wake early; never discard the deadline.
                if self._raw_deadline is not None:
                    self._raw_timer = self._schedule(
                        max(0, self._raw_deadline - self._clock()), expire)
        self._raw_timer = self._schedule(self.RAW_HOLD_SECONDS, expire)

    def _accept_raw(self, epoch, seq, payload):
        with self.coordinator.condition:
            self._expire_raw_locked()
            record = self._raw_records.get((epoch, seq))
            if record is not None:
                if record.digest != hashlib.sha256(payload).digest():
                    return self._reply(epoch, seq, 'conflict')
                if record.state in self.RAW_FINAL:
                    return self._raw_receipt(record)
            else:
                if not self.connected or not self._snapshot_ready:
                    return self._reply(epoch, seq, 'not_ready')
                if epoch != self._epoch:
                    return self._reply(epoch, seq, 'stale_epoch')
                # Reserve a result slot before admitting bytes. Full outboxes
                # reject admission; accepted results are never silently evicted.
                if len(self._raw_records) >= self._capacity:
                    return self._reply(epoch, seq, 'receipt_limit')
                decision = self._ledger.reserve(epoch, seq, b'\x01' + payload)
                if decision.state != 'prepared':
                    return self._reply(epoch, seq, decision.state)
                record = _RawInput(epoch, seq, hashlib.sha256(payload).digest(), None)
                self._raw_records[(epoch, seq)] = record
                if self._raw_refusing:
                    self._finish_raw_locked(record, 'not_applied', 'raw_admission_closed')
                elif self._raw_bytes + len(payload) > self.RAW_BUFFER_BYTES:
                    self._raw_refusing = True
                    self._finish_raw_locked(record, 'not_applied', 'raw_buffer_limit')
                else:
                    record.payload = payload
                    self._raw_pending[seq] = record
                    self._raw_bytes += len(payload)
                    self._arm_raw_locked()
        self.flush_raw_input()
        with self.coordinator.condition:
            return self._raw_receipt(record)

    def flush_raw_input(self):
        """Future C1 driver pumps after finish/bounded poll, never after expiry.

        Nonblocking on the physical lock: admission and the independent timer
        remain responsive while the original CLI transaction owns that lock.
        """
        if not self.write_lock.acquire(blocking=False):
            return ()
        completed = []
        try:
            while True:
                with self.coordinator.condition:
                    self._expire_raw_locked()
                    if not self._raw_pending:
                        break
                    if not self.connected or not self._snapshot_ready:
                        self._close_raw_locked('connection_changed')
                        break
                    if self.coordinator.current is not None:
                        break
                    record = next(iter(self._raw_pending.values()))
                try:
                    reason = self.adapter.input_safety_reason()
                except Exception:
                    reason = 'input_unknown'
                with self.coordinator.condition:
                    self._expire_raw_locked()
                    if record.state != 'held':
                        break
                    if not self.connected or record.epoch != self._epoch:
                        self._close_raw_locked('connection_changed')
                        break
                    if reason or self.coordinator.current is not None:
                        break
                    payload = record.payload
                    if not self._ledger.claim_for_write(record.epoch, record.seq, b'\x01' + payload):
                        break
                    # Claim is the first-byte submission boundary, as in the
                    # original adapter. After this, zero bytes cannot be promised.
                    self._raw_pending.pop(record.seq)
                    self._raw_bytes -= len(payload)
                    record.payload = None
                    record.state = 'writing'
                    self._raw_inflight = record
                    writer = self._writer
                failed = True
                try:
                    writer(payload)
                    failed = False
                except Exception:
                    pass
                finally:
                    with self.coordinator.condition:
                        self._expire_raw_locked()
                        if failed or not self.connected or record.epoch != self._epoch:
                            self._finish_raw_locked(record, 'unknown', 'write_unconfirmed')
                            self._close_raw_locked('write_unconfirmed')
                        else:
                            self._finish_raw_locked(record, 'applied')
                        self._raw_inflight = None
                        if not self._raw_pending:
                            self._cancel_raw_timer_locked()
                        completed.append(self._raw_receipt(record))
        finally:
            self.write_lock.release()
        return tuple(completed)

    def raw_results(self, limit=32):
        if type(limit) is not int or limit < 1:
            return ()
        with self.coordinator.condition:
            self._expire_raw_locked()
            return tuple(self._raw_receipt(r) for r in self._raw_records.values()
                         if r.state in self.RAW_FINAL)[:min(limit, self._capacity)]

    def ack_raw_result(self, epoch, seq):
        if type(epoch) is not str or type(seq) is not int or not 0 < seq <= self.MAX_SEQUENCE:
            return False
        with self.coordinator.condition:
            record = self._raw_records.get((epoch, seq))
            if record is None or record.state not in self.RAW_FINAL:
                return False
            del self._raw_records[(epoch, seq)]
            return True

    def resume_raw_input(self):
        """Explicit user decision after viewing returns; never called by retry."""
        with self.coordinator.condition:
            if (not self.raw_key_enabled or not self.connected or not self._snapshot_ready
                    or self._raw_pending or self._raw_inflight is not None
                    or self._ledger.has_unknown or len(self._raw_records) >= self._capacity):
                return False
            self._raw_refusing = False
            return True
