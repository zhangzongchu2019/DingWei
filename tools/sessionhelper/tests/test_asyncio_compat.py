"""E-01 regression: outbound paths must work without asyncio.timeout (3.10).

The fallback is exercised directly on any interpreter, and the outbound
receipt/heartbeat/desktop modules are re-bound to the fallback while
asyncio.timeout is deleted, reproducing a 3.10 interpreter. Removing either
the compat import or the reason preservation must turn these tests red.
"""
import asyncio
import json
import os
import sys
import tempfile
import unittest
from types import SimpleNamespace
from unittest import mock

from sessionhelper import asyncio_compat, desktop_pilot, outbound_receipt, session_heartbeat
from sessionhelper.outbound_queue import OutboundQueue
from sessionhelper.outbound_receipt import OutboundReceiptBroker, OutboundReceiptError
from sessionhelper.outbound_recovery import OutboundRecovery
from sessionhelper.session_heartbeat import (
    CAPABILITY_HEADER, CAPABILITY_VALUE, SessionHeartbeatReporter)


RECOVERY_CAP = {'sender_id': 'sender',
                'targets': [{'agent_id': 'target', 'full_name': 'target.owner', 'aliases': ['target']}]}

NATIVE_TIMEOUT = getattr(asyncio, 'timeout', None)


class FallbackTimeoutTest(unittest.IsolatedAsyncioTestCase):
    async def test_completes_before_deadline(self):
        async with asyncio_compat.fallback_timeout(5):
            await asyncio.sleep(0)

    async def test_expiry_raises_asyncio_timeout_error(self):
        with self.assertRaises(asyncio.TimeoutError):
            async with asyncio_compat.fallback_timeout(0.01):
                await asyncio.sleep(1)

    async def test_zero_delay_expires(self):
        with self.assertRaises(asyncio.TimeoutError):
            async with asyncio_compat.fallback_timeout(0):
                await asyncio.sleep(0.05)

    async def test_none_delay_never_expires(self):
        async with asyncio_compat.fallback_timeout(None):
            await asyncio.sleep(0.02)

    async def test_external_cancellation_stays_cancellation(self):
        async def victim():
            async with asyncio_compat.fallback_timeout(5):
                await asyncio.sleep(1)
        task = asyncio.create_task(victim())
        await asyncio.sleep(0)
        task.cancel()
        with self.assertRaises(asyncio.CancelledError):
            await task

    def test_selection_matches_interpreter(self):
        if sys.version_info >= (3, 11):
            self.assertIs(asyncio_compat.timeout, NATIVE_TIMEOUT)
        else:
            self.assertIs(asyncio_compat.timeout, asyncio_compat.fallback_timeout)


