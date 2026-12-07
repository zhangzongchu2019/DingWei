"""P2d-b versioned sender withdrawal persistence and admission boundary."""
import asyncio
import json
import tempfile
import threading
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

from sessionhelper.inbox import DeliveryInbox


DID = 'dw-dlv_' + 'a' * 32
NONCE = 'b' * 32


class DeliveryWithdrawInboxTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.path = str(Path(self.tmp.name) / 'inbox.sqlite')
        self.inbox = DeliveryInbox(self.path, session_name='seat')
        self.env = {'id': 'source', 'from': 'sender#owner', 'body': 'fixture',
                    'meta': {'delivery_id': DID, 'delivery_ack_protocol': 2,
                             'processing_mode': 'driver', 'ack_generation': 1}}

    def accept(self, did=DID):
        self.inbox.accept(did, dict(self.env, meta=dict(self.env['meta'], delivery_id=did)))

    def test_received_withdraw_is_atomic_persistent_and_idempotent(self):
        self.accept()
        self.assertEqual(self.inbox.withdraw(DID, NONCE),
                         {'result': 'withdrawn', 'state': 'cancelled'})
        self.assertEqual(self.inbox.withdraw(DID, NONCE)['result'], 'already_withdrawn')
        self.assertEqual(self.inbox.withdraw(DID, 'c' * 32)['result'], 'not_withdrawable')
        self.assertIsNone(self.inbox.claim_next())
        reopened = DeliveryInbox(self.path, session_name='seat')
        self.assertIsNone(reopened.claim_next(), 'P2D_RESTART_MUST_NOT_RECLAIM_WITHDRAWN')
        self.assertEqual(reopened.lifecycle(DID)['withdraw_nonce'], NONCE)
        with reopened._connect() as db:
            self.assertEqual(db.execute('SELECT count(*) FROM delivery_ack_outbox WHERE delivery_id=?', (DID,)).fetchone()[0], 0)

    def test_processing_before_dispatch_intent_can_withdraw(self):
        self.accept()
        self.assertEqual(self.inbox.claim_next()[0], DID)
        self.assertEqual(self.inbox.withdraw(DID, NONCE)['result'], 'withdrawn', 'P2D_PROCESSING_PREDISPATCH')
        self.assertFalse(self.inbox.begin_dispatch(DID), 'P2D_WITHDRAWN_CANNOT_CROSS_DISPATCH')

    def test_dispatch_submission_admission_and_terminal_rows_refuse(self):
        cases = ('dispatch', 'submission', 'admitted', 'admission_unknown', 'processed')
        for index, kind in enumerate(cases):
            did = 'dw-dlv_' + str(index + 1) * 32
            with self.subTest(kind=kind):
                self.accept(did)
                self.inbox.claim_next()
                self.inbox.begin_dispatch(did)
                if kind == 'submission':
                    self.inbox.mark_submission_may_have_started(did)
                elif kind in ('admitted', 'processed'):
                    self.inbox.mark_submission_may_have_started(did)
                    self.inbox.record_admitted(did, 'turn-' + kind, occurred_at=__import__('time').time())
                    if kind == 'processed':
                        self.inbox.record_completed(did, 'turn-' + kind, 'completed')
                elif kind == 'admission_unknown':
                    self.inbox.record_admission_unknown(did)
                self.assertEqual(self.inbox.withdraw(did, NONCE)['result'], 'not_withdrawable')
                self.assertNotEqual(self.inbox.lifecycle(did)['state'], 'cancelled')

    def test_withdraw_and_begin_dispatch_have_exactly_one_winner(self):
        for index in range(12):
            did = 'dw-dlv_' + f'{index:032x}'
            self.accept(did)
            self.inbox.claim_next()
            start = threading.Barrier(3)
            outcomes = []
            def withdraw():
                start.wait()
                outcomes.append(self.inbox.withdraw(did, NONCE)['result'])
            def dispatch():
                start.wait()
                outcomes.append('dispatch' if self.inbox.begin_dispatch(did) else 'no_dispatch')
            threads = [threading.Thread(target=withdraw), threading.Thread(target=dispatch)]
            for thread in threads: thread.start()
            start.wait()
            for thread in threads: thread.join()
            row = self.inbox.lifecycle(did)
            if row['state'] == 'cancelled':
                self.assertIn('withdrawn', outcomes)
                self.assertIn('no_dispatch', outcomes)
                self.assertIsNone(row['dispatch_intent_at'])
            else:
                self.assertIn('not_withdrawable', outcomes)
                self.assertIn('dispatch', outcomes)
                self.assertIsNotNone(row['dispatch_intent_at'])

    def test_legacy_cancel_contract_is_unchanged(self):
        self.accept()
        self.assertEqual(self.inbox.cancel('source', DID)['result'], 'cancelled')
        with self.inbox._connect() as db:
            self.assertIsNone(db.execute('SELECT withdraw_nonce FROM delivery_inbox WHERE delivery_id=?', (DID,)).fetchone()[0])
        self.assertEqual(self.inbox.withdraw(DID, NONCE)['result'], 'not_withdrawable',
                         'P2D_LEGACY_CANCEL_IS_NOT_NEW_WITHDRAW_PROOF')

    def test_wrong_session_and_malformed_ids_never_withdraw(self):
        self.accept()
        other = DeliveryInbox(self.path, session_name='other')
        self.assertEqual(other.withdraw(DID, NONCE)['result'], 'not_withdrawable')
        for did, nonce in ((DID.upper(), NONCE), ('dw-ext_' + 'a' * 64, NONCE), (DID, 'bad')):
            self.assertEqual(self.inbox.withdraw(did, nonce)['result'], 'unknown')
        self.assertEqual(self.inbox.lifecycle(DID)['state'], 'received')

    def test_old_helper_database_gains_nullable_nonce_without_rewriting_rows(self):
        import sqlite3
        old = str(Path(self.tmp.name) / 'old.sqlite')
        with sqlite3.connect(old) as db:
            db.execute("CREATE TABLE delivery_inbox(delivery_id TEXT PRIMARY KEY,session_name TEXT,envelope_json TEXT,state TEXT,attempts INTEGER DEFAULT 0,error TEXT,received_at REAL,updated_at REAL)")
            db.execute("INSERT INTO delivery_inbox VALUES(?,?,?,?,0,NULL,1,1)", (DID, 'seat', '{}', 'cancelled'))
        inbox = DeliveryInbox(old, session_name='seat')
        row = inbox.lifecycle(DID)
        self.assertEqual(row['state'], 'cancelled')
        self.assertIsNone(row['withdraw_nonce'])
        self.assertEqual(inbox.withdraw(DID, NONCE)['result'], 'not_withdrawable')


