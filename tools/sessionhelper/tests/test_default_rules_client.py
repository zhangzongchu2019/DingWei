import asyncio
import copy
import datetime as dt
import json
from pathlib import Path
import tempfile
import types
import unittest
from unittest import mock

from sessionhelper.default_rules import RulesCache,RulesError
from sessionhelper.default_rules_client import RulesClient,HEADER,SCHEMA,GET_RESULT,REPORT_RESULT
from test_default_rules import offer as fixture_offer

def offer(*args):
    value=fixture_offer(*args)
    value['valid_until']=(dt.datetime.now(dt.timezone.utc)+dt.timedelta(hours=24)).isoformat().replace('+00:00','Z')
    return value

class Socket:
    def __init__(self,client,code=None):
        self.client=client;self.code=code;self.sent=[];self.response=types.SimpleNamespace(headers={HEADER:SCHEMA})
    async def send(self,raw):
        env=json.loads(raw);self.sent.append(env);meta=env['meta']
        reply=dict(from_='workpulse#fixture',to='peer#fixture')
        reply={'from':reply['from_'],'to':reply['to'],'meta':dict(type=GET_RESULT if meta['type']=='rules_get_v1' else REPORT_RESULT,nonce=meta['nonce'],ok=self.code is None)}
        if self.code:reply['meta']['code']=self.code
        else:reply['meta']['result']=offer()
        self.client.receive(self,reply,json.dumps(reply))