class SimulatedPy310OutboundTest(unittest.IsolatedAsyncioTestCase):
    """asyncio.timeout absent + modules bound to the fallback, as on 3.10."""

    def setUp(self):
        if hasattr(asyncio, 'timeout'):
            saved = asyncio.timeout
            del asyncio.timeout
            self.addCleanup(setattr, asyncio, 'timeout', saved)
        for module in (outbound_receipt, session_heartbeat, desktop_pilot):
            patcher = mock.patch.object(module, 'asyncio_timeout', asyncio_compat.fallback_timeout)
            patcher.start()
            self.addCleanup(patcher.stop)
        self.broker = OutboundReceiptBroker(['desktop.zzc'])

    def response(self, outgoing, **overrides):
        meta = {'type': 'outbound_receipt', 'version': 1, 'source_message_id': outgoing['id'],
                'nonce': outgoing['meta']['outbound_receipt_nonce'], 'state': 'queued', 'durable': True,
                'delivery_id': 'dw-dlv_' + 'a' * 32}
        meta.update(overrides)
        return {'from': 'workpulse#u_fixture', 'to': 'desktop.zzc#u_fixture', 'body': '', 'meta': meta}

    def ws(self, handler):
        class SyntheticWS:
            def __init__(self):
                self.frames = []
            async def send(inner, frame):
                outgoing = json.loads(frame)
                inner.frames.append(outgoing)
                handler(inner, outgoing)
        ws = SyntheticWS()
        capability = self.broker.prepare(ws)
        self.broker.receive(ws, {'from': 'workpulse#u_fixture', 'to': 'desktop.zzc#u_fixture', 'meta': {
            'type': 'outbound_capabilities', 'version': 1,
            'nonce': capability['outbound_receipt_cap_nonce'], 'durable_agent_queue': True}})
        return ws

    async def test_send_success_without_asyncio_timeout(self):
        ws = self.ws(lambda conn, env: self.broker.receive(conn, self.response(env)))
        result = await self.broker.send(ws, 'peer.zzc#u_fixture', 'synthetic', 'desktop#enrolled')
        self.assertIs(result['ok'], True)
        self.assertEqual(result['stage'], 'hub_durable_queued')
        self.assertEqual(self.broker.pending, {})

    async def test_send_timeout_is_diagnosable_not_masked(self):
        ws = self.ws(lambda conn, env: None)
        with self.assertRaises(OutboundReceiptError) as caught:
            await self.broker.send(ws, 'peer#u_fixture', 'synthetic', 'desktop#enrolled', timeout=0.05)
        self.assertEqual(caught.exception.reason, 'internal_error')
        self.assertEqual(caught.exception.error_type, 'TimeoutError')
        self.assertTrue(caught.exception.source_message_id)
        self.assertEqual(self.broker.pending, {})

    async def test_send_internal_error_preserves_cause_and_type(self):
        def boom(conn, env):
            raise RuntimeError('synthetic transport failure')
        ws = self.ws(boom)
        with self.assertRaises(OutboundReceiptError) as caught:
            await self.broker.send(ws, 'peer#u_fixture', 'synthetic', 'desktop#enrolled')
        self.assertEqual(caught.exception.reason, 'internal_error')
        self.assertEqual(caught.exception.error_type, 'RuntimeError')
        self.assertIsInstance(caught.exception.__cause__, RuntimeError)
        self.assertTrue(caught.exception.source_message_id)
        self.assertEqual(self.broker.pending, {})

    async def test_incident_attribute_error_shape_is_diagnosable(self):
        def missing_attr(conn, env):
            raise AttributeError("module 'asyncio' has no attribute 'timeout'")
        ws = self.ws(missing_attr)
        with self.assertRaises(OutboundReceiptError) as caught:
            await self.broker.send(ws, 'peer#u_fixture', 'synthetic', 'desktop#enrolled')
        self.assertEqual(caught.exception.reason, 'internal_error')
        self.assertEqual(caught.exception.error_type, 'AttributeError')

    async def test_query_status_timeout_stays_unknown(self):
        ws = self.ws(lambda conn, env: None)
        result = await self.broker.query_status(ws, 'dw-dlv_' + 'a' * 32, timeout=0.05)
        self.assertEqual(result, {'ok': False, 'status': 'unknown'})
        self.assertEqual(self.broker.status_pending, {})

    async def test_heartbeat_report_timeout_stays_unknown(self):
        reporter = SessionHeartbeatReporter(['desktop.zzc'])
        ws = SimpleNamespace(response=SimpleNamespace(headers={CAPABILITY_HEADER: CAPABILITY_VALUE}))
        async def send(frame):
            pass
        ws.send = send
        result = await reporter.report(ws, 'desktop#u_fixture', 'u_fixture',
                                       {'schema': 'session-heartbeat/v1', 'status': 'idle'}, timeout=0.05)
        self.assertEqual(result, {'ok': False, 'status': 'unknown'})
        self.assertEqual(reporter.pending, {})


class RecoveryErrorTypeTest(unittest.IsolatedAsyncioTestCase):
    async def test_internal_error_reason_and_type_reach_status_audit(self):
        class Broker:
            connection = object()
            negotiated = True
            recovery = RECOVERY_CAP
            async def send(self, *args, **kwargs):
                error = OutboundReceiptError('outbound outcome uncertain')
                error.reason = 'internal_error'
                error.error_type = 'AttributeError'
                raise error
        with tempfile.TemporaryDirectory() as tmp:
            worker = OutboundRecovery(os.path.join(tmp, 'q'), Broker(), lambda: 'source')
            await worker.step()
            worker.queue.submit('caller', 'target', 'body', {})
            await worker.step()
            status = worker.queue.status('caller')
            self.assertEqual(status['phase'], 'unknown')
            self.assertEqual(status['reason'], 'internal_error')
            self.assertEqual(status['recent_attempts'][0]['error_type'], 'AttributeError')

    async def test_hub_unknown_reason_keeps_legacy_shape(self):
        class Broker:
            connection = object()
            negotiated = True
            recovery = RECOVERY_CAP
            async def send(self, *args, **kwargs):
                error = OutboundReceiptError('Hub confirmation unavailable')
                error.reason = 'outbound_confirmation_unavailable'
                raise error
        with tempfile.TemporaryDirectory() as tmp:
            worker = OutboundRecovery(os.path.join(tmp, 'q'), Broker(), lambda: 'source')
            await worker.step()
            worker.queue.submit('caller', 'target', 'body', {})
            await worker.step()
            status = worker.queue.status('caller')
            self.assertEqual(status['reason'], 'outbound_confirmation_unavailable')
            self.assertNotIn('error_type', status['recent_attempts'][0])

    def test_error_type_is_sanitized_before_audit(self):
        with tempfile.TemporaryDirectory() as tmp:
            queue = OutboundQueue(os.path.join(tmp, 'q'), clock=lambda: 100000)
            queue.update_peer('sender', RECOVERY_CAP['targets'])
            queue.submit('caller', 'target', 'body', {})
            queue.claim('writer', 'sender')
            queue.finish('caller', 'writer', phase='unknown', reason='internal_error',
                         error_type='not a type name!')
            event = queue.status('caller')['recent_attempts'][0]
            self.assertNotIn('error_type', event)


