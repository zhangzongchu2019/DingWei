import asyncio
import json
import os
import tempfile
import unittest
from sessionhelper.external_target_fast import resolve_external_target
from sessionhelper.outbound_queue import OutboundQueue, QueueRejected
from sessionhelper.outbound_receipt import OutboundReceiptBroker
from sessionhelper.outbound_recovery import OutboundRecovery

FULL='lbla_AG13.ex1823fae7c81648'
TARGET={'agent_id':'external-one','full_name':FULL,'aliases':[FULL,FULL],'display_name':'李炳隆'}
OUTSIDE={'agent_id':'unauthorized','full_name':'hidden_AG99.exaaaaaaaaaaaaaa','aliases':[],'display_name':'无权同名'}


class ExternalFastResolveTest(unittest.TestCase):
    def test_four_forms_unique(self):
        for value in [FULL,'LBLA_ag13','ag13','李炳隆']:
            with self.subTest(form=value):
                try: result=resolve_external_target(value,[dict(TARGET),dict(TARGET)])
                except QueueRejected as error:self.fail('FAST_FOUR_'+value+' '+error.reason)
                self.assertEqual(result,{'agent_id':'external-one','full_name':FULL},'FAST_FOUR_'+value)

    def test_same_short_and_same_display_ambiguous(self):
        other=dict(TARGET,agent_id='external-two',full_name='lbla_AG13.exbbbbbbbbbbbbbb')
        for value in ['lbla_AG13','李炳隆','AG13']:
            with self.subTest(value=value),self.assertRaises(QueueRejected,msg='FAST_AMBIGUOUS') as cm:
                resolve_external_target(value,[TARGET,other])
            self.assertEqual(cm.exception.reason,'target_ambiguous','FAST_AMBIGUOUS_REASON')
            self.assertEqual({r['full_name'] for r in cm.exception.candidates},{FULL,other['full_name']})

    def test_outside_directory_never_matches(self):
        # The global witness exists in this test, but is never a received
        # authorized entry. The resolver has no other directory/network source.
        self.assertTrue(OUTSIDE['full_name'])
        with self.assertRaises(QueueRejected,msg='FAST_SCOPE_OUTSIDE') as cm:
            resolve_external_target('无权同名',[TARGET])
        self.assertEqual(cm.exception.reason,'target_not_found')

    def test_internal_directory_entry_is_not_external_candidate(self):
        internal={'agent_id':'internal','full_name':'inside.zzc','display_name':'内部别名','aliases':[]}
        with self.assertRaises(QueueRejected,msg='FAST_EXTERNAL_ONLY'):
            resolve_external_target('内部别名',[internal])

    def test_missing_display_is_not_found_and_no_prefix_or_substring(self):
        target=dict(TARGET);target.pop('display_name')
        for value in ['李炳隆','lbla','AG1','bla_AG13']:
            with self.subTest(value=value),self.assertRaises(QueueRejected,msg='FAST_NO_FUZZY_OR_MISSING_DISPLAY') as cm:
                resolve_external_target(value,[target])
            self.assertEqual(cm.exception.reason,'target_not_found')

    def test_unpaired_exact_name_and_display_but_no_ag(self):
        full='peer_EX'+'a'*32+'.ex'+'b'*14
        row={'agent_id':'unpaired','full_name':full,'display_name':'未配对'}
        self.assertEqual(resolve_external_target('peer_EX'+'a'*32,[row])['full_name'],full)
        self.assertEqual(resolve_external_target('未配对',[row])['agent_id'],'unpaired')
        with self.assertRaises(QueueRejected):resolve_external_target('AG1',[row])


