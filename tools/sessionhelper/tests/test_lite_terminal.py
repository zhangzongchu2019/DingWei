import contextlib
import io
import threading
import unittest

from sessionhelper.lite_terminal import InputLedger


class LedgerTests(unittest.TestCase):
    def test_unknown_enter_never_reclaimed(self):
        ledger = InputLedger('e')
        ledger.reserve('e', 1, b'\r')
        self.assertTrue(ledger.claim_for_write('e', 1, b'\r'))
        self.assertEqual(ledger.reserve('e', 1, b'\r').state, 'unknown')
        self.assertFalse(ledger.claim_for_write('e', 1, b'\r'), 'L05_UNKNOWN_ENTER_NO_REPLAY')
        self.assertEqual(ledger.applied_seq, 0)
        ledger.reserve('e', 2, b'x')
        self.assertFalse(ledger.claim_for_write('e', 2, b'x'), 'L05_ACK_CANNOT_SKIP_UNKNOWN')

    def test_epoch_change_invalidates_late_results(self):
        ledger = InputLedger('old')
        ledger.reserve('old', 1, b'x')
        ledger.claim_for_write('old', 1, b'x')
        ledger.reset('new')
        self.assertFalse(ledger.confirm_applied('old', 1))
        self.assertEqual(ledger.reserve('old', 1, b'x').state, 'stale_epoch')
        self.assertEqual(ledger.applied_seq, 0)
        with self.assertRaises(ValueError): ledger.reset('new')

    def test_payload_hash_checked_at_claim(self):
        ledger = InputLedger('e')
        ledger.reserve('e', 1, b'first')
        self.assertEqual(ledger.reserve('e', 1, b'second').state, 'conflict')
        self.assertFalse(ledger.claim_for_write('e', 1, b'second'), 'L05_SEQ_BODY_IMMUTABLE')
        self.assertTrue(ledger.claim_for_write('e', 1, b'first'))

    def test_bounded_history_never_replays_evicted_seq(self):
        ledger = InputLedger('e', capacity=4)
        for seq in range(1, 100):
            ledger.reserve('e', seq, b'x')
            self.assertTrue(ledger.claim_for_write('e', seq, b'x'))
            self.assertTrue(ledger.confirm_applied('e', seq))
            self.assertLessEqual(ledger.retained_receipts, 4)
        self.assertEqual(ledger.reserve('e', 1, b'changed').state, 'stale_seq')
        self.assertFalse(ledger.claim_for_write('e', 1, b'x'))

    def test_pending_not_evicted_and_gaps_not_acknowledged(self):
        ledger = InputLedger('e', capacity=2)
        self.assertEqual(ledger.reserve('e', 2, b'x').state, 'out_of_order')
        ledger.reserve('e', 1, b'a')
        ledger.reserve('e', 2, b'b')
        self.assertEqual(ledger.reserve('e', 3, b'c').state, 'receipt_limit')
        self.assertEqual(ledger.reserve('e', 1, b'a').state, 'prepared')
        self.assertFalse(ledger.confirm_applied('e', 1))

    def test_concurrent_claim_cas_one_winner(self):
        ledger = InputLedger('e')
        ledger.reserve('e', 1, b'\r')
        start = threading.Barrier(5)
        results = []
        def claim():
            start.wait()
            results.append(ledger.claim_for_write('e', 1, b'\r'))
        threads = [threading.Thread(target=claim) for _ in range(4)]
        for thread in threads: thread.start()
        start.wait()
        for thread in threads: thread.join()
        self.assertEqual(sum(results), 1, 'L05_INPUT_CLAIM_CAS_ONE')

    def test_invalid_sequence_never_reserves_or_claims(self):
        ledger = InputLedger('e')
        for seq in [True, False, 0, -1, 1.0, '1']:
            self.assertEqual(ledger.reserve('e', seq, b'x').state, 'invalid_input')
            self.assertFalse(ledger.claim_for_write('e', seq, b'x'))
            self.assertFalse(ledger.confirm_applied('e', seq))
        self.assertEqual(ledger.retained_receipts, 0)


from sessionhelper.cli import CLIAdapter
from sessionhelper.injection_safety import InjectionCoordinator, InjectionHeld
from sessionhelper.lite_terminal import LiteTerminalInput


class RecordingLock:
    def __init__(self):
        self.lock = threading.Lock()
        self.contended = threading.Event()

    def acquire(self, blocking=True):
        if self.lock.locked():
            self.contended.set()
        return self.lock.acquire(blocking)

    def release(self):
        self.lock.release()

    def __enter__(self):
        self.acquire()
        return self

    def __exit__(self, *args):
        self.lock.release()


