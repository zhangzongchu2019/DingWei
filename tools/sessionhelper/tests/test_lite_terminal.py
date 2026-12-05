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

    def __enter__(self):
        if self.lock.locked():
            self.contended.set()
        self.lock.acquire()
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
        adapter2, raw_kernel = self.make(raw=True)
        epoch2 = self.ready(adapter2, raw_kernel)
        self.assertEqual(raw_kernel.apply_human_input(epoch2, 1, b'\r', raw=True).state, 'raw_policy_pending')
        self.assertEqual(adapter.child.parts+adapter2.child.parts, [], 'L05_RAW_UNAPPROVED_WRITES_ZERO')


if __name__ == '__main__': unittest.main()
