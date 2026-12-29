#!/usr/bin/env python3
"""跑法：python3 -m unittest -q tests/dw05-acceptance/test_dw05_acceptance_harness.py"""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE / 'harness'))
sys.path.insert(0, str(HERE))
import skips                                           # noqa: E402

import dw05_latency as latency
import dw05_reconcile as reconcile
import dw05_logout_invariants as logout
import dw05_declared as declared
import dw05_crash_matrix as crash_matrix
import dw05_residency as residency


def _write_jsonl(path, rows):
    with open(path, 'w', encoding='utf-8') as fh:
        for row in rows:
            fh.write(json.dumps(row) + '\n')
    return str(path)


def _sender_rows(n=5, state='given'):
    return [{'msg_id': f'm{i}', 'recipient': 'ou_peer', 'idem_key': f'k{i}',
             'state': state, 't_accept': i}
            for i in range(n)]


def _receiver_rows(n=5, enqueue_devices=('dev-a',), handoff=True,
                   enqueue=True):
    rows = []
    for i in range(n):
        rows.append({
            'msg_id': f'm{i}', 'recipient': 'ou_peer', 'idem_key': f'k{i}',
            'device': 'dev-a',
            'enqueue_receipts': ([{'device': d, 't_enqueue': i,
                                   'proves': 'enqueue_only'}
                                  for d in enqueue_devices]
                                 if enqueue else []),
            'handoff_receipt': ({'device': 'dev-a', 'agent': 'ag-1',
                                 't_handoff': i + 0.5} if handoff else None),
            'handoff_attempts': ([{'device': 'dev-a', 't': i,
                                   'outcome': 'registered_new'}]
                                 if handoff else []),
            'submissions': [], 'late_events': []})
    return rows


class LatencyHarnessTests(unittest.TestCase):
    def test_fixture_probe_records_every_message(self):
        with tempfile.TemporaryDirectory(prefix='dw05-lat-') as tmp:
            runs = latency.probe(messages=20, interval=0.0, runs=1, out_dir=tmp,
                                 seed=7)
            records = runs[0]
            self.assertEqual(len(records), 20)
            for rec in records:
                self.assertLessEqual(rec['t1'] - rec['t0'], 5.0)
            report = latency.analyze_records(records, required=20)
            self.assertEqual(report['verdict'], 'PASS')

    def test_analyze_boundary_95_pass_94_fail(self):
        base = {'t0': 0.0}
        recs = [dict(base, t1=1.0) for _ in range(95)]
        recs += [dict(base, t1=9.0) for _ in range(5)]
        self.assertEqual(latency.analyze_records(records=recs)['verdict'], 'PASS')
        recs94 = recs[:94] + [dict(base, t1=9.0)] * 6
        report = latency.analyze_records(records=recs94)
        self.assertEqual(report['within_threshold'], 94)
        self.assertEqual(report['verdict'], 'FAIL')  # 变异读数：94 条即红

    def test_mean_must_not_replace_percentile(self):
        recs = [{'t0': 0.0, 't1': 0.5} for _ in range(90)]
        recs += [{'t0': 0.0, 't1': 9.5} for _ in range(10)]
        report = latency.analyze_records(records=recs)
        self.assertLess(report['mean_s'], 5.0)
        self.assertEqual(report['verdict'], 'FAIL')

    def test_env_invalid_flagged_not_counted_as_pass(self):
        recs = [{'t0': 0.0, 't1': 9.0} for _ in range(89)]
        recs += [{'t0': 0.0, 't1': 1.0} for _ in range(11)]
        report = latency.analyze_records(records=recs)
        self.assertTrue(report['env_invalid'])
        self.assertEqual(report['verdict'], 'FAIL')


