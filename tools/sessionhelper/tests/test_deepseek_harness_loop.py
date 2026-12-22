"""真实子进程验证 Harness 事件、续接、失败、幂等与停止边界。"""
import json
import os
from pathlib import Path
import sys
import tempfile
import time
import unittest
from unittest.mock import patch

from sessionhelper.deepseekDriver import DeepSeekHarnessDriver


FAKE = r'''
import json, os, subprocess, sys, time
from pathlib import Path
body = sys.stdin.read()
root = Path(os.environ['DSH_HOME'])
with (root/'calls.jsonl').open('a') as f:
    f.write(json.dumps({'args':sys.argv[1:], 'body':body})+'\n')
def emit(e): print(json.dumps(e), flush=True)
sid = 'session-test'
if '--session-id' in sys.argv:
    sid = sys.argv[sys.argv.index('--session-id')+1]
emit({'type':'session','sessionId':sid,'cwd':os.getcwd()})
if body == 'malformed':
    emit([]); sys.exit(1)
emit({'type':'status','phase':'turn_start','turn':1})
emit({'type':'dingwei_native','sessionId':sid,'phase':'turn/start','turn':1,'time':time.time()*1000})
if body in ('child-hang','child-done'):
    code="import signal,time;from pathlib import Path;signal.signal(signal.SIGTERM,signal.SIG_IGN);Path('child.pid').write_text(str(__import__('os').getpid()));time.sleep(60)"
    subprocess.Popen([sys.executable,'-c',code],stdin=subprocess.DEVNULL,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
    while not Path('child.pid').exists(): time.sleep(.01)
if body in ('hang','child-hang'): time.sleep(60)
if body == 'missing': sys.exit(1)
emit({'type':'tool_call','callId':'call-1','tool':'read_file','input':{'path':'hello.txt'}})
emit({'type':'tool_result','callId':'call-1','status':'completed','result':'hello'})
kind = 'error' if body == 'fail' else 'completed'
emit({'type':'status','phase':'turn_end','turn':1,'reason':{'kind':kind}})
emit({'type':'dingwei_native','sessionId':sid,'phase':'turn/end','turn':1,'time':time.time()*1000,'reason':{'kind':kind}})
emit({'type':'final','sessionId':sid,'text':'REPLY:'+body,'reason':{'kind':kind}})
sys.exit(1 if body == 'fail' else 0)
'''


class DeepSeekHarnessTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix='dsh-driver-')
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.home = self.root/'dsh'
        self.env = patch.dict(os.environ, DSH_HOME=str(self.home))
        self.env.start(); self.addCleanup(self.env.stop)
        self.fake = self.root/'fake.py'; self.fake.write_text(FAKE)
        self.driver = self.create_driver()

    def create_driver(self, timeout=3):
        driver = DeepSeekHarnessDriver(store_path=str(self.root/'ledger.db'),
                                      cwd=str(self.root), cmd=[sys.executable,str(self.fake)], timeout=timeout)
        self.addCleanup(driver.stop)
        return driver

    def wait(self, ident, state=None):
        deadline = time.monotonic()+5
        while time.monotonic()<deadline:
            list(self.driver.events())
            receipt = self.driver.poll_receipt(ident)
            if receipt.state == state or (state is None and receipt.state in ('done','failed','unknown')):
                return receipt
            time.sleep(.02)
        self.fail('receipt not settled: '+repr(receipt))

    def test_success_tools_and_two_turn_resume(self):
        self.driver.deliver('first','first\nmultiline')
        self.assertEqual(self.wait('first').state,'done')
        events = list(self.driver.events())
        call = next(e for e in events if e.kind=='tool_call' and e.data.get('input'))
        self.assertEqual(call.data['input'], {'path':'hello.txt'})
        result = next(e for e in events if e.data.get('phase')=='result')
        self.assertEqual(result.data['result'],'hello')
        self.assertTrue(all(e.delivery_id=='first' for e in events))
        self.driver.deliver('second','second')
        self.assertEqual(self.wait('second').state,'done')
        calls=[json.loads(s) for s in (self.home/'calls.jsonl').read_text().splitlines()]
        self.assertEqual(calls[0]['body'],'first\nmultiline')
        self.assertIn('--session-id',calls[1]['args'])
        self.assertEqual(len(calls),2)

    def test_failure_preserves_session_and_is_not_success(self):
        self.driver.deliver('failed','fail')
        self.assertEqual(self.wait('failed').state,'failed')
        self.assertEqual(self.driver._binding('session'),'session-test')
        self.driver.deliver('next','ok')
        self.assertEqual(self.wait('next').state,'done')
        calls=[json.loads(s) for s in (self.home/'calls.jsonl').read_text().splitlines()]
        self.assertIn('--session-id',calls[1]['args'])

    def test_duplicate_is_not_executed_twice_after_restart(self):
        self.driver.deliver('same','ok'); self.wait('same')
        self.driver.stop()
        self.driver=self.create_driver()
        self.driver.deliver('same','different')
        self.assertEqual(self.wait('same').state,'done')
        self.assertEqual(len((self.home/'calls.jsonl').read_text().splitlines()),1)

    def test_missing_final_is_unknown_and_blocks_automatic_replay(self):
        self.driver.deliver('broken','missing')
        self.assertEqual(self.wait('broken').state,'unknown')
        self.assertEqual(self.driver.deliver('broken','ok').state,'unknown')
        self.assertEqual(self.driver.deliver('new','ok').state,'failed')
        self.assertEqual(len((self.home/'calls.jsonl').read_text().splitlines()),1)

    def test_timeout_reaps_process_and_keeps_unknown(self):
        self.driver=self.create_driver(timeout=.15)
        self.driver.deliver('timeout','hang')
        self.assertEqual(self.wait('timeout').state,'unknown')
        self.assertIsNone(self.driver._proc)
        self.assertEqual(self.driver.deliver('timeout','ok').state,'unknown')

    def test_targeted_interrupt_without_native_terminal_keeps_unknown(self):
        self.driver.deliver('slow','hang')
        deadline=time.monotonic()+3
        while time.monotonic()<deadline:
            if 'turn=' in self.driver.poll_receipt('slow').detail: break
            time.sleep(.02)
        self.assertFalse(self.driver.interrupt_delivery('other','1'))
        self.assertTrue(self.driver.interrupt_delivery('slow','1'))
        self.assertEqual(self.wait('slow').state,'unknown')
        self.assertEqual(self.driver.deliver('next','ok').state,'failed')

    def test_does_not_report_done_before_events_are_drained(self):
        self.driver.deliver('drain','ok')
        self.driver._worker.join(3)
        self.assertEqual(self.driver.poll_receipt('drain').state,'processing')
        list(self.driver.events())
        self.assertEqual(self.driver.poll_receipt('drain').state,'done')

    def test_invalid_json_shape_fails_closed(self):
        self.driver.deliver('bad','malformed')
        self.assertEqual(self.wait('bad').state,'unknown')

    def test_exclusive_session_owner(self):
        self.driver.start()
        other=self.create_driver()
        with self.assertRaises(BlockingIOError): other.start()

    def test_stale_submission_is_not_replayed_on_restart(self):
        self.driver.start()
        self.driver._db.execute("INSERT INTO deliveries(id,state) VALUES ('stale','submitted')")
        self.driver.stop()
        self.driver=self.create_driver(); self.driver.start()
        self.assertEqual(self.driver.deliver('stale','ok').state,'unknown')
        self.assertFalse((self.home/'calls.jsonl').exists())

    def test_adapter_queue_admission_and_completion(self):
        from sessionhelper.config import Config
        from sessionhelper.driver_adapter import DriverAdapter
        with patch.dict(os.environ, SH_DRIVER='deepseek-harness'):
            adapter=DriverAdapter(Config(session_name='timer-test',key_id='test',secret='test',
                                         state_dir=str(self.root/'state')),driver=self.driver)
        adapter.start()
        self.addCleanup(adapter.close_lane)
        admitted=[]
        adapter.handle_delivery({'id':'via-adapter','body':'ok'},on_admitted=lambda:admitted.append(True))
        deadline=time.monotonic()+5
        while time.monotonic()<deadline:
            receipt=self.driver.poll_receipt('dw-via-adapter')
            if receipt.state=='done' and admitted: break
            time.sleep(.05)
        self.assertEqual(receipt.state,'done')
        self.assertEqual(admitted,[True])

    def test_fast_failure_keeps_turn_and_native_times(self):
        from sessionhelper.driver_adapter import DriverAdapter
        self.driver.deliver('fast','fail')
        self.driver._worker.join(3)
        list(self.driver.events())
        receipt=self.driver.poll_receipt('fast')
        self.assertEqual(DriverAdapter._receipt_turn_id(receipt),'1')
        self.assertEqual(DriverAdapter._receipt_terminal_outcome(receipt),'failed')
        self.assertIsNotNone(self.driver.native_admission_time('fast','1'))
        self.assertGreaterEqual(self.driver.native_terminal_time('fast'),self.driver.native_admission_time('fast','1'))

    def test_large_event_backlog_is_paginated_without_loss(self):
        self.driver.start()
        self.driver._db.execute("INSERT INTO deliveries(id,state) VALUES ('large','processing')")
        self.driver._db.execute('BEGIN')
        for n in range(10020):
            self.driver._emit('large','state_change',data={'ordinal':n})
        self.driver._db.execute('COMMIT')
        seen=set()
        for _ in range(45):
            seen.update(e.data['ordinal'] for e in self.driver.events())
        self.assertEqual(seen,set(range(10020)))

    def test_background_child_is_reaped_on_success_and_timeout(self):
        for body in ('child-done','child-hang'):
            with self.subTest(body=body):
                pidfile=self.root/'child.pid'
                if pidfile.exists(): pidfile.unlink()
                self.driver.timeout=.3
                self.driver.deliver(body,body)
                receipt=self.wait(body)
                self.assertEqual(receipt.state,'done' if body=='child-done' else 'unknown')
                pid=int(pidfile.read_text())
                stat=Path('/proc')/str(pid)/'stat'
                deadline=time.monotonic()+2
                while stat.exists() and stat.read_text().split()[2]!='Z' and time.monotonic()<deadline:
                    time.sleep(.02)
                self.assertTrue(not stat.exists() or stat.read_text().split()[2]=='Z')

    def test_durable_inbox_records_native_times(self):
        self.check_durable_inbox('ok', 'processed')

    def test_stale_native_times_cannot_ack(self):
        self.fake.write_text(FAKE.replace('time.time()*1000', '(time.time()-3600)*1000'))
        self.check_durable_inbox('ok', 'admission_unknown')

    def test_rejected_native_terminal_cannot_use_receipt_fallback(self):
        from sessionhelper.inbox import DeliveryInbox
        with patch.object(DeliveryInbox, 'record_native_terminal', side_effect=ValueError('invalid proof')):
            self.check_durable_inbox('ok', 'admitted', 'turn_terminal_unknown')

    def check_durable_inbox(self, body, expected, error=None):
        from sessionhelper.config import Config
        from sessionhelper.driver_adapter import DriverAdapter
        from sessionhelper.inbox import DeliveryInbox
        did='dw-dlv_'+'b'*32
        envelope={'body':body,'meta':{'delivery_id':did,'delivery_ack_protocol':2,
                                    'processing_mode':'driver','ack_generation':1}}
        inbox=DeliveryInbox(str(self.root/'inbox.db'),session_name='timer-test')
        inbox.accept(did,envelope); inbox.claim_next()
        with patch.dict(os.environ, SH_DRIVER='deepseek-harness'):
            adapter=DriverAdapter(Config(session_name='timer-test',key_id='test',secret='test',
                                         state_dir=str(self.root/'state')),driver=self.driver)
        adapter.delivery_lifecycle=inbox
        adapter.start(); self.addCleanup(adapter.close_lane)
        adapter.handle_delivery(envelope)
        deadline=time.monotonic()+5
        while time.monotonic()<deadline:
            row=inbox.lifecycle(did)
            if row['state']==expected and (error is None or row['error']==error): break
            time.sleep(.02)
        self.assertEqual(row['state'],expected)
        if error is not None:
            self.assertEqual(row['error'], error)
        if expected != 'processed':
            self.assertIsNone(row['processed_at'])
            next_receipt = self.driver.deliver('blocked-next', 'must not run')
            self.assertEqual(next_receipt.state, 'failed')
            self.assertIn('previous delivery unresolved', next_receipt.detail)
            return
        self.assertEqual(row['turn_outcome'],'completed')
        self.assertEqual(row['admitted_at'],self.driver.native_admission_time(did,'1'))
        self.assertEqual(row['processed_at'],self.driver.native_terminal_time(did))


if __name__=='__main__': unittest.main()
