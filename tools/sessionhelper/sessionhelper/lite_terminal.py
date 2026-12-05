"""Passive L05 input safety kernel; no network transport or CLI activation.

The runtime must provide a post-boot, authenticated binding. This library is
not a replacement for the L04 rules/first-injection authorization barrier.
Raw-key buffering remains unavailable pending its approved timeout contract.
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
            self._last = self._applied = 0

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
            if state != 'applied':
                return 'receipt_limit'
            del self._rows[first]
        self._rows[seq] = (digest, 'prepared')
        self._last = seq
        return 'prepared'

    def claim_for_write(self, epoch, seq, payload):
        with self._lock:
            if (epoch != self._epoch or type(seq) is not int or
                    seq != self._applied + 1 or type(payload) is not bytes):
                return False
            row = self._rows.get(seq)
            if row != (hashlib.sha256(payload).digest(), 'prepared'):
                return False
            self._rows[seq] = (row[0], 'unknown')
            return True

    def confirm_applied(self, epoch, seq):
        with self._lock:
            if epoch != self._epoch or type(seq) is not int or seq != self._applied + 1:
                return False
            row = self._rows.get(seq)
            if row is None or row[1] != 'unknown':
                return False
            self._rows[seq] = (row[0], 'applied')
            self._applied = seq
            return True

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


class LiteTerminalInput:
    """Reuse a CLI adapter's actual coordinator and physical write lock.

    write_unlocked consumes exact bytes and must not reacquire write_lock or
    select a different live child while writing. new_connection serializes
    writer replacement with I/O. This class never calls adapter.start().
    """
    MAX_INPUT_BYTES = 32 * 1024
    MAX_SEQUENCE = (1 << 53) - 1

    def __init__(self, adapter, *, raw_key_enabled=False, receipt_capacity=4096):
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
                self.coordinator.disconnect()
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
            state = 'raw_policy_pending' if self.raw_key_enabled else 'raw_mode_disabled'
            return self._reply(epoch, seq, state)
        with self.write_lock:
            with self.coordinator.condition:
                if not self._same_binding():
                    return self._reply(epoch, seq, 'binding_changed')
                if not self.connected or not self._snapshot_ready:
                    return self._reply(epoch, seq, 'not_ready')
                if epoch != self._epoch:
                    return self._reply(epoch, seq, 'stale_epoch')
                decision = self._ledger.reserve(epoch, seq, payload)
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
                if not self._ledger.claim_for_write(epoch, seq, payload):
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