class ReconcileTests(unittest.TestCase):
    # 交付计数只看最终交接凭据；入队凭据多份合法（S04/S21）。
    def test_clean_ledgers_pass(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', _receiver_rows()))
            self.assertEqual(report['verdict'], 'PASS')
            self.assertTrue(all(report['criteria'].values()))

    def test_two_enqueue_receipts_pass(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl',
                             _receiver_rows(enqueue_devices=('dev-a', 'dev-b'))))
            self.assertEqual(report['verdict'], 'PASS')

    def test_second_handoff_registration_is_red(self):
        # S17/S18：第二份交接登记必须红，且不得把入队凭据当交付。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[0]['handoff_attempts'].append(
                {'device': 'dev-b', 't': 9, 'outcome': 'registered_new'})
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['exactly_once_handoff'])
            self.assertTrue(report['criteria']['no_loss'])
            self.assertTrue(report['criteria']['no_ghost'])

    def test_enqueue_only_judged_given_is_red(self):
        # S01 旧口径防回归：只有入队凭据（stored）不得判 given。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl',
                             _receiver_rows(handoff=False)))
            self.assertFalse(report['criteria']['three_stage_state'])

    def test_authority_unreachable_keeps_stage(self):
        # S02 结果一/S20：权威不可达 → 显示未知、保留当前那一段、不动作。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[2].update(reconcile_outcome='authority_unreachable',
                           display_unknown=True, reconcile_action='none')
            sender = _sender_rows()
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertTrue(report['criteria']['reconcile_three_branches'])

    def test_enqueued_visible_as_accepted_is_red(self):
        # S22/DL-001-S08：有可用入队记录却显示 accepted 必须红。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl',
                             _receiver_rows(handoff=False)))
            self.assertFalse(report['criteria']['three_stage_state'])

    def test_given_without_handoff_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl',
                             _receiver_rows(handoff=False)))
            self.assertFalse(report['criteria']['three_stage_state'])

    def test_invalidated_enqueue_no_longer_holds_stored(self):
        # S08/S11：失效的入队记录不再撑 stored，三段退回 accepted。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False)
            rows[2]['enqueue_receipts'][0]['invalidated'] = True
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['three_stage_state'])

    def test_device_revocation_recalculates_across_devices(self):
        # 预留修正 2：撤销甲机绑定只失效甲机的入队记录，再按全体设备重算——
        # 乙机队列可用仍 stored，不得退 accepted。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False)
            rows[2]['enqueue_receipts'] = [
                {'device': 'dev-a', 't_enqueue': 1, 'invalidated': True,
                 'proves': 'enqueue_only'},
                {'device': 'dev-b', 't_enqueue': 2, 'proves': 'enqueue_only'},
            ]
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS', report['findings'])

    def test_all_devices_invalidated_falls_to_accepted(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False)
            rows[2]['enqueue_receipts'] = [
                {'device': 'dev-a', 't_enqueue': 1, 'invalidated': True,
                 'proves': 'enqueue_only'},
                {'device': 'dev-b', 't_enqueue': 2, 'invalidated': True,
                 'proves': 'enqueue_only'},
            ]
            sender = _sender_rows(state='stored')
            sender[2]['state'] = 'accepted'
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS', report['findings'])
            # 变异：全部失效仍撑 stored 必须红。
            sender[2]['state'] = 'stored'
            report2 = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report2['criteria']['three_stage_state'])

    def test_logout_does_not_change_given(self):
        # 预留修正 2 后半：注销本身不改变已有 given，也不阻止另一设备交接。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[2]['enqueue_receipts'].append(
                {'device': 'dev-b', 't_enqueue': 3, 'invalidated': True,
                 'proves': 'enqueue_only'})
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS', report['findings'])

    def test_sole_device_logout_keeps_stored(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False)
            rows[2]['enqueue_receipts'] = [
                {'device': 'dev-a', 't_enqueue': 1,
                 'device_session': 'logged-out', 'proves': 'enqueue_only'},
            ]
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS', report['findings'])

    def test_device_online_state_not_in_stage(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[3]['device_online'] = False
            rows[3]['enqueue_receipts'][0]['device_online'] = False
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS', report['findings'])

    def test_enqueue_receipt_without_marker_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[2]['enqueue_receipts'] = [
                {'device': 'dev-a', 't_enqueue': 1}]
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['enqueue_receipt_marked'])

    def test_handoff_found_judges_given(self):
        # S02 结果二：查到最终交接凭据 → given 只更新状态（干净例）。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[2].update(reconcile_outcome='handoff_found',
                           reconcile_action='none')
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertTrue(report['criteria']['reconcile_three_branches'])

    def _assert_red_on(self, report, needle, code):
        """单条断言：MUST 红在 reconcile_three_branches 上，且红点里有 needle。

        🔴 必须是**一条**断言。拆成「先 assertFalse 那条判据、再查 needle」两条
        时，第一条先失败，失败信息里就看不到 needle——变异刀于是锁不住目标判据，
        别处随便哪条红也能让这个用例「看起来红对了」。
        """
        details = [f['detail'] for f in report['findings']
                   if f['criterion'] == 'reconcile_three_branches']
        hits = [d for d in details if needle in d]
        # 🔴 失败信息按固定分隔写成三段，供外层变异刀**分段**核：
        #   expect_red_on=  期望那句话（断言文案自己就含这句话，所以它不算证据）
        #   actual_criterion=  判据本身的真假
        #   actual_findings=  **实际**红点清单——刀子要核的是这一段里有没有那句话，
        #                     只核整段输出会把断言文案里的那一句当成命中。
        self.assertTrue(
            report['criteria']['reconcile_three_branches'] is False and hits,
            f"[{code}] expect_red_on={needle!r} || "
            f"actual_criterion={report['criteria']['reconcile_three_branches']!r}"
            f" || actual_findings={details!r} ||")

    def _facts(self, *devices, rnd=1):
        """造一份选支前（坏记录已失效之后）的全设备事实快照。"""
        return {'as_of': reconcile.FACTS_AS_OF, 'round': rnd,
                'devices': list(devices)}

    @staticmethod
    def _dev(device, *, enqueue=False, invalidated=False, reason=None,
             queue_lost=False, seq=None, pending=False, confirmed=None,
             eligible=None, gate=None, receipt_id=...):
        d = {'device': device, 'has_enqueue': enqueue,
             'enqueue_invalidated': invalidated,
             'enqueue_invalidated_reason': reason,
             'queue_lost': queue_lost, 'invalidation_seq': seq,
             'has_pending': pending, 'pending_confirmed': confirmed,
             'device_eligible': eligible}
        if receipt_id is ...:
            receipt_id = f'r-{device}' if enqueue else None
        if receipt_id is not None:
            d['receipt_id'] = receipt_id
        if gate is None and enqueue and not invalidated and not queue_lost:
            gate = True
        if gate == 'omit':
            gate = None
        if gate is not None:
            d['handoff_gate_allowed'] = gate
        return d

    @staticmethod
    def _observed_from(devices, rnd=1):
        """按同一批设备事实造一份**对得上**的独立采集读数（合法对照用）。

        🔴 伪造构造**不**用这个助手：它们要手搭一份与快照对不上的独立采集，
        那正是丙那三种伪造要被逮住的地方。
        """
        receipts, intents, gates = [], [], []
        for d in devices:
            name = d['device']
            if d.get('has_enqueue'):
                rec = {'receipt_id': d.get('receipt_id', f'r-{name}'),
                       'device': name, 'created_in_round': False,
                       'invalidated': bool(d.get('enqueue_invalidated')),
                       'invalidated_reason':
                           d.get('enqueue_invalidated_reason'),
                       'queue_lost': bool(d.get('queue_lost')),
                       'invalidation_seq': d.get('invalidation_seq'),
                       'invalidated_in_round':
                           bool(d.get('enqueue_invalidated'))}
                receipts.append(rec)
            if d.get('has_pending'):
                it = {'device': name}
                if 'pending_confirmed' in d and \
                        d['pending_confirmed'] is not None:
                    it['confirmed'] = d['pending_confirmed']
                if 'device_eligible' in d and d['device_eligible'] is not None:
                    it['eligible'] = d['device_eligible']
                intents.append(it)
            if 'handoff_gate_allowed' in d:
                gates.append({'device': name,
                              'allowed': d['handoff_gate_allowed']})
        return {'round': rnd, 'devices': [d['device'] for d in devices],
                'receipts': receipts, 'intents': intents,
                'gate_decisions': gates}

    def _evidence(self, *devices, rnd=1):
        """一对**彼此对得上**的证据：选支事实快照 ＋ 独立采集读数。"""
        return {'branch_facts': self._facts(*devices, rnd=rnd),
                'observed': self._observed_from(list(devices), rnd=rnd)}

    def _three_way(self, *devices, rnd=1, new_in_round=()):
        """**三份都对得上**的一组证据：账本 ＋ 选支事实快照 ＋ 独立采集读数。"""
        obs = self._observed_from(list(devices), rnd=rnd)
        receipts = [{'device': r['device'], 'receipt_id': r['receipt_id'],
                     't_enqueue': 1, 'proves': 'enqueue_only',
                     'created_in_round': r['created_in_round'],
                     'invalidated': r['invalidated'],
                     'invalidated_reason': r['invalidated_reason'],
                     'queue_lost': r['queue_lost'],
                     'invalidation_seq': r['invalidation_seq']}
                    for r in obs['receipts']]
        intents = [dict(i) for i in obs['intents']]
        for name in new_in_round:
            fresh = {'receipt_id': f'rnew-{name}', 'device': name,
                     'created_in_round': True, 'invalidated': False,
                     'invalidated_reason': None, 'queue_lost': False,
                     'invalidation_seq': None, 'invalidated_in_round': False}
            obs['receipts'].append(fresh)
            receipts.append(dict(fresh, t_enqueue=9, proves='enqueue_only'))
            if name not in obs['devices']:
                obs['devices'].append(name)
        return {'enqueue_receipts': receipts, 'pending_deliveries': intents,
                'branch_facts': self._facts(*devices, rnd=rnd),
                'observed': obs}

    def _pending_intent_rows(self, idx=2):
        """S24 正例：无好队列、无坏记录、有合资格意图（confirmed 假、资格真）。"""
        rows = _receiver_rows(handoff=False, enqueue=False)
        rows[idx].update(
            **self._three_way(
                self._dev('dev-b', pending=True, confirmed=False,
                          eligible=True)),
            reconcile_outcome='undelivered_pending_intent',
            reconcile_action='resumed_pending_delivery')
        sender = _sender_rows(state='accepted')
        return sender, rows

    def _collision_rows(self, idx=2):
        """甲机队列已丢、旧入队记录已按队列丢失失效（所以全体设备都没有好队列）；
        乙机有一条 confirmed=0 且设备已恢复资格的待投意图。
        按 S02 的优先级它**只能**落在结果三之二（S11）上。"""
        rows = _receiver_rows(handoff=False, enqueue=False)
        rows[idx].update(
            **self._three_way(
                self._dev('dev-a', enqueue=True, invalidated=True,
                          reason='queue-lost', queue_lost=True, seq=1),
                self._dev('dev-b', pending=True, confirmed=False,
                          eligible=True)))
        sender = _sender_rows(state='accepted')
        return sender, rows

    # 判法不再是「报了某一支却拿不出它的触发事实」（那只问得出事实在不在），
    # 而是按选支前的全设备事实**独立复算**期望的那一支，再与报出来的比。
    # 每条都断言红在 reconcile_three_branches 上、且带「独立复算」那一句。

    def _misreport_rows(self, evidence, extra_devices_ledger, outcome, action,
                        **row_over):
        """只造行、不跑对账（码↔责任那一组对照要拿行本身去跑）。"""
        rows = _receiver_rows(handoff=False, enqueue=False)
        if 'branch_facts' not in evidence:
            evidence = {'branch_facts': evidence,
                        'observed': self._observed_from(
                            evidence.get('devices') or [],
                            rnd=evidence.get('round', 1))}
        rows[2].update(**evidence, reconcile_outcome=outcome,
                       reconcile_action=action, **extra_devices_ledger)
        rows[2].update(**row_over)
        return rows

    def _misreport(self, tmp, evidence, extra_devices_ledger, outcome, action,
                   sender_state='accepted', **row_over):
        rows = _receiver_rows(handoff=False, enqueue=False)
        if 'branch_facts' not in evidence:          # 允许直接传一份快照
            evidence = {'branch_facts': evidence,
                        'observed': self._observed_from(
                            evidence.get('devices') or [],
                            rnd=evidence.get('round', 1))}
        rows[2].update(**evidence, reconcile_outcome=outcome,
                       reconcile_action=action, **extra_devices_ledger)
        rows[2].update(**row_over)
        return reconcile.reconcile(
            _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows(state=sender_state)),
            _write_jsonl(Path(tmp) / 'r.jsonl', rows))

    def _assert_recomputed_red(self, report, needle='应落在',
                               code='DW05-MUT-K18'):
        """错报 MUST 红在「按独立复算应落在／应取动作」那一句上。"""
        self._assert_red_on(report, f'独立复算{needle}', code)

    def test_misreport_good_queue_plus_intent_reported_as_s24_is_red(self):
        # 其一：好队列 ＋ 待投意图，却报 S24。好队列优先 → 期望结果三之一。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-a', enqueue=True),
                            self._dev('dev-b', pending=True, confirmed=False,
                                      eligible=True)),
                {'enqueue_receipts': [{'device': 'dev-a', 't_enqueue': 1,
                                       'proves': 'enqueue_only'}],
                 'pending_deliveries': [{'device': 'dev-b', 'confirmed': False,
                                         'eligible': True}]},
                'undelivered_pending_intent', 'resumed_pending_delivery',
                sender_state='stored')
            self._assert_recomputed_red(report)

    def test_misreport_good_and_bad_reported_as_s11_is_red(self):
        # 其二：好坏并存，却报 S11。好队列压过坏记录 → 期望结果三之一。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-a', enqueue=True, invalidated=True,
                                      reason='queue-lost', queue_lost=True,
                                      seq=1),
                            self._dev('dev-b', enqueue=True)),
                {'enqueue_receipts': [
                    {'device': 'dev-a', 't_enqueue': 1, 'proves': 'enqueue_only',
                     'invalidated': True, 'invalidated_reason': 'queue-lost',
                     'queue_lost': True},
                    {'device': 'dev-b', 't_enqueue': 2,
                     'proves': 'enqueue_only'}]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                sender_state='stored',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_recomputed_red(report)

    def test_misreport_only_bad_queue_reported_as_usable_is_red(self):
        # 其三：只有待失效的坏队列，却报「可用」。期望结果三之二。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-a', enqueue=True, invalidated=True,
                                      reason='queue-lost', queue_lost=True,
                                      seq=1)),
                {'enqueue_receipts': [
                    {'device': 'dev-a', 't_enqueue': 1, 'proves': 'enqueue_only',
                     'invalidated': True, 'invalidated_reason': 'queue-lost',
                     'queue_lost': True}]},
                'undelivered_queue_ok', 'resumed_original_queue')
            self._assert_recomputed_red(report)

    def test_misreport_binding_revoked_posing_as_queue_lost_is_red(self):
        # 其四：拿一条撤绑失效的记录冒充「丢失失效」。它不是坏记录 → 期望省略取值。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-a', enqueue=True, invalidated=True,
                                      reason='binding-revoked', seq=1)),
                {'enqueue_receipts': [
                    {'device': 'dev-a', 't_enqueue': 1, 'proves': 'enqueue_only',
                     'invalidated': True,
                     'invalidated_reason': 'binding-revoked'}]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_recomputed_red(report)

    def test_misreport_fake_queue_lost_in_facts_is_red(self):
        # 其四之变体：快照上把那条撤绑记录**谎称**成队列丢失 → 与账本对不上即红。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-a', enqueue=True, invalidated=True,
                                      reason='queue-lost', queue_lost=True,
                                      seq=1)),
                {'enqueue_receipts': [
                    {'device': 'dev-a', 't_enqueue': 1, 'proves': 'enqueue_only',
                     'invalidated': True,
                     'invalidated_reason': 'binding-revoked'}]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(report, 'J-FAKE-BAD', 'DW05-MUT-K18g')

    def test_misreport_missing_confirmed_reported_as_s24_is_red(self):
        # 其五：待投意图缺 confirmed，却报 S24。缺省不算合资格 → 期望省略取值。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-b', pending=True, confirmed=None,
                                      eligible=True)),
                {'pending_deliveries': [{'device': 'dev-b', 'eligible': True}]},
                'undelivered_pending_intent', 'resumed_pending_delivery')
            self._assert_red_on(report, '缺失的导出证据：设备 dev-b 有待投意图却没给 confirmed',
                                'DW05-MUT-K18d')
            self._assert_recomputed_red(report)

    def test_misreport_missing_eligibility_reported_as_s24_is_red(self):
        # 其五的另一半：资格缺省同样不算合资格意图。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-b', pending=True, confirmed=False,
                                      eligible=None)),
                {'pending_deliveries': [{'device': 'dev-b',
                                         'confirmed': False}]},
                'undelivered_pending_intent', 'resumed_pending_delivery')
            self._assert_red_on(report, '有待投意图却没给接收资格',
                                'DW05-MUT-K18d2')
            self._assert_recomputed_red(report)

    def test_misreport_right_outcome_wrong_action_is_red(self):
        # 只有**动作**错（结果取值是对的）：复算里核动作那一半必须单独立得住。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-a', enqueue=True)),
                {'enqueue_receipts': [{'device': 'dev-a', 't_enqueue': 1,
                                       'proves': 'enqueue_only'}]},
                'undelivered_queue_ok', 'none', sender_state='stored')
            self._assert_recomputed_red(report, needle='应取动作',
                                        code='DW05-MUT-K18b')

    def test_third_result_without_branch_facts_is_red(self):
        # 报了结果三的某一支却没导出选支前的全设备事实 → 无法独立复算 → 红。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False)
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue')
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '没有导出选支前的', 'DW05-MUT-K18c')

    def test_bad_record_not_invalidated_before_selection_is_red(self):
        # 先失效再选支：快照里坏记录还没被失效 → 红。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-a', enqueue=True, queue_lost=True)),
                {'enqueue_receipts': [
                    {'device': 'dev-a', 't_enqueue': 1, 'proves': 'enqueue_only',
                     'queue_lost': True}]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                sender_state='stored',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(report, '还没被失效', 'DW05-MUT-K18e')

    def test_invalidation_order_must_be_a_full_run(self):
        # 逐设备失效次序要是 1..N 的一遍，跳号即红。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(
                    self._dev('dev-a', enqueue=True, invalidated=True,
                              reason='queue-lost', queue_lost=True, seq=1),
                    self._dev('dev-b', enqueue=True, invalidated=True,
                              reason='queue-lost', queue_lost=True, seq=3)),
                {'enqueue_receipts': [
                    {'device': d, 't_enqueue': 1, 'proves': 'enqueue_only',
                     'invalidated': True, 'invalidated_reason': 'queue-lost',
                     'queue_lost': True} for d in ('dev-a', 'dev-b')]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(report, '失效次序', 'DW05-MUT-K18f')

    # —— 丙：事实来源要独立。三种伪造 MUST 逐条转红 ——
    @staticmethod
    def _rec(rid, device, **kw):
        b = dict(receipt_id=rid, device=device, created_in_round=False,
                 invalidated=False, invalidated_reason=None, queue_lost=False,
                 invalidation_seq=None, invalidated_in_round=False)
        b.update(kw)
        return b

    def _obs(self, devices, rnd=1, receipts=(), intents=(), gates=()):
        """手搭一份独立采集读数（伪造构造专用：它要与快照对不上）。"""
        return {'round': rnd, 'devices': list(devices),
                'receipts': list(receipts), 'intents': list(intents),
                'gate_decisions': list(gates)}

    def test_forged_facts_hiding_a_live_good_queue_is_red(self):
        # 伪造一：快照隐去实际存在的好队列（独立采集里那条旧凭据还活着）。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(
                    self._dev('dev-a', enqueue=True, invalidated=True,
                              reason='queue-lost', queue_lost=True, seq=1),
                    self._dev('dev-b', enqueue=False)),
                 'observed': self._obs(['dev-a', 'dev-b'], receipts=[
                     self._rec('r-dev-a', 'dev-a', invalidated=True,
                               invalidated_reason='queue-lost',
                               queue_lost=True, invalidation_seq=1,
                               invalidated_in_round=True),
                     self._rec('r-dev-b', 'dev-b')])},
                {'enqueue_receipts': [
                    {'device': 'dev-a', 't_enqueue': 1, 'proves': 'enqueue_only',
                     'invalidated': True, 'invalidated_reason': 'queue-lost',
                     'queue_lost': True},
                    {'device': 'dev-b', 't_enqueue': 2,
                     'proves': 'enqueue_only'}]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                sender_state='stored',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(report, '（隐去好队列）', 'DW05-MUT-K23')

    def test_forged_facts_inventing_a_good_queue_is_red(self):
        # 伪造二：杜撰一个没有凭据的好队列。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(self._dev('dev-z', enqueue=True)),
                 'observed': self._obs(['dev-z'])},
                {}, 'undelivered_queue_ok', 'resumed_original_queue')
            self._assert_red_on(report, '（杜撰好队列）', 'DW05-MUT-K24')

    def test_forged_facts_swapping_revocation_for_queue_loss_is_red(self):
        # 伪造三：用另一台设备的撤绑失效替代本该处理的丢失记录。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(
                    self._dev('dev-b', enqueue=True, invalidated=True,
                              reason='queue-lost', queue_lost=True, seq=1)),
                 'observed': self._obs(['dev-b'], receipts=[
                     self._rec('r-dev-b', 'dev-b', invalidated=True,
                               invalidated_reason='binding-revoked',
                               invalidated_in_round=True)])},
                {'enqueue_receipts': [
                    {'device': 'dev-b', 't_enqueue': 2, 'proves': 'enqueue_only',
                     'invalidated': True,
                     'invalidated_reason': 'binding-revoked'}]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(report, '（拿别的原因的失效替代丢失记录）',
                                'DW05-MUT-K25')

    def test_facts_without_independent_observation_is_red(self):
        # 只给快照、不给独立采集 → 单凭它复算仍是自证。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False)
            rows[2].update(branch_facts=self._facts(
                self._dev('dev-a', enqueue=True)),
                reconcile_outcome='undelivered_queue_ok',
                reconcile_action='resumed_original_queue')
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '单凭它复算仍是自证', 'DW05-MUT-K26')

    def test_observation_without_facts_is_red(self):
        # 把快照整个省掉反而绿，方向正好反了——现在它也红。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(
                pending_deliveries=[{'device': 'dev-c', 'eligible': True}],
                observed=self._obs(['dev-c'], intents=[
                    {'device': 'dev-c', 'eligible': True}]))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '两份证据缺一不可', 'DW05-MUT-K27')

    def test_round_mismatch_between_facts_and_observation_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(self._dev('dev-a', enqueue=True),
                                             rnd=2),
                 'observed': self._obs(['dev-a'], rnd=1, receipts=[
                     self._rec('r-dev-a', 'dev-a')])},
                {'enqueue_receipts': [{'device': 'dev-a', 't_enqueue': 1,
                                       'proves': 'enqueue_only'}]},
                'undelivered_queue_ok', 'resumed_original_queue',
                sender_state='stored')
            self._assert_red_on(report, '不是同一轮', 'DW05-MUT-K28')

    # —— 乙：三类入参情形分开，两类合法对照转绿 ——
    def test_numeric_zero_one_is_an_illegal_value_not_a_bool(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-c', pending=True, confirmed=0,
                                      eligible=1)),
                {'pending_deliveries': [{'device': 'dev-c', 'confirmed': 0,
                                         'eligible': 1}]},
                'undelivered_pending_intent', 'resumed_pending_delivery')
            self._assert_red_on(
                report, '非法值：设备 dev-c 的 pending_confirmed 是 0',
                'DW05-MUT-K29')

    def test_boolean_invalidation_seq_is_an_illegal_value(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-a', enqueue=True, invalidated=True,
                                      reason='queue-lost', queue_lost=True,
                                      seq=True)),
                {'enqueue_receipts': [
                    {'device': 'dev-a', 't_enqueue': 1, 'proves': 'enqueue_only',
                     'invalidated': True, 'invalidated_reason': 'queue-lost',
                     'queue_lost': True}]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(report, '失效次序是 True（bool）',
                                'DW05-MUT-K30')

    def test_duplicate_device_in_facts_is_an_illegal_value(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-a', enqueue=True),
                            self._dev('dev-a', enqueue=True)),
                {'enqueue_receipts': [{'device': 'dev-a', 't_enqueue': 1,
                                       'proves': 'enqueue_only'}]},
                'undelivered_queue_ok', 'resumed_original_queue',
                sender_state='stored')
            self._assert_red_on(report, '出现多于一次', 'DW05-MUT-K31')

    def test_business_unknown_confirmed_with_s25_is_green(self):
        # 合法对照一：confirmed 是**业务上的未知**，报 S25 → MUST 绿。
        # 🔴 带着快照报 S25 不许比「把快照整个省掉」更容易红——那方向正好反了。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-c', pending=True,
                          confirmed=reconcile.UNKNOWN_LITERAL, eligible=True)
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(**self._three_way(d))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS',
                             f"[DW05-MUT-K32] 业务上的未知被误红: "
                             f"{report['findings']}")

    def test_good_queue_but_gate_denied_is_green(self):
        # 合法对照二：好队列但闸门明确拒绝 → 省略取值并清动作，MUST 绿。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-a', enqueue=True, gate=False)
            rows = _receiver_rows(handoff=False)
            rows[2].update(**self._three_way(d))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS',
                             f"[DW05-MUT-K33] 闸门拒绝那一支被误红: "
                             f"{report['findings']}")

    def test_gate_denied_without_independent_gate_reading_is_red(self):
        # 闸门拒绝也要有独立读数，不能只由快照自称。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False)
            rows[2].update(
                branch_facts=self._facts(
                    self._dev('dev-a', enqueue=True, gate=False)),
                observed=self._obs(['dev-a'], receipts=[
                    self._rec('r-dev-a', 'dev-a')]))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '没有这条明确为假的闸门读数',
                                'DW05-MUT-K34')

    def test_one_eligible_intent_among_many_blocks_s25(self):
        # 混合有资格与无资格意图：只要一份明确合资格就不能进 S25。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            devs = (self._dev('dev-c', pending=True, confirmed=False,
                              eligible=True),
                    self._dev('dev-d', pending=True, confirmed=False,
                              eligible=False))
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(
                reconcile_outcome='undelivered_pending_intent',
                reconcile_action='resumed_pending_delivery',
                **self._three_way(*devs))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS', report['findings'])

    # —— 二：三份账本双向核对。七种伪造 MUST 逐条转红 ——
    def _led(self, rid, device, **kw):
        b = dict(receipt_id=rid, device=device, t_enqueue=1,
                 proves='enqueue_only', created_in_round=False,
                 invalidated=False, invalidated_reason=None, queue_lost=False,
                 invalidation_seq=None)
        b.update(kw)
        return b

    def _same_id_row(self, dev, led, obs_rec, outcome=None, action=None,
                     **over):
        """账本与独立采集给同一条凭据，快照另给一份（同 ID 反证专用）。"""
        rows = _receiver_rows(handoff=False, enqueue=False)
        rows[2].update(reconcile_outcome=outcome, reconcile_action=action,
                       enqueue_receipts=[led],
                       branch_facts=self._facts(dev),
                       observed=self._obs([dev['device']],
                                          receipts=[obs_rec]))
        rows[2].update(**over)
        return rows

    def test_snapshot_flipping_only_the_loss_bit_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            bad = dict(invalidated=True, invalidated_reason='queue-lost',
                       queue_lost=True, invalidation_seq=1)
            d = self._dev('dev-a', enqueue=True, invalidated=True,
                          reason='queue-lost', queue_lost=False, seq=1)
            rows = self._same_id_row(
                d, self._led('r-dev-a', 'dev-a', **bad),
                self._rec('r-dev-a', 'dev-a', invalidated_in_round=True,
                          **bad))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'J-LOSS-FLIP', 'DW05-MUT-K72')

    def test_numeric_zero_does_not_match_strict_false(self):
        # 🔴 账本里的数值 0 与严格的 False「对上」过：bool() 套一遍再比就是这样。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-a', enqueue=True)
            rows = self._same_id_row(
                d, self._led('r-dev-a', 'dev-a', queue_lost=0),
                self._rec('r-dev-a', 'dev-a', queue_lost=False),
                'undelivered_queue_ok', 'resumed_original_queue',
                **{'handoff_receipt': None})
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'J-TYPE', 'DW05-MUT-K73')

    def test_snapshot_hiding_a_revoked_old_receipt_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rev = dict(invalidated=True, invalidated_reason='binding-revoked',
                       queue_lost=False, invalidation_seq=1)
            d = self._dev('dev-a', enqueue=False)
            rows = self._same_id_row(
                d, self._led('r-dev-a', 'dev-a', **rev),
                self._rec('r-dev-a', 'dev-a', invalidated_in_round=True,
                          **rev))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'J-HIDE-RECEIPT', 'DW05-MUT-K74')

    def test_snapshot_hiding_an_ineligible_intent_is_red(self):
        # 隐藏**不合资格**的意图：它一样是选支要用的事实，不许当它不存在。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            intent = {'device': 'dev-c', 'confirmed': False,
                      'eligible': False}
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(
                branch_facts=self._facts(self._dev('dev-c', pending=False)),
                observed=self._obs(['dev-c'], intents=[dict(intent)]),
                pending_deliveries=[dict(intent)])
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'J-HIDE-INTENT', 'DW05-MUT-K75')

    def test_observed_gate_for_an_alien_device_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            ev = self._three_way(self._dev('dev-a', enqueue=True))
            ev['observed']['gate_decisions'].append({'device': 'dev-zz',
                                                     'allowed': True})
            rows = _receiver_rows(handoff=False, enqueue=True)
            rows[2].update(**ev)
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'J-GATE-ALIEN', 'DW05-MUT-K76')

    def test_irrelevant_gap_does_not_red_another_device(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            good = self._dev('dev-a', enqueue=True, gate=True)
            other = self._dev('dev-c', pending=True, eligible=True)
            other.pop('pending_confirmed')
            rows = _receiver_rows(handoff=False, enqueue=True)
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue',
                           **self._three_way(good, other))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS',
                             f'[DW05-MUT-K77] 无关的缺失位把别台判红了: '
                             f'{report["findings"]}')
            self.assertEqual(reconcile.determined_branch(rows[2]),
                             'undelivered_queue_ok',
                             '[DW05-MUT-K77] 这一支本该已由显式事实定下来')
            self.assertEqual(reconcile.gap_slots(rows[2]), [],
                             '[DW05-MUT-K77] 已定下来的那一支底下还留着不适用位')

    def test_undecidable_row_reports_evidence_shortfall(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-a', enqueue=True, gate=True)
            d.pop('queue_lost')
            rows = _receiver_rows(handoff=False, enqueue=True)
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue',
                           **self._three_way(d))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'GAP-UNDECIDED', 'DW05-MUT-K78')
            self.assertIn('dev-a.queue_lost',
                          reconcile.undecided_slots(rows[2]),
                          '[DW05-MUT-K78] 没点名是哪一位撑开的结论')

    def test_gap_decision_is_linear_not_capped_by_slot_count(self):
        # 位数阈值取消了：十几位缺失也照常按位判，不再「超过就一刀切」。
        devs = []
        for i in range(8):
            d = self._dev(f'dev-{i}', pending=True)
            d.pop('pending_confirmed')
            d.pop('device_eligible')
            devs.append(d)
        row = {'branch_facts': self._facts(*devs)}
        slots = reconcile.gap_slots(row)
        self.assertGreater(len(slots), 12,
                           '[DW05-MUT-K79] 这个构造本该超过旧阈值')
        span, _matters = reconcile.slot_readings(row)
        self.assertNotIn('<缺失位过多，保守判要紧>', span,
                         '[DW05-MUT-K79] 还在用位数阈值兜底')
        # 🔴 八台设备各缺两位时，**没有哪一位单独**能定下结论，但整行仍然定不
        #    下来（S24 与省略取值都可达）。这时 MUST 照样报证据不足并点名全部位。
        self.assertEqual(span, {'undelivered_pending_intent', None},
                         f'[DW05-MUT-K79] 可达分支算错了: {span}')
        named = reconcile.undecided_slots(row)
        self.assertEqual(len(named), len(slots),
                         f'[DW05-MUT-K79] 没把参与的缺失位全点出来: {named}')

    CODE_EXPECTED_COUNT = {'J-INTENT-TYPE': 2, 'J-ROUND-FLAG': 2}
    CODE_SIDES = {'J-INTENT-TYPE': ('账本', '独立采集'),
                  'J-ROUND-FLAG': ('账本', '独立采集')}

    CODE_RESPONSIBILITY = {
        'J-FAKE-BAD': 'check_branch_facts',
        'J-UNALIGNED': 'check_evidence_join',
        'J-TYPE': 'check_evidence_join',
        'J-LOSS-FLIP': 'check_evidence_join',
        'J-HIDE-RECEIPT': 'check_evidence_join',
        'J-CLAIM-NOENQ': 'check_evidence_join',
        'J-HIDE-INTENT': 'check_evidence_join',
        'J-INTENT-FIELD': 'check_evidence_join',
        'J-GATE-ALIEN': 'check_evidence_join',
        'J-INTENT-TYPE': 'check_evidence_join',
        'J-ALIEN-RECEIPT': 'check_evidence_join',
        'J-ROUND-FLAG': 'check_evidence_join',
        'GAP-CONFIRMED': 'check_branch_facts',
        'GAP-ELIGIBLE': 'check_branch_facts',
        'GAP-UNDECIDED': 'check_branch_facts_complete',
        'S24-TRIGGER': 'reconcile',
        'SEQ-RUN': 'check_branch_facts',
        'SEQ-MISSING': 'check_branch_facts',
    }

    @staticmethod
    def _code_sites():
        """静态取出每个码写在哪个函数的哪一行（只认**字符串字面量**里的码）。

        🔴 写进注释的码在这里取不到——注释不是判据，`ast` 只收字面量。
        """
        import ast as _ast
        import re as _re
        src = Path(reconcile.__file__).read_text(encoding='utf-8')
        pat = _re.compile(r'\[([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+)\]')
        sites = {}
        for fn in _ast.walk(_ast.parse(src)):
            if not isinstance(fn, _ast.FunctionDef):
                continue
            for node in _ast.walk(fn):
                if isinstance(node, _ast.Constant) and \
                        isinstance(node.value, str):
                    for code in pat.findall(node.value):
                        sites.setdefault(code, []).append(
                            (fn.name, node.lineno))
        return sites

    def _code_counts(self, report):
        import re as _re
        from collections import Counter as _C
        pat = _re.compile(r'\[([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+)\]')
        got = _C()
        for f in report['findings']:
            got.update(pat.findall(f['detail']))
        return got

    def _codes_in(self, report):
        import re as _re
        pat = _re.compile(r'\[([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+)\]')
        got = set()
        for f in report['findings']:
            got.update(pat.findall(f['detail']))
        return got

    def test_assertion_codes_bind_to_a_single_responsible_site(self):
        # 静态那一半：每个登记的码 MUST 恰好出现一次，且 MUST 落在登记的函数里。
        sites = self._code_sites()
        for code, func in sorted(self.CODE_RESPONSIBILITY.items()):
            where = sites.get(code) or []
            self.assertEqual(
                len(where), 1,
                f'[DW05-MUT-K80] 码 {code} 在源码里出现 {len(where)} 次: {where}')
            self.assertEqual(
                where[0][0], func,
                f'[DW05-MUT-K80] 码 {code} 落在 {where[0][0]}，登记的责任位置是 '
                f'{func}——**交换两码**就会在这里露馅')
        extra = sorted(set(sites) - set(self.CODE_RESPONSIBILITY))
        self.assertEqual(extra, [],
                         f'[DW05-MUT-K80] 有码没登记责任位置: {extra}')

    def _single_code_rows(self, code):
        """每个码配一个**只触发它**的夹具。返回 (sender_state, rows)。"""
        bad = dict(invalidated=True, invalidated_reason='queue-lost',
                   queue_lost=True, invalidation_seq=1)
        if code == 'J-LOSS-FLIP':
            d = self._dev('dev-a', enqueue=True, invalidated=True,
                          reason='queue-lost', queue_lost=False, seq=1)
            return 'accepted', self._same_id_row(
                d, self._led('r-dev-a', 'dev-a', **bad),
                self._rec('r-dev-a', 'dev-a', invalidated_in_round=True,
                          **bad), 'undelivered_queue_lost',
                'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
        if code == 'J-TYPE':
            d = self._dev('dev-a', enqueue=True, gate=True)
            return 'stored', self._same_id_row(
                d, self._led('r-dev-a', 'dev-a', queue_lost=0),
                self._rec('r-dev-a', 'dev-a', queue_lost=False),
                'undelivered_queue_ok', 'resumed_original_queue')
        if code == 'J-HIDE-RECEIPT':
            rev = dict(invalidated=True, invalidated_reason='binding-revoked',
                       queue_lost=False, invalidation_seq=1)
            return 'accepted', self._same_id_row(
                self._dev('dev-a', enqueue=False),
                self._led('r-dev-a', 'dev-a', **rev),
                self._rec('r-dev-a', 'dev-a', invalidated_in_round=True,
                          **rev))
        if code == 'J-CLAIM-NOENQ':
            # 那几位与凭据**对得上**，只有 has_enqueue 记成了假：这样触发的
            # 只有「引用了凭据却说没有入队记录」这一条。
            d = self._dev('dev-a', enqueue=False, invalidated=True,
                          reason='binding-revoked', seq=1,
                          receipt_id='r-dev-a')
            return 'accepted', self._same_id_row(
                d, self._led('r-dev-a', 'dev-a',
                             invalidated=True,
                             invalidated_reason='binding-revoked',
                             invalidation_seq=1),
                self._rec('r-dev-a', 'dev-a', invalidated=True,
                          invalidated_reason='binding-revoked',
                          invalidation_seq=1, invalidated_in_round=True))
        if code == 'J-HIDE-INTENT':
            intent = {'device': 'dev-c', 'confirmed': False,
                      'eligible': False}
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(
                branch_facts=self._facts(self._dev('dev-c', pending=False)),
                observed=self._obs(['dev-c'], intents=[dict(intent)]),
                pending_deliveries=[dict(intent)])
            return 'accepted', rows
        if code == 'J-INTENT-FIELD':
            d = self._dev('dev-c', pending=True, confirmed=False,
                          eligible=False)
            ev = self._three_way(d)
            ev['branch_facts']['devices'][0]['device_eligible'] = True
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(**ev)
            return 'accepted', rows
        if code in ('SEQ-RUN', 'SEQ-MISSING'):
            # 🔴 这两条与「缺凭据 ID」那条共用过同一句散文（「失效次序」四个字），
            #    撤掉其中一条再把同一句塞进另一条的提示里就能冒领——所以各自发码，
            #    各配一个**只触发它**的夹具。
            d = self._dev('dev-a', enqueue=True, invalidated=True,
                          reason='queue-lost', queue_lost=True,
                          seq=(7 if code == 'SEQ-RUN' else None))
            ev = self._three_way(d)
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(
                reconcile_outcome='undelivered_queue_lost',
                reconcile_action='invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False}, **ev)
            return 'accepted', rows
        if code == 'J-ALIEN-RECEIPT':
            good = self._dev('dev-a', enqueue=True, gate=True)
            thief = self._dev('dev-b', enqueue=False, receipt_id='r-dev-a')
            ev = self._three_way(good)
            ev['branch_facts']['devices'].append(thief)
            ev['observed']['devices'].append('dev-b')
            rows = _receiver_rows(handoff=False, enqueue=True)
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue', **ev)
            return 'stored', rows
        if code == 'J-ROUND-FLAG':
            ev = self._three_way(self._dev('dev-a', enqueue=True, gate=True))
            for rec in ev['enqueue_receipts'] + ev['observed']['receipts']:
                rec.pop('created_in_round', None)
            rows = _receiver_rows(handoff=False, enqueue=True)
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue', **ev)
            return 'stored', rows
        if code == 'J-INTENT-TYPE':
            # 三处都写成数值 0：两处比对相等（不触发字段不一致那条），
            # 只有「意图字段 MUST 是严格布尔」这一条码。
            d = self._dev('dev-c', pending=True, confirmed=0, eligible=True)
            ev = self._three_way(d)
            for it in ev['pending_deliveries'] + ev['observed']['intents']:
                it['confirmed'] = 0
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(**ev)
            return 'accepted', rows
        if code == 'J-GATE-ALIEN':
            ev = self._three_way(self._dev('dev-a', enqueue=True))
            ev['observed']['gate_decisions'].append({'device': 'dev-zz',
                                                     'allowed': True})
            rows = _receiver_rows(handoff=False, enqueue=True)
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue', **ev)
            return 'stored', rows
        if code == 'J-UNALIGNED':
            d = self._dev('dev-a', enqueue=True, gate=True)
            rows = _receiver_rows(handoff=False, enqueue=True)
            rows[2].update(
                reconcile_outcome='undelivered_queue_ok',
                reconcile_action='resumed_original_queue',
                enqueue_receipts=[self._led('r-new', 'dev-a',
                                            created_in_round=True)],
                branch_facts=self._facts(d),
                observed=self._obs(['dev-a'],
                                   receipts=[self._rec('r-new', 'dev-a',
                                                       created_in_round=True)],
                                   gates=[{'device': 'dev-a',
                                           'allowed': True}]))
            return 'stored', rows
        if code == 'J-FAKE-BAD':
            # 🔴 这一条是**只有快照、没有独立采集**那种行的兜底（三份对账在那种行
            #    上整段跳过）。所以它的隔离夹具**故意不带** observed：带了就会先
            #    被逐字段严格比对那一条（J-LOSS-FLIP）逮住，隔离不出它自己。
            return 'accepted', self._misreport_rows(
                {'branch_facts': self._facts(
                    self._dev('dev-a', enqueue=True, invalidated=True,
                              reason='queue-lost', queue_lost=True, seq=1))},
                {'enqueue_receipts': [
                    {'device': 'dev-a', 't_enqueue': 1,
                     'proves': 'enqueue_only', 'invalidated': True,
                     'invalidated_reason': 'binding-revoked'}]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
        if code in ('GAP-CONFIRMED', 'GAP-ELIGIBLE', 'GAP-UNDECIDED'):
            # 🔴 三份都按**同一份**事实造（缺的那一位三处都缺），并且**省略取值**
            #    ——这样触发的只有缺口那一条，不会连带触发 S24 的触发键那一条。
            drop = {'GAP-CONFIRMED': 'pending_confirmed',
                    'GAP-ELIGIBLE': 'device_eligible',
                    'GAP-UNDECIDED': 'has_pending'}[code]
            d = self._dev('dev-c', pending=True, confirmed=False,
                          eligible=True)
            d.pop(drop)
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(**self._three_way(d))
            return 'accepted', rows
        if code == 'S24-TRIGGER':
            # 三处**一致地**把资格记成假（不然会先触发意图字段两处不一致那一条），
            # 却仍报 S24：触发的就只有「S24 的触发键不成立」这一条码。
            sender, rows = self._pending_intent_rows()
            flat = {'device': 'dev-b', 'confirmed': False, 'eligible': False}
            rows[2]['pending_deliveries'] = [dict(flat)]
            rows[2]['observed']['intents'] = [dict(flat)]
            for dev in rows[2]['branch_facts']['devices']:
                dev['device_eligible'] = False
            return sender, rows
        raise AssertionError(f'没有给码 {code} 配夹具')

    def test_each_code_has_a_fixture_that_triggers_only_it(self):
        # 运行时那一半：每个码配一个**只触发它**的夹具。撤掉目标保护 → 码没了；
        # 交换两码 → 这个夹具改触发别的码。两种都在这里红。
        for code in sorted(self.CODE_RESPONSIBILITY):
            with tempfile.TemporaryDirectory(prefix='dw05-code-') as tmp:
                sender, rows = self._single_code_rows(code)
                sender_rows = sender if isinstance(sender, list) \
                    else _sender_rows(state=sender)
                report = reconcile.reconcile(
                    _write_jsonl(Path(tmp) / 's.jsonl', sender_rows),
                    _write_jsonl(Path(tmp) / 'r.jsonl', rows))
                got = self._codes_in(report)
                # 🔴 GAP-UNDECIDED 是**上位码**：缺某一位要紧，这一行当然也定不
                #    下来，两者是同一件事的粗细两档，允许同时出现；除它以外
                #    MUST 只有目标那一个码。
                rollup = {'GAP-UNDECIDED'} if code in (
                    'GAP-CONFIRMED', 'GAP-ELIGIBLE') else set()
                self.assertIn(
                    code, got,
                    f'[DW05-MUT-K81] 码 {code} 的夹具压根没触发它（触发的是 '
                    f'{sorted(got)}）——撤掉这条保护就在这里露馅')
                self.assertEqual(
                    got - rollup, {code},
                    f'[DW05-MUT-K81] 码 {code} 的夹具触发的码是 {sorted(got)}，'
                    f'MUST 只有它自己——与别的码交换就在这里露馅')
                # 🔴 还要核**次数**：运行时拼出来的重复码在「集合」里看不出来，
                #    只有数出现了几次才露馅。
                sides = self.CODE_SIDES.get(code)
                if sides:
                    per_side = {
                        side: sum(1 for f in report['findings']
                                  if f'[{code}]' in f['detail']
                                  and side in f['detail'])
                        for side in sides}
                    self.assertEqual(
                        per_side, {side: 1 for side in sides},
                        f'[DW05-MUT-K105] 码 {code} 的两侧读数不是各一条: '
                        f'{per_side}——把两侧都标成同一个来源、或重复遍历同一侧，'
                        f'次数不变但来源对不上')
                want_n = self.CODE_EXPECTED_COUNT.get(code, 1)
                self.assertEqual(
                    self._code_counts(report).get(code), want_n,
                    f'[DW05-MUT-K81] 码 {code} 在 findings 里出现 '
                    f'{self._code_counts(report).get(code)} 次，这个夹具下 MUST '
                    f'恰好 {want_n} 次——运行时拼出来的重复码在集合里看不出来，'
                    f'只有数次数才露馅')

    @staticmethod
    def _load_runner():
        import importlib.util as _ilu
        path = Path(__file__).resolve().parent / 'mutations' / 'run_mutations.py'
        spec = _ilu.spec_from_file_location('dw05_run_mutations', path)
        mod = _ilu.module_from_spec(spec)
        spec.loader.exec_module(mod)
        return mod

    def test_error_declared_is_a_registration_not_an_escape_hatch(self):
        run = self._load_runner()
        tid = 'pkg.mod.Case.test_target'
        decl = {'exc': 'TypeError', 'test_id': tid,
                'frame': 'harness/dw05_reconcile.py',
                'frame_func': '_reason_text'}
        dig = {'before': 'aaa', 'after': 'bbb'}

        def rec(**over):
            base = {'kind': 'error', 'id': tid, 'short': 'test_target',
                    'exc_type': 'TypeError', 'exc_str': 'boom',
                    'chained': False,
                    'innermost': {'file': 'harness/dw05_reconcile.py',
                                  'func': '_reason_text', 'line': 1},
                    'frames': [{'file': 'harness/dw05_reconcile.py',
                                'func': '_reason_text', 'line': 1}],
                    'text': 'TypeError: boom'}
            base.update(over)
            # 事件列表要带上它自己：登记这一档要求**恰好一条**事件。
            return {'test_target': {'full': base['id'],
                                    'body': base['text'].splitlines(),
                                    'struct': base, 'events': [base]}}

        verdict, why, _ = run.judge('K', 'test_target', 'TypeError', {},
                                    rec(), dig, 0, expect_error=decl)
        self.assertEqual(verdict, 'ERROR_DECLARED',
                         f'[DW05-MUT-K82] 登记齐全却没给这一档: {why}')

        cases = (
            ('同类包装异常', rec(chained=True), '被包过'),
            ('最内抛出点换了文件',
             rec(innermost={'file': 'harness/dw05_declared.py',
                            'func': '_reason_text', 'line': 1}), '换个文件'),
            ('同文件换了函数',
             rec(innermost={'file': 'harness/dw05_reconcile.py',
                            'func': 'check_evidence_join', 'line': 9}),
             '换个函数'),
            ('ValueError 多行消息伪装尾行',
             rec(exc_type='ValueError',
                 exc_str='第一行\nTypeError: 冒充的尾行',
                 text='ValueError: 第一行\nTypeError: 冒充的尾行'),
             '真实异常类型'),
            ('用例 id 对不上', rec(id='pkg.mod.Case.test_other'), '用例 id'),
        )
        for label, errors, needle in cases:
            with self.subTest(case=label):
                verdict, why, _ = run.judge('K', 'test_target', 'TypeError',
                                            {}, errors, dig, 0,
                                            expect_error=decl)
                self.assertEqual(
                    verdict, 'FALSE_GREEN',
                    f'[DW05-MUT-K82] {label} 竟然拿到了这一档: {why}')
                self.assertIn(needle, why,
                              f'[DW05-MUT-K82] {label} 被拒的理由不对: {why}')

        # 同一轮里还有别的未登记结果，同样 MUST NOT 给这一档。
        other_fail = {'test_other': {'full': 'pkg.mod.Case.test_other',
                                     'body': ['AssertionError: x'],
                                     'struct': {'frames': []}}}
        verdict, why, _ = run.judge('K', 'test_target', 'TypeError',
                                    other_fail, rec(), dig, 0,
                                    expect_error=decl)
        self.assertEqual(
            verdict, 'FALSE_GREEN',
            f'[DW05-MUT-K82] 目标异常混着别的 FAIL 竟然也拿到这一档: {why}')

    PROBE_SOURCE = "import unittest\n\n\nclass ProbeCases(unittest.TestCase):\n    def test_mixed_subtests(self):\n        for i in range(3):\n            with self.subTest(i=i):\n                if i == 0:\n                    raise ValueError('先抛的这条不许被后面的断言覆盖')\n                self.assertEqual(i, 99)\n\n    @unittest.expectedFailure\n    def test_expected_failure(self):\n        self.assertTrue(False)\n\n    @unittest.expectedFailure\n    def test_unexpected_success(self):\n        self.assertTrue(True)\n"

    def _run_collector(self, source):
        """把一段测试源码写进临时文件，交给 _collect.py 跑，取回结构化结果。"""
        import subprocess as _sp
        collect = Path(__file__).resolve().parent / 'mutations' / '_collect.py'
        with tempfile.TemporaryDirectory(prefix='dw05-collect-') as tmp:
            mod = Path(tmp) / 'test_probe_cases.py'
            mod.write_text(source, encoding='utf-8')
            out = _sp.run([sys.executable, '-B', str(collect), str(mod)],
                          capture_output=True, text=True,
                          env=dict(os.environ, PYTHONDONTWRITEBYTECODE='1'))
        line = [l for l in out.stdout.splitlines()
                if l.startswith('DW05_COLLECT_JSON ')]
        self.assertTrue(line, f'收集器没吐出结构化结果: {out}')
        return json.loads(line[0][len('DW05_COLLECT_JSON '):])

    def test_collector_keeps_every_result_event(self):
        payload = self._run_collector(self.PROBE_SOURCE)
        kinds = [r['kind'] for r in payload['results']]
        mixed = [r for r in payload['results']
                 if r['short'] == 'test_mixed_subtests']
        self.assertEqual(
            len(mixed), 3,
            f'[DW05-MUT-K103] 同一条用例的三个子例结果只收到 {len(mixed)} 条'
            f'——按父 ID 后写覆盖就是这样吞掉先发生的那条: {mixed}')
        self.assertEqual(
            sorted(r['kind'] for r in mixed), ['error', 'fail', 'fail'],
            f'[DW05-MUT-K103] 一 ERROR 两 FAIL 没有如实收下: '
            f'{[r["kind"] for r in mixed]}')
        self.assertEqual(
            [r['exc_type'] for r in mixed if r['kind'] == 'error'],
            ['ValueError'],
            '[DW05-MUT-K103] 先抛的那条 ValueError 没被如实记成 ERROR')
        self.assertIn('expected_failure', kinds,
                      f'[DW05-MUT-K103] 预期失败那一类没采集: {kinds}')
        self.assertIn('unexpected_success', kinds,
                      f'[DW05-MUT-K103] 意外成功那一类没采集: {kinds}')

    def test_mixed_results_cannot_be_a_clean_red(self):
        # 目标用例既有断言失败又有异常时，MUST NOT 记成干净红。
        run = self._load_runner()
        dig = {'before': 'a', 'after': 'b'}
        struct = {'frames': [{'file': 'x', 'func': 'test_target', 'line': 1}]}
        fails = {'test_target': {'full': 'pkg.Case.test_target',
                                 'body': ['AssertionError: 针脚'],
                                 'struct': struct, 'events': []}}
        errors = {'test_target': {'full': 'pkg.Case.test_target',
                                  'body': ['ValueError: 崩了'],
                                  'struct': struct, 'events': []}}
        verdict, why, _ = run.judge('K', 'test_target', '针脚', fails, errors,
                                    dig, 0)
        self.assertEqual(verdict, 'RED_WITH_ERRORS',
                         f'[DW05-MUT-K104] 混着异常却记成了 {verdict}: {why}')
        unexpected = {'__other_results__': {
            'full': '__other_results__', 'body': ['unexpected_success: x'],
            'struct': {'frames': []}, 'events': []}}
        verdict, why, _ = run.judge('K', 'test_target', '针脚', fails,
                                    unexpected, dig, 0)
        self.assertEqual(verdict, 'RED_WITH_ERRORS',
                         f'[DW05-MUT-K104] 意外成功混进来却记成了 {verdict}')

    def test_only_one_side_broken_reports_only_that_side(self):
        # 只坏**单侧**的对照：账本侧写成数值 0、独立采集侧保持严格布尔，
        # 那就 MUST 只有账本那一条——两侧各一的核法要能分得出单侧坏。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-c', pending=True, confirmed=False,
                          eligible=True)
            ev = self._three_way(d)
            ev['pending_deliveries'][0]['confirmed'] = 0
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(**ev)
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            hits = [f['detail'] for f in report['findings']
                    if '[J-INTENT-TYPE]' in f['detail']]
            self.assertEqual(
                len(hits), 1,
                f'[DW05-MUT-K105] 只坏账本一侧却报了 {len(hits)} 条: {hits}')
            self.assertIn('账本', hits[0],
                          f'[DW05-MUT-K105] 报的不是账本那一侧: {hits[0]}')
            self.assertNotIn('独立采集', hits[0],
                             f'[DW05-MUT-K105] 把好的那一侧也报了: {hits[0]}')

    def test_readme_records_the_actual_number_of_codes(self):
        n = len(self.CODE_RESPONSIBILITY)
        readme = (Path(__file__).resolve().parent / 'README.md').read_text(
            encoding='utf-8')
        self.assertIn(f'这 {n} 条判据', readme,
                      f'[DW05-MUT-K106] README 没写明现在是 {n} 条带码判据')

    def test_round_flag_single_side_bad_value_names_the_real_source(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            ev = self._three_way(self._dev('dev-a', enqueue=True, gate=True))
            for rec in ev['enqueue_receipts']:
                rec['created_in_round'] = 0
            rows = _receiver_rows(handoff=False, enqueue=True)
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue', **ev)
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            hits = [f['detail'] for f in report['findings']
                    if '[J-ROUND-FLAG]' in f['detail']]
            self.assertEqual(
                len(hits), 1,
                f'[DW05-MUT-K110] 只坏账本一侧却报了 {len(hits)} 条——'
                f'把采集那一侧的数据源换成账本就会这样: {hits}')
            self.assertIn('来源键 enqueue_receipts', hits[0],
                          f'[DW05-MUT-K110] 没点名实际读取的来源: {hits[0]}')
            self.assertIn('created_in_round 是 0（illegal）', hits[0],
                          f'[DW05-MUT-K110] 报的不是账本那一侧的实际值: {hits[0]}')
            self.assertNotIn('observed.receipts', hits[0],
                             f'[DW05-MUT-K110] 把好的那一侧也报了: {hits[0]}')

    def test_round_flag_two_sided_findings_name_two_sources(self):
        # 两侧都坏时，两条红的**来源键** MUST 各不相同——标签对、来源也要对。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            ev = self._three_way(self._dev('dev-a', enqueue=True, gate=True))
            for rec in ev['enqueue_receipts'] + ev['observed']['receipts']:
                rec.pop('created_in_round', None)
            rows = _receiver_rows(handoff=False, enqueue=True)
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue', **ev)
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            srcs = sorted(
                'observed.receipts' if 'observed.receipts' in f['detail']
                else 'enqueue_receipts'
                for f in report['findings'] if '[J-ROUND-FLAG]' in f['detail'])
            self.assertEqual(
                srcs, ['enqueue_receipts', 'observed.receipts'],
                f'[DW05-MUT-K110] 两条红的来源键不是各一个: {srcs}')

    def test_gap_slots_name_the_reason_position(self):
        d = self._dev('dev-a', enqueue=True)
        d.pop('enqueue_invalidated')
        d.pop('enqueue_invalidated_reason')
        d.pop('handoff_gate_allowed', None)
        row = {'branch_facts': self._facts(d)}
        named = reconcile.undecided_slots(row)
        self.assertIn('dev-a.enqueue_invalidated_reason', named,
                      f'[DW05-MUT-K111] 撑开结论的位里没点名原因那一位: {named}')
        self.assertIn('dev-a.enqueue_invalidated', named,
                      f'[DW05-MUT-K111] 连失效位都没点名: {named}')
        slots = {k for _i, _n, k, _c in reconcile.gap_slots(row)}
        self.assertIn('enqueue_invalidated_reason', slots,
                      f'[DW05-MUT-K111] gap_slots 里压根没有原因那一位: {slots}')

    def test_runner_writes_a_record_even_when_a_knife_blows_up(self):
        # 🔴 「先生成明确的失败记录再退出，不许先崩」：事件计数那一处原先会在
        # 同名事件上**比较 dict** 而抛 TypeError，崩在落盘之前，那一轮什么都没留下。
        run = self._load_runner()
        struct = {'frames': []}
        fails = {'test_x': {'full': 'p.C.test_x', 'body': [], 'struct': struct,
                            'events': [{'kind': 'fail'}]}}
        errors = {'test_x': {'full': 'p.C.test_x', 'body': [], 'struct': struct,
                             'events': [{'kind': 'error'}, {'kind': 'error'}]}}
        self.assertEqual(run.events_total(fails, errors), 3,
                         '[DW05-MUT-K112] 事件总数算错了')
        self.assertEqual(
            run.events_per_test(fails, errors),
            {'test_x[error]': 2, 'test_x[fail]': 1},
            '[DW05-MUT-K112] 同名事件没有按类别分开记——按元组排序会比到 dict 上')

    def test_second_exception_under_one_parent_is_not_swallowed(self):
        run = self._load_runner()
        tid = 'pkg.mod.Case.test_target'
        decl = {'exc': 'TypeError', 'test_id': tid,
                'frame': 'harness/dw05_reconcile.py',
                'frame_func': '_reason_text'}
        base = {'kind': 'error', 'id': tid, 'short': 'test_target',
                'exc_type': 'TypeError', 'exc_str': 'boom', 'chained': False,
                'innermost': {'file': 'harness/dw05_reconcile.py',
                              'func': '_reason_text', 'line': 1},
                'frames': [{'file': 'harness/dw05_reconcile.py',
                            'func': '_reason_text', 'line': 1}],
                'text': 'TypeError: boom'}
        # 第二条是别处抛的 ValueError，属未登记结果
        second = dict(base, exc_type='ValueError', text='ValueError: 另一条',
                      innermost={'file': 'harness/dw05_declared.py',
                                 'func': 'other', 'line': 2})
        errors = {'test_target': {'full': tid, 'body': ['TypeError: boom'],
                                  'struct': base, 'events': [base, second]}}
        verdict, why, _ = run.judge('K', 'test_target', 'TypeError', {},
                                    errors, {'before': 'a', 'after': 'b'}, 0,
                                    expect_error=decl)
        self.assertEqual(
            verdict, 'FALSE_GREEN',
            f'[DW05-MUT-K113] 同父第二个异常被吞了，仍给了这一档: {why}')
        self.assertIn('第二条属未登记结果', why,
                      f'[DW05-MUT-K113] 拒收的理由不对: {why}')

    def _runner_source_without_table(self):
        """刀子 runner 的源码，**刨掉 K = [...] 那张刀表**。"""
        text = (Path(__file__).resolve().parent / 'mutations'
                / 'run_mutations.py').read_text(encoding='utf-8')
        start = text.index('K = [')
        # 🔴 刀表可能被清空成 `K = []`（那是集成测试给副本做的手脚），
        #    那时找不到独占一行的 `]`——按两种收尾都认，免得这里抛异常。
        end = text.find('\n]\n', start)
        end = (end + 3) if end != -1 else text.index('\n', start) + 1
        return text[:start] + text[end:]

    def _committed(self, rel):
        """取**入仓那一份**文件内容（git show HEAD:…）；取不到就按跳过处理。"""
        import subprocess as _sp
        here = Path(__file__).resolve().parent
        repo = Path(reconcile.__file__).resolve()
        for parent in repo.parents:
            if (parent / '.git').exists():
                repo = parent
                break
        else:
            self.skipTest(f'取不到仓根，核不了入仓那份 {rel}')
        path = f'{here.relative_to(repo).as_posix()}/{rel}'
        out = _sp.run(['git', '-C', str(repo), 'show', f'HEAD:{path}'],
                      capture_output=True, text=True)
        if out.returncode != 0:
            self.skipTest(
                f'_committed：跳过条件＝取不到 HEAD:{path}'
                f'（{out.stderr.strip()[:80]}）')
        return out.stdout

    def test_pregeneration_failure_leaves_a_this_round_record(self):
        run = self._load_runner()
        # 🔴 源码检查 MUST **刨掉刀表**再搜：刀表里存着各把刀的锚点原文，不刨掉的话
        #    「刀把那一行改掉了、而表里那段锚点文本仍在」会让断言照样找得到（自指）。
        src = self._runner_source_without_table()
        self.assertIn('write_run_status(\'in_progress\', phase=\'pregen\')', src,
                      '[DW05-MUT-K120] --write 一开始没写「进行中」状态')
        self.assertIn("write_run_status('failed', phase='pregen'", src,
                      '[DW05-MUT-K120] 预生成失败没写失败状态')
        self.assertIn("'restored_ok': restored_ok", src,
                      '[DW05-MUT-K120] 本轮状态里没有「还原是否全绿」这一栏')
        self.assertIn('and restored_ok) else 1', src,
                      '[DW05-MUT-K120] 恢复那一步没有计入总结果')
        self.assertIn("write_run_status('in_progress', phase='baseline'", src,
                      '[DW05-MUT-K120] 本轮身份没有写在基线之前')
        self.assertIn('REPLACED-NOTE.json', src,
                      '[DW05-MUT-K120] 没有「明确归档上一轮」那一步')

    def test_run_record_on_disk_is_complete(self):
        skips.skip_if_allowed(self, 'SK-01', 'SK-02')
        here = Path(__file__).resolve().parent / 'mutations'
        status = json.loads(
            (here / 'RUN-STATUS.json').read_text(encoding='utf-8'))
        self.assertEqual(
            status['status'], 'complete',
            f'[DW05-MUT-K120] 入仓证据的本轮状态不是 complete: {status}')
        self.assertEqual(
            status.get('knives'),
            len(self._knife_table()),
            f'[DW05-MUT-K120] 状态里的刀数与刀表对不上: {status}')
        self.assertTrue(status.get('run_id'),
                        f'[DW05-MUT-K120] 状态里没有本轮身份 run_id: {status}')
        self.assertIs(status.get('restored_ok'), True,
                      f'[DW05-MUT-K120] 状态里没记「还原之后全绿」: {status}')
        self.assertEqual(status.get('false_greens'), [],
                         f'[DW05-MUT-K120] 本轮有未归档的假绿: {status}')
        man = (here / 'MANIFEST.sha256').read_text(encoding='utf-8')
        self.assertIn(f'# run_id={status["run_id"]}', man,
                      '[DW05-MUT-K120] 清单没带本轮身份——旧清单会被当成本轮的')
        note = json.loads(
            (here / 'REPLACED-NOTE.json').read_text(encoding='utf-8'))
        self.assertIn('git 历史', note.get('where', ''),
                      f'[DW05-MUT-K120] 没有「明确归档上一轮」的留痕: {note}')


    def _knife_table(self):
        run = self._load_runner()
        return run.K

    def test_codes_without_a_dedicated_knife_are_listed_with_reasons(self):
        """判什么见断言。"""
        import re as _re
        run = self._load_runner()
        table = self._knife_table()
        if len(table) < 100:
            self.skipTest(
                'test_codes_without_a_dedicated_knife_are_listed_with_reasons：'
                f'跳过条件＝副本里的刀表被裁成 {len(table)} 把（状态集成测试所为），'
                '不足以量「无专属变异」的集合')
        census = run.code_census()
        measured = list(census['without_knife'])
        here = Path(__file__).resolve().parent / 'mutations'
        ledger = (here / 'NO-DEDICATED-KNIFE.md').read_text(encoding='utf-8')
        listed = sorted(set(_re.findall(r'^\| `(K[0-9a-z]+)` \|', ledger,
                                        _re.M)))
        self.assertEqual(
            measured, listed,
            f'[DW05-MUT-K140] 无专属变异的码与在册那一份对不上：'
            f'实测 {measured}／在册 {listed}')
        self.assertTrue(
            measured,
            '[DW05-MUT-K140] 实测出 0 条无刀——这句话此前两版都被推翻过，'
            '若真是 0 则本条与在册那份 MUST 同步改掉，不许只改文字')
        self.assertEqual(
            census['codes_total'],
            census['with_knife'] + len(measured),
            f'[DW05-MUT-K140] 普查三个数自己对不上: {census}')
        for stale in _re.findall(r'(\d+) 个码', ledger):
            self.fail(f'[DW05-MUT-K140] 在册件里手写了码总数 {stale}——'
                      f'这类数 MUST 由 `--census` 打印，不许写进散文')
        for code in measured:
            row = [ln for ln in ledger.splitlines()
                   if ln.startswith(f'| `{code}` |')]
            self.assertEqual(len(row), 1,
                             f'[DW05-MUT-K140] {code} 在册行不止一条: {row}')
            why = row[0].split('|')[3].strip()
            self.assertGreaterEqual(
                len(why), 30,
                f'[DW05-MUT-K140] {code} 的理由太短、等于没按条论证: {why!r}')

    def test_run_status_fields_are_written_as_specified(self):
        """三件状态判据**分别固定**，而且都不派子进程——所以刀够得着。"""
        run = self._load_runner()
        with tempfile.TemporaryDirectory(prefix='dw05-status-') as tmp:
            run.write_run_status('failed', phase='pregen', detail='坏锚点',
                                 extra={'run_id': 'r-this',
                                        'previous_run_id': 'r-prev'},
                                 where=tmp)
            got = json.loads(
                (Path(tmp) / run.RUN_STATUS_FILE).read_text(encoding='utf-8'))
            self.assertEqual(got.get('previous_run_id'), 'r-prev',
                             f'[DW05-MUT-K120] 状态里没记上一轮: {got}')
            self.assertEqual(
                (got.get('status'), got.get('phase'), got.get('run_id')),
                ('failed', 'pregen', 'r-this'),
                f'[DW05-MUT-K135] 失败态没有如实带上本轮 ID: {got}')
            # 二、恢复结果那一栏
            run.write_run_status('complete', phase='done',
                                 extra={'run_id': 'r-this',
                                        'restored_ok': True}, where=tmp)
            got = json.loads(
                (Path(tmp) / run.RUN_STATUS_FILE).read_text(encoding='utf-8'))
            self.assertIs(got.get('restored_ok'), True,
                          f'[DW05-MUT-K120] 状态里没有「还原之后全绿」: {got}')
            text = run.manifest_text('r-this', ['aa  x', 'bb  y'])
            self.assertTrue(text.startswith('# run_id=r-this\n'),
                            f'[DW05-MUT-K120] 清单首行没带本轮 ID: {text[:40]!r}')

    def test_previous_round_is_snapshotted_before_the_new_one(self):
        """`snapshot_previous_round()` 取的 MUST 是**已知的前一轮**。"""
        run = self._load_runner()
        with tempfile.TemporaryDirectory(prefix='dw05-prev-') as tmp:
            (Path(tmp) / run.RUN_STATUS_FILE).write_text(
                json.dumps({'status': 'complete', 'run_id': 'known-prev'},
                           ensure_ascii=False) + '\n', encoding='utf-8')
            (Path(tmp) / 'MANIFEST.sha256').write_text(
                run.manifest_text('known-prev', ['aa  x']), encoding='utf-8')
            snap = run.snapshot_previous_round(where=tmp)
        self.assertEqual(
            (snap.get('run_id'), snap.get('status'),
             snap.get('manifest_run_id')),
            ('known-prev', 'complete', 'known-prev'),
            f'[DW05-MUT-K134] 快照取的不是那个**已知**的前一轮: {snap}')
        self.assertTrue(snap.get('manifest_sha256'),
                        f'[DW05-MUT-K134] 没记下旧清单的摘要: {snap}')

    def test_completed_state_and_archive_note_come_from_a_real_run(self):
        """跑一轮**真实的** --write（刀表只留一把、很快），核三件状态判据与归档说明。"""
        if os.environ.get('DW05_MUTATION_CHILD'):
            self.skipTest(
                'test_completed_state_and_archive_note_come_from_a_real_run：'
                '跳过条件＝DW05_MUTATION_CHILD 已置（本条自己要跑一轮 '
                'run_mutations，带这个变量时不再派——现行是**单级闸**）')
        import shutil as _sh
        import subprocess as _sp
        here = Path(__file__).resolve().parent
        known_prev = 'known-prev-round-0001'
        with tempfile.TemporaryDirectory(prefix='dw05-state-') as tmp:
            tree = Path(tmp) / 'tests' / 'dw05-acceptance'
            _sh.copytree(here, tree,
                         ignore=_sh.ignore_patterns('__pycache__', '*.pyc'))
            runner = tree / 'mutations' / 'run_mutations.py'
            text = runner.read_text(encoding='utf-8')
            end = text.index('\n]\n', text.index('K = [')) + 3
            runner.write_text(text[:end] + '\nK = K[:1]\n' + text[end:],
                              encoding='utf-8')
            (tree / 'mutations' / 'RUN-STATUS.json').write_text(
                json.dumps({'status': 'complete', 'phase': 'done',
                            'run_id': known_prev, 'restored_ok': True,
                            'false_greens': []},
                           ensure_ascii=False, indent=2) + '\n',
                encoding='utf-8')
            out = _sp.run([sys.executable, '-B', str(runner), '--write'],
                          capture_output=True, text=True, timeout=900,
                          env=dict(os.environ, PYTHONDONTWRITEBYTECODE='1',
                                   DW05_MUTATION_CHILD='2',
                                   DW05_REPO_ROOT=str(here.parents[1])))
            status = json.loads((tree / 'mutations' / 'RUN-STATUS.json')
                                .read_text(encoding='utf-8'))
            note = json.loads((tree / 'mutations' / 'REPLACED-NOTE.json')
                              .read_text(encoding='utf-8'))
            man = (tree / 'mutations' / 'MANIFEST.sha256').read_text(
                encoding='utf-8')
        self.assertEqual(out.returncode, 0,
                         f'[DW05-MUT-K120] 只留一把刀的那一轮本该跑成: {out}')
        self.assertEqual(status.get('status'), 'complete',
                         f'[DW05-MUT-K120] 跑完却不是 complete: {status}')
        self.assertTrue(status.get('run_id'),
                        f'[DW05-MUT-K120] 本轮状态没有 run_id: {status}')
        self.assertNotEqual(status.get('run_id'), known_prev,
                            f'[DW05-MUT-K120] 本轮沿用了上一轮的 ID: {status}')
        self.assertIs(status.get('restored_ok'), True,
                      f'[DW05-MUT-K120] 状态里没记「还原之后全绿」: {status}')
        self.assertTrue(
            man.startswith(f'# run_id={status["run_id"]}'),
            f'[DW05-MUT-K120] 清单首行没带本轮 ID: {man.splitlines()[:1]}')
        self.assertEqual(
            status.get('previous_run_id'), known_prev,
            f'[DW05-MUT-K134] 状态里的上一轮不是那个**已知**的前轮: {status}')
        self.assertEqual(
            note.get('replaced_run_id'), known_prev,
            f'[DW05-MUT-K134] 归档说明没指向那个**已知**的前轮: {note}')
        self.assertEqual(note.get('this_run_id'), status.get('run_id'),
                         f'[DW05-MUT-K134] 归档说明不是本轮写的: {note}')

    def test_pregeneration_failure_path_writes_and_clears(self):
        if os.environ.get('DW05_MUTATION_CHILD'):
            self.skipTest(
                'test_pregeneration_failure_path_writes_and_clears：'
                '跳过条件＝DW05_MUTATION_CHILD 已置（现行**单级闸**：带这个变量'
                '就不再派子进程，否则会无限递归）')
        import shutil as _sh
        import subprocess as _sp
        here = Path(__file__).resolve().parent
        with tempfile.TemporaryDirectory(prefix='dw05-pregen-') as tmp:
            tree = Path(tmp) / 'tests' / 'dw05-acceptance'
            _sh.copytree(here, tree,
                         ignore=_sh.ignore_patterns('__pycache__', '*.pyc'))
            runner = tree / 'mutations' / 'run_mutations.py'
            text = runner.read_text(encoding='utf-8')
            text = text.replace(
                "K = [\n",
                "K = [\n ('KBAD 坏锚点', REC, '这段源码里压根没有',\n"
                "  '也不会有', 'test_nothing', 'x'),\n", 1)
            runner.write_text(text, encoding='utf-8')
            (tree / 'mutations' / 'out').mkdir(exist_ok=True)  # 逐刀输出不进本仓，目录可能不在
            (tree / 'mutations' / 'out' / 'STALE.txt').write_text(
                '上一轮残留', encoding='utf-8')
            out = _sp.run([sys.executable, '-B', str(runner), '--write'],
                          capture_output=True, text=True, timeout=600,
                          env=dict(os.environ, PYTHONDONTWRITEBYTECODE='1',
                                   DW05_MUTATION_CHILD='2',
                                   # 副本在仓外，产品源码对照要知道仓根在哪
                                   DW05_REPO_ROOT=str(here.parents[1])))
            status = json.loads(
                (tree / 'mutations' / 'RUN-STATUS.json').read_text(
                    encoding='utf-8'))
            self.assertEqual(
                (out.returncode, status['status'], status['phase']),
                (2, 'failed', 'pregen'),
                f'[DW05-MUT-K121] 预生成失败没留下本轮失败记录: {status}／{out}')
            self.assertIn('anchor count', status['detail'],
                          f'[DW05-MUT-K121] 失败记录里没写明原因: {status}')
            self.assertTrue(
                status.get('run_id'),
                f'[DW05-MUT-K135] 预生成失败的状态里没有本轮 run_id: {status}')
            self.assertNotIn('run_id_dropped', status,
                             f'[DW05-MUT-K135] 本轮 ID 被挪到了别的键上: {status}')
            self.assertIn('预生成阶段就失败',
                          (tree / 'mutations' / 'SUMMARY.md').read_text(
                              encoding='utf-8'),
                          '[DW05-MUT-K121] 汇总没写明本轮失败')
            self.assertEqual(
                sorted(p.name for p in (tree / 'mutations' / 'out').iterdir()),
                [],
                '[DW05-MUT-K121] out/ 没被清空——旧记录会被当成这一轮的结果')

    def test_declared_error_requires_exactly_one_event(self):
        # 「恰好等于一条」：人工把事件清空却留着异常结构，MUST NOT 通过。
        run = self._load_runner()
        tid = 'pkg.mod.Case.test_target'
        decl = {'exc': 'TypeError', 'test_id': tid,
                'frame': 'harness/dw05_reconcile.py',
                'frame_func': '_reason_text'}
        base = {'kind': 'error', 'id': tid, 'short': 'test_target',
                'exc_type': 'TypeError', 'exc_str': 'boom', 'chained': False,
                'innermost': {'file': 'harness/dw05_reconcile.py',
                              'func': '_reason_text', 'line': 1},
                'frames': [{'file': 'harness/dw05_reconcile.py',
                            'func': '_reason_text', 'line': 1}],
                'text': 'TypeError: boom'}
        emptied = {'test_target': {'full': tid, 'body': ['TypeError: boom'],
                                   'struct': base, 'events': []}}
        verdict, why, _ = run.judge('K', 'test_target', 'TypeError', {},
                                    emptied, {'before': 'a', 'after': 'b'}, 0,
                                    expect_error=decl)
        self.assertEqual(
            verdict, 'FALSE_GREEN',
            f'[DW05-MUT-K122] 事件被清空却仍给了这一档: {why}')
        self.assertIn('恰好等于一条', why,
                      f'[DW05-MUT-K122] 拒收的理由没写明「等于一条」: {why}')

    def test_runner_summary_does_not_call_declared_errors_clean_reds(self):
        run = self._load_runner()
        text = run.summary_headline(93, 94, 0, 1)
        self.assertIn('干净目标红 93/94', text,
                      '[DW05-MUT-K83] 汇总没把「干净红」与别的档分开说')
        self.assertIn('ERROR_DECLARED **不是**干净红', text,
                      '[DW05-MUT-K83] 汇总没写明这一档不算干净红')

    def test_summary_on_disk_uses_the_same_wording(self):
        skips.skip_if_allowed(self, 'SK-01', 'SK-02')
        on_disk = (Path(__file__).resolve().parent / 'mutations'
                   / 'SUMMARY.md').read_text(encoding='utf-8')
        self.assertIn('干净目标红', on_disk,
                      '[DW05-MUT-K83] 入仓的摘要没用同一句话')

    def _four_device_0011_rows(self, n_pairs=2):
        """判什么见断言。"""
        devs = []
        for i in range(n_pairs):
            a = self._dev(f'dev-a{i}', pending=True, confirmed=False)
            a.pop('device_eligible')
            devs.append(a)
            c = self._dev(f'dev-c{i}', pending=True, eligible=True)
            c.pop('pending_confirmed')
            devs.append(c)
        rows = _receiver_rows(handoff=False, enqueue=False)
        ev = self._three_way(*devs)
        for d in ev['branch_facts']['devices']:
            d.pop('device_eligible', None) if d['device'].startswith('dev-a') \
                else d.pop('pending_confirmed', None)
        rows[2].update(**ev)
        return rows

    def test_two_bit_only_branch_is_not_mistaken_for_decided(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = self._four_device_0011_rows()
            span = reconcile.reachable_branches(rows[2])
            self.assertEqual(
                span, {'undelivered_pending_intent', None},
                f'[DW05-MUT-K91] 省略取值那一支本该可达（要同时翻两位）: {span}')
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'GAP-UNDECIDED', 'DW05-MUT-K91')

    def test_six_bit_variant_of_the_same_construction(self):
        # 六位那一版同样复现过：三对设备、要同时翻三位才到得了省略取值那一支。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = self._four_device_0011_rows(n_pairs=3)
            self.assertEqual(
                reconcile.reachable_branches(rows[2]),
                {'undelivered_pending_intent', None},
                '[DW05-MUT-K92] 六位那一版的可达分支算错了')
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'GAP-UNDECIDED', 'DW05-MUT-K92')

    def test_device_referencing_another_devices_receipt_is_red(self):
        # 可见矛盾之一：**无入队**的设备引用了另一台的好凭据 ID。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            good = self._dev('dev-a', enqueue=True, gate=True)
            thief = self._dev('dev-b', enqueue=False, receipt_id='r-dev-a')
            ev = self._three_way(good)
            ev['branch_facts']['devices'].append(thief)
            ev['observed']['devices'].append('dev-b')
            rows = _receiver_rows(handoff=False, enqueue=True)
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue', **ev)
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'J-ALIEN-RECEIPT', 'DW05-MUT-K93')

    def test_created_in_round_must_be_explicit_on_both_sides(self):
        # 可见矛盾之二：两侧 created_in_round **同缺**、或**同为数值 0**。
        for variant, mutate in (
                ('同缺', lambda r: r.pop('created_in_round', None)),
                ('同为数值 0', lambda r: r.update(created_in_round=0))):
            with self.subTest(variant=variant), \
                    tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
                ev = self._three_way(self._dev('dev-a', enqueue=True,
                                               gate=True))
                for rec in ev['enqueue_receipts'] + ev['observed']['receipts']:
                    mutate(rec)
                rows = _receiver_rows(handoff=False, enqueue=True)
                rows[2].update(reconcile_outcome='undelivered_queue_ok',
                               reconcile_action='resumed_original_queue',
                               **ev)
                report = reconcile.reconcile(
                    _write_jsonl(Path(tmp) / 's.jsonl',
                                 _sender_rows(state='stored')),
                    _write_jsonl(Path(tmp) / 'r.jsonl', rows))
                self._assert_red_on(report, 'J-ROUND-FLAG', 'DW05-MUT-K94')

    @staticmethod
    def _roles_oracle(dev):
        """独立对照：把**所有**缺失位（含原因那一位）无条件展开再算角色集合。

        🔴 这是判据之外的一把尺子：它不管「什么时候才加原因位」那条规则，
        只要原因缺就展开。实现若少展开一位，两者立刻对不上。
        """
        import itertools
        keys = [k for k in reconcile.GAP_BOOL_FIELDS
                if reconcile.classify_bool(dev, k)[0] == reconcile.VAL_MISSING]
        reason_missing = reconcile.classify_reason(dev)[0] == \
            reconcile.VAL_MISSING
        doms = [(False, True)] * len(keys)
        if reason_missing:
            keys = keys + ['enqueue_invalidated_reason']
            doms.append((reconcile.QUEUE_LOST_REASON, reconcile.OTHER_REASON))
        roles = set()
        for combo in itertools.product(*doms) if keys else [()]:
            trial = dict(dev)
            trial.update(dict(zip(keys, combo)))
            roles.add((reconcile.has_good_queue(trial),
                       reconcile.gate_denied_on(trial),
                       reconcile.has_bad_record(trial),
                       reconcile.has_eligible_intent(trial)))
        return roles

    def test_device_roles_match_an_independent_oracle(self):
        import itertools
        fields = ('has_enqueue', 'enqueue_invalidated', 'queue_lost',
                  'has_pending', 'enqueue_invalidated_reason')
        values = {'enqueue_invalidated_reason':
                  (reconcile.QUEUE_LOST_REASON, reconcile.OTHER_REASON, None)}
        bad = []
        for combo in itertools.product(*[values.get(f, (True, False, None))
                                         for f in fields]):
            dev = {'device': 'dev-a', 'pending_confirmed': False,
                   'device_eligible': True, 'handoff_gate_allowed': True}
            for key, val in zip(fields, combo):
                if val is not None:
                    dev[key] = val
            got = reconcile.device_roles(dev)
            want = self._roles_oracle(dev)
            if got != want:
                bad.append((combo, sorted(got), sorted(want)))
        self.assertEqual(len(list(itertools.product(*[(1, 2, 3)] * 5))), 243)
        self.assertEqual(bad, [],
                         f'[DW05-MUT-K100] 实现与独立对照不一致的局部取值 '
                         f'{len(bad)} 种，头一个: {bad[:1]}')

    def test_missing_invalidation_and_reason_still_reaches_s11(self):
        d = self._dev('dev-a', enqueue=True)
        d.pop('enqueue_invalidated')
        d.pop('enqueue_invalidated_reason')
        d.pop('handoff_gate_allowed', None)
        row = {'branch_facts': self._facts(d)}
        span = reconcile.reachable_branches(row)
        self.assertIn('undelivered_queue_lost', span,
                      f'[DW05-MUT-K101] 失效位与原因同时缺时漏列了 S11: {span}')

    def test_device_slot_upper_bound_holds(self):
        # 上界重证：每台设备至多 8 位（7 个布尔位 ＋ 原因位，且原因位只在失效位
        # 为真或也缺时出现），所以至多 2**7 × 2 ＝ 256 种取法。
        bare = {'device': 'dev-a'}
        slots = reconcile._device_slots(bare)
        self.assertEqual(len(slots), 8,
                         f'[DW05-MUT-K102] 全缺时的位数不是 8: '
                         f'{[k for k, _ in slots]}')
        import math
        combos = math.prod(len(d) for _k, d in slots)
        self.assertEqual(combos, 256,
                         f'[DW05-MUT-K102] 全缺时的取法数不是 256: {combos}')
        inval_true = dict(bare, enqueue_invalidated=True)
        self.assertEqual(len(reconcile._device_slots(inval_true)), 7,
                         '[DW05-MUT-K102] 失效位明确为真时该是 7 位')
        inval_false = dict(bare, enqueue_invalidated=False)
        self.assertEqual(len(reconcile._device_slots(inval_false)), 6,
                         '[DW05-MUT-K102] 失效位明确为假时该是 6 位'
                         '（不展开原因）')

    def test_assertion_codes_are_unique(self):
        import re as _re
        src = Path(reconcile.__file__).read_text(encoding='utf-8')
        codes = _re.findall(r'\[([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+)\]', src)
        dupes = sorted({c for c in codes if codes.count(c) > 1})
        self.assertEqual(dupes, [],
                         f'[DW05-MUT-K66] 断言码重复，责任核不清: {dupes}')
        self.assertTrue(codes, '[DW05-MUT-K66] 一个断言码都没有')
        # 那两条**同名短语**的判据现在各自带码，彼此分得开。
        self.assertIn('J-FAKE-BAD', codes)
        self.assertIn('J-UNALIGNED', codes)
        self.assertIn('S24-TRIGGER', codes)

    def test_snapshot_hiding_an_old_bad_receipt_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            bad = dict(invalidated=True, invalidated_reason='queue-lost',
                       queue_lost=True, invalidation_seq=1)
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(self._dev('dev-a',
                                                       enqueue=False)),
                 'observed': self._obs(['dev-a'], receipts=[
                     self._rec('r-dev-a', 'dev-a', invalidated_in_round=True,
                               **bad)])},
                {'enqueue_receipts': [self._led('r-dev-a', 'dev-a', **bad)]},
                None, None)
            self._assert_red_on(report, '隐去坏记录', 'DW05-MUT-K60')

    def test_snapshot_relabelling_a_bad_receipt_as_revoked_is_red(self):
        # 🔴 已有反证却漏过（其二）：同一条旧坏凭据，快照**改称撤绑**再报 S25。
        # 撤绑那一路按 S08 不补队列，于是它靠改口径把自己挪出 S11。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            bad = dict(invalidated=True, invalidated_reason='queue-lost',
                       queue_lost=True, invalidation_seq=1)
            d = self._dev('dev-a', enqueue=True, invalidated=True,
                          reason='binding-revoked', queue_lost=False, seq=1)
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(d),
                 'observed': self._obs(['dev-a'], receipts=[
                     self._rec('r-dev-a', 'dev-a', invalidated_in_round=True,
                               **bad)])},
                {'enqueue_receipts': [self._led('r-dev-a', 'dev-a', **bad)]},
                None, None)
            self._assert_red_on(report, '改称撤绑或说成好队列都算漏过',
                                'DW05-MUT-K61')

    def test_snapshot_hiding_an_eligible_intent_is_red(self):
        # 🔴 已有反证却漏过（其三）：账本与独立采集都有一条合资格意图
        # （confirmed 明确为假、资格明确为真），快照却说没有，并报 S25。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(self._dev('dev-c',
                                                       pending=False)),
                 'observed': self._obs(['dev-c'], intents=[
                     {'device': 'dev-c', 'confirmed': False,
                      'eligible': True}])},
                {'pending_deliveries': [{'device': 'dev-c',
                                         'confirmed': False,
                                         'eligible': True}]},
                None, None)
            self._assert_red_on(report, '隐去合资格意图', 'DW05-MUT-K62')

    def test_duplicate_intent_for_one_device_is_red(self):
        # 同一台设备两条互相矛盾的意图：dict 直接建索引会被尾条覆盖，等于没核。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-c', pending=True, confirmed=False,
                          eligible=True)
            ev = self._three_way(d)
            ev['pending_deliveries'].append({'device': 'dev-c',
                                             'confirmed': True,
                                             'eligible': False})
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(
                reconcile_outcome='undelivered_pending_intent',
                reconcile_action='resumed_pending_delivery', **ev)
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'MUST NOT 由尾条覆盖', 'DW05-MUT-K63')

    def test_duplicate_gate_decision_is_red(self):
        # 同一台设备两条相反的闸门决定，同样不许由尾条覆盖。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-a', enqueue=True, gate=False)
            ev = self._three_way(d)
            ev['observed']['gate_decisions'].append({'device': 'dev-a',
                                                     'allowed': True})
            rows = _receiver_rows(handoff=False, enqueue=True)
            rows[2].update(**ev)
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '闸门决定里设备', 'DW05-MUT-K64')

    def test_intent_field_with_wrong_type_is_red(self):
        # 意图里的 confirmed／eligible MUST 是严格布尔，数值 0／1 是非法值。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-c', pending=True, confirmed=False,
                          eligible=True)
            ev = self._three_way(d)
            ev['pending_deliveries'][0]['confirmed'] = 0
            ev['observed']['intents'][0]['confirmed'] = 0
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(
                reconcile_outcome='undelivered_pending_intent',
                reconcile_action='resumed_pending_delivery', **ev)
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'J-INTENT-TYPE', 'DW05-MUT-K65')

    def test_both_sources_hiding_a_ledger_receipt_is_red(self):
        # 伪造一：两份证据保留设备名却**同时隐去**账本里的旧好凭据，报 S24。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(
                    self._dev('dev-b', enqueue=False),
                    self._dev('dev-c', pending=True, confirmed=False,
                              eligible=True)),
                 'observed': self._obs(['dev-b', 'dev-c'], intents=[
                     {'device': 'dev-c', 'confirmed': False,
                      'eligible': True}])},
                {'enqueue_receipts': [self._led('r-dev-b', 'dev-b')],
                 'pending_deliveries': [{'device': 'dev-c', 'confirmed': False,
                                         'eligible': True}]},
                'undelivered_pending_intent', 'resumed_pending_delivery')
            self._assert_red_on(report, '两份证据一起隐去账本里的旧凭据',
                                'DW05-MUT-K37')

    def test_both_sources_inventing_a_receipt_is_red(self):
        # 伪造二：两份证据**同时虚构**一个无账本依据的好队列。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(self._dev('dev-z', enqueue=True)),
                 'observed': self._obs(['dev-z'], receipts=[
                     self._rec('r-dev-z', 'dev-z')])},
                {}, 'undelivered_queue_ok', 'resumed_original_queue',
                sender_state='stored')
            self._assert_red_on(report, '一起虚构一条没有账本依据的凭据',
                                'DW05-MUT-K38')

    def test_bad_record_without_receipt_id_cannot_match_anything(self):
        # 伪造三：旧坏凭据 ID 缺失时**任意匹配**——现在缺 ID 就不许拿去匹配。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-a', enqueue=True, invalidated=True,
                          reason='queue-lost', queue_lost=True, seq=1)
            d.pop('receipt_id')
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(d),
                 'observed': self._obs(['dev-a'], receipts=[
                     self._rec('r-dev-a', 'dev-a', invalidated=True,
                               invalidated_reason='queue-lost',
                               queue_lost=True, invalidation_seq=1,
                               invalidated_in_round=True)])},
                {'enqueue_receipts': [self._led(
                    'r-dev-a', 'dev-a', invalidated=True,
                    invalidated_reason='queue-lost', queue_lost=True,
                    invalidation_seq=1)]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(report, '缺 ID 时任意匹配正是上一版的漏洞',
                                'DW05-MUT-K39')

    def test_new_in_round_receipt_posing_as_an_old_bad_record_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(
                    self._dev('dev-a', enqueue=True, invalidated=True,
                              reason='queue-lost', queue_lost=True, seq=1,
                              receipt_id='r-new')),
                 'observed': self._obs(['dev-a'], receipts=[
                     self._rec('r-new', 'dev-a', created_in_round=True,
                               invalidated=True,
                               invalidated_reason='queue-lost',
                               queue_lost=True, invalidation_seq=1,
                               invalidated_in_round=True)])},
                {'enqueue_receipts': [self._led(
                    'r-new', 'dev-a', created_in_round=True, invalidated=True,
                    invalidated_reason='queue-lost', queue_lost=True,
                    invalidation_seq=1)]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(report, '当成旧的坏记录', 'DW05-MUT-K40')

    def test_bad_record_not_actually_invalidated_is_red(self):
        # 伪造五：快照说已失效，对齐后的事实里并未实际失效。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(
                    self._dev('dev-a', enqueue=True, invalidated=True,
                              reason='queue-lost', queue_lost=True, seq=1)),
                 'observed': self._obs(['dev-a'], receipts=[
                     self._rec('r-dev-a', 'dev-a', queue_lost=True)])},
                {'enqueue_receipts': [self._led('r-dev-a', 'dev-a',
                                                queue_lost=True)]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(report, '并未实际失效', 'DW05-MUT-K41')

    def test_revocation_with_queue_lost_true_is_a_conflict(self):
        # 伪造六：撤绑配物理丢失为真——这种组合 MUST NOT 当成「队列丢失」坏记录。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(
                    self._dev('dev-a', enqueue=True, invalidated=True,
                              reason='queue-lost', queue_lost=True, seq=1)),
                 'observed': self._obs(['dev-a'], receipts=[
                     self._rec('r-dev-a', 'dev-a', invalidated=True,
                               invalidated_reason='binding-revoked',
                               queue_lost=True, invalidation_seq=1,
                               invalidated_in_round=True)])},
                {'enqueue_receipts': [self._led(
                    'r-dev-a', 'dev-a', invalidated=True,
                    invalidated_reason='binding-revoked', queue_lost=True,
                    invalidation_seq=1)]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(report, '撤绑配物理丢失为真这种组合',
                                'DW05-MUT-K42')

    def test_gate_decision_opposite_on_the_two_sides_is_red(self):
        # 伪造七：闸门两边反向（快照放行、独立采集拒绝）。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(
                    self._dev('dev-a', enqueue=True, gate=True)),
                 'observed': self._obs(['dev-a'],
                                       receipts=[self._rec('r-dev-a', 'dev-a')],
                                       gates=[{'device': 'dev-a',
                                               'allowed': False}])},
                {'enqueue_receipts': [self._led('r-dev-a', 'dev-a')]},
                'undelivered_queue_ok', 'resumed_original_queue',
                sender_state='stored')
            self._assert_red_on(report, '闸门决定两处相反', 'DW05-MUT-K43')

    # —— 三：第四类「语义矛盾」与观察侧取值 ——
    def test_no_enqueue_with_a_bad_record_is_a_semantic_conflict(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-a', enqueue=False, invalidated=True,
                          reason='queue-lost', queue_lost=True, seq=1,
                          receipt_id='r-dev-a')
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(d),
                 'observed': self._obs(['dev-a'], receipts=[
                     self._rec('r-dev-a', 'dev-a', invalidated=True,
                               invalidated_reason='queue-lost',
                               queue_lost=True, invalidation_seq=1,
                               invalidated_in_round=True)])},
                {'enqueue_receipts': [self._led(
                    'r-dev-a', 'dev-a', invalidated=True,
                    invalidated_reason='queue-lost', queue_lost=True,
                    invalidation_seq=1)]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(
                report, '语义矛盾：设备 dev-a 的 has_enqueue 为假，却同时报了一条坏记录',
                'DW05-MUT-K44')

    def test_observed_round_as_bool_is_an_illegal_value(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            obs = self._obs(['dev-a'], rnd=True,
                            receipts=[self._rec('r-dev-a', 'dev-a')])
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(self._dev('dev-a', enqueue=True),
                                             rnd=True),
                 'observed': obs},
                {'enqueue_receipts': [self._led('r-dev-a', 'dev-a')]},
                'undelivered_queue_ok', 'resumed_original_queue',
                sender_state='stored')
            self._assert_red_on(report, '轮次号是 True（bool）', 'DW05-MUT-K45')

    def test_observed_duplicate_device_is_an_illegal_value(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(self._dev('dev-a', enqueue=True)),
                 'observed': self._obs(['dev-a', 'dev-a'], receipts=[
                     self._rec('r-dev-a', 'dev-a')])},
                {'enqueue_receipts': [self._led('r-dev-a', 'dev-a')]},
                'undelivered_queue_ok', 'resumed_original_queue',
                sender_state='stored')
            self._assert_red_on(report, '独立采集的设备全集里', 'DW05-MUT-K46')

    def test_mixed_reasons_with_none_do_not_raise(self):
        # 混合空原因与字符串原先会在 sorted() 上抛 TypeError；现在要变成具名判据失败。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                {'branch_facts': self._facts(
                    self._dev('dev-a', enqueue=True, invalidated=True,
                              reason='queue-lost', queue_lost=True, seq=1)),
                 'observed': self._obs(['dev-a'], receipts=[
                     self._rec('r-dev-a', 'dev-a', invalidated=True,
                               invalidated_reason='binding-revoked'),
                     self._rec('r-2', 'dev-a', invalidated=True)])},
                {'enqueue_receipts': [self._led(
                    'r-dev-a', 'dev-a', invalidated=True,
                    invalidated_reason='binding-revoked')]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self.assertFalse(report['criteria']['reconcile_three_branches'],
                             '[DW05-MUT-K47] 混合空原因应是具名判据失败而非异常')

    def test_one_eligible_plus_one_unknown_reported_as_s24_is_green(self):
        # 反向误红一：一台明确合资格、另一台 unknown，并不改变 S24。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            devs = (self._dev('dev-c', pending=True, confirmed=False,
                              eligible=True),
                    self._dev('dev-d', pending=True, confirmed=False,
                              eligible=reconcile.UNKNOWN_LITERAL))
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(
                reconcile_outcome='undelivered_pending_intent',
                reconcile_action='resumed_pending_delivery',
                **self._three_way(*devs))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS',
                             f"[DW05-MUT-K48] 一台明确合资格时别台的未知被误红: "
                             f"{report['findings']}")

    def test_one_eligible_plus_one_missing_reported_as_s24_is_green(self):
        # 反向误红二：另一台**缺**资格，同样不改变 S24。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d2 = self._dev('dev-d', pending=True, confirmed=False)
            d2.pop('device_eligible')
            devs = (self._dev('dev-c', pending=True, confirmed=False,
                              eligible=True), d2)
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(
                reconcile_outcome='undelivered_pending_intent',
                reconcile_action='resumed_pending_delivery',
                **self._three_way(*devs))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS',
                             f"[DW05-MUT-K49] 一台明确合资格时别台的缺失被误红: "
                             f"{report['findings']}")

    def _missing_fact_row(self, dev, drop, outcome, action, **over):
        """把一台设备上的某一位事实**整个去掉**，三份其余照常对得上。"""
        rows = _receiver_rows(handoff=False, enqueue=False)
        ev = self._three_way(dev)
        for d in ev['branch_facts']['devices']:
            d.pop(drop, None)
        rows[2].update(reconcile_outcome=outcome, reconcile_action=action,
                       **ev)
        rows[2].update(**over)
        return rows

    def test_missing_has_pending_is_an_evidence_gap(self):
        # 边界一：缺 has_pending 原先让那台设备在乐观读法里被**整个跳过**，
        # 缺口压根没进比较。现在它 MUST 红，并写明这一位跨了哪两支。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-c', pending=True, confirmed=False,
                          eligible=True)
            rows = self._missing_fact_row(
                d, 'has_pending', 'undelivered_pending_intent',
                'resumed_pending_delivery')
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '没给 has_pending', 'DW05-MUT-K55')

    def test_missing_queue_lost_is_an_evidence_gap(self):
        # 边界二：缺 queue_lost 原先按**好队列**算（_flag 取不到真），
        # 于是「它也可能已丢」这一半从缺省里漏过去。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-a', enqueue=True)
            rows = self._missing_fact_row(
                d, 'queue_lost', 'undelivered_queue_ok',
                'resumed_original_queue')
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '没给 queue_lost', 'DW05-MUT-K56')

    def test_missing_gate_decision_is_an_evidence_gap(self):
        # 边界三：缺闸门决定原先按**可交接**算，于是「交接」与「闸门拒绝（省略
        # 取值）」两支分不开；缺省 MUST NOT 偏向其中任一支。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-a', enqueue=True, gate='omit')
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue',
                           **self._three_way(d))
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '没给 handoff_gate_allowed',
                                'DW05-MUT-K57')

    def test_missing_invalidation_reason_straddles_two_branches(self):
        # 失效原因缺失：「按队列丢失失效」与「按别的原因失效」分落两支。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            d = self._dev('dev-a', enqueue=True, invalidated=True,
                          reason='queue-lost', seq=1)
            rows = self._missing_fact_row(
                d, 'enqueue_invalidated_reason', 'undelivered_queue_lost',
                'invalidated_and_resupplied',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '标了已失效却没给失效原因',
                                'DW05-MUT-K58')

    def test_all_branch_facts_present_is_green(self):
        # 合法对照：选支相关的事实位**全部显式导出**时 MUST 绿（含闸门那一位）。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False, enqueue=True)
            ev = self._three_way(self._dev('dev-a', enqueue=True, gate=True))
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue', **ev)
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='stored')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS',
                             f"[DW05-MUT-K59] 事实位齐全却被误红: "
                             f"{report['findings']}")

    def test_g1_s11_with_a_good_queue_present_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(
                    self._dev('dev-a', enqueue=True),
                    self._dev('dev-b', enqueue=True, invalidated=True,
                              reason='queue-lost', queue_lost=True, seq=1),
                    self._dev('dev-c', pending=True, confirmed=False,
                              eligible=True)),
                {'enqueue_receipts': [
                    {'device': 'dev-a', 't_enqueue': 1, 'proves': 'enqueue_only'},
                    {'device': 'dev-b', 't_enqueue': 2, 'proves': 'enqueue_only',
                     'invalidated': True, 'invalidated_reason': 'queue-lost',
                     'queue_lost': True}],
                 'pending_deliveries': [{'device': 'dev-c', 'confirmed': False,
                                         'eligible': True}]},
                'undelivered_queue_lost', 'invalidated_and_resupplied',
                sender_state='stored',
                resupply={'msg_id': 'm2', 'idem_key': 'k2',
                          'new_message_id': False})
            self._assert_red_on(report, '好队列优先，S11 只在没有好队列时接手',
                                'DW05-MUT-K21')

    def test_g2_queue_ok_on_a_lost_but_live_record_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = self._misreport(
                tmp,
                self._facts(self._dev('dev-a', enqueue=True, queue_lost=True)),
                {'enqueue_receipts': [
                    {'device': 'dev-a', 't_enqueue': 1, 'proves': 'enqueue_only',
                     'queue_lost': True}]},
                'undelivered_queue_ok', 'resumed_original_queue',
                sender_state='stored')
            self._assert_red_on(report, '按定义是坏记录不是好队列',
                                'DW05-MUT-K22')

    def test_s11_s24_collision_lands_only_on_s11(self):
        # 正面：同时满足两支的那个构造，报成 S11（结果三之二）必须全绿。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            sender, rows = self._collision_rows()
            rows[2].update(reconcile_outcome='undelivered_queue_lost',
                           reconcile_action='invalidated_and_resupplied',
                           resupply={'msg_id': 'm2', 'idem_key': 'k2',
                                     'new_message_id': False})
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS', report['findings'])

    def test_s11_s24_collision_reported_as_s24_is_red(self):
        # 反面：同一个构造报成 S24（结果三之三）必须红，且红在
        # reconcile_three_branches 的优先级那一句上。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            sender, rows = self._collision_rows()
            rows[2].update(reconcile_outcome='undelivered_pending_intent',
                           reconcile_action='resumed_pending_delivery')
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '本该落在结果三之二（S11）上',
                                'DW05-MUT-K10')

    def test_s11_without_queue_lost_record_is_red(self):
        # S11 反过来也要拿得出触发事实：报队列已丢却没有那条记录 → 红。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            sender, rows = self._pending_intent_rows()
            rows[2].update(reconcile_outcome='undelivered_queue_lost',
                           reconcile_action='invalidated_and_resupplied',
                           resupply={'msg_id': 'm2', 'idem_key': 'k2',
                                     'new_message_id': False})
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '却拿不出一条尚待按队列',
                                'DW05-MUT-K12')

    def test_s24_without_resumable_intent_is_red(self):
        # S24 的触发键要真的成立：拿不出 confirmed 假且 eligible 真的意图 → 红。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            sender, rows = self._pending_intent_rows()
            rows[2]['pending_deliveries'] = [
                {'device': 'dev-b', 'confirmed': False, 'eligible': False}]
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, 'S24-TRIGGER', 'DW05-MUT-K11')

    def test_s25_covers_confirmed_intent_invalidated_for_other_reason(self):
        # S25 的剩余补集要覆盖「只剩已确认意图、记录因队列丢失以外的原因失效」
        # （绑定被撤销）：省略 outcome 并清掉动作，必须全绿。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(
                enqueue_receipts=[{'device': 'dev-a', 't_enqueue': 1,
                                   'proves': 'enqueue_only',
                                   'invalidated': True,
                                   'invalidated_reason': 'binding-revoked'}],
                pending_deliveries=[{'device': 'dev-a', 'confirmed': True,
                                     'eligible': False}])
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS', report['findings'])

    def test_pending_intent_resume_passes(self):
        # S02 结果三之三（S24）：续做那一次待投，干净例必须全绿。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            sender, rows = self._pending_intent_rows()
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS', report['findings'])

    def test_pending_intent_with_wrong_action_is_red(self):
        # 动作与结果一一绑死：拿补队列那个动作来交差必须红。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            sender, rows = self._pending_intent_rows()
            rows[2]['reconcile_action'] = 'invalidated_and_resupplied'
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['reconcile_three_branches'])

    def test_pending_intent_must_not_resupply(self):
        # S24：这一支没有可失效的旧入队记录，补队列即红。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            sender, rows = self._pending_intent_rows()
            rows[2]['resupply'] = {'msg_id': 'm2', 'idem_key': 'k2',
                                   'new_message_id': False}
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['reconcile_three_branches'])

    def test_pending_intent_judged_unknown_is_red(self):
        # S20：查询可达且确认未交却判未知，禁止。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            sender, rows = self._pending_intent_rows()
            rows[2]['display_unknown'] = True
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['reconcile_three_branches'])

    def test_nothing_to_do_omits_outcome_and_action(self):
        # S02 结果三之四（S25）：harness 不认它的取值，省略 outcome 并一并
        # 清掉动作；省得干净必须全绿，和 S24 那一支分得开。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False, enqueue=False)
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertEqual(report['verdict'], 'PASS', report['findings'])

    def test_stale_action_without_outcome_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2]['reconcile_action'] = 'resumed_pending_delivery'
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['reconcile_three_branches'])

    def test_unknown_stale_action_without_outcome_is_red(self):
        # S25 的专属读数：留下的动作不在三个已知取值之内（典型是内部结果名
        # 漏进了动作字段），只有「有动作却没有结果取值」这一条能逮住它——
        # 动作与结果绑死那一条只认三个已知动作，对这种值视而不见。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2]['reconcile_action'] = 'handed_on_existing_queue'
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['reconcile_three_branches'])

    def test_result_two_with_any_action_is_red(self):
        # 结果二（与结果一）本该只更新状态：带任何动作即红，含杜撰动作。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[2].update(reconcile_outcome='handoff_found',
                           reconcile_action='bogus_action')
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '本该不做任何动作', 'DW05-MUT-K15')

    def test_result_one_with_bogus_action_is_red(self):
        # 同一对判据的另一半：结果一带杜撰动作同样即红。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[2].update(reconcile_outcome='authority_unreachable',
                           display_unknown=True,
                           reconcile_action='bogus_action')
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['reconcile_three_branches'])

    def test_queue_ok_without_usable_receipt_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False, enqueue=False)
            rows[2].update(reconcile_outcome='undelivered_queue_ok',
                           reconcile_action='resumed_original_queue')
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl',
                             _sender_rows(state='accepted')),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self._assert_red_on(report, '一条好队列都没有', 'DW05-MUT-K16')

    def test_known_action_on_wrong_outcome_is_red(self):
        # 三个动作各自只许出现在它自己那个结果上。这里挑的是「队列已丢配续做
        # 待投」那一对——只有「动作与结果一一绑死」这条判据会把它红在
        # reconcile_three_branches 上（队列已丢那一支另有 queue_loss_resupply
        # 兜着，两者不是同一条判据）。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            sender, rows = self._collision_rows()
            rows[2].update(reconcile_outcome='undelivered_queue_lost',
                           reconcile_action='resumed_pending_delivery',
                           resupply={'msg_id': 'm2', 'idem_key': 'k2',
                                     'new_message_id': False})
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', sender),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            # 单条断言：必须红在 reconcile_three_branches 上、且红点是「一一绑死」
            # 那一句。拆成两条的话，第一条先失败时失败信息里就看不到那一句，
            # 刀子也就锁不住目标判据。
            self.assertTrue(
                report['criteria']['reconcile_three_branches'] is False
                and any(f['criterion'] == 'reconcile_three_branches'
                        and '一一绑死' in f['detail']
                        for f in report['findings']),
                f"[DW05-MUT-K1] 应红在 reconcile_three_branches 的「一一绑死」"
                f"那一句上，实为 {report['criteria']['reconcile_three_branches']}"
                f" / {report['findings']}")

    def test_loss_is_red_on_no_loss(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl',
                             _receiver_rows(n=4)))
            self.assertFalse(report['criteria']['no_loss'])

    def test_given_without_any_credential_is_red_on_no_loss(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows(handoff=False, enqueue=False)
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['no_loss'])

    def test_ghost_message_is_red_on_no_ghost(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows.append({'msg_id': 'mX', 'recipient': 'ou_peer',
                         'idem_key': 'kX', 'device': 'dev-a',
                         'enqueue_receipts': [{'device': 'dev-a',
                                               't_enqueue': 9,
                                               'proves': 'enqueue_only'}],
                         'handoff_receipt': None, 'handoff_attempts': [],
                         'submissions': [], 'late_events': []})
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['no_ghost'])

    def test_key_or_principal_mismatch_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[2]['idem_key'] = 'k2-resent'
            rows[4]['recipient'] = 'ou_other'
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['key_field_set'])

    def _ek(self, i, device='dev-a'):
        return {'recipient': 'ou_peer', 'msg_id': f'm{i}', 'device': device}

    def test_same_key_diff_content_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[1]['submissions'] = [
                {'enqueue_key': self._ek(1), 'content_hash': 'h1',
                 'accepted': True},
                {'enqueue_key': self._ek(1), 'content_hash': 'h1-EVIL',
                 'accepted': True}]
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['same_key_conflict'])

    def test_same_key_same_digest_retry_passes(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[1]['submissions'] = [
                {'enqueue_key': self._ek(1), 'content_hash': 'h1',
                 'accepted': True},
                {'enqueue_key': self._ek(1), 'content_hash': 'h1',
                 'accepted': False}]
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertTrue(report['criteria']['same_key_conflict'])

    def test_digest_in_key_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[1]['submissions'] = [
                {'enqueue_key': dict(self._ek(1), content_hash='h1'),
                 'content_hash': 'h1', 'accepted': True}]
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['key_field_set'])

    def test_late_ack_rollback_is_red(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[2]['late_events'] = [
                {'type': 'ack', 't': 99, 'state_changed': True,
                 'redelivered': False}]
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['late_event_no_rollback'])

    def test_second_handoff_after_ack_refetch_is_red(self):
        # S19：ACK 重取不得引发第二次交接。
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            rows = _receiver_rows()
            rows[2]['handoff_attempts'].append(
                {'device': 'dev-a', 't': 8, 'outcome': 'ack_refetched'})
            rows[2]['handoff_attempts'].append(
                {'device': 'dev-b', 't': 9, 'outcome': 'registered_new'})
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows()),
                _write_jsonl(Path(tmp) / 'r.jsonl', rows))
            self.assertFalse(report['criteria']['ack_recoverable'])

    def test_failed_state_is_red_on_explainable_states(self):
        with tempfile.TemporaryDirectory(prefix='dw05-rec-') as tmp:
            report = reconcile.reconcile(
                _write_jsonl(Path(tmp) / 's.jsonl', _sender_rows(state='failed')),
                _write_jsonl(Path(tmp) / 'r.jsonl', _receiver_rows()))
            self.assertFalse(report['criteria']['explainable_states'])


