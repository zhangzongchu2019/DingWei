#!/usr/bin/env python3
"""dingwei-mcp-recv 用户级入口；不接触 sessionHelper 或客户端私有账户库。"""
import argparse
import json
import os
from pathlib import Path
import signal
import sys
import time
if os.name != 'posix':
    print(json.dumps({'state':'unsupported_profile','reason':'unsupported_os'}))
    sys.exit(1)

from auth import credential, oauth
from install import detect, install, templates, uninstall
from jsonc import Document
from runner import Journal, bound, cycle
from secure import Refused, Transport, digest, load_json, lock, private_dir, read_bytes, write_json


def emit(value):
    print(json.dumps(value, ensure_ascii=False))


def root_default():
    if sys.platform == 'darwin':
        return str(Path.home()/'Library/Application Support/dingwei-mcp-recv/default')
    return str(Path.home()/'.local/share/dingwei-mcp-recv/default')


def get_profile(args):
    p = Path(args.profile) if args.profile else Path(args.root)/'profile.json'
    profile = load_json(p)
    if not profile or str(p.absolute().parent) != profile.get('root') or profile.get('schema') != 1:
        raise Refused('profile_missing_or_moved')
    return p, profile


def state(profile):
    if profile.get('uninstalled'):
        return 'uninstalled'
    try:
        token = credential(profile)
        bound(profile, token)
    except (Refused, OSError):
        return 'installed_pending_auth'
    selected = detect(profile['home'], profile['client'], profile['executable'])
    if selected.get('state') != 'planned' or selected.get('version') != profile['version']:
        return 'unsupported_profile'
    if not profile.get('trusted'):
        return 'installed_pending_trust'
    return 'installed_active'


def hook(profile):
    if os.environ.get('DW_RECV_WORKER') == '1' or profile.get('uninstalled'):
        return
    try:
        # 总预算3.5秒，包括输入读取、锁与HTTP；失败零输出放行用户回合。
        def timed_out(*_):
            raise Refused('hook_timeout')
        old = signal.signal(signal.SIGALRM, timed_out)
        signal.setitimer(signal.ITIMER_REAL, 3.5)
        raw = sys.stdin.buffer.read(16385)
        if len(raw) > 16384:
            return
        event = json.loads(raw or b'{}')
        if event.get('stop_hook_active'):
            return
        if state(profile) != 'installed_active':
            return
        token = credential(profile)
        data = Transport(profile['origin'], token, profile.get('test', False)).request('/api/external/check', {})
        count = data.get('count')
        if not isinstance(count, int) or count <= 0:
            return
        root = Path(profile['root'])
        with lock(root/'hook.lock'):
            # 仅数量/固定说明，不把攻击者可控的元数据/正文放到事件协议。
            ids = sorted(str(m.get('delivery_id', '')) for m in data.get('messages', []) if isinstance(m, dict))
            fingerprint = digest(json.dumps([count, ids]).encode())
            old_seen = load_json(root/'hook-seen.json', {})
            if old_seen.get('fingerprint') == fingerprint and time.time() - old_seen.get('at', 0) < 3600:
                return
            message = f'[DingWei] 有 {count} 条待收消息；请用 wait_for_messages 领取，处理后显式 ack。'
            name = event.get('hook_event_name', '')
            client = profile['client']
            if client == 'opencode':
                output = message
            elif name in ('Stop', 'AfterAgent'):
                output = json.dumps({'decision': 'block' if client != 'gemini' else 'deny', 'reason': message}, ensure_ascii=False)
            elif name in ('SessionStart', 'UserPromptSubmit', 'BeforeAgent'):
                output = json.dumps({'hookSpecificOutput': {'hookEventName': name, 'additionalContext': message}}, ensure_ascii=False)
            else:
                return
            write_json(root/'hook-seen.json', {'fingerprint': fingerprint, 'at': time.time()})
            print(output)
    except (Refused, OSError, ValueError, KeyError, TypeError):
        return
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
        signal.signal(signal.SIGALRM, old)


