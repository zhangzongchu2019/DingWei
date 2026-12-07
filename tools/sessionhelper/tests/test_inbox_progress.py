"""Persistent observational stages, including real adapter queue/receipt wiring."""
import json
import tempfile
import threading
import time
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

from sessionhelper.inbox import DeliveryInbox
from sessionhelper.inbox_progress import InboxProgress, observe
from sessionhelper.driver_adapter import DriverAdapter


class InboxProgressTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.inbox = DeliveryInbox(str(Path(self.tmp.name) / 'inbox.db'), session_name='seat')
        self.journal = self.inbox.progress
        self.now, self.mono = 10000., 100.
        self.journal.clock = lambda: self.now
        self.journal.monotonic = lambda: self.mono

    def accept(self, char):
        did = 'dw-dlv_' + char * 32
        env = {'id': 'message-' + char, 'body': 'synthetic', 'from': 'peer#fixture', 'meta': {'delivery_id': did}}
        self.inbox.accept(did, env)
        return did, env

    def test_processed_is_still_queued_40min_age_ignores_wall_clock(self):
        did, env = self.accept('a')
        self.journal.mark(did, 'adapter_queued')
        self.inbox.claim_next()
        self.inbox.finish(did)
        self.mono += 40 * 60
        self.now -= 1000
        s = self.journal.snapshot()
        self.assertEqual(s['disk_not_admitted_count'], 1)
        self.assertEqual(s['oldest_wait_ms'], 2400000)
        self.assertFalse(s['clock_uncertain'])
        self.assertEqual(s['deliveries'][did], 'adapter_queued')
        self.journal.mark(did, 'model_admitted')
        self.journal.mark(did, 'adapter_queued')  # Late duplicate cannot regress.
        s = self.journal.snapshot()
        self.assertEqual(s['disk_not_admitted_count'], 0)
        self.assertIsNone(s['oldest_wait_ms'])
        self.assertEqual(s['deliveries'][did], 'model_admitted')

    def accept_driver(self, char):
        did = 'dw-dlv_' + char * 32
        env = {'id': 'source-' + char, 'body': 'synthetic', 'meta': {
            'delivery_id': did, 'delivery_ack_protocol': 2,
            'processing_mode': 'driver', 'ack_generation': 1}}
        self.inbox.accept(did, env)
        self.assertEqual(self.inbox.claim_next()[0], did)
        return did, env

    def raw_stage(self, did):
        with self.inbox._connect() as db:
            return db.execute('SELECT stage FROM delivery_progress WHERE session_name=? AND delivery_id=?',
                              ('seat', did)).fetchone()[0]

    def test_unknown_receipt_early_return_closes_progress_without_replay(self):
        from sessionhelper.contract import DeliveryReceipt
        did, env = self.accept_driver('1')
        calls = []
        driver = SimpleNamespace(deliver=lambda identifier, body: calls.append(identifier) or
                                 DeliveryReceipt(identifier, 'unknown', 'fixture', 'no admission'))
        with patch.object(DriverAdapter, '_build_driver', return_value=driver):
            adapter = DriverAdapter(SimpleNamespace(busy_buffer_max=10, turn_terminal_timeout_seconds=10))
        adapter._which = 'codex'
        adapter._started = True
        adapter.delivery_lifecycle, adapter.delivery_progress = self.inbox, self.journal
        adapter.handle_delivery(env)
        adapter._deliver_regular_command(adapter._commands.start_next())
        self.assertEqual(self.inbox.lifecycle(did)['state'], 'admission_unknown')
        self.assertEqual(self.raw_stage(did), 'unknown', 'HPC_UNKNOWN_EARLY_RETURN_MUST_CLOSE_PROGRESS')
        self.assertEqual(self.journal.snapshot()['disk_not_admitted_count'], 0)
        self.assertEqual(self.journal.snapshot()['dispatch_unknown_count'], 1)
        self.assertEqual(calls, [did])
        self.assertIsNone(self.inbox.claim_next(), 'HPC_UNKNOWN_MUST_NOT_REPLAY')
        with self.inbox._connect() as db:
            phases = [r[0] for r in db.execute('SELECT phase FROM delivery_ack_outbox WHERE delivery_id=? ORDER BY created_at,phase', (did,))]
        self.assertEqual(set(phases), {'queued', 'admission_unknown'}, 'HPC_NO_INVENTED_MODEL_ACK')

    def test_native_processed_early_return_closes_observational_progress(self):
        from sessionhelper.contract import DeliveryReceipt
        did, env = self.accept_driver('2')
        self.inbox.begin_dispatch(did)
        admitted = self.inbox.lifecycle(did)['dispatch_intent_at']
        self.inbox.record_native_terminal(did, 'native-turn', admitted, time.time(), 'completed')
        self.journal.mark(did, 'dispatching')  # Simulate a lost progress callback.
        with self.inbox._connect() as db:
            before = [tuple(r) for r in db.execute('SELECT * FROM delivery_ack_outbox ORDER BY delivery_id,phase')]
        with patch.object(DriverAdapter, '_build_driver', return_value=SimpleNamespace()):
            adapter = DriverAdapter(SimpleNamespace(busy_buffer_max=10, turn_terminal_timeout_seconds=10))
        adapter._which = 'claude'
        adapter._started = True
        adapter.delivery_lifecycle, adapter.delivery_progress = self.inbox, self.journal
        adapter._commands.enqueue(env)
        adapter._settle_command(adapter._commands.start_next(),
                                DeliveryReceipt(did, 'processing', 'fixture', 'submitted, awaiting ack, turn=native-turn'))
        self.assertEqual(self.raw_stage(did), 'terminal', 'HPC_NATIVE_EARLY_RETURN_MUST_CLOSE_PROGRESS')
        self.assertEqual(self.journal.snapshot()['disk_not_admitted_count'], 0)
        with self.inbox._connect() as db:
            after = [tuple(r) for r in db.execute('SELECT * FROM delivery_ack_outbox ORDER BY delivery_id,phase')]
        self.assertEqual(before, after, 'HPC_PROGRESS_MUST_NOT_REWRITE_ACK')

    def test_all_unknown_writers_close_progress_and_keep_unknown_ack(self):
        operations = (
            ('explicit', lambda box, did: box.record_admission_unknown(did)),
            ('transport', lambda box, did: box.record_transport_unknown(did)),
            ('expiry', lambda box, did: box.expire_admission(did, 0)),
            ('late-admission', lambda box, did: box.record_admitted_before_deadline(did, 'late', 0)),
        )
        for index, (label, operation) in enumerate(operations, 3):
            with self.subTest(writer=label):
                did, _ = self.accept_driver(str(index))
                self.inbox.begin_dispatch(did)
                self.journal.mark(did, 'dispatching')
                operation(self.inbox, did)
                self.assertEqual(self.inbox.lifecycle(did)['state'], 'admission_unknown')
                self.assertEqual(self.raw_stage(did), 'unknown', 'HPC_EVERY_UNKNOWN_WRITER_CLOSES_PROGRESS')

    def test_lifecycle_projection_does_not_call_old_unknown_model_work(self):
        unknown, _ = self.accept_driver('7')
        self.inbox.begin_dispatch(unknown)
        self.inbox.record_admission_unknown(unknown)
        done, _ = self.accept_driver('8')
        self.inbox.begin_dispatch(done)
        admitted = self.inbox.lifecycle(done)['dispatch_intent_at']
        self.inbox.record_native_terminal(done, 'native', admitted, time.time(), 'completed')
        with self.inbox._connect() as db:
            db.execute("UPDATE delivery_progress SET stage='dispatching' WHERE session_name='seat'")
            before = [tuple(r) for r in db.execute('SELECT * FROM delivery_inbox ORDER BY delivery_id')]
        snapshot = self.journal.snapshot()
        self.assertEqual(snapshot['disk_not_admitted_count'], 0, 'HPC_OLD_UNKNOWN_NOT_PENDING')
        self.assertEqual(snapshot['dispatch_unknown_count'], 1, 'HPC_NATIVE_DONE_NOT_UNKNOWN')
        self.assertEqual(snapshot['deliveries'][unknown], 'unknown')
        self.assertEqual(snapshot['deliveries'][done], 'terminal')
        self.assertEqual(self.inbox.backlog_counts()[0], snapshot['disk_not_admitted_count'],
                         'HPC_P2A_AND_STATUS_USE_ONE_PENDING_DEFINITION')
        with self.inbox._connect() as db:
            after = [tuple(r) for r in db.execute('SELECT * FROM delivery_inbox ORDER BY delivery_id')]
        self.assertEqual(before, after, 'HPC_DISPLAY_PROJECTION_READ_ONLY')
        self.assertIsNone(self.inbox.claim_next())

    def test_failed_unknown_observation_does_not_abort_original_ack(self):
        did, _ = self.accept_driver('9')
        self.inbox.begin_dispatch(did)
        self.journal.mark(did, 'dispatching')
        with patch.object(self.journal, 'mark', side_effect=OSError('synthetic telemetry failure')):
            self.inbox.record_admission_unknown(did)
        row = self.inbox.lifecycle(did)
        self.assertEqual(row['state'], 'admission_unknown', 'HPC_TELEMETRY_CANNOT_ABORT_ACK')
        self.assertIsNone(row['admitted_at'])
        self.assertIsNone(row['processed_at'])
        with self.inbox._connect() as db:
            phases = {r[0] for r in db.execute('SELECT phase FROM delivery_ack_outbox WHERE delivery_id=?', (did,))}
        self.assertEqual(phases, {'queued', 'admission_unknown'})
        self.assertFalse(self.journal.snapshot()['available'])

    def test_old_dispatch_inventory_upgrade_is_only_a_display_projection(self):
        unknown = []
        for n in range(9):
            did, _ = self.accept_driver(str(n))
            self.inbox.begin_dispatch(did)
            self.inbox.record_admission_unknown(did)
            unknown.append(did)
        for char in ('a', 'b'):
            did, _ = self.accept_driver(char)
            self.inbox.begin_dispatch(did)
            admitted = self.inbox.lifecycle(did)['dispatch_intent_at']
            self.inbox.record_native_terminal(did, 'native-' + char, admitted, time.time(), 'completed')
        with self.inbox._connect() as db:
            db.execute("UPDATE delivery_progress SET stage='dispatching' WHERE session_name='seat'")
        historical, _ = self.accept('c')
        self.inbox.claim_next()
        self.inbox.finish(historical)  # Legacy receipt, no original model times.
        with self.inbox._connect() as db:
            db.execute("UPDATE delivery_progress SET stage='unknown',unknown_instance=NULL WHERE delivery_id=?", (historical,))
            before = [tuple(r) for r in db.execute('SELECT * FROM delivery_inbox ORDER BY session_name,delivery_id')]
            ack_before = [tuple(r) for r in db.execute('SELECT * FROM delivery_ack_outbox ORDER BY session_name,delivery_id,phase')]
        upgraded = DeliveryInbox(self.inbox.path, session_name='seat')
        sample = upgraded.progress.snapshot(projection=True)
        self.assertEqual(sample['disk_not_admitted_count'], 0, 'HPC_UPGRADE_OLD_DISPATCH_NOT_QUEUE')
        self.assertEqual(sample['dispatch_unknown_count'], len(unknown), 'HPC_UPGRADE_NATIVE_DONE_EXCLUDED')
        self.assertEqual({did for did, stage in sample['deliveries'].items() if stage == 'unknown'}, set(unknown),
                         'HPC_V2_UNKNOWN_MAP_IS_COUNTED_COHORT')
        self.assertEqual(upgraded.backlog_counts(), (0, None))
        self.assertIsNone(upgraded.claim_next(), 'HPC_UPGRADE_MUST_NOT_RESUBMIT')
        self.assertIn(historical, upgraded.progress.snapshot()['deliveries'], 'HPC_V1_FALLBACK_PRESERVES_HISTORY')
        with upgraded._connect() as db:
            self.assertEqual(before, [tuple(r) for r in db.execute('SELECT * FROM delivery_inbox ORDER BY session_name,delivery_id')])
            self.assertEqual(ack_before, [tuple(r) for r in db.execute('SELECT * FROM delivery_ack_outbox ORDER BY session_name,delivery_id,phase')])

    def test_clock_rollback_new_arrival_does_not_replace_true_oldest(self):
        with patch('sessionhelper.inbox.time.time',return_value=10000):self.accept('a')
        self.mono += 60;self.now=9000
        with patch('sessionhelper.inbox.time.time',return_value=9000):self.accept('b')
        self.mono += 60
        self.assertEqual(self.journal.snapshot()['oldest_wait_ms'],120000)
        self.assertFalse(self.journal.snapshot()['clock_uncertain'])

    def test_oldest_removal_and_cancellation_and_dedup(self):
        a, env = self.accept('a')
        self.mono += 60
        b, _ = self.accept('b')
        self.inbox.accept(a, env)
        self.journal.mark(a, 'model_admitted')
        self.mono += 60
        self.assertEqual(self.journal.snapshot()['oldest_wait_ms'], 60000)
        self.inbox.cancel('message-b', b)
        self.assertEqual(self.journal.snapshot()['disk_not_admitted_count'], 0)
        self.assertIsNone(self.journal.snapshot()['oldest_wait_ms'])

    def test_restart_counts_recovered_unknown_not_historical_processed_without_replay(self):
        a, _ = self.accept('a')
        self.inbox.claim_next(); self.inbox.finish(a)
        self.journal.mark(a, 'dispatching')
        b, _ = self.accept('b')
        self.inbox.claim_next(); self.inbox.finish(b)
        # Simulate a pre-feature row without progress evidence.
        with self.inbox._connect() as db:
            db.execute('DELETE FROM delivery_progress WHERE delivery_id=?', (b,))
        restarted = DeliveryInbox(self.inbox.path, session_name='seat')
        snapshot = restarted.progress.snapshot()
        self.assertEqual(snapshot['disk_not_admitted_count'], 0)
        self.assertEqual(snapshot['dispatch_unknown_count'], 1)
        self.assertEqual(snapshot['deliveries'][a], 'unknown')
        self.assertEqual(snapshot['deliveries'][b], 'unknown')
        self.assertIsNone(restarted.claim_next())

    def test_1500_processed_history_rows_do_not_pollute_current_unknown_count(self):
        for previous_candidate in (False, True):
            with self.subTest(previous_candidate=previous_candidate), tempfile.TemporaryDirectory() as root:
                path = str(Path(root) / 'inbox.db')
                old = DeliveryInbox(path, session_name='seat')
                # Reproduce both pre-A history and the reviewed A candidate's
                # already-backfilled unscoped unknown rows / six-column schema.
                with old._connect() as db:
                    db.executemany('''INSERT INTO delivery_inbox
                        (session_name,delivery_id,envelope_json,state,received_at,updated_at)
                        VALUES('seat',?,'{}','processed',1,1)''',
                        [('dw-dlv_' + format(n, '032x'),) for n in range(1500)])
                    db.execute('DROP TABLE delivery_progress')
                    db.execute('''CREATE TABLE delivery_progress (
                        session_name TEXT NOT NULL, delivery_id TEXT NOT NULL,
                        stage TEXT NOT NULL, received_at REAL NOT NULL, updated_at REAL NOT NULL,
                        PRIMARY KEY(session_name,delivery_id))''')
                    if previous_candidate:
                        db.execute('''INSERT INTO delivery_progress
                            SELECT session_name,delivery_id,'unknown',received_at,updated_at FROM delivery_inbox''')
                upgraded = DeliveryInbox(path, session_name='seat')
                snap = upgraded.progress.snapshot()
                self.assertEqual(snap['disk_not_admitted_count'], 0)
                self.assertEqual(snap['dispatch_unknown_count'], 0)
                self.assertTrue(all(stage == 'unknown' for stage in snap['deliveries'].values()))
                self.assertIsNone(upgraded.claim_next())
                with upgraded._connect() as db:
                    self.assertEqual(db.execute("SELECT count(*) FROM delivery_inbox WHERE state='processed'").fetchone()[0], 1500)
                    self.assertEqual(db.execute('SELECT count(*) FROM delivery_progress WHERE unknown_instance IS NULL').fetchone()[0], 1500)
                did = 'dw-dlv_' + 'a' * 32
                upgraded.accept(did, {'body': 'synthetic'})
                upgraded.progress.mark(did, 'unknown')
                upgraded.progress.mark(did, 'unknown')
                self.assertEqual(upgraded.progress.snapshot()['dispatch_unknown_count'], 1)
                upgraded.progress.mark(did, 'model_admitted')
                self.assertEqual(upgraded.progress.snapshot()['dispatch_unknown_count'], 0)

    def test_previous_instance_unknown_keeps_phase_without_becoming_new_live_count(self):
        did, _ = self.accept('a')
        self.inbox.claim_next(); self.inbox.finish(did)
        self.journal.mark(did, 'unknown')
        self.assertEqual(self.journal.snapshot()['dispatch_unknown_count'], 1)
        restarted = DeliveryInbox(self.inbox.path, session_name='seat')
        self.assertNotEqual(restarted.progress.instance, self.journal.instance)
        snap = restarted.progress.snapshot()
        self.assertEqual(snap['dispatch_unknown_count'], 0)
        self.assertEqual(snap['deliveries'][did], 'unknown')
        self.assertIsNone(restarted.claim_next())

    def test_unprocessed_history_is_current_recovery_uncertainty_not_silently_zero(self):
        for had_progress in (False, True):
            with self.subTest(had_progress=had_progress):
                did, _ = self.accept('b' if had_progress else 'a')
                if had_progress:
                    self.journal.mark(did, 'unknown')
                else:
                    with self.inbox._connect() as db:
                        db.execute('DELETE FROM delivery_progress WHERE delivery_id=?', (did,))
                restarted = DeliveryInbox(self.inbox.path, session_name='seat')
                self.assertEqual(restarted.progress.snapshot()['deliveries'][did], 'unknown')
                with restarted._connect() as db:
                    scope = db.execute('SELECT unknown_instance FROM delivery_progress WHERE delivery_id=?', (did,)).fetchone()[0]
                    self.assertEqual(scope, restarted.progress.instance)
                    self.assertEqual(db.execute('SELECT state FROM delivery_inbox WHERE delivery_id=?', (did,)).fetchone()[0], 'received')
                self.assertGreaterEqual(restarted.progress.snapshot()['dispatch_unknown_count'], 1)

    def test_failed_observation_cannot_publish_old_numbers_as_fresh(self):
        did, _ = self.accept('a')
        with patch.object(self.journal, 'mark', side_effect=OSError('synthetic')):
            observe(self.journal, did, 'model_admitted')
        self.assertFalse(self.journal.snapshot()['available'])

    def test_actual_adapter_receipt_hooks_and_fifo_codex_and_claude(self):
        for driver_kind in ('codex', 'claude'):
            with self.subTest(driver=driver_kind):
                # Real adapter and durable inbox, protocol double only: no AI process.
                cfg = SimpleNamespace(busy_buffer_max=10, turn_terminal_timeout_seconds=10)
                delivered = []
                driver = SimpleNamespace(deliver=lambda did, body: delivered.append(did) or
                    SimpleNamespace(state='done', detail='turn=confirmed', source='fixture'))
                with patch.object(DriverAdapter, '_build_driver', return_value=driver), patch.dict('os.environ', {'SH_DRIVER': driver_kind}):
                    adapter = DriverAdapter(cfg)
                adapter._started = True
                adapter.delivery_progress = self.journal
                a, env_a = self.accept('c' if driver_kind == 'codex' else 'e')
                b, env_b = self.accept('d' if driver_kind == 'codex' else 'f')
                adapter.handle_delivery(env_a)
                adapter.handle_delivery(env_b)
                for did in (a, b):
                    claimed = self.inbox.claim_next(); self.assertEqual(claimed[0], did)
                    self.inbox.finish(did)
                self.assertEqual(self.journal.snapshot()['disk_not_admitted_count'], 2)
                first = adapter._commands.start_next()
                adapter._deliver_command(first)
                self.assertEqual(delivered, [a])
                snap = self.journal.snapshot()
                self.assertEqual(snap['deliveries'][a], 'terminal')
                self.assertEqual(snap['disk_not_admitted_count'], 1)
                adapter._deliver_command(adapter._commands.start_next())
                self.assertEqual(delivered, [a, b])
                self.assertEqual(self.journal.snapshot()['disk_not_admitted_count'], 0)
                adapter.handle_delivery(env_b)
                self.assertEqual(delivered, [a, b])  # No telemetry-induced replay.


    def test_real_claude_submitted_receipt_is_not_admitted_before_replay_ack(self):
        import io
        from sessionhelper.claudeDriver import ClaudeProtocolDriver
        driver = ClaudeProtocolDriver(store_path=str(Path(self.tmp.name)/'claude.db'))
        driver._proc = SimpleNamespace(stdin=io.StringIO())
        with patch.object(DriverAdapter, '_build_driver', return_value=driver), patch.dict('os.environ', {'SH_DRIVER':'claude'}):
            adapter = DriverAdapter(SimpleNamespace(busy_buffer_max=10,turn_terminal_timeout_seconds=10))
        adapter._started=True;adapter.delivery_progress=self.journal
        did,env=self.accept('a');adapter.handle_delivery(env);command=adapter._commands.start_next()
        with patch.object(driver,'health',return_value=True), patch('sessionhelper.claudeDriver.TURN_ACCEPT_TIMEOUT',0):
            receipt=driver.deliver(did,'synthetic')
        self.assertEqual(receipt.state,'processing');self.assertIn('awaiting ack',receipt.detail)
        self.assertFalse(adapter._admit_from_receipt(command,receipt)) # submitted is not admission.
        self.assertFalse(adapter._observe_model_admission(command,receipt))
        self.assertEqual(self.journal.snapshot()['disk_not_admitted_count'],1)
        self.assertFalse(adapter._observe_model_admission(command,driver.poll_receipt(did)))
        driver._handle_frame({'type':'user','isReplay':True})
        self.assertTrue(adapter._admit_from_receipt(command,driver.poll_receipt(did)))
        self.assertTrue(adapter._observe_model_admission(command,driver.poll_receipt(did)))
        self.assertEqual(self.journal.snapshot()['deliveries'][did],'model_admitted')
        self.assertEqual(self.journal.snapshot()['disk_not_admitted_count'],0)

    def test_long_turn_actual_settle_keeps_second_queued_without_replay(self):
        for kind in ('codex','claude'):
            with self.subTest(driver=kind):
                release=threading.Event();delivered=[]
                def receipt():return SimpleNamespace(state='done' if release.is_set() else 'accepted',detail='isReplay ack, turn=confirmed',source='fixture')
                def deliver(did,body):delivered.append(did);return receipt()
                driver=SimpleNamespace(deliver=deliver,poll_receipt=lambda did:receipt())
                with patch.object(DriverAdapter,'_build_driver',return_value=driver), patch.dict('os.environ',{'SH_DRIVER':kind}):
                    adapter=DriverAdapter(SimpleNamespace(busy_buffer_max=10,turn_terminal_timeout_seconds=10))
                adapter._started=True;adapter.delivery_progress=self.journal
                a,env_a=self.accept('c' if kind=='codex' else 'e');b,env_b=self.accept('d' if kind=='codex' else 'f')
                adapter.handle_delivery(env_a);adapter.handle_delivery(env_b)
                first=adapter._commands.start_next();thread=threading.Thread(target=adapter._deliver_command,args=(first,));thread.start()
                try:
                    deadline=time.monotonic()+2
                    while self.journal.snapshot()['deliveries'][a]!='model_admitted' and time.monotonic()<deadline:time.sleep(.01)
                    snap=self.journal.snapshot();self.assertEqual(snap['deliveries'][a],'model_admitted');self.assertEqual(snap['disk_not_admitted_count'],1)
                    self.mono+=2400
                    self.assertEqual(self.journal.snapshot()['oldest_wait_ms'],2400000)
                    self.assertEqual(delivered,[a]);self.assertIsNone(adapter._commands.start_next())
                finally:release.set();thread.join(2)
                self.assertFalse(thread.is_alive());adapter._deliver_command(adapter._commands.start_next());self.assertEqual(delivered,[a,b])




