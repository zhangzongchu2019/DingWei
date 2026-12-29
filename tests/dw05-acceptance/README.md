# 0.5 第一批验收判据

两份入口：

- `test_dw05_acceptance_harness.py`：判据自己的校准。拿合成的好坏两类输入，核每条判据该绿时绿、该红时红。
- `test_dw05_product_acceptance.py`：产品验收的消费侧。

对账那一组判据各带唯一的断言码，登记在用例件的 `CODE_RESPONSIBILITY`：这 18 条判据的码各只负责一处。

覆盖四类最难测的事：崩溃窗口矩阵、信封两块与授权、注销期间的语义、时延口径；外加对账选支、设备凭据与常驻面的 token 与 IPC。判据实现在 `harness/`。

```bash
python3 tests/dw05-acceptance/test_dw05_acceptance_harness.py
python3 tests/dw05-acceptance/test_dw05_product_acceptance.py
python3 tests/dw05-acceptance/mutations/run_mutations.py            # 只跑刀，不落盘
python3 tests/dw05-acceptance/mutations/run_mutations.py --census   # 打印断言码普查
```

`product-log-config.json` 钉的是本分支的一个提交，判据要取那个提交里的源码来核，所以要完整克隆。

## 边界

- 判据侧只证明已交证据彼此一致，不证明采集独立；「已验证」这一档在这里不可达。
- 日志字节预算的边界没有在产品上实测，状态写未实测。
- 逐刀输出、运行状态与清单是运行记录，不进仓。核它们的几条用例在没有这些文件时具名跳过，跳过要登记在 `skips.tsv`、前提由 `skips.py` 自己核，见 `docs/criteria-private-side.md`。

## 判据的形状

每把刀的补丁在 `mutations/patches/`，编号相同。