def main():
    a = argparse.ArgumentParser(description=__doc__)
    a.add_argument('--root', default=root_default())
    a.add_argument('--profile')
    sub = a.add_subparsers(dest='action', required=True)
    for cmd in ('plan', 'install'):
        p = sub.add_parser(cmd)
        p.add_argument('--client', choices=['auto', 'codex', 'claude', 'gemini', 'opencode'], default='auto')
        p.add_argument('--home', default=str(Path.home()))
        p.add_argument('--executable')
        if cmd == 'install':
            p.add_argument('--origin', required=True)
            p.add_argument('--agent-id', required=True)
            p.add_argument('--test-loopback', action='store_true')
            p.add_argument('--credential-backend', choices=['file', 'keychain', 'secret-service'])
    p = sub.add_parser('auth')
    p.add_argument('--client-id', required=True)
    p.add_argument('--callback-port', type=int, default=49199)
    p = sub.add_parser('bind')
    p.add_argument('--confirm-agent-binding', action='store_true')
    p = sub.add_parser('trust')
    p.add_argument('--confirm-hook-observed', action='store_true')
    p = sub.add_parser('enable-timer')
    p.add_argument('--confirm-model-budget', action='store_true')
    p.add_argument('--confirm-single-host', action='store_true')
    p.add_argument('--worker', required=True, help='本人核查的无工具摘要可执行文件；stdin输入/stdout输出')
    p.add_argument('--confirm-worker-no-tools', action='store_true')
    p.add_argument('--scheduler', choices=['cron', 'systemd', 'launchd'], required=True)
    sub.add_parser('disable-timer')
    sub.add_parser('hook')
    sub.add_parser('tick')
    sub.add_parser('doctor')
    p = sub.add_parser('status')
    p.add_argument('--show-summary', action='store_true')
    sub.add_parser('uninstall')
    args = a.parse_args()
    os.umask(0o077)
    if args.action == 'plan':
        emit(detect(args.home, args.client, args.executable))
        return
    if args.action == 'install':
        selected = detect(args.home, args.client, args.executable)
        p = install(args.root, args.home, selected, args.origin, args.agent_id, args.test_loopback, args.credential_backend)
        emit({'state': state(p), 'profile': str(Path(p['root'])/'profile.json')})
        return
    pp, profile = get_profile(args)
    root = Path(profile['root'])
    if args.action == 'hook':
        hook(profile)
        return
    if args.action == 'tick':
        emit(cycle(profile, root))
        return
    if args.action in ('doctor', 'status'):
        result = {'state': state(profile), 'client': profile['client'], 'version': profile['version'],
                  'config': profile['config'], 'timer_enabled': profile['timer_enabled'],
                  'desktop_wake': 'unverified_requires_first_host_test', 'scheduler_templates': profile.get('scheduler')}
        if (root/'journal.sqlite').exists():
            j = Journal(root)
            try:
                result['phases'] = dict(j.db.execute('SELECT phase,count(*) FROM messages GROUP BY phase').fetchall())
                result['network'] = j.get_info('network', {})
            finally:
                j.close()
        if args.action == 'status' and args.show_summary:
            result['private_summary'] = load_json(root/'last-summary.json')
        emit(result)
        return
    with lock(root/'settings.lock'):
        if args.action == 'auth':
            profile = oauth(profile, args.client_id, args.callback_port)
        elif args.action == 'bind':
            token = credential(profile)
            if args.confirm_agent_binding:
                # 旧Hub无self：本人需先Console核对精确Agent、origin与resource。
                method = 'owner_manual_confirmed'
            else:
                identity = Transport(profile['origin'], token, profile.get('test', False)).request('/api/external/self', {})
                if identity.get('agent_id') != profile['agent_id'] or identity.get('resource') != profile['resource']:
                    raise Refused('identity_mismatch')
                method = 'server_self'
            profile['binding'] = dict(agent_id=profile['agent_id'], token_hash=digest(token.encode()),
                                      origin=profile['origin'], resource=profile['resource'], method=method)
        elif args.action == 'trust':
            if not args.confirm_hook_observed:
                raise Refused('client_hook_trust_and_observed_event_required')
            profile['trusted'] = True
        elif args.action == 'enable-timer':
            if state(profile) != 'installed_active' or not all([args.confirm_model_budget, args.confirm_single_host, args.confirm_worker_no_tools]):
                raise Refused('timer_requires_explicit_consent')
            worker = str(Path(args.worker).absolute())
            if not os.access(worker, os.X_OK):
                raise Refused('worker_not_executable')
            profile['worker'] = {'path': worker, 'hash': digest(read_bytes(worker, private=False, limit=16*1024*1024)),
                                 'no_tools_confirmed': True}
            folder = private_dir(root/'scheduler')
            owned = {}
            for name, data in templates(profile, args.scheduler).items():
                from secure import atomic
                dest = folder/name
                if dest.exists() and digest(read_bytes(dest)) != profile.get('scheduler_files', {}).get(name):
                    raise Refused('scheduler_file_changed')
                atomic(dest, data)
                owned[name] = digest(data)
            profile.update(timer_enabled=True, scheduler=args.scheduler, scheduler_files=owned)
        elif args.action == 'disable-timer':
            lockdir = private_dir(Path(profile['home'])/'.local/share/dingwei-mcp-recv/agent-locks')
            key = digest((profile['origin']+'\n'+profile['agent_id']).encode())
            with lock(lockdir/(key+'.lock')):
                profile['timer_enabled'] = False
                write_json(pp, profile)
        elif args.action == 'uninstall':
            emit(uninstall(profile))
            return
        write_json(pp, profile)
    emit({'state': state(profile), 'timer_enabled': profile['timer_enabled'],
          'scheduler_activation': 'user_install_owned_template_required' if profile['timer_enabled'] else 'disabled'})


if __name__ == '__main__':
    try:
        main()
    except (Refused, OSError, ValueError, KeyError, TypeError) as e:
        # 不打印可能带secret/消息正文的底层异常。
        if 'hook' not in sys.argv:
            emit({'state': 'refused', 'error': str(e) if isinstance(e, Refused) else 'local_operation_failed'})
        sys.exit(0 if 'hook' in sys.argv else 1)
