#!/usr/bin/env python3
"""矩阵 ＝ 三处（bridge/agent/hub）× 两种杀法（进程 SIGKILL／容器 kill）×
五个投递时刻（M0–M4），共 30 格（锚 DL-003-S09）；外加网络故障面：netem
延迟、netem 丢包、iptables 单向分区，各一轮嵌进「传输中(M2)」时刻
（锚 DL-003-S12）。跨区唯一授予（DL-003-S13–S16）为平行小节，不占杀法格。

投递时刻定义（以一条消息 m 的流水线为准）：
  M0 受理前        m 尚未到达 Hub；注入后发送 m。
  M1 受理后未发出  Hub 已记 accepted，尚未往对端 bridge 发。
  M2 传输中        m 正在 Hub→bridge 的出站长连接上（此刻叠加网络故障面）。
  M3 对端已落盘未回 ACK  bridge 持久队列已写、凭据已登记、ACK 未回到 Hub。
  M4 ACK 已回      Hub 已记 given；注入后核对账本不再变化。

每格固定流程：预置 sender 账本 K=20 条已知消息 → 在时刻注入 → 等目标
readiness（最长 120s，判「拉起成功」另记账）→ quiesce（30s 无状态变化
或最长 120s）→ 取两端账本（含交付凭据 receipts）→ dw05_reconcile.py
对账，九判据全绿才算过（锚 DL-003-S01/S02：恢复即「结果未知先对账」）。

判据侧对齐：对账结果三按**全体设备**取齐事实、按**优先级**选出恰好一支
（三之一 原队列幂等交接／三之二 S11 失效后补队列／三之三 S24 续做未确认的
待投意图／三之四 S25 无事可做）。--selftest 里对应补了：S24 正例与三条变异
（动作错配、误补队列、可达判未知）、S25 的两条「省了取值却留着动作」变异，
以及 🔴 **S11 与 S24 优先级互斥的正反对照**——同一条消息同时满足两支时，
报成 S11 必须全绿、报成 S24 必须红在优先级那一句上。"""
import argparse
import json
import subprocess
import sys
import tempfile
from pathlib import Path

ACTORS = ('bridge', 'agent', 'hub')
KILL_MODES = ('process-sigkill', 'container-kill')
MOMENTS = (
    ('M0', '受理前', 'm 尚未到达 Hub；注入后发送 m'),
    ('M1', '受理后未发出', 'Hub 已记 accepted，尚未发往对端 bridge'),
    ('M2', '传输中', 'm 正在 Hub→bridge 出站长连接上'),
    ('M3', '对端已落盘未回ACK', 'bridge 持久队列已写、ACK 未回 Hub'),
    ('M4', 'ACK已回', 'Hub 已记 given'),
)
NETEM_PROFILES = (
    ('delay', 'netem delay 200ms 50ms', '延迟'),
    ('loss', 'netem loss 10%', '丢包'),
    ('oneway', 'iptables 单向 DROP 30s（bridge→Hub 方向）', '单向分区'),
)
PRELOAD_K = 20


def cells():
    return [{'actor': a, 'kill': k, 'moment': m[0], 'moment_label': m[1],
             'moment_detail': m[2]}
            for a in ACTORS for k in KILL_MODES for m in MOMENTS]


def netem_cells():
    return [{'actor': 'bridge', 'kill': profile[0], 'moment': 'M2',
             'moment_label': profile[2],
             'moment_detail': f'传输中叠加 {profile[1]}'}
            for profile in NETEM_PROFILES]


