"""检测、结构化配置合并、owned 卸载与用户级调度模板。"""
import json
import os
from pathlib import Path
import platform
import re
import shlex
import shutil
import subprocess
import sys
import uuid
from jsonc import Document
from secure import Refused, atomic, current, digest, load_json, lock, origin, private_dir, read_bytes, safe_path, write_json

# 精确核查表；更新版本必须重新核schema，不做 >= 或前缀匹配。
VERSIONS = {'codex': ['0.172.0'], 'claude': ['2.1.215', '2.1.331'],
            'gemini': ['0.70.0', '0.71.0'], 'opencode': ['1.19.6']}
EVENTS = {'codex': ['SessionStart', 'UserPromptSubmit', 'Stop'],
          'claude': ['SessionStart', 'UserPromptSubmit', 'Stop'],
          'gemini': ['SessionStart', 'BeforeAgent', 'AfterAgent']}
RUNTIME = ['recv.py', 'secure.py', 'jsonc.py', 'auth.py', 'install.py', 'runner.py']


def paths(home, client):
    h = safe_path(home)
    if client == 'codex':
        # 显式 HOME 不继承当前席位 CODEX_HOME。
        return h / '.codex/hooks.json'
    if client == 'claude':
        return h / '.claude/settings.json'
    if client == 'gemini':
        return h / '.gemini/settings.json'
    return h / '.config/opencode/plugins/dingwei-recv.js'


def detect(home, client, executable=None):
    if os.name != 'posix' or platform.system() not in ('Linux', 'Darwin'):
        return {'state': 'unsupported_profile', 'reason': 'unsupported_os'}
    candidates = [client] if client != 'auto' else list(VERSIONS)
    found = []
    for c in candidates:
        exe = executable if client != 'auto' and executable else shutil.which(c)
        if not exe:
            continue
        exe = str(safe_path(Path(exe).resolve()))
        try:
            r = subprocess.run([exe, '--version'], capture_output=True, timeout=5, text=True)
        except (OSError, subprocess.TimeoutExpired):
            continue
        matches = re.findall(r'\b\d+\.\d+\.\d+\b', r.stdout[:512])
        version = matches[0] if r.returncode == 0 and len(matches) == 1 else None
        found.append({'client': c, 'executable': exe, 'version': version,
                      'config': str(paths(home, c))})
    if len(found) != 1:
        return {'state': 'unsupported_profile', 'reason': 'select_explicit_client', 'candidates': found}
    p = found[0]
    p['state'] = 'planned' if p['version'] in VERSIONS[p['client']] else 'unsupported_profile'
    p['reason'] = 'trust_and_runtime_unverified' if p['state'] == 'planned' else 'unknown_version'
    # 受管配置不由用户安装器覆盖；实际组织策略还要本人在客户端核对。
    policy_paths = [Path('/etc/claude-code/managed-settings.json'), Path('/etc/gemini-cli/settings.json')]
    if any(x.exists() for x in policy_paths):
        p.update(state='unsupported_profile', reason='managed_policy_requires_owner')
    return p


def hook_node(profile, event):
    command = shlex.join([sys.executable, str(Path(profile['root']) / 'runtime/recv.py'),
                          '--profile', str(Path(profile['root']) / 'profile.json'), 'hook'])
    hook = {'type': 'command', 'command': command, 'timeout': 4000 if profile['client'] == 'gemini' else 4}
    if profile['client'] == 'gemini':
        hook['name'] = 'dingwei-recv-' + profile['id'] + '-' + event.lower()
    return {'hooks': [hook]}


def plugin(profile):
    args = [str(Path(profile['root']) / 'runtime/recv.py'), '--profile', str(Path(profile['root']) / 'profile.json'), 'hook']
    return ('// DingWei receive: OpenCode V1 1.19.6 only; no timer in plugin.\n'
        'import { execFile } from "node:child_process";\n'
        'export default async () => ({ "chat.message": async (_input, output) => {\n'
        'const text = await new Promise(resolve => execFile(' + json.dumps(sys.executable) + ', ' + json.dumps(args) +
        ', {timeout: 4000, maxBuffer: 8192}, (error, stdout) => resolve(error ? "" : stdout.trim())));\n'
        'if (text) output.parts.push({type:"text",text});\n}});\n').encode()