class FakeChild:
    def __init__(self):
        self.parts = []
        self.on_send = None

    def send(self, data):
        data = data.encode() if isinstance(data, str) else data
        self.parts.append(data)
        if self.on_send:
            self.on_send(data)


class BoundKernelTests(unittest.TestCase):
    def make(self, raw=False):
        # Real original inject_text, with only the physical CLI replaced.
        adapter = CLIAdapter.__new__(CLIAdapter)
        adapter.injection_safety = InjectionCoordinator()
        adapter.write_lock = RecordingLock()
        adapter.child = FakeChild()
        adapter.launch_mode = 'pty'
        adapter.prepare_input_text = lambda value: value
        adapter.submit_enter = lambda: adapter.child.send('\r')
        adapter.wait_for_web_idle = lambda: None
        adapter.before_business_input = lambda: None
        adapter.input_safety_reason = lambda: ''
        adapter.note_safety_wait = lambda reason: None
        adapter.injection_source = 'synthetic-delivery'
        adapter.safety_wait_started = 0
        adapter.start = lambda: self.fail('L05_KERNEL_MUST_NOT_START_CLI')
        kernel = LiteTerminalInput(adapter, raw_key_enabled=raw)
        return adapter, kernel

    def ready(self, adapter, kernel, writer=None):
        epoch = kernel.new_connection(writer or adapter.child.send, boot_ready=True)
        events = kernel.pop_safety_events()
        self.assertEqual([x['data']['stage'] for x in events], ['available'])
        self.assertTrue(kernel.receive_control({'stage':'view_state', 'epoch':epoch,
                                              'control_seq':1, 'version':1, 'active':False}))
        return epoch

    def thread(self, fn):
        result, errors = [], []
        def target():
            try:
                result.append(fn())
            except BaseException as exc:
                errors.append(exc)
        thread = threading.Thread(target=target)
        thread.start()
        return thread, result, errors

    def finish_thread(self, item):
        thread, result, errors = item
        thread.join(3)
        self.assertFalse(thread.is_alive(), 'L05_FIXTURE_THREAD_JOIN')
        return result, errors

    def test_passive_and_boot_not_ready_never_borrows_none_authority(self):
        adapter, kernel = self.make()
        self.assertIsNone(adapter.injection_safety.begin())
        self.assertTrue(adapter.injection_safety.authorized(None))
        self.assertEqual(kernel.apply_human_input('', 1, b'\r').state, 'not_ready',
                         'L05_UNBOUND_NONE_NOT_C1_AUTHORITY')
        self.assertIsNone(kernel.new_connection(adapter.child.send))
        self.assertEqual(kernel.apply_human_input('', 1, b'\r').state, 'not_ready')
        self.assertEqual(adapter.child.parts, [])

    def test_first_activity_snapshot_required(self):
        adapter, kernel = self.make()
        epoch = kernel.new_connection(adapter.child.send, boot_ready=True)
        self.assertTrue(adapter.injection_safety.view_active)
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'x').state, 'not_ready',
                         'L05_UNKNOWN_ACTIVITY_NOT_FAST_PERMISSION')
        self.assertEqual(adapter.child.parts, [])

    def test_duplicate_and_changed_body_have_one_physical_write(self):
        adapter, kernel = self.make()
        epoch = self.ready(adapter, kernel)
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'one\r').state, 'applied')
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'one\r').state, 'applied')
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'two\r').state, 'conflict')
        self.assertEqual(adapter.child.parts, [b'one\r'], 'L05_INPUT_ONE_PHYSICAL_WRITE')
        self.assertEqual(kernel.apply_human_input(epoch, 3, b'gap').state, 'out_of_order')

    def test_unknown_partial_write_no_replay_or_error_body(self):
        adapter, kernel = self.make()
        def partial(payload):
            adapter.child.parts.append(payload[:1])
            raise OSError('SYNTHETIC_PRIVATE_ERROR')
        epoch = self.ready(adapter, kernel, partial)
        out, err = io.StringIO(), io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            first = kernel.apply_human_input(epoch, 1, b'private\r')
            repeated = kernel.apply_human_input(epoch, 1, b'private\r')
            later = kernel.apply_human_input(epoch, 2, b'later\r')
        self.assertEqual((first.state, repeated.state), ('unknown','unknown'))
        self.assertEqual(later.state, 'deferred')
        self.assertEqual(first.applied_seq, 0)
        self.assertEqual(adapter.child.parts, [b'p'], 'L05_UNKNOWN_NO_TRANSPARENT_ENTER_REPLAY')
        self.assertNotIn('PRIVATE_ERROR', repr(first)+out.getvalue()+err.getvalue())
        self.assertNotIn('private', repr(first))

    def test_reconnect_rejects_old_input_without_translating_epoch(self):
        adapter, kernel = self.make()
        old = self.ready(adapter, kernel)
        new_parts = []
        new = self.ready(adapter, kernel, new_parts.append)
        self.assertNotEqual(old, new)
        receipt = kernel.apply_human_input(old, 1, b'old\r')
        self.assertEqual(receipt.state, 'stale_epoch')
        self.assertEqual(receipt.epoch, '')
        self.assertEqual(new_parts, [], 'L05_OLD_EPOCH_NOT_SENT_TO_NEW_INSTANCE')
        self.assertEqual(kernel.apply_human_input(new, 1, b'new\r').state, 'applied')
        self.assertEqual(new_parts, [b'new\r'])

    def test_disconnect_during_probe_writes_zero(self):
        adapter, kernel = self.make()
        epoch = self.ready(adapter, kernel)
        def probe():
            kernel.disconnect()
            return ''
        adapter.input_safety_reason = probe
        receipt = kernel.apply_human_input(epoch, 1, b'x\r')
        self.assertEqual(receipt.state, 'stale_epoch')
        self.assertEqual(adapter.child.parts, [], 'L05_PROBE_TO_FIRST_BYTE_RECHECK')

    def test_adapter_binding_replacement_is_not_silently_adopted(self):
        adapter, kernel = self.make()
        epoch = self.ready(adapter, kernel)
        def probe():
            adapter.write_lock = threading.Lock()
            return ''
        adapter.input_safety_reason = probe
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'x').state, 'binding_changed')
        self.assertEqual(adapter.child.parts, [])

    def test_original_delivery_and_human_bytes_not_interleaved(self):
        adapter, kernel = self.make()
        epoch = self.ready(adapter, kernel)
        entered, release = threading.Event(), threading.Event()
        def on_send(data):
            if data == b'D':
                entered.set()
                if not release.wait(3): raise RuntimeError('fixture release')
        adapter.child.on_send = on_send
        delivery = self.thread(lambda: adapter.inject_text('D'))
        self.assertTrue(entered.wait(3))
        adapter.write_lock.contended.clear()
        human = self.thread(lambda: kernel.apply_human_input(epoch, 1, b'H\r'))
        try:
            self.assertTrue(adapter.write_lock.contended.wait(3))
            self.assertEqual(adapter.child.parts, [b'D'], 'L05_SHARED_WRITE_LOCK_REQUIRED')
        finally:
            release.set()
        _, delivery_errors = self.finish_thread(delivery)
        human_results, human_errors = self.finish_thread(human)
        self.assertEqual(delivery_errors+human_errors, [])
        if human_results[0].state == 'deferred':
            self.assertEqual(kernel.apply_human_input(epoch, 1, b'H\r').state, 'applied')
        self.assertEqual(adapter.child.parts, [b'D', b'\r', b'H\r'],
                         'L05_HUMAN_AND_DELIVERY_BYTES_NOT_INTERLEAVED')

    def test_original_modal_and_direct_draft_guards_remain(self):
        for reason in ('modal', 'draft'):
            with self.subTest(reason=reason):
                adapter, kernel = self.make()
                epoch = self.ready(adapter, kernel)
                adapter.input_safety_reason = lambda: reason
                self.assertEqual(kernel.apply_human_input(epoch, 1, b'H').state, 'deferred')
                with self.assertRaises(InjectionHeld): adapter.inject_text('D')
                self.assertEqual(adapter.child.parts, [], 'L05_MODAL_DRAFT_WRITES_ZERO')

    def test_control_late_active_revokes_original_fast_grant(self):
        adapter, kernel = self.make()
        epoch = self.ready(adapter, kernel)
        entered, release = threading.Event(), threading.Event()
        def probe():
            entered.set()
            if not release.wait(3): raise RuntimeError('fixture release')
            return ''
        adapter.input_safety_reason = probe
        delivery = self.thread(lambda: adapter.inject_text('D'))
        self.assertTrue(entered.wait(3))
        self.assertTrue(adapter.injection_safety.current['fast'])
        try:
            self.assertTrue(kernel.receive_control({'stage':'view_state','epoch':epoch,
                                                  'control_seq':2,'version':2,'active':True}))
        finally:
            release.set()
        _, errors = self.finish_thread(delivery)
        self.assertEqual(len(errors), 1)
        self.assertIsInstance(errors[0], InjectionHeld)
        self.assertEqual(adapter.child.parts, [], 'L05_LATE_ACTIVITY_REVOKES_GRANT')

    def test_control_grant_uses_original_prepare_and_finish_events(self):
        adapter, kernel = self.make()
        epoch = self.ready(adapter, kernel)
        self.assertTrue(kernel.receive_control({'stage':'view_state','epoch':epoch,
                                              'control_seq':2,'version':2,'active':True}))
        delivery = self.thread(lambda: adapter.inject_text('D'))
        # Wait on the original published event, not a condition notification
        # that begin() does not promise to emit when creating its transaction.
        events = [adapter.injection_safety.events.get(timeout=3)]
        self.assertEqual([e['data']['stage'] for e in events], ['prepare'])
        tx = events[0]['data']['transaction']
        grant = {'stage':'grant','epoch':epoch,'control_seq':3,'transaction':tx}
        self.assertTrue(kernel.receive_control(grant))
        self.assertFalse(kernel.receive_control(grant), 'L05_CONTROL_REPLAY_DROPPED')
        _, errors = self.finish_thread(delivery)
        self.assertEqual(errors, [])
        self.assertEqual(adapter.child.parts, [b'D', b'\r'])
        self.assertEqual([e['data']['stage'] for e in kernel.pop_safety_events()], ['commit'])

    def test_control_gap_closes_unknown_activity_but_full_snapshot_can_jump(self):
        adapter, kernel = self.make()
        epoch = self.ready(adapter, kernel)
        self.assertTrue(kernel.receive_control({'stage':'view_state','epoch':epoch,
                                              'control_seq':7,'version':4,'active':False}))
        self.assertTrue(kernel.connected)
        self.assertFalse(kernel.receive_control({'stage':'abort','epoch':epoch,
                                               'control_seq':9,'transaction':'not-current'}))
        self.assertFalse(kernel.connected, 'L05_CONTROL_GAP_NO_FAST_GUESS')
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'x').state, 'not_ready')
        self.assertEqual(adapter.child.parts, [])

    def test_rotation_waits_for_claimed_io_and_never_moves_old_bytes(self):
        adapter, kernel = self.make()
        entered, release = threading.Event(), threading.Event()
        old_parts, new_parts = [], []
        def old_writer(payload):
            entered.set()
            if not release.wait(3):
                raise RuntimeError('fixture release')
            old_parts.append(payload)
        old = self.ready(adapter, kernel, old_writer)
        writing = self.thread(lambda: kernel.apply_human_input(old, 1, b'old\r'))
        self.assertTrue(entered.wait(3))
        kernel.disconnect()
        adapter.write_lock.contended.clear()
        rotating = self.thread(lambda: kernel.new_connection(new_parts.append, boot_ready=True))
        try:
            self.assertTrue(adapter.write_lock.contended.wait(3),
                            'L05_WRITER_ROTATION_USES_PHYSICAL_LOCK')
            self.assertEqual(new_parts, [])
        finally:
            release.set()
        receipts, write_errors = self.finish_thread(writing)
        epochs, rotate_errors = self.finish_thread(rotating)
        self.assertEqual(write_errors+rotate_errors, [])
        self.assertEqual(receipts[0].state, 'unknown', 'L05_DISCONNECT_AFTER_CLAIM_NOT_APPLIED')
        self.assertEqual(old_parts, [b'old\r'])
        self.assertEqual(new_parts, [], 'L05_OLD_WRITE_NEVER_CHANGES_INSTANCE')
        self.assertNotEqual(epochs[0], old)
        self.assertTrue(kernel.receive_control({'stage':'view_state', 'epoch':epochs[0],
                                               'control_seq':1, 'version':1, 'active':False}))
        self.assertEqual(kernel.apply_human_input(old, 1, b'old\r').state, 'stale_epoch')
        self.assertEqual(kernel.apply_human_input(epochs[0], 1, b'new').state, 'applied')
        self.assertEqual(new_parts, [b'new'])

    def test_original_coordinator_rotation_invalidates_kernel_binding(self):
        adapter, kernel = self.make()
        old = self.ready(adapter, kernel)
        adapter.injection_safety.connect()
        self.assertNotEqual(adapter.injection_safety.epoch, old)
        self.assertFalse(kernel.connected, 'L05_ORIGINAL_COORDINATOR_EPOCH_MUST_MATCH_BINDING')

    def test_original_coordinator_rotation_writes_no_old_input(self):
        adapter, kernel = self.make()
        old = self.ready(adapter, kernel)
        adapter.injection_safety.connect()
        result = kernel.apply_human_input(old, 1, b'old\r')
        self.assertEqual(adapter.child.parts, [], 'L05_EXTERNAL_RECONNECT_OLD_INPUT_ZERO_BYTES')
        self.assertEqual(result.state, 'not_ready')

    def test_failed_boot_revokes_previous_binding_and_aborts_prepare(self):
        adapter, kernel = self.make()
        old = self.ready(adapter, kernel)
        self.assertIsNone(kernel.new_connection(adapter.child.send, boot_ready=False))
        self.assertFalse(kernel.connected)
        self.assertEqual(kernel.apply_human_input(old, 1, b'x').state, 'not_ready')
        self.assertEqual(adapter.child.parts, [], 'L05_FAILED_BOOT_NO_OLD_AUTHORITY')

    def test_probe_starting_delivery_defers_human_before_first_byte(self):
        adapter, kernel = self.make()
        epoch = self.ready(adapter, kernel)
        transaction = []
        def probe():
            transaction.append(adapter.injection_safety.begin())
            return ''
        adapter.input_safety_reason = probe
        result = kernel.apply_human_input(epoch, 1, b'x')
        self.assertEqual(result.state, 'deferred', 'L05_NEW_DELIVERY_DURING_PROBE_DEFERRED')
        self.assertEqual(result.reason, 'injection_pending')
        self.assertEqual(adapter.child.parts, [], 'L05_PENDING_DELIVERY_NO_HUMAN_BYTE')
        adapter.injection_safety.finish(transaction[0], False)

    def test_invalid_control_raw_and_input_limits_have_no_write(self):
        adapter, kernel = self.make()
        epoch = self.ready(adapter, kernel)
        for seq in (True, 1.0, 0, -1, 1<<54):
            self.assertFalse(kernel.receive_control({'stage':'view_state','epoch':epoch,
                                                   'control_seq':seq,'version':2,'active':False}))
            self.assertEqual(kernel.apply_human_input(epoch, seq, b'x').state, 'invalid_input')
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'').state, 'invalid_input')
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'x'*(32768+1)).state, 'invalid_input')
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'x', raw=True).state, 'raw_mode_disabled')
        self.assertEqual(adapter.child.parts, [], 'L05_RAW_DEFAULT_WRITES_ZERO')




