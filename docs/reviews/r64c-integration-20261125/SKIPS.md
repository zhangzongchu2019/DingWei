# Go 具名 SKIP（不计通过）

## github.com/zhangzongchu2019/dingwei/cmd/workpulse / TestR64AArchiveChild

```text
=== RUN   TestR64AArchiveChild
    delivery_archive_readonly_test.go:158: standalone CLI subprocess helper
--- SKIP: TestR64AArchiveChild (0.00s)
```

## github.com/zhangzongchu2019/dingwei/cmd/workpulse / TestDCRAdditiveMigrationOldBinaryAndForward

```text
=== RUN   TestDCRAdditiveMigrationOldBinaryAndForward
    mcpgw_dcr_rollback_test.go:34: requires independently built frozen 4a349ee5 executable via DW_DCR_OLD_BINARY
--- SKIP: TestDCRAdditiveMigrationOldBinaryAndForward (0.00s)
```

## github.com/zhangzongchu2019/dingwei/cmd/workpulse / TestNPSessionPG8To9AndR50BinaryCompatibility

```text
=== RUN   TestNPSessionPG8To9AndR50BinaryCompatibility
    np_session_migration_binary_test.go:26: set independently built current and certified R50 binary paths
--- SKIP: TestNPSessionPG8To9AndR50BinaryCompatibility (0.00s)
```

## github.com/zhangzongchu2019/dingwei/cmd/workpulse / TestR31OldBinarySchemaReadCompatibility

```text
=== RUN   TestR31OldBinarySchemaReadCompatibility
    r31_rollback_compat_test.go:23: requires independently built R30 binary via R31_R30_BINARY
--- SKIP: TestR31OldBinarySchemaReadCompatibility (0.00s)
```

## github.com/zhangzongchu2019/dingwei/cmd/workpulse / TestHLCFaultProcessMatrix

```text
=== RUN   TestHLCFaultProcessMatrix
    shutdown_fault_process_test.go:94: isolated fault/watchdog runner tests/hlc/fault_matrix.py
--- SKIP: TestHLCFaultProcessMatrix (0.00s)
```

## github.com/zhangzongchu2019/dingwei/cmd/workpulse / TestHLCBindFailure

```text
=== RUN   TestHLCBindFailure
    shutdown_fault_process_test.go:329: isolated startup failure runner
--- SKIP: TestHLCBindFailure (0.00s)
```

## github.com/zhangzongchu2019/dingwei/cmd/workpulse / TestHLCLoadMatrix

```text
=== RUN   TestHLCLoadMatrix
    shutdown_load_test.go:563: isolated actual-process matrix: tests/hlc/process_matrix.py
--- SKIP: TestHLCLoadMatrix (0.00s)
```

## github.com/zhangzongchu2019/dingwei/cmd/workpulse / TestHLCS007Full

```text
=== RUN   TestHLCS007Full
    shutdown_mixed_fault_process_test.go:164: isolated full mixed fault: tests/hlc/s007_full.py
--- SKIP: TestHLCS007Full (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/store / TestConsoleTaskLegacyDODMigrationPendingProductionCount

```text
=== RUN   TestConsoleTaskLegacyDODMigrationPendingProductionCount
    console_task_lineage_test.go:135: K17 covers new writes only; legacy acceptance_json rows containing "DOD" await the production count before any 0049 migration decision