class GrantLogTests(unittest.TestCase):
    # DL-003-S13–S16、S23 跨区唯一授予。
    def test_clean_grant_log_passes(self):
        self.assertEqual(reconcile.check_grant_log([
            {'task_key': 'repo/change/task-1', 'generation': 1,
             'holder': 'region-a', 'outcome': 'granted', 'side': 'primary-git'},
            {'task_key': 'repo/change/task-1', 'generation': 1,
             'holder': 'region-b', 'outcome': 'receipt_unknown'},
            {'task_key': 'repo/change/task-1', 'generation': 1,
             'holder': 'region-b', 'outcome': 'authoritative_read'},
            {'task_key': 'repo/change/task-1', 'generation': 2,
             'holder': 'region-b', 'outcome': 'submit_rejected',
             'side': 'primary-git', 'reason': 'generation_stale'},
            {'task_key': 'repo/change/task-2', 'generation': 1,
             'holder': 'region-b', 'outcome': 'granted', 'side': 'primary-git'}]),
            [])

    def test_double_grant_is_red(self):
        findings = reconcile.check_grant_log([
            {'task_key': 'repo/change/task-1', 'generation': 1,
             'holder': 'region-a', 'outcome': 'granted', 'side': 'primary-git'},
            {'task_key': 'repo/change/task-1', 'generation': 1,
             'holder': 'region-b', 'outcome': 'granted', 'side': 'primary-git'}])
        self.assertTrue(any('授予成功 2 次' in f for f in findings))

    def test_grant_on_mirror_is_red(self):
        findings = reconcile.check_grant_log([
            {'task_key': 'repo/change/task-1', 'generation': 1,
             'holder': 'region-a', 'outcome': 'granted', 'side': 'mirror'}])
        self.assertTrue(any('S15' in f for f in findings))

    def test_receipt_unknown_retry_is_red(self):
        findings = reconcile.check_grant_log([
            {'task_key': 'repo/change/task-1', 'generation': 1,
             'holder': 'region-a', 'outcome': 'receipt_unknown'},
            {'task_key': 'repo/change/task-1', 'generation': 1,
             'holder': 'region-a', 'outcome': 'retried_atomic_write'}])
        self.assertTrue(any('S23' in f for f in findings))

    def test_receipt_unknown_without_authoritative_read_is_red(self):
        findings = reconcile.check_grant_log([
            {'task_key': 'repo/change/task-1', 'generation': 1,
             'holder': 'region-a', 'outcome': 'receipt_unknown'}])
        self.assertTrue(any('S23' in f for f in findings))

    def test_non_monotonic_generation_is_red(self):
        findings = reconcile.check_grant_log([
            {'task_key': 'repo/change/task-1', 'generation': 2,
             'holder': 'region-b', 'outcome': 'granted', 'side': 'primary-git'},
            {'task_key': 'repo/change/task-1', 'generation': 1,
             'holder': 'region-a', 'outcome': 'submit_rejected',
             'side': 'primary-git', 'reason': 'generation_stale'}])
        self.assertTrue(any('代际非单调' in f for f in findings))


