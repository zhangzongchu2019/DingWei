#!/usr/bin/env python3
"""跑法：python3 tests/dw05-acceptance/mutations/run_mutations.py [--write]
   不带 --write 只跑不落盘；带 --write 重新生成 patches/、out/、SUMMARY.md
   与 MANIFEST.sha256。"""
import argparse
import difflib
import json
import hashlib
import os
import pathlib
import shutil
import subprocess
import traceback
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
SRC = HERE.parent                      # tests/dw05-acceptance
ROOT = SRC.parent.parent               # 仓根
COLLECT_MARKER = 'DW05_COLLECT_JSON '
TEST_RELS = ('test_dw05_acceptance_harness.py',
             'test_dw05_product_acceptance.py')   # 两份都跑：产品验收调用也要被刀验
REC = 'harness/dw05_reconcile.py'
RUN = 'mutations/run_mutations.py'
SUM = 'mutations/SUMMARY.md'
DEC = 'harness/dw05_declared.py'
ACC = 'harness/dw05_product_acceptance.py'
TACC = 'test_dw05_product_acceptance.py'
PATCH1 = 'mutations/patches/K1.patch'
COL = 'mutations/_collect.py'
THAR = 'test_dw05_acceptance_harness.py'

K = [
 ('K1  动作与结果绑死', REC,
  "        if action in ACTIONS and OUTCOME_ACTION.get(outcome) != action:",
  "        if False:",
  'test_known_action_on_wrong_outcome_is_red', 'DW05-MUT-K1'),
 ('K2  有动作却无结果取值', REC,
  "        if outcome is None and action not in (None, 'none'):",
  "        if False:",
  'test_unknown_stale_action_without_outcome_is_red', 'reconcile_three_branches'),
 ('K3  续做待投不得补队列', REC,
  "                elif row.get('resupply'):\n                    finding('reconcile_three_branches',\n                            f\"msg {mid} 续做待投意图却补了队列\"",
  "                elif False:\n                    finding('reconcile_three_branches',\n                            f\"msg {mid} 续做待投意图却补了队列\"",
  'test_pending_intent_must_not_resupply', 'reconcile_three_branches'),
 ('K4  新结果取值在册', REC,
  "            'undelivered_queue_lost', 'undelivered_pending_intent')\n",
  "            'undelivered_queue_lost')\n",
  'test_pending_intent_resume_passes', 'undelivered_pending_intent'),
 ('K10 S11 优先于 S24（互斥）', REC,
  "                lost = queue_lost_records(row)\n                if lost:",
  "                lost = queue_lost_records(row)\n                if False:",
  'test_s11_s24_collision_reported_as_s24_is_red', '本该落在结果三之二（S11）上'),
 ('K11 S24 触发键须成立', REC,
  "                if not resumable_intents(row):",
  "                if False:",
  'test_s24_without_resumable_intent_is_red', 'S24-TRIGGER'),
 ('K12 S11 触发事实须拿得出', REC,
  "                if not queue_lost_records(row):\n                    finding('reconcile_three_branches',\n                            f\"msg {mid} 报 S11 队列已丢",
  "                if False:\n                    finding('reconcile_three_branches',\n                            f\"msg {mid} 报 S11 队列已丢",
  'test_s11_without_queue_lost_record_is_red', '却拿不出一条尚待按队列'),
 ('K15 期望无动作的结果带动作即红', REC,
  "        if OUTCOME_ACTION.get(outcome) == 'none' and \\\n                action not in (None, 'none'):",
  "        if False:",
  'test_result_two_with_any_action_is_red', '本该不做任何动作'),
 ('K16 queue_ok 触发事实须拿得出', REC,
  "                good, lost_but_live = _good_and_lost_live(row)\n                if not good:",
  "                good, lost_but_live = _good_and_lost_live(row)\n                if False:",
  'test_queue_ok_without_usable_receipt_is_red', '一条好队列都没有'),
 ('K18 按全设备事实独立复算选支', REC,
  "    if outcome != want_outcome:",
  "    if False:",
  'test_misreport_good_queue_plus_intent_reported_as_s24_is_red', '独立复算应落在'),
 ('K18b 复算也核动作', REC,
  "    if got_action != want_action:",
  "    if False:",
  'test_misreport_right_outcome_wrong_action_is_red', '独立复算应取动作'),
 ('K18c 结果三必须导出选支前事实', REC,
  "        if outcome in THIRD_RESULT_OUTCOMES:",
  "        if False:",
  'test_third_result_without_branch_facts_is_red', '没有导出选支前的'),
 ('K18d 缺 confirmed 不算合资格意图', REC,
  "            if ck == VAL_MISSING and slot_matters(row, name,\n                                                  'pending_confirmed'):",
  "            if False:",
  'test_misreport_missing_confirmed_reported_as_s24_is_red',
  '缺失的导出证据：设备 dev-b 有待投意图却没给 confirmed'),
 ('K18e 坏记录须先失效再选支', REC,
  "            if not _flag(d, 'enqueue_invalidated'):",
  "            if False:",
  'test_bad_record_not_invalidated_before_selection_is_red', '还没被失效'),
 ('K18f 失效次序须是一遍', REC,
  "    if seqs and sorted(seqs) != list(range(1, len(seqs) + 1)):",
  "    if False:",
  'test_invalidation_order_must_be_a_full_run', 'SEQ-RUN'),
 ('K18g 快照不得冒充坏记录', REC,
  "            if not backing:\n                out.append(('reconcile_three_branches',\n                            f\"msg {mid} [J-FAKE-BAD] 快照说设备 {name} 有坏\"",
  "            if False:\n                out.append(('reconcile_three_branches',\n                            f\"msg {mid} [J-FAKE-BAD] 快照说设备 {name} 有坏\"",
  'test_misreport_fake_queue_lost_in_facts_is_red', 'J-FAKE-BAD'),
 ('K21 G1 好队列优先于 S11', REC,
  "                good, _ = _good_and_lost_live(row)\n                if good:",
  "                good, _ = _good_and_lost_live(row)\n                if False:",
  'test_g1_s11_with_a_good_queue_present_is_red', '好队列优先，S11 只在没有好队列时接手'),
 ('K22 G2 已丢未失效不算好队列', REC,
  "    if devs:\n        good = [d.get('device') for d in devs if has_good_queue(d)]",
  "    if devs:\n        good = [d.get('device') for d in devs\n                if d.get('has_enqueue') and not d.get('enqueue_invalidated')]",
  'test_g2_queue_ok_on_a_lost_but_live_record_is_red', '按定义是坏记录不是好队列'),
 ('K5  一律脱敏', DEC,
  "    runes = list(str(value))\n    if len(runes) > preview_max * 2:",
  "    runes = list(str(value))\n    if len(runes) <= preview_max:\n        return str(value), MARK_MASKED\n    if len(runes) > preview_max * 2:",
  'test_s16_short_value_is_fully_masked', 'ou_9f2'),
 ('K6  两倍阈值严格大于', DEC,
  "    if len(runes) > preview_max * 2:",
  "    if len(runes) >= preview_max * 2:",
  'test_s16_preview_needs_strictly_more_than_twice_the_cap', 'masked'),
 ('K13 预览单位是码点', DEC,
  "    runes = list(str(value))\n    if len(runes) > preview_max * 2:",
  "    runes = list(str(value))\n    if len(str(value).encode()) > preview_max * 2:",
  'test_s16_length_is_counted_in_code_points', 'masked'),
 ('K7  指纹按消息限定', DEC,
  "    payload = (str(msg_id) + '\\x00' + str(value)).encode()",
  "    payload = str(value).encode()",
  'test_s16_fingerprint_is_per_message_and_keyed', 'assertNotEqual'),
 ('K8  两种标记可分辨', DEC,
  "TRUNCATED_MARKER = '…[已截断]'",
  "TRUNCATED_MARKER = '[已脱敏]'",
  'test_s16_two_marks_are_distinguishable', 'assertNotEqual'),
 ('K9  字节预算（缩短预览／退遮蔽）', DEC,
  "        if len(out.encode()) <= field_max:\n            return out, MARK_TRUNCATED",
  "        if True:\n            return out, MARK_TRUNCATED",
  'test_s16_over_budget_shortens_preview_and_keeps_marker', 'assert'),
 ('K35 产品日志出口读数不得被省成「参考函数跑过了」', DEC,
  "    sample = load_log_sample()",
  "    sample = load_log_sample() or []",
  'test_s16_product_log_exit_reading_is_required_not_assumed',
  'DW05-MUT-K35'),
 ('K36 截断形态按完整形状核', DEC,
  "    if not value.endswith(TRUNCATED_MARKER):",
  "    if False:",
  'test_s16_truncated_shape_rejects_three_leaks', 'DW05-MUT-K36'),
 ('K14 按实际生效配置核同口径', DEC,
  "# PREVIEW_MAX_CODEPOINTS 是预览上限，单位 **Unicode 码点**（不是字节、不是字形簇）。\nPREVIEW_MAX_CODEPOINTS = 6",
  "# PREVIEW_MAX_CODEPOINTS 是预览上限，单位 **Unicode 码点**（不是字节、不是字形簇）。\nPREVIEW_MAX_CODEPOINTS = 8",
  'test_s16_effective_config_matches_product_record', '8'),
 # 🔴 K17 的三种形态**不是同一个红点**，分别登记：
 #   K17a 真回退成单包含判断 → 专项与 K20 都红
 #   K17b 保留形状检查另加包含检查 → 只有专项红
 #   K17c 纯删那一整段 → 专项**不红**（退回去的包含判断仍逮得住标记后接原文）
 ('K17a 回退成单包含判断（专项＋K20 都红）', DEC,
  "        if mark == MARK_MASKED:\n            # 🔴 比的是**完整形状**",
  "        if False:\n            # 🔴 比的是**完整形状**",
  'test_s16_value_equal_to_masked_marker_is_not_false_red', '自述原值整体仍在日志里'),
 ('K17b 保留形状检查另加包含检查（只专项红）', DEC,
  "            if not masked_field_shape_ok(value):",
  "            if not masked_field_shape_ok(value) or str(text) in value:",
  'test_s16_value_equal_to_masked_marker_is_not_false_red', '形状不对'),
 ('K19 预算放不下即拒配置', DEC,
  "    if field_max < need:",
  "    if False:",
  'test_s16_budget_too_small_rejects_the_config', 'LogConfigRejected'),
 ('K23 快照不得隐去活着的好队列', REC,
  "        elif live:",
  "        elif False:",
  'test_forged_facts_hiding_a_live_good_queue_is_red', '（隐去好队列）'),
 ('K24 快照不得杜撰好队列', REC,
  "            elif not any(r.get('receipt_id') == rid for r in live):",
  "            elif False:",
  'test_forged_facts_inventing_a_good_queue_is_red', '（杜撰好队列）'),
 ('K25 失效原因要与独立采集对上', REC,
  "            if not backing:\n                reasons = sorted({_reason_text(r.get('invalidated_reason'))",
  "            if False:\n                reasons = sorted({_reason_text(r.get('invalidated_reason'))",
  'test_forged_facts_swapping_revocation_for_queue_loss_is_red',
  '（拿别的原因的失效替代丢失记录）'),
 ('K26 只给快照不给独立采集即红', REC,
  "    if facts is not None and obs is None:",
  "    if False:",
  'test_facts_without_independent_observation_is_red', '单凭它复算仍是自证'),
 ('K27 只给独立采集不给快照即红', REC,
  "    if obs is not None and facts is None:",
  "    if False:",
  'test_observation_without_facts_is_red', '两份证据缺一不可'),
 ('K28 两份证据须同一轮次', REC,
  "    if fr != orr:",
  "    if False:",
  'test_round_mismatch_between_facts_and_observation_is_red', '不是同一轮'),
 ('K29 数值 0/1 是非法值不是布尔', REC,
  "            if kind == VAL_ILLEGAL:\n                out.append(('reconcile_three_branches',\n                            f\"msg {mid} 非法值：设备 {name} 的 {key} 是 {val!r}\"",
  "            if False:\n                out.append(('reconcile_three_branches',\n                            f\"msg {mid} 非法值：设备 {name} 的 {key} 是 {val!r}\"",
  'test_numeric_zero_one_is_an_illegal_value_not_a_bool',
  '非法值：设备 dev-c 的 pending_confirmed 是 0'),
 ('K30 失效次序须是非布尔正整数', REC,
  ["            elif skind == VAL_ILLEGAL:",
   "    if skind == VAL_ILLEGAL:"],
  ["            elif False:",
   "    if False:"],
  'test_boolean_invalidation_seq_is_an_illegal_value', '失效次序是 True（bool）'),
 ('K31 快照里设备须唯一', REC,
  ["    dupes = sorted({n for n in names if names.count(n) > 1})\n    if dupes:",
   "    dupes = sorted({n for n in o_dev_list if o_dev_list.count(n) > 1})\n    if dupes:",
   "        if rid in idx:",
   "        if name in idx:"],
  ["    dupes = sorted({n for n in names if names.count(n) > 1})\n    if False:",
   "    dupes = sorted({n for n in o_dev_list if o_dev_list.count(n) > 1})\n    if False:",
   "        if False:",
   "        if False and name in idx:"],
  'test_duplicate_device_in_facts_is_an_illegal_value', '出现多于一次'),
 ('K34 闸门拒绝须有独立读数', REC,
  "            if not gates or classify_bool(gates[0], 'allowed') != (VAL_OK, False):",
  "            if False:",
  'test_gate_denied_without_independent_gate_reading_is_red',
  '没有这条明确为假的闸门读数'),
 ('K37 全集双向：一起隐去旧凭据', REC,
  "    if only_led:",
  "    if False:",
  'test_both_sources_hiding_a_ledger_receipt_is_red',
  '两份证据一起隐去账本里的旧凭据'),
 ('K38 全集双向：一起虚构新凭据', REC,
  "    if only_obs:",
  "    if False:",
  'test_both_sources_inventing_a_receipt_is_red',
  '一起虚构一条没有账本依据的凭据'),
 ('K39 坏记录须给非空凭据 ID', REC,
  "        kind, rid = nonempty_id(d)\n        if kind != VAL_OK:",
  "        kind, rid = nonempty_id(d)\n        if False:",
  'test_bad_record_without_receipt_id_cannot_match_anything',
  '缺 ID 时任意匹配正是上一版的漏洞'),
 ('K40 本轮新增不得冒充旧坏记录', REC,
  "            if _flag(j, 'created_in_round'):\n                out.append(('reconcile_three_branches',\n                            f\"msg {mid} 快照把**本轮新增**的凭据 {rid!r} 当成旧的\"",
  "            if False:\n                out.append(('reconcile_three_branches',\n                            f\"msg {mid} 快照把**本轮新增**的凭据 {rid!r} 当成旧的\"",
  'test_new_in_round_receipt_posing_as_an_old_bad_record_is_red',
  '当成旧的坏记录'),
 ('K41 声称已失效须实际失效', REC,
  "            if _flag(d, 'enqueue_invalidated') and not _flag(j, 'invalidated'):",
  "            if False:",
  'test_bad_record_not_actually_invalidated_is_red', '并未实际失效'),
 ('K42 撤绑配物理丢失为真是矛盾', REC,
  "    if lost and inval and reason != QUEUE_LOST_REASON:",
  "    if False:",
  'test_revocation_with_queue_lost_true_is_a_conflict',
  '撤绑配物理丢失为真这种组合'),
 ('K43 闸门决定两处相反即红', REC,
  "        if fk == VAL_OK and ok_ == VAL_OK and fv != ov:",
  "        if False:",
  'test_gate_decision_opposite_on_the_two_sides_is_red', '闸门决定两处相反'),
 ('K44 无入队却报坏记录是矛盾', REC,
  "        if bad and not claims_enqueue:",
  "        if False:",
  'test_no_enqueue_with_a_bad_record_is_a_semantic_conflict',
  '的 has_enqueue 为假，却同时报了一条坏记录'),
 ('K45 采集侧轮次须非布尔正整数', REC,
  "        kind, val = classify_round(blk)\n        if kind == VAL_ILLEGAL:",
  "        kind, val = classify_round(blk)\n        if False:",
  'test_observed_round_as_bool_is_an_illegal_value', '轮次号是 True（bool）'),
 ('K46 采集侧设备须唯一', REC,
  "    dupes = sorted({n for n in o_dev_list if o_dev_list.count(n) > 1})\n    if dupes:",
  "    dupes = sorted({n for n in o_dev_list if o_dev_list.count(n) > 1})\n    if False:",
  'test_observed_duplicate_device_is_an_illegal_value',
  '独立采集的设备全集里'),
 ('K47 混合空原因不得抛异常', REC,
  "    return '（无原因）' if value is None else str(value)",
  "    return value",
  'test_mixed_reasons_with_none_do_not_raise', 'TypeError',
  # 🔴 登记制：完整用例 id ＋ 真实异常类型 ＋ 抛出位置，三样都对得上才给这一档。
  {'exc': 'TypeError',
   'test_id': 'tests.dw05-acceptance.test_dw05_acceptance_harness.'
              'ReconcileTests.test_mixed_reasons_with_none_do_not_raise',
   'frame': 'harness/dw05_reconcile.py',
   'frame_func': 'check_facts_independence',
   'why': '这把刀验的就是「拿掉 _reason_text() 之后会抛异常」：读数**不是**断言'
          '失败而是 ERROR，照登记记，MUST NOT 混进干净红。'}),
 ('K48 实质性按全部事实算（未知）', REC,
  "            # 🔴 业务上的未知**一律不红**",
  "            if ek == VAL_UNKNOWN:\n                out.append(('reconcile_three_branches',\n                            f\"msg {mid} 设备 {name} 的接收资格是未知\"))\n            # 🔴 业务上的未知**一律不红**",
  'test_one_eligible_plus_one_unknown_reported_as_s24_is_green',
  '别台的未知被误红'),
 ('K49 实质性按全部事实算（缺失）', REC,
  "            if ek == VAL_MISSING and slot_matters(row, name,\n                                                  'device_eligible'):",
  "            if ek == VAL_MISSING and outcome == 'undelivered_pending_intent':",
  'test_one_eligible_plus_one_missing_reported_as_s24_is_green',
  '别台的缺失被误红'),
 ('K50 产品留档自身须站得住', DEC,
  "    elif set(commit) == {'0'}:",
  "    elif False:",
  'test_s16_product_config_record_must_stand_on_its_own', 'DW05-MUT-K50'),
 ('K51 真实 k=v 行须解析得出', DEC,
  "            for part in re.findall(\n                    r'([A-Za-z_][A-Za-z0-9_.]*)=(\"(?:\\\\.|[^\"\\\\])*\"|\\S+)',\n                    line):\n                raw = part[1]\n                rec[part[0]] = (raw[1:-1] if raw.startswith('\"')\n                                and raw.endswith('\"') and len(raw) >= 2\n                                else raw)",
  "            pass",
  'test_s16_parses_real_product_log_lines_not_only_json', 'DW05-MUT-K51'),
 ('K52 从真实行探预览上限', DEC,
  "                    previews.append(\n                        len(decode_product_escapes(body[:-len(marker)])))",
  "                    previews.append(len(body))",
  'test_s16_product_threshold_boundary_from_real_exit_shape',
  'DW05-MUT-K52'),
 ('K53 没样本时须显式写未验证', DEC,
  "            f'读数支撑**——只跑判据侧参考函数不算数；产品侧验收结果＝**未验证**，'\n            f'MUST NOT 算绿。",
  "            f'读数支撑**——只跑判据侧参考函数不算数。",
  'test_s16_product_verification_defaults_to_unverified', 'DW05-MUT-K53'),
 ('K54 check 报告须单列产品验收状态', DEC,
  "            'product_verification': prod,",
  "            'product_verification_OMITTED': prod,",
  'test_s16_check_report_states_product_verification_status',
  'DW05-MUT-K54'),
 ('K55 缺 has_pending 要纳入双算', REC,
  "        need = ['has_enqueue', 'has_pending']",
  "        need = ['has_enqueue']",
  'test_missing_has_pending_is_an_evidence_gap', '没给 has_pending'),
 ('K56 缺 queue_lost 要纳入双算', REC,
  "            need += ['enqueue_invalidated', 'queue_lost']",
  "            need += ['enqueue_invalidated']",
  'test_missing_queue_lost_is_an_evidence_gap', '没给 queue_lost'),
 ('K57 缺闸门决定要纳入双算', REC,
  "            need += ['handoff_gate_allowed']",
  "            need += []",
  'test_missing_gate_decision_is_an_evidence_gap',
  '没给 handoff_gate_allowed'),
 ('K58 缺失效原因跨两支', REC,
  "        if _flag(d, 'enqueue_invalidated') and \\\n                classify_reason(d)[0] == VAL_MISSING:\n            out.append(('reconcile_three_branches',\n                        f\"msg {mid} 缺失的导出证据：设备 {name} 标了已失效却没给\"",
  "        if False:\n            out.append(('reconcile_three_branches',\n                        f\"msg {mid} 缺失的导出证据：设备 {name} 标了已失效却没给\"",
  'test_missing_invalidation_reason_straddles_two_branches',
  '标了已失效却没给失效原因'),
 ('K59 事实位齐全不许误红', REC,
  "            if classify_bool(d, key)[0] != VAL_MISSING:\n                continue",
  "            if False:\n                continue",
  'test_all_branch_facts_present_is_green', '事实位齐全却被误红'),
 ('K60 旧坏凭据不许被隐去', REC,
  "            out.append(('reconcile_three_branches',\n                        f\"msg {mid} 对齐后的事实里凭据 {rid!r}（设备 \"\n                        f\"{j.get('device')!r}）本轮之前就在、且是按「队列丢失」的\"\n                        f\"坏记录，快照却整个没有它（隐去坏记录）\"))\n            continue",
  "            continue",
  'test_snapshot_hiding_an_old_bad_receipt_is_red', '隐去坏记录'),
 ('K61 坏记录不许被改称撤绑', REC,
  "        if not has_bad_record(d):",
  "        if False:",
  'test_snapshot_relabelling_a_bad_receipt_as_revoked_is_red',
  '改称撤绑或说成好队列都算漏过'),
 ('K62 合资格意图不许被隐去', REC,
  "        if not claimed:\n            out.append(('reconcile_three_branches',\n                        f\"msg {mid} 账本与独立采集都显示设备 {name} 有合资格意图\"",
  "        if False:\n            out.append(('reconcile_three_branches',\n                        f\"msg {mid} 账本与独立采集都显示设备 {name} 有合资格意图\"",
  'test_snapshot_hiding_an_eligible_intent_is_red', '隐去合资格意图'),
 ('K63 意图索引不许尾条覆盖', REC,
  "    led_int = _index_by_device(row.get('pending_deliveries'), '账本',\n                               '待投意图', mid, out)",
  "    led_int = {p.get('device'): p\n               for p in (row.get('pending_deliveries') or [])}",
  'test_duplicate_intent_for_one_device_is_red', 'MUST NOT 由尾条覆盖'),
 ('K64 闸门索引不许尾条覆盖', REC,
  "    obs_gate = _index_by_device(obs.get('gate_decisions'), '独立采集',\n                                '闸门决定', mid, out)",
  "    obs_gate = {g.get('device'): g\n                for g in (obs.get('gate_decisions') or [])}",
  'test_duplicate_gate_decision_is_red', '闸门决定里设备'),
 ('K65 意图字段类型须严格', REC,
  "                if kind == VAL_ILLEGAL:\n                    out.append(('reconcile_three_branches',\n                                f\"msg {mid} [J-INTENT-TYPE] 非法值：{side}上设备 \"",
  "                if False:\n                    out.append(('reconcile_three_branches',\n                                f\"msg {mid} [J-INTENT-TYPE] 非法值：{side}上设备 \"",
  'test_intent_field_with_wrong_type_is_red', 'J-INTENT-TYPE'),
 ('K66 断言码须唯一', REC,
  "                            f\"msg {mid} [J-FAKE-BAD] 快照说设备 {name} 有坏\"",
  "                            f\"msg {mid} [J-UNALIGNED] 快照说设备 {name} 有坏\"",
  'test_assertion_codes_are_unique', '断言码重复，责任核不清'),
 ('K67 真实行须解析得出（标记后还有指纹）', DEC,
  "            body, fp = val, ''\n            if fp_pre and fp_pre.strip() and fp_pre.strip() in val:",
  "            body, fp = val, ''\n            if False:",
  'test_s16_real_admit_line_parses_more_than_zero_records',
  '真实 admit 行解析出零条'),
 ('K68 样本须与提交和摘要绑定', DEC,
  "    if pv.get('sample_commit') != binding['source_commit']:",
  "    if False:",
  'test_s16_sample_must_be_bound_to_commit_and_digest',
  'MUST 与固定提交绑定'),
 ('K69 逐字段预算检查（重锚：撤汇总那条仍绿、撤这条才红）', DEC,
  "            if isinstance(budget, int) and len(val.encode()) > budget:",
  "            if False:",
  'test_per_field_budget_alone_is_red_on_a_47_byte_field',
  'DW05-MUT-K69'),
 ('K70 无样本自称 verified 即失败', DEC,
  "        if declared_status != PRODUCT_UNVERIFIED:\n            findings.append(",
  "        if False:\n            findings.append(",
  'test_s16_declared_verified_without_evidence_is_failed',
  '无样本自称 verified 却没判失败'),
 ('K71 上层须消费未验证那一栏', DEC,
  "        elif prod['status'] != PRODUCT_VERIFIED:\n            verdict, rc = 'UNVERIFIED', 2",
  "        elif False:\n            verdict, rc = 'UNVERIFIED', 2",
  'test_s16_check_report_states_product_verification_status',
  '产品侧未验证却报成'),
 ('K72 只改快照的丢失位即红', REC,
  ["            same, why = same_strict(d.get(fkey), j.get(jkey))"],
  ["            same, why = (True, '')"],
  'test_snapshot_flipping_only_the_loss_bit_is_red', 'J-LOSS-FLIP'),
 ('K73 数值 0 不得与严格 false 对上', REC,
  ["    if isinstance(a, bool) != isinstance(b, bool):",
   "    if type(a) is not type(b) and not (a is None and b is None):"],
  ["    if False:",
   "    if False and type(a) is not type(b):"],
  'test_numeric_zero_does_not_match_strict_false', 'J-TYPE'),
 ('K74 撤绑旧凭据不许被隐去', REC,
  "                        f\"msg {mid} [J-HIDE-RECEIPT] 对齐后的事实里凭据 {rid!r}\"",
  "                        f\"msg {mid} （已撤下）对齐后的事实里凭据 {rid!r}\"",
  'test_snapshot_hiding_a_revoked_old_receipt_is_red', 'J-HIDE-RECEIPT'),
 ('K75 不合资格意图不许被隐去', REC,
  "                        f\"msg {mid} [J-HIDE-INTENT] 账本与独立采集都显示设备 \"",
  "                        f\"msg {mid} （已撤下）账本与独立采集都显示设备 \"",
  'test_snapshot_hiding_an_ineligible_intent_is_red', 'J-HIDE-INTENT'),
 ('K76 集合外的闸门决定即红', REC,
  "    for name in sorted(set(obs_gate) - known_devs):",
  "    for name in []:",
  'test_observed_gate_for_an_alien_device_is_red', 'J-GATE-ALIEN'),
 ('K77 无关缺失位不许误红别台', REC,
  "    if determined_branch(row) is not None:\n        return []",
  "    if False:\n        return []",
  'test_irrelevant_gap_does_not_red_another_device', 'DW05-MUT-K77'),
 ('K78 定不下来须明确报证据不足', REC,
  "    if len(span) > 1 and undecided:",
  "    if False:",
  'test_undecidable_row_reports_evidence_shortfall', 'GAP-UNDECIDED'),
 ('K80a 交换两码即红（责任位置）', REC,
  ["                            f\"msg {mid} [J-FAKE-BAD] 快照说设备 {name} 有坏\"",
   "                        f\"双向对齐后的全集里（杜撰好队列／冒充坏记录）\"\n                        f\"[J-UNALIGNED]\""],
  ["                            f\"msg {mid} [J-UNALIGNED] 快照说设备 {name} 有坏\"",
   "                        f\"双向对齐后的全集里（杜撰好队列／冒充坏记录）\"\n                        f\"[J-FAKE-BAD]\""],
  'test_assertion_codes_bind_to_a_single_responsible_site',
  '登记的责任位置是'),
 ('K80b 码搬进注释即红', REC,
  "                    f\"msg {mid} [J-GATE-ALIEN] 独立采集里有设备 {name!r} 的闸门\"",
  "                    # [J-GATE-ALIEN] 这个码被搬进注释了\n                    f\"msg {mid} 独立采集里有设备 {name!r} 的闸门\"",
  'test_assertion_codes_bind_to_a_single_responsible_site',
  '在源码里出现 0 次'),
 ('K81a 撤掉目标保护即红（单触发）', REC,
  "            out.append(('reconcile_three_branches',\n                        f\"msg {mid} [J-HIDE-INTENT] 账本与独立采集都显示设备 \"\n                        f\"{name} 有待投意图，快照却把 has_pending 记成 \"",
  "            out.append(('reconcile_three_branches',\n                        f\"msg {mid} （已撤下这条保护）设备 \"\n                        f\"{name} 有待投意图，快照却把 has_pending 记成 \"",
  'test_each_code_has_a_fixture_that_triggers_only_it',
  '压根没触发它'),
 ('K82 声明异常要按登记核（不许当逃生门）', RUN,
  "        if sorted(errors) != [target] or fails:\n            return ('FALSE_GREEN',",
  "        if False:\n            return ('FALSE_GREEN',",
  'test_error_declared_is_a_registration_not_an_escape_hatch',
  '目标异常混着别的 FAIL 竟然也拿到这一档'),
 ('K83 汇总不许把声明异常说成干净红', RUN,
  "    return (f'**干净目标红 {ok}/{total}**（纯断言失败、同轮无异常）；'\n            f'另 {red_dec} 把 REDUNDANT_DECLARED（已声明的冗余保护）、'",
  "    return (f'RED_OK {ok}/{total}；'\n            f'另 {red_dec} 把 REDUNDANT_DECLARED（已声明的冗余保护）、'",
  'test_runner_summary_does_not_call_declared_errors_clean_reds',
  'DW05-MUT-K83'),
 ('K84 产品验收调用须被上层调起并消费', ACC,
  "    rc, rep = acceptance(args.require)",
  "    rc, rep = (0, acceptance(args.require)[1])",
  'test_cli_runs_and_prints_a_consumable_line', 'DW05-MUT-K84'),
 ('K85 三档状态与退出码的映射', ACC,
  "    if status == declared.PRODUCT_FAILED:\n        rc = 1",
  "    if status == declared.PRODUCT_FAILED:\n        rc = 2",
  'test_exit_code_maps_the_three_statuses', 'DW05-MUT-K85'),
 ('K87 门槛状态须结构化单列', DEC,
  "    for key in ('preview_threshold', 'byte_budget'):",
  "    for key in ():",
  'test_thresholds_are_structured_not_a_prose_hint', 'DW05-MUT-K87'),
 ('K88 未标记的自述字段不许被跳过', DEC,
  "            if (line.strip(), name) not in known:",
  "            if False:",
  'test_unmarked_declared_field_in_a_real_line_is_red',
  '未标记的自述字段被跳过了'),
 ('K89 手造裸字段不算产品读数', DEC,
  "    if not seen_prefixed:",
  "    if False:",
  'test_handmade_bare_fields_are_not_product_readings',
  '裸字段竟被当成产品读数'),
 ('K90 留档须经产品源码对照', DEC,
  "            elif int(m.group(1)) != cfg.get(key):",
  "            elif False:",
  'test_artifact_is_checked_against_product_source',
  '改掉留档预算竟然没被产品源码逮住'),
 ('K91 两位才到得了的分支不许当成定下来', REC,
  "        if all(any((not g) and (not b) and (not i)\n                   for g, _d, b, i in r) for r in roles):\n            out.add(None)",
  "        if False:\n            out.add(None)",
  'test_two_bit_only_branch_is_not_mistaken_for_decided', 'DW05-MUT-K91'),
 ('K93 别台的凭据 ID 不许充数', REC,
  "        if owner and owner.get('device') != d.get('device'):",
  "        if False:",
  'test_device_referencing_another_devices_receipt_is_red', 'J-ALIEN-RECEIPT'),
 ('K94 created_in_round 须是严格布尔', REC,
  "            if kind != VAL_OK:\n                out.append(('reconcile_three_branches',\n                            f\"msg {mid} [J-ROUND-FLAG] {side}（来源键 \"",
  "            if False:\n                out.append(('reconcile_three_branches',\n                            f\"msg {mid} [J-ROUND-FLAG] {side}（来源键 \"",
  'test_created_in_round_must_be_explicit_on_both_sides', 'J-ROUND-FLAG'),
 ('K96 只改状态位不许达标', DEC,
  "            edge = THRESHOLD_BOUNDARY_KEYS.get(key)",
  "            edge = None",
  'test_only_flipping_the_status_bit_cannot_reach_rc_zero',
  '没报状态位缺实际读数'),
 ('K97 源码前置缺失不许达标', ACC,
  "    elif rep.get('prereq'):",
  "    elif False:",
  'test_nonexistent_commit_cannot_reach_rc_zero', '源码前置缺失却仍 rc=0'),
 ('K98 残缺样本逐字段拒绝', DEC,
  "            if not val:\n                out.append(",
  "            if False:\n                out.append(",
  'test_truncated_or_empty_field_sample_is_rejected', '空值字段没被拒'),
 ('K100 原因位须按条件展开', REC,
  "    if may_be_invalidated and classify_reason(dev)[0] == VAL_MISSING:",
  "    if _flag(dev, 'enqueue_invalidated') and classify_reason(dev)[0] == VAL_MISSING:",
  'test_device_roles_match_an_independent_oracle',
  '实现与独立对照不一致'),
 ('K102 每台设备的位数上界', REC,
  "    inval_kind, inval_val = classify_bool(dev, 'enqueue_invalidated')",
  "    inval_kind, inval_val = (VAL_OK, True)",
  'test_device_slot_upper_bound_holds', 'DW05-MUT-K102'),
 ('K103 结果事件一条都不许丢', COL,
  "        if err is not None:\n            kind = 'fail' if issubclass(err[0], test.failureException) \\\n                else 'error'\n            self._record(test, err, kind, subtest=subtest)",
  "        if err is not None and 'ValueError' not in str(err[0]):\n            kind = 'fail' if issubclass(err[0], test.failureException) \\\n                else 'error'\n            self._record(test, err, kind, subtest=subtest)",
  'test_collector_keeps_every_result_event', 'DW05-MUT-K103'),
 ('K103b 预期失败与意外成功须采集', COL,
  "    def addUnexpectedSuccess(self, test):\n        super().addUnexpectedSuccess(test)\n        self._note(test, 'unexpected_success',",
  "    def addUnexpectedSuccess(self, test):\n        super().addUnexpectedSuccess(test)\n        return self._note(test, 'skipped_on_purpose',",
  'test_collector_keeps_every_result_event', '意外成功那一类没采集'),
 ('K104 混着异常不算干净红', RUN,
  "    if errors:\n        return ('RED_WITH_ERRORS',",
  "    if False:\n        return ('RED_WITH_ERRORS',",
  'test_mixed_results_cannot_be_a_clean_red', 'DW05-MUT-K104'),
 ('K105 码按来源核两侧各一', REC,
  "    for side, idx in (('账本', led_int), ('独立采集', obs_int)):",
  "    for side, idx in (('账本', led_int), ('账本', obs_int)):",
  'test_each_code_has_a_fixture_that_triggers_only_it',
  '两侧读数不是各一条'),
 ('K106 README 的码数须与登记同步', THAR,
  "        'SEQ-MISSING': 'check_branch_facts',",
  "        'SEQ-MISSING': 'check_branch_facts',\n        'SEQ-EXTRA-UNREGISTERED': 'check_branch_facts',",
  'test_readme_records_the_actual_number_of_codes', 'DW05-MUT-K106'),
 ('K107 阈值不许自填', DEC,
  "        if want_edge != effective:",
  "        if False:",
  'test_self_filled_thresholds_cannot_reach_verified',
  'DW05-MUT-K107'),
 ('K108 预算边界须真被顶到', DEC,
  "            if widest < want_edge:",
  "            if False:",
  'test_byte_budget_cannot_be_witnessed_by_a_41_byte_field',
  'DW05-MUT-K108'),
 ('K109 同行重复字段须拒', DEC,
  "        for dup in sorted({n for n in names if names.count(n) > 1}):",
  "        for dup in []:",
  'test_duplicate_declared_field_in_one_line_is_rejected',
  '重复的自述字段没被拒'),
 ('K110 轮次码按实际来源核', REC,
  "    for side, src_key, idx in (('账本', 'enqueue_receipts', led_idx),\n                               ('独立采集', 'observed.receipts', obs_idx)):",
  "    for side, src_key, idx in (('账本', 'enqueue_receipts', led_idx),\n                               ('独立采集', 'observed.receipts', led_idx)):",
  'test_round_flag_single_side_bad_value_names_the_real_source',
  'DW05-MUT-K110'),
 ('K111 逐位诊断须点名原因位', REC,
  "        for key, cands in _device_slots(d):\n            slots.append((i, d.get('device'), key, cands))",
  "        for key, cands in _device_slots(d):\n            if key == 'enqueue_invalidated_reason':\n                continue\n            slots.append((i, d.get('device'), key, cands))",
  'test_gap_slots_name_the_reason_position', 'DW05-MUT-K111'),
 ('K112 事件计数不许崩在落盘前', RUN,
  "    out = {}\n    for bucket, kind in ((fails, 'fail'), (errors, 'error')):",
  "    out = {}\n    sorted(list(fails.items()) + list(errors.items()))\n    for bucket, kind in ((fails, 'fail'), (errors, 'error')):",
  'test_runner_writes_a_record_even_when_a_knife_blows_up',
  'TypeError',
  # 🔴 这把刀验的就是「同名事件按元组排序会比到 dict 上而抛 TypeError」——
  #    所以它的读数**是异常**，照登记制记（完整用例 id ＋ 真实异常类型 ＋
  #    最内抛出位置），MUST NOT 混进干净红。
  {'exc': 'TypeError',
   'test_id': 'tests.dw05-acceptance.test_dw05_acceptance_harness.'
              'ReconcileTests.test_runner_writes_a_record_even_when_a_knife'
              '_blows_up',
   'frame': 'mutations/run_mutations.py',
   'frame_func': 'events_per_test',
   'why': '事件计数那一处一旦回到「对元组排序」，就会在同名事件上比较 dict 并'
          '抛 TypeError——那正是上一版崩在落盘之前的根因。'}),
 ('K113 同父第二个异常不许被吞', RUN,
  "        n_events = len(errors[target].get('events') or [])\n        if n_events != 1:",
  "        n_events = len((errors[target].get('events') or [])[:1])\n        if n_events != 1:",
  'test_second_exception_under_one_parent_is_not_swallowed',
  'DW05-MUT-K113'),
 ('K114 边界输入须受控', DEC,
  "            if want_inputs is not None and blk.get('boundary_inputs') != \\\n                    want_inputs:",
  "            if False:",
  'test_real_output_with_wrong_boundary_inputs_is_rejected',
  'DW05-MUT-K114'),
 ('K115 合成片段不算产品读数', DEC,
  "        missing = [f for f in want\n                   if not re.search(rf'(^|\\s){re.escape(f)}=', line)]",
  "        missing = []",
  'test_synthetic_line_cannot_reach_verified', 'DW05-MUT-K115'),
 ('K116 采集来源须指向产品入口', DEC,
  "            if not cap_blk.get('entry') or not cap_blk.get('method'):",
  "            if False:",
  'test_capture_provenance_must_point_at_a_product_entry',
  'DW05-MUT-K116'),
 ('K117 捕获记录须三绑', DEC,
  "            if want_inputs is not None and cap_blk.get('inputs') != want_inputs:",
  "            if False:",
  'test_capture_record_binds_inputs_output_and_source', 'DW05-MUT-K117'),
 ('K118 合成字段不许见证预算', DEC,
  ["        if check_sample_is_real_product_output(line, cfg):\n            continue",
   "        if check_sample_batch(line, cfg):\n            continue"],
  ["        if False:\n            continue",
   "        if False and check_sample_batch(line, cfg):\n            continue"],
  'test_synthetic_128_byte_field_cannot_witness_the_budget',
  'DW05-MUT-K118'),
 ('K119 只从过校验的结果算边界', DEC,
  "        if check_sample_batch(line, cfg):\n            continue",
  "        if False:\n            continue",
  'test_boundary_stats_only_use_validated_records', 'DW05-MUT-K119'),
 ('K122 声明异常须恰好一条事件', RUN,
  "        if n_events != 1:\n            kinds = [e.get('exc_type')",
  "        if n_events > 1:\n            kinds = [e.get('exc_type')",
  'test_declared_error_requires_exactly_one_event', 'DW05-MUT-K122'),
 ('K123 自摘要不构成来源证明', DEC,
  "    if kind not in (ATTEST_REPLAY, ATTEST_EXTERNAL):",
  "    if False:",
  'test_self_digest_alone_is_not_a_source_proof', 'DW05-MUT-K123'),
 ('K125 合法转义预览不许误拒', DEC,
  "                    previews.append(\n                        len(decode_product_escapes(body[:-len(marker)])))",
  "                    previews.append(len(body[:-len(marker)]))",
  'test_legitimate_escaped_previews_are_not_rejected', 'DW05-MUT-K125'),
 ('K126 探测与判定同一份结果', DEC,
  "    probed = probe_effective_config_from_log(ok_records, cfg=cfg)",
  "    probed = probe_effective_config_from_log(records, cfg=cfg)",
  'test_probe_and_judgement_consume_the_same_records', 'DW05-MUT-K126'),
 ('K127 恢复失败须计入总结果', RUN,
  "    all_accounted = (ok + red_dec + err_dec == len(rows))\n    return 0 if (all_accounted and restored_ok) else 1",
  "    all_accounted = (ok + red_dec + err_dec == len(rows))\n    return 0 if all_accounted else 1",
  'test_pregeneration_failure_leaves_a_this_round_record',
  'DW05-MUT-K120'),
 ('K128 完整形状须逐字段核', DEC,
  "                bad = _product_field_shape_error(val, cfg)",
  "                bad = ''",
  'test_padded_masked_field_is_rejected_by_shape', 'DW05-MUT-K128'),
 ('K130 标记与指纹之间不许有额外空白', DEC,
  "        if head != head.rstrip():",
  "        if False:",
  'test_extra_whitespace_before_fingerprint_is_rejected',
  'DW05-MUT-K130'),
 ('K131 缺指纹的字段须逐字段拒', DEC,
  "    if raw_pre and isinstance(hex_len, int) and not has_fp:",
  "    if False:",
  'test_missing_fingerprint_on_one_field_is_rejected', 'DW05-MUT-K131'),
 ('K132 宽码点转义须按产品位数解（Cf 那道闸）', DEC,
  "                if unicodedata.category(ch) == 'Cf':",
  "                if False:",
  'test_wide_escapes_and_line_separator_are_not_rejected',
  'DW05-MUT-K132'),
 ('K133 记录只按物理换行划分', DEC,
  "    return re.split(r'\\r\\n|\\n|\\r', text or '')",
  "    return (text or '').splitlines()",
  'test_wide_escapes_and_line_separator_are_not_rejected',
  'DW05-MUT-K133'),
 ('K95 入仓补丁须能 git apply（改坏一份即红）', PATCH1,
  "-        if action in ACTIONS and OUTCOME_ACTION.get(outcome) != action:",
  "-        if action in ACTIONS and THIS_CONTEXT_DOES_NOT_EXIST:",
  'test_every_committed_patch_applies_cleanly', 'DW05-MUT-K95'),
 ('K135 预生成失败须保留本轮 ID', RUN,
  "    payload.update(extra or {})\n    (pathlib.Path(where or HERE) / RUN_STATUS_FILE).write_text(",
  "    payload.update({k: v for k, v in (extra or {}).items()\n                    if not (k == 'run_id' and phase == 'pregen')})\n    (pathlib.Path(where or HERE) / RUN_STATUS_FILE).write_text(",
  'test_run_status_fields_are_written_as_specified', 'DW05-MUT-K135'),
 ('K134 先存旧轮再立新轮', RUN,
  "    out = {'run_id': prev.get('run_id'), 'status': prev.get('status')}\n    if man.exists():",
  "    out = {'run_id': None, 'status': prev.get('status')}\n    if man.exists():",
  'test_previous_round_is_snapshotted_before_the_new_one',
  'DW05-MUT-K134'),
 ('K120a 本轮状态须带 run_id', RUN,
  "    payload = {'status': status, 'phase': phase, 'detail': detail}\n    payload.update(extra or {})\n    (pathlib.Path(where or HERE) / RUN_STATUS_FILE).write_text(",
  "    payload = {'status': status, 'phase': phase, 'detail': detail}\n    payload.update({k: v for k, v in (extra or {}).items()\n                    if k != 'previous_run_id'})\n    (pathlib.Path(where or HERE) / RUN_STATUS_FILE).write_text(",
  'test_run_status_fields_are_written_as_specified', 'DW05-MUT-K120'),
 ('K120b 清单首行须带本轮 ID', RUN,
  "    return f'# run_id={run_id}\\n' + '\\n'.join(lines) + '\\n'",
  "    return '\\n'.join(lines) + '\\n'",
  'test_run_status_fields_are_written_as_specified', 'DW05-MUT-K120'),
 ('K129 verified 不可达（恢复旧升级路径即红）', DEC,
  "    want_status = PRODUCT_PARTIAL\n    status = PRODUCT_FAILED if findings else want_status",
  "    want_status = PRODUCT_PARTIAL if not_observed else PRODUCT_VERIFIED\n    status = PRODUCT_FAILED if findings else want_status",
  'test_status_ceiling_is_asserted_not_just_the_exit_code',
  'DW05-MUT-K129'),
 ('K136 采集证明不许影响状态', DEC,
  "        attestation_notes += [f'{f}（thresholds.{key}）'\n                              for f in att_bad + att_prereq]",
  "        findings += [f'{f}（thresholds.{key}）' for f in att_bad]\n        attestation_notes += [f'{f}（thresholds.{key}）' for f in att_prereq]",
  'test_attestation_never_changes_the_status', 'DW05-MUT-K136'),
 ('K137 零宽空格后的字母不许被吞（独立刀：回到贪长解码）', DEC,
  ["            for width in (4, 5, 6):",
   "                if unicodedata.category(ch) == 'Cf':"],
  ["            for width in (6, 5, 4):",
   "                if False:"],
  'test_zero_width_space_followed_by_a_letter_is_not_swallowed',
  'DW05-MUT-K137'),
 ('K138 非法 attestation 形态须按具名失败', DEC,
  "    if not isinstance(att, dict):",
  "    if False:",
  'test_illegal_attestation_shape_is_a_named_failure', 'AttributeError',
  # 🔴 这把刀验的就是「撤掉形态判断之后，非空字符串会把报告崩在半路」——
  #    所以它的读数**是异常**，照登记制记（完整用例 id ＋ 真实异常类型 ＋
  #    最内抛出位置），MUST NOT 混进干净红。
  {'exc': 'AttributeError',
   'test_id': 'tests.dw05-acceptance.test_dw05_product_acceptance.'
              'ProductAcceptanceTests.'
              'test_illegal_attestation_shape_is_a_named_failure',
   'frame': 'harness/dw05_declared.py',
   'frame_func': 'check_capture_attestation',
   'why': '非法形态一旦不按具名失败处理，`att.get` 就会在 str 上抛 '
          'AttributeError，把整份报告断在半路。'}),
 ('K18d2 缺资格报 S24 即红', REC,
  "            if ek == VAL_MISSING and slot_matters(row, name,\n                                                  'device_eligible'):",
  "            if False:",
  'test_misreport_missing_eligibility_reported_as_s24_is_red',
  'DW05-MUT-K18d2'),
 ('K32 业务未知的 confirmed 带 S25 不许误红', REC,
  "            # 🔴 业务上的未知**一律不红**",
  "            if ck == VAL_UNKNOWN:\n                out.append(('reconcile_three_branches',\n                            f\"msg {mid} 设备 {name} 的 confirmed 是未知\"))\n            # 🔴 业务上的未知**一律不红**",
  'test_business_unknown_confirmed_with_s25_is_green', 'DW05-MUT-K32'),
 ('K33 好队列被闸门拒绝那一支不许误红', REC,
  "        if len(denied) == len(good):",
  "        if False:",
  'test_good_queue_but_gate_denied_is_green', 'DW05-MUT-K33'),
 ('K79 不许再按位数阈值一刀切', REC,
  "    slots = gap_slots(row)\n    matters = {}",
  "    slots = gap_slots(row)\n    matters = {}\n    if len(slots) > 12:\n        return {'<缺失位过多，保守判要紧>', None}, {}",
  'test_gap_decision_is_linear_not_capped_by_slot_count',
  'DW05-MUT-K79'),
 ('K20 遮蔽形状按完整形状判', DEC,
  "    return value == MASKED_MARKER + suffix",
  "    return value.startswith(MASKED_MARKER)",
  'test_s16_masked_shape_is_exact_not_prefix', 'DW05-MUT-K20'),
 ('K140 无刀条目须按实测在册', RUN,
  "    without = sorted(code for code, funcs in owners.items()\n"
  "                     if not (funcs & targets))",
  "    without = sorted(code for code, funcs in owners.items()\n"
  "                     if False)",
  'test_codes_without_a_dedicated_knife_are_listed_with_reasons',
  'DW05-MUT-K140'),
 ('K141 捕获记录须钉原始输出摘要', DEC,
  "            if not cap_blk.get('output_sha256'):",
  "            if False:",
  'test_capture_without_the_original_output_digest_is_rejected',
  'DW05-MUT-K141'),
 ('K142 报告层自摘要检查（已声明冗余）', DEC,
  "        if capture_record_digest(cap_blk) != cap_blk.get('record_sha256'):\n"
  "            findings.append(",
  "        if False:\n"
  "            findings.append(",
  'test_report_folds_in_the_capture_self_digest_check', 'DW05-MUT-K142',
  '已声明的冗余保护：同一构造在配置层 validate_product_log_config 的自摘要检查'
  '就被拦下，报告把配置层的红全数折进来，所以撤掉报告层'
  '这一处时宿主用例仍绿。签认 MUST 按配置层那一处核（刀 K141 的邻条同族）。'),
]