def install(root, home, selected, server, agent_id, test=False, backend=None):
    if selected['state'] != 'planned':
        raise Refused('unsupported_profile')
    root, home = private_dir(root), safe_path(home)
    if not agent_id or len(agent_id) > 256 or any(ord(c) < 32 for c in agent_id):
        raise Refused('agent_id')
    server = origin(server, test)
    config_locks = private_dir(home/'.local/share/dingwei-mcp-recv/config-locks')
    config_key = digest(str(Path(selected['config']).absolute()).encode())
    with lock(root / 'install.lock'), lock(config_locks/(config_key+'.lock')):
        pp = root / 'profile.json'
        existing = load_json(pp)
        if existing:
            for k, v in [('origin', server), ('agent_id', agent_id), ('client', selected['client']), ('home', str(home)), ('version', selected['version']), ('executable', selected['executable'])]:
                if existing.get(k) != v:
                    raise Refused('profile_binding_change')
            profile = existing
        else:
            backend = backend or ('keychain' if sys.platform == 'darwin' else 'secret-service')
            if backend not in ('file', 'keychain', 'secret-service'):
                raise Refused('credential_backend_unsupported')
            profile = dict(selected, id=str(uuid.uuid4()), origin=server, resource=server+'/mcp',
                           root=str(root), home=str(home), agent_id=agent_id, test=test, schema=1,
                           binding=None, timer_enabled=False, trusted=False, state='installed_pending_auth',
                           credential_ref={'kind': backend, 'path': str(root/'token')}, owned=[], runtime={})
        if profile.get('uninstalled'):
            profile['uninstalled'] = False
        runtime = private_dir(root / 'runtime')
        for name in RUNTIME:
            data = Path(__file__).with_name(name).read_bytes()
            dest = runtime / name
            if dest.exists() and digest(current(dest)) not in (digest(data), profile['runtime'].get(name)):
                raise Refused('runtime_modified')
            atomic(dest, data)
            profile['runtime'][name] = digest(data)
        config = safe_path(selected['config'])
        if home not in config.parents:
            raise Refused('configuration_outside_profile')
        # manifest/journal先落盘：中断后重装可对照节点幂等恢复。
        write_json(pp, profile)
        intent = root / 'config-transaction.json'
        if config.suffix == '.js':
            data = plugin(profile)
            owned = [{'path': str(config), 'file_hash': digest(data)}]
            before = current(config)
            if before and digest(before) != digest(data):
                raise Refused('owned_file_conflict')
            write_json(intent, {'path': str(config), 'before_hash': digest(before), 'after_hash': digest(data), 'owned': owned})
            atomic(config, data, expected=digest(before))
        else:
            before = current(config)
            text = before.decode() if before else '{}\n'
            doc = Document(text)
            nodes = []
            for event in EVENTS[profile['client']]:
                value = hook_node(profile, event)
                doc = Document(text)
                event_nodes = doc.root.value.get('hooks', {}).get(event, [])
                if not isinstance(event_nodes, list):
                    raise Refused('configuration_shape')
                if value not in event_nodes:
                    # 同profile定义被用户改过时不旁路追加第二项。
                    prefix = str(root / 'runtime/recv.py')
                    if any(prefix in json.dumps(n) for n in event_nodes):
                        raise Refused('owned_node_changed')
                    text = doc.append(['hooks', event], value)
                nodes.append({'path': str(config), 'keys': ['hooks', event], 'value': value})
            Document(text)
            owned = nodes
            write_json(intent, {'path': str(config), 'before_hash': digest(before), 'after_hash': digest(text.encode()), 'owned': owned})
            atomic(config, text.encode(), expected=digest(before))
        profile['owned'] = owned
        write_json(pp, profile)
        intent.unlink(missing_ok=True)
        return profile


def uninstall(profile):
    root = Path(profile['root'])
    config_locks = private_dir(Path(profile['home'])/'.local/share/dingwei-mcp-recv/config-locks')
    config_key = digest(str(Path(profile['config']).absolute()).encode())
    with lock(root / 'install.lock'), lock(config_locks/(config_key+'.lock')):
        if profile.get('timer_enabled'):
            raise Refused('disable_timer_first')
        if (root / 'config-transaction.json').exists():
            raise Refused('finish_interrupted_install_first')
        # 全部节点先验证再改，防止半卸载吞掉用户编辑。
        updates = {}
        for owned in profile['owned']:
            p = Path(owned['path'])
            b = current(p)
            if 'file_hash' in owned:
                if digest(b) != owned['file_hash']:
                    raise Refused('owned_file_changed')
                updates[p] = (b, None)
            else:
                original, text = updates.get(p, (b, b.decode()))
                text = Document(text).remove(owned['keys'], owned['value'])
                Document(text)
                updates[p] = (original, text)
        for p, (before, text) in updates.items():
            if digest(current(p)) != digest(before):
                raise Refused('configuration_conflict')
            if text is None:
                p.unlink()
            else:
                atomic(p, text.encode(), expected=digest(before))
        profile.update(owned=[], uninstalled=True, trusted=False, state='server_revocation_pending')
        write_json(root / 'profile.json', profile)
        # 未完成/unknown journal、摘要、受控凭据均保留，不删除共享账户或声称Hub已吊销。
        return {'state': 'uninstalled', 'server_revocation_pending': True, 'private_state_retained': True}


def templates(profile, kind):
    root = Path(profile['root'])
    cmd = [sys.executable, str(root/'runtime/recv.py'), '--profile', str(root/'profile.json'), 'tick']
    label = 'dingwei-recv-' + profile['id']
    if kind == 'cron':
        # 仅模板，由本人审阅后 crontab 导入；无 shell 参数来自消息。
        line = shlex.join(cmd)
        if any(c in line for c in '\n\r%'):
            raise Refused('cron_path')
        return {label+'.cron': ('* * * * * ' + line + ' >/dev/null 2>&1\n').encode()}
    if kind == 'systemd':
        # systemd ExecStart 不使用 shell；引号/百分号按其自己的语法处理。
        def quote(s):
            return '"' + s.replace('\\', '\\\\').replace('"', '\\"').replace('%', '%%') + '"'
        unit = '[Unit]\nDescription=DingWei inbox check\n[Service]\nType=oneshot\nUMask=0077\nExecStart=' + ' '.join(map(quote, cmd)) + '\n'
        timer = '[Unit]\nDescription=DingWei inbox timer\n[Timer]\nOnBootSec=60\nOnUnitActiveSec=60\nRandomizedDelaySec=5\nPersistent=false\nUnit='+label+'.service\n[Install]\nWantedBy=timers.target\n'
        return {label+'.service': unit.encode(), label+'.timer': timer.encode()}
    if kind == 'launchd':
        import plistlib
        return {label+'.plist': plistlib.dumps({'Label': label, 'ProgramArguments': cmd,
             'StartInterval': 60, 'RunAtLoad': False, 'ProcessType': 'Background', 'Umask': 0o077})}
    raise Refused('scheduler_unsupported')
