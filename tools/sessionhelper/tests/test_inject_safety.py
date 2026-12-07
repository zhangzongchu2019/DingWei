import json
from pathlib import Path
import queue
import tempfile
import threading
import time
import unittest
from unittest.mock import Mock, patch

from sessionhelper.injection_safety import (InjectionCoordinator, InjectionHeld,
    VisibleScreen, modal_reason, tmux_input_reason)
from sessionhelper.cli import CLIAdapter, CLIInjectionNotReceived
from sessionhelper.config import Config

try:
    from _home_isolation import HomeIsolation
except ImportError:
    from tests._home_isolation import HomeIsolation
_HOME = HomeIsolation()
def setUpModule(): _HOME.start()
def tearDownModule(): _HOME.finish()


class InputSafetyTest(unittest.TestCase):
    def test_modal_priority_both_cli_and_quote_negative(self):
        for screen in [
            'Would you like to run this command?\n› 1. Yes, proceed\n  2. No\nPress enter to confirm, esc to cancel\n›',
            "Let's get started.\nChoose the text style\n ❯ 2. Dark mode\n 3. Light mode",
            'Sign in with ChatGPT\n› 1. Sign in\n 2. Provide your own API key',
            'Use daemon?\n› 1. Run without daemon this time\n 2. Enable daemon',
        ]:
            self.assertEqual(modal_reason(screen,True),'modal','SAFETY_MODAL_PRIORITY')
        self.assertEqual(modal_reason('The response mentions Do you trust and Sign in with ChatGPT.'),'')

    def test_draft_cursor_and_dim_placeholder_not_user_text(self):
        self.assertEqual(tmux_input_reason('› HUMAN草稿\n','codex',(8,0)),'draft','SAFETY_DRAFT')
        self.assertEqual(tmux_input_reason('❯ \n','claude',(2,0)),'')
        self.assertEqual(tmux_input_reason('› Ask Codex to do anything\n','codex',(2,0)),'draft')
        self.assertEqual(tmux_input_reason('› \x1b[2mAsk Codex to do anything\x1b[0m\n','codex',(2,0)),'')
        self.assertEqual(tmux_input_reason('› \n  SECOND LINE\n','codex',(2,0)),'draft')
        self.assertEqual(tmux_input_reason('› \x1b[2mAsk Codex to do anything\x1b[0m\n\n  fixture-model default · ~/w\n  ← for agents · ? for shortcuts · warning\n','codex',(2,0)),'','SAFETY_REAL_CODEX_EMPTY')
        self.assertEqual(tmux_input_reason('unknown screen','codex',(2,0)),'input_unknown')

    def test_visible_screen_partial_redraw_removes_old_modal(self):
        s=VisibleScreen(6,100)
        s.feed('Would you like to run this command?\r\n› 1. Yes\r\nPress enter to confirm, esc to cancel')
        self.assertEqual(modal_reason(str(s)),'modal')
        s.feed('\x1b[');s.feed('2J\x1b[H❯ ')
        self.assertEqual(modal_reason(str(s)),'','SAFETY_CURRENT_SCREEN')
        self.assertIn('❯',str(s))

    def test_transaction_only_current_grant_and_disconnect_hold(self):
        c=InjectionCoordinator();c.connect();c.view_active=True;result=[]
        def work():result.append(c.begin('peer.zzc',timeout=1))
        t=threading.Thread(target=work);t.start();event=c.events.get(timeout=1)['data']
        self.assertFalse(c.receive(dict(event,stage='grant',epoch='0'*32)))
        self.assertTrue(c.receive(dict(event,stage='grant')));t.join(1)
        self.assertEqual(result,[event['transaction']]);self.assertTrue(c.authorized(result[0]))
        c.disconnect();self.assertFalse(c.authorized(result[0]),'SAFETY_CONNECTION_CAS')
        with self.assertRaises(InjectionHeld):c.begin(timeout=.01)

    def test_commit_notification_full_never_retries_physical_submission(self):
        c=InjectionCoordinator();c.connect();c.view_active=True;tx='a'*32
        c.current={'id':tx,'state':'granted'}
        while not c.events.full():c.events.put_nowait({})
        with patch('builtins.print'):
            c.finish(tx,True)
        self.assertEqual(c.current['state'],'notification_failed','IS_COMMIT_UNKNOWN_NO_REPLAY')
        with self.assertRaises(InjectionHeld):c.begin(timeout=.01)
        c.connect();self.assertIsNone(c.current)

    def test_reconnect_during_prepare_retains_delivery(self):
        c=InjectionCoordinator();c.connect();c.view_active=True;out=[]
        def work():
            try:c.begin(timeout=1)
            except InjectionHeld:out.append('held')
        t=threading.Thread(target=work);t.start();c.events.get(timeout=1)
        c.connect();t.join(1)
        self.assertEqual(out,['held'],'IS_RECONNECT_NO_STALE_GRANT')

    def test_no_grant_no_injection_and_abort_visible(self):
        c=InjectionCoordinator();c.connect();c.view_active=True
        with self.assertRaises(InjectionHeld):c.begin(timeout=.01)
        self.assertEqual(c.events.get()['data']['stage'],'prepare')
        self.assertEqual(c.events.get()['data']['stage'],'abort')

    def test_three_state_latency_and_authenticated_activity(self):
        for state in ('no-view','empty-view','draft'):
            c=InjectionCoordinator();c.connect()
            if state!='no-view':
                self.assertFalse(c.receive({'stage':'view_state','epoch':'wrong','active':True,'version':1}))
                self.assertTrue(c.receive({'stage':'view_state','epoch':c.epoch,'active':state=='draft','version':1}))
                self.assertFalse(c.receive({'stage':'view_state','epoch':c.epoch,'active':not (state=='draft'),'version':1}),'IS_ACTIVITY_OLD_REVISION')
            result=[]
            def grant():
                try:event=c.events.get(timeout=.3)['data']
                except queue.Empty:return
                time.sleep(.06)
                result.append(c.receive(dict(event,stage='grant')))
            worker=threading.Thread(target=grant);worker.start()
            began=time.monotonic()
            try:tx=c.begin(timeout=.15)
            except InjectionHeld:self.fail('IS_IDLE_NO_GRANT_ROUNDTRIP')
            elapsed=time.monotonic()-began
            if state=='draft':
                self.assertGreaterEqual(elapsed,.05,'IS_DRAFT_REQUIRES_PREPARED')
                self.assertEqual(c.current.get('fast',False),False,'IS_DRAFT_NO_FAST_BYPASS')
            else:
                self.assertLess(elapsed,.04,'IS_IDLE_NO_GRANT_ROUNDTRIP')
                self.assertTrue(c.events.empty(),'IS_IDLE_NO_PREPARE')
            self.assertTrue(c.authorized(tx));c.finish(tx,True);worker.join(.4)
            if state=='draft':self.assertEqual(result,[True])
            else:self.assertTrue(c.events.empty(),'IS_IDLE_NO_COMMIT_ROUNDTRIP')
        c=InjectionCoordinator();c.connect();tx=c.begin();c.disconnect()
        self.assertFalse(c.authorized(tx),'IS_FAST_CONNECTION_CAS')

    def test_delayed_view_activity_revokes_fast_grant_per_review_probe(self):
        c=InjectionCoordinator();c.connect()
        tx=c.begin(timeout=.01)
        self.assertTrue(c.authorized(tx))
        self.assertTrue(c.receive({'stage':'view_state','epoch':c.epoch,'active':True,'version':1}))
        self.assertFalse(c.authorized(tx),'IS_ACTIVE_VIEW_DRAFT_MUST_NOT_BYPASS_BARRIER')
        # Neither a newer idle hint nor a replayed grant may resurrect the op.
        self.assertTrue(c.receive({'stage':'view_state','epoch':c.epoch,'active':False,'version':2}))
        self.assertFalse(c.receive({'stage':'grant','epoch':c.epoch,'transaction':tx}))
        self.assertFalse(c.authorized(tx),'IS_REVOKED_FAST_GRANT_NOT_REVIVED')
        with self.assertRaises(InjectionHeld):c.claim(tx)
        c.finish(tx,False)
        self.assertIsNone(c.current)

    def test_activity_during_cli_probe_sends_zero_bytes(self):
        a=self.adapter();c=a.injection_safety;c.connect();probing=threading.Event();resume=threading.Event();result=[]
        def probe():
            probing.set()
            if not resume.wait(2):raise RuntimeError('fixture probe wait expired')
            return ''
        def inject():
            try:a.inject_text('RETAINED_DELIVERY')
            except InjectionHeld:result.append('held')
            except Exception as exc:result.append(type(exc).__name__)
        with patch.object(a,'input_safety_reason',side_effect=probe):
            worker=threading.Thread(target=inject);worker.start()
            try:
                self.assertTrue(probing.wait(2))
                c.receive({'stage':'view_state','epoch':c.epoch,'active':True,'version':1})
            finally:resume.set();worker.join(2)
        self.assertFalse(worker.is_alive())
        self.assertEqual(result,['held'],'IS_LATE_ACTIVITY_FINAL_CLAIM')
        self.assertFalse(a.child.send.called,'IS_LATE_ACTIVITY_ZERO_BYTES')
        self.assertIsNone(c.current)

    def test_claim_and_activity_have_one_submission_order(self):
        # Force both lock orders repeatedly, rather than relying on scheduler luck.
        for activity_first in (True,False):
            for _ in range(20):
                c=InjectionCoordinator();c.connect();tx=c.begin();ready=threading.Event();result=[]
                def update():
                    ready.wait(1)
                    c.receive({'stage':'view_state','epoch':c.epoch,'active':True,'version':1})
                worker=threading.Thread(target=update);worker.start()
                if activity_first:
                    ready.set();worker.join(1)
                    with self.assertRaises(InjectionHeld,msg='IS_ACTIVITY_BEFORE_CLAIM_HELD'):c.claim(tx)
                    c.finish(tx,False)
                else:
                    c.claim(tx);ready.set();worker.join(1)
                    self.assertEqual(c.current['state'],'writing','IS_CLAIMED_WRITE_NOT_RETRIED')
                    c.finish(tx,True)
                self.assertFalse(worker.is_alive())
                self.assertIsNone(c.current)

    def test_stale_activity_cannot_revoke_current_fast_grant(self):
        c=InjectionCoordinator();c.connect()
        c.receive({'stage':'view_state','epoch':c.epoch,'active':False,'version':2});tx=c.begin()
        for epoch,version in (('0'*32,3),(c.epoch,1),(c.epoch,2)):
            self.assertFalse(c.receive({'stage':'view_state','epoch':epoch,'active':True,'version':version}))
            self.assertTrue(c.authorized(tx),'IS_STALE_ACTIVITY_NO_EFFECT')
        c.claim(tx);c.finish(tx,True)

    def test_three_state_delivery_latency(self):
        for active in (None,False,True):
            a=self.adapter();c=a.injection_safety;c.connect()
            if active is not None:c.receive({'stage':'view_state','epoch':c.epoch,'active':active,'version':1})
            def grant():
                try:event=c.events.get(timeout=.3)['data']
                except queue.Empty:return
                time.sleep(.06);c.receive(dict(event,stage='grant'))
            worker=threading.Thread(target=grant);worker.start()
            began=time.monotonic();a.inject_text('LATENCY_FIXTURE');elapsed=time.monotonic()-began
            self.assertEqual(a.child.send.call_args_list[0].args,('LATENCY_FIXTURE',))
            if active:self.assertGreaterEqual(elapsed,.20,'IS_DRAFT_DELIVERY_BARRIER')
            else:self.assertLess(elapsed,.24,'IS_IDLE_DELIVERY_LATENCY')
            worker.join(.4)

    def test_tmux_probe_timeout_unknown_with_total_budget(self):
        import subprocess,sys
        a=self.adapter();a.launch_mode='tmux';a.tmux_session='synthetic-unused'
        real=subprocess.check_output;timeouts=[]
        def slow_probe(cmd,**kw):
            timeouts.append(kw['timeout'])
            return real([sys.executable,'-c','import time;time.sleep(2)'],**kw)
        began=time.monotonic()
        with patch('sessionhelper.cli.subprocess.check_output',side_effect=slow_probe):
            reason=a.input_safety_reason()
        self.assertEqual(reason,'input_unknown','IS_TIMEOUT_NOT_EMPTY')
        self.assertLessEqual(max(timeouts),.18,'IS_TMUX_CONFIGURED_BUDGET')
        self.assertLess(time.monotonic()-began,.25,'IS_TMUX_PROBE_BOUNDED')

    def adapter(self):
        a=CLIAdapter(Config(session_name='unit-safety',key_id='synthetic-safety',secret='fixture',cli_FFFK='claude',cli_FAKE03='pty'))
        a.child=Mock();a.child.isalive.return_value=True;a.ready.set();a.last_output_at=time.time()-10
        return a

    def test_final_locked_guard_sends_zero_bytes_and_enter(self):
        a=self.adapter()
        with patch.object(a,'input_safety_reason',return_value='draft'):
            with self.assertRaises(InjectionHeld):a.inject_text('INJECTED')
        self.assertEqual(a.child.send.call_count,0,'SAFETY_NO_KEYS_WHEN_BUSY')

    def test_permission_modal_after_start_sends_zero_bytes(self):
        a=self.adapter();a.startup_done=True
        a.visible_screen.feed('Permission required\r\n❯ 1. Allow\r\nEsc to cancel')
        self.assertFalse(a.is_idle(),'SAFETY_RUNTIME_MODAL')
        with self.assertRaises(InjectionHeld):a.inject_text('SHOULD_NOT_CONFIRM')
        self.assertFalse(a.child.send.called,'SAFETY_MODAL_NO_ENTER')

    def test_clean_input_single_submission_and_io_unknown_not_retry(self):
        a=self.adapter();a.inject_text('ONLY_DELIVERY')
        self.assertEqual(a.child.send.call_args_list[0].args,('ONLY_DELIVERY',))
        self.assertEqual(a.child.send.call_args_list[1].args,('\r',))
        a.child.send.side_effect=OSError('synthetic I/O unknown')
        with self.assertRaises(CLIInjectionNotReceived) as caught:a.inject_text('ONE_ATTEMPT')
        self.assertFalse(caught.exception.retryable,'SAFETY_UNKNOWN_NO_REINJECT')

    def test_wait_timeout_reminds_never_forces_or_logs_body(self):
        a=self.adapter();a.safety_pending=3;a.safety_wait_started=time.monotonic()-61
        with patch('builtins.print') as output:
            a.note_safety_wait('draft')
        self.assertIn('pending=3',str(output.call_args));self.assertFalse(a.child.send.called)