class ManualClock:
    class Handle:
        def __init__(self, due, callback):
            self.due, self.callback = due, callback
            self.cancelled = self.fired = False
        def cancel(self):
            self.cancelled = True

    def __init__(self):
        self.now = 0.0
        self.handles = []

    def __call__(self):
        return self.now

    def schedule(self, delay, callback):
        handle = self.Handle(self.now + delay, callback)
        self.handles.append(handle)
        return handle

    def advance(self, duration):
        target = self.now + duration
        while True:
            due = [h for h in self.handles if not h.cancelled and not h.fired and h.due <= target]
            if not due:
                break
            handle = min(due, key=lambda h: h.due)
            self.now = handle.due
            handle.fired = True
            handle.callback()
        self.now = target


class RawKernelTests(unittest.TestCase):
    ready = BoundKernelTests.ready
    thread = BoundKernelTests.thread
    finish_thread = BoundKernelTests.finish_thread

    def make(self, capacity=4096, real_timer=False):
        adapter, _ = BoundKernelTests.make(self)
        clock = ManualClock()
        kwargs = {} if real_timer else {'clock': clock, 'schedule': clock.schedule}
        kernel = LiteTerminalInput(adapter, raw_key_enabled=True, receipt_capacity=capacity, **kwargs)
        self.addCleanup(kernel.disconnect)
        return adapter, kernel, clock

    def held(self, adapter, kernel):
        epoch = self.ready(adapter, kernel)
        tx = adapter.injection_safety.begin('synthetic-held-transaction')
        self.addCleanup(lambda: adapter.injection_safety.finish(tx, False))
        return epoch, tx

    def test_raw_enabled_single_write_and_closed_c1_results(self):
        adapter, kernel, clock = self.make()
        epoch = self.ready(adapter, kernel)
        result = kernel.apply_human_input(epoch, 1, b'x\r', raw=True)
        self.assertEqual(result.state, 'applied')
        self.assertEqual(result.c1_result()['result'], 'applied')
        self.assertFalse(result.c1_result()['manual_resend_allowed'])
        kernel.apply_human_input(epoch, 1, b'x\r', raw=True)
        self.assertEqual(adapter.child.parts, [b'x\r'], 'L05_RAW_AT_MOST_ONCE')
        for state in ('held', 'writing', 'deferred', 'not_ready'):
            from sessionhelper.lite_terminal import InputReceipt
            with self.assertRaises(ValueError):
                InputReceipt(epoch, 2, state, 1).c1_result()
        clock.advance(3)
        self.assertEqual(adapter.child.parts, [b'x\r'])

    def test_hard_two_seconds_and_no_expired_enter_replay(self):
        adapter, kernel, clock = self.make()
        epoch, tx = self.held(adapter, kernel)
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'old\r', raw=True).state, 'held')
        clock.advance(1.999)
        self.assertEqual(kernel.raw_results(), ())
        clock.advance(.001)
        result = kernel.raw_results()[0]
        self.assertEqual(result.state, 'not_applied', 'L05_RAW_HARD_2S_UNAPPLIED')
        self.assertEqual(result.c1_result()['message'], '未应用，可由你决定重发。')
        self.assertTrue(result.c1_result()['manual_resend_allowed'])
        self.assertEqual(kernel._raw_bytes, 0, 'L05_RAW_TIMEOUT_CLEARS_BYTES')
        adapter.injection_safety.finish(tx, True)
        kernel.flush_raw_input()
        clock.advance(5)
        kernel.apply_human_input(epoch, 1, b'old\r', raw=True)
        self.assertEqual(adapter.child.parts, [], 'L05_RAW_EXPIRED_ENTER_NEVER_REPLAYED')
        self.assertTrue(all(r.payload is None for r in kernel._raw_records.values()))

    def test_original_five_second_prepare_crosses_raw_deadline(self):
        from unittest import mock
        from types import SimpleNamespace
        import sessionhelper.injection_safety as safety
        adapter, kernel, clock = self.make()
        epoch = self.ready(adapter, kernel)
        kernel.receive_control({'stage':'view_state', 'epoch':epoch, 'control_seq':2,
                                'version':2, 'active':True})
        with mock.patch.object(safety, 'time', SimpleNamespace(monotonic=clock)):
            delivery = self.thread(lambda: adapter.inject_text('D'))
            try:
                prepare = adapter.injection_safety.events.get(timeout=3)
                with adapter.injection_safety.condition:
                    self.assertEqual(adapter.injection_safety.current['state'], 'waiting')
                self.assertEqual(prepare['data']['stage'], 'prepare')
                kernel.apply_human_input(epoch, 1, b'R\r', raw=True)
                clock.advance(2)
                self.assertEqual(kernel.raw_results()[0].state, 'not_applied',
                                 'L05_RAW_2S_WITH_ORIGINAL_BEGIN_5S')
                self.assertTrue(delivery[0].is_alive())
                clock.advance(2.999)
                self.assertTrue(kernel.receive_control({'stage':'grant','epoch':epoch,
                                'control_seq':3,'transaction':prepare['data']['transaction']}))
                _, errors = self.finish_thread(delivery)
                self.assertEqual(errors, [])
                kernel.flush_raw_input()
                self.assertEqual(adapter.child.parts, [b'D', b'\r'],
                                 'L05_RAW_EXPIRED_NOT_FLUSHED_AT_LATE_FINISH')
            finally:
                kernel.disconnect()
                self.finish_thread(delivery)

    def test_started_write_unknown_queued_keys_unapplied_and_late_success_stays_unknown(self):
        adapter, kernel, clock = self.make()
        entered, release = threading.Event(), threading.Event()
        def blocked(payload):
            adapter.child.parts.append(payload[:1])
            entered.set()
            if not release.wait(3):
                raise RuntimeError('fixture release')
        epoch = self.ready(adapter, kernel, blocked)
        writing = self.thread(lambda: kernel.apply_human_input(epoch, 1, b'first\r', raw=True))
        try:
            self.assertTrue(entered.wait(3))
            self.assertEqual(kernel.apply_human_input(epoch, 2, b'next\r', raw=True).state, 'held')
            clock.advance(2)
            results = {r.input_seq:r for r in kernel.raw_results()}
            self.assertEqual(results[1].state, 'unknown', 'L05_RAW_STARTED_TIMEOUT_IS_UNKNOWN')
            self.assertEqual(results[2].state, 'not_applied')
            self.assertEqual(results[1].c1_result()['message'], '未知，请先查看终端；勿自动重发。')
            self.assertFalse(results[1].c1_result()['manual_resend_allowed'])
            self.assertFalse(kernel.resume_raw_input())
        finally:
            release.set()
        replies, errors = self.finish_thread(writing)
        self.assertEqual(errors, [])
        self.assertEqual(replies[0].state, 'unknown', 'L05_RAW_LATE_SUCCESS_CANNOT_REWRITE_UNKNOWN')
        kernel.apply_human_input(epoch, 1, b'first\r', raw=True)
        kernel.flush_raw_input()
        self.assertEqual(adapter.child.parts, [b'f'], 'L05_RAW_UNKNOWN_NO_REPLAY')

    def test_original_physical_write_does_not_block_admission_timer_or_interleave(self):
        for expired in (False, True):
            with self.subTest(expired=expired):
                adapter, kernel, clock = self.make()
                epoch = self.ready(adapter, kernel)
                entered, release = threading.Event(), threading.Event()
                def send(data):
                    if data == b'D':
                        entered.set()
                        if not release.wait(3):
                            raise RuntimeError('fixture release')
                adapter.child.on_send = send
                delivery = self.thread(lambda: adapter.inject_text('D'))
                try:
                    self.assertTrue(entered.wait(3))
                    self.assertEqual(kernel.apply_human_input(epoch, 1, b'R\r', raw=True).state, 'held')
                    if expired:
                        clock.advance(2)
                        self.assertEqual(kernel.raw_results()[0].state, 'not_applied',
                                         'L05_RAW_TIMER_INDEPENDENT_OF_ORIGINAL_WRITE_LOCK')
                    self.assertEqual(adapter.child.parts, [b'D'])
                finally:
                    release.set()
                _, errors = self.finish_thread(delivery)
                self.assertEqual(errors, [])
                kernel.flush_raw_input()
                expected = [b'D', b'\r'] + ([] if expired else [b'R\r'])
                self.assertEqual(adapter.child.parts, expected, 'L05_RAW_AND_ORIGINAL_PHYSICAL_BYTES_SERIAL')

    def test_manual_resume_uses_new_seq_without_advancing_applied_over_unapplied(self):
        adapter, kernel, clock = self.make()
        epoch, tx = self.held(adapter, kernel)
        kernel.apply_human_input(epoch, 1, b'old\r', raw=True)
        clock.advance(2)
        adapter.injection_safety.finish(tx, True)
        self.assertEqual(kernel.apply_human_input(epoch, 2, b'refused', raw=True).state, 'not_applied')
        self.assertTrue(kernel.resume_raw_input())
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'old\r', raw=True).state, 'not_applied')
        result = kernel.apply_human_input(epoch, 3, b'user-decided', raw=True)
        self.assertEqual(result.state, 'applied')
        self.assertEqual(result.applied_seq, 0, 'L05_RAW_APPLIED_CURSOR_DOES_NOT_ACK_UNAPPLIED')
        self.assertEqual(adapter.child.parts, [b'user-decided'], 'L05_RAW_RESUME_NEVER_REPLAYS_OLD_KEYS')

    def test_finish_before_deadline_flushes_in_order(self):
        adapter, kernel, clock = self.make()
        epoch, tx = self.held(adapter, kernel)
        kernel.apply_human_input(epoch, 1, b'a', raw=True)
        kernel.apply_human_input(epoch, 2, b'b\r', raw=True)
        clock.advance(1)
        adapter.injection_safety.finish(tx, True)
        kernel.flush_raw_input()
        self.assertEqual([r.state for r in kernel.raw_results()], ['applied', 'applied'])
        self.assertEqual(adapter.child.parts, [b'a', b'b\r'], 'L05_RAW_ORDERED_FLUSH_BEFORE_DEADLINE')
        clock.advance(2)
        self.assertEqual([r.state for r in kernel.raw_results()], ['applied', 'applied'])

    def test_four_kib_limit_does_not_silently_discard_existing_keys(self):
        adapter, kernel, clock = self.make()
        epoch, tx = self.held(adapter, kernel)
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'x'*4096, raw=True).state, 'held')
        over = kernel.apply_human_input(epoch, 2, b'y', raw=True)
        self.assertEqual(over.state, 'not_applied', 'L05_RAW_MAX_4096_BYTES')
        self.assertEqual(over.reason, 'raw_buffer_limit')
        self.assertEqual(kernel._raw_bytes, 4096)
        clock.advance(2)
        self.assertEqual({r.input_seq:r.state for r in kernel.raw_results()}, {1:'not_applied',2:'not_applied'})
        self.assertEqual(adapter.child.parts, [])

    def test_result_backpressure_keeps_unacked_results(self):
        adapter, kernel, clock = self.make(capacity=2)
        epoch = self.ready(adapter, kernel)
        for seq in (1, 2):
            self.assertEqual(kernel.apply_human_input(epoch, seq, b'x', raw=True).state, 'applied')
        self.assertEqual(kernel.apply_human_input(epoch, 3, b'z', raw=True).state, 'receipt_limit')
        self.assertEqual(len(kernel.raw_results()), 2, 'L05_RAW_RESULTS_NOT_SILENTLY_EVICTED')
        self.assertFalse(kernel.ack_raw_result(epoch, True))
        self.assertTrue(kernel.ack_raw_result(epoch, 1))
        self.assertEqual(kernel.apply_human_input(epoch, 3, b'z', raw=True).state, 'applied')
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'x', raw=True).state, 'receipt_limit')
        self.assertTrue(kernel.ack_raw_result(epoch, 2))
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'x', raw=True).state, 'stale_seq')
        self.assertEqual(adapter.child.parts, [b'x',b'x',b'z'])

    def test_mode_is_immutable_for_same_seq(self):
        adapter, kernel, clock = self.make()
        epoch, tx = self.held(adapter, kernel)
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'x').state, 'deferred')
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'x', raw=True).state, 'conflict',
                         'L05_RAW_MODE_CHANGE_NOT_AUTHORITY')
        self.assertEqual(adapter.child.parts, [])

    def test_raw_probe_cannot_outlive_deadline_or_disconnect(self):
        for expire in (True, False):
            with self.subTest(expire=expire):
                adapter, kernel, clock = self.make()
                epoch = self.ready(adapter, kernel)
                def probe():
                    if expire:
                        clock.advance(2)
                    else:
                        kernel.disconnect()
                    return ''
                adapter.input_safety_reason = probe
                self.assertEqual(kernel.apply_human_input(epoch, 1, b'x', raw=True).state, 'not_applied')
                self.assertEqual(adapter.child.parts, [], 'L05_RAW_FIRST_BYTE_RECHECK_DEADLINE')

    def test_raw_keeps_original_modal_and_draft_guards(self):
        for reason in ('modal','draft'):
            with self.subTest(reason=reason):
                adapter, kernel, clock = self.make()
                epoch = self.ready(adapter, kernel)
                adapter.input_safety_reason = lambda: reason
                self.assertEqual(kernel.apply_human_input(epoch, 1, b'x', raw=True).state, 'held')
                clock.advance(2)
                self.assertEqual(kernel.raw_results()[0].state, 'not_applied')
                self.assertEqual(adapter.child.parts, [], 'L05_RAW_ORIGINAL_MODAL_DRAFT_GUARD')

    def test_disconnect_returns_old_results_without_moving_input_to_new_writer(self):
        adapter, kernel, clock = self.make()
        old, tx = self.held(adapter, kernel)
        kernel.apply_human_input(old, 1, b'old', raw=True)
        kernel.disconnect()
        new_parts = []
        new = self.ready(adapter, kernel, new_parts.append)
        self.assertEqual(kernel.apply_human_input(old, 1, b'old', raw=True).state, 'not_applied')
        self.assertEqual(kernel.apply_human_input(new, 1, b'new', raw=True).state, 'applied')
        results = {(r.epoch,r.input_seq):r.state for r in kernel.raw_results()}
        self.assertEqual(results, {(old,1):'not_applied',(new,1):'applied'})
        self.assertEqual(new_parts, [b'new'], 'L05_RAW_OLD_INSTANCE_KEYS_NEVER_REBOUND')

    def test_stale_timer_cannot_expire_new_connection(self):
        adapter, kernel, clock = self.make()
        old, tx = self.held(adapter, kernel)
        kernel.apply_human_input(old, 1, b'old', raw=True)
        stale_timer = clock.handles[-1]
        kernel.disconnect()
        new, new_tx = self.held(adapter, kernel)
        kernel.apply_human_input(new, 1, b'new', raw=True)
        stale_timer.callback()
        self.assertEqual(kernel._raw_records[(new,1)].state, 'held', 'L05_RAW_STALE_TIMER_FENCED')
        clock.advance(2)
        self.assertEqual(kernel._raw_records[(new,1)].state, 'not_applied')

    def test_real_timer_returns_held_keys_without_polling(self):
        adapter, kernel, _ = self.make(real_timer=True)
        epoch, tx = self.held(adapter, kernel)
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'x', raw=True).state, 'held')
        with adapter.injection_safety.condition:
            observed = adapter.injection_safety.condition.wait_for(
                lambda: kernel._raw_records[(epoch,1)].state == 'not_applied', 3)
        self.assertTrue(observed, 'L05_RAW_TIMER_EXPIRES_WITHOUT_POLL')
        self.assertEqual(adapter.child.parts, [])

    def test_partial_io_error_is_unknown_without_exception_text(self):
        adapter, kernel, clock = self.make()
        def partial(payload):
            adapter.child.parts.append(payload[:1])
            raise OSError('SYNTHETIC_PRIVATE_ERROR')
        epoch = self.ready(adapter, kernel, partial)
        out = io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(out):
            result = kernel.apply_human_input(epoch, 1, b'secret\r', raw=True)
        self.assertEqual(result.state, 'unknown')
        self.assertNotIn('PRIVATE_ERROR', repr(result)+out.getvalue())
        self.assertNotIn('secret', repr(result)+out.getvalue())
        self.assertEqual(kernel.apply_human_input(epoch, 1, b'secret\r', raw=True).state, 'unknown')
        self.assertEqual(adapter.child.parts, [b's'])


if __name__ == '__main__':
    unittest.main()
