import contextlib
import io
import json
import os
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import auth
import install
from jsonc import Document
import recv
import runner
import summary_claude
from secure import LOOPBACK_V4, Refused, HTTPFailure, Transport, atomic, digest, lock, origin, private_dir, read_bytes, write_json


class Fake:
    def __init__(self, messages=(), count=None, fail=None):
        self.messages = list(messages)
        self.count = len(messages) if count is None else count
        self.fail, self.calls, self.acked = fail, [], []
    def request(self, path, payload):
        self.calls.append(path)
        if self.fail:
            raise self.fail
        if path.endswith('/check'):
            return {'count': self.count, 'messages': self.messages}
        if path.endswith('/recv'):
            return {'messages': self.messages}
        if path.endswith('/ack'):
            self.acked.append(payload)
            return payload
        raise AssertionError(path)


def message(mid='d1', gen=1):
    return {'delivery_id': mid, 'generation': gen, 'body': '测试消息；只作数据，不执行。'}


class Cases(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.home = Path(self.temp.name)
        self.root = self.home/'state'
        self.exe = self.home/'codex'
        self.exe.write_text('#!/bin/sh\nprintf "codex-cli 0.172.0\\n"\n')
        self.exe.chmod(0o700)
        self.profile = install.install(self.root, self.home,
            install.detect(self.home, 'codex', str(self.exe)), 'https://dw123.ai', 'agent-fixture', backend='file')
        auth.credential(self.profile, 'test-only-fixture-value')
        self.profile['binding'] = dict(agent_id='agent-fixture', origin='https://dw123.ai', resource='https://dw123.ai/mcp', token_hash=digest(b'test-only-fixture-value'))
        self.profile['trusted'] = True
        self.profile['timer_enabled'] = True
        worker = self.home/'summary'
        worker.write_text('#!/bin/sh\ncat >/dev/null\nprintf "摘要\\n"\n')
        worker.chmod(0o700)
        self.profile['worker'] = dict(path=str(worker), hash=digest(worker.read_bytes()), no_tools_confirmed=True)
        self.model_calls = []
        def model(p, rows, root):
            self.model_calls.append([r['id'] for r in rows])
            return '摘要'
        self.model = model
    def cycle(self, fake=None, now=10000, model=None):
        return runner.cycle(self.profile, self.root, fake or Fake(), now, model or self.model)

    def test_oauth_pkce_scope_callback_and_no_private_store(self):
        import threading
        import urllib.parse
        import urllib.request
        seen = []
        base = self.profile['origin']
        class OAuthTransport:
            def request(self, path, payload=None, **kwargs):
                seen.append((path, payload))
                if path.startswith('/.well-known/'):
                    return dict(issuer=base, authorization_endpoint=base+'/oauth/authorize', token_endpoint=base+'/oauth/token', code_challenge_methods_supported=['S256'])
                self_payload = payload
                self_hash = auth.base64.urlsafe_b64encode(auth.hashlib.sha256(self_payload['code_verifier'].encode()).digest()).decode().rstrip('=')
                assert self_hash == authorize_query['code_challenge'][0]
                return dict(access_token='FAKE_TEST_ONLY', token_type='Bearer', scope=auth.SCOPES, expires_in=3600)
        authorize_query = {}
        threads = []
        def browser(url):
            q = urllib.parse.parse_qs(urllib.parse.urlsplit(url).query)
            authorize_query.update(q)
            self.assertEqual(q['scope'], [auth.SCOPES])
            self.assertEqual(q['resource'], [self.profile['resource']])
            def callback():
                u = q['redirect_uri'][0]+'?'+urllib.parse.urlencode(dict(state=q['state'][0], code='FAKE_TEST_ONLY', iss=base))
                urllib.request.urlopen(u).read()
            t = threading.Thread(target=callback); t.start(); threads.append(t)
            return True
        with patch('auth.Transport', return_value=OAuthTransport()), patch('auth.webbrowser.open', side_effect=browser):
            result = auth.oauth(self.profile, 'https://dw123.ai/public-client.json', port=0)
        for t in threads: t.join()
        self.assertIsNone(result['binding'])
        self.assertEqual(auth.credential(result), 'FAKE_TEST_ONLY')
        self.assertEqual(seen[-1][1]['grant_type'], 'authorization_code')
        self.assertNotIn('client_secret', seen[-1][1])

    def test_cli_installed_runtime_loopback_receive_and_replay(self):
        from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
        import threading
        ack = []
        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *args): pass
            def do_POST(self):
                self_payload = json.loads(self.rfile.read(int(self.headers['Content-Length'])))
                if self.path.endswith('/check'): data = {'count':1,'messages':[message()]}
                elif self.path.endswith('/recv'): data = {'messages':[message()]}
                elif self.path.endswith('/ack'):
                    ack.append(self_payload); data = self_payload
                else: data = {}
                self.send_response(200); self.end_headers(); self.wfile.write(json.dumps(data).encode())
        srv = ThreadingHTTPServer((LOOPBACK_V4, 0), Handler)
        thread = threading.Thread(target=srv.serve_forever, daemon=True); thread.start()
        try:
            p = self.profile
            p['test'] = True; p['origin'] = 'http://'+LOOPBACK_V4+':'+str(srv.server_port)
            p['resource'] = p['origin']+'/mcp'
            p['binding'].update(origin=p['origin'], resource=p['resource'])
            write_json(self.root/'profile.json', p)
            command = [sys.executable, str(self.root/'runtime/recv.py'), '--profile', str(self.root/'profile.json'), 'tick']
            for expected in ['summarized', 'empty']:
                r = subprocess.run(command, capture_output=True, text=True, timeout=15)
                self.assertEqual(r.returncode, 0, r.stdout+r.stderr)
                self.assertEqual(json.loads(r.stdout)['state'], expected)
                self.assertNotIn('test-only-fixture-value', r.stdout+r.stderr)
            self.assertEqual(len(ack), 2)
            j = runner.Journal(self.root)
            try: self.assertEqual(j.db.execute('SELECT count(*) FROM wakes').fetchone()[0], 1)
            finally: j.close()
        finally:
            srv.shutdown(); srv.server_close(); thread.join()

    def test_S01_unknown_version_no_config_write(self):
        self.exe.write_text('#!/bin/sh\necho 99.0.0\n')
        selected = install.detect(self.home, 'codex', str(self.exe))
        self.assertEqual(selected['state'], 'unsupported_profile')
        with self.assertRaises(Refused):
            install.install(self.home/'unknown', self.home, selected, 'https://dw123.ai', 'a', backend='file')
        self.assertFalse((self.home/'unknown').exists())

    def test_S01_multi_client_auto_requires_selection(self):
        with patch('install.shutil.which', return_value=str(self.exe)):
            self.assertEqual(install.detect(self.home, 'auto')['reason'], 'select_explicit_client')

    def test_S02_credential_permissions_symlink_origin_binding(self):
        token = Path(self.profile['credential_ref']['path'])
        token.chmod(0o644)
        with self.assertRaises(Refused):
            self.cycle(Fake([message()]))
        token.chmod(0o600)
        real = self.home/'other'; token.rename(real); token.symlink_to(real)
        with self.assertRaises(Refused):
            auth.credential(self.profile)
        with self.assertRaises(Refused):
            origin('http://remote.example')
        self.profile['binding']['origin'] = 'https://other.example'
        with self.assertRaises(Refused):
            runner.bound(self.profile, 'test-only-fixture-value')

    def test_S02_redirect_never_forwarded(self):
        from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
        import threading
        calls = []
        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *args): pass
            def do_POST(self):
                calls.append(self.path)
                self.send_response(302)
                self.send_header('Location', '/leak')
                self.end_headers()
        srv = ThreadingHTTPServer((LOOPBACK_V4, 0), Handler)
        thread = threading.Thread(target=srv.serve_forever, daemon=True); thread.start()
        try:
            t = Transport('http://'+LOOPBACK_V4+':'+str(srv.server_port), 'test-only', True)
            with self.assertRaises(Refused): t.request('/check', {})
            self.assertEqual(calls, ['/check'])
        finally:
            srv.shutdown(); srv.server_close(); thread.join()

    def test_S03_reinstall_unique_user_nodes_comments_preserved(self):
        config = self.home/'.codex/hooks.json'
        # 在安装前已有的自定义节点也保留；JSONC含trailing commas。
        install.uninstall({**self.profile, 'timer_enabled': False})
        config.write_text('{// 用户注释\n"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo user"}]},],}, "user":42,}\n')
        a = install.install(self.root, self.home, install.detect(self.home, 'codex', str(self.exe)), 'https://dw123.ai', 'agent-fixture', backend='file')
        b = install.install(self.root, self.home, install.detect(self.home, 'codex', str(self.exe)), 'https://dw123.ai', 'agent-fixture', backend='file')
        text = config.read_text()
        self.assertIn('// 用户注释', text)
        self.assertEqual(len(Document(text).root.value['hooks']['Stop']), 2)
        self.assertEqual(a['id'], b['id'])
        self.assertFalse(a['timer_enabled'])

    def test_S03_pending_trust_not_active(self):
        self.profile['trusted'] = False
        self.assertEqual(recv.state(self.profile), 'installed_pending_trust')

    def test_cli_upgrade_no_longer_reports_active(self):
        self.exe.write_text('#!/bin/sh\necho 99.0.0\n')
        self.assertEqual(recv.state(self.profile), 'unsupported_profile')

    def test_jsonc_uninstall_comma_inside_comment_preserved(self):
        text = '{"hooks":{"Stop":[{"user":1}/* note, punctuation */, {"owned":2}]}}'
        result = Document(text).remove(['hooks','Stop'], {'owned':2})
        self.assertEqual(Document(result).root.value['hooks']['Stop'], [{'user':1}])
        self.assertIn('/* note, punctuation */', result)

    def test_S04_empty_100_and_recv_empty_zero_model(self):
        for i in range(100):
            self.assertEqual(self.cycle(Fake(), now=10000+i)['model_calls'], 0)
        self.assertEqual(self.cycle(Fake(count=1))['model_calls'], 0)
        self.assertEqual(self.model_calls, [])

    def test_S05_save_ack_then_one_model_replay_new_generation(self):
        fake = Fake([message()])
        def model(p, rows, root):
            self.assertEqual(len(fake.acked), 1)
            j = runner.Journal(root)
            try: self.assertEqual(j.records()[0]['body'], message()['body'])
            finally: j.close()
            self.model_calls.append('run')
            return '摘要'
        self.assertEqual(self.cycle(fake, model=model)['state'], 'summarized')
        self.assertEqual(self.cycle(Fake([message(gen=2)]))['state'], 'empty')
        self.assertEqual(len(self.model_calls), 1)
        self.assertEqual(fake.acked[0]['generation'], 1)
        self.assertTrue((self.root/'last-summary.json').exists())

    def test_S05_shared_agent_lock(self):
        d = private_dir(self.home/'.local/share/dingwei-mcp-recv/agent-locks')
        key = digest((self.profile['origin']+'\n'+self.profile['agent_id']).encode())
        with lock(d/(key+'.lock')):
            with self.assertRaises(Refused): self.cycle(Fake([message()]))
        self.assertEqual(self.model_calls, [])

    def test_S06_disk_failure_no_ack_no_model(self):
        fake = Fake([message()])
        with patch.object(runner.Journal, 'save', side_effect=OSError('disk full')):
            with self.assertRaises(OSError): self.cycle(fake)
        self.assertEqual(fake.acked, [])
        self.assertEqual(self.model_calls, [])

    def test_S06_capacity_no_ack_and_stale_generation(self):
        fake = Fake([message()])
        with patch('runner.LIMIT_ITEMS', 0):
            self.assertEqual(self.cycle(fake)['error'], 'spool_capacity')
        self.assertEqual(fake.acked, [])
        j = runner.Journal(self.root)
        try:
            j.save(message(gen=2), 10000)
            with self.assertRaises(Refused): j.save(message(gen=1), 10000)
        finally: j.close()

    def test_ack_response_lost_no_model_then_same_tuple_retry(self):
        fake = Fake([message()])
        original = fake.request
        def request(path, payload):
            if path.endswith('/ack'):
                raise Refused('network_or_response')
            return original(path, payload)
        fake.request = request
        self.assertEqual(self.cycle(fake)['state'], 'pending')
        self.assertEqual(self.model_calls, [])
        retry = Fake()
        self.assertEqual(self.cycle(retry, now=10100)['state'], 'summarized')
        self.assertEqual(retry.acked[0], {'delivery_id':'d1','generation':1,'phase':'received'})

    def test_lease_expired_reclaim_new_generation_before_model(self):
        j = runner.Journal(self.root); j.save(message(gen=1), 10000); j.close()
        fake = Fake([message(gen=2)])
        request = fake.request
        def replacement(path, payload):
            if path.endswith('/ack') and payload['generation'] == 1:
                raise HTTPFailure(409)
            return request(path, payload)
        fake.request = replacement
        self.assertEqual(self.cycle(fake)['state'], 'summarized')
        self.assertEqual(fake.acked, [{'delivery_id':'d1','generation':2,'phase':'received'}])

    def test_oauth_endpoint_mismatch_no_browser_or_token_replace(self):
        before = auth.credential(self.profile)
        class Invalid:
            def request(self, *args, **kwargs):
                return dict(issuer=self_profile['origin'], code_challenge_methods_supported=['S256'], authorization_endpoint='https://dw123.ai:8443/oauth/authorize')
        self_profile = self.profile
        with patch('auth.Transport', return_value=Invalid()), patch('auth.webbrowser.open') as browser:
            with self.assertRaises(Refused): auth.oauth(self.profile, 'https://dw123.ai/public-client.json')
            browser.assert_not_called()
        self.assertEqual(auth.credential(self.profile), before)

    def test_S07_unknown_never_rerun(self):
        def failed(*args):
            self.model_calls.append('started')
            raise Refused('lost_result')
        self.assertEqual(self.cycle(Fake([message()]), model=failed)['state'], 'model_outcome_unknown')
        self.assertEqual(self.cycle(Fake([message()]))['state'], 'model_outcome_unknown')
        self.assertEqual(self.model_calls, ['started'])

    def test_S07_recovery_running_unknown(self):
        j = runner.Journal(self.root)
        j.save(message(), 10000); j.mark('d1', 'running'); j.close()
        self.assertEqual(self.cycle()['state'], 'model_outcome_unknown')
        self.assertEqual(self.model_calls, [])

    def test_S08_auth_stop_429_backoff_disabled_budget(self):
        self.assertEqual(self.cycle(Fake(fail=HTTPFailure(429, 120)))['state'], 'backoff')
        f = Fake([message()]); self.assertEqual(self.cycle(f, now=10001)['state'], 'backoff')
        self.assertFalse(f.calls)
        self.assertEqual(self.cycle(Fake(fail=HTTPFailure(401)), now=11000)['state'], 'reauthorization_required')
        self.assertEqual(self.cycle(Fake([message()]), now=12000)['state'], 'reauthorization_required')
        self.profile['timer_enabled'] = False
        self.assertEqual(self.cycle()['state'], 'disabled')
        self.assertEqual(self.model_calls, [])

    def test_S08_model_hourly_budget(self):
        for i in range(12):
            self.assertEqual(self.cycle(Fake([message(str(i))]), now=10000+i)['state'], 'summarized')
        self.assertEqual(self.cycle(Fake([message('last')]), now=10020)['state'], 'budget_deferred')
        self.assertEqual(len(self.model_calls), 12)

    def test_S09_cas_and_uninstall_preserve_user_edit_and_private_state(self):
        f = self.home/'cas'; atomic(f, b'a')
        with self.assertRaises(Refused): atomic(f, b'b', expected=digest(b'changed'))
        self.assertEqual(f.read_bytes(), b'a')
        self.profile['timer_enabled'] = False
        config = self.home/'.codex/hooks.json'
        doc = Document(config.read_text())
        config.write_text(doc.set(['userAdded'], 42))
        self.assertEqual(install.uninstall(self.profile)['server_revocation_pending'], True)
        self.assertEqual(Document(config.read_text()).root.value['userAdded'], 42)
        self.assertTrue((self.root/'token').exists())

    def test_S09_changed_owned_hook_refuse_uninstall(self):
        self.profile['timer_enabled'] = False
        config = self.home/'.codex/hooks.json'
        config.write_text(config.read_text().replace('recv.py', 'user-recv.py'))
        before = config.read_bytes()
        with self.assertRaises(Refused): install.uninstall(self.profile)
        self.assertEqual(config.read_bytes(), before)

    def test_S10_client_shapes_templates_explicit_support(self):
        import plistlib
        for c in ('codex', 'claude', 'gemini'):
            p = {**self.profile, 'client': c}
            for event in install.EVENTS[c]:
                n = install.hook_node(p, event)
                self.assertEqual(n['hooks'][0]['timeout'], 4000 if c == 'gemini' else 4)
        self.assertNotIn('2.0.0', install.VERSIONS['opencode'])
        p = plistlib.loads(next(iter(install.templates(self.profile, 'launchd').values())))
        self.assertEqual(p['StartInterval'], 60)
        self.assertFalse(p['RunAtLoad'])
        self.assertIn(b'OnUnitActiveSec=60', list(install.templates(self.profile, 'systemd').values())[1])
        self.assertIn(b'* * * * * ', next(iter(install.templates(self.profile, 'cron').values())))

    def test_worker_input_byte_budget_preserves_all_unicode_deliveries(self):
        rows = [{'id':'"'*255+str(i),'body':'😀'*1000} for i in range(8)]
        text = runner.prompt_for(rows)
        self.assertLessEqual(len(text.encode()), 32000)
        data = json.loads(text.split('\n',1)[1])
        self.assertEqual(len(data), 8)
        self.assertTrue(all(row['excerpt'] for row in data))

    def test_optional_claude_worker_no_tools_flags_no_session(self):
        result = subprocess.CompletedProcess([], 0, stdout='2.1.215 (Claude Code)', stderr='')
        with patch('summary_claude.subprocess.run', return_value=result):
            cmd = summary_claude.command('/fixture/claude')
        self.assertEqual(cmd[cmd.index('--tools')+1], '')
        self.assertIn('--strict-mcp-config', cmd)
        self.assertIn('--no-session-persistence', cmd)
        self.assertNotIn('--resume', cmd)
        self.assertEqual(json.loads(cmd[cmd.index('--mcp-config')+1]), {'mcpServers':{}})

    def test_worker_subprocess_private_output_no_delivery_in_argv(self):
        self.assertEqual(self.cycle(Fake([message()]), model=runner.launch)['state'], 'summarized')
        self.assertEqual(os.stat(self.root/'last-summary.json').st_mode & 0o777, 0o600)
        self.assertNotIn('test-only-fixture-value', (self.root/'profile.json').read_text())

    def test_hook_stop_reentry_empty_and_duplicate(self):
        class Input:
            buffer = io.BytesIO(b'{"hook_event_name":"Stop","stop_hook_active":true}')
        with patch('recv.sys.stdin', Input()), contextlib.redirect_stdout(io.StringIO()) as out:
            recv.hook(self.profile)
        self.assertEqual(out.getvalue(), '')
        for i in range(2):
            Input.buffer = io.BytesIO(b'{"hook_event_name":"UserPromptSubmit"}')
            with patch('recv.sys.stdin', Input()), patch('recv.Transport', return_value=Fake([message()])), contextlib.redirect_stdout(io.StringIO()) as out:
                recv.hook(self.profile)
            if i == 0:
                j = json.loads(out.getvalue())
                self.assertEqual(j['hookSpecificOutput']['hookEventName'], 'UserPromptSubmit')
                self.assertNotIn(message()['body'], out.getvalue())
            else: self.assertEqual(out.getvalue(), '')


if __name__ == '__main__':
    unittest.main(verbosity=2)