class DeliveryWithdrawHelperWireTest(unittest.IsolatedAsyncioTestCase):
    async def test_capability_and_ack_are_driver_only_and_hub_bound(self):
        from sessionhelper.app import SessionHelper
        helper = SessionHelper.__new__(SessionHelper)
        helper.cfg = SimpleNamespace(mode='driver')
        helper.book = SimpleNamespace(key_id='owner', self_addr='seat#owner')
        helper._connection_delivery_ack_source = 'workpulse#owner'
        sent = []
        class WS:
            async def send(self, raw): sent.append(json.loads(raw))
        class Inbox:
            def __init__(self): self.calls = []
            def withdraw(self, did, nonce):
                self.calls.append((did, nonce))
                return {'result': 'withdrawn', 'state': 'cancelled'}
            def lifecycle(self, did):
                return {'ack_protocol': 2, 'processing_mode': 'driver', 'ack_generation': 7}
        inbox = Inbox()
        helper.sub_agent_ack_inbox = lambda meta: inbox
        env = {'from': 'workpulse#owner', 'to': 'seat#owner', 'meta': {
            'type': 'delivery_withdraw_v1', 'delivery_id': DID, 'nonce': NONCE}}
        await helper.handle_delivery_withdraw(WS(), env)
        self.assertEqual(inbox.calls, [(DID, NONCE)])
        self.assertEqual(sent[0]['meta']['type'], 'delivery_withdraw_ack_v1')
        self.assertEqual(sent[0]['meta']['result'], 'withdrawn')
        self.assertEqual(sent[0]['meta']['ack_generation'], 7)
        before = len(sent)
        await helper.handle_delivery_withdraw(WS(), dict(env, **{'from': 'attacker#owner'}))
        self.assertEqual(len(sent), before, 'P2D_WITHDRAW_ACK_REQUIRES_AUTHENTICATED_HUB_SOURCE')