def plan_markdown():
    lines = ['# DW05 stage 1 崩溃注入矩阵 runbook（30 格 + 3 网络面）',
             '',
             '前置：两对等容器 A/B + Hub 容器 H，独立 PID/网络命名空间、'
             '独立持久卷；netem 与 iptables 手柄可用。每个容器内装 DW05 bridge/'
             'hub 与 orca adapter。',
             '',
             f'每格预置 sender 账本 {PRELOAD_K} 条已知消息；杀法「进程」取 '
             '`kill -9 <pid>`，「容器」取 `docker kill`（不优雅停止）。',
             '']
    for c in cells():
        lines += [f"## {c['actor']} / {c['kill']} / {c['moment']}（{c['moment_label']}）",
                  f"- 时刻定义：{c['moment_detail']}",
                  '- 步骤：预置账本 → 到达时刻注入 → 等 readiness（≤120s）'
                  ' → quiesce（30s 无变化或 ≤120s）→ 取两端账本（含凭据）',
                  '- 判定：`python3 tests/dw05-acceptance/harness/dw05_reconcile.py'
                  ' --sender-ledger S.jsonl --receiver-ledger R.jsonl` 退出码 0'
                  '，且十三判据全绿（no_loss/exactly_once_handoff/'
                  'three_stage_state/reconcile_three_branches/'
                  'queue_loss_resupply/no_ghost/key_field_set/'
                  'enqueue_receipt_marked/same_key_conflict/'
                  'late_event_no_rollback/ack_recoverable/clock_immune/'
                  'explainable_states）',
                  '']
    for c in netem_cells():
        lines += [f"## 网络面 / {c['kill']}（{c['moment_label']}）",
                  f"- 故障：{c['moment_detail']}",
                  '- 步骤同崩溃格；受影响消息只准停在 accepted/stored 等'
                    '可解释状态，对账 explainable_states 必须绿',
                  '']
    lines += ['# 跨区唯一授予（DL-003-S13–S16，平行小节，不占杀法格）',
              '',
              '- S13：两区域同时领同一任务 → 主 Git 托管上一次原子写恰一方成功，'
              '失败方得明确「已被授予」',
              '- S14：重授后代际递增，旧持有者提交/续约因代际不符被拒',
              '- S15：主端不可达、镜像可读 → 拒绝授予并回报「暂不可授予」，'
              '镜像/Hub/本地都不得授出',
              '- S16：不同任务并行授予互不阻塞，主干无全局锁',
              '- 判定：`dw05_reconcile.check_grant_log(rows)` 无 findings；'
              'rows 为授予日志 [{task_key, generation, holder, outcome, side}]',
              '']
    return '\n'.join(lines) + '\n'


