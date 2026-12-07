# L05a 整片需求与场景覆盖

SOURCE `e10a7dbbfb1ff52b021a06af5cf18084efa4c742`。此处“整片”仅指核准计划的独立输入安全内核；真实传输和首次注入不在本片。

全部8条Requirement、15个Scenario逐项对应下表，41个现有测试无遗漏；精确测试ID见COVERAGE.json。实际C1、真实CLI/WAN不从本地DTO或假写者测试推导通过。

| 场景 | 实跑测试 |
| --- | --- |
| L05A-001-S01 | `BoundKernelTests.test_passive_and_boot_not_ready_never_borrows_none_authority`；`BoundKernelTests.test_failed_boot_revokes_previous_binding_and_aborts_prepare` |
| L05A-001-S02 | `BoundKernelTests.test_rotation_waits_for_claimed_io_and_never_moves_old_bytes`；`BoundKernelTests.test_reconnect_rejects_old_input_without_translating_epoch`；`BoundKernelTests.test_disconnect_during_probe_writes_zero`；`BoundKernelTests.test_adapter_binding_replacement_is_not_silently_adopted` |
| L05A-001-S03 | `BoundKernelTests.test_original_coordinator_rotation_invalidates_kernel_binding`；`BoundKernelTests.test_original_coordinator_rotation_writes_no_old_input` |
| L05A-002-S01 | `LedgerTests.test_unknown_enter_never_reclaimed`；`LedgerTests.test_concurrent_claim_cas_one_winner`；`BoundKernelTests.test_duplicate_and_changed_body_have_one_physical_write`；`BoundKernelTests.test_unknown_partial_write_no_replay_or_error_body` |
| L05A-002-S02 | `LedgerTests.test_payload_hash_checked_at_claim`；`LedgerTests.test_pending_not_evicted_and_gaps_not_acknowledged`；`LedgerTests.test_epoch_change_invalidates_late_results`；`LedgerTests.test_bounded_history_never_replays_evicted_seq`；`LedgerTests.test_invalid_sequence_never_reserves_or_claims` |
| L05A-003-S01 | `BoundKernelTests.test_original_delivery_and_human_bytes_not_interleaved`；`BoundKernelTests.test_original_modal_and_direct_draft_guards_remain` |
| L05A-003-S02 | `BoundKernelTests.test_probe_starting_delivery_defers_human_before_first_byte`；`BoundKernelTests.test_disconnect_during_probe_writes_zero` |
| L05A-004-S01 | `BoundKernelTests.test_control_late_active_revokes_original_fast_grant`；`BoundKernelTests.test_control_grant_uses_original_prepare_and_finish_events` |
| L05A-004-S02 | `BoundKernelTests.test_control_gap_closes_unknown_activity_but_full_snapshot_can_jump`；`BoundKernelTests.test_first_activity_snapshot_required` |
| L05A-005-S01 | `BoundKernelTests.test_invalid_control_raw_and_input_limits_have_no_write`；`RawKernelTests.test_mode_is_immutable_for_same_seq` |
| L05A-006-S01 | `RawKernelTests.test_original_five_second_prepare_crosses_raw_deadline`；`RawKernelTests.test_hard_two_seconds_and_no_expired_enter_replay`；`RawKernelTests.test_original_physical_write_does_not_block_admission_timer_or_interleave`；`RawKernelTests.test_finish_before_deadline_flushes_in_order`；`RawKernelTests.test_real_timer_returns_held_keys_without_polling` |
| L05A-006-S02 | `RawKernelTests.test_started_write_unknown_queued_keys_unapplied_and_late_success_stays_unknown`；`RawKernelTests.test_partial_io_error_is_unknown_without_exception_text` |
| L05A-006-S03 | `RawKernelTests.test_four_kib_limit_does_not_silently_discard_existing_keys`；`RawKernelTests.test_raw_probe_cannot_outlive_deadline_or_disconnect`；`RawKernelTests.test_raw_keeps_original_modal_and_draft_guards` |
| L05A-007-S01 | `RawKernelTests.test_raw_enabled_single_write_and_closed_c1_results`；`RawKernelTests.test_manual_resume_uses_new_seq_without_advancing_applied_over_unapplied` |
| L05A-008-S01 | `RawKernelTests.test_result_backpressure_keeps_unacked_results`；`RawKernelTests.test_disconnect_returns_old_results_without_moving_input_to_new_writer`；`RawKernelTests.test_stale_timer_cannot_expire_new_connection` |

## 额外撤修公开探针

原raw-A两项公开探针保持；本轮补三项独立断言，均只作为复核证据而不改产品或canonical库存：raw默认关必须零写、unknown的固定DTO不能提示重发、未确认结果满槽必须拒收且零额外写。相应三刀须各红在具名AssertionError。

## 冻结设计映射

- 33775b52 §10.2：共享物理锁、4KiB/2s持有、事务不交错，对应003/006。
- 组长裁定A及追加L05-RAW-TIMEOUT-ADDENDUM：未写逐seq未应用、已开始未知、不自动重放、三结果固定文案，对应006/007。
- 同epoch/control_seq/input_seq、本地摘要/CAS/连续确认及断线保留，对应001/002/004/008。
- L04/P2f首次注入显式合同不以重复ACK或本地boot_ready替代。005维持被动库，无生产调用者。
