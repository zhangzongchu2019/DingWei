"""Read-only correlated status, no replay or unauthenticated control admission."""
import asyncio
import json
from pathlib import Path
import subprocess
import unittest
from types import SimpleNamespace
from unittest.mock import patch
from sessionhelper.outbound_receipt import OutboundReceiptBroker
from sessionhelper.app import SessionHelper
from sessionhelper import mcp_shim

DID = 'dw-dlv_' + 'a' * 32

class DeliveryStatusTest(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        self.broker = OutboundReceiptBroker(['seat'])
        self.frames = []
        outer = self
        class WS:
            async def send(inner, raw):
                env = json.loads(raw);outer.frames.append(env)
                if outer.on_FFFA: outer.on_FFFA(inner, env)
        self.ws = WS(); self.on_FFFA = None
        cap = self.broker.prepare(self.ws)
        self.broker.receive(self.ws, {'from':'workpulse#fixture','to':'seat#fixture','meta':{'type':'outbound_capabilities','version':1,'nonce':cap['outbound_receipt_cap_nonce'],'durable_agent_queue':True}})

    def status_response(self, env):
        return {'from':'workpulse#fixture','to':'seat#fixture','meta':{'type':'delivery_status_result_v1','nonce':env['meta']['nonce'],'delivery_id':DID,'result':{'ok':True,'delivery_id':DID,'phase':'adapter_queued','inbox_lag':{'disk_not_admitted_count':1}}}}

    async def test_query_correlated_and_immediate_callback_safe(self):
        self.on_FFFA = lambda ws,env:self.broker.receive(ws,self.status_response(env))
        result = await self.broker.query_status(self.ws,DID)
        self.assertEqual(result['phase'],'adapter_queued')
        self.assertEqual(self.broker.status_pending,{})
        self.assertEqual(len(self.frames),1)
        self.assertEqual(self.frames[0]['body'],'')

    async def test_wrong_nonce_connection_sender_or_delivery_cannot_resolve(self):
        def bad(ws,env):
            for change in ('nonce','connection','sender','delivery'):
                r=self.status_response(env);conn=ws
                if change=='nonce':r['meta']['nonce']='b'*32
                if change=='connection':conn=object()
                if change=='sender':r['from']='peer#fixture'
                if change=='delivery':r['meta']['delivery_id']='dw-dlv_'+'b'*32
                self.assertTrue(self.broker.receive(conn,r))
        self.on_FFFA=bad
        self.assertEqual(await self.broker.query_status(self.ws,DID,timeout=.02),{'ok':False,'status':'unknown'})
        self.assertEqual(len(self.frames),1);self.assertEqual(self.broker.status_pending,{})

    async def test_status_connection_close_is_unknown_and_not_resent(self):
        from websockets.exceptions import ConnectionClosedError
        def closed(ws,env):raise ConnectionClosedError(None,None)
        self.on_FFFA=closed
        self.assertEqual(await self.broker.query_status(self.ws,DID),{'ok':False,'status':'unknown'})
        self.assertEqual(len(self.frames),1);self.assertEqual(self.broker.status_pending,{})

    async def test_cancellation_and_reconnect_never_resend(self):
        task=asyncio.create_task(self.broker.query_status(self.ws,DID));await asyncio.sleep(0);task.cancel()
        with self.assertRaises(asyncio.CancelledError):await task
        self.assertEqual(self.broker.status_pending,{})
        self.broker.prepare(object())
        self.assertEqual((await self.broker.query_status(self.ws,DID))['status'],'unknown')
        self.assertEqual(len(self.frames),1)

    async def test_real_send_handler_returns_phase_after_durable_receipt(self):
        def respond(ws,env):
            if env['meta'].get('type')=='delivery_status_query_v1':r=self.status_response(env)
            else:r={'from':'workpulse#fixture','to':'seat#fixture','meta':{'type':'outbound_receipt','version':1,'nonce':env['meta']['outbound_receipt_nonce'],'source_message_id':env['id'],'delivery_id':DID,'state':'queued','durable':True}}
            self.broker.receive(ws,r)
        self.on_FFFA=respond
        helper=SessionHelper.__new__(SessionHelper);helper.outbound_receipts=self.broker;helper.book=SimpleNamespace(key_id='fixture',self_addr='seat#fixture')
        handler=helper._make_send_handler(self.ws)
        got=await handler('peer','synthetic',{})
        self.assertTrue(got['sent']);self.assertEqual(got['phase'],'hub_durable_queued');self.assertEqual(got['delivery_id'],DID)
        self.assertEqual(got['outcome'],'accepted');self.assertEqual(got['inbox_lag'],{'disk_not_admitted_count':1})
        self.assertEqual(len(self.frames),2)
        rid='b'*32
        sub=await handler.submit_request('peer','synthetic',{},rid)
        self.assertEqual(sub['outcome'],'accepted');self.assertEqual(sub['phase'],'hub_durable_queued')
        self.assertEqual(sub['request_id'],rid);self.assertEqual(sub['status_ref'],DID)
        self.assertEqual(len(self.frames),4)

    async def test_backlog_negotiation_and_reconnect_keep_current_scope(self):
        self.assertFalse(self.broker.receiver_backlog_v1,'DBL_OLD_CAP_NO_BACKLOG')
        self.broker.prepare(self.ws)
        self.broker.receive(self.ws, {'from':'workpulse#fixture','to':'seat#fixture',
            'meta':{'type':'outbound_capabilities','version':1,'nonce':self.broker.cap_nonce,
                    'durable_agent_queue':True,'receiver_backlog_v1':True}})
        self.assertTrue(self.broker.receiver_backlog_v1,'DBL_CAP_OPTIN')
        self.broker.abort(object())
        self.assertTrue(self.broker.receiver_backlog_v1,'DBL_OLD_CLOSE_CANNOT_RESET_NEW_CAP')
        def respond(ws,env):
            self.assertTrue(env['meta']['receiver_backlog_v1'],'DBL_STATUS_OPTIN')
            self.broker.receive(ws,self.status_response(env))
        self.on_FFFA=respond
        self.assertTrue((await self.broker.query_status(self.ws,DID))['ok'])
        self.broker.abort(self.ws)
        self.assertFalse(self.broker.receiver_backlog_v1)

    async def test_receipt_advisory_does_not_change_outcome(self):
        from sessionhelper.outbound_receipt import unknown_receiver_backlog
        expected=unknown_receiver_backlog()
        def respond(ws,env):
            if env['meta'].get('type')=='delivery_status_query_v1':
                response=self.status_response(env)
                response['meta']['result'].update(receiver_backlog=expected,receiver_backlog_level='unknown')
            else:
                response={'from':'workpulse#fixture','to':'seat#fixture','meta':{
                    'type':'outbound_receipt','version':1,'nonce':env['meta']['outbound_receipt_nonce'],
                    'source_message_id':env['id'],'delivery_id':DID,'state':'queued','durable':True,
                    'receiver_backlog':expected,'receiver_backlog_level':'unknown'}}
            self.broker.receive(ws,response)
        self.on_FFFA=respond
        helper=SessionHelper.__new__(SessionHelper);helper.outbound_receipts=self.broker
        helper.book=SimpleNamespace(key_id='fixture',self_addr='seat#fixture')
        result=await helper._make_send_handler(self.ws)('peer','synthetic',{})
        self.assertEqual(result['outcome'],'accepted','DBL_OUTCOME_UNCHANGED')
        self.assertEqual(result['receiver_backlog'],expected,'DBL_RECEIPT_ADDITIVE')

    async def test_status_enrichment_is_bounded_and_preserves_local_outcome(self):
        import tempfile,time
        from pathlib import Path
        from sessionhelper.outbound_recovery import OutboundRecovery
        self.broker.receiver_backlog_v1=True
        self.broker.recovery={'sender_id':'sender','targets':[]}
        with tempfile.TemporaryDirectory(prefix='p2a-budget-') as root:
            recovery=OutboundRecovery(str(Path(root)/'out.db'),self.broker,lambda:'seat#fixture')
            recovery.queue.update_peer('sender',[{'agent_id':'target','full_name':'target.owner','aliases':['target']}])
            recovery.queue.submit('caller','target','synthetic',{})
            recovery.queue.claim('writer','sender')
            recovery.queue.finish('caller','writer',phase='hub_durable_queued',delivery_id=DID)
            # Real broker/future waits for a WS response that never arrives,
            # as with the Hub's existing drop-on-rate-limit policy.
            began=time.monotonic()
            result=await recovery.handler().status('caller')
            self.assertLess(time.monotonic()-began,3,'P2D_STATUS_BOUNDED_QUERY')
            self.assertEqual(result['outcome'],'accepted')
            self.assertNotIn('receiver_backlog',result,'DBL_MISSING_OBSERVATION_OMITTED')
            self.assertEqual(len(self.frames),1,'P2D_EXPLICIT_STATUS_ONE_QUERY')
            self.assertEqual(self.frames[0]['meta']['type'],'delivery_status_query_v1')


    async def test_request_id_ipc_local_acceptance_never_queries_hub(self):
        import tempfile
        from pathlib import Path
        from sessionhelper.ipc_listener import serve_ipc
        from sessionhelper.outbound_recovery import OutboundRecovery
        self.broker.recovery={'sender_id':'sender','targets':[]}
        with tempfile.TemporaryDirectory(prefix='p2d-local-status-') as root:
            recovery=OutboundRecovery(str(Path(root)/'out.db'),self.broker,lambda:'seat#fixture')
            recovery.queue.update_peer('sender',[{'agent_id':'target','full_name':'target.owner','aliases':['target']}])
            recovery.queue.submit('caller','target','synthetic',{})
            recovery.queue.claim('writer','sender')
            recovery.queue.finish('caller','writer',phase='hub_durable_queued',delivery_id=DID)
            sock=str(Path(root)/'ipc.sock')
            bound=asyncio.Event()
            task=asyncio.create_task(serve_ipc(sock,recovery.handler(),bound=bound))
            try:
                await asyncio.wait_for(bound.wait(),2)
                with patch.object(mcp_shim,'_IPC_SOCK',sock):
                    got=await asyncio.to_thread(mcp_shim._ipc_request,
                        {'type':'mcp_send_status','request_id':'caller'})
                self.assertEqual(got['phase'],'hub_durable_queued',
                    'P2D_REQUEST_ID_LOCAL_ACCEPTANCE')
                self.assertEqual(got['delivery_id'],DID)
                self.assertEqual(self.frames,[],'P2D_REQUEST_ID_ZERO_HUB_RPC')
            finally:
                task.cancel()
                try:await task
                except asyncio.CancelledError:pass

    async def test_delivery_id_ipc_remains_live_hub_query(self):
        import tempfile
        from pathlib import Path
        from sessionhelper.ipc_listener import serve_ipc
        from sessionhelper.outbound_recovery import OutboundRecovery
        self.broker.recovery={'sender_id':'sender','targets':[]}
        self.on_FFFA=lambda ws,env:self.broker.receive(ws,self.status_response(env))
        with tempfile.TemporaryDirectory(prefix='p2d-live-status-') as root:
            recovery=OutboundRecovery(str(Path(root)/'out.db'),self.broker,lambda:'seat#fixture')
            helper=SessionHelper.__new__(SessionHelper)
            helper.outbound_receipts=self.broker
            helper.book=SimpleNamespace(key_id='fixture',self_addr='seat#fixture')
            sock=str(Path(root)/'ipc.sock')
            bound=asyncio.Event()
            task=asyncio.create_task(serve_ipc(sock,recovery.handler(),bound=bound,
                delivery_status_handler=helper._make_delivery_status_handler(self.ws)))
            try:
                await asyncio.wait_for(bound.wait(),2)
                with patch.object(mcp_shim,'_IPC_SOCK',sock):
                    got=await asyncio.to_thread(mcp_shim._ipc_request,
                        {'type':'delivery_status_v1','delivery_id':DID})
                self.assertEqual(got.get('phase'),'adapter_queued',
                    'P2D_DELIVERY_ID_LIVE_HUB_RESULT')
                self.assertEqual(len(self.frames),1,'P2D_DELIVERY_ID_ONE_HUB_RPC')
                self.assertEqual(self.frames[0]['meta']['type'],'delivery_status_query_v1')
            finally:
                task.cancel()
                try:await task
                except asyncio.CancelledError:pass

    async def test_legacy_send_marks_unknown_once(self):
        self.broker.prepare(self.ws)
        helper=SessionHelper.__new__(SessionHelper);helper.outbound_receipts=self.broker;helper.book=SimpleNamespace(key_id='fixture',self_addr='seat#fixture')
        got=await helper._make_send_handler(self.ws)('peer','synthetic',{})
        self.assertEqual(got['phase'],'unknown');self.assertTrue(got['sent']);self.assertEqual(len(self.frames),1)

    async def test_real_ipc_shim_roundtrip_and_restricted_modes(self):
        import tempfile
        from pathlib import Path
        from sessionhelper.ipc_listener import serve_ipc
        calls=[]
        async def status(args):calls.append(args);return {'ok':True,'delivery_id':DID,'phase':'adapter_queued'}
        async def send(*args):raise AssertionError('read-only query invoked sender')
        with tempfile.TemporaryDirectory(prefix='lag-ipc-') as root:
            sock=str(Path(root)/'ipc.sock')
            for mode in ('normal','upload_only','send_body_only'):
                bound=asyncio.Event();task=asyncio.create_task(serve_ipc(sock,send,bound=bound,delivery_status_handler=status,upload_only=mode=='upload_only',send_body_only=mode=='send_body_only'))
                try:
                    await asyncio.wait_for(bound.wait(),2)
                    with patch.object(mcp_shim,'_IPC_SOCK',sock):
                        if mode=='normal':
                            got=await asyncio.to_thread(mcp_shim._delivery_status,{'delivery_id':DID})
                            self.assertEqual(got['phase'],'adapter_queued')
                        else:
                            with self.assertRaises(mcp_shim._IPCFailure):await asyncio.to_thread(mcp_shim._delivery_status,{'delivery_id':DID})
                finally:
                    task.cancel()
                    try:await task
                    except asyncio.CancelledError:pass
        self.assertEqual(len(calls),1)

class StatusToolTest(unittest.TestCase):
    def test_strict_readonly_query_no_extra_priority_or_cross_agent_selector(self):
        with patch.object(mcp_shim,'_ipc_request',return_value={'ok':True}) as ipc:
            self.assertTrue(mcp_shim._delivery_status({'delivery_id':DID})['ok'])
            ipc.assert_called_once_with({'type':'delivery_status_v1','delivery_id':DID})
            for args in ({}, {'delivery_id':'bad'}, {'delivery_id':DID,'urgent':True}, {'delivery_id':DID,'agent':'other'}):
                with self.assertRaises(ValueError):mcp_shim._delivery_status(args)
        self.assertNotIn('urgent',mcp_shim._SEND_TOOL_SCHEMA['properties'])



class ReceiverBacklogTest(unittest.TestCase):
    def test_counts_are_exact_seat_unadmitted_and_read_only(self):
        import tempfile
        from pathlib import Path
        from sessionhelper.inbox import DeliveryInbox
        with tempfile.TemporaryDirectory() as td:
            inbox = DeliveryInbox(str(Path(td) / 'inbox.db'), session_name='seat')
            for i, state in enumerate(('received','processing','admission_unknown','processing','processed','failed')):
                did='dw-dlv_'+str(i)*32
                inbox.accept(did, {'id':'m'+str(i),'from':'sender#test','body':'synthetic','meta':{}})
                with inbox._connect() as db:
                    db.execute("UPDATE delivery_inbox SET state=?,received_at=?,admitted_at=? WHERE delivery_id=?",
                               (state,100+i,150 if i==3 else None,did))
            other = DeliveryInbox(inbox.path, session_name='other')
            other.accept('dw-dlv_'+'9'*32, {'body':'other seat','meta':{}})
            with inbox._connect() as db:
                before=[tuple(row) for row in db.execute('SELECT * FROM delivery_inbox ORDER BY session_name,delivery_id')]
            self.assertEqual(inbox.backlog_counts(now=1000),(2,900),'DBL_LOCAL_SCOPE_AND_ADMISSION')
            self.assertEqual(inbox.progress.snapshot()['dispatch_unknown_count'],1,
                             'HPC_UNKNOWN_SEPARATE_FROM_P2A_PENDING')
            with inbox._connect() as db:
                after=[tuple(row) for row in db.execute('SELECT * FROM delivery_inbox ORDER BY session_name,delivery_id')]
            self.assertEqual(before,after,'DBL_LOCAL_READ_ONLY')
            with self.assertRaises(ValueError):inbox.backlog_counts(now=10)

    def test_telemetry_never_waits_for_business_mutex_or_creates_missing_db(self):
        import tempfile
        import threading
        from pathlib import Path
        from sessionhelper.inbox import DeliveryInbox
        with tempfile.TemporaryDirectory() as td:
            inbox=DeliveryInbox(str(Path(td)/'inbox.db'),session_name='seat')
            done=threading.Event();errors=[]
            def read():
                try:inbox.backlog_counts()
                except Exception as exc:errors.append(type(exc).__name__)
                finally:done.set()
            with inbox._lock:
                thread=threading.Thread(target=read);thread.start();completed=done.wait(2)
            thread.join(3)
            self.assertTrue(completed,'DBL_TELEMETRY_NO_BUSINESS_LOCK')
            self.assertEqual(errors,[])
            Path(inbox.path).rename(Path(td)/'retained.db')
            with self.assertRaises(Exception):inbox.backlog_counts()
            self.assertFalse(Path(inbox.path).exists(),'DBL_TELEMETRY_MUST_NOT_CREATE_DB')

    def test_legacy_saved_receipt_is_not_model_admission(self):
        import tempfile
        from pathlib import Path
        from sessionhelper.inbox import DeliveryInbox
        with tempfile.TemporaryDirectory() as td:
            inbox=DeliveryInbox(str(Path(td)/'inbox.db'),session_name='seat')
            inbox.accept(DID,{'id':'legacy-message','body':'synthetic','meta':{}})
            inbox.progress.mark(DID,'adapter_queued')
            inbox.claim_next();inbox.finish(DID)
            self.assertEqual(inbox.backlog_counts()[0],1,'DBL_LEGACY_SAVED_NOT_ADMITTED')
            inbox.progress.mark(DID,'model_admitted')
            self.assertEqual(inbox.backlog_counts()[0],0,'DBL_LEGACY_REAL_ADMISSION')

    def test_busy_long_turn_failures_and_ack_never_do_io(self):
        from unittest.mock import Mock
        app=SessionHelper.__new__(SessionHelper)
        app.cfg=SimpleNamespace(mode='driver')
        app.delivery_inbox=SimpleNamespace(backlog_counts=Mock(return_value=(2,45)))
        activity=Mock(return_value=(True,('private-delivery','private-turn')))
        app.adapter=SimpleNamespace(backlog_activity=activity)
        app.book=SimpleNamespace(key_id='fixture',self_addr='seat#fixture')
        with patch('sessionhelper.app.time.monotonic',return_value=100):s=app._sample_receiver_backlog()
        self.assertTrue(s['available']);self.assertTrue(s['busy']);self.assertFalse(s['long_turn'])
        with patch('sessionhelper.app.time.monotonic',return_value=1900):s=app._sample_receiver_backlog()
        self.assertTrue(s['long_turn'],'DBL_LONG_TURN')
        self.assertNotIn('private-',json.dumps(s),'DBL_NO_PRIVATE_IDS')
        activity.return_value=(True,('new-delivery','new-turn'))
        with patch('sessionhelper.app.time.monotonic',return_value=1901):s=app._sample_receiver_backlog()
        self.assertFalse(s['long_turn'],'DBL_TURN_GENERATION_RESET')
        app._receiver_backlog_cached=(s,100,None)
        app.delivery_inbox.backlog_counts.reset_mock()
        app.delivery_inbox.backlog_counts.side_effect=AssertionError('must not read on ACK path')
        with patch('sessionhelper.app.time.monotonic',return_value=115):ack=app.delivery_ack(DID,'queued')
        self.assertEqual(ack['meta']['receiver_backlog'],dict(s,age_ms=15000),'DBL_ACK_AGE_PIGGYBACK')
        app.delivery_inbox.backlog_counts.assert_not_called()
        failed=app._sample_receiver_backlog()
        self.assertFalse(failed['available']);self.assertIsNone(failed['local_pending'],'DBL_FAILURE_NOT_ZERO')


class ReceiverBacklogHeartbeatTest(unittest.IsolatedAsyncioTestCase):
    def make_app(self):
        from unittest.mock import Mock
        app=SessionHelper.__new__(SessionHelper)
        app.cfg=SimpleNamespace(mode='driver',key_id='fixture')
        app.book=SimpleNamespace(self_addr='seat#fixture',key_id='fixture')
        app.delivery_inbox=SimpleNamespace(backlog_counts=Mock(return_value=(1,2000)))
        app.adapter=SimpleNamespace(backlog_activity=Mock(return_value=(False,None)))
        return app

    async def test_old_hub_has_no_unknown_control_or_snapshot(self):
        app=self.make_app();frames=[]
        class WS:
            response=SimpleNamespace(headers={})
            async def send(self,raw):frames.append(raw)
        task=asyncio.create_task(app.receiver_backlog_loop(WS()))
        await asyncio.sleep(0)
        self.assertEqual(frames,[],'DBL_OLD_HUB_NO_NEW_KIND')
        self.assertNotIn('receiver_backlog',app.delivery_ack(DID,'queued')['meta'])
        app.delivery_inbox.backlog_counts.assert_not_called()
        task.cancel()
        with self.assertRaises(asyncio.CancelledError):await task

    async def test_negotiated_heartbeat_carries_same_cached_snapshot(self):
        app=self.make_app();frames=[];acks=[]
        class WS:
            response=SimpleNamespace(headers={'X-DW-Receiver-Backlog':'receiver-backlog/v1'})
            async def send(self,raw):
                frames.append(json.loads(raw));acks.append(app.delivery_ack(DID,'queued'))
                raise asyncio.CancelledError()
        with self.assertRaises(asyncio.CancelledError):await app.receiver_backlog_loop(WS())
        self.assertEqual(len(frames),1)
        self.assertEqual(frames[0]['meta']['type'],'receiver_backlog_v1')
        self.assertEqual(frames[0]['body'],'')
        self.assertTrue(frames[0]['meta']['no_mirror'])
        ack_sample=acks[0]['meta']['receiver_backlog'];frame_sample=frames[0]['meta']['receiver_backlog']
        self.assertGreaterEqual(ack_sample.pop('age_ms'),frame_sample.pop('age_ms'))
        self.assertEqual(ack_sample,frame_sample,'DBL_SAME_SOURCE')
        self.assertIsNone(app._receiver_backlog_cached)


class ReceiverBacklogDurableStatusTest(unittest.IsolatedAsyncioTestCase):
    async def test_local_acceptance_immediate_and_status_readonly_after_revoke(self):
        import tempfile
        from pathlib import Path
        from unittest.mock import AsyncMock
        from sessionhelper.outbound_recovery import OutboundRecovery
        from sessionhelper.outbound_receipt import unknown_receiver_backlog
        with tempfile.TemporaryDirectory(prefix='p2a-outbox-') as root:
            broker=SimpleNamespace(recovery={'sender_id':'sender','targets':[]},
                receiver_backlog_v1=True,resolver=None,connection=object(),external=None,
                query_status=AsyncMock(return_value={'ok':True,'delivery_id':DID,
                    'delivery_state':'queued','queue_position':1,'terminal_reason':None,'withdrawn':False,
                    'phase':'terminal','outcome':'definitive_failure',
                    'receiver_backlog':dict(unknown_receiver_backlog(),hub_queued=3),'receiver_backlog_level':'unknown'}))
            recovery=OutboundRecovery(str(Path(root)/'out.db'),broker,lambda:'sender#owner')
            recovery.queue.update_peer('sender',[{'agent_id':'target','full_name':'target.owner','aliases':['target']}])
            handler=recovery.handler()
            local=await handler.submit_request('target','synthetic',{},'caller')
            self.assertEqual(local['outcome'],'accepted')
            self.assertNotIn('receiver_backlog',local,'DBL_LOCAL_ACCEPTANCE_NO_WAIT')
            broker.query_status.assert_not_awaited()
            self.assertIsNotNone(recovery.queue.claim('writer','sender'))
            self.assertTrue(recovery.queue.finish('caller','writer',phase='hub_durable_queued',delivery_id=DID))
            status=await handler.status('caller')
            self.assertEqual(status['outcome'],'accepted')
            self.assertEqual(status['receiver_backlog']['hub_queued'],3,'P2D_STATUS_ADDITIVE_BACKLOG')
            self.assertEqual((status['delivery_state'],status['queue_position'],status['withdrawn']),('queued',1,False))
            self.assertEqual((status['outcome'],status['phase']),('accepted','hub_durable_queued'),'P2D_REMOTE_CANNOT_OVERWRITE_LOCAL')
            broker.query_status.assert_awaited_once_with(broker.connection,DID)
            broker.query_status.return_value={'ok':False,'status':'denied'}
            revoked=await handler.status('caller')
            self.assertEqual(revoked['outcome'],'accepted','DBL_REVOKE_DOES_NOT_UNSEND')
            self.assertNotIn('receiver_backlog',revoked,'DBL_NO_CACHED_VIEW_AFTER_REVOKE')
            self.assertNotIn('delivery_state',revoked,'P2D_DENIED_NOT_CACHED')
            self.assertEqual(recovery.queue.status('caller')['phase'],'hub_durable_queued','DBL_READ_DID_NOT_REQUEUE')
            self.assertIsNone(recovery.queue.claim('another-writer','sender'),'DBL_STATUS_NEVER_REPLAYS')
            # External MCP/lite aggregation is P2f, not this session-delivery
            # visibility slice. Do not add unsupported remote queries or hints.
            await handler.submit_request('target','synthetic second',{},'external')
            recovery.queue.claim('writer','sender')
            recovery.queue.finish('external','writer',phase='hub_durable_queued',delivery_id='dw-ext_'+'a'*64)
            broker.query_status.reset_mock()
            external=await handler.status('external')
            self.assertEqual(external['outcome'],'accepted')
            self.assertNotIn('receiver_backlog',external,'DBL_P2F_NOT_IMPLEMENTED')
            broker.query_status.assert_not_awaited()



class DeliveryStatusProjectionTest(unittest.TestCase):
    def test_closed_public_shape(self):
        from sessionhelper.outbound_receipt import checked_delivery_status
        good={'ok':True,'delivery_id':DID,'delivery_state':'queued','queue_position':2,
              'terminal_reason':None,'withdrawn':False}
        self.assertEqual(checked_delivery_status(good,DID),dict(delivery_state='queued',queue_position=2,terminal_reason=None,withdrawn=False))
        for key,value in [('delivery_state','private'),('queue_position',0),('queue_position',True),
                          ('terminal_reason','raw SQL path'),('withdrawn',True)]:
            with self.subTest(key=key,value=value):
                self.assertIsNone(checked_delivery_status(dict(good,**{key:value}),DID))
        self.assertIsNone(checked_delivery_status(dict(good,delivery_state='dead'),DID),'P2D_NONQUEUE_POSITION_NULL')
        withdrawn=dict(good,delivery_state='withdrawn',queue_position=None,terminal_reason='withdrawn_by_sender',withdrawn=True)
        self.assertEqual(checked_delivery_status(withdrawn,DID)['terminal_reason'],'withdrawn_by_sender')


class ReceiverBacklogCLICompatibilityTest(unittest.TestCase):
    @unittest.skipUnless(all(subprocess.run(['git','-C',str(Path(__file__).resolve().parents[3]),'cat-file','-e',commit+'^{commit}'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL).returncode == 0 for commit in ('0a67d284ee73b186d727ba980c12c736cc2e7862','1d5941bc690182d7c54250833e665229f9614cb5')), 'parentless OSS snapshot intentionally omits historical CLI sources')
    def test_real_cli_rc_matrix_old_and_new_with_extra_fields(self):
        import copy
        import hashlib
        import os
        from pathlib import Path
        import socket
        import subprocess
        import sys
        import tempfile
        import threading
        root=Path(__file__).resolve().parents[3]
        scripts={
            'r691b':subprocess.check_output(['git','show','0a67d284ee73b186d727ba980c12c736cc2e7862:tools/sessionhelper/sessionhelper/send_dingwei.py'],cwd=root),
            'r701':subprocess.check_output(['git','show','1d5941bc690182d7c54250833e665229f9614cb5:tools/sessionhelper/sessionhelper/send_dingwei.py'],cwd=root),
            'candidate':(root/'tools/sessionhelper/sessionhelper/send_dingwei.py').read_bytes(),
        }
        backlog=dict(hub_queued=5,receiver_local_pending=7,receiver_busy=True,receiver_long_turn=False,
                     oldest_pending_age_seconds=1900,as_of='2026-12-03T00:00:00Z',stale=False)
        modes=[('accepted-local','accepted','local_queued','local_helper',0),
               ('accepted-hub','accepted','hub_durable_queued','hub',0),
               ('unknown','unknown','unknown','unknown',2),
               ('definitive','definitive_failure','rejected','none',1)]
        with tempfile.TemporaryDirectory(prefix='p2c.') as td:
            path=Path(td);sockpath=str(path/'ipc.sock')
            with socket.socket(socket.AF_UNIX,socket.SOCK_STREAM) as listener:
                listener.bind(sockpath);listener.listen(1);listener.settimeout(5)
                for name,source in scripts.items():
                    cli=path/(name+'.py');cli.write_bytes(source)
                    for kind,outcome,phase,accepted_by,expected in modes:
                        for extra in (False,True):
                            with self.subTest(client=name,kind=kind,extra=extra):
                                rid='compat-'+name+'-'+kind+'-'+str(extra)
                                out=dict(request_id=rid,source_message_id='a'*32,outcome=outcome,phase=phase,accepted_by=accepted_by,
                                         reason='compat_fixture',retryable=False)
                                if accepted_by=='hub':out['delivery_id']=DID
                                if extra:out.update(receiver_backlog=backlog,receiver_backlog_level='notice')
                                if extra and accepted_by=='hub':out.update(delivery_state='queued',queue_position=1,terminal_reason=None,withdrawn=False)
                                errors=[];requests=[]
                                def answer(result=copy.deepcopy(out)):
                                    try:
                                        conn,_=listener.accept()
                                        with conn:
                                            conn.settimeout(5);raw=b''
                                            while b'\n' not in raw:raw+=conn.recv(4096)
                                            requests.append(json.loads(raw.split(b'\n',1)[0]))
                                            conn.sendall(json.dumps(dict(ok=True,request_id=rid,outcome=result)).encode()+b'\n')
                                    except Exception as exc:errors.append(type(exc).__name__)
                                th=threading.Thread(target=answer,daemon=True);th.start()
                                env={'PATH':os.environ.get('PATH','/usr/bin:/bin'),'HOME':td,'TMPDIR':td,'SH_MCP_IPC_SOCK':sockpath}
                                run=subprocess.run([sys.executable,str(cli),'--status',rid],env=env,cwd=td,text=True,capture_output=True,timeout=8)
                                th.join(6)
                                self.assertFalse(errors,'DBL_COMPAT_IPC_FIXTURE '+str(errors));self.assertFalse(th.is_alive())
                                self.assertEqual(run.returncode,expected,'DBL_RC_COMPAT '+name+' '+kind+' '+run.stderr)
                                response=json.loads(run.stdout.splitlines()[0]);self.assertEqual(response['outcome'],outcome)
                                self.assertEqual(requests,[{'type':'mcp_send_status','request_id':rid}],'DBL_STATUS_NEVER_RESENDS')
                                if extra:self.assertEqual(response['receiver_backlog'],backlog,'DBL_LEGACY_PRESERVES_ADDITIVE_OBJECT')
                                if extra and accepted_by=='hub':self.assertEqual(response['delivery_state'],'queued','P2D_LEGACY_PRESERVES_STATE')
                                print('DBL_COMPAT_ROW '+json.dumps(dict(client=name,source_sha256=hashlib.sha256(source).hexdigest(),kind=kind,extra=extra,rc=run.returncode)))

    def test_explicit_backlog_cli_only_uses_existing_readonly_ipc(self):
        import os,socket,subprocess,sys,tempfile,threading
        from pathlib import Path
        root=Path(__file__).resolve().parents[3]
        script=root/'tools/sessionhelper/sessionhelper/send_dingwei.py'
        snapshot=dict(hub_queued=5,receiver_local_pending=7,receiver_busy=True,
            receiver_long_turn=False,oldest_pending_age_seconds=1900,
            as_of='2026-12-03T00:00:00Z',stale=False)
        for mode,expected in (('ready',0),('cold',0),('denied',1),('unknown',2)):
            with self.subTest(mode=mode),tempfile.TemporaryDirectory(prefix='p2b.') as td:
                address=str(Path(td)/'ipc.sock');requests=[]
                result={'ok':mode in ('ready','cold'),'status':'ok' if mode in ('ready','cold') else mode}
                if mode=='ready':result.update(receiver_backlog=snapshot,receiver_backlog_level='notice',delivery_id=DID,delivery_state='queued',queue_position=1,terminal_reason=None,withdrawn=False)
                with socket.socket(socket.AF_UNIX,socket.SOCK_STREAM) as listener:
                    listener.bind(address);listener.listen(1);listener.settimeout(3)
                    def answer():
                        conn,_=listener.accept()
                        with conn:
                            raw=b''
                            while b'\n' not in raw:raw+=conn.recv(4096)
                            requests.append(json.loads(raw.split(b'\n',1)[0]))
                            conn.sendall(json.dumps({'ok':True,'outcome':result}).encode()+b'\n')
                    thread=threading.Thread(target=answer,daemon=True);thread.start()
                    run=subprocess.run([sys.executable,str(script),'--backlog',DID],
                        env={'PATH':os.environ.get('PATH','/usr/bin:/bin'),'HOME':td,'SH_MCP_IPC_SOCK':address},
                        cwd=td,text=True,capture_output=True,timeout=5)
                    thread.join(4)
                self.assertFalse(thread.is_alive())
                self.assertEqual(requests,[{'type':'delivery_status_v1','delivery_id':DID}],'DBL_BACKLOG_CLI_READ_ONLY')
                self.assertEqual(run.returncode,expected,'DBL_BACKLOG_CLI_RC')
                self.assertEqual(json.loads(run.stdout),result)
                self.assertFalse((Path(td)/'.dingwei/outbound-caller.db').exists(),'DBL_BACKLOG_QUERY_NO_CALLER_JOURNAL')
                if mode=='ready':
                    self.assertIn('Hub排队 5',run.stderr,'DBL_BACKLOG_CLI_PRESENTATION')
                    self.assertIn('等待派发位置 1',run.stderr,'P2D_BACKLOG_STATE_PRESENTATION')
                elif mode=='cold':self.assertIn('尚未就绪',run.stderr)

if __name__=='__main__':unittest.main()