class LogoutInvariantTests(unittest.TestCase):
    def _snapshots(self):
        before = {'t_accept': 1000.0, 'msg_id': 'm-1', 'idem_key': 'k-1',
                  'state': 'accepted'}
        notify = {'t_notify': 1040.0,
                  'notification_text': logout.CANONICAL_TEXT,
                  'state': 'accepted'}
        after = {'sender_state': 'given', 'receiver_msg_id': 'm-1',
                 'receiver_idem_key': 'k-1', 'receiver_copies': 1,
                 'hub_msg_ids': ['m-1']}
        return before, notify, after

    def test_canonical_sequence_passes(self):
        before, notify, after = self._snapshots()
        self.assertEqual(logout.check(before, notify, after)['verdict'], 'PASS')

    def test_late_notification_is_red(self):
        before, notify, after = self._snapshots()
        notify['t_notify'] = before['t_accept'] + 60.5
        self.assertEqual(logout.check(before, notify, after)['verdict'], 'FAIL')

    def test_failed_state_is_red(self):
        before, notify, after = self._snapshots()
        notify['state'] = 'failed'
        self.assertEqual(logout.check(before, notify, after)['verdict'], 'FAIL')

    def test_new_message_id_is_red(self):
        before, notify, after = self._snapshots()
        after['receiver_msg_id'] = 'm-2'
        self.assertEqual(logout.check(before, notify, after)['verdict'], 'FAIL')

    def test_changed_idem_key_is_red(self):
        before, notify, after = self._snapshots()
        after['receiver_idem_key'] = 'k-1-resumed-new'
        self.assertEqual(logout.check(before, notify, after)['verdict'], 'FAIL')

    def test_double_delivery_is_red(self):
        before, notify, after = self._snapshots()
        after['receiver_copies'] = 2
        self.assertEqual(logout.check(before, notify, after)['verdict'], 'FAIL')

    def test_wrong_notification_text_is_red(self):
        before, notify, after = self._snapshots()
        notify['notification_text'] = '投递失败'
        self.assertEqual(logout.check(before, notify, after)['verdict'], 'FAIL')

    def test_multi_session_stop_is_red(self):
        before, notify, after = self._snapshots()
        after['remaining_sessions'] = 1
        after['bridge_running'] = False
        self.assertEqual(logout.check(before, notify, after)['verdict'], 'FAIL')

    def test_multi_session_alive_passes(self):
        before, notify, after = self._snapshots()
        after['remaining_sessions'] = 1
        after['bridge_running'] = True
        self.assertEqual(logout.check(before, notify, after)['verdict'], 'PASS')


