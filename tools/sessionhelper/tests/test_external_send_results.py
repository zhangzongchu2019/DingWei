import asyncio
import json
import os
from pathlib import Path
import runpy
import sqlite3
import tempfile
import unittest
from unittest import mock

from sessionhelper.outbound_receipt import OutboundReceiptBroker
from sessionhelper.outbound_recovery import OutboundRecovery
from sessionhelper.send_dingwei import checked_outcome


try:
    from _home_isolation import HomeIsolation
except ImportError:
    from tests._home_isolation import HomeIsolation
_HOME = HomeIsolation()
def setUpModule():
    _HOME.start()
def tearDownModule():
    _HOME.finish()


class ExternalResultTest(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.broker = OutboundReceiptBroker(['sender', 'sender.zzc'])
        self.source = 'sender#enrolled'
        self.writer = OutboundRecovery(str(Path(self.temp.name)/'outbound.db'),self.broker,
                                       lambda:self.source,lambda:{})
        self.handler = self.writer.handler()
        self.native = {}
        self.mode = 'sent'
        self.ws = self.connect()

    def connect(self, stable='stable-agent', negotiate=True):
        owner = self
        class WS:
            def __init__(self):self.frames=[]
            async def send(self, raw):
                env=json.loads(raw);self.frames.append(env)
                if not negotiate:return
                query=env.get('meta',{}).get('type')=='external_send_status_query_v1'
                if query:
                    source=env['meta']['source_message_id'];digest=env['meta']['request_digest'];nonce=env['meta']['nonce']
                else:
                    source=env['id'];digest=env['meta']['external_request_digest'];nonce=env['meta']['external_send_nonce']
                    owner.native[source]='om_FAKE00_'+source
                sent=source in owner.native and owner.mode=='sent'
                state='external_sent' if sent else ('unknown' if owner.mode=='missing' else 'queued')
                result={'from':'workpulse#u_fixture','to':'sender#u_fixture','meta':{
                    'type':'external_send_status_result_v1' if query else 'external_send_receipt_v1',
                    'version':1,'nonce':nonce,'source_message_id':source,'request_digest':digest,
                    'state':state,'durable':owner.mode!='missing','external_message_id':owner.native.get(source,'')}}
                owner.broker.receive(self,result)
        ws=WS();caps=self.broker.prepare(ws)
        if negotiate:
            self.broker.receive(ws,{'from':'workpulse#u_fixture','to':'sender#u_fixture','meta':{
                'type':'outbound_capabilities','version':1,'external_send_receipt_v1':True,
                'external_send_cap_nonce':caps['external_send_cap_nonce'],'external_sender_agent_id':stable}})
        return ws

    async def submit(self, rid='request', body='正文 canary-body', target='ou_FAKE004#u_fixture#ExampleBot_FAKE_TEST_ONLY'):
        return await self.handler.submit_request(target,body,{'ipc_body_amr_v1':True},rid)

    async def test_immediate_api_receipt_persisted_and_duplicate_body_never_replayed(self):
        result=await self.submit()
        self.assertEqual((result['phase'],result['accepted_by'],result['confirmation']),('external_sent','feishu_api','api_accepted'))
        self.assertEqual(checked_outcome(result,'request'),result)
        self.assertEqual(len(self.ws.frames),1)
        frame=self.ws.frames[0]
        self.assertEqual(frame['id'],result['source_message_id'])
        self.assertTrue(frame['meta']['ipc_body_amr_v1'])
        self.assertNotIn('outbound_recovery_v1',frame['meta'])
        self.assertEqual(await self.submit(),result)
        self.assertEqual(len(self.ws.frames),1)
        with self.writer.queue.db() as db:
            self.assertEqual(db.execute('SELECT count(*) FROM outbound_request').fetchone()[0],0)
            self.assertEqual(db.execute('SELECT state FROM outbound_external_result_v1').fetchone()[0],'external_sent')
        self.assertEqual(self.broker.external.pending,{})

    async def test_restart_and_reauthentication_status_only_has_control_frame(self):
        self.mode='queued';before=await self.submit()
        self.assertEqual(before['phase'],'unknown')
        old=self.ws;self.broker.abort(old);self.mode='sent';self.ws=self.connect()
        self.writer=OutboundRecovery(self.writer.queue.path,self.broker,lambda:self.source,lambda:{})
        self.handler=self.writer.handler()
        result=await self.handler.status('request')
        self.assertEqual(result['phase'],'external_sent')
        self.assertEqual(len(old.frames),1)
        self.assertEqual(len(self.ws.frames),1)
        self.assertEqual(self.ws.frames[0]['body'],'')
        self.assertEqual(self.ws.frames[0]['meta']['type'],'external_send_status_query_v1')
        self.assertEqual(result['source_message_id'],before['source_message_id'])

    async def test_legacy_unbound_unknown_is_not_bound_by_missing_hub_result(self):
        old=self.connect(negotiate=False)
        # With an explicit legacy owner the old one-shot path can reserve/send.
        self.source='sender#u_fixture'
        before=await self.submit()
        self.assertEqual(before['phase'],'unknown')
        self.broker.abort(old);self.mode='missing';self.ws=self.connect()
        result=await self.handler.status('request')
        self.assertEqual(result['phase'],'unknown')
        with self.writer.queue.db() as db:
            self.assertEqual(db.execute('SELECT count(*) FROM outbound_external_result_v1').fetchone()[0],0)
        self.assertEqual(len(old.frames),1)
        self.assertIs(old.frames[0]['meta']['external_send_receipt_v1'],False)
        self.assertTrue(all(f['body']=='' for f in self.ws.frames))

    async def test_same_name_new_stable_actor_cannot_read_prior_success(self):
        original=await self.submit();self.broker.abort(self.ws);self.ws=self.connect(stable='replacement-agent')
        result=await self.handler.status('request')
        self.assertNotIn('external_message_id',result)
        self.assertNotEqual(result.get('phase'),'external_sent')
        self.assertEqual(self.ws.frames,[])
        with self.writer.queue.db() as db:
            self.assertEqual(db.execute('SELECT external_message_id FROM outbound_external_result_v1').fetchone()[0],original['external_message_id'])

    async def test_semantic_conflict_cannot_reuse_fence_after_success(self):
        await self.submit();result=await self.submit(body='changed')
        self.assertEqual(result['reason'],'idempotency_conflict')
        self.assertEqual(len(self.ws.frames),1)

    async def test_five_column_old_writer_survives_new_companion_schema(self):
        await self.submit()
        with self.writer.queue.db() as db:
            self.assertEqual(len(db.execute('PRAGMA table_info(outbound_external_request)').fetchall()),5)
            db.execute('INSERT INTO outbound_external_request VALUES(?,?,?,?,?)',('legacy','f'*32,'sender#u_fixture','a'*64,1))
            self.assertEqual(db.execute('SELECT count(*) FROM outbound_external_request').fetchone()[0],2)
            row=dict(db.execute('SELECT * FROM outbound_external_result_v1 WHERE request_id=?',('request',)).fetchone())
        self.assertNotIn('canary-body',json.dumps(row))
        self.assertEqual(os.stat(self.writer.queue.path).st_mode & 0o777,0o600)

    async def test_wrong_nonce_stale_ws_or_weak_success_never_confirm(self):
        broker=self.broker;external=broker.external
        class WS:
            async def send(ws,raw):
                env=json.loads(raw);m=env['meta']
                base={'from':'workpulse#u_fixture','to':'sender#u_fixture','meta':{
                    'type':'external_send_receipt_v1','version':1,'source_message_id':env['id'],
                    'request_digest':m['external_request_digest'],'nonce':m['external_send_nonce'],
                    'state':'external_sent','durable':True,'external_message_id':'om_FAKE00'}}
                bad=json.loads(json.dumps(base));bad['meta']['nonce']='a'*32;ws.assertConsumed(broker,ws,bad)
                ws.assertConsumed(broker,object(),base)
                bad=json.loads(json.dumps(base));bad['meta']['durable']=1;ws.assertConsumed(broker,ws,bad)
                bad=json.loads(json.dumps(base));bad['meta']['external_message_id']='';ws.assertConsumed(broker,ws,bad)
            def assertConsumed(ws,broker,connection,frame):
                self.assertTrue(broker.receive(connection,frame))
        ws=WS();caps=broker.prepare(ws);broker.receive(ws,{'from':'workpulse#u_fixture','to':'sender#u_fixture','meta':{
            'type':'outbound_capabilities','version':1,'external_send_receipt_v1':True,'external_send_cap_nonce':caps['external_send_cap_nonce'],'external_sender_agent_id':'stable-agent'}})
        with self.assertRaises(asyncio.TimeoutError):
            await external.request(ws,'1'*32,'a'*64,'sender#u_fixture',to='ou_FAKE004#u_fixture#ExampleBot_FAKE_TEST_ONLY',body='body',timeout=.02)
        self.assertEqual(external.pending,{})
        self.assertTrue(broker.receive(ws,{'meta':{'type':'external_send_status_result_v1'}}))

    async def test_capability_independent_of_agent_directory_and_cancel_cleans_waiter(self):
        self.assertFalse(self.broker.negotiated)
        self.assertTrue(self.broker.external.ready(self.ws))
        self.assertIsNone(self.broker.recovery)
        class Held:
            async def send(_,raw):await asyncio.Event().wait()
        ws=Held();caps=self.broker.prepare(ws)
        self.broker.receive(ws,{'from':'workpulse#u_fixture','to':'sender#u_fixture','meta':{
            'type':'outbound_capabilities','version':1,'external_send_receipt_v1':True,'external_send_cap_nonce':caps['external_send_cap_nonce'],'external_sender_agent_id':'stable-agent'}})
        task=asyncio.create_task(self.broker.external.request(ws,'1'*32,'a'*64,'sender#u_fixture',to='ou_FAKE004#u_fixture#ExampleBot_FAKE_TEST_ONLY',body='body'))
        await asyncio.sleep(0);task.cancel('external shutdown')
        with self.assertRaises(asyncio.CancelledError):await task
        self.assertEqual(self.broker.external.pending,{})

    async def test_writer_revocation_after_fence_prevents_any_body_write(self):
        original=self.writer.queue.reserve_external
        def reserve_then_revoke(*args,**kwargs):
            result=original(*args,**kwargs)
            self.writer.release_writer_lock()
            return result
        with mock.patch.object(self.writer.queue,'reserve_external',side_effect=reserve_then_revoke):
            result=await self.submit()
        self.assertEqual(result['phase'],'unknown')
        self.assertEqual(self.ws.frames,[])
        with self.writer.queue.db() as db:
            self.assertEqual(db.execute('SELECT count(*) FROM outbound_external_request').fetchone()[0],1)

    async def test_live_app_requires_writer_flock_before_external_admission(self):
        self.writer._require_writer=True
        result=await self.submit()
        self.assertEqual(result['reason'],'external_transport_unavailable')
        self.assertEqual(self.ws.frames,[])
        with self.writer.queue.db() as db:
            self.assertEqual(db.execute('SELECT count(*) FROM outbound_external_request').fetchone()[0],0)
        # Real production run() acquires this flock before accepting a body.
        caps=self.broker.cap_nonce
        self.broker.receive(self.ws,{'from':'workpulse#u_fixture','to':'sender#u_fixture','meta':{
            'type':'outbound_capabilities','version':1,'nonce':caps,'durable_agent_queue':True,
            'outbound_recovery_v1':True,'sender_agent_id':'stable-agent','targets':[]}})
        task=asyncio.create_task(self.writer.run())
        try:
            for _ in range(100):
                if self.writer._writer_fd is not None:break
                await asyncio.sleep(.001)
            self.assertIsNotNone(self.writer._writer_fd)
            result=await self.submit()
            self.assertEqual(result['phase'],'external_sent')
            self.writer.release_writer_lock()
            result=await self.submit(rid='after-release')
            self.assertEqual(result['reason'],'external_transport_unavailable')
            self.assertEqual(len([f for f in self.ws.frames if f.get('body')]),1)
        finally:
            task.cancel()
            try:await task
            except asyncio.CancelledError:pass
            self.writer.release_writer_lock()

    async def test_live_sender_waits_for_capability_before_any_body(self):
        self.writer._require_writer=True
        caps=self.broker.prepare(self.ws)
        self.broker.receive(self.ws,{'from':'workpulse#u_fixture','to':'sender#u_fixture','meta':{
            'type':'outbound_capabilities','version':1,'nonce':caps['outbound_receipt_cap_nonce'],'durable_agent_queue':True,
            'outbound_recovery_v1':True,'sender_agent_id':'stable-agent','targets':[]}})
        writer_task=asyncio.create_task(self.writer.run())
        for _ in range(100):
            if self.writer._writer_fd is not None:break
            await asyncio.sleep(.001)
        self.assertIsNotNone(self.writer._writer_fd)
        entered=asyncio.Event();original=self.broker.external.wait_capability
        async def wait(ws):entered.set();return await original(ws)
        try:
            with mock.patch.object(self.broker.external,'wait_capability',side_effect=wait):
                send_task=asyncio.create_task(self.submit())
                await asyncio.wait_for(entered.wait(),1)
                self.assertEqual([f for f in self.ws.frames if f.get('body')],[])
                self.broker.receive(self.ws,{'from':'workpulse#u_fixture','to':'sender#u_fixture','meta':{
                    'type':'outbound_capabilities','version':1,'external_send_receipt_v1':True,
                    'external_send_cap_nonce':caps['external_send_cap_nonce'],'external_sender_agent_id':'stable-agent'}})
                result=await send_task
                self.assertEqual(result['phase'],'external_sent')
                self.assertEqual(len([f for f in self.ws.frames if f.get('body')]),1)
        finally:
            writer_task.cancel()
            try:await writer_task
            except asyncio.CancelledError:pass
            self.writer.release_writer_lock()

    async def test_production_app_wires_writer_requirement_without_test_environment_switch(self):
        from sessionhelper.app import SessionHelper
        from sessionhelper.config import Config
        root=Path(self.temp.name)/'app';root.mkdir()
        cfg=Config('sender','enrolled','SYNTHETIC',mode='echo',cli_FFE=str(root),state_dir=str(root),
                   codex_home=str(root/'codex'),inbox_db=str(root/'inbox.db'),mcp_ipc_sock=str(root/'ipc.sock'))
        helper=SessionHelper(cfg)
        class StopBeforeNetwork(Exception):pass
        seen={}
        def factory(*args,**kwargs):seen.update(kwargs);raise StopBeforeNetwork()
        with mock.patch('sessionhelper.outbound_recovery.OutboundRecovery',side_effect=factory):
            with self.assertRaises(StopBeforeNetwork):await helper.run_forever()
        self.assertIs(seen.get('require_writer'),True)

    async def test_result_retention_drops_detail_but_never_legacy_fence(self):
        result=await self.submit()
        with self.writer.queue.db() as db:
            db.execute('UPDATE outbound_external_result_v1 SET observed_at=0')
        # Expired local detail is not authority to replay a body. The Hub fact
        # is also represented as expired in this fixture, so only a query runs.
        self.mode='missing'
        status=await self.handler.status('request')
        self.assertEqual(status['phase'],'unknown')
        self.assertEqual(len([f for f in self.ws.frames if f['body']]),1)
        with self.writer.queue.db() as db:
            self.assertEqual(db.execute('SELECT count(*) FROM outbound_external_request').fetchone()[0],1)
            self.assertEqual(db.execute('SELECT count(*) FROM outbound_external_result_v1').fetchone()[0],0)
        self.assertNotIn('external_message_id',status)

    def test_standalone_send_script_has_strict_new_success_shape(self):
        module=runpy.run_path(str(Path(__file__).resolve().parents[1]/'sessionhelper/send_dingwei.py'))
        validate=module['checked_outcome']
        result={'request_id':'request','source_message_id':'1'*32,'phase':'external_sent','accepted_by':'feishu_api',
                'outcome':'accepted','external_message_id':'om_FAKE00','confirmation':'api_accepted','reason':'external_api_accepted'}
        self.assertEqual(validate(result,'request'),result)
        for value in ('','bad\nID','\ud800'):
            bad=dict(result,external_message_id=value)
            self.assertEqual(validate(bad,'request')['outcome'],'unknown')

    async def test_same_source_has_at_most_one_pending_query(self):
        outer=self
        sent=asyncio.Event()
        class WS:
            def __init__(ws):ws.frames=[]
            async def send(ws,raw):ws.frames.append(json.loads(raw));sent.set()
        ws=WS();caps=self.broker.prepare(ws)
        self.broker.receive(ws,{'from':'workpulse#u_fixture','to':'sender#u_fixture','meta':{
            'type':'outbound_capabilities','version':1,'external_send_receipt_v1':True,
            'external_send_cap_nonce':caps['external_send_cap_nonce'],'external_sender_agent_id':'stable-agent'}})
        external=self.broker.external
        task=asyncio.create_task(external.request(ws,'a'*32,'b'*64,self.source,timeout=1))
        await sent.wait()
        try:
            with self.assertRaisesRegex(RuntimeError,'external_result_capacity'):
                await external.request(ws,'a'*32,'b'*64,self.source,timeout=1)
            self.assertEqual(len(ws.frames),1)
        finally:
            task.cancel()
            with self.assertRaises(asyncio.CancelledError):await task
        self.assertEqual(external.pending,{})

    async def test_local_result_commit_failure_never_confirms_or_replays(self):
        from sessionhelper.outbound_queue import QueueCommitUnknown
        original=self.writer.queue.record_external_result
        def fail_after_receipt(*args,**kwargs):
            if len(args)>3 and args[3] is not None:raise QueueCommitUnknown()
            return original(*args,**kwargs)
        with mock.patch.object(self.writer.queue,'record_external_result',side_effect=fail_after_receipt):
            result=await self.submit()
        self.assertEqual(result['phase'],'unknown')
        self.assertNotIn('external_message_id',result)
        self.assertEqual(len([f for f in self.ws.frames if f.get('body')]),1)
        recovered=await self.handler.status('request')
        self.assertEqual(recovered['phase'],'external_sent')
        self.assertEqual(len([f for f in self.ws.frames if f.get('body')]),1)

    async def test_external_cancel_propagates_and_never_resends_fenced_body(self):
        entered=asyncio.Event()
        class WS:
            def __init__(ws):ws.frames=[]
            async def send(ws,raw):
                ws.frames.append(json.loads(raw));entered.set()
                await asyncio.Future()
        ws=WS();caps=self.broker.prepare(ws)
        self.broker.receive(ws,{'from':'workpulse#u_fixture','to':'sender#u_fixture','meta':{
            'type':'outbound_capabilities','version':1,'external_send_receipt_v1':True,
            'external_send_cap_nonce':caps['external_send_cap_nonce'],'external_sender_agent_id':'stable-agent'}})
        task=asyncio.create_task(self.submit())
        await entered.wait();task.cancel()
        with self.assertRaises(asyncio.CancelledError):await task
        self.assertEqual(self.broker.external.pending,{})
        self.assertEqual(len(ws.frames),1)
        self.broker.abort(ws)
        self.mode='missing';self.ws=self.connect()
        result=await self.submit()
        self.assertEqual(result['phase'],'unknown')
        self.assertTrue(all(not frame.get('body') for frame in self.ws.frames))