def sha(path):
    return hashlib.sha256(pathlib.Path(path).read_bytes()).hexdigest()[:12]


def knife_id(name):
    return name.split()[0]


def hunks_of(rel, old, new):
    """一把刀的全部下刀点。rel/old/new 可以是列表——**一条构造被两条判据各自
    拦下**时，只删一处不会红，必须把负责它的几处一并删掉，读数才说明问题。"""
    if isinstance(old, (list, tuple)):
        rels = rel if isinstance(rel, (list, tuple)) else [rel] * len(old)
        return list(zip(rels, old, new))
    return [(rel, old, new)]


def make_patch(rel, old, new):
    """生成这把刀的**原始补丁**（统一 diff），既落盘也用于复现。"""
    staged = {}
    for r, o, n in hunks_of(rel, old, new):
        cur = staged.setdefault(r, (SRC / r).read_text(encoding='utf-8'))
        assert cur.count(o) == 1, (r, 'anchor count', cur.count(o))
        staged[r] = cur.replace(o, n)
    diffs = []
    for r, after in staged.items():
        before = (SRC / r).read_text(encoding='utf-8')
        diffs.append(''.join(difflib.unified_diff(
            before.splitlines(keepends=True), after.splitlines(keepends=True),
            fromfile=f'a/tests/dw05-acceptance/{r}',
            tofile=f'b/tests/dw05-acceptance/{r}', n=3)))
    return None, ''.join(diffs)