class InboxProjectionNegotiationTest(unittest.IsolatedAsyncioTestCase):
    async def test_real_publisher_uses_v2_only_when_hub_advertises_projection(self):
        import asyncio
        from sessionhelper.app import SessionHelper
        with tempfile.TemporaryDirectory() as td:
            inbox = DeliveryInbox(str(Path(td) / 'inbox.db'), session_name='seat')
            for projection in (None, 'inbox-projection/v1'):
                sent = []
                class WS:
                    response = SimpleNamespace(headers={'X-DW-Inbox-Progress': 'inbox-progress/v1',
                                                        'X-DW-Inbox-Projection': projection})
                    async def send(self, raw):
                        sent.append(json.loads(raw))
                        raise asyncio.CancelledError()
                helper = SessionHelper.__new__(SessionHelper)
                helper.cfg = SimpleNamespace(mode='driver', key_id='fixture')
                helper.book = SimpleNamespace(self_addr='seat#fixture')
                helper.delivery_inbox = inbox
                inbox.progress.changed.set()
                with self.assertRaises(asyncio.CancelledError):
                    await helper.inbox_progress_loop(WS())
                self.assertEqual(len(sent), 1)
                self.assertEqual(sent[0]['meta']['type'], 'inbox_progress_v1')
                self.assertEqual(json.loads(sent[0]['body'])['schema'],
                                 'inbox-progress/v2' if projection else 'inbox-progress/v1',
                                 'HPC_OLD_HUB_MUST_NOT_RECEIVE_NEW_SCHEMA')


if __name__ == '__main__': unittest.main()
