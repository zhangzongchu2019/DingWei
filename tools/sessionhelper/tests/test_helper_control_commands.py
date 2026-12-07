"""Owner controls: real pipe, FIFO, native terminal, and original reply channel."""
import asyncio
import json
import os
from pathlib import Path
import sys
import tempfile
import threading
import time
import unittest
from unittest import mock

from sessionhelper.config import Config
from sessionhelper.driver_adapter import DriverAdapter
from sessionhelper.helper_control import COMMANDS, ControlJournal, authorize, command_name
from sessionhelper.app import SessionHelper
from sessionhelper.protocol import AddressBook

try:
    from _home_isolation import HomeIsolation
except ImportError:
    from tests._home_isolation import HomeIsolation
_HOME = HomeIsolation()

def setUpModule():
    _HOME.start()

def tearDownModule():
    _HOME.finish()

CLI = r'''
import json,sys,time
from pathlib import Path
root=Path(sys.argv[1])
for line in sys.stdin:
 f=json.loads(line);body=f['message']['content'][0]['text']
 with (root/'input.jsonl').open('a') as out:out.write(json.dumps(f)+'\n')
 if body=='HOLD':
  print(json.dumps({'type':'user','isReplay':True}),flush=True)
  while not (root/'release').exists():time.sleep(.01)
 elif body=='/compact':
  if (root/'bad-before-control').exists():
   print(json.dumps({'type':'stream_event','event':7}),flush=True)
   print(json.dumps({'type':'assistant','message':{'content':['native integrated text',None,{'type':'text','text':'block'}]}}),flush=True)
  print(json.dumps({'type':'system','subtype':'compact_boundary'}),flush=True)
  print(json.dumps({'type':'user','message':{'content':'native compact summary'}}),flush=True)
 elif body=='/clear':
  if (root/'clear-error').exists():
   print(json.dumps({'type':'result','subtype':'error_during_execution','is_error':True}),flush=True)
   continue
  print(json.dumps({'type':'conversation_reset'}),flush=True)
 elif body=='/usage':
  print(json.dumps({'type':'result','subtype':'error_during_execution','is_error':True,'result':'usage unavailable'}),flush=True)
  continue
 elif not body.startswith('/'):
  print(json.dumps({'type':'user','isReplay':True}),flush=True)
 if not body.startswith('/'):time.sleep(.03)
 result='' if body in ('/compact','/clear') else 'native result '+body
 print(json.dumps({'type':'result','subtype':'success','is_error':False,'result':result,'usage':{'input_tokens':7,'output_tokens':3},'total_cost_usd':.2}),flush=True)
'''

class HelperControlTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix='hctrl-case-')
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        (self.root/'home').mkdir()
        script = self.root/'pipe.py'
        script.write_text(CLI)
        env = {'PATH': '/usr/local/bin:/usr/bin:/bin', 'HOME': str(self.root/'home'),
               'SH_DRIVER': 'claude', 'SH_CLI_CWD': str(self.root),
               'SH_MCP_IPC_SOCK': str(self.root/'ipc.sock')}
        self.patch = mock.patch.dict(os.environ, env, clear=True)
        self.patch.start()
        self.addCleanup(self.patch.stop)
        self.cfg = Config(session_name='fixture', owner='owner', key_id='FB-fixture-2642', secret='synthetic',
                          mode='driver', state_dir=str(self.root/'state'), cli_FFE=str(self.root),
                          inbox_db=str(self.root/'inbox.db'), cli_FFA=[sys.executable,str(script),str(self.root)],
                          admission_timeout_seconds=2, turn_terminal_timeout_seconds=4)
        self.adapter = DriverAdapter(self.cfg)
        self.addCleanup(self.adapter.close_lane)

    def env(self, body, ident='request', channel='view_v2_attested'):
        return {'id':ident,'from':'human#FB-fixture-2642','to':'fixture#FB-fixture-2642','body':body,
                'meta':{'helper_control_v1':{'command':body.strip(),'channel':channel,
                         'key_id':self.cfg.key_id,'session':self.cfg.session_name,'owner':self.cfg.owner},
                        'source_kind':'user'}}

    def wait_idle(self):
        end=time.monotonic()+5
        while time.monotonic()<end:
            if self.adapter._commands.current is None and not self.adapter._commands.pending:return
            time.sleep(.01)
        self.fail('FIFO did not finish')

    def submit(self, env):
        self.adapter.handle_delivery(env)
        self.wait_idle()
        return self.adapter.next_control_result(.2)

    def inputs(self):
        path=self.root/'input.jsonl'
        return [json.loads(x)['message']['content'][0]['text'] for x in path.read_text().splitlines()] if path.exists() else []

    def test_exact_whitelist(self):
        for name in COMMANDS:
            self.assertEqual(command_name(' \n'+name+'\t'),name)

    def test_outside_whitelist_stays_message(self):
        for body in ('/help','/compact now','please /clear','/usage\nnext','prefix /cost','/COMPACT'):
            self.assertEqual(command_name(body),'')
        self.assertIsNone(self.submit(self.env('please /compact')))
        self.assertEqual(self.inputs(),['please /compact'])

    def test_compact_native_string_summary_no_replay(self):
        item=self.submit(self.env('  /compact \n'))
        self.assertIn('成功', item['body'])
        self.assertIn('压缩边界',item['body'])
        self.assertEqual(self.inputs(),['/compact'])
        self.assertTrue(self.adapter.driver.health())

    def test_r70_malformed_frame_then_native_result_and_next_ordinary(self):
        (self.root/'bad-before-control').touch()
        item = self.submit(self.env('/compact', 'r70-control'))
        self.assertIn('成功', item['body'], 'malformed frame must not hide control native result')
        self.assertIn('压缩边界', item['body'])
        self.assertEqual(self.adapter.driver._frame_errors, 1)
        self.assertIsNone(self.submit(self.env('ordinary after control', 'r70-next')))
        self.assertEqual(self.inputs(), ['/compact', 'ordinary after control'])
        with self.adapter.driver._store._connect() as db:
            states = [row[0] for row in db.execute('SELECT state FROM deliveries')]
        self.assertEqual(states, ['done', 'done'],
                         'control and following ordinary message must both complete')
        self.assertTrue(self.adapter.driver._reader_thread.is_alive())
        self.assertEqual(self.adapter.driver.usage_summary()['result_frames'], 2)
        self.assertEqual(self.adapter.driver.usage_summary()['tokens']['input_tokens'], 14)

    def test_r70_control_replay_does_not_ack_before_native_result(self):
        from sessionhelper.claudeDriver import ClaudeProtocolDriver, _TurnState
        driver = ClaudeProtocolDriver(store_path=str(self.root/'r70-replay.db'))
        active = _TurnState('control', 'turn', threading.Event(), threading.Event(),
                            control_command='/compact')
        driver._active = active
        driver._handle_frame({'type':'user', 'isReplay':True,
                              'message':{'content':'native control replay'}})
        self.assertFalse(active.accepted.is_set(), 'control requires native result, not replay ACK')
        self.assertFalse(active.terminal_seen.is_set())

    def test_clear_native_reset(self):
        self.assertIn('会话重置',self.submit(self.env('/clear'))['body'])
        self.assertEqual(self.inputs(),['/clear'])

    def test_native_failure_reports_observed_reason(self):
        (self.root/'clear-error').touch()
        item=self.submit(self.env('/clear'))
        self.assertIn('error_during_execution',item['body'])
        self.assertNotIn('未取得匹配的原生完成帧',item['body'])

    def test_cost_native_result(self):
        self.assertIn('native result /cost',self.submit(self.env('/cost'))['body'])

    def test_usage_fallback_scope_and_totals(self):
        self.submit(self.env('ordinary','seed'))
        item=self.submit(self.env('/usage'))
        self.assertIn('兜底',item['body'])
        self.assertIn('非账户额度',item['body'])
        totals=self.adapter.driver.usage_summary()
        self.assertEqual(totals['result_frames'],2)  # ordinary + unavailable /usage native terminal
        self.assertEqual(totals['tokens']['input_tokens'],7)
        self.assertEqual(totals['tokens']['output_tokens'],3)
        self.assertGreater(totals['since_epoch'],0)

    def test_native_control_usage_counts_across_clear_and_ordinary_turns(self):
        self.submit(self.env('/clear', 'clear-usage'))
        totals = self.adapter.driver.usage_summary()
        self.assertEqual(totals['result_frames'], 1, 'native control result must count')
        self.assertEqual(totals['tokens'], {'input_tokens': 7, 'output_tokens': 3})
        self.submit(self.env('ordinary', 'ordinary-usage'))
        self.submit(self.env('/cost', 'cost-usage'))
        totals = self.adapter.driver.usage_summary()
        self.assertEqual(totals['result_frames'], 3)
        self.assertEqual(totals['tokens'], {'input_tokens': 21, 'output_tokens': 9})
        self.assertIn('ordinary and control', totals['scope'])
        item = self.submit(self.env('/usage', 'unavailable-usage'))
        totals = self.adapter.driver.usage_summary()
        self.assertEqual(totals['result_frames'], 4, 'error result without usage still counts as a frame')
        self.assertEqual(totals['tokens'], {'input_tokens': 21, 'output_tokens': 9}, 'missing usage is not inferred')
        self.assertIn('"result_frames": 4', item['body'])
        self.assertIn('非账户额度', item['body'])

    def test_internal_and_external_agent_rejected(self):
        for i, sender in enumerate(('internal#FB-fixture-2642','wwz.ex123#external')):
            item=self.env('/clear','agent-'+str(i));item['from']=sender
            item['meta']={'source_kind':'user','console_principal_id':'owner'}
            reply=self.submit(item)
            self.assertIn('失败',reply['body'])
        self.assertEqual(self.inputs(),[], 'Agent command must never reach CLI')

    def test_wrong_owner_or_target_or_channel_rejected(self):
        for i,(field,value) in enumerate((('owner','other'),('session','other'),('key_id','other'),('channel','agent_session'))):
            item=self.env('/clear',str(i));item['meta']['helper_control_v1'][field]=value
            self.assertFalse(authorize(item,self.cfg))
            self.assertIn('失败',self.submit(item)['body'])
        self.assertEqual(self.inputs(),[])

    def test_command_waits_behind_active_turn(self):
        self.adapter.handle_delivery(self.env('HOLD','first'))
        deadline=time.monotonic()+3
        while not self.inputs() and time.monotonic()<deadline:time.sleep(.01)
        self.adapter.handle_delivery(self.env('/clear','second'))
        time.sleep(.15)
        self.assertEqual(self.inputs(),['HOLD'],'control interrupted running turn')
        (self.root/'release').touch()
        self.wait_idle()
        self.assertEqual(self.inputs(),['HOLD','/clear'])
        self.assertIn('成功',self.adapter.next_control_result(.5)['body'])

    def test_native_control_waits_for_prior_turn_before_stdin_write(self):
        driver=self.adapter.driver
        driver.start()
        driver.deliver('first','HOLD')
        errors=[]
        def run():
            try:driver.deliver_control('second','/clear')
            except Exception as exc:errors.append(exc)
        worker=threading.Thread(target=run)
        worker.start()
        try:
            time.sleep(.15)
            self.assertIsNone(driver.submission_started('second'), 'control wrote stdin before prior terminal')
        finally:
            (self.root/'release').touch()
            worker.join(3)
        self.assertFalse(worker.is_alive())
        self.assertEqual(errors,[])

    def test_codex_unsupported_does_not_send_turn(self):
        self.adapter._which='codex'
        for name in ('/clear','/usage','/cost'):
            item=self.submit(self.env(name,name))
            self.assertIn('不支持',item['body'])
        self.assertEqual(self.inputs(),[])

    def test_codex_compact_uses_existing_rpc_and_reports_accepted(self):
        self.adapter._which='codex'
        driver=mock.Mock()
        driver._delivery_lock=threading.Lock()
        driver.health.return_value=True
        # Do not start the event bridge on this native-RPC fixture.
        self.adapter._started=True
        self.adapter.driver=driver
        result=self.adapter._commands.enqueue(self.env('/compact'))
        command=self.adapter._commands.start_next()
        self.adapter._deliver_control_command(command)
        driver._validate_bound_thread.assert_called_once()
        driver.compact.assert_called_once()
        driver.deliver.assert_not_called()
        self.assertIn('已受理',self.adapter.next_control_result(.5)['body'])
        self.adapter._started=False

    def test_enrolled_placeholder_pins_authenticated_agent_identity(self):
        cfg=Config(session_name='fixture',key_id='enrolled',secret='synthetic',owner='')
        item=self.env('/clear')
        item['meta']['helper_control_v1'].update(key_id='u_owner',agent_id='ag_actual')
        self.assertFalse(authorize(item,cfg))
        self.assertTrue(authorize(item,cfg,'ag_actual'))
        self.assertFalse(authorize(item,cfg,'ag_other'))
        item['meta']['helper_control_v1']['session']='other'
        self.assertFalse(authorize(item,cfg,'ag_actual'))

    def test_journal_unknown_no_replay_after_restart(self):
        path=str(self.root/'control.db');a=ControlJournal(path)
        self.assertEqual(a.reserve('id'),(True,None))
        self.assertEqual(ControlJournal(path).reserve('id'),(False,None))
        a.finish('id','success')
        self.assertEqual(ControlJournal(path).reserve('id'),(False,'success'))

    def test_guide_not_added_to_control_frame(self):
        helper=SessionHelper(self.cfg)
        self.addCleanup(helper.adapter.close_lane)
        class WS:
            async def send(self,raw):pass
        asyncio.run(helper.process_inbound_message(WS(),self.env('/clear'),enrich_files=False))
        limit=time.monotonic()+3
        while helper.adapter._commands.current is not None or helper.adapter._commands.pending:
            self.assertLess(time.monotonic(),limit)
            time.sleep(.01)
        self.assertEqual(self.inputs(),['/clear'])
        self.assertIn('成功',helper.adapter.next_control_result(.5)['body'])

    def test_console_and_feishu_result_channels(self):
        helper=SessionHelper.__new__(SessionHelper);helper.cfg=self.cfg
        helper.book=AddressBook(self.cfg.session_name,self.cfg.key_id)
        sent=[]
        class WS:
            async def send(self,raw):sent.append(json.loads(raw))
        item={'envelope':self.env('/cost'),'body':'/cost success'}
        asyncio.run(helper.send_control_result(WS(),item))
        self.assertEqual(len(sent),1)
        self.assertEqual(sent[0]['meta']['type'],'session_event')
        self.assertIn('/cost success',sent[0]['body'])
        self.assertLess(abs(json.loads(sent[0]['body']).get('ts',0) - time.time()*1000),10000, 'control result must be on the current Console timeline')
        sent.clear();origin=self.env('/cost',channel='feishu_verified');origin['from']='ou_FAKE9#FB-fixture-2642#robot'
        origin['meta'].update(source_kind='feishu',source_chat_type='personal',source_open_id='ou_FAKE9',source_bot_channel_id='robot')
        asyncio.run(helper.send_control_result(WS(),{'envelope':origin,'body':'/cost success'}))
        self.assertEqual(len(sent),2)
        self.assertTrue(sent[1]['to'].startswith('ou_FAKE9#'))
        self.assertEqual(sent[1]['body'],'/cost success')
        self.assertEqual(sent[1]['meta']['reply_policy'],'no_reply')

if __name__=='__main__':unittest.main()
