"""r64a REWORK-2 consequence-layer regression: real broker -> recovery -> supervisor.

agentbravo56 proved on real CPython 3.10 that the R1-late ordering (this layer's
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

Determinism: agentbravo56's wall-clock probe (block at 9.98s, cancel at 9.99s, 10s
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

    async def test_forced_release_fences_old_writer_before_next_send(self):
        """RR3-1: forced release must revoke the old writer before unlocking.

        Reproduces agentbravo56's ACTIVE_UNLOCK offline scenario through the real
        product code: while the real writer awaits its first receipt inside the
        real broker.send, call exactly run_forever's release_writer_lock
        operation (twice, proving idempotence). A replacement fd immediately
        acquires the flock; the original receipt then resolves. The fenced old
        writer must record the first receipt but must not claim or send the
        second queued body without its lock. Red before the revocation fence
        (the old writer sends body two); green after; 3.10 and 3.12 both run.
        """
        with tempfile.TemporaryDirectory(prefix='r64a-writer-fence-') as temp:
            broker = OutboundReceiptBroker(['sender.owner'])
            writes = []

            class WS:
                async def send(self, data):
                    writes.append(json.loads(data))

            ws = WS()
            broker.prepare(ws)
            broker.negotiated = True
            broker.recovery = {'sender_id': 'sender', 'targets': [
                {'agent_id': 'target', 'full_name': 'target.owner', 'aliases': ['target']}]}
            writer = OutboundRecovery(os.path.join(temp, 'out.db'), broker,
                                      lambda: 'sender.owner#enrolled')
            writer.queue.update_peer('sender', broker.recovery['targets'])
            for request_id in ('fence-one', 'fence-two'):
                writer.queue.submit(request_id, 'target', 'synthetic-offline-body', {})
            task = asyncio.create_task(writer.run())
            for _ in range(2000):
                if writes:
                    break
                await asyncio.sleep(0.005)
            self.assertEqual(len(writes), 1,
                             'first body must be sent before the forced release')

            # Exactly run_forever's finally operation, while the writer is still
            # inside the real broker.send awaiting its receipt.
            writer.release_writer_lock()
            writer.release_writer_lock()
            self.assertIsNone(writer._writer_fd)
            replacement_fd = os.open(writer.queue.path + '.writer', os.O_RDWR)
            try:
                fcntl.flock(replacement_fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
                _, _, future = next(iter(broker.pending.values()))
                future.set_result({'delivery_id': 'dw-dlv_' + 'a' * 32})
                # Bounded observation: the fenced writer must exit on its own.
                await asyncio.wait({task}, timeout=3.0)
                writes_after_release = len(writes) - 1
                old_writer_alive = not task.done()
                with writer.queue.db() as db:
                    rows = {row['request_id']: dict(row) for row in db.execute(
                        'SELECT request_id,state,lease_owner,delivery_id '
                        'FROM outbound_request')}
            finally:
                if not task.done():
                    task.cancel('fixture-cleanup')
                await asyncio.gather(task, return_exceptions=True)
                os.close(replacement_fd)

            self.assertEqual(writes_after_release, 0,
                             'OLD_WRITER_SENDS_WITHOUT_FLOCK_AFTER_FORCED_RELEASE')
            self.assertFalse(old_writer_alive,
                             'fenced old writer must exit without a new claim')
            self.assertEqual(rows['fence-one']['state'], 'hub_durable_queued')
            self.assertEqual(rows['fence-one']['delivery_id'], 'dw-dlv_' + 'a' * 32)
            self.assertEqual(rows['fence-two']['state'], 'local_queued')
            self.assertEqual(rows['fence-two']['lease_owner'], '')

    async def test_old_finally_does_not_close_reused_new_generation_fd(self):
        """RR4-1: an old in-flight finally must not release a reused new fd.

        Same writer instance: run() acquires the flock (fd 6), sends body one and
        awaits its receipt; release_writer_lock() then a second run() naturally
        reuses fd integer 6 under a new generation and sends body two. When the
        old receipt resolves, the old run's finally must guard on the generation
        it acquired, not the fd integer alone, so it cannot clear the new
        generation's _writer_fd or drop its flock while the new writer is live.
        Red before the generation guard (OLD_FINALLY_CLOSED_REUSED_NEW_GENERATION_FD);
        green after; real 3.10 and 3.12 both run.
        """
        with tempfile.TemporaryDirectory(prefix='r64a-writer-fd-reuse-') as temp:
            broker = OutboundReceiptBroker(['sender.owner'])
            writes = []

            class WS:
                async def send(self, data):
                    writes.append(json.loads(data))

            ws = WS()
            broker.prepare(ws)
            broker.negotiated = True
            broker.recovery = {'sender_id': 'sender', 'targets': [
                {'agent_id': 'target', 'full_name': 'target.owner', 'aliases': ['target']}]}
            writer = OutboundRecovery(os.path.join(temp, 'out.db'), broker,
                                      lambda: 'sender.owner#enrolled')
            writer.queue.update_peer('sender', broker.recovery['targets'])
            for request_id in ('reuse-one', 'reuse-two'):
                writer.queue.submit(request_id, 'target', 'synthetic-offline-body', {})
            old = asyncio.create_task(writer.run())
            new = None
            try:
                for _ in range(2000):
                    if len(writes) == 1:
                        break
                    await asyncio.sleep(0.005)
                self.assertEqual(len(writes), 1)
                old_fd = writer._writer_fd
                old_generation = writer._writer_generation
                writer.release_writer_lock()
                new = asyncio.create_task(writer.run())
                for _ in range(2000):
                    if len(writes) == 2:
                        break
                    await asyncio.sleep(0.005)
                self.assertEqual(len(writes), 2,
                                 'new run must acquire the lock and send body two')
                new_fd = writer._writer_fd
                new_generation = writer._writer_generation
                self.assertEqual(old_fd, new_fd,
                                 'fixture must exercise natural fd integer reuse')
                self.assertNotEqual(old_generation, new_generation)
                _, _, future = broker.pending[writes[0]['id']]
                future.set_result({'delivery_id': 'dw-dlv_' + 'a' * 32})
                await asyncio.wait({old}, timeout=3.0)
                self.assertTrue(old.done())
                self.assertFalse(new.done(), 'new writer must still be alive')
                owned_after = writer._writer_fd
                generation_after = writer._writer_generation
                probe = os.open(writer.queue.path + '.writer', os.O_RDWR)
                lock_held = False
                try:
                    try:
                        fcntl.flock(probe, fcntl.LOCK_EX | fcntl.LOCK_NB)
                    except BlockingIOError:
                        lock_held = True
                finally:
                    os.close(probe)
            finally:
                for task in (old, new):
                    if task is not None and not task.done():
                        task.cancel('fixture-cleanup')
                await asyncio.gather(*[t for t in (old, new) if t is not None],
                                     return_exceptions=True)
            self.assertEqual(owned_after, new_fd,
                             'OLD_FINALLY_CLOSED_REUSED_NEW_GENERATION_FD')
            self.assertEqual(generation_after, new_generation)
            self.assertTrue(lock_held,
                            'OLD_FINALLY_CLOSED_REUSED_NEW_GENERATION_FD')