def run_in_fresh_dir(patch=None, label='base'):
    """把整棵树拷进一个全新目录再跑。返回 (rc, failed, stderr, digests, stale)。"""
    with tempfile.TemporaryDirectory(prefix=f'dw05-knife-{label}-') as tmp:
        tmp = pathlib.Path(tmp)
        tree = tmp / 'tests' / 'dw05-acceptance'
        shutil.copytree(SRC, tree,
                        ignore=shutil.ignore_patterns('__pycache__', '*.pyc'))
        stale = list(tree.rglob('*.pyc')) + list(tree.rglob('__pycache__'))
        digests = {}
        if patch:
            for rel, old, new in hunks_of(*patch):
                f = tree / rel
                src = f.read_text(encoding='utf-8')
                assert src.count(old) == 1, (label, rel, src.count(old))
                digests.setdefault('before', sha(f))
                f.write_text(src.replace(old, new), encoding='utf-8')
                digests['after'] = sha(f)
        env = dict(os.environ, PYTHONDONTWRITEBYTECODE='1',
                   DW05_MUTATION_CHILD='1',
                   PYTHONPYCACHEPREFIX=str(tmp / 'pycache'),
                   # 🔴 隔离目录在仓外，产品源码对照那一条要知道仓根在哪；
                   #    不给它就只能报前置缺失，那条判据在刀下就验不出来。
                   # 🔴 已经给了就沿用：刀子自己也可能跑在一棵**副本**里，
                   #    那时按副本算出来的 ROOT 不是真仓根。
                   DW05_REPO_ROOT=(os.environ.get('DW05_REPO_ROOT')
                                   or str(ROOT)))
        # 🔴 结果从 _collect.py 的**结构化**输出里取（实际异常类型与最内抛出
        #    位置），不再从 unittest 的文本里认——文本可以伪装，对象不能。
        out = subprocess.run(
            [sys.executable, '-B',
             'tests/dw05-acceptance/mutations/_collect.py']
            + [f'tests/dw05-acceptance/{t}' for t in TEST_RELS],
            cwd=tmp, capture_output=True, text=True, env=env)
        # 🔴 FAIL（断言失败）与 ERROR（异常）MUST **分开**收：断言失败才是
        #    「判据红了」，异常只说明它崩了。两者的结构都从 JSON 里取。
        fails, errors, payload = {}, {}, {'total': 0, 'results': []}
        seen_marker = False
        for line in (out.stdout or '').splitlines():
            if line.startswith(COLLECT_MARKER):
                payload = json.loads(line[len(COLLECT_MARKER):])
                seen_marker = True
        if not seen_marker:
            # 🔴 收集器压根没吐出结构化结果（典型：补丁把判据件改出语法错，
            #    连导入都过不去）。这 MUST 当作**刀子本体出错**记下来，
            #    MUST NOT 当成「一条都没红」的假绿。
            raise RuntimeError(
                f'收集器没有吐出结构化结果（rc={out.returncode}）：'
                f'{(out.stderr or out.stdout or "")[-400:]}')
        extra = []
        for rec in payload.get('results', []):
            kind = rec['kind']
            if kind in ('expected_failure', 'unexpected_success'):
                extra.append(rec)
                continue
            bucket = fails if kind == 'fail' else errors
            slot = bucket.setdefault(rec['short'],
                                     {'full': rec['id'], 'body': [],
                                      'struct': rec, 'events': []})
            slot['events'].append(rec)
            slot['body'] = (slot['body'] + rec['text'].splitlines()) \
                if slot['body'] else rec['text'].splitlines()
            # 结构化那一份取**第一条**事件：登记制核的就是最先抛出的那一个
            slot['struct'] = slot['events'][0]
        if extra:
            errors.setdefault('__other_results__', {
                'full': '__other_results__', 'events': extra,
                'struct': {'frames': []},
                'body': [f"{r['kind']}: {r['id']}" for r in extra]})
        return (out.returncode, fails, errors,
                f'Ran {payload.get("total", 0)} tests',
                digests, len(stale))


