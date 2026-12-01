import asyncio
import json
import os
import tempfile
import unittest
from sessionhelper.outbound_queue import OutboundQueue, QueueRejected
from sessionhelper.outbound_receipt import OutboundReceiptBroker
from sessionhelper.outbound_recovery import OutboundRecovery


class TargetResolverTest(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory(); self.addCleanup(self.tmp.cleanup)
        self.broker=OutboundReceiptBroker(['sender.zzc'],resolve_targets=True)
        self.binding={'agent_id':'original-id','full_name':'receiver.owner'}
        owner=self
        class WS:
            def __init__(self):self.frames=[]
            async def send(self, raw):
                frame=json.loads(raw);self.frames.append(frame)
                response=owner.response(frame)
                owner.broker.receive(self,response)
        self.ws=WS()
        self.cap=self.broker.prepare(self.ws)
        self.broker.receive(self.ws,{'from':'workpulse#u_fixture','to':'sender.zzc#u_fixture','meta':{
            'type':'outbound_capabilities','version':1,'nonce':self.cap['outbound_receipt_cap_nonce'],
            'durable_agent_queue':True,'target_resolve_v1':True,'outbound_recovery_v1':True,
            'sender_agent_id':'sender-id','targets':[]}})
        self.worker=OutboundRecovery(os.path.join(self.tmp.name,'out.db'),self.broker,lambda:'sender#enrolled')
        self.worker.queue.update_peer('sender-id',[])

    def response(self, frame):
        return {'from':'workpulse#u_fixture','to':'sender.zzc#u_fixture','body':'','meta':{
            'type':'target_resolve_result_v1','version':1,'cap_nonce':self.broker.cap_nonce,
            'nonce':frame['meta']['nonce'],'sender_agent_id':'sender-id',
            'result':{'status':'unique','target':dict(self.binding)}}}

    async def test_resolve_before_admission_and_reconnect_does_not_retarget(self):
        handler=self.worker.handler()
        first=await handler.submit_request('李 炳隆','body',{},'request')
        self.assertEqual(first['phase'],'local_queued',first)
        self.assertEqual(len(self.ws.frames),1)
        self.assertEqual(self.ws.frames[0]['body'],'')
        self.assertNotIn('body',self.ws.frames[0]['meta'])
        self.binding={'agent_id':'replacement','full_name':'receiver.newowner'}
        self.worker.queue.update_peer('sender-id',[dict(self.binding,aliases=['李 炳隆'])])
        self.broker.abort(self.ws)
        second=await handler.submit_request('李 炳隆','body',{},'request')
        self.assertEqual(second['source_message_id'],first['source_message_id'])
        with self.worker.queue.db() as db:
            row=db.execute('SELECT target_id,target FROM outbound_request').fetchone()
        self.assertEqual(tuple(row),('original-id','receiver.owner'),'SAR_PIN_STABLE_ID')
        self.assertEqual(len(self.ws.frames),1)

    async def test_r70_capability_arrives_during_resolve_is_current_at_commit(self):
        resolver = self.broker.resolver
        original = resolver.resolve
        saved = self.broker.recovery
        self.broker.recovery = None
        self.worker._unsupported_ws = self.broker.connection
        async def resolve(target):
            self.broker.recovery = saved
            return await original(target)
        resolver.resolve = resolve
        result = await self.worker.handler().submit_request('receiver', 'body', {}, 'r70-late-cap')
        self.assertEqual(result['phase'], 'local_queued', result)
        with self.worker.queue.db() as db:
            row = db.execute('SELECT target_id,target FROM outbound_request').fetchone()
        self.assertEqual(tuple(row), ('original-id', 'receiver.owner'))

    async def test_ambiguity_returns_candidates_without_body_admission(self):
        def response(frame):
            result=self.response(frame);result['meta']['result']={'status':'target_ambiguous','candidates':[
                {'full_name':'a.one'},{'full_name':'a.two'}]};return result
        self.ws.send_original=self.ws.send
        async def send(raw):
            frame=json.loads(raw);self.broker.receive(self.ws,response(frame))
        self.ws.send=send
        result=await self.worker.handler().submit_request('a','body',{},'ambiguous')
        self.assertEqual(result['reason'],'target_ambiguous',result)
        self.assertEqual(len(result['candidates']),2)
        self.assertFalse(self.worker.queue.has_request('ambiguous'))

    async def test_wrong_connection_nonce_source_sender_are_ignored(self):
        async def send(raw):
            frame=json.loads(raw)
            good=self.response(frame)
            pending=self.broker.resolver.pending[frame['meta']['nonce']][1]
            self.broker.receive(object(),good);self.assertFalse(pending.done())
            for key,value in [('nonce','f'*32),('cap_nonce','e'*32),('sender_agent_id','fake')]:
                bad=self.response(frame);bad['meta'][key]=value
                self.broker.receive(self.ws,bad);self.assertFalse(pending.done(),key)
            bad=self.response(frame);bad['from']='workpulse#wrong'
            self.broker.receive(self.ws,bad);self.assertFalse(pending.done())
            self.broker.receive(self.ws,good)
        self.ws.send=send
        result=await self.broker.resolver.resolve('receiver')
        self.assertEqual(result[0]['agent_id'],'original-id')

    async def test_old_hub_no_new_control_and_full_still_queues(self):
        self.broker.resolver.negotiated=False
        self.worker.queue.update_peer('sender-id',[dict(self.binding,aliases=[])])
        result=await self.worker.handler().submit_request('receiver.owner','body',{},'legacy')
        self.assertEqual(result['phase'],'local_queued',result)
        self.assertEqual(self.ws.frames,[])
        self.assertNotIn('target_resolve_v1',OutboundReceiptBroker(['sender']).prepare(object()))

    async def test_same_alias_keeps_all_candidates_and_old_fence(self):
        q=self.worker.queue
        q.update_peer('sender-id',[dict(self.binding,aliases=['same'])])
        q.submit('old','same','body',{})
        q.update_peer('sender-id',[dict(self.binding,aliases=['same']),{'agent_id':'other','full_name':'other.owner','aliases':['same']}])
        with self.assertRaises(QueueRejected, msg='SAR_NO_AMBIGUOUS_OVERWRITE') as cm:q.submit('new','same','body',{})
        self.assertEqual(cm.exception.reason,'target_ambiguous','SAR_NO_AMBIGUOUS_OVERWRITE')
        self.assertEqual(q.submit('old','same','body',{})['to'],'receiver.owner')
        with q.db() as db:self.assertEqual(db.execute("SELECT count(*) FROM outbound_target WHERE alias='same'").fetchone()[0],0)

    async def test_failed_resolution_does_not_fall_back_cached_alias(self):
        self.worker.queue.update_peer('sender-id',[dict(self.binding,aliases=['same'])])
        async def send(raw):
            frame=json.loads(raw);response=self.response(frame)
            response['meta']['result']={'status':'target_not_found'}
            self.broker.receive(self.ws,response)
        self.ws.send=send
        result=await self.worker.handler().submit_request('same','body',{},'revoked')
        self.assertEqual(result['reason'],'target_not_found')
        self.assertFalse(self.worker.queue.has_request('revoked'))

    async def test_b_capability_response_cannot_disable_agent_resolution(self):
        self.assertTrue(self.broker.resolver.negotiated)
        self.broker.receive(self.ws,{'from':'workpulse#u_fixture','to':'sender.zzc#u_fixture','meta':{
            'type':'outbound_capabilities','version':1,'nonce':self.broker.cap_nonce,
            'external_send_receipt_v1':True}})
        self.assertTrue(self.broker.resolver.negotiated,'SAR_CAPABILITIES_COEXIST')
        result=await self.worker.handler().submit_request('ou_AG13','body',{},'agent-prefix')
        self.assertEqual(result['phase'],'local_queued',result)
        self.broker.abort(self.ws)
        result=await self.worker.handler().submit_request('ou_AG13','body',{},'agent-prefix')
        self.assertEqual(result['phase'],'local_queued','SAR_OFFLINE_PREFIX_REPLAY')

    async def test_legacy_downgrade_sender_change_upgrade_never_reuses_old_index(self):
        q=self.worker.queue
        q.update_peer('sender-id',[dict(self.binding,aliases=['old-alias'])])
        first=q.submit('old-request','old-alias','body',{})
        # Precisely the old helper's unique table and peer writes; it does not
        # know the new composite index or its source-binding marker.
        with q.db() as db:
            db.execute('BEGIN IMMEDIATE')
            db.execute('DELETE FROM outbound_target')
            db.execute("INSERT INTO outbound_target VALUES('new-alias','new-target','new.owner')")
            db.execute("INSERT OR REPLACE INTO outbound_peer VALUES('sender_id','new-sender')")
            db.commit()
        upgraded=OutboundQueue(q.path)
        with self.assertRaises(QueueRejected, msg='SAR_LEGACY_CACHE_SOURCE_BINDING'):
            upgraded.submit('must-not-admit','old-alias','body',{},actor_id='new-sender')
        result=upgraded.submit('new-request','new-alias','body',{},actor_id='new-sender')
        self.assertEqual(result['to'],'new.owner')
        with upgraded.db() as db:
            old=db.execute("SELECT source_id,target_id FROM outbound_request WHERE request_id='old-request'").fetchone()
        self.assertEqual(tuple(old),(first['source_message_id'],'original-id'))