def selftest(root):
    problems = []
    cs = cells()
    if len(cs) != 30:
        problems.append(f'matrix cells={len(cs)} want 30')
    for actor in ACTORS:
        for kill in KILL_MODES:
            n = sum(1 for c in cs if c['actor'] == actor and c['kill'] == kill)
            if n != len(MOMENTS):
                problems.append(f'{actor}/{kill} moments={n}')
    # 夹具闭环：干净账本（含凭据）必须过；埋变异各红在对应判据且不串判据。
    sys.path.insert(0, str(Path(__file__).resolve().parent))
    import dw05_reconcile as reconcile
    with tempfile.TemporaryDirectory(prefix='dw05-matrix-') as tmp:
        tmp = Path(tmp)
        sender = tmp / 'sender.jsonl'
        receiver = tmp / 'receiver.jsonl'

        def write_clean():
            with open(sender, 'w', encoding='utf-8') as fh:
                for i in range(PRELOAD_K):
                    fh.write(json.dumps({
                        'msg_id': f'm{i}', 'recipient': 'ou_peer',
                        'idem_key': f'k{i}', 'content_hash': f'h{i}',
                        'state': 'given', 't_accept': i}) + '\n')
            with open(receiver, 'w', encoding='utf-8') as fh:
                for i in range(PRELOAD_K):
                    fh.write(json.dumps({
                        'msg_id': f'm{i}', 'recipient': 'ou_peer',
                        'idem_key': f'k{i}', 'content_hash': f'h{i}',
                        'enqueue_receipts': [{'device': 'dev-a',
                                              't_enqueue': i,
                                              'proves': 'enqueue_only'}],
                        'handoff_receipt': {'device': 'dev-a', 'agent': 'ag-1',
                                            't_handoff': i + 0.5},
                        'handoff_attempts': [{'device': 'dev-a', 't': i,
                                              'outcome': 'registered_new'}],
                        'submissions': [], 'late_events': []}) + '\n')

        def rewrite_receiver(mutate):
            with open(receiver, encoding='utf-8') as fh:
                rows = [json.loads(line) for line in fh if line.strip()]
            mutate(rows)
            with open(receiver, 'w', encoding='utf-8') as fh:
                for row in rows:
                    fh.write(json.dumps(row) + '\n')

        def ek(i, device='dev-a'):
            return {'recipient': 'ou_peer', 'msg_id': f'm{i}', 'device': device}

        def dev(name, **kw):
            """一台设备在「坏记录已失效之后、选支之前」那一刻的事实。"""
            base = {'device': name, 'has_enqueue': False,
                    'enqueue_invalidated': False,
                    'enqueue_invalidated_reason': None, 'queue_lost': False,
                    'invalidation_seq': None, 'has_pending': False,
                    'pending_confirmed': None, 'device_eligible': None}
            base.update(kw)
            if base['has_enqueue'] and 'receipt_id' not in base:
                base['receipt_id'] = f'r-{name}'
            if base['has_enqueue'] and not base['enqueue_invalidated'] \
                    and not base['queue_lost'] \
                    and 'handoff_gate_allowed' not in base:
                base['handoff_gate_allowed'] = True
            return base

        def facts(*devices, rnd=1):
            return {'as_of': reconcile.FACTS_AS_OF, 'round': rnd,
                    'devices': list(devices)}

        def observed_from(devices, rnd=1):
            """按同一批设备事实造一份**对得上**的独立采集读数（丙那一条）。"""
            receipts, intents, gates = [], [], []
            for d in devices:
                name = d['device']
                if d.get('has_enqueue'):
                    receipts.append({
                        'receipt_id': d.get('receipt_id', f'r-{name}'),
                        'device': name, 'created_in_round': False,
                        'invalidated': bool(d.get('enqueue_invalidated')),
                        'invalidated_reason':
                            d.get('enqueue_invalidated_reason'),
                        'queue_lost': bool(d.get('queue_lost')),
                        'invalidation_seq': d.get('invalidation_seq'),
                        'invalidated_in_round':
                            bool(d.get('enqueue_invalidated'))})
                if d.get('has_pending'):
                    it = {'device': name}
                    if d.get('pending_confirmed') is not None:
                        it['confirmed'] = d['pending_confirmed']
                    if d.get('device_eligible') is not None:
                        it['eligible'] = d['device_eligible']
                    intents.append(it)
                if 'handoff_gate_allowed' in d:
                    gates.append({'device': name,
                                  'allowed': d['handoff_gate_allowed']})
            return {'round': rnd, 'devices': [d['device'] for d in devices],
                    'receipts': receipts, 'intents': intents,
                    'gate_decisions': gates}

        def evidence(*devices, rnd=1):
            """一对彼此对得上的证据：快照 ＋ 独立采集读数。"""
            return {'branch_facts': facts(*devices, rnd=rnd),
                    'observed': observed_from(list(devices), rnd=rnd)}

        def three_way(*devices, rnd=1, new_in_round=()):
            """判什么见断言。"""
            obs = observed_from(list(devices), rnd=rnd)
            receipts = [{'device': r['device'], 'receipt_id': r['receipt_id'],
                         't_enqueue': 1, 'proves': 'enqueue_only',
                         'created_in_round': r['created_in_round'],
                         'invalidated': r['invalidated'],
                         'invalidated_reason': r['invalidated_reason'],
                         'queue_lost': r['queue_lost'],
                         'invalidation_seq': r['invalidation_seq']}
                        for r in obs['receipts']]
            for name in new_in_round:
                fresh = {'receipt_id': f'rnew-{name}', 'device': name,
                         'created_in_round': True, 'invalidated': False,
                         'invalidated_reason': None, 'queue_lost': False,
                         'invalidation_seq': None,
                         'invalidated_in_round': False}
                obs['receipts'].append(fresh)
                receipts.append(dict(fresh, t_enqueue=9,
                                     proves='enqueue_only'))
                if name not in obs['devices']:
                    obs['devices'].append(name)
            return {'enqueue_receipts': receipts,
                    'pending_deliveries': [dict(i) for i in obs['intents']],
                    'branch_facts': facts(*devices, rnd=rnd),
                    'observed': obs}

        write_clean()
        clean = reconcile.reconcile(str(sender), str(receiver))
        if clean['verdict'] != 'PASS':
            problems.append(f'clean fixture verdict={clean["verdict"]}: '
                            f'{clean["findings"]}')

        def dup(rows):
            # S04/S17 变异：两台都入队（合法），但出现第二份交接登记（违规）。
            rows[0]['enqueue_receipts'].append({'device': 'dev-b',
                                                't_enqueue': 2})
            rows[0]['handoff_attempts'].append(
                {'device': 'dev-b', 't': 6, 'outcome': 'registered_new'})
        rewrite_receiver(dup)
        dup_report = reconcile.reconcile(str(sender), str(receiver))
        if dup_report['verdict'] != 'FAIL' or \
                dup_report['criteria']['exactly_once_handoff'] is not False:
            problems.append('mutant second handoff not caught (S17)')
        if dup_report['criteria']['no_loss'] is False or \
                dup_report['criteria']['no_ghost'] is False:
            problems.append('mutant dup bleeds into unrelated criteria')
        # 两台各一份入队凭据、只有一台交接 → 必须 PASS（S04/S21）。
        write_clean()
        def two_enqueue_one_handoff(rows):
            rows[1]['enqueue_receipts'].append(
                {'device': 'dev-b', 't_enqueue': 3, 'proves': 'enqueue_only'})
        rewrite_receiver(two_enqueue_one_handoff)
        two = reconcile.reconcile(str(sender), str(receiver))
        if two['verdict'] != 'PASS':
            problems.append(f'S21 two enqueue receipts must pass: {two["findings"]}')

        def rewrite_both(mutate_sender, mutate_receiver):
            with open(sender, encoding='utf-8') as fh:
                srows = [json.loads(l) for l in fh if l.strip()]
            with open(receiver, encoding='utf-8') as fh:
                rrows = [json.loads(l) for l in fh if l.strip()]
            if mutate_sender:
                mutate_sender(srows)
            if mutate_receiver:
                mutate_receiver(rrows)
            with open(sender, 'w', encoding='utf-8') as fh:
                for row in srows:
                    fh.write(json.dumps(row) + '\n')
            with open(receiver, 'w', encoding='utf-8') as fh:
                for row in rrows:
                    fh.write(json.dumps(row) + '\n')

        rewrite_both(
            lambda s: s[2].update(state='given'),
            lambda r: (r[2].update(handoff_receipt=None),
                       r[2].update(handoff_attempts=[])))
        s01 = reconcile.reconcile(str(sender), str(receiver))
        if s01['criteria']['three_stage_state'] is not False:
            problems.append('T-79/S01: enqueue credential treated as delivery')
        write_clean()

        # DL-001-S08：注销/离线不得把 stored 退回 accepted（S22 依据）。
        rewrite_both(
            lambda s: s[3].update(state='accepted'),
            lambda r: None)
        s22 = reconcile.reconcile(str(sender), str(receiver))
        if s22['criteria']['three_stage_state'] is not False:
            problems.append('S22/S08: stored fell back to accepted')
        write_clean()

        # S02 结果三（确认未交、队列可用）：必须用原队列幂等交接，不补队列。
        rewrite_both(
            lambda s: s[4].update(state='stored'),
            lambda r: (r[4].update(handoff_receipt=None,
                                   handoff_attempts=[]),
                       r[4].update(reconcile_outcome='undelivered_queue_ok',
                                   reconcile_action='resumed_original_queue',
                                   **three_way(dev('dev-a',
                                                          has_enqueue=True)))))
        ok3 = reconcile.reconcile(str(sender), str(receiver))
        if ok3['criteria']['reconcile_three_branches'] is False:
            problems.append('S02 result-3 queue-ok must pass')
        rewrite_receiver(
            lambda rows: rows[4].update(resupply={'msg_id': 'm4',
                                                  'idem_key': 'k4',
                                                  'new_message_id': False}))
        bad3 = reconcile.reconcile(str(sender), str(receiver))
        if bad3['criteria']['reconcile_three_branches'] is not False:
            problems.append('S02: queue-ok must NOT resupply')
        write_clean()

        # S02 结果三（队列已丢）+ S11：先失效旧入队记录，原 ID 原键补队列。
        rewrite_both(
            lambda s: s[5].update(state='stored'),
            lambda r: (r[5].update(handoff_receipt=None,
                                   handoff_attempts=[]),
                       r[5].update(reconcile_outcome='undelivered_queue_lost',
                                   reconcile_action='invalidated_and_resupplied',
                                   resupply={'msg_id': 'm5', 'idem_key': 'k5',
                                             'new_message_id': False},
                                   **three_way(
                                       dev('dev-a', has_enqueue=True,
                                           enqueue_invalidated=True,
                                           enqueue_invalidated_reason='queue-lost',
                                           queue_lost=True,
                                           invalidation_seq=1),
                                       new_in_round=('dev-a',)))))
        s11 = reconcile.reconcile(str(sender), str(receiver))
        if s11['verdict'] != 'PASS':
            problems.append(f'S11 clean resupply must pass: {s11["findings"]}')
        rewrite_receiver(
            lambda rows: rows[5]['enqueue_receipts'][0].update(
                invalidated=False, queue_lost=True))
        s11b = reconcile.reconcile(str(sender), str(receiver))
        if s11b['criteria']['queue_loss_resupply'] is not False:
            problems.append('T-29/S11: resupply without invalidation not caught')
        # 变异：补队列换了新消息 ID。
        rewrite_receiver(
            lambda rows: (rows[5]['enqueue_receipts'][0].update(
                              invalidated=True,
                              invalidated_reason='queue-lost'),
                          rows[5].update(resupply={'msg_id': 'm5-NEW',
                                                   'idem_key': 'k5',
                                                   'new_message_id': True})))
        s11c = reconcile.reconcile(str(sender), str(receiver))
        if s11c['criteria']['queue_loss_resupply'] is not False:
            problems.append('S11: resupply with new message id not caught')
        write_clean()

        # S02 结果一（权威不可达）：保持未知、不改状态不动作；否则红。
        rewrite_both(
            lambda s: None,
            lambda r: r[6].update(reconcile_outcome='authority_unreachable',
                                  display_unknown=True,
                                  reconcile_action='none'))
        r1 = reconcile.reconcile(str(sender), str(receiver))
        if r1['criteria']['reconcile_three_branches'] is False:
            problems.append('S02 result-1 clean must pass')
        rewrite_receiver(
            lambda rows: rows[6].update(reconcile_action='resumed_original_queue'))
        r1b = reconcile.reconcile(str(sender), str(receiver))
        if r1b['criteria']['reconcile_three_branches'] is not False:
            problems.append('S02 result-1 must not act')
        rewrite_receiver(
            lambda rows: rows[6].update(reconcile_outcome=None,
                                        display_unknown=False,
                                        reconcile_action=None,
                                        late_events=[{'type': 'ack', 't': 50,
                                                      'state_changed': False,
                                                      'redelivered': False}]))
        ack_only = reconcile.reconcile(str(sender), str(receiver))
        if ack_only['criteria']['reconcile_three_branches'] is False:
            problems.append('T-28: pure ACK loss must not create unknown')
        if ack_only['criteria']['three_stage_state'] is False:
            problems.append('T-28: pure ACK loss must not pin stored')
        # 查询可达且确认未交却显示未知 → 红（S20）。
        rewrite_receiver(
            lambda rows: rows[6].update(
                reconcile_outcome='undelivered_queue_ok',
                reconcile_action='resumed_original_queue',
                handoff_receipt=None, handoff_attempts=[],
                **three_way(dev('dev-a', has_enqueue=True)),
                display_unknown=True))
        r3unknown = reconcile.reconcile(str(sender), str(receiver))
        if r3unknown['criteria']['reconcile_three_branches'] is not False:
            problems.append('S20: reachable-undelivered judged unknown')
        write_clean()

        # 撤甲机绑定只失效甲机入队记录，按全体设备重算三段。
        rewrite_both(
            lambda s: s[7].update(state='stored'),
            lambda r: r[7].update(
                handoff_receipt=None, handoff_attempts=[],
                enqueue_receipts=[
                    {'device': 'dev-a', 't_enqueue': 1, 'invalidated': True,
                     'proves': 'enqueue_only'},
                    {'device': 'dev-b', 't_enqueue': 2,
                     'proves': 'enqueue_only'}]))
        recalc = reconcile.reconcile(str(sender), str(receiver))
        if recalc['verdict'] != 'PASS':
            problems.append(f'device revocation recalc must pass: '
                            f'{recalc["findings"]}')
        # 变异：乙机队列可用却因甲机被撤退到 accepted → 红。
        rewrite_both(
            lambda s: s[7].update(state='accepted'),
            lambda r: None)
        recalc_bad = reconcile.reconcile(str(sender), str(receiver))
        if recalc_bad['criteria']['three_stage_state'] is not False:
            problems.append('revoking device A demoted stored to accepted')
        write_clean()

        # S02 结果三之三（S24）：无可用入队记录、有未确认的待投意图、设备已
        # 恢复资格 → 续做那一次待投。正例必须 PASS。
        def pending_intent(rows):
            rows[8].update(handoff_receipt=None, handoff_attempts=[],
                           **three_way(dev('dev-b', has_pending=True,
                                                  pending_confirmed=False,
                                                  device_eligible=True)),
                           reconcile_outcome='undelivered_pending_intent',
                           reconcile_action='resumed_pending_delivery')
        rewrite_both(lambda s: s[8].update(state='accepted'), pending_intent)
        s24 = reconcile.reconcile(str(sender), str(receiver))
        if s24['verdict'] != 'PASS':
            problems.append(f'S24 clean resume must pass: {s24["findings"]}')
        # 变异一：动作错配（拿补队列那个动作去交差）→ 红。
        rewrite_receiver(
            lambda rows: rows[8].update(
                reconcile_action='invalidated_and_resupplied'))
        s24a = reconcile.reconcile(str(sender), str(receiver))
        if s24a['criteria']['reconcile_three_branches'] is not False:
            problems.append('S24: action mismatch not caught')
        # 变异二：续做待投却补了队列（它没有可失效的旧入队记录）→ 红。
        rewrite_receiver(
            lambda rows: rows[8].update(
                reconcile_action='resumed_pending_delivery',
                resupply={'msg_id': 'm8', 'idem_key': 'k8',
                          'new_message_id': False}))
        s24b = reconcile.reconcile(str(sender), str(receiver))
        if s24b['criteria']['reconcile_three_branches'] is not False:
            problems.append('S24: resupply on pending-intent branch not caught')
        # 变异三：查询可达且确认未交却判未知（S20 禁止）→ 红。
        rewrite_receiver(
            lambda rows: rows[8].update(resupply=None, display_unknown=True))
        s24c = reconcile.reconcile(str(sender), str(receiver))
        if s24c['criteria']['reconcile_three_branches'] is not False:
            problems.append('S24: reachable-undelivered judged unknown')
        write_clean()

        def collision(rows):
            rows[10].update(
                handoff_receipt=None, handoff_attempts=[],
                **three_way(
                    dev('dev-a', has_enqueue=True, enqueue_invalidated=True,
                        enqueue_invalidated_reason='queue-lost',
                        queue_lost=True, invalidation_seq=1),
                    dev('dev-b', has_pending=True, pending_confirmed=False,
                        device_eligible=True)),
                reconcile_outcome='undelivered_queue_lost',
                reconcile_action='invalidated_and_resupplied',
                resupply={'msg_id': 'm10', 'idem_key': 'k10',
                          'new_message_id': False})
        rewrite_both(lambda sr: sr[10].update(state='accepted'), collision)
        coll_ok = reconcile.reconcile(str(sender), str(receiver))
        if coll_ok['verdict'] != 'PASS':
            problems.append(f'S11/S24 collision as S11 must pass: '
                            f'{coll_ok["findings"]}')
        # 反面：同一个构造报成 S24 必须红在优先级那一句上。
        rewrite_receiver(
            lambda rows: rows[10].update(
                reconcile_outcome='undelivered_pending_intent',
                reconcile_action='resumed_pending_delivery', resupply=None))
        coll_bad = reconcile.reconcile(str(sender), str(receiver))
        if coll_bad['criteria']['reconcile_three_branches'] is not False:
            problems.append('S11/S24 collision reported as S24 not caught')
        elif not any('本该落在结果三之二（S11）上' in f['detail']
                     for f in coll_bad['findings']):
            problems.append('S11/S24 collision red but not on the priority rule')
        write_clean()

        # S02 结果三之四（S25）与三之三互斥：本 harness 不认三之四的取值，
        # 导出侧省略 outcome 并**一并清掉动作**。省略得干净 → PASS。
        def nothing_to_do(rows):
            rows[9].update(handoff_receipt=None, handoff_attempts=[],
                           enqueue_receipts=[],
                           reconcile_outcome=None, reconcile_action=None)
        rewrite_both(lambda s: s[9].update(state='accepted'), nothing_to_do)
        s25 = reconcile.reconcile(str(sender), str(receiver))
        if s25['verdict'] != 'PASS':
            problems.append(f'S25 omitted outcome must pass: {s25["findings"]}')
        rewrite_receiver(
            lambda rows: rows[9].update(
                reconcile_action='resumed_pending_delivery'))
        s25b = reconcile.reconcile(str(sender), str(receiver))
        if s25b['criteria']['reconcile_three_branches'] is not False:
            problems.append('S25: stale action with no outcome not caught')
        # 变异：留下的动作不在三个已知取值之内（内部结果名漏进了动作字段）。
        # 🔴 这一条只有「有动作却没有结果取值」那条判据能逮住——动作与结果
        # 绑死那一条只认三个已知动作，对这种值视而不见。
        rewrite_receiver(
            lambda rows: rows[9].update(
                reconcile_action='handed_on_existing_queue'))
        s25c = reconcile.reconcile(str(sender), str(receiver))
        if s25c['criteria']['reconcile_three_branches'] is not False:
            problems.append('S25: unknown stale action with no outcome not caught')
        write_clean()

        def same_key_diff(rows):
            rows[1]['submissions'] = [
                {'enqueue_key': ek(1), 'content_hash': 'h1',
                 'accepted': True},
                {'enqueue_key': ek(1), 'content_hash': 'h1-EVIL',
                 'accepted': True}]
        rewrite_receiver(same_key_diff)
        conflict = reconcile.reconcile(str(sender), str(receiver))
        if conflict['criteria']['same_key_conflict'] is not False:
            problems.append('mutant same-key-diff-content not caught (S05)')
        rewrite_receiver(
            lambda rows: rows[1].update(submissions=[
                {'enqueue_key': ek(1), 'content_hash': 'h1', 'accepted': True},
                {'enqueue_key': ek(1), 'content_hash': 'h1', 'accepted': False}]))
        retry = reconcile.reconcile(str(sender), str(receiver))
        if retry['criteria']['same_key_conflict'] is False:
            problems.append('T-80: same-key same-digest retry falsely rejected')
        # 内容摘要混进键 → 红（key_field_set）。
        rewrite_receiver(
            lambda rows: rows[1].update(submissions=[
                {'enqueue_key': {'recipient': 'ou_peer', 'msg_id': 'm1',
                                 'device': 'dev-a', 'content_hash': 'h1'},
                 'content_hash': 'h1', 'accepted': True}]))
        digest_in_key = reconcile.reconcile(str(sender), str(receiver))
        if digest_in_key['criteria']['key_field_set'] is not False:
            problems.append('T-80: digest in key not caught')
        write_clean()

        def late_ack(rows):
            rows[2]['late_events'] = [
                {'type': 'ack', 't': 99, 'state_changed': True,
                 'redelivered': False}]
        rewrite_receiver(late_ack)
        late = reconcile.reconcile(str(sender), str(receiver))
        if late['criteria']['late_event_no_rollback'] is not False:
            problems.append('mutant late ack rollback not caught (S06)')

        def broken_handoff(rows):
            rows[3]['handoff_receipt'] = {'device': '', 'agent': None,
                                          't_handoff': None}
        rewrite_receiver(broken_handoff)
        receipt = reconcile.reconcile(str(sender), str(receiver))
        if receipt['criteria']['exactly_once_handoff'] is not False:
            problems.append('mutant broken handoff receipt not caught (S17)')

        # S19：ACK 重取不得引发第二次交接。
        def refetch_then_second(rows):
            rows[4]['handoff_attempts'].append(
                {'device': 'dev-a', 't': 8, 'outcome': 'ack_refetched'})
            rows[4]['handoff_attempts'].append(
                {'device': 'dev-b', 't': 9, 'outcome': 'registered_new'})
        rewrite_receiver(refetch_then_second)
        refetch = reconcile.reconcile(str(sender), str(receiver))
        if refetch['criteria']['ack_recoverable'] is not False:
            problems.append('mutant second handoff after refetch not caught (S19)')
        write_clean()

        # 授予日志：S13 双授即红；S23 重试原子写即红；干净日志必须过。
        bad_grant = reconcile.check_grant_log([
            {'task_key': 'r/c/t1', 'generation': 1, 'holder': 'region-a',
             'outcome': 'granted', 'side': 'primary-git'},
            {'task_key': 'r/c/t1', 'generation': 1, 'holder': 'region-b',
             'outcome': 'granted', 'side': 'primary-git'}])
        if not bad_grant:
            problems.append('mutant double grant not caught (S13)')
        bad_grant23 = reconcile.check_grant_log([
            {'task_key': 'r/c/t1', 'generation': 1, 'holder': 'region-a',
             'outcome': 'receipt_unknown'},
            {'task_key': 'r/c/t1', 'generation': 1, 'holder': 'region-a',
             'outcome': 'retried_atomic_write'}])
        if not any('S23' in f for f in bad_grant23):
            problems.append('mutant retried atomic write not caught (S23)')
        good_grant = reconcile.check_grant_log([
            {'task_key': 'r/c/t1', 'generation': 1, 'holder': 'region-a',
             'outcome': 'granted', 'side': 'primary-git'},
            {'task_key': 'r/c/t1', 'generation': 1, 'holder': 'region-b',
             'outcome': 'receipt_unknown'},
            {'task_key': 'r/c/t1', 'generation': 1, 'holder': 'region-b',
             'outcome': 'authoritative_read'},
            {'task_key': 'r/c/t1', 'generation': 2, 'holder': 'region-b',
             'outcome': 'submit_rejected', 'side': 'primary-git',
             'reason': 'generation_stale'},
            {'task_key': 'r/c/t2', 'generation': 1, 'holder': 'region-b',
             'outcome': 'granted', 'side': 'primary-git'}])
        if good_grant:
            problems.append(f'clean grant log flagged: {good_grant}')
    return problems


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument('--plan', action='store_true',
                        help='打印 30+3 格 runbook')
    parser.add_argument('--run', action='store_true',
                        help='真实执行（需要 stage 1 三容器在场）')
    parser.add_argument('--selftest', action='store_true')
    args = parser.parse_args(argv)
    if args.plan:
        print(plan_markdown())
        return 0
    if args.selftest:
        problems = selftest(Path(__file__).resolve())
        if problems:
            for p in problems:
                print('SELFTEST_FAIL ' + p)
            return 1
        print('SELFTEST_OK cells=30 netem=3')
        return 0
    if args.run:
        print('RUN_PREREQ_MISSING: 需要 DW05 三容器与 bridge/hub/agent '
              '实现；本基线为纯规划 change，无产品实现可注入。'
              'stage 1 就绪后重试。', file=sys.stderr)
        return 2
    parser.error('choose one of --plan/--run/--selftest')
    return 2


if __name__ == '__main__':
    sys.exit(main())