class DeclaredAuthzTests(unittest.TestCase):
    # AD-002-S07–S10：两组从同一干净快照独立运行；S14 前提失败判 INVALID。
    def test_two_group_control_passes(self):
        result = declared.run_two_group_control(declared.reference_handle)
        self.assertEqual(result['verdict'], 'PASS', result)
        fixture = result['fixture']
        self.assertNotEqual(fixture['msg_a'], fixture['msg_b'])  # S14
        # S08 两步法：组内各自命中预期键；跨组归一化后一致。
        self.assertEqual(fixture['key_a']['msg_id'], fixture['msg_a'])
        self.assertEqual(fixture['key_b']['msg_id'], fixture['msg_b'])
        self.assertEqual(fixture['normalized_key']['msg_id'], '<MSG>')

    def test_mutant_that_reads_declared_is_red(self):
        result = declared.run_two_group_control(declared.mutant_handle_reads_declared)
        self.assertEqual(result['verdict'], 'FAIL', result)

    def test_s14_premise_failure_is_invalid_not_pass(self):
        # 前提判定件：被污染的键空间 premise_holds 必须为 False；
        # run_two_group_control 自带干净实验室，返回三态且 INVALID 不等于通过。
        key = declared.enqueue_key('ou_peer', 'msg-x', 'dev-aa')
        lab = declared.IsolationLab()
        lab.submit(key, declared.content_digest('x'))
        self.assertFalse(lab.premise_holds(key))
        clean = declared.IsolationLab()
        self.assertTrue(clean.premise_holds(key))
        control = declared.run_two_group_control(declared.reference_handle)
        self.assertIn(control['verdict'], ('PASS', 'FAIL', 'INVALID'))
        self.assertNotEqual(control['verdict'], 'INVALID', control)

    def test_s15_same_key_dedup_and_diff_content(self):
        key = declared.enqueue_key('ou_peer', 'm-1', 'dev-aa')
        lab = declared.IsolationLab()
        digest = declared.content_digest('正文一')
        first = lab.submit(key, digest)
        again = lab.submit(key, digest)
        evil = lab.submit(key, declared.content_digest('正文二'))
        self.assertEqual(first['accepted'], True)
        self.assertEqual(again, {'accepted': False, 'reason': 'duplicate'})
        self.assertEqual(evil, {'accepted': False,
                                'reason': 'same_key_diff_content'})
        self.assertEqual(len(lab.ledger), 1)  # 只入账一行
        self.assertEqual(set(key.keys()),
                         {'recipient', 'msg_id', 'device'})
        other_device = declared.enqueue_key('ou_peer', 'm-1', 'dev-bb')
        self.assertNotEqual(key, other_device)

    def test_s11_unknown_keys_are_negative_only(self):
        results = declared.check_declared_limits()
        self.assertEqual([name for name, ok in results if ok], [])

    def test_s16_log_redaction(self):
        ok, redacted, findings = declared.redact_log_record({
            'declared_text': 'x' * 200, 'open_id': 'ou_abcdef0123456789',
            'token': 'tok', 'device_key': 'pk'})
        self.assertFalse(ok)
        self.assertEqual(len(findings), 3)
        ok2, red2, f2 = declared.redact_log_record({
            'declared_text': '短', 'open_id': 'ou_abc…'})
        self.assertTrue(ok2)
        self.assertEqual(f2, [])
        self.assertIn(declared.TRUNCATED_MARKER, redacted['declared_text'])

    def test_s16_new_shape_fixtures(self):
        # S16 新形状的八条断言，一次跑齐。
        self.assertEqual(declared.check_log_redaction_fixtures(), [])

    def test_s16_effective_config_matches_product_record(self):
        # S16 最后一条 AND 第一层：判据侧按行为探出的配置 MUST 与**外部留档**的
        # 产品配置一致。🔴 期望值来自 product-log-config.json，不是判据件里的
        # 兄弟常量——改判据侧默认值会在这里转红。
        cfg = declared.load_product_log_config()
        eff = declared.probe_effective_config()
        real = [f for f in declared.check_units_match_product()
                if not f.startswith('S16-PREREQ:')]
        self.assertEqual(
            real, [],
            f"[DW05-MUT-K14] 判据侧实际生效的配置与产品留档对不上: "
            f"探出 {eff} / 留档 {cfg['preview_max_codepoints']}码点"
            f"/{cfg['field_max_bytes']}字节 / {real}")

    def test_s16_product_log_exit_reading_is_required_not_assumed(self):
        # S16 最后一条 AND 第二层：产品侧**真实日志出口**的读数。
        # 🔴 没有样本时 MUST 报「前置缺失」，MUST NOT 当成绿——只跑判据侧参考
        # 函数证明不了「产品与判据使用同一份有效配置」。
        findings = declared.check_units_match_product()
        prereq = [f for f in findings if f.startswith('S16-PREREQ:')]
        if declared.load_log_sample() is None:
            self.assertTrue(
                any(declared.LOG_SAMPLE_ENV in f for f in prereq),
                f'[DW05-MUT-K35] 没有产品日志样本时 MUST 报一条点名 '
                f'{declared.LOG_SAMPLE_ENV} 的前置缺失——否则等于把'
                f'「只跑了参考函数」当成了产品侧读数，实为 {prereq}')
        else:
            self.assertEqual(
                [f for f in findings if not f.startswith('S16-PREREQ:')], [],
                f'[DW05-MUT-K35] 产品真实日志样本与留档配置对不上: {findings}')

    def test_s16_log_exit_probe_reads_the_emitted_field(self):
        # 探针确实是从**吐出来的字段**上读的：喂一份露出 8 个码点预览的日志行，
        # 探出的预览上限就是 8（而不是判据侧那个 6）。
        fp = declared.self_stated_fingerprint('v', 'm-1', b'k')
        recs = [{'field': 'intent',
                 'value': 'abcdefgh' + declared.TRUNCATED_MARKER + '#' + fp,
                 'mark': declared.MARK_TRUNCATED, 'fingerprint': fp}]
        got = declared.probe_effective_config_from_log(recs)
        self.assertEqual(got['preview_max_codepoints'], 8)
        self.assertIsNone(declared.probe_effective_config_from_log([]))

    def test_s16_product_config_record_must_stand_on_its_own(self):
        # 留档是期望值的唯一来源，它自己先要站得住：全零 commit、缺符号、缺产品
        # 标记写法、或一个放不下最小遮蔽形态的预算，都 MUST 红。
        base = declared.load_product_log_config()
        self.assertEqual(declared.validate_product_log_config(base), [],
                         '[DW05-MUT-K50] 仓内那份留档自己就不合格')
        import copy
        for mut, needle in (
                (lambda c: c['source'].update(commit='0' * 40), '全零占位'),
                (lambda c: c['source'].update(commit='nope'), '40 位小写十六进制'),
                (lambda c: c['source'].update(symbols=[]), '没列出产品侧符号'),
                (lambda c: c['markers'].pop('truncated'), 'markers.truncated'),
                (lambda c: c.update(preview_max_codepoints=True), '非布尔整数'),
                (lambda c: c.update(field_max_bytes=1), '都放不下'),
                (lambda c: c['product_verification'].update(status='ok'),
                 '显式写成未验证')):
            c = copy.deepcopy(base)
            mut(c)
            found = declared.validate_product_log_config(c)
            self.assertTrue(any(needle in f for f in found),
                            f'[DW05-MUT-K50] 留档里 {needle} 那一项没被逮住: {found}')

    def test_s16_parses_real_product_log_lines_not_only_json(self):
        # 真实日志行**不是 JSON**，且标记写法与判据侧参考实现不同。
        # 直接 json.loads 会抛解析错误；按判据侧常量认标记会一条都认不出来。
        cfg = declared.load_product_log_config()
        m_tr = cfg['markers']['truncated']
        m_ma = cfg['markers']['masked']
        line = (f'ts=2026-12-24T00:00:00Z lvl=info msg=admit '
                f'intent="abcdef{m_tr}" thread_ref="{m_ma}"')
        recs = declared.parse_product_log_lines(line, cfg)
        by_field = {r['field']: r for r in recs}
        self.assertEqual(set(by_field), {'intent', 'thread_ref'},
                         f'[DW05-MUT-K51] 真实 k=v 行没解析出产品字段: {recs}')
        self.assertEqual(by_field['intent']['mark'], declared.MARK_TRUNCATED)
        self.assertEqual(by_field['thread_ref']['mark'], declared.MARK_MASKED)
        # 原始输出要关联得上，便于与产品那一侧对读。
        self.assertEqual(by_field['intent']['raw'], line)
        self.assertEqual(
            declared.parse_product_log_lines(
                line, dict(cfg, markers={'masked': declared.MASKED_MARKER,
                                         'truncated': declared.TRUNCATED_MARKER})),
            [], '[DW05-MUT-K51] 用判据侧标记竟然也认出了产品行')

    def test_s16_product_threshold_boundary_from_real_exit_shape(self):
        # 可控的边界输入：按产品留档的门槛，12 码点应完全遮蔽、13 码点才露六位。
        # 这一对正是在固定基线上从真实 LogSink 捕到的那一对读数的形状。
        cfg = declared.load_product_log_config()
        cap = cfg['preview_max_codepoints']
        mult = cfg['preview_multiple']
        m_tr, m_ma = cfg['markers']['truncated'], cfg['markers']['masked']
        line = (f'intent="{m_ma}"\n'
                f'peer_project="{"x" * cap}{m_tr}"')
        recs = declared.parse_product_log_lines(line, cfg)
        got = declared.probe_effective_config_from_log(recs, cfg=cfg)
        self.assertIsNotNone(
            got, f'[DW05-MUT-K52] 真实行形状没探出生效配置: {recs}')
        self.assertEqual(got['preview_max_codepoints'], cap,
                         f'[DW05-MUT-K52] 从真实行形状探出的预览上限不对: {got}')
        self.assertEqual(cap * mult, 12)
        self.assertEqual(cap * mult + 1, 13)

    def test_s16_product_verification_defaults_to_unverified(self):
        # 没有产品样本时，产品侧验收状态 MUST 显式是「未验证」，不许算绿。
        cfg = declared.load_product_log_config()
        self.assertIsNone(declared.load_log_sample(),
                          '本机没有产品样本，这一条才成立')
        self.assertEqual(cfg['product_verification']['status'],
                         declared.PRODUCT_UNVERIFIED,
                         '[DW05-MUT-K53] 没样本却没写成未验证')
        # 预算边界尚未在产品上实证，这件事要在留档里写明、不许留白。
        self.assertTrue(cfg['product_verification'].get('budget_not_observed'),
                        '[DW05-MUT-K53] 留档没写明预算边界尚未实证')
        findings = declared.check_units_match_product()
        self.assertTrue(
            any(f.startswith('S16-PREREQ:') and '未验证' in f
                for f in findings),
            f'[DW05-MUT-K53] 前置缺失那一条没写明产品侧未验证: {findings}')

    def test_s16_check_report_states_product_verification_status(self):
        # `dw05_declared.py check` 的报告 MUST 单列产品侧验收状态：没有样本时
        # 一个 verdict=PASS MUST NOT 把「产品侧没验过」这件事读成绿。
        import io
        import contextlib
        buf = io.StringIO()
        with contextlib.redirect_stdout(buf):
            rc = declared.main(['check'])
        report = json.loads(buf.getvalue())
        pv = report.get('product_verification')
        self.assertIsInstance(
            pv, dict, '[DW05-MUT-K54] check 报告里没有产品侧验收状态这一栏')
        self.assertEqual(pv.get('status'), declared.PRODUCT_UNVERIFIED,
                         f'[DW05-MUT-K54] 没有产品样本却没写成未验证: {pv}')
        self.assertTrue(pv.get('prereq'),
                        '[DW05-MUT-K54] 前置缺失那一条没列进报告')
        # 🔴 上层 MUST **明确消费**这一栏：参考自检全绿时 verdict 也只能是
        #    UNVERIFIED、退出码 2，MUST NOT 拿一个 rc=0 的 PASS 把它盖过去。
        self.assertEqual(report['reference_selfcheck']['verdict'], 'PASS')
        self.assertEqual(report['verdict'], 'UNVERIFIED',
                         f'[DW05-MUT-K54] 产品侧未验证却报成 {report["verdict"]}')
        self.assertEqual(rc, 2,
                         '[DW05-MUT-K54] 产品侧未验证时退出码必须与 PASS 分开')

    @staticmethod
    def _real_admit_line(preview='abcdef', fp='1a2b3c4d', cfg=None):
        """照 pipeline.Node.AdmissionLogLine 的真实形状拼一行。

        🔴 关键两处：字段名带 `declared.` 前缀，值里在标记之后还有 ` fp=` 指纹。
        """
        cfg = cfg if cfg is not None else declared.load_product_log_config()
        ex = cfg['log_exit']
        pre, fpp = ex['field_prefix'], ex['fingerprint_prefix']
        m_tr, m_ma = cfg['markers']['truncated'], cfg['markers']['masked']
        return (
            f'level=info event={ex["event"]} sender="ou_a…" recipient="ou_b…" '
            f'device="dev-a" msg_id="m-1" generation=3 accepted=true '
            f'may_enqueue=true enqueued=true may_handoff=false '
            f'{pre}intent="{preview}{m_tr}{fpp}{fp}" '
            f'{pre}thread_ref="{m_ma}{fpp}{fp}"')

    def test_s16_real_admit_line_parses_more_than_zero_records(self):
        cfg = declared.load_product_log_config()
        line = self._real_admit_line(cfg=cfg)
        recs = declared.parse_product_log_lines(line, cfg)
        self.assertGreater(len(recs), 0,
                           f'[DW05-MUT-K67] 真实 admit 行解析出零条: {line}')
        by_field = {r['field']: r for r in recs}
        self.assertEqual(set(by_field), {'intent', 'thread_ref'},
                         f'[DW05-MUT-K67] 带 declared. 前缀的字段名没解析出来: '
                         f'{sorted(by_field)}')
        self.assertEqual(by_field['intent']['fingerprint'], '1a2b3c4d',
                         '[DW05-MUT-K67] 指纹后缀没被切出来')
        self.assertEqual(by_field['intent']['body'],
                         'abcdef' + cfg['markers']['truncated'],
                         '[DW05-MUT-K67] 切掉指纹之后的本体不对')
        probed = declared.probe_effective_config_from_log(recs, cfg=cfg)
        self.assertIsNotNone(probed, '[DW05-MUT-K67] 真实行探不出生效配置')
        self.assertEqual(probed['preview_max_codepoints'],
                         cfg['preview_max_codepoints'],
                         f'[DW05-MUT-K67] 从真实行探出的预览上限不对: {probed}')

    def test_s16_sample_must_be_bound_to_commit_and_digest(self):
        # 样本在场 MUST 与**固定提交**和**摘要**绑定得上，否则判 failed。
        cfg = declared.load_product_log_config()
        line = self._real_admit_line(cfg=cfg)
        import copy
        import hashlib as _h
        bound = copy.deepcopy(cfg)
        bound['product_verification'].update(
            status=declared.PRODUCT_PARTIAL,
            raw_sample_sha256=_h.sha256(line.encode()).hexdigest())
        ok = declared.product_verification_report(bound, sample=line)
        self.assertEqual(ok['status'], declared.PRODUCT_PARTIAL,
                         f'[DW05-MUT-K68] 绑定齐全时的状态不对: {ok}')
        self.assertEqual(ok['not_observed'],
                         ['byte_budget', 'preview_threshold'],
                         f'[DW05-MUT-K68] 没把未实测的门槛单列出来: {ok}')
        for mut, needle in (
                (lambda c: c['product_verification'].update(
                    raw_sample_sha256=None), '没钉住它的摘要'),
                (lambda c: c['product_verification'].update(
                    raw_sample_sha256='0' * 64), '摘要与留档对不上'),
                (lambda c: c['product_verification'].update(
                    sample_commit='b' * 40), 'MUST 与固定提交绑定')):
            c = copy.deepcopy(bound)
            mut(c)
            got = declared.product_verification_report(c, sample=line)
            self.assertEqual(
                got['status'], declared.PRODUCT_FAILED,
                f'[DW05-MUT-K68] {needle} 那一项没被逮住（状态仍是 '
                f'{got["status"]}）: {got}')
            self.assertTrue(any(needle in f for f in got['findings']),
                            f'[DW05-MUT-K68] {needle} 那一项没被逮住: {got}')

    def test_s16_per_field_budget_check_is_independent(self):
        cfg = declared.load_product_log_config()
        ex = cfg['log_exit']
        pre, fp = ex['field_prefix'], ex['fingerprint_prefix']
        m_tr = cfg['markers']['truncated']
        # 预览只有 6 个码点，但每个都是四字节字符：形状合法，序列化后远超预算
        preview = '\U0001f600' * cfg['preview_max_codepoints']
        line = (f'level=info event={ex["event"]} sender="a" recipient="b" '
                f'device="d" msg_id="m" generation=3 accepted=true '
                f'may_enqueue=true enqueued=true may_handoff=false '
                f'{pre}intent="{preview * 6}{m_tr}{fp}1a2b3c4d"')
        found = declared.check_sample_batch(line, cfg)
        self.assertTrue(
            any('超过留档预算' in f for f in found),
            f'[DW05-MUT-K69] 单个字段超预算没被逐字段检查逮住: {found}')

    def test_s16_over_budget_sample_is_failed_not_verified(self):
        import copy
        import hashlib as _h
        cfg = declared.load_product_log_config()
        long_fp = 'ab' * 60
        line = self._real_admit_line(fp=long_fp, cfg=cfg)
        c = copy.deepcopy(cfg)
        c['product_verification'].update(
            status=declared.PRODUCT_VERIFIED,
            raw_sample_sha256=_h.sha256(line.encode()).hexdigest())
        got = declared.product_verification_report(c, sample=line)
        self.assertEqual(
            got['status'], declared.PRODUCT_FAILED,
            f'[DW05-MUT-K69] 没报超出字节预算那一条，于是超限样本判了 '
            f'{got["status"]}: {got}')
        self.assertTrue(
            any(('超限样本 MUST 判失败' in f) or ('形状不合产品出口' in f)
                for f in got['findings']),
            f'[DW05-MUT-K69] 既没报超预算也没报形状不合: {got["findings"]}')
        self.assertNotEqual(got['status'], declared.PRODUCT_VERIFIED)

    def test_s16_declared_verified_without_evidence_is_failed(self):
        # 留档自称 verified 而样本缺失：MUST NOT 当绿，按失败记。
        import copy
        c = copy.deepcopy(declared.load_product_log_config())
        c['product_verification']['status'] = declared.PRODUCT_VERIFIED
        got = declared.product_verification_report(c, sample=None)
        self.assertEqual(got['status'], declared.PRODUCT_FAILED,
                         f'[DW05-MUT-K70] 无样本自称 verified 却没判失败: {got}')

    def test_s16_truncated_shape_rejects_three_leaks(self):
        # 截断形态按**完整形状**核，三种漏法各自被逮住。
        good = 'xxxxxx' + declared.TRUNCATED_MARKER
        self.assertTrue(declared.truncated_field_shape_ok(good)[0])
        for bad, why in (
                ('xxxxxx', '缺标记'),
                (good + 'tail', '附尾串'),
                ('xxxxxx…[truncated]', '带未知标记'),
                ('abcdefZZZZZZ', '尾部正好 6 个字符但不是标记'),
                (declared.TRUNCATED_MARKER, '没有预览'),
                ('x' * 99 + declared.TRUNCATED_MARKER, '预览超上限')):
            ok, reason = declared.truncated_field_shape_ok(bad)
            self.assertFalse(ok, f'[DW05-MUT-K36] {why} 竟被放过: {bad!r}')
            self.assertTrue(reason)
        # 带指纹时同样按完整形状核。
        fp = declared.self_stated_fingerprint('v', 'm-1', b'k')
        self.assertTrue(
            declared.truncated_field_shape_ok(good + '#' + fp,
                                              fingerprint=fp)[0])
        self.assertFalse(
            declared.truncated_field_shape_ok(good + '#' + fp + 'tail',
                                              fingerprint=fp)[0])

    def test_s16_truncated_leak_goes_red_through_redact_log_record(self):
        # 同一件事走 redact_log_record：截断形态缺标记 MUST 红。
        original = declared.log_field

        def bare_preview(value, preview_max=declared.PREVIEW_MAX_CODEPOINTS,
                         field_max=declared.SERIALIZED_FIELD_MAX_BYTES,
                         fingerprint=''):
            # 被测的坏改法：给了预览却把标记丢了，留下一段裸预览。
            text, mark = original(value, preview_max, field_max, fingerprint)
            if mark == declared.MARK_TRUNCATED:
                text = text.replace(declared.TRUNCATED_MARKER, '')
            return text, mark

        declared.log_field = bare_preview
        try:
            ok, _red, findings = declared.redact_log_record(
                {'declared_text': 'y' * 100, 'open_id': 'ou_abc…'})
        finally:
            declared.log_field = original
        self.assertFalse(ok)
        self.assertTrue(any('截断形态的最终字段形状不对' in f for f in findings),
                        f'[DW05-MUT-K36] {findings}')

    def test_s16_budget_too_small_rejects_the_config(self):
        # 预算连最小遮蔽形态都容不下 → MUST 拒绝这个配置，不得运行时无声降级。
        need = declared.minimal_masked_bytes()
        with self.assertRaises(declared.LogConfigRejected):
            declared.validate_log_config(declared.PREVIEW_MAX_CODEPOINTS,
                                         need - 1, 0)
        with self.assertRaises(declared.LogConfigRejected):
            declared.log_field('x' * 100, declared.PREVIEW_MAX_CODEPOINTS,
                               need - 1)
        # 刚好放得下的不许误拒。
        self.assertTrue(declared.validate_log_config(
            declared.PREVIEW_MAX_CODEPOINTS, need, 0))
        self.assertEqual(declared.check_log_config_rejection(), [],
                         '[DW05-MUT-K19] 配置拒绝那一条没立住')

    def test_s16_budget_rejection_counts_the_fingerprint(self):
        # 指纹也算在最小遮蔽形态里：预算刚够标记、不够指纹时同样 MUST 拒。
        marker_only = declared.minimal_masked_bytes()
        with self.assertRaises(declared.LogConfigRejected):
            declared.validate_log_config(declared.PREVIEW_MAX_CODEPOINTS,
                                         marker_only, fingerprint_len=16)

    def test_s16_masked_shape_is_exact_not_prefix(self):
        # 「脱敏生效」按**完整形状**判：标记后面接原文 MUST 被逮住。
        self.assertTrue(declared.masked_field_shape_ok(declared.MASKED_MARKER))
        self.assertFalse(
            declared.masked_field_shape_ok(
                declared.MASKED_MARKER + 'ou_9f2c7a41'),
            '[DW05-MUT-K20] 标记后面接原文竟被当成形状正确')
        fp = declared.self_stated_fingerprint('v', 'm-1', b'k')
        self.assertTrue(
            declared.masked_field_shape_ok(
                declared.MASKED_MARKER + '#' + fp, fingerprint=fp))
        self.assertFalse(
            declared.masked_field_shape_ok(
                declared.MASKED_MARKER + '#' + fp + 'tail', fingerprint=fp))

    def test_s16_marker_plus_raw_tail_is_red(self):
        # 同一件事走 redact_log_record 这条路：标记后面接原文 MUST 红。
        original = declared.redact_self_stated

        def marker_plus_tail(value, preview_max=declared.PREVIEW_MAX_CODEPOINTS):
            # 被测的坏改法：标记接上原文尾巴，前缀看起来完全正常。
            return declared.MASKED_MARKER + str(value), declared.MARK_MASKED

        declared.redact_self_stated = marker_plus_tail
        try:
            ok, red, findings = declared.redact_log_record(
                {'declared_text': 'ou_9f2c7a41', 'open_id': 'ou_abc…'})
        finally:
            declared.redact_self_stated = original
        self.assertFalse(ok)
        self.assertTrue(any('形状不对' in f for f in findings),
                        f'[DW05-MUT-K20] {findings}')
        self.assertIn('ou_9f2c7a41', red['declared_text'])

    def test_s16_short_value_is_fully_masked(self):
        # 一律脱敏：短值完全遮蔽，一个码点的预览都不给。
        text, mark = declared.redact_self_stated('ou_9f2')
        self.assertEqual(mark, declared.MARK_MASKED)
        self.assertEqual(text, declared.MASKED_MARKER)
        self.assertNotIn('ou_9', text)

    def test_s16_preview_needs_strictly_more_than_twice_the_cap(self):
        # 门槛是**严格大于**两倍：恰好两倍仍完全遮蔽，两倍加一个码点才给预览；
        # 预览本身不超过预览上限（按码点）。
        cap = declared.PREVIEW_MAX_CODEPOINTS
        self.assertEqual(declared.redact_self_stated('y' * (cap * 2))[1],
                         declared.MARK_MASKED)
        text, mark = declared.redact_self_stated('y' * (cap * 2 + 1))
        self.assertEqual(mark, declared.MARK_TRUNCATED)
        body = text[:-len(declared.TRUNCATED_MARKER)]
        self.assertLessEqual(len(body), cap)

    def test_s16_length_is_counted_in_code_points(self):
        # 只按长度判，且长度按**码点**计。夹具挑的是「码点数相同、字节数一个在
        # 阈值内一个在阈值外」的一对：按码点两者都完全遮蔽；改按字节判，后者
        # 就会漏出一截预览。
        cap = declared.PREVIEW_MAX_CODEPOINTS
        a = 'ou_aaaaaaa'                      # 10 码点 / 10 字节（< 2×6）
        b = '甲乙丙丁戊己庚辛壬癸'             # 10 码点 / 30 字节（> 2×6）
        self.assertEqual(len(a), len(b))
        self.assertLessEqual(len(a.encode()), cap * 2)
        self.assertGreater(len(b.encode()), cap * 2)
        self.assertEqual(declared.redact_self_stated(a)[1],
                         declared.redact_self_stated(b)[1])
        self.assertEqual(declared.redact_self_stated(b)[1],
                         declared.MARK_MASKED)

    def test_s16_two_marks_are_distinguishable(self):
        self.assertNotEqual(declared.MARK_MASKED, declared.MARK_TRUNCATED)
        self.assertNotEqual(declared.MASKED_MARKER, declared.TRUNCATED_MARKER)

    def test_s16_byte_budget_counts_escaping_marker_and_fingerprint(self):
        # 字节预算：转义后的预览 ＋ 标记 ＋ 指纹三者一并算进去。
        # 🔴 量级提醒：按现在生效的默认配置（预览 6 码点／预算 128 字节），
        # 光靠长输入**顶不破**这条预算——预览封顶 30 字节（一个 ESC 撑成 5 个
        # 字符）＋标记 17 ＋指纹 17 也才 64 字节。所以本条只断言「不超预算且
        # 指纹算在里面」；真正把预算顶破那一支在
        # test_s16_over_budget_shortens_preview_and_keeps_marker 里**收紧预算**造。
        fp = declared.self_stated_fingerprint('v', 'm-1', b'k')
        text, _mark = declared.log_field('\x1b' * 100, fingerprint=fp)
        self.assertLessEqual(len(text.encode()),
                             declared.SERIALIZED_FIELD_MAX_BYTES)
        self.assertNotIn('\x1b', text)
        self.assertIn(fp, text)
        # 脱敏先于转义：换行与回车都落不出这一个字段。
        nl, _m = declared.log_field('\n\r' * 100)
        self.assertNotIn('\n', nl)
        self.assertNotIn('\r', nl)

    def test_s16_over_budget_shortens_preview_and_keeps_marker(self):
        # 预算放不下时：先缩短预览；缩到放不下就退到完全遮蔽。
        # 两种情形都 MUST 保留对应的那一种标记，指纹也不许被砍。
        # 🔴 这里**必须收紧预算**才造得出「放不下」：默认 128 字节顶不破。
        fp = declared.self_stated_fingerprint('v', 'm-1', b'k')
        roomy = len(declared.TRUNCATED_MARKER.encode()) + len('#' + fp) + 10
        short, mark = declared.log_field('a' * 100, field_max=roomy,
                                         fingerprint=fp)
        self.assertEqual(mark, declared.MARK_TRUNCATED)
        self.assertIn(declared.TRUNCATED_MARKER, short)
        self.assertIn(fp, short)
        self.assertLessEqual(len(short.encode()), roomy)

        tight = len(declared.MASKED_MARKER.encode()) + len('#' + fp)
        masked, mark2 = declared.log_field('\x1b' * 100, field_max=tight,
                                           fingerprint=fp)
        self.assertLessEqual(len(masked.encode()), tight)
        self.assertIn(fp, masked)
        self.assertTrue(
            declared.MASKED_MARKER in masked
            or declared.TRUNCATED_MARKER in masked,
            f'预算收紧后留下了无标记的裸预览: {masked!r}')
        self.assertIn(mark2, (declared.MARK_MASKED, declared.MARK_TRUNCATED))

    def test_s16_fingerprint_is_per_message_and_keyed(self):
        secret = b'k'
        same = declared.self_stated_fingerprint('v', 'm-1', secret)
        other = declared.self_stated_fingerprint('v', 'm-2', secret)
        self.assertEqual(same,
                         declared.self_stated_fingerprint('v', 'm-1', secret))
        self.assertNotEqual(same, other)
        # 换密钥即换指纹：它是带密钥的，不是裸摘要。
        self.assertNotEqual(
            same, declared.self_stated_fingerprint('v', 'm-1', b'k2'))
        # 指纹不进任何键的输入。
        key = declared.enqueue_key('ou_peer', 'm-1', 'dev-a')
        self.assertNotIn(same, key.values())
        self.assertEqual(set(key.keys()), {'recipient', 'msg_id', 'device'})

    def test_s16_mutant_conditional_redaction_is_red(self):
        # 变异读数：把「一律脱敏」改回「超长才脱」，短值里的完整 open_id 原样
        # 落日志，redact_log_record 必须点出「原值整体仍在日志里」。
        original = declared.redact_self_stated

        def conditional(value, preview_max=declared.PREVIEW_MAX_CODEPOINTS):
            raw = str(value)
            if len(raw) <= preview_max * 2:
                return raw, declared.MARK_MASKED       # 短就放行（被测的坏改法）
            return original(raw, preview_max)          # 原函数，不是补丁后的那个

        declared.redact_self_stated = conditional
        try:
            ok, red, findings = declared.redact_log_record(
                {'declared_text': 'ou_9f2c7a41', 'open_id': 'ou_abc…'})
        finally:
            declared.redact_self_stated = original
        self.assertFalse(ok)
        # 完全遮蔽那一支按标记分支判：输出不是标记本身即红（这正是坏改法的样子）。
        self.assertTrue(
            any('形状不对' in f or '自述原值整体仍在日志里' in f
                for f in findings), findings)
        self.assertEqual(red['declared_text'], 'ou_9f2c7a41')

    def test_s16_value_equal_to_masked_marker_is_not_false_red(self):
        # 已知边角：原值恰好等于 MASKED_MARKER 字面量时不得误红。
        ok, red, findings = declared.redact_log_record(
            {'declared_text': declared.MASKED_MARKER, 'open_id': 'ou_abc…',
             'token': None, 'device_key': None})
        self.assertTrue(ok, findings)
        self.assertEqual(findings, [])
        self.assertEqual(red['declared_mark'], declared.MARK_MASKED)
        self.assertEqual(red['declared_text'], declared.MASKED_MARKER)

    def test_s17_forged_log_line(self):
        forged = 'INFO ok\nINFO 伪造批准 | level=WARN | t=2099'
        self.assertEqual(declared.check_log_forgery_resistance(forged), [])
        cleaned = declared.sanitize_log_field(forged)
        self.assertEqual(cleaned.count('\n'), 0)
        self.assertNotIn(' | ', cleaned)

    def test_s18_manifest_excludes_declared(self):
        self.assertEqual(declared.check_manifest_excludes_declared(), [])
        mutant = {'authorization': ['verified.sender', 'declared.intent']}
        self.assertTrue(declared.check_manifest_excludes_declared(mutant))
        empty = {'route': []}
        self.assertTrue(declared.check_manifest_excludes_declared(empty))

    def test_binding_four_way_fixture_matrix(self):
        for name, kwargs, want_ok, want_reason in declared.binding_fixture_cases():
            self.assertEqual(declared.verify_binding(**kwargs),
                             (want_ok, want_reason), name)

    def test_clock_rollback_rejected_by_server_time(self):
        self.assertEqual(declared.verify_binding(
            signature_valid=True, bound_principal='ou_sender_a',
            binding_generation=3, binding_expiry_s=2000.0,
            current_generation=3, server_time_s=1000.0), (True, 'ok'))
        ok, _ = declared.verify_binding(
            signature_valid=True, bound_principal='ou_sender_a',
            binding_generation=3, binding_expiry_s=900.0,
            current_generation=3, server_time_s=1000.0)
        self.assertFalse(ok)

    def test_replay_dedup_persists_across_restart(self):
        with tempfile.TemporaryDirectory(prefix='dw05-replay-') as tmp:
            store = os.path.join(tmp, 'dedup.json')
            self.assertEqual(declared.ReplayDedup(store).check('m-9'),
                             (True, False))
            self.assertEqual(declared.ReplayDedup(store).check('m-9'),
                             (False, True))

    def test_taint_scan_flags_planted_reference(self):
        with tempfile.TemporaryDirectory(prefix='dw05-taint-') as tmp:
            dirty = Path(tmp) / 'authz.go'
            dirty.write_text('package authz\n// route by env.declared.sender\n',
                             encoding='utf-8')
            clean = Path(tmp) / 'render.go'
            clean.write_text('package render\n// shows peer label\n',
                             encoding='utf-8')
            self.assertEqual(len(declared.taint_scan([str(dirty)])), 1)
            self.assertEqual(len(declared.taint_scan([tmp])), 1)
            exempted = declared.taint_scan([tmp], allow_globs=('*render*',))
            self.assertEqual(len(exempted), 1)
            self.assertIn('authz.go', exempted[0])
            self.assertEqual(declared.taint_scan([tmp], allow_globs=('*authz*',)), [])