def events_total(fails, errors):
    """这一轮收到的**结果事件**总条数。"""
    return sum(len(v.get('events') or [])
               for v in list(fails.values()) + list(errors.values()))


def events_per_test(fails, errors):
    """逐用例的事件条数。"""
    out = {}
    for bucket, kind in ((fails, 'fail'), (errors, 'error')):
        for name, slot in bucket.items():
            out[f'{name}[{kind}]'] = len(slot.get('events') or [])
    return {k: out[k] for k in sorted(out)}


RUN_STATUS_FILE = 'RUN-STATUS.json'


def manifest_text(run_id, lines):
    """判什么见断言。"""
    return f'# run_id={run_id}\n' + '\n'.join(lines) + '\n'


def snapshot_previous_round(where=None):
    """判什么见断言。"""
    base = pathlib.Path(where or HERE)
    prev = {}
    if (base / RUN_STATUS_FILE).exists():
        try:
            prev = json.loads(
                (base / RUN_STATUS_FILE).read_text(encoding='utf-8'))
        except ValueError:
            prev = {}
    man = base / 'MANIFEST.sha256'
    out = {'run_id': prev.get('run_id'), 'status': prev.get('status')}
    if man.exists():
        text = man.read_text(encoding='utf-8')
        out['manifest_sha256'] = hashlib.sha256(
            text.encode()).hexdigest()
        first = text.splitlines()[0] if text.splitlines() else ''
        out['manifest_run_id'] = (first[len('# run_id='):]
                                  if first.startswith('# run_id=') else None)
    return out