class TimeoutOwnershipProbeTest(unittest.IsolatedAsyncioTestCase):
    """Formal cases converted from agentbravo56 review PROBES.py (a4dc556b).

    R1: an external cancellation that races our expiry must propagate as
    CancelledError, never be swallowed into TimeoutError. R2: an outer deadline
    whose cancellation was absorbed by an inner timeout must still surface.
    """

    async def test_deadline(self):
        with self.assertRaises(asyncio.TimeoutError):
            async with asyncio_compat.timeout(0.005):
                await asyncio.sleep(2)

    async def test_external_cancel_before_expiry_callback_is_not_timeout(self):
        async def victim():
            async with asyncio_compat.timeout(0):
                asyncio.get_running_loop().call_soon(asyncio.current_task().cancel, 'external-owner')
                await asyncio.sleep(2)
        task = asyncio.create_task(victim())
        with self.assertRaises(asyncio.CancelledError, msg='PY310_EXTERNAL_CANCEL_MUST_PROPAGATE'):
            await task

    async def test_fallback_external_cancel_race(self):
        async def victim():
            async with asyncio_compat.fallback_timeout(0):
                asyncio.get_running_loop().call_soon(asyncio.current_task().cancel, 'external-owner')
                await asyncio.sleep(2)
        task = asyncio.create_task(victim())
        try:
            await task
        except asyncio.CancelledError:
            return
        except asyncio.TimeoutError:
            self.fail('PY310_FALLBACK_SWALLOWED_EXTERNAL_CANCEL')
        self.fail('no cancellation')

    async def test_nested_outer_deadline_not_swallowed(self):
        try:
            async with asyncio_compat.fallback_timeout(0):
                try:
                    async with asyncio_compat.fallback_timeout(0):
                        await asyncio.sleep(2)
                except asyncio.TimeoutError:
                    pass
        except asyncio.TimeoutError:
            return
        self.fail('PY310_OUTER_DEADLINE_SWALLOWED_BY_INNER')

    async def test_positive_deadline_external_cancel_race(self):
        import time
        async def victim():
            task = asyncio.current_task()
            loop = asyncio.get_running_loop()
            loop.call_later(0.01, task.cancel, 'external-owner')
            async with asyncio_compat.timeout(0.01):
                time.sleep(0.025)
                await asyncio.sleep(2)
        with self.assertRaises(asyncio.CancelledError, msg='PY310_POSITIVE_DEADLINE_EXTERNAL_CANCEL'):
            await asyncio.create_task(victim())

    async def test_early_exit_cancels_timer(self):
        manager = asyncio_compat.fallback_timeout(0.01)
        async with manager:
            handle = manager._handle
        self.assertTrue(handle.cancelled())
        await asyncio.sleep(0.03)

    async def test_exception_exit_cancels_timer(self):
        manager = asyncio_compat.fallback_timeout(0.01)
        with self.assertRaises(ValueError):
            async with manager:
                handle = manager._handle
                raise ValueError('synthetic')
        self.assertTrue(handle.cancelled())
        await asyncio.sleep(0.03)

    async def test_nested_inner_timeout_releases_timer(self):
        outer = asyncio_compat.fallback_timeout(0.1)
        inner = asyncio_compat.fallback_timeout(0.005)
        async with outer:
            with self.assertRaises(asyncio.TimeoutError):
                async with inner:
                    await asyncio.sleep(2)
            self.assertIsNone(inner._handle)
        self.assertIsNone(outer._handle)
        await asyncio.sleep(0.12)

    def test_runtime_selection(self):
        if sys.version_info >= (3, 11):
            self.assertIs(asyncio_compat.timeout, NATIVE_TIMEOUT)
        else:
            self.assertIs(asyncio_compat.timeout, asyncio_compat.fallback_timeout)

if __name__ == '__main__':
    unittest.main()
