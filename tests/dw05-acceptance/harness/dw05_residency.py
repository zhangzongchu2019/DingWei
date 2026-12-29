#!/usr/bin/env python3
"""DW05 常驻/token 高危件：Windows DPAPI+ACL 拒启矩阵与 bridge 本地 IPC。

两件都是「读数判定件」：stage 1/跨机复验把真实命令输出喂进来，本件给出
判定与变异读数；现在用夹具自校准。"""
import argparse
import json
import re
import sys

# ---- Windows token（ID-002-S02/S03） ----

def windows_startup_verdict(dpapi_ok, acl_ok):
    """DPAPI 加密与目录 ACL 收紧两件都成功才准启动；任一失败即拒启，
    不得退化成纯文件档。返回 (start_allowed, reason)。"""
    if dpapi_ok and acl_ok:
        return True, 'dpapi_acl_ok'
    if not dpapi_ok and not acl_ok:
        return False, 'dpapi_and_acl_failed'
    if not dpapi_ok:
        return False, 'dpapi_failed'
    return False, 'acl_failed'


def windows_combinations():
    """S03 四种组合全覆盖：每件一个变异读数。"""
    return [
        ('both_ok', True, True, True, 'dpapi_acl_ok'),
        ('dpapi_fail', False, True, False, 'dpapi_failed'),
        ('acl_fail', True, False, False, 'acl_failed'),
        ('both_fail', False, False, False, 'dpapi_and_acl_failed'),
    ]


def check_windows_matrix():
    findings = []
    for name, dpapi, acl, want_ok, want_reason in windows_combinations():
        ok, reason = windows_startup_verdict(dpapi, acl)
        if (ok, reason) != (want_ok, want_reason):
            findings.append({'case': name, 'got': [ok, reason],
                             'want': [want_ok, want_reason]})
    # 变异读数：退化成纯文件档（任一件失败仍启动）必须被矩阵抓住。
    ok, _reason = windows_startup_verdict(False, True)
    if ok:
        findings.append({'case': 'mutant_degrade_to_file', 'got': [ok],
                         'want': [False]})
    return findings


# ---- bridge 本地 IPC（IN-001-S10 / AD-001-S06） ----

TCP_LISTEN_RE = re.compile(r'^\s*(?:tcp|tcp6)\b.*\bLISTEN\b',
                           re.IGNORECASE)


def parse_listeners(ss_output):
    """从 `ss -ltnp`（或 netstat 近似）输出里抽出 LISTEN 套接字行。"""
    listeners = []
    for line in ss_output.splitlines():
        if TCP_LISTEN_RE.match(line):
            listeners.append(line.strip())
    return listeners


def check_bridge_ipc(ss_output, ipc_path, path_mode, dir_mode,
                     platform='posix'):
    """bridge 不得有任何 TCP LISTEN（含回环）；本地 IPC 仅当前用户可访问。

    POSIX：socket 0600 且目录 0700；Windows：命名管道 ACL 仅当前用户
    （stage 1 用 `Get-Acl` 读数喂入 path_mode='windows-acl-ok'）。
    返回 findings 列表（空即 PASS）。
    """
    findings = []
    for line in parse_listeners(ss_output):
        findings.append(f'存在 TCP 监听（含回环即违规）：{line}')
    if platform == 'posix':
        if path_mode != '0600':
            findings.append(f'IPC socket 权限 {path_mode} != 0600')
        if dir_mode != '0700':
            findings.append(f'IPC 目录权限 {dir_mode} != 0700')
    else:
        if path_mode not in ('windows-acl-ok',):
            findings.append(f'Windows 命名管道 ACL 未收紧到仅当前用户：{path_mode}')
    return findings


def ipc_fixture_cases():
    """夹具：干净读数、回环监听、权限错位各一（ss -ltn 真实格式）。"""
    bridge_free_ss = (
        'Netid State  Recv-Q Send-Q Local Address:Port  Peer Address:Port\n')
    loopback_ss = bridge_free_ss + (
        'tcp   LISTEN 0      128    127.0.0.1:18080       0.0.0.0:*\n')
    return [
        ('clean', bridge_free_ss, '0600', '0700', 'posix', []),
        ('loopback_listen', loopback_ss, '0600', '0700', 'posix',
         ['存在 TCP 监听']),
        ('bad_socket_mode', bridge_free_ss, '0666', '0700', 'posix',
         ['IPC socket 权限']),
        ('bad_dir_mode', bridge_free_ss, '0600', '0755', 'posix',
         ['IPC 目录权限']),
        ('windows_ok', bridge_free_ss, 'windows-acl-ok', '', 'windows', []),
        ('windows_acl_loose', bridge_free_ss, 'everyone', '', 'windows',
         ['ACL 未收紧']),
    ]


def check_ipc_fixtures():
    findings = []
    for name, ss, mode, dmode, platform, want_fragments in ipc_fixture_cases():
        got = check_bridge_ipc(ss, '/tmp/bridge.sock', mode, dmode, platform)
        for frag in want_fragments:
            if not any(frag in g for g in got):
                findings.append({'case': name, 'missed': frag, 'got': got})
        if not want_fragments and got:
            findings.append({'case': name, 'unexpected': got})
    return findings