def new_run_id():
    """判什么见断言。"""
    import time
    digest = hashlib.sha256(
        '|'.join(knife_id(e[0]) for e in K).encode()).hexdigest()[:8]
    return f'{time.strftime("%Y%m%dT%H%M%SZ", time.gmtime())}-{os.getpid()}-{digest}'



def write_run_status(status, phase='', detail='', extra=None, where=None):
    """把这一轮的状态写进 `RUN-STATUS.json`。"""
    payload = {'status': status, 'phase': phase, 'detail': detail}
    payload.update(extra or {})
    (pathlib.Path(where or HERE) / RUN_STATUS_FILE).write_text(
        json.dumps(payload, ensure_ascii=False, indent=2) + '\n',
        encoding='utf-8')
    return payload


def summary_headline(ok, total, red_dec, err_dec):
    """汇总那句话的**唯一**出处（控制台与 SUMMARY.md 共用）。"""
    return (f'**干净目标红 {ok}/{total}**（纯断言失败、同轮无异常）；'
            f'另 {red_dec} 把 REDUNDANT_DECLARED（已声明的冗余保护）、'
            f'{err_dec} 把 ERROR_DECLARED（已登记「拿掉保护即抛异常」）。'
            f'🔴 ERROR_DECLARED **不是**干净红：异常不落在任何判据上，'
            f'这 {err_dec} 把 MUST NOT 并进上面那个数里一起宣称。')


