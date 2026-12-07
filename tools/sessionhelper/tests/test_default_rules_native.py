import copy
import queue
import threading
import types
import unittest
from unittest import mock

from sessionhelper.default_rules import RulesError
from sessionhelper.default_rules_native import NativeRulesGuard,claude_argv,ARGV_LIMIT

class Client:
    def __init__(self):
        self.pin={'version':'fixture'};self.path='/synthetic-pin';self.calls=[]
        self.cache=types.SimpleNamespace(verify_pin=lambda *_:'DEFAULT RULES')
    def acquire_sync(self):self.calls.append('verified');return 'DEFAULT RULES'
    def configured(self):self.calls.append('configured')

class DefaultRulesNativeTests(unittest.TestCase):
    def guard(self,mode='driver',cli='claude'):
        return NativeRulesGuard(Client(),types.SimpleNamespace(mode=mode,cli_FFFK=cli,sub_agents_v1=False))

    def test_claude_private_append_and_other_arguments_survive(self):
        original=['claude','-p','--model','fixture-model','--append-system-prompt','PRIVATE APPEND','--settings','private-settings.json']
        before=list(original);result=claude_argv(original,'DEFAULT RULES')
        self.assertEqual(original,before)
        self.assertEqual(result[:-2],['claude','-p','--model','fixture-model','--settings','private-settings.json'])
        self.assertLess(result[-1].index('DEFAULT RULES'),result[-1].index('PRIVATE APPEND'))
        self.assertNotIn('AGENTS.override',str(result))
        for args in (['claude','--resume','old'],['claude','-c'],['claude','--append-system-prompt'],['claude','--append-system-prompt=x','--append-system-prompt=y']):
            with self.assertRaisesRegex(RulesError,'adapter_unsupported'):claude_argv(args,'DEFAULT')
        with self.assertRaises(RulesError):claude_argv(['claude'],'大'*ARGV_LIMIT)

    def test_codex_real_thread_request_retains_effective_config_and_context_provider(self):
        from sessionhelper.codexDriver import CodexProtocolDriver
        d=CodexProtocolDriver.__new__(CodexProtocolDriver)
        for key,value in dict(_required_bound_thread_id='',_connection_generation=1,_workdir='/fixture',_ephemeral=True,_approval_policy=None,_sandbox=None,_model='fixture-model',_model_provider='fixture-provider',dynamic_tools=[{'name':'private-tool'}],_private_endpoint=None,_rpc=object()).items():setattr(d,key,value)
        d.context_provider=lambda **_: 'PRIVATE ORIGINAL PROVIDER'
        requests=[]
        def request(method,params):
            requests.append((method,copy.deepcopy(params)))
            if method=='config/read':return {'config':{'developer_instructions':'PRIVATE EFFECTIVE PROFILE'}}
            return {'thread':{'id':'synthetic-thread'}}
        d._request=request;guard=self.guard();guard.attach(d,'codex');d._ensure_thread()
        self.assertEqual([x[0] for x in requests],['config/read','thread/start'])
        params=requests[-1][1];text=params['developerInstructions']
        self.assertIn('DEFAULT RULES',text);self.assertIn('PRIVATE EFFECTIVE PROFILE',text);self.assertIn('PRIVATE ORIGINAL PROVIDER',text)
        self.assertEqual(params['modelProvider'],'fixture-provider');self.assertEqual(params['dynamicTools'],[{'name':'private-tool'}])
        self.assertEqual(guard.client.calls,['verified','configured'])

    def test_codex_unknown_bound_context_stops_before_transport(self):
        guard=self.guard();guard.client.pin=None
        driver=types.SimpleNamespace(_required_bound_thread_id='old-thread',_thread_id='old-thread',lane_id='')
        guard.attach(driver,'codex')
        with self.assertRaisesRegex(RulesError,'adapter_unsupported'):driver.before_native_start()
        self.assertFalse(guard.client.calls)

    def test_claude_real_start_has_barrier_before_process_and_keeps_original_for_respawn(self):
        from sessionhelper.claudeDriver import ClaudeProtocolDriver
        d=ClaudeProtocolDriver.__new__(ClaudeProtocolDriver)
        d._proc=None;d._cmd=['claude','-p','--append-system-prompt','PRIVATE'];d._env=None;d._cwd=None
        d._stop=threading.Event();d._read_loop=lambda:None
        guard=self.guard();guard.attach(d,'claude');seen=[]
        def popen(argv,**kwargs):
            self.assertEqual(guard.client.calls[-1:],[ 'verified'])
            seen.append(list(argv));return types.SimpleNamespace(poll=lambda:None)
        with mock.patch('sessionhelper.default_rules_native.native_version'),mock.patch('sessionhelper.claudeDriver.subprocess.Popen',side_effect=popen):
            d.start();d._proc=None;d.start()
        self.assertEqual(seen[0],seen[1]);self.assertEqual(seen[0][-1].count('DEFAULT RULES'),1);self.assertIn('PRIVATE',seen[0][-1])

    def test_pty_tmux_and_respawn_stop_before_any_process_on_barrier_failure(self):
        from sessionhelper.cli import CLIAdapter
        d=CLIAdapter.__new__(CLIAdapter);d.child=None;d.ready=threading.Event()
        d.win_rows=24;d.win_cols=80  # Injection-safety screen reset uses the real adapter dimensions.
        d.before_native_start=mock.Mock(side_effect=RulesError('integrity_failed'))
        with mock.patch('sessionhelper.cli.pexpect.spawn') as spawn,mock.patch('sessionhelper.cli.subprocess.run') as run:
            with self.assertRaises(RulesError):d.start_pty()
            with self.assertRaises(RulesError):d.start_tmux()
            d.respawn_count=0;d.output_q=queue.Queue();d.terminal_q=queue.Queue();d.stopping=threading.Event()
            with mock.patch('sessionhelper.cli.time.sleep'):self.assertFalse(d._respawn_child())
            spawn.assert_not_called();run.assert_not_called()
        self.assertEqual(d.before_native_start.call_count,3)

    def test_unknown_cli_gemini_tmux_and_child_runtime_cannot_spawn_unruled(self):
        for cli,launch in (('gemini','pty'),('codex','pty'),('claude','tmux')):
            guard=self.guard('cli',cli);adapter=types.SimpleNamespace(command=[cli],launch_mode=launch)
            guard.attach_adapter(adapter)
            with self.assertRaisesRegex(RulesError,'adapter_unsupported'):adapter.before_native_start()
        guard=self.guard();guard.cfg.sub_agents_v1=True
        with self.assertRaises(RulesError):guard.attach_adapter(object())
        with self.assertRaises(RulesError):self.guard().attach(object(),'unknown-wrapper')

    def test_effective_config_failure_does_not_replace_private_instructions(self):
        guard=self.guard();d=types.SimpleNamespace(_required_bound_thread_id='',_workdir='/fixture',_request=lambda *_:{'config':{'developer_instructions':['unsupported']}})
        guard.attach(d,'codex');params={'developerInstructions':'PRIVATE'}
        with self.assertRaises(RulesError):d.default_rules_context(params)
        self.assertEqual(params['developerInstructions'],'PRIVATE')

    def test_codex_new_transport_with_old_thread_is_not_an_implicit_resume(self):
        guard=self.guard();driver=types.SimpleNamespace(_thread_id='known-thread',_required_bound_thread_id='',lane_id='')
        guard._known_threads['known-thread']=(guard.client.pin,guard.client.path)
        guard.attach(driver,'codex')
        with mock.patch('sessionhelper.default_rules_native.native_version'):
            try:driver.before_native_start()
            except RulesError as exc:self.assertEqual(exc.code,'adapter_unsupported')
            else:self.fail('DRD_D7_RESTART: a new native transport must not silently resume an old rule pin')

    def test_known_blocked_rules_stop_all_pty_input_before_write(self):
        from sessionhelper.cli import CLIAdapter
        d=CLIAdapter.__new__(CLIAdapter);d.wait_for_web_idle=lambda:None;d.start=lambda:True
        d.child=types.SimpleNamespace(send=mock.Mock());d.write_lock=threading.Lock()
        d.before_business_input=mock.Mock(side_effect=RulesError('revoked'))
        for call in (lambda:d.inject_text('synthetic'),d.submit_enter,lambda:d.write_terminal_input('synthetic'),lambda:d.send_tmux_text('synthetic')):
            with self.assertRaisesRegex(RulesError,'revoked'):call()
        d.child.send.assert_not_called()

    def test_known_blocked_rules_stop_claude_before_dispatch_ledger(self):
        from sessionhelper.claudeDriver import ClaudeProtocolDriver
        d=ClaudeProtocolDriver.__new__(ClaudeProtocolDriver);d.health=lambda:True
        d._store=types.SimpleNamespace(get=lambda *_:None,upsert=mock.Mock())
        d._turn_lock=threading.Lock();d._active_lock=threading.Lock();d._active=None
        d._busy_admission=types.SimpleNamespace(before_submit=lambda *_:True)
        d.before_business_input=mock.Mock(side_effect=RulesError('scope_changed'))
        with self.assertRaisesRegex(RulesError,'scope_changed'):d.deliver('synthetic-envelope','synthetic body')
        d._store.upsert.assert_not_called()
