# 整包 PG strict 的具名 SKIP

不是失败豁免。测试原始输出与触发条件逐项保留如下；未跳过 TestGroupReplyMCP。

## TestR64AArchiveChild

包：github.com/zhangzongchu2019/dingwei/cmd/workpulse

```text
=== RUN   TestR64AArchiveChild
delivery_archive_readonly_test.go:158: standalone CLI subprocess helper
--- SKIP: TestR64AArchiveChild (0.00s)
```

## TestDCRAdditiveMigrationOldBinaryAndForward

包：github.com/zhangzongchu2019/dingwei/cmd/workpulse

```text
=== RUN   TestDCRAdditiveMigrationOldBinaryAndForward
mcpgw_dcr_rollback_test.go:34: requires independently built frozen 4a349ee5 executable via DW_DCR_OLD_BINARY
--- SKIP: TestDCRAdditiveMigrationOldBinaryAndForward (0.00s)
```

## TestNPSessionPG8To9AndR50BinaryCompatibility

包：github.com/zhangzongchu2019/dingwei/cmd/workpulse

```text
=== RUN   TestNPSessionPG8To9AndR50BinaryCompatibility
np_session_migration_binary_test.go:26: set independently built current and certified R50 binary paths
--- SKIP: TestNPSessionPG8To9AndR50BinaryCompatibility (0.00s)
```

## TestR31OldBinarySchemaReadCompatibility

包：github.com/zhangzongchu2019/dingwei/cmd/workpulse

```text
=== RUN   TestR31OldBinarySchemaReadCompatibility
r31_rollback_compat_test.go:23: requires independently built R30 binary via R31_R30_BINARY
--- SKIP: TestR31OldBinarySchemaReadCompatibility (0.00s)
```

## TestHLCFaultProcessMatrix

包：github.com/zhangzongchu2019/dingwei/cmd/workpulse

```text
=== RUN   TestHLCFaultProcessMatrix
shutdown_fault_process_test.go:94: isolated fault/watchdog runner tests/hlc/fault_matrix.py
--- SKIP: TestHLCFaultProcessMatrix (0.00s)
```

## TestHLCBindFailure

包：github.com/zhangzongchu2019/dingwei/cmd/workpulse

```text
=== RUN   TestHLCBindFailure
shutdown_fault_process_test.go:329: isolated startup failure runner
--- SKIP: TestHLCBindFailure (0.00s)
```

## TestHLCLoadMatrix

包：github.com/zhangzongchu2019/dingwei/cmd/workpulse

```text
=== RUN   TestHLCLoadMatrix
shutdown_load_test.go:563: isolated actual-process matrix: tests/hlc/process_matrix.py
--- SKIP: TestHLCLoadMatrix (0.00s)
```

## TestHLCS007Full

包：github.com/zhangzongchu2019/dingwei/cmd/workpulse

```text
=== RUN   TestHLCS007Full
shutdown_mixed_fault_process_test.go:164: isolated full mixed fault: tests/hlc/s007_full.py
--- SKIP: TestHLCS007Full (0.00s)
```

## TestChangeEvidenceConsoleBrowser

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestChangeEvidenceConsoleBrowser
console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
--- SKIP: TestChangeEvidenceConsoleBrowser (0.00s)
```

## TestMuxProductHTTP1EightSeats

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestMuxProductHTTP1EightSeats
console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
--- SKIP: TestMuxProductHTTP1EightSeats (0.00s)
```

## TestConsolePlatformPayloadDump

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestConsolePlatformPayloadDump
console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
--- SKIP: TestConsolePlatformPayloadDump (0.00s)
```

## TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel
console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
--- SKIP: TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel (0.00s)
```

## TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude
2026/12/02 08:02:53 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:53 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude (0.18s)
```

## TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex
2026/12/02 08:02:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex (0.17s)
```

## TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit
2026/12/02 08:02:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit (0.18s)
```

## TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected
2026/12/02 08:02:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected (0.18s)
```

## TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm
2026/12/02 08:02:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm (0.18s)
```

## TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected
2026/12/02 08:02:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected (0.18s)
```

## TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm
2026/12/02 08:02:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm (0.18s)
```

## TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread
2026/12/02 08:02:55 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:55 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread (0.18s)
```

## TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist
2026/12/02 08:02:55 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:55 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist (0.20s)
```

## TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread
2026/12/02 08:02:55 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:55 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread (0.18s)
```

## TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist
2026/12/02 08:02:55 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:55 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist (0.18s)
```

## TestDeliveryACKActualCLICancelAtomicBoundary/claude

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLICancelAtomicBoundary/claude
2026/12/02 08:02:55 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:55 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/claude (0.18s)
```

## TestDeliveryACKActualCLICancelAtomicBoundary/codex

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLICancelAtomicBoundary/codex
2026/12/02 08:02:56 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:56 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/codex (0.18s)
```

## TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude
2026/12/02 08:02:56 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:56 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude (0.27s)
```

## TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex
2026/12/02 08:02:56 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:56 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex (0.27s)
```

## TestDeliveryACKActualCLILateWireTerminal

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestDeliveryACKActualCLILateWireTerminal
2026/12/02 08:02:56 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/12/02 08:02:56 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLILateWireTerminal (0.18s)
```

## TestFailureNoticeDriverTurnEndToEnd

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestFailureNoticeDriverTurnEndToEnd
failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
--- SKIP: TestFailureNoticeDriverTurnEndToEnd (0.00s)
```

## TestHelper0232MixedVersionEndToEnd

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestHelper0232MixedVersionEndToEnd
helper_update_e2e_test.go:55: explicit immutable release pins required
--- SKIP: TestHelper0232MixedVersionEndToEnd (0.00s)
```

## TestEnvelopeReadTimeoutEnvironmentChild

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestEnvelopeReadTimeoutEnvironmentChild
hub_timeout_contract_test.go:50: subprocess probe only
--- SKIP: TestEnvelopeReadTimeoutEnvironmentChild (0.00s)
```

## TestSessionHistoryTwentyAgentPublishP99

包：github.com/zhangzongchu2019/dingwei/internal/m8

```text
=== RUN   TestSessionHistoryTwentyAgentPublishP99
session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
--- SKIP: TestSessionHistoryTwentyAgentPublishP99 (0.00s)
```