def judge(name, target, marker, fails, errors, dig, stale, expect_error=False):
    """四件齐备的判定，连同判定依据一起返回，便于逐刀落盘。"""
    hit = target in fails
    err_hit = target in errors
    rec = fails.get(target) or errors.get(target) or {'body': []}
    body = '\n'.join(rec['body'])
    segs = []
    for ev in (rec.get('events') or [{'text': body}]):
        text = ev.get('text') or ''
        if '|| actual_findings=' in text:
            segs.append(text.split('|| actual_findings=', 1)[1]
                        .split('||', 1)[0])
    has_seg = bool(segs)
    act = '\n'.join(segs)
    _rec = (fails.get(target) or errors.get(target) or {}).get('struct') or {}
    loc = [f for f in _rec.get('frames', []) if f.get('func') == target]
    if dig.get('before') == dig.get('after'):
        return 'FALSE_GREEN', '补丁前后源码摘要相同，补丁没生效', body
    if stale:
        return 'FALSE_GREEN', f'隔离目录里竟有 {stale} 个陈旧 pyc', body
    if expect_error:
        want = expect_error
        if not err_hit:
            return ('FALSE_GREEN',
                    f'声明验的是「拿掉保护就抛异常」，但目标用例没进 ERROR'
                    f'（FAIL={sorted(fails)}／ERROR={sorted(errors)}）', body)
        if target in fails:
            return 'FALSE_GREEN', '目标用例同时进了 FAIL，结果不止一种', body
        n_events = len(errors[target].get('events') or [])
        if n_events != 1:
            kinds = [e.get('exc_type')
                     for e in (errors[target].get('events') or [])]
            return ('FALSE_GREEN',
                    f'目标用例下有 {n_events} 条异常事件（{kinds}）：登记这一档'
                    f'MUST **恰好等于一条**——多于一条说明第二条属未登记结果被吞，'
                    f'少于一条说明事件被清空而只剩结构', body)
        if sorted(errors) != [target] or fails:
            return ('FALSE_GREEN',
                    f'同一轮里还有别的未登记结果：FAIL={sorted(fails)}／'
                    f'ERROR={sorted(errors)}——声明只覆盖登记的那一条', body)
        rec = errors[target].get('struct') or {}
        full = rec.get('id') or errors[target]['full']
        if want.get('test_id') and full != want['test_id']:
            return ('FALSE_GREEN',
                    f'用例 id 与声明不符（实际 {full}／声明 '
                    f'{want["test_id"]}）', body)
        raised = rec.get('exc_type')
        if raised != want.get('exc'):
            return ('FALSE_GREEN',
                    f'真实异常类型是 {raised!r}，声明的是 {want.get("exc")!r}'
                    f'——正文里带那串字样不算数', body)
        if rec.get('chained') and not want.get('allow_chained'):
            return ('FALSE_GREEN',
                    '这条异常是**被包过**的（__cause__／__context__ 非空）：'
                    '同类包装 MUST NOT 冒领这一档', body)
        inner = rec.get('innermost') or {}
        want_file, want_func = want.get('frame'), want.get('frame_func')
        if want_file and not str(inner.get('file', '')).endswith(want_file):
            return ('FALSE_GREEN',
                    f'最内抛出位置在 {inner.get("file")!r}，声明的是 '
                    f'{want_file!r}——换个文件抛 MUST NOT 冒领', body)
        if want_func and inner.get('func') != want_func:
            return ('FALSE_GREEN',
                    f'最内抛出函数是 {inner.get("func")!r}，声明的是 '
                    f'{want_func!r}——同文件换个函数 MUST NOT 冒领', body)
        return ('ERROR_DECLARED',
                f'已登记：{raised} 自 {inner.get("file")}:{inner.get("func")}'
                f':{inner.get("line")}，用例 {full}——{want.get("why", "")}',
                body)
    if not hit:
        why = (f'目标用例 {target} 只进了 ERROR、没进 FAIL——它是崩了，不是红在'
               f'判据上') if err_hit else \
            f'目标用例 {target} 没红（FAIL={sorted(fails)}／ERROR={sorted(errors)}）'
        return 'FALSE_GREEN', why, body
    if has_seg and marker in act:
        return ('FALSE_GREEN',
                f'实际 findings 段里仍有 {marker!r}——判据没丢，这一红是别处来的',
                body)
    if not has_seg and marker not in body:
        return 'FALSE_GREEN', f'红了但整段输出里都没有 {marker!r}', body
    if not loc:
        return 'FALSE_GREEN', f'失败位置不在 {target} 自己的断言上', body
    if errors:
        return ('RED_WITH_ERRORS',
                f'目标用例是干净的断言失败，但同一轮里另有 {sorted(errors)} '
                f'抛了异常——异常不落在任何判据上，MUST NOT 记进 RED_OK', body)
    return 'RED_OK', '', body