class DefaultRulesClientTests(unittest.IsolatedAsyncioTestCase):
    async def asyncSetUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.cache=RulesCache(str(Path(self.tmp.name)/'cache'),'fixture-origin|peer')
        self.client=RulesClient(self.cache,budget=0.08,boot_id='fixture-boot')
    def connect(self,code=None):
        ws=Socket(self.client,code);self.client.connect(ws,'workpulse#fixture','peer#fixture');return ws

    async def test_verified_before_spawn_and_native_report_only_configured(self):
        ws=self.connect();events=[]
        def native():
            text=self.client.acquire_sync();events.append('verified')
            self.assertIn('Full rules',text)
            self.client.configured();events.append('spawn')
        await asyncio.to_thread(native)
        self.assertEqual(events,['verified','spawn'])
        report=self.client.report();self.assertEqual(report['state'],'configured');self.assertEqual(report['confidence'],'adapter_configured')
        self.assertEqual(len(ws.sent),1)
        self.assertNotIn('Full rules',json.dumps(report));self.assertNotIn(self.tmp.name,json.dumps(report))

    async def test_only_unavailable_uses_cache_integrity_auth_scope_revoke_do_not(self):
        await asyncio.to_thread(self.cache.install,offer(),boot_id='fixture-boot')
        for code in ('integrity_failed','auth_failed','scope_changed','revoked','version_unknown'):
            with self.subTest(code=code):
                self.connect(code)
                with self.assertRaisesRegex(RulesError,code):await self.client.acquire()
        self.connect();await self.client.acquire() # full online validation clears the known denial
        self.connect('unavailable');pin,path,cached,age=await self.client.acquire()
        self.assertTrue(cached);self.assertGreaterEqual(age,0);self.assertIn('Full rules',self.cache.verify_pin(pin,path))

    async def test_no_cache_and_unsupported_peer_block(self):
        self.connect('unavailable')
        with self.assertRaisesRegex(RulesError,'no_cache'):await self.client.acquire()
        ws=self.connect();ws.response.headers={}
        with self.assertRaisesRegex(RulesError,'adapter_unsupported'):await self.client.acquire()
        self.assertFalse(ws.sent)

    async def test_nonce_source_connection_and_duplicate_keys_are_bound(self):
        ws=self.connect();future=asyncio.get_running_loop().create_future()
        self.client.pending['n']=(ws,future,self.client.epoch,GET_RESULT)
        env={'from':'other#fixture','to':'peer#fixture','meta':{'type':GET_RESULT,'nonce':'n','ok':True,'result':offer()}}
        self.assertTrue(self.client.receive(ws,env));self.assertEqual((await self._failure(future)).code,'auth_failed')
        for kind in ('wrong-kind','duplicate'):
            future=asyncio.get_running_loop().create_future();self.client.pending['n']=(ws,future,self.client.epoch,GET_RESULT)
            env['from']='workpulse#fixture';env['meta']['type']=REPORT_RESULT if kind=='wrong-kind' else GET_RESULT
            raw=json.dumps(env)
            if kind=='duplicate':raw=raw.replace('"ok": true','"ok": false,"ok": true')
            self.client.receive(ws,env,raw);self.assertEqual((await self._failure(future)).code,'integrity_failed')
        future=asyncio.get_running_loop().create_future();self.client.pending['n']=(ws,future,self.client.epoch-1,GET_RESULT)
        self.client.receive(ws,env);self.assertFalse(future.done());future.cancel();self.client.pending.clear()
        self.assertTrue(self.client.receive(ws,{'meta':{'type':'rules_unknown'}}))

    async def _failure(self,future):
        try:await future
        except RulesError as e:return e
        self.fail('expected a control rejection')

    async def test_sync_barrier_rejects_event_loop_deadlock(self):
        self.connect()
        with self.assertRaisesRegex(RulesError,'adapter_unsupported'):self.client.acquire_sync()

    async def test_cached_integrity_and_local_write_failure_do_not_fall_back(self):
        await asyncio.to_thread(self.cache.install,offer(),boot_id='fixture-boot');self.connect()
        with mock.patch.object(self.cache,'install',side_effect=RulesError('local_write_failed')):
            with self.assertRaisesRegex(RulesError,'local_write_failed'):await self.client.acquire()

    async def test_pinned_context_survives_concurrent_last_good_change(self):
        first,path=await asyncio.to_thread(self.cache.install,offer(),boot_id='fixture-boot')
        await asyncio.to_thread(self.cache.install,offer('new','other'),boot_id='fixture-boot')
        self.assertIn('Full rules\n',self.cache.verify_pin(first,path))
        self.assertNotIn('other',self.cache.verify_pin(first,path))

    async def test_known_denial_cannot_be_downgraded_to_offline_cache(self):
        await asyncio.to_thread(self.cache.install,offer(),boot_id='fixture-boot')
        self.connect('revoked')
        with self.assertRaisesRegex(RulesError,'revoked'):await self.client.acquire()
        self.connect('unavailable')
        try:await self.client.acquire()
        except RulesError as exc:self.assertEqual(exc.code,'revoked')
        else:self.fail('DRD_DENIAL_STICKY: known revoked rules must not become an offline success')
        restarted=RulesClient(self.cache,budget=0.08,boot_id='fixture-boot')
        ws=Socket(restarted,'unavailable');restarted.connect(ws,'workpulse#fixture','peer#fixture')
        with self.assertRaisesRegex(RulesError,'revoked'):await restarted.acquire()

    async def test_denial_during_validated_install_blocks_activation(self):
        import threading
        entered=threading.Event();release=threading.Event();install=self.cache.install
        def delayed(*args,**kwargs):
            entered.set();release.wait(3);return install(*args,**kwargs)
        self.connect()
        with mock.patch.object(self.cache,'install',side_effect=delayed):
            task=asyncio.create_task(self.client.acquire())
            try:
                self.assertTrue(await asyncio.to_thread(entered.wait,2),'fixture must reach validated install')
                self.client.disconnect('auth_failed')
            finally:release.set()
            try:await task
            except RulesError as exc:self.assertEqual(exc.code,'auth_failed')
            else:self.fail('DRD_DENIAL_RACE: a newer authentication denial must block the older verified install')

    async def test_blocked_observation_never_relabels_revoked_pin_as_loaded(self):
        self.connect();await asyncio.to_thread(self.client.acquire_sync);self.client.configured()
        old=copy.deepcopy(self.client.pin)
        self.client.disconnect('revoked');report=self.client.report()
        self.assertEqual(report['state'],'blocked');self.assertEqual(report['reason'],'revoked')
        self.assertNotIn('version',report);self.assertFalse(report['using_cache']);self.assertEqual(report['confidence'],'none')
        self.assertEqual(self.client.pin,old,'forensic immutable pin is local, never relabeled as valid')

    async def test_first_attempt_wait_then_valid_offline_cache_starts_once(self):
        from sessionhelper.app import SessionHelper as App
        await asyncio.to_thread(self.cache.install,offer(),boot_id='fixture-boot')
        self.client.bind_loop();app=App.__new__(App);app.default_rules=self.client;calls=[];done=asyncio.Event();loop=asyncio.get_running_loop()
        def start():
            text=self.client.acquire_sync();self.assertIn('Full rules',text)
            calls.append('native');self.client.configured();loop.call_soon_threadsafe(done.set)
        app.adapter=types.SimpleNamespace(start=start)
        task=asyncio.create_task(app.rules_native_startup_loop())
        try:
            await asyncio.sleep(0.02);self.assertFalse(calls,'no native start before the first handshake verdict')
            self.client.transport_failure('unavailable')
            await asyncio.wait_for(done.wait(),2)
            self.assertEqual(calls,['native']);self.assertTrue(self.client.report()['using_cache'])
            self.assertFalse(task.done(),'successful bootstrap must not end transport supervision')
            self.connect();await asyncio.sleep(0.02);self.assertEqual(calls,['native'],'reconnect must not hot-restart an active CLI')
        finally:task.cancel();await asyncio.gather(task,return_exceptions=True)

    async def test_known_auth_refusal_and_missing_cache_keep_supervision_alive(self):
        from sessionhelper.app import SessionHelper as App
        for rejection in ('auth_failed','unavailable'):
            with self.subTest(rejection=rejection):
                if rejection=='auth_failed':await asyncio.to_thread(self.cache.install,offer(),boot_id='fixture-boot')
                else:
                    self.cache=RulesCache(str(Path(self.tmp.name)/'missing-cache'),'fixture-origin|peer')
                    self.client=RulesClient(self.cache,budget=0.08,boot_id='fixture-boot')
                self.client.bind_loop();app=App.__new__(App);app.default_rules=self.client;attempts=[];spawns=[]
                def start():
                    attempts.append(1);self.client.acquire_sync();spawns.append(1)
                app.adapter=types.SimpleNamespace(start=start);task=asyncio.create_task(app.rules_native_startup_loop())
                try:
                    self.client.transport_failure(rejection)
                    for _ in range(100):
                        if self.client.state=='blocked' and attempts:break
                        await asyncio.sleep(0.01)
                    self.assertEqual(self.client.state,'blocked');self.assertFalse(spawns)
                    self.assertEqual(len(attempts),1);self.assertFalse(task.done())
                    for _ in range(4):self.client.transport_failure('unavailable');await asyncio.sleep(0)
                    await asyncio.sleep(0.03);self.assertEqual(len(attempts),1,'no policy-refusal restart storm')
                finally:task.cancel();await asyncio.gather(task,return_exceptions=True)

    async def test_active_pin_survives_available_update_but_known_denial_blocks_new_input(self):
        self.connect();await asyncio.to_thread(self.client.acquire_sync);self.client.configured()
        original=self.client.report()['version']
        await asyncio.to_thread(self.cache.install,offer('next','different'),boot_id='fixture-boot')
        self.assertIn('Full rules\n',self.client.check_active())
        self.assertEqual(self.client.report()['version'],original,'publishing a new snapshot does not hot-change native context')
        self.client.block('revoked')
        with self.assertRaisesRegex(RulesError,'revoked'):self.client.check_active()

    async def test_monitor_update_only_reports_pending_without_native_or_cache_install(self):
        self.connect();await asyncio.to_thread(self.client.acquire_sync);self.client.configured()
        current=copy.deepcopy(self.client.pin);newest=offer('next','new');newest['activation_seq']='2';calls=[]
        async def request(kind,payload,timeout):
            calls.append(kind)
            return newest if kind=='rules_get_v1' else {}
        with mock.patch.object(self.client,'_request',side_effect=request),mock.patch.object(self.cache,'install',side_effect=AssertionError('DRD_NO_HOT_INSTALL')):
            await self.client.poll_once()
        self.assertEqual(self.client.pin,current,'DRD_RUNTIME_PIN: availability must not replace active native pin')
        self.assertEqual(calls,['rules_report_v1','rules_get_v1'],'only control requests, never native business turns')
        self.assertEqual(self.client.report()['state'],'update_pending');self.assertEqual(self.client.report()['pending_seq'],'2')

    async def test_429_handshake_never_uses_cache_and_retries_online(self):
        from sessionhelper.app import SessionHelper as App
        from websockets.exceptions import InvalidStatus
        from websockets.http11 import Response
        from websockets.datastructures import Headers
        await asyncio.to_thread(self.cache.install,offer(),boot_id='fixture-boot')
        self.client.bind_loop();app=App.__new__(App);app.default_rules=self.client
        app.cfg=types.SimpleNamespace(reconnect_min=2.0,reconnect_max=8.0,producer=False)
        app.enroll_credential=None;app.sub_agents=None
        loop=asyncio.get_running_loop();settled=asyncio.Event();online_started=asyncio.Event()
        sleeping=asyncio.Event();retry=asyncio.Event();park=asyncio.Event()
        spawns=[];attempts=[];backoffs=[]
        def native():
            try:
                self.client.acquire_sync();self.client.configured();spawns.append('native')
                loop.call_soon_threadsafe(online_started.set)
            finally:loop.call_soon_threadsafe(settled.set)
        app.adapter=types.SimpleNamespace(start=native)
        async def once():
            attempts.append(1)
            if len(attempts)==1:raise InvalidStatus(Response(429,'Too Many Requests',Headers(),b''))
            self.connect();await park.wait()
        async def backoff(delay):
            backoffs.append(delay);sleeping.set();await retry.wait()
        app._run_once=once
        with mock.patch('sessionhelper.app.asyncio.sleep',side_effect=backoff), mock.patch.object(self.cache,'load',wraps=self.cache.load) as load:
            startup=asyncio.create_task(app.rules_native_startup_loop())
            transport=asyncio.create_task(app._reconnect_forever())
            try:
                await asyncio.wait_for(sleeping.wait(),2);await asyncio.wait_for(settled.wait(),2)
                self.assertFalse(spawns,'DRD_429_NO_CACHE: explicit 429 cannot spawn from valid cache')
                load.assert_not_called()
                self.assertEqual(self.client.report()['reason'],'rate_limited','DRD_429_REASON')
                self.assertEqual(backoffs,[2.0],'DRD_429_BACKOFF')
                self.assertFalse(transport.done(),'rate limiting must retain retry supervision')
                self.assertFalse(startup.done(),'rate limiting must retain startup supervision')
                retry.set();await asyncio.wait_for(online_started.wait(),3)
                self.assertEqual(spawns,['native']);self.assertEqual(len(attempts),2)
                self.assertFalse(self.client.report()['using_cache'],'DRD_429_ONLINE_REVALIDATE')
            finally:
                startup.cancel();transport.cancel();await asyncio.gather(startup,transport,return_exceptions=True)

    async def test_429_repeated_backoff_with_rules_disabled_is_unchanged(self):
        from sessionhelper.app import SessionHelper as App
        from websockets.exceptions import InvalidStatus
        from websockets.http11 import Response
        from websockets.datastructures import Headers
        app=App.__new__(App);app.default_rules=None;app.enroll_credential=None;app.sub_agents=None
        app.cfg=types.SimpleNamespace(reconnect_min=2.0,reconnect_max=8.0,producer=False)
        backoffs=[];done=asyncio.Event();park=asyncio.Event()
        async def once():raise InvalidStatus(Response(429,'Too Many Requests',Headers(),b''))
        async def backoff(delay):
            backoffs.append(delay)
            if len(backoffs)==2:done.set();await park.wait()
        app._run_once=once
        with mock.patch('sessionhelper.app.asyncio.sleep',side_effect=backoff):
            task=asyncio.create_task(app._reconnect_forever())
            try:
                await asyncio.wait_for(done.wait(),2)
                self.assertEqual(backoffs,[2.0,4.0],'DRD_429_EXPONENTIAL_BACKOFF')
                self.assertFalse(task.done())
            finally:task.cancel();await asyncio.gather(task,return_exceptions=True)