| 编号 | 咬的是哪件事 | 红在哪一条 |
|---|---|---|
| `K1` | 动作与结果绑死 | `test_known_action_on_wrong_outcome_is_red` |
| `K2` | 有动作却无结果取值 | `test_unknown_stale_action_without_outcome_is_red` |
| `K3` | 续做待投不得补队列 | `test_pending_intent_must_not_resupply` |
| `K4` | 新结果取值在册 | `test_pending_intent_resume_passes` |
| `K10` | S11 优先于 S24（互斥） | `test_s11_s24_collision_reported_as_s24_is_red` |
| `K11` | S24 触发键须成立 | `test_s24_without_resumable_intent_is_red` |
| `K12` | S11 触发事实须拿得出 | `test_s11_without_queue_lost_record_is_red` |
| `K15` | 期望无动作的结果带动作即红 | `test_result_two_with_any_action_is_red` |
| `K16` | queue_ok 触发事实须拿得出 | `test_queue_ok_without_usable_receipt_is_red` |
| `K18` | 按全设备事实独立复算选支 | `test_misreport_good_queue_plus_intent_reported_as_s24_is_red` |
| `K18b` | 复算也核动作 | `test_misreport_right_outcome_wrong_action_is_red` |
| `K18c` | 结果三必须导出选支前事实 | `test_third_result_without_branch_facts_is_red` |
| `K18d` | 缺 confirmed 不算合资格意图 | `test_misreport_missing_confirmed_reported_as_s24_is_red` |
| `K18e` | 坏记录须先失效再选支 | `test_bad_record_not_invalidated_before_selection_is_red` |
| `K18f` | 失效次序须是一遍 | `test_invalidation_order_must_be_a_full_run` |
| `K18g` | 快照不得冒充坏记录 | `test_misreport_fake_queue_lost_in_facts_is_red` |
| `K21` | G1 好队列优先于 S11 | `test_g1_s11_with_a_good_queue_present_is_red` |
| `K22` | G2 已丢未失效不算好队列 | `test_g2_queue_ok_on_a_lost_but_live_record_is_red` |
| `K5` | 一律脱敏 | `test_s16_short_value_is_fully_masked` |
| `K6` | 两倍阈值严格大于 | `test_s16_preview_needs_strictly_more_than_twice_the_cap` |
| `K13` | 预览单位是码点 | `test_s16_length_is_counted_in_code_points` |
| `K7` | 指纹按消息限定 | `test_s16_fingerprint_is_per_message_and_keyed` |
| `K8` | 两种标记可分辨 | `test_s16_two_marks_are_distinguishable` |
| `K9` | 字节预算（缩短预览／退遮蔽） | `test_s16_over_budget_shortens_preview_and_keeps_marker` |
| `K35` | 产品日志出口读数不得被省成「参考函数跑过了」 | `test_s16_product_log_exit_reading_is_required_not_assumed` |
| `K36` | 截断形态按完整形状核 | `test_s16_truncated_shape_rejects_three_leaks` |
| `K14` | 按实际生效配置核同口径 | `test_s16_effective_config_matches_product_record` |
| `K17a` | 回退成单包含判断（专项＋K20 都红） | `test_s16_value_equal_to_masked_marker_is_not_false_red` |
| `K17b` | 保留形状检查另加包含检查（只专项红） | `test_s16_value_equal_to_masked_marker_is_not_false_red` |
| `K19` | 预算放不下即拒配置 | `test_s16_budget_too_small_rejects_the_config` |
| `K23` | 快照不得隐去活着的好队列 | `test_forged_facts_hiding_a_live_good_queue_is_red` |
| `K24` | 快照不得杜撰好队列 | `test_forged_facts_inventing_a_good_queue_is_red` |
| `K25` | 失效原因要与独立采集对上 | `test_forged_facts_swapping_revocation_for_queue_loss_is_red` |
| `K26` | 只给快照不给独立采集即红 | `test_facts_without_independent_observation_is_red` |
| `K27` | 只给独立采集不给快照即红 | `test_observation_without_facts_is_red` |
| `K28` | 两份证据须同一轮次 | `test_round_mismatch_between_facts_and_observation_is_red` |
| `K29` | 数值 0/1 是非法值不是布尔 | `test_numeric_zero_one_is_an_illegal_value_not_a_bool` |
| `K30` | 失效次序须是非布尔正整数 | `test_boolean_invalidation_seq_is_an_illegal_value` |
| `K31` | 快照里设备须唯一 | `test_duplicate_device_in_facts_is_an_illegal_value` |
| `K34` | 闸门拒绝须有独立读数 | `test_gate_denied_without_independent_gate_reading_is_red` |
| `K37` | 全集双向：一起隐去旧凭据 | `test_both_sources_hiding_a_ledger_receipt_is_red` |
| `K38` | 全集双向：一起虚构新凭据 | `test_both_sources_inventing_a_receipt_is_red` |
| `K39` | 坏记录须给非空凭据 ID | `test_bad_record_without_receipt_id_cannot_match_anything` |
| `K40` | 本轮新增不得冒充旧坏记录 | `test_new_in_round_receipt_posing_as_an_old_bad_record_is_red` |
| `K41` | 声称已失效须实际失效 | `test_bad_record_not_actually_invalidated_is_red` |
| `K42` | 撤绑配物理丢失为真是矛盾 | `test_revocation_with_queue_lost_true_is_a_conflict` |
| `K43` | 闸门决定两处相反即红 | `test_gate_decision_opposite_on_the_two_sides_is_red` |
| `K44` | 无入队却报坏记录是矛盾 | `test_no_enqueue_with_a_bad_record_is_a_semantic_conflict` |
| `K45` | 采集侧轮次须非布尔正整数 | `test_observed_round_as_bool_is_an_illegal_value` |
| `K46` | 采集侧设备须唯一 | `test_observed_duplicate_device_is_an_illegal_value` |
| `K47` | 混合空原因不得抛异常 | `test_mixed_reasons_with_none_do_not_raise` |
| `K48` | 实质性按全部事实算（未知） | `test_one_eligible_plus_one_unknown_reported_as_s24_is_green` |
| `K49` | 实质性按全部事实算（缺失） | `test_one_eligible_plus_one_missing_reported_as_s24_is_green` |
| `K50` | 产品留档自身须站得住 | `test_s16_product_config_record_must_stand_on_its_own` |
| `K51` | 真实 k=v 行须解析得出 | `test_s16_parses_real_product_log_lines_not_only_json` |
| `K52` | 从真实行探预览上限 | `test_s16_product_threshold_boundary_from_real_exit_shape` |
| `K53` | 没样本时须显式写未验证 | `test_s16_product_verification_defaults_to_unverified` |
| `K54` | check 报告须单列产品验收状态 | `test_s16_check_report_states_product_verification_status` |
| `K55` | 缺 has_pending 要纳入双算 | `test_missing_has_pending_is_an_evidence_gap` |
| `K56` | 缺 queue_lost 要纳入双算 | `test_missing_queue_lost_is_an_evidence_gap` |
| `K57` | 缺闸门决定要纳入双算 | `test_missing_gate_decision_is_an_evidence_gap` |
| `K58` | 缺失效原因跨两支 | `test_missing_invalidation_reason_straddles_two_branches` |
| `K59` | 事实位齐全不许误红 | `test_all_branch_facts_present_is_green` |
| `K60` | 旧坏凭据不许被隐去 | `test_snapshot_hiding_an_old_bad_receipt_is_red` |
| `K61` | 坏记录不许被改称撤绑 | `test_snapshot_relabelling_a_bad_receipt_as_revoked_is_red` |
| `K62` | 合资格意图不许被隐去 | `test_snapshot_hiding_an_eligible_intent_is_red` |
| `K63` | 意图索引不许尾条覆盖 | `test_duplicate_intent_for_one_device_is_red` |
| `K64` | 闸门索引不许尾条覆盖 | `test_duplicate_gate_decision_is_red` |
| `K65` | 意图字段类型须严格 | `test_intent_field_with_wrong_type_is_red` |
| `K66` | 断言码须唯一 | `test_assertion_codes_are_unique` |
| `K67` | 真实行须解析得出（标记后还有指纹） | `test_s16_real_admit_line_parses_more_than_zero_records` |
| `K68` | 样本须与提交和摘要绑定 | `test_s16_sample_must_be_bound_to_commit_and_digest` |
| `K69` | 逐字段预算检查（重锚：撤汇总那条仍绿、撤这条才红） | `test_per_field_budget_alone_is_red_on_a_47_byte_field` |
| `K70` | 无样本自称 verified 即失败 | `test_s16_declared_verified_without_evidence_is_failed` |
| `K71` | 上层须消费未验证那一栏 | `test_s16_check_report_states_product_verification_status` |
| `K72` | 只改快照的丢失位即红 | `test_snapshot_flipping_only_the_loss_bit_is_red` |
| `K73` | 数值 0 不得与严格 false 对上 | `test_numeric_zero_does_not_match_strict_false` |
| `K74` | 撤绑旧凭据不许被隐去 | `test_snapshot_hiding_a_revoked_old_receipt_is_red` |
| `K75` | 不合资格意图不许被隐去 | `test_snapshot_hiding_an_ineligible_intent_is_red` |
| `K76` | 集合外的闸门决定即红 | `test_observed_gate_for_an_alien_device_is_red` |
| `K77` | 无关缺失位不许误红别台 | `test_irrelevant_gap_does_not_red_another_device` |
| `K78` | 定不下来须明确报证据不足 | `test_undecidable_row_reports_evidence_shortfall` |
| `K80a` | 交换两码即红（责任位置） | `test_assertion_codes_bind_to_a_single_responsible_site` |
| `K80b` | 码搬进注释即红 | `test_assertion_codes_bind_to_a_single_responsible_site` |
| `K81a` | 撤掉目标保护即红（单触发） | `test_each_code_has_a_fixture_that_triggers_only_it` |
| `K82` | 声明异常要按登记核（不许当逃生门） | `test_error_declared_is_a_registration_not_an_escape_hatch` |
| `K83` | 汇总不许把声明异常说成干净红 | `test_runner_summary_does_not_call_declared_errors_clean_reds` |
| `K84` | 产品验收调用须被上层调起并消费 | `test_cli_runs_and_prints_a_consumable_line` |
| `K85` | 三档状态与退出码的映射 | `test_exit_code_maps_the_three_statuses` |
| `K87` | 门槛状态须结构化单列 | `test_thresholds_are_structured_not_a_prose_hint` |
| `K88` | 未标记的自述字段不许被跳过 | `test_unmarked_declared_field_in_a_real_line_is_red` |
| `K89` | 手造裸字段不算产品读数 | `test_handmade_bare_fields_are_not_product_readings` |
| `K90` | 留档须经产品源码对照 | `test_artifact_is_checked_against_product_source` |
| `K91` | 两位才到得了的分支不许当成定下来 | `test_two_bit_only_branch_is_not_mistaken_for_decided` |
| `K93` | 别台的凭据 ID 不许充数 | `test_device_referencing_another_devices_receipt_is_red` |
| `K94` | created_in_round 须是严格布尔 | `test_created_in_round_must_be_explicit_on_both_sides` |
| `K96` | 只改状态位不许达标 | `test_only_flipping_the_status_bit_cannot_reach_rc_zero` |
| `K97` | 源码前置缺失不许达标 | `test_nonexistent_commit_cannot_reach_rc_zero` |
| `K98` | 残缺样本逐字段拒绝 | `test_truncated_or_empty_field_sample_is_rejected` |
| `K100` | 原因位须按条件展开 | `test_device_roles_match_an_independent_oracle` |
| `K102` | 每台设备的位数上界 | `test_device_slot_upper_bound_holds` |
| `K103` | 结果事件一条都不许丢 | `test_collector_keeps_every_result_event` |
| `K103b` | 预期失败与意外成功须采集 | `test_collector_keeps_every_result_event` |
| `K104` | 混着异常不算干净红 | `test_mixed_results_cannot_be_a_clean_red` |
| `K105` | 码按来源核两侧各一 | `test_each_code_has_a_fixture_that_triggers_only_it` |
| `K106` | README 的码数须与登记同步 | `test_readme_records_the_actual_number_of_codes` |
| `K107` | 阈值不许自填 | `test_self_filled_thresholds_cannot_reach_verified` |
| `K108` | 预算边界须真被顶到 | `test_byte_budget_cannot_be_witnessed_by_a_41_byte_field` |
| `K109` | 同行重复字段须拒 | `test_duplicate_declared_field_in_one_line_is_rejected` |
| `K110` | 轮次码按实际来源核 | `test_round_flag_single_side_bad_value_names_the_real_source` |
| `K111` | 逐位诊断须点名原因位 | `test_gap_slots_name_the_reason_position` |
| `K112` | 事件计数不许崩在落盘前 | `test_runner_writes_a_record_even_when_a_knife_blows_up` |
| `K113` | 同父第二个异常不许被吞 | `test_second_exception_under_one_parent_is_not_swallowed` |
| `K114` | 边界输入须受控 | `test_real_output_with_wrong_boundary_inputs_is_rejected` |
| `K115` | 合成片段不算产品读数 | `test_synthetic_line_cannot_reach_verified` |
| `K116` | 采集来源须指向产品入口 | `test_capture_provenance_must_point_at_a_product_entry` |
| `K117` | 捕获记录须三绑 | `test_capture_record_binds_inputs_output_and_source` |
| `K118` | 合成字段不许见证预算 | `test_synthetic_128_byte_field_cannot_witness_the_budget` |
| `K119` | 只从过校验的结果算边界 | `test_boundary_stats_only_use_validated_records` |
| `K122` | 声明异常须恰好一条事件 | `test_declared_error_requires_exactly_one_event` |
| `K123` | 自摘要不构成来源证明 | `test_self_digest_alone_is_not_a_source_proof` |
| `K125` | 合法转义预览不许误拒 | `test_legitimate_escaped_previews_are_not_rejected` |
| `K126` | 探测与判定同一份结果 | `test_probe_and_judgement_consume_the_same_records` |
| `K127` | 恢复失败须计入总结果 | `test_pregeneration_failure_leaves_a_this_round_record` |
| `K128` | 完整形状须逐字段核 | `test_padded_masked_field_is_rejected_by_shape` |
| `K130` | 标记与指纹之间不许有额外空白 | `test_extra_whitespace_before_fingerprint_is_rejected` |
| `K131` | 缺指纹的字段须逐字段拒 | `test_missing_fingerprint_on_one_field_is_rejected` |
| `K132` | 宽码点转义须按产品位数解（Cf 那道闸） | `test_wide_escapes_and_line_separator_are_not_rejected` |
| `K133` | 记录只按物理换行划分 | `test_wide_escapes_and_line_separator_are_not_rejected` |
| `K95` | 入仓补丁须能 git apply（改坏一份即红） | `test_every_committed_patch_applies_cleanly` |
| `K135` | 预生成失败须保留本轮 ID | `test_run_status_fields_are_written_as_specified` |
| `K134` | 先存旧轮再立新轮 | `test_previous_round_is_snapshotted_before_the_new_one` |
| `K120a` | 本轮状态须带 run_id | `test_run_status_fields_are_written_as_specified` |
| `K120b` | 清单首行须带本轮 ID | `test_run_status_fields_are_written_as_specified` |
| `K129` | verified 不可达（恢复旧升级路径即红） | `test_status_ceiling_is_asserted_not_just_the_exit_code` |
| `K136` | 采集证明不许影响状态 | `test_attestation_never_changes_the_status` |
| `K137` | 零宽空格后的字母不许被吞（独立刀：回到贪长解码） | `test_zero_width_space_followed_by_a_letter_is_not_swallowed` |
| `K138` | 非法 attestation 形态须按具名失败 | `test_illegal_attestation_shape_is_a_named_failure` |
| `K18d2` | 缺资格报 S24 即红 | `test_misreport_missing_eligibility_reported_as_s24_is_red` |
| `K32` | 业务未知的 confirmed 带 S25 不许误红 | `test_business_unknown_confirmed_with_s25_is_green` |
| `K33` | 好队列被闸门拒绝那一支不许误红 | `test_good_queue_but_gate_denied_is_green` |
| `K79` | 不许再按位数阈值一刀切 | `test_gap_decision_is_linear_not_capped_by_slot_count` |
| `K20` | 遮蔽形状按完整形状判 | `test_s16_masked_shape_is_exact_not_prefix` |
| `K140` | 无刀条目须按实测在册 | `test_codes_without_a_dedicated_knife_are_listed_with_reasons` |
| `K141` | 捕获记录须钉原始输出摘要 | `test_capture_without_the_original_output_digest_is_rejected` |
| `K142` | 报告层自摘要检查（已声明冗余） | `test_report_folds_in_the_capture_self_digest_check` |