def run_one(entry, write):
    """跑一把刀并返回它那一行记录（落盘与否由 write 决定）。"""
    name, rel, old, new, target, marker = entry[:6]
    note = entry[6] if len(entry) > 6 else None
    redundant = note if isinstance(note, str) else None
    expect_error = note if isinstance(note, dict) else None
    kid = knife_id(name)
    _after, patch_text = make_patch(rel, old, new)
    rc, fails, errors, _err, dig, stale = run_in_fresh_dir(
        (rel, old, new), label=kid)
    verdict, why, body = judge(name, target, marker, fails, errors,
                               dig, stale, expect_error=expect_error)
    if redundant and verdict == 'FALSE_GREEN' \
            and target not in fails and target not in errors:
        # 🔴 已**事先声明**的冗余保护：构造本身仍被别的判据直接拦下。
        # 这不是「顺手逮住所以不用管」，而是照实记：没有任何一条读数能把
        # 责任独占归给这一处，签认时 MUST 按声明里点名的那几条判据去核。
        verdict, why = 'REDUNDANT_DECLARED', redundant
    row = (kid, name, verdict, dig.get('before'), dig.get('after'),
           target, marker, sorted(fails), why, sorted(errors))
    print(f'{name}: {verdict} rc={rc} sha {dig.get("before")}->'
          f'{dig.get("after")} FAIL={len(fails)} ERROR={len(errors)} {why}')
    if write:
        (HERE / 'patches' / f'{kid}.patch').write_text(
            patch_text, encoding='utf-8')
        (HERE / 'out' / f'{kid}.txt').write_text(
            f'# {name}\n'
            f'target_test: {target}\n'
            f'expect_marker: {marker}\n'
            f'verdict: {verdict}\n'
            f'rc: {rc}\n'
            f'sha_before: {dig.get("before")}\n'
            f'sha_after: {dig.get("after")}\n'
            f'stale_pyc_in_isolated_dir: {stale}\n'
            f'assertion_failures: {sorted(fails)}\n'
            f'exceptions: {sorted(errors)}\n'
            f'result_events_total: {events_total(fails, errors)}\n'
            f'result_events_per_test: {events_per_test(fails, errors)}\n'
            f'full_ids_fail: {[v["full"] for v in fails.values()]}\n'
            f'full_ids_error: {[v["full"] for v in errors.values()]}\n'
            f'why_not_red_ok: {why or "(n/a)"}\n'
            f'--- target failure body ---\n{body}\n',
            encoding='utf-8')
    return row


def codes_to_owner_functions(where=None):
    """把两份判据件里的断言码映射到**它所在的最内层函数**（按 AST 取）。"""
    import ast as _ast
    import re as _re
    root = pathlib.Path(where) if where else SRC
    owners = {}
    for name in TEST_RELS:
        text = (root / name).read_text(encoding='utf-8')
        funcs = [n for n in _ast.walk(_ast.parse(text))
                 if isinstance(n, (_ast.FunctionDef, _ast.AsyncFunctionDef))]
        for no, line in enumerate(text.splitlines(), 1):
            for m in _re.finditer(r'DW05-MUT-(K[0-9a-z]+)', line):
                inner = None
                for f in funcs:
                    if f.lineno <= no <= (f.end_lineno or f.lineno) and (
                            inner is None or f.lineno > inner.lineno):
                        inner = f
                if inner is not None:
                    owners.setdefault(m.group(1), set()).add(inner.name)
    return owners


def code_census(where=None, table=None):
    """码的普查：总数、有刀的、没有专属变异的（名单按码排序）。"""
    owners = codes_to_owner_functions(where)
    targets = {entry[4] for entry in (K if table is None else table)}
    without = sorted(code for code, funcs in owners.items()
                     if not (funcs & targets))
    return {'codes_total': len(owners),
            'with_knife': len(owners) - len(without),
            'without_knife': without,
            'knives': len(K if table is None else table)}