class TmuxDraftSafetyTest(unittest.TestCase):
    @unittest.skipUnless(__import__('shutil').which('tmux'), 'tmux unavailable')
    def test_real_tmux_human_line_then_independent_delivery(self):
        import os, subprocess, sys
        with tempfile.TemporaryDirectory(prefix='is-tmux-') as tmp:
            root=Path(tmp);sock=root/'s';sock.mkdir(mode=0o700)
            log=root/'submitted.jsonl';program=root/'cli.py'
            program.write_text("import sys,json\np="+repr(str(log))+"\nsys.stdout.write('> ');sys.stdout.flush()\nfor line in sys.stdin:\n with open(p,'a') as f:f.write(json.dumps(line.rstrip('\\r\\n'))+'\\n')\n sys.stdout.write('> ');sys.stdout.flush()\n")
            env={'TMUX_TMPDIR':str(sock),'HOME':tmp}
            with patch.dict(os.environ,env):
                a=CLIAdapter(Config(session_name='safety-local',key_id='fixture-local',secret='fixture',cli_FFFK='claude',cli_FAKE03='tmux',cli_FFA=[sys.executable,str(program)],cli_FFE=tmp,cli_FAKE0_0000000=4,cli_FAKE00_0000001=.1))
                try:
                    self.assertTrue(a.start());subprocess.run(['tmux','send-keys','-t',a.tmux_session,'-l','HUMAN DRAFT'],check=True)
                    time.sleep(.9)
                    before_status=subprocess.check_output(['tmux','show-options','-v','-t',a.tmux_session,'status-right'],text=True)
                    a.safety_pending=2
                    with self.assertRaises(InjectionHeld):a.inject_text('DELIVERY')
                    self.assertIn('2',subprocess.check_output(['tmux','show-options','-v','-t',a.tmux_session,'status-right'],text=True),'IS_TMUX_PENDING_COUNT')
                    a.set_safety_pending(0)
                    self.assertEqual(subprocess.check_output(['tmux','show-options','-v','-t',a.tmux_session,'status-right'],text=True),before_status,'IS_TMUX_RESTORE_INHERITED_STATUS')
                    self.assertFalse(log.exists(),'IS_TMUX_NO_JOINED_SUBMISSION')
                    subprocess.run(['tmux','send-keys','-t',a.tmux_session,'Enter'],check=True)
                    end=time.time()+2
                    while not log.exists() and time.time()<end:time.sleep(.02)
                    a.inject_text('DELIVERY');time.sleep(.2)
                    self.assertEqual([json.loads(x) for x in log.read_text().splitlines()],['HUMAN DRAFT','DELIVERY'],'IS_TMUX_TWO_INDEPENDENT_SUBMISSIONS')
                finally:
                    a.stop();subprocess.run(['tmux','kill-server'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)

class PersistentSafetyWaitTest(unittest.IsolatedAsyncioTestCase):
    async def test_held_even_if_idle_flips_retains_fifo_and_id(self):
        import asyncio
        from sessionhelper.app import SessionHelper
        from sessionhelper.config import load_config
        class Adapter:
            blocked=True
            handled=[]
            def is_idle(self):return True
            def handle_delivery(self,env,*callbacks):
                if self.blocked:raise InjectionHeld('prepared race')
                self.handled.append(env['body']);return ''
        class WS:
            def __init__(self):self.sent=[]
            async def send(self,s):self.sent.append(json.loads(s))
        with tempfile.TemporaryDirectory() as tmp:
            helper=SessionHelper(load_config({'SH_MODE':'cli','SH_SESSION_NAME':'safety','SH_KEY_ID':'fixture-local','SH_SECRET':'fixture','SH_INBOX_DB':str(Path(tmp)/'in.db'),'SH_CLI_CWD':tmp}))
            a=Adapter();helper.adapter=a;ws=WS()
            for n in (1,2):helper.delivery_inbox.accept(f'd{n}',{'from':'peer#fixture-local','body':str(n),'meta':{'type':'delivery','delivery_id':f'd{n}'}})
            task=asyncio.create_task(helper.delivery_worker_loop(ws))
            try:
                end=time.monotonic()+2
                while not ws.sent and time.monotonic()<end:await asyncio.sleep(.02)
                self.assertEqual(helper.delivery_inbox.pending_count(),2,'IS_PERSISTENT_FIFO_NO_DROP')
                self.assertEqual(ws.sent[0]['meta']['state'],'busy','IS_HOLD_NOT_FAILED')
                self.assertEqual(ws.sent[0]['meta']['delivery_id'],'d1')
                a.blocked=False;end=time.monotonic()+3
                while helper.delivery_inbox.pending_count() and time.monotonic()<end:await asyncio.sleep(.02)
                self.assertEqual(a.handled,['1','2'],'IS_FIFO_NO_BYPASS')
                self.assertFalse(any(x['meta']['state']=='failed' for x in ws.sent))
            finally:task.cancel();await asyncio.gather(task,return_exceptions=True)

if __name__=='__main__':unittest.main()
