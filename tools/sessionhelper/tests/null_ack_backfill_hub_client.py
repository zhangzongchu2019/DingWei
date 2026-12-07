"""Real Hub loopback child for S-HELPER-NULL-ACK-BACKFILL.

Production surface: real DeliveryInbox startup recovery/backfill, the real
SessionHelper.delivery_ack_outbox_loop and the real confirm_delivery_ack over
a real loopback WebSocket to the real Hub. Only the app shell (driver startup
and unrelated loops) is fixture glue; no native CLI or model is involved.
Never connects to a deployed Hub.
"""
import asyncio
import json
import sqlite3
import sys
from pathlib import Path
from types import SimpleNamespace

from sessionhelper.app import SessionHelper
from sessionhelper.asyncio_compat import timeout as asyncio_timeout
from sessionhelper.inbox import DeliveryInbox
from sessionhelper.protocol import AddressBook, envelope, session_addr


def cursor_snapshot(inbox, did):
    with inbox._connect() as db:
        row = db.execute('SELECT confirmed_sequence,confirmed_phases FROM delivery_ack_cursor WHERE session_name=? AND delivery_id=?',
                         (inbox.session_name, did)).fetchone()
    if row is None:
        return {'confirmed_sequence': 0, 'confirmed_phases': []}
    return {'confirmed_sequence': row[0], 'confirmed_phases': sorted(json.loads(row[1]))}


async def main():
    seed = json.loads(sys.stdin.readline())
    home = Path(seed['home'])
    assert Path.home().resolve() == home.resolve(), "integration child requires its synthetic HOME"
    home.chmod(0o700)
    did = seed['delivery_id']
    inbox_path = str(home / 'inbox.sqlite3')
    DeliveryInbox(inbox_path, session_name=seed['session'])
    with sqlite3.connect(inbox_path) as db:
        db.execute("""INSERT INTO delivery_inbox
            (delivery_id,session_name,envelope_json,state,received_at,updated_at,
             dispatch_intent_at,request_id,turn_id,admitted_at,processed_at,turn_outcome,
             submission_may_have_started_at)
            VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)""",
                   (did, seed['session'], json.dumps(seed['envelope']), 'processed',
                    seed['received_at'], seed['processed_at'], seed['dispatch_intent_at'], did,
                    seed['turn_id'], seed['admitted_at'], seed['processed_at'], 'completed',
                    seed['dispatch_intent_at']))
    inbox = DeliveryInbox(inbox_path, session_name=seed['session'])
    row = inbox.lifecycle(did)
    print('NULL_ACK_SEEDED ' + json.dumps({'ack_protocol': row['ack_protocol'],
          'processing_mode': row['processing_mode'], 'ack_generation': row['ack_generation'],
          'state': row['state'], 'processed_at': row['processed_at']}), flush=True)

    helper = object.__new__(SessionHelper)
    helper.cfg = SimpleNamespace(mode='driver')
    helper.book = AddressBook(seed['session'], seed['key_id'], 'bot')
    helper.delivery_inbox = inbox

    import websockets
    captured = {}
    confirms = {'processed': 0}
    url = seed['base'] + '/ws/agent?version=0.2.3.57&os=linux'
    async with websockets.connect(url, additional_headers={'Authorization': 'Bearer ' + seed['secret']}) as ws:
        await ws.send(json.dumps(envelope(session_addr('workpulse', seed['key_id']), '',
                                          helper.book.self_addr,
                                          {'type': 'session_capabilities', 'delivery_ack_v1': True,
                                           'delivery_ack_v2': True, 'delivery_ack_queue_full_v1': True,
                                           'processing_mode': 'driver'})))
        original_send = ws.send

        async def observing_send(raw):
            try:
                meta = json.loads(raw).get('meta') or {}
                if meta.get('type') == 'delivery_ack' and meta.get('state') == 'processed' and meta.get('delivery_id') == did:
                    captured['processed_frame'] = raw
            except Exception:
                pass
            return await original_send(raw)
        ws.send = observing_send

        async def receive_loop():
            async for raw in ws:
                meta = (json.loads(raw).get('meta') or {})
                if meta.get('type') == 'delivery_ack_confirm' and meta.get('delivery_id') == did:
                    if meta.get('state') == 'processed':
                        confirms['processed'] += 1
                    inbox.confirm_delivery_ack(meta)

        outbox_task = asyncio.create_task(helper.delivery_ack_outbox_loop(ws))
        receive_task = asyncio.create_task(receive_loop())
        try:
            async with asyncio_timeout(20):
                while True:
                    snapshot = await asyncio.to_thread(cursor_snapshot, inbox, did)
                    if set(snapshot['confirmed_phases']) >= {'queued', 'injected', 'processed'}:
                        break
                    await asyncio.sleep(0.05)
            row = await asyncio.to_thread(inbox.lifecycle, did)
            print('NULL_ACK_CHAIN_CONFIRMED ' + json.dumps({'cursor': snapshot,
                  'ack_protocol': row['ack_protocol'], 'processing_mode': row['processing_mode'],
                  'ack_generation': row['ack_generation']}), flush=True)

            assert await asyncio.to_thread(sys.stdin.readline) == 'replay\n'
            assert 'processed_frame' in captured, 'processed ACK frame was never sent'
            await ws.send(captured['processed_frame'])
            async with asyncio_timeout(10):
                while confirms['processed'] < 2:
                    await asyncio.sleep(0.05)
            after = await asyncio.to_thread(cursor_snapshot, inbox, did)
            assert after == snapshot, f'duplicate ACK changed the helper cursor: {after} != {snapshot}'
            print('NULL_ACK_REPLAY_CONFIRMED ' + json.dumps({'processed_confirms': confirms['processed'],
                  'cursor': after}), flush=True)
            assert await asyncio.to_thread(sys.stdin.readline) == 'stop\n'
        finally:
            outbox_task.cancel()
            receive_task.cancel()
            for task in (outbox_task, receive_task):
                try:
                    await task
                except (asyncio.CancelledError, Exception):
                    pass


if __name__ == '__main__':
    asyncio.run(main())