def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument('--write', action='store_true',
                    help='把原始补丁与逐刀输出落盘进仓')
    ap.add_argument('--refresh-patches', action='store_true',
                    help='只按当前源码重出 patches/（不跑刀、不核基线）。'
                         '判据里有一条「每份补丁都要能 git apply 到固定头」，'
                         '源码一动那条就会先红，于是整轮刀跑不起来——这个口子'
                         '专门用来先把补丁刷新一遍。')
    ap.add_argument('--census', action='store_true',
                    help='打印断言码的普查（总数、有刀的、没有专属变异的名单）。'
                         '散文件里不写这些总数，一律由这个口子打印。')
    args = ap.parse_args(argv)

    if args.census:
        c = code_census()
        print(f"CODE_CENSUS codes_total={c['codes_total']} "
              f"with_knife={c['with_knife']} "
              f"without_knife={len(c['without_knife'])} knives={c['knives']}")
        print('without_knife_list=' + ' '.join(c['without_knife']))
        return 0

    if args.refresh_patches:
        (HERE / 'patches').mkdir(parents=True, exist_ok=True)
        for f in (HERE / 'patches').glob('*.patch'):
            f.unlink()
        for entry in K:
            name, rel, old, new = entry[0], entry[1], entry[2], entry[3]
            _a, patch_text = make_patch(rel, old, new)
            (HERE / 'patches' / f'{knife_id(name)}.patch').write_text(
                patch_text, encoding='utf-8')
        print(f'patches/ 已按当前源码重出 {len(K)} 份')
        return 0

    if args.write:
        prev_round = snapshot_previous_round()
        run_id = new_run_id()
        write_run_status('in_progress', phase='baseline',
                         extra={'run_id': run_id,
                                'previous_run_id': prev_round.get('run_id')})
    rc, fails, errors, err, _d, stale = run_in_fresh_dir(label='baseline')
    # 注：--write 时 patches/ 已在上面按当前源码写齐，所以基线读到的就是入仓那份。
    total = int([l for l in err.splitlines() if l.startswith('Ran ')][0].split()[1])
    print(f'BASELINE rc={rc} FAIL={sorted(fails)} ERROR={sorted(errors)} '
          f'隔离目录里的陈旧 pyc={stale} 用例数={total}')
    if rc != 0 or fails or errors:
        print('基线必须全绿，先修基线')
        if args.write:
            detail = (f'基线未全绿：FAIL={sorted(fails)}／ERROR={sorted(errors)}')
            write_run_status('failed', phase='baseline', detail=detail,
                             extra={'run_id': run_id})
            (HERE / 'MANIFEST.sha256').write_text(
                f'# 本轮（run_id={run_id}）在基线阶段就失败了：{detail}\n'
                f'# 这一行使旧清单立即作废——MUST NOT 拿它当本轮读数；\n'
                f'# 上一轮的清单与逐刀输出在 git 历史里（见上一轮那个 run_id）。\n',
                encoding='utf-8')
            (HERE / 'SUMMARY.md').write_text(
                f'# DW05 判据侧变异读数逐刀汇总\n\n'
                f'🔴 **本轮（run_id={run_id}）在基线阶段就失败了**：{detail}\n',
                encoding='utf-8')
        return 2

    if args.write:
        write_run_status('in_progress', phase='pregen')
        (HERE / 'out').mkdir(parents=True, exist_ok=True)
        old_files = sorted(f.name for f in (HERE / 'out').glob('*'))
        (HERE / 'REPLACED-NOTE.json').write_text(
            json.dumps({
                'replaced_run_id': prev_round.get('run_id'),
                'replaced_status': prev_round.get('status'),
                'replaced_out_files': len(old_files),
                'replaced_manifest_sha256': prev_round.get('manifest_sha256'),
                'replaced_manifest_run_id': prev_round.get('manifest_run_id'),
                'this_run_id': run_id,
                'where': '上一轮的 patches/、out/ 与清单，**如果那一轮已经提交**，'
                         '就在 git 历史里：按它那个 run_id（或清单首行的 '
                         '# run_id=）找对应提交即可取回',
                'not_retrievable': '🔴 **未提交的轮次取不回**：没进 Git 的那一轮'
                                   '被本轮覆写之后就没有了——这件事照实写在这里，'
                                   'MUST NOT 写成「都能取回」',
                'note': '本轮即将覆写 out/；这一份是「明确归档」那一步的留痕，'
                        '上一轮的身份与清单摘要是**在立新轮之前**读下来的',
            }, ensure_ascii=False, indent=2) + '\n', encoding='utf-8')
        for f in (HERE / 'out').glob('*'):
            f.unlink()
        (HERE / 'patches').mkdir(parents=True, exist_ok=True)
        try:
            for entry in K:
                _a, text = make_patch(entry[1], entry[2], entry[3])
                (HERE / 'patches' / f'{knife_id(entry[0])}.patch').write_text(
                    text, encoding='utf-8')
            stale_patches = {f.name
                             for f in (HERE / 'patches').glob('*.patch')} - \
                {f'{knife_id(e[0])}.patch' for e in K}
            for name in sorted(stale_patches):
                (HERE / 'patches' / name).unlink()
        except Exception as exc:
            detail = f'{type(exc).__name__}: {exc}'
            write_run_status('failed', phase='pregen', detail=detail,
                             extra={'run_id': run_id,
                                    'previous_run_id':
                                        prev_round.get('run_id')})
            (HERE / 'SUMMARY.md').write_text(
                f'# DW05 判据侧变异读数逐刀汇总\n\n'
                f'🔴 **本轮在预生成阶段就失败了**：{detail}\n\n'
                f'逐刀输出已清空（`out/` 为空），所以**上一轮的记录不会被当成这一'
                f'轮的结果**。补丁目录可能是半新半旧的，复核 MUST 以 '
                f'`RUN-STATUS.json` 里的 `status` 为准。\n',
                encoding='utf-8')
            print(f'🔴 预生成阶段失败：{detail}；已写下 RUN-STATUS 与 SUMMARY，'
                  f'并清空 out/ 使旧记录不可当作本轮结果')
            return 2


    rows = []
    runner_errors = []
    for entry in K:
        try:
            rows.append(run_one(entry, args.write))
        except Exception as exc:                      # 刀子本体出错也要留下记录
            kid = knife_id(entry[0])
            detail = f'{type(exc).__name__}: {exc}'
            runner_errors.append((kid, detail))
            rows.append((kid, entry[0], 'RUNNER_ERROR', None, None,
                         entry[4], entry[5], [], detail, []))
            if args.write:
                (HERE / 'out' / f'{kid}.txt').write_text(
                    f'# {entry[0]}\n'
                    f'target_test: {entry[4]}\n'
                    f'verdict: RUNNER_ERROR\n'
                    f'runner_error: {detail}\n'
                    f'--- traceback ---\n{traceback.format_exc()}\n',
                    encoding='utf-8')
            print(f'{entry[0]}: RUNNER_ERROR {detail}')
    rc, fails, errors, _err, _d, _s = run_in_fresh_dir(label='restored')
    print(f'RESTORED rc={rc} FAIL={sorted(fails)} ERROR={sorted(errors)}')
    restored_ok = (rc == 0 and not fails and not errors)
    if not restored_ok:
        print(f'🔴 还原之后仍有红：FAIL={sorted(fails)}／ERROR={sorted(errors)}'
              f'——这一轮 MUST NOT 报完成')
    if runner_errors:
        print('🔴 刀子本体出错（已各留一份记录）：'
              + '；'.join(f'{k}: {d}' for k, d in runner_errors))
    ok = sum(1 for r in rows if r[2] == 'RED_OK')
    red_dec = sum(1 for r in rows if r[2] == 'REDUNDANT_DECLARED')
    err_dec = sum(1 for r in rows if r[2] == 'ERROR_DECLARED')
    accepted = ('RED_OK', 'REDUNDANT_DECLARED', 'ERROR_DECLARED')
    print('SUMMARY ' + summary_headline(ok, len(rows), red_dec, err_dec))
    for r in rows:
        if r[2] not in accepted:
            print('  !!', r[1], r[2], r[8])

    if args.write:
        lines = ['# DW05 判据侧变异读数逐刀汇总', '',
                 f'基线用例数 {total}，还原后 rc={rc}；'
                 + summary_headline(ok, len(rows), red_dec, err_dec), '',
                 '按门槛四件齐备：新隔离目录、禁写字节码、核源码摘要、'
                 '核目标判据。每把刀的原始补丁在 `patches/`、逐刀输出在 `out/`。',
                 '',
                 '| 刀 | 判定 | 补丁前 sha | 补丁后 sha | 目标用例 | 期望红点 '
                 '| 断言失败数 | 异常数 |',
                 '|---|---|---|---|---|---|---|---|']
        for kid, name, verdict, b, a, target, marker, f_, _w, e_ in rows:
            lines.append(f'| {kid} | {verdict} | `{b}` | `{a}` | '
                         f'`{target}` | `{marker}` | {len(f_)} | {len(e_)} |')
        (HERE / 'SUMMARY.md').write_text('\n'.join(lines) + '\n',
                                         encoding='utf-8')
        write_run_status('complete' if (restored_ok and ok + red_dec + err_dec
                                        == len(rows)) else 'failed',
                         phase='done',
                         detail=summary_headline(ok, len(rows), red_dec,
                                                 err_dec),
                         extra={'run_id': run_id,
                                'previous_run_id': prev_round.get('run_id'),
                                'knives': len(rows),
                                'baseline_tests': total, 'clean_reds': ok,
                                'error_declared': err_dec,
                                'restored_ok': restored_ok,
                                'false_greens': [r[0] for r in rows
                                                 if r[2] not in accepted]})
        files = sorted(
            [p for p in HERE.rglob('*')
             if p.is_file() and p.name != 'MANIFEST.sha256'],
            key=lambda p: str(p.relative_to(HERE)))
        man = []
        for f in files:
            digest = hashlib.sha256(f.read_bytes()).hexdigest()
            man.append(f'{digest}  {f.relative_to(HERE)}')
        (HERE / 'MANIFEST.sha256').write_text(
            manifest_text(run_id, man), encoding='utf-8')
        print(f'证据已落盘：patches/{len(rows)} 份、out/{len(rows)} 份、'
              f'SUMMARY.md、MANIFEST.sha256（共 {len(files)} 个文件）')
    all_accounted = (ok + red_dec + err_dec == len(rows))
    return 0 if (all_accounted and restored_ok) else 1


if __name__ == '__main__':
    sys.exit(main())