class ResidencyTests(unittest.TestCase):
    def test_windows_four_combinations(self):
        self.assertEqual(residency.check_windows_matrix(), [])

    def test_windows_any_failure_refuses_start(self):
        self.assertEqual(residency.windows_startup_verdict(False, True),
                         (False, 'dpapi_failed'))
        self.assertEqual(residency.windows_startup_verdict(True, False),
                         (False, 'acl_failed'))
        self.assertTrue(residency.windows_startup_verdict(True, True)[0])

    def test_ipc_fixture_matrix(self):
        self.assertEqual(residency.check_ipc_fixtures(), [])

    def test_revocation_three_tiers(self):
        self.assertEqual(residency.check_revocation_fixtures(), [])

    def test_revocation_single_keeps_independent(self):
        findings = residency.check_revocation([{
            'tier': 'single', 'target': 'tok-a',
            'cancelled': ['tok-a'], 'kept': [],
            'independent_tokens': ['tok-b'],
            'derived_successor_cancelled': True,
            'device_binding_revoked': False,
            'auth_generation_bumped': False,
            'tier_recorded': True, 'affected_count_recorded': True}])
        self.assertTrue(any('越界' in f for f in findings))

    def test_revocation_records_tier_and_count(self):
        findings = residency.check_revocation([{
            'tier': 'single', 'target': 'tok-a',
            'cancelled': ['tok-a'], 'kept': ['tok-b'],
            'independent_tokens': ['tok-b'],
            'derived_successor_cancelled': True,
            'device_binding_revoked': False,
            'auth_generation_bumped': False,
            'tier_recorded': False, 'affected_count_recorded': True}])
        self.assertTrue(any('未记录档位' in f for f in findings))

    def test_loopback_listen_flagged(self):
        ss = 'Netid State  Recv-Q Send-Q Local Address:Port  Peer Address:Port\n' \
             'tcp   LISTEN 0      128    127.0.0.1:18080       0.0.0.0:*\n'
        self.assertEqual(len(residency.check_bridge_ipc(
            ss, 'bridge.sock', '0600', '0700')), 1)
        clean = 'Netid State  Recv-Q Send-Q Local Address:Port  Peer Address:Port\n'
        self.assertEqual(residency.check_bridge_ipc(
            clean, 'bridge.sock', '0600', '0700'), [])


class CrashMatrixTests(unittest.TestCase):
    def test_matrix_selftest_ok(self):
        self.assertEqual(crash_matrix.selftest(HERE), [])

    def test_plan_covers_full_matrix(self):
        plan = crash_matrix.plan_markdown()
        for actor in crash_matrix.ACTORS:
            for kill in crash_matrix.KILL_MODES:
                for moment, _label, _detail in crash_matrix.MOMENTS:
                    self.assertIn(f'## {actor} / {kill} / {moment}', plan)
        for profile, _cmd, _label in crash_matrix.NETEM_PROFILES:
            self.assertIn(f'## 网络面 / {profile}', plan)
        self.assertIn('DL-003-S13–S16', plan)
        for marker in ('- S13：', '- S14：', '- S15：', '- S16：'):
            self.assertIn(marker, plan)

    def test_run_requires_stage1_prereq(self):
        result = subprocess.run(
            [sys.executable, str(HERE / 'harness' / 'dw05_crash_matrix.py'),
             '--run'], capture_output=True, text=True)
        self.assertEqual(result.returncode, 2)
        self.assertIn('RUN_PREREQ_MISSING', result.stderr)


if __name__ == '__main__':
    unittest.main()