--- SKIP: TestConsoleTaskLegacyDODMigrationPendingProductionCount (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/store / TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling

```text
=== RUN   TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling
    console_task_lineage_test.go:139: future K7: enforce at the start gate using console_spec_task_acceptance, never acceptance_json; creation remains allowed with zero links until that timing is sealed
--- SKIP: TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/store / TestFeishuStickyOldHubMigrationRollbackCompatibility

```text
=== RUN   TestFeishuStickyOldHubMigrationRollbackCompatibility
    feishu_sticky_compat_test.go:116: R14_OLD_HUB_BINARY not supplied; exact-r48 compatibility fixture is run by the R14 evidence gate
--- SKIP: TestFeishuStickyOldHubMigrationRollbackCompatibility (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/store / TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy

```text
=== RUN   TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy
    task_dispatch_compat_test.go:196: exact-r48 binary not provided; supplied by the isolated R10 compatibility evidence gate
--- SKIP: TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/store / TestR10RestartChildAuthority

```text
=== RUN   TestR10RestartChildAuthority
    task_dispatch_restart_test.go:22: subprocess-only probe, exercised by TestR10SeparateProcessRestartPreservesAuthorityAndUnknownNotice
--- SKIP: TestR10RestartChildAuthority (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestChangeEvidenceConsoleBrowser

```text
=== RUN   TestChangeEvidenceConsoleBrowser
    console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
--- SKIP: TestChangeEvidenceConsoleBrowser (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestMuxProductHTTP1EightSeats

```text
=== RUN   TestMuxProductHTTP1EightSeats
    console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
--- SKIP: TestMuxProductHTTP1EightSeats (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestConsolePlatformPayloadDump

```text
=== RUN   TestConsolePlatformPayloadDump
    console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
--- SKIP: TestConsolePlatformPayloadDump (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel

```text
=== RUN   TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel
    console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
--- SKIP: TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude

```text
=== RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude
2026/11/25 05:52:21 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:21 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude (0.18s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex

```text
=== RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex
2026/11/25 05:52:21 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:21 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex (0.21s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit

```text
=== RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit
2026/11/25 05:52:21 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:21 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit (0.18s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected
2026/11/25 05:52:21 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:21 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected (0.18s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm
2026/11/25 05:52:22 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:22 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm (0.20s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected
2026/11/25 05:52:22 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:22 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected (0.19s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm
2026/11/25 05:52:22 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:22 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm (0.19s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread
2026/11/25 05:52:22 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:22 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread (0.20s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist
2026/11/25 05:52:22 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:22 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist (0.18s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread
2026/11/25 05:52:23 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:23 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread (0.19s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist
2026/11/25 05:52:23 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:23 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist (0.20s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLICancelAtomicBoundary/claude

```text
=== RUN   TestDeliveryACKActualCLICancelAtomicBoundary/claude
2026/11/25 05:52:23 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:23 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/claude (0.20s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLICancelAtomicBoundary/codex

```text
=== RUN   TestDeliveryACKActualCLICancelAtomicBoundary/codex
2026/11/25 05:52:23 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:23 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/codex (0.19s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude

```text
=== RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude
2026/11/25 05:52:23 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:23 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude (0.29s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex

```text
=== RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex
2026/11/25 05:52:24 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:24 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex (0.29s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestDeliveryACKActualCLILateWireTerminal

```text
=== RUN   TestDeliveryACKActualCLILateWireTerminal
2026/11/25 05:52:24 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/25 05:52:24 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLILateWireTerminal (0.18s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestFailureNoticeDriverTurnEndToEnd

```text
=== RUN   TestFailureNoticeDriverTurnEndToEnd
    failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
--- SKIP: TestFailureNoticeDriverTurnEndToEnd (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestGroupReplyMCP

```text
=== RUN   TestGroupReplyMCP
    group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
--- SKIP: TestGroupReplyMCP (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestHelperSelfUpdateEndToEnd/install_restart_confirm

```text
=== RUN   TestHelperSelfUpdateEndToEnd/install_restart_confirm
    helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
--- SKIP: TestHelperSelfUpdateEndToEnd/install_restart_confirm (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory

```text
=== RUN   TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory
    helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
--- SKIP: TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason

```text
=== RUN   TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason
    helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
--- SKIP: TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestHelper0232MixedVersionEndToEnd

```text
=== RUN   TestHelper0232MixedVersionEndToEnd
    helper_update_e2e_test.go:55: explicit immutable release pins required
--- SKIP: TestHelper0232MixedVersionEndToEnd (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestEnvelopeReadTimeoutEnvironmentChild

```text
=== RUN   TestEnvelopeReadTimeoutEnvironmentChild
    hub_timeout_contract_test.go:50: subprocess probe only
--- SKIP: TestEnvelopeReadTimeoutEnvironmentChild (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestSessionHistoryTwentyAgentPublishP99

```text
=== RUN   TestSessionHistoryTwentyAgentPublishP99
    session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
--- SKIP: TestSessionHistoryTwentyAgentPublishP99 (0.00s)
```

## github.com/zhangzongchu2019/dingwei/internal/m8 / TestSpecMCPEndToEnd

```text
=== RUN   TestSpecMCPEndToEnd
    spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses
--- SKIP: TestSpecMCPEndToEnd (0.00s)
```


helper 两profile与canonical Python27文件未见unittest SKIP；正式浏览器套件状态单列收据。真实飞书/现网验收未执行，见报告边界。