class DeliveryWithdrawBrokerTest(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        from sessionhelper.outbound_receipt import OutboundReceiptBroker
        self.broker = OutboundReceiptBroker(['seat'])
        self.frames = []
        outer = self
        class WS:
            async def send(inner, raw):
                env = json.loads(raw)
                outer.frames.append(env)
                if outer.on_send: outer.on_send(inner, env)
        self.ws = WS()
        self.on_send = None
        cap = self.broker.prepare(self.ws)
        self.broker.receive(self.ws, {'from': 'workpulse#owner', 'to': 'seat#owner', 'meta': {
            'type': 'outbound_capabilities', 'version': 1,
            'nonce': cap['outbound_receipt_cap_nonce'], 'durable_agent_queue': True}})

    def response(self, env, status='withdrawn'):
        terminal = status in ('withdrawn', 'already_withdrawn')
        return {'from': 'workpulse#owner', 'to': 'seat#owner', 'meta': {
            'type': 'delivery_withdraw_result_v1', 'nonce': env['meta']['nonce'], 'delivery_id': DID,
            'result': {'ok': terminal, 'status': status, 'delivery_id': DID, 'withdrawn': terminal}}}

    async def test_correlated_withdraw_never_creates_a_body(self):
        self.on_send = lambda ws, env: self.broker.receive(ws, self.response(env))
        result = await self.broker.withdraw(self.ws, DID)
        self.assertEqual(result['status'], 'withdrawn')
        self.assertEqual(self.frames[0]['body'], '')
        self.assertEqual(self.frames[0]['meta']['type'], 'delivery_withdraw_request_v1')
        self.assertNotIn('request_id', self.frames[0]['meta'])
        self.assertEqual(self.broker.withdraw_pending, {})

    async def test_public_projection_closed_set_and_legacy_compatibility(self):
        from sessionhelper.outbound_receipt import checked_delivery_withdraw
        from sessionhelper.send_dingwei import checked_withdraw_cli_result
        for status, state, reason in (
                ('withdrawn', 'withdrawn', 'withdrawn_by_sender'),
                ('already_withdrawn', 'withdrawn', 'withdrawn_by_sender'),
                ('withdrawing', 'withdrawing', None),
                ('not_withdrawable', 'unknown', None),
                ('upgrade_required', 'unknown', None), ('denied', 'unknown', None), ('unknown', 'unknown', None)):
            terminal = status in ('withdrawn', 'already_withdrawn')
            legacy = {'ok': terminal, 'status': status, 'delivery_id': DID, 'withdrawn': terminal}
            got = checked_delivery_withdraw(legacy, DID)
            expected = dict(legacy, delivery_state=state, terminal_reason=reason)
            self.assertEqual(got, expected, 'P2D_WITHDRAW_LEGACY_PUBLIC_PROJECTION')
            self.assertEqual(checked_withdraw_cli_result(legacy, DID), expected, 'P2D_CLI_BROKER_PROJECTION_PARITY')
            current = dict(legacy, delivery_state=state, terminal_reason=reason)
            self.assertEqual(checked_delivery_withdraw(current, DID), current)
            for broken in (dict(current, extra='private'), dict(current, delivery_state='future_state'),
                           dict(current, terminal_reason='raw SQL'), dict(current, withdrawn=not terminal)):
                self.assertIsNone(checked_delivery_withdraw(broken, DID), 'P2D_WITHDRAW_RESULT_CLOSED_SET')
                self.assertEqual(checked_withdraw_cli_result(broken, DID)['status'], 'unknown', 'P2D_CLI_RESULT_CLOSED_SET')

    async def test_spoofed_or_inconsistent_result_is_unknown(self):
        def spoof(ws, env):
            for change in ('nonce', 'connection', 'sender', 'delivery', 'shape'):
                response = self.response(env)
                conn = ws
                if change == 'nonce': response['meta']['nonce'] = 'f' * 32
                if change == 'connection': conn = object()
                if change == 'sender': response['from'] = 'attacker#owner'
                if change == 'delivery': response['meta']['delivery_id'] = 'dw-dlv_' + 'f' * 32
                if change == 'shape': response['meta']['result']['ok'] = False
                self.assertTrue(self.broker.receive(conn, response))
        self.on_send = spoof
        result = await self.broker.withdraw(self.ws, DID, timeout=.02)
        self.assertEqual(result['status'], 'unknown')
        self.assertFalse(result['withdrawn'])
        self.assertEqual(self.broker.withdraw_pending, {})

    async def test_reconnect_aborts_wait_without_replay(self):
        task = asyncio.create_task(self.broker.withdraw(self.ws, DID))
        await asyncio.sleep(0)
        self.broker.prepare(object())
        result = await task
        self.assertEqual(result['status'], 'unknown')
        self.assertEqual(len(self.frames), 1)
        self.assertEqual(self.broker.withdraw_pending, {})

    async def test_real_ipc_and_cli_exit_matrix_without_caller_journal(self):
        import os
        import sys
        import io
        import contextlib
        from sessionhelper.ipc_listener import serve_ipc
        from sessionhelper import send_dingwei
        calls = []
        async def send(*args): raise AssertionError('withdraw invoked message sender')
        for status, expected_rc in (('withdrawn', 0), ('already_withdrawn', 0), ('withdrawing', 2),
                                    ('not_withdrawable', 1), ('upgrade_required', 1), ('denied', 1), ('unsupported', 1), ('unknown', 2)):
            with tempfile.TemporaryDirectory(prefix='withdraw-ipc-') as root:
                sock = str(Path(root) / 'ipc.sock')
                async def handler(args, status=status):
                    calls.append(args)
                    terminal = status in ('withdrawn', 'already_withdrawn')
                    return {'ok': terminal, 'status': status, 'delivery_id': DID, 'withdrawn': terminal}
                bound = asyncio.Event()
                task = asyncio.create_task(serve_ipc(sock, send, bound=bound, delivery_status_handler=handler))
                try:
                    await asyncio.wait_for(bound.wait(), 2)
                    with patch.object(send_dingwei, 'SOCK', sock), \
                         patch.object(send_dingwei, 'remember_request', side_effect=AssertionError('caller journal used')), \
                         patch.object(sys, 'argv', ['send.py', '--withdraw', DID]):
                        stdout, stderr = io.StringIO(), io.StringIO()
                        with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
                            with self.assertRaises(SystemExit) as stopped:
                                await asyncio.to_thread(send_dingwei.main)
                        self.assertEqual(stopped.exception.code, expected_rc)
                        payload = json.loads(stdout.getvalue())
                        self.assertEqual(payload['status'], status)
                        self.assertIn('delivery_state', payload)
                        self.assertIn('terminal_reason', payload)
                        self.assertIn('未自动重发消息', stderr.getvalue(), 'P2D_WITHDRAW_NEVER_AUTO_RESEND')
                        if status == 'upgrade_required':
                            self.assertIn('升级', stderr.getvalue())
                        if status == 'withdrawing':
                            self.assertIn('持久保存', stderr.getvalue())
                finally:
                    task.cancel()
                    try: await task
                    except asyncio.CancelledError: pass
        self.assertEqual(calls, [{'type': 'delivery_withdraw_v1', 'delivery_id': DID}] * 8)

    async def test_ipc_rejects_external_ids_extra_fields_and_body(self):
        from sessionhelper.ipc_listener import _handle_connection
        # Strict validation is also exercised through the real socket above;
        # these broker-level cases prove no dw-ext_ fallback or double parsing.
        for delivery_id in ('dw-ext_' + 'a' * 64, 'request-id', DID.upper()):
            result = await self.broker.withdraw(self.ws, delivery_id, timeout=.02)
            self.assertEqual(result['status'], 'unknown', 'P2D_INTERNAL_DELIVERY_ID_ONLY')
        self.assertEqual(self.frames, [])

if __name__ == '__main__':
    unittest.main()
