"""r64a REWORK-2 consequence-layer regression: real broker -> recovery -> supervisor.

coder56 proved on real CPython 3.10 that the R1-late ordering (this layer's
timeout expiry cancels the writer's awaited future first, an external stop cancel
arrives before the writer task resumes) is misclassified as TimeoutError by the
no-uncancel fallback. The outbound writer's broad ``except`` then keeps it looping
after a single supervisor cancel: the supervisor gather never returns and the
writer flock stays held. async-timeout 4.x shows the same limit, so the fallback
cannot root-fix it alone.

This drives the same offline chain through the real product code and asserts the
bounded re-cancel backstop: after the upper cancel the supervisor must finish, the
writer must exit, and its flock must be released on the exit path. Red before the
bounded re-cancel on real 3.10 (writer stuck, flock held); green after; 3.12 native
already released and must not regress.

Determinism: coder56's wall-clock probe (block at 9.98s, cancel at 9.99s, 10s
deadline) is scheduling-sensitive on a many-core host. To make the ordering
reproducible this test records the real fallback manager created by the real
``broker.send`` and invokes its real ``_expire`` in the same R1-late order: the
upper supervisor cancel is issued first (its wakeup queues first), then the
fallback expiry cancels the writer's future. No product deadline, send path,
recovery logic or supervisor code is replaced; only the trigger instant is
controlled. On 3.11+ the native timeout classifies the cancel correctly, so the
upper cancel alone is used.
"""
import asyncio
import fcntl
import json
import os
import sys
import tempfile
import unittest
from unittest import mock

from sessionhelper import outbound_receipt as outbound_receipt_module
from sessionhelper.outbound_receipt import OutboundReceiptBroker
from sessionhelper.outbound_recovery import OutboundRecovery
from sessionhelper.app import supervise_connection_loops


class OutboundWriterLifecycleTest(unittest.IsolatedAsyncioTestCase):
    async def test_upper_cancel_releases_writer_and_flock(self):
        with tempfile.TemporaryDirectory(prefix='r64a-writer-lifecycle-') as temp:
            broker = OutboundReceiptBroker(['sender.owner'])
            shared = {}
            children = {}
            trace = []
            managers = []

            class WS:
                async def send(self, data):
                    frame = json.loads(data)
                    shared['writes'] = shared.get('writes', 0) + 1
                    shared['sent_id'] = frame['id']

            ws = WS()
            broker.prepare(ws)
            broker.negotiated = True
            broker.recovery = {'sender_id': 'sender', 'targets': [
                {'agent_id': 'target', 'full_name': 'target.owner', 'aliases': ['target']}]}
            writer = OutboundRecovery(os.path.join(temp, 'out.db'), broker,
                                      lambda: 'sender.owner#enrolled')
            writer.queue.update_peer('sender', broker.recovery['targets'])
            admitted = writer.queue.submit('fixture-request', 'target',
                                           'synthetic-offline-body', {})

            async def reconnect():
                children['reconnect'] = asyncio.current_task()
                try:
                    await asyncio.Event().wait()
                finally:
                    broker.abort(ws)
                    trace.append('reconnect-cleanup-abort')

            async def ipc():
                children['ipc'] = asyncio.current_task()
                await asyncio.Event().wait()

            async def writer_lifetime():
                children['writer'] = asyncio.current_task()
                try:
                    await writer.run()
                finally:
                    trace.append('writer-finally')

            if sys.version_info < (3, 11):
                real_timeout = outbound_receipt_module.asyncio_timeout

                def recording_timeout(delay):
                    manager = real_timeout(delay)
                    managers.append(manager)
                    return manager

                patcher = mock.patch.object(
                    outbound_receipt_module, 'asyncio_timeout', recording_timeout)
                patcher.start()
                self.addCleanup(patcher.stop)

            task = asyncio.create_task(
                supervise_connection_loops([reconnect(), ipc(), writer_lifetime()]))
            shared['supervisor'] = task

            # Wait until the writer is inside the real broker.send awaiting its
            # receipt future (the fallback manager has entered).
            for _ in range(2000):
                if broker.pending:
                    break
                await asyncio.sleep(0.005)
            self.assertTrue(broker.pending, 'writer never reached broker.send')

            # Issue the upper stop cancel first so the supervisor wakeup queues
            # before the writer wakeup; on 3.10 then fire the real fallback expiry
            # so it cancels the writer's future before the writer resumes (R1-late).
            task.cancel('fixture-stop')
            if sys.version_info < (3, 11):
                self.assertTrue(managers, 'fallback manager was not recorded')
                managers[0]._expire()

            # Bounded observation: backstop is 3 rounds x <=2s after the first cancel.
            await asyncio.wait({task}, timeout=8.0)

            # Observe BEFORE cleanup so a stuck supervisor is not masked by it.
            supervisor_done = task.done()
            writer_done = children['writer'].done()
            with writer.queue.db() as db:
                row = dict(db.execute(
                    'SELECT state,reason,source_id,body,lease_owner,attempts '
                    'FROM outbound_request').fetchone())
                audit = [json.loads(x['data'])
                         for x in db.execute('SELECT data FROM outbound_event').fetchall()]
            fd = os.open(writer.queue.path + '.writer', os.O_RDWR)
            held = False
            try:
                try:
                    fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
                except BlockingIOError:
                    held = True
            finally:
                os.close(fd)

            # Bounded hygiene cleanup; never leave a real helper running.
            for child in children.values():
                if not child.done():
                    child.cancel('fixture-cleanup')
            try:
                await asyncio.wait_for(asyncio.gather(task, return_exceptions=True), 3)
            except TimeoutError:
                pass

            self.assertTrue(
                supervisor_done,
                'supervisor must finish via bounded re-cancel after the upper cancel')
            self.assertTrue(writer_done, 'writer loop must exit')
            self.assertFalse(held, 'writer flock must be released on the exit path')
            self.assertIn('writer-finally', trace)
            self.assertEqual(row['source_id'], admitted['source_message_id'])
            self.assertEqual(row['source_id'], shared['sent_id'])
            self.assertEqual(row['body'], 'synthetic-offline-body')
            self.assertEqual(row['lease_owner'], '')
            self.assertEqual(row['state'], 'unknown')
            self.assertGreaterEqual(shared['writes'], 1)
            if sys.version_info < (3, 11):
                # Prove the R1-late misclassification actually occurred on 3.10:
                # the backstop handles the consequence, it cannot prevent the
                # fallback's classification itself.
                self.assertIn('TimeoutError',
                              [entry.get('error_type') for entry in audit])
