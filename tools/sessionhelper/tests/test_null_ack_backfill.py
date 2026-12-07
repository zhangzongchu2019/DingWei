"""NULL provenance backfill is limited to the row's own complete original meta.

Migration-era rows keep unknown provenance unless all three meta fields are
present, meta.delivery_id equals the row key and values validate. Repair never
overwrites non-NULL provenance and never creates ACK evidence for incomplete
historical rows (S-HELPER-NULL-ACK-BACKFILL, HNB-001).
"""
import json
import sqlite3
import tempfile
import unittest
from pathlib import Path

from sessionhelper.inbox import DeliveryInbox
from sessionhelper.inbox_ack import utc_stamp


class NullACKBackfillTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.path = str(Path(self.tmp.name) / 'inbox.db')
        self.did = 'dw-dlv_' + 'b' * 32

    def inbox(self, seat='seat'):
        return DeliveryInbox(self.path, session_name=seat)

    def meta(self, **overrides):
        meta = {'delivery_id': self.did, 'delivery_ack_protocol': 2,
                'processing_mode': 'driver', 'ack_generation': 1}
        meta.update(overrides)
        return meta

    def env(self, **overrides):
        return {'id': 'source', 'body': 'fixture', 'meta': self.meta(**overrides)}

    def seed_null_row(self, meta=None, state='processed', did=None, evidence=True,
                      envelope_json=None, seat='seat'):
        self.inbox(seat)
        if envelope_json is None:
            envelope_json = json.dumps({'id': 'source', 'body': 'fixture',
                                        'meta': self.meta() if meta is None else meta})
        key = self.did if did is None else did
        with sqlite3.connect(self.path) as db:
            if evidence and state == 'processed':
                db.execute("""INSERT INTO delivery_inbox
                    (delivery_id,session_name,envelope_json,state,received_at,updated_at,
                     dispatch_intent_at,request_id,turn_id,admitted_at,processed_at,turn_outcome,
                     submission_may_have_started_at)
                    VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)""",
                           (key, seat, envelope_json, state, 100.0, 104.0,
                            101.0, key, 'original-turn', 102.0, 103.0, 'completed', 101.5))
            else:
                db.execute("""INSERT INTO delivery_inbox
                    (delivery_id,session_name,envelope_json,state,received_at,updated_at)
                    VALUES(?,?,?,?,?,?)""",
                           (key, seat, envelope_json, state, 100.0, 100.0))

    def row(self, did=None, seat='seat'):
        with sqlite3.connect(self.path) as db:
            db.row_factory = sqlite3.Row
            found = db.execute('SELECT * FROM delivery_inbox WHERE session_name=? AND delivery_id=?',
                               (seat, self.did if did is None else did)).fetchone()
            return dict(found) if found else None

    def outbox(self, did=None, seat='seat'):
        with sqlite3.connect(self.path) as db:
            db.row_factory = sqlite3.Row
            return [dict(r) for r in db.execute(
                'SELECT * FROM delivery_ack_outbox WHERE session_name=? AND delivery_id=? ORDER BY sequence',
                (seat, self.did if did is None else did))]

    def provenance(self, row):
        return (row['ack_protocol'], row['processing_mode'], row['ack_generation'])

    def test_processed_null_row_complete_meta_repaired_and_reacked(self):
        self.seed_null_row()
        self.assertEqual(self.outbox(), [])
        recovered = self.inbox()
        row = self.row()
        self.assertEqual(self.provenance(row), (2, 'driver', 1))
        self.assertEqual((row['state'], row['processed_at'], row['updated_at'], row['turn_outcome']),
                         ('processed', 103.0, 104.0, 'completed'))
        chain = self.outbox()
        self.assertEqual([r['phase'] for r in chain], ['queued', 'injected', 'processed'])
        payloads = [json.loads(r['payload_json']) for r in chain]
        self.assertEqual([p['occurred_at'] for p in payloads],
                         [utc_stamp(100.0), utc_stamp(102.0), utc_stamp(103.0)])
        self.assertEqual(payloads[2]['turn_id'], 'original-turn')
        self.assertEqual(payloads[2]['turn_outcome'], 'completed')
        self.assertTrue(all(p['ack_protocol'] == 2 and p['processing_mode'] == 'driver'
                            and p['ack_generation'] == 1 for p in payloads))
        self.assertEqual(recovered.pending_delivery_acks()[0]['phase'], 'queued')

    def test_incomplete_or_mismatched_meta_never_backfilled(self):
        variants = [
            {k: v for k, v in self.meta().items() if k != 'delivery_ack_protocol'},
            {k: v for k, v in self.meta().items() if k != 'processing_mode'},
            {k: v for k, v in self.meta().items() if k != 'ack_generation'},
            {k: v for k, v in self.meta().items() if k != 'delivery_id'},
            self.meta(delivery_id='dw-dlv_' + 'c' * 32),
            {},
        ]
        for index, meta in enumerate(variants):
            with self.subTest(variant=index):
                self.path = str(Path(self.tmp.name) / f'incomplete-{index}.db')
                self.seed_null_row(meta=meta)
                self.inbox()
                row = self.row()
                self.assertEqual(self.provenance(row), (None, None, None))
                self.assertEqual(self.outbox(), [])
                self.assertEqual(row['state'], 'processed')

    def test_non_string_delivery_id_never_backfilled(self):
        variants = [
            ('123', 123),
            ('123.0', 123.0),
            ('True', True),
            ('', False),
            ('', 0),
            ('', None),
            ("{'v': 123}", {'v': 123}),
            ('[123]', [123]),
        ]
        for index, (key, bad_id) in enumerate(variants):
            with self.subTest(variant=index):
                self.assertEqual(str(bad_id or ''), key)
                self.path = str(Path(self.tmp.name) / f'nonstring-{index}.db')
                self.seed_null_row(meta=self.meta(delivery_id=bad_id), did=key)
                self.inbox()
                row = self.row(did=key)
                self.assertEqual(self.provenance(row), (None, None, None))
                self.assertEqual(self.outbox(did=key), [])
                self.assertEqual(row['state'], 'processed')

    def test_string_delivery_id_verbatim_match_backfilled(self):
        self.seed_null_row(meta=self.meta(delivery_id='123'), did='123')
        self.inbox()
        row = self.row(did='123')
        self.assertEqual(self.provenance(row), (2, 'driver', 1))
        self.assertEqual([r['phase'] for r in self.outbox(did='123')],
                         ['queued', 'injected', 'processed'])

    def test_invalid_meta_values_stay_null(self):
        variants = [
            self.meta(delivery_ack_protocol=99),
            self.meta(delivery_ack_protocol=True),
            self.meta(processing_mode='desktop'),
            self.meta(ack_generation=0),
            self.meta(ack_generation='1'),
        ]
        for index, meta in enumerate(variants):
            with self.subTest(variant=index):
                self.path = str(Path(self.tmp.name) / f'invalid-{index}.db')
                self.seed_null_row(meta=meta)
                self.inbox()
                self.assertEqual(self.provenance(self.row()), (None, None, None))
                self.assertEqual(self.outbox(), [])

    def test_unparseable_envelope_stays_null(self):
        self.seed_null_row(envelope_json='{not json')
        self.inbox()
        self.assertEqual(self.provenance(self.row()), (None, None, None))
        self.assertEqual(self.outbox(), [])

    def test_non_dict_envelope_or_meta_stays_null(self):
        payloads = ['null', '"text"', '[1]',
                    json.dumps({'meta': ['delivery_ack_protocol', 'processing_mode', 'ack_generation']})]
        for index, payload in enumerate(payloads):
            with self.subTest(variant=index):
                self.path = str(Path(self.tmp.name) / f'shape-{index}.db')
                self.seed_null_row(envelope_json=payload)
                self.inbox()
                self.assertEqual(self.provenance(self.row()), (None, None, None))
                self.assertEqual(self.outbox(), [])

    def test_claim_next_backfills_before_dispatch(self):
        inbox = self.inbox()
        self.seed_null_row(state='received', evidence=False)
        self.assertEqual(self.provenance(self.row()), (None, None, None))
        claimed = inbox.claim_next()
        self.assertEqual(claimed[0], self.did)
        row = self.row()
        self.assertEqual(self.provenance(row), (2, 'driver', 1))
        self.assertEqual(row['state'], 'processing')
        self.assertTrue(inbox.begin_dispatch(self.did))
        inbox.record_admitted(self.did, 'original-turn', 102.0)
        inbox.record_completed(self.did, 'original-turn', 'completed', 103.0)
        self.assertEqual([r['phase'] for r in self.outbox()], ['injected', 'processed'])

    def test_claim_next_incomplete_meta_dispatches_unchanged_without_ack(self):
        inbox = self.inbox()
        meta = {k: v for k, v in self.meta().items() if k != 'ack_generation'}
        self.seed_null_row(meta=meta, state='received', evidence=False)
        claimed = inbox.claim_next()
        self.assertEqual(claimed[0], self.did)
        self.assertEqual(self.provenance(self.row()), (None, None, None))
        self.assertTrue(inbox.begin_dispatch(self.did))
        inbox.record_admitted(self.did, 'original-turn', 102.0)
        inbox.record_completed(self.did, 'original-turn', 'completed', 103.0)
        self.assertEqual(self.row()['state'], 'processed')
        self.assertEqual(self.outbox(), [])

    def test_claim_recovered_backfills_null_busy_row(self):
        inbox = self.inbox()
        self.seed_null_row(state='received', evidence=False)
        with sqlite3.connect(self.path) as db:
            db.execute("UPDATE delivery_inbox SET dispatch_intent_at=101.0,busy_wait_started_at=101.0 WHERE delivery_id=?",
                       (self.did,))
        recovered = [r['delivery_id'] for r in inbox.recoverable_lifecycles()]
        self.assertIn(self.did, recovered)
        self.assertTrue(inbox.claim_recovered(self.did))
        row = self.row()
        self.assertEqual(self.provenance(row), (2, 'driver', 1))
        self.assertEqual(row['state'], 'processing')

    def test_second_restart_after_confirms_is_idempotent(self):
        self.seed_null_row()
        recovered = self.inbox()
        for phase in ('queued', 'injected', 'processed'):
            self.assertTrue(recovered.confirm_delivery_ack(dict(
                type='delivery_ack_confirm', delivery_id=self.did, ack_protocol=2,
                processing_mode='driver', ack_generation=1, state=phase)))
        again = self.inbox()
        self.assertEqual(self.outbox(), [])
        self.assertEqual(again.delivery_ack_chain(), [])
        self.assertEqual(again.pending_delivery_acks(), [])
        self.assertEqual(self.provenance(self.row()), (2, 'driver', 1))
        with sqlite3.connect(self.path) as db:
            cursor = db.execute('SELECT confirmed_sequence,confirmed_phases FROM delivery_ack_cursor WHERE delivery_id=?',
                                (self.did,)).fetchone()
        self.assertEqual(cursor[0], 3)
        self.assertEqual(sorted(json.loads(cursor[1])), ['injected', 'processed', 'queued'])

    def test_non_null_provenance_never_overwritten(self):
        inbox = self.inbox()
        inbox.accept(self.did, self.env(delivery_ack_protocol=1, processing_mode='legacy'))
        with sqlite3.connect(self.path) as db:
            db.execute('UPDATE delivery_inbox SET envelope_json=? WHERE delivery_id=?',
                       (json.dumps(self.env()), self.did))
        self.inbox()
        self.assertEqual(self.provenance(self.row()), (1, 'legacy', 1))

    def test_cancelled_null_rows_untouched(self):
        self.seed_null_row(state='cancelled', evidence=False)
        self.inbox()
        self.assertEqual(self.provenance(self.row()), (None, None, None))
        self.assertEqual(self.outbox(), [])

    def test_legacy_migration_repaired_in_same_startup(self):
        with sqlite3.connect(self.path) as db:
            db.execute("""CREATE TABLE delivery_inbox (
                delivery_id TEXT NOT NULL, session_name TEXT NOT NULL, envelope_json TEXT NOT NULL,
                state TEXT CHECK(state IN ('received','processing','processed','failed','cancelled')),
                attempts INTEGER DEFAULT 0,error TEXT,received_at REAL NOT NULL,updated_at REAL NOT NULL,
                PRIMARY KEY(session_name,delivery_id))""")
            db.execute("INSERT INTO delivery_inbox VALUES(?,?,?,?,?,?,?,?)",
                       (self.did, 'seat', json.dumps(self.env()), 'received', 0, None, 100.0, 100.0))
            db.execute("INSERT INTO delivery_inbox VALUES(?,?,?,?,?,?,?,?)",
                       ('dw-dlv_' + 'd' * 32, 'seat', json.dumps({'body': 'no meta'}), 'received', 0, None, 101.0, 101.0))
        inbox = self.inbox()
        self.assertEqual(self.provenance(self.row()), (2, 'driver', 1))
        self.assertEqual([r['phase'] for r in self.outbox()], ['queued'])
        self.assertEqual(self.provenance(self.row('dw-dlv_' + 'd' * 32)), (None, None, None))
        self.assertEqual(self.outbox('dw-dlv_' + 'd' * 32), [])
        self.assertEqual(inbox.claim_next()[0], self.did)

    def test_session_isolation(self):
        self.seed_null_row(seat='seat')
        self.seed_null_row(seat='other')
        self.inbox('seat')
        self.assertEqual(self.provenance(self.row(seat='seat')), (2, 'driver', 1))
        self.assertEqual(self.provenance(self.row(seat='other')), (None, None, None))
        self.assertEqual(self.outbox(seat='other'), [])


if __name__ == '__main__':
    unittest.main()