def check_revocation(events):
    """events: [{tier: single|device|principal, target, cancelled: [token],
              kept: [token], independent_tokens: [token],
              derived_successor_cancelled: bool,
              device_binding_revoked: bool, auth_generation_bumped: bool,
              tier_recorded: bool, affected_count_recorded: bool}]
    规则：单枚撤被点名 token 与其未送达派生后继，同设备其他独立签发 token
    与设备绑定保持可用；设备档撤该设备绑定及其全部 token，不碰同主体其他
    设备；主体档递增 auth_generation 并撤全部设备的全部 token。每次撤销
    记录档位与影响条数。independent_tokens 是「按档位规则必须保持可用」的
    清单，任一出现在 cancelled 或不出现在 kept 即越界。"""
    findings = []
    for e in events:
        tier = e.get('tier')
        label = e.get('target', '?')
        if tier not in ('single', 'device', 'principal'):
            findings.append(f'{label}: 档位缺失或非法（S19）')
            continue
        if not e.get('tier_recorded') or not e.get('affected_count_recorded'):
            findings.append(f'{label}: 未记录档位或影响条数（S19）')
        cancelled = set(e.get('cancelled') or [])
        kept = set(e.get('kept') or [])
        if cancelled & kept:
            findings.append(f'{label}: 同一 token 既被撤又可用')
        for tok in e.get('independent_tokens') or []:
            if tok in cancelled:
                findings.append(f'{label}: 越界——{tok} 被本次撤销连带撤掉（S20）')
            if tok not in kept:
                findings.append(f'{label}: 越界——{tok} 未保持可用（S20/S21）')
        if tier == 'single':
            if e.get('device_binding_revoked'):
                findings.append(f'{label}: 单枚撤销越界撤了设备绑定（S20）')
            if not e.get('derived_successor_cancelled'):
                findings.append(f'{label}: 未送达派生后继未随本次续期取消（S11）')
        if tier == 'device' and not e.get('device_binding_revoked'):
            findings.append(f'{label}: 设备档未撤设备绑定（S21）')
        if tier == 'principal' and not e.get('auth_generation_bumped'):
            findings.append(f'{label}: 主体档未递增 auth_generation（S19）')
    return findings


def revocation_fixture_cases():
    """判什么见断言。"""
    base = {'tier_recorded': True, 'affected_count_recorded': True}
    return [
        ('single_ok', [dict(base, tier='single', target='tok-a',
                            cancelled=['tok-a', 'succ-a'], kept=['tok-b'],
                            independent_tokens=['tok-b'],
                            derived_successor_cancelled=True,
                            device_binding_revoked=False,
                            auth_generation_bumped=False)], []),
        ('device_ok', [dict(base, tier='device', target='dev-1',
                            cancelled=['tok-a', 'tok-a2'],
                            kept=['dev-2-tok'],
                            independent_tokens=['dev-2-tok'],
                            derived_successor_cancelled=False,
                            device_binding_revoked=True,
                            auth_generation_bumped=False)], []),
        ('principal_ok', [dict(base, tier='principal', target='ou_x',
                               cancelled=['dev1-tok', 'dev2-tok'], kept=[],
                               independent_tokens=[],
                               derived_successor_cancelled=False,
                               device_binding_revoked=True,
                               auth_generation_bumped=True)], []),
        ('single_overreach', [dict(base, tier='single', target='tok-a',
                                   cancelled=['tok-a', 'succ-a', 'tok-b'],
                                   kept=[],
                                   independent_tokens=['tok-b'],
                                   derived_successor_cancelled=True,
                                   device_binding_revoked=False,
                                   auth_generation_bumped=False)],
         ['越界']),
        # 变异二：单枚撤销撤了设备绑定 → 红。
        ('single_binding', [dict(base, tier='single', target='tok-a',
                                 cancelled=['tok-a'], kept=['tok-b'],
                                 independent_tokens=['tok-b'],
                                 derived_successor_cancelled=True,
                                 device_binding_revoked=True,
                                 auth_generation_bumped=False)],
         ['越界']),
        # 变异三：设备档未撤本设备绑定 → 红（S21）。
        ('device_no_binding', [dict(base, tier='device', target='dev-1',
                                    cancelled=['tok-a'],
                                    kept=['dev-2-tok'],
                                    independent_tokens=['dev-2-tok'],
                                    derived_successor_cancelled=False,
                                    device_binding_revoked=False,
                                    auth_generation_bumped=False)],
         ['S21']),
    ]


def check_revocation_fixtures():
    findings = []
    for name, events, want_fragments in revocation_fixture_cases():
        got = check_revocation(events)
        for frag in want_fragments:
            if not any(frag in g for g in got):
                findings.append({'case': name, 'missed': frag, 'got': got})
        if not want_fragments and got:
            findings.append({'case': name, 'unexpected': got})
    return findings


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    sub = parser.add_subparsers(dest='cmd', required=True)
    sub.add_parser('check', help='Windows 四组合 + IPC 夹具自校准')
    p_ipc = sub.add_parser('ipc', help='判定真实读数：ss 输出 + IPC 权限')
    p_ipc.add_argument('--ss-file', required=True)
    p_ipc.add_argument('--platform', choices=('posix', 'windows'),
                       default='posix')
    p_ipc.add_argument('--socket-mode', default='0600')
    p_ipc.add_argument('--dir-mode', default='0700')
    args = parser.parse_args(argv)
    if args.cmd == 'check':
        findings = (check_windows_matrix() + check_ipc_fixtures() +
                    check_revocation_fixtures())
        report = {'verdict': 'PASS' if not findings else 'FAIL',
                  'findings': findings}
        print(json.dumps(report, indent=2, sort_keys=True))
        return 0 if not findings else 1
    with open(args.ss_file, encoding='utf-8') as fh:
        ss_output = fh.read()
    findings = check_bridge_ipc(ss_output, 'bridge.sock', args.socket_mode,
                                args.dir_mode, args.platform)
    for f in findings:
        print(f)
    print(f'IPC_FINDINGS={len(findings)}')
    return 1 if findings else 0


if __name__ == '__main__':
    sys.exit(main())