class ExternalFastQueueTest(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.broker=OutboundReceiptBroker(['sender.zzc'])
        self.ws=object();cap=self.broker.prepare(self.ws)
        self.broker.receive(self.ws,{'from':'workpulse#u_test','to':'sender.zzc#u_test','meta':{
            'type':'outbound_capabilities','version':1,'nonce':cap['outbound_receipt_cap_nonce'],
            'durable_agent_queue':True,'outbound_recovery_v1':True,'sender_agent_id':'sender',
            'targets':[dict(TARGET),{'agent_id':'internal','full_name':'inside.zzc','aliases':['inside','inside#u_zzc']}]}})
        self.worker=OutboundRecovery(os.path.join(self.tmp.name,'out.db'),self.broker,lambda:'sender#enrolled')
        self.q=self.worker.queue
        self.q.update_peer('sender',self.broker.recovery['targets'])
        self.handler=self.worker.handler()

    def table(self):
        with self.q.db() as db:return [tuple(r) for r in db.execute('SELECT * FROM outbound_target ORDER BY alias')]

    async def test_four_forms_pin_and_echo_without_alias_table_writes(self):
        before=self.table()
        for i,value in enumerate([FULL,'lbla_AG13','AG13','李炳隆']):
            result=await self.handler.submit_request(value,'body',{},'four-'+str(i))
            self.assertEqual(result['phase'],'local_queued','FAST_QUEUE_FOUR '+str(result))
            self.assertEqual(result['to'],FULL,'FAST_ECHO_CANONICAL')
            with self.q.db() as db:
                row=db.execute('SELECT target_id,target FROM outbound_request WHERE request_id=?',('four-'+str(i),)).fetchone()
            self.assertEqual(tuple(row),('external-one',FULL),'FAST_PIN_BINDING')
        self.assertEqual(self.table(),before,'FAST_ALIAS_TABLE_UNCHANGED')

    async def test_full_offline_and_internal_old_paths_unchanged(self):
        before=self.table();self.broker.abort(self.ws)
        for i,(value,expected) in enumerate([(FULL,FULL),('inside','inside.zzc'),('inside#u_zzc','inside.zzc')]):
            result=await self.handler.submit_request(value,'body',{},'legacy-'+str(i))
            self.assertEqual(result['phase'],'local_queued','FAST_LEGACY_PATH '+str(result))
            self.assertEqual(result['to'],expected)
        self.assertEqual(self.table(),before)

    async def test_ambiguity_never_admits_and_does_not_replace_legacy_table(self):
        before=self.table()
        self.broker.recovery['targets'].append(dict(TARGET,agent_id='external-two',full_name='lbla_AG13.exbbbbbbbbbbbbbb'))
        for i,value in enumerate(['lbla_AG13','李炳隆']):
            result=await self.handler.submit_request(value,'body',{},'ambiguous-'+str(i))
            self.assertEqual(result['reason'],'target_ambiguous','FAST_QUEUE_AMBIGUOUS '+str(result))
            self.assertEqual(len(result['candidates']),2)
        with self.q.db() as db:self.assertEqual(db.execute('SELECT count(*) FROM outbound_request').fetchone()[0],0)
        self.assertEqual(self.table(),before)

    async def test_directory_outside_and_display_missing_refuse(self):
        result=await self.handler.submit_request(OUTSIDE['display_name'],'body',{},'outside')
        self.assertEqual(result['reason'],'target_not_found','FAST_QUEUE_SCOPE')
        self.broker.recovery['targets'][0].pop('display_name')
        result=await self.handler.submit_request('李炳隆','body',{},'missing-display')
        self.assertEqual(result['reason'],'target_not_found','FAST_QUEUE_MISSING_DISPLAY')

    async def test_ou_prefix_agent_and_replay_do_not_reclassify_or_retarget(self):
        row=dict(TARGET,full_name='ou_AG14.ex1823fae7c81648',agent_id='original',display_name='含 空格')
        self.broker.recovery['targets']=[row]
        first=await self.handler.submit_request('ou_AG14','body',{},'pinned')
        spaced=await self.handler.submit_request('含 空格','body',{},'spaced')
        self.assertEqual(first['phase'],'local_queued','FAST_OU_AGENT '+str(first))
        self.assertEqual(spaced['phase'],'local_queued','FAST_DISPLAY_SPACE '+str(spaced))
        self.broker.recovery['targets']=[dict(row,agent_id='replacement',full_name='ou_AG14.exbbbbbbbbbbbbbb')]
        self.broker.abort(self.ws)
        again=await self.handler.submit_request('ou_AG14','body',{},'pinned')
        self.assertEqual(again['source_message_id'],first['source_message_id'],'FAST_REPLAY_ID')
        self.assertEqual(again['to'],row['full_name'],'FAST_REPLAY_TARGET')
        again=await self.handler.submit_request('含 空格','body',{},'spaced')
        self.assertEqual(again['phase'],'local_queued','FAST_SPACE_REPLAY '+str(again))

    async def test_known_internal_alias_wins_without_new_internal_matching(self):
        self.broker.recovery['targets'][0]['display_name']='inside'
        result=await self.handler.submit_request('inside','body',{},'internal-first')
        self.assertEqual(result['phase'],'local_queued','FAST_INTERNAL_UNCHANGED '+str(result))
        self.assertEqual(result['to'],'inside.zzc','FAST_INTERNAL_UNCHANGED')
        result=await self.handler.submit_request('ins','body',{},'no-internal-fuzzy')
        self.assertEqual(result['phase'],'rejected','FAST_INTERNAL_NO_NEW_PREFIX')

    async def test_real_unix_ipc_send_cli_preserves_four_input_forms(self):
        from unittest.mock import patch
        from sessionhelper.ipc_listener import serve_ipc
        from sessionhelper.send_dingwei import ipc_send
        from sessionhelper import send_dingwei
        path=os.path.join(self.tmp.name,'ipc.sock');bound=asyncio.Event()
        server=asyncio.create_task(serve_ipc(path,self.handler,bound=bound,allowed_socket_dir=self.tmp.name))
        try:
            await asyncio.wait_for(bound.wait(),2)
            with patch.object(send_dingwei,'SOCK',path),patch.dict(os.environ,{'HOME':self.tmp.name}):
                for i,value in enumerate([FULL,'lbla_AG13','AG13','李炳隆']):
                    result=await asyncio.to_thread(ipc_send,value,'body','ipc-'+str(i))
                    self.assertTrue(result['ok'],'FAST_REAL_IPC')
                    self.assertEqual(result['outcome']['phase'],'local_queued','FAST_REAL_IPC_QUEUE '+str(result))
                    self.assertEqual(result['outcome']['to'],FULL,'FAST_REAL_IPC_FULL')
        finally:
            server.cancel()
            try:await server
            except asyncio.CancelledError:pass
