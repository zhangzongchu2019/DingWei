# 跳过格

以下逐项取自对应go test -json原始日志，跳过不计覆盖。canonical Python skip原因保留在canonical.log。

## m8-full

### TestChangeEvidenceConsoleBrowser

```text
=== RUN   TestChangeEvidenceConsoleBrowser
    console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
--- SKIP: TestChangeEvidenceConsoleBrowser (0.00s)
```

### TestMuxProductHTTP1EightSeats

```text
=== RUN   TestMuxProductHTTP1EightSeats
    console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
--- SKIP: TestMuxProductHTTP1EightSeats (0.00s)
```

### TestConsolePlatformPayloadDump

```text
=== RUN   TestConsolePlatformPayloadDump
    console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
--- SKIP: TestConsolePlatformPayloadDump (0.00s)
```

### TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel

```text
=== RUN   TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel
    console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
--- SKIP: TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel (0.00s)
```

### TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude

```text
=== RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude
2026/11/20 03:06:09 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:09 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude (0.15s)
```

### TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex

```text
=== RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex
2026/11/20 03:06:09 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:09 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex (0.15s)
```

### TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit

```text
=== RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit
2026/11/20 03:06:09 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:09 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit (0.15s)
```

### TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected
2026/11/20 03:06:09 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:09 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected (0.15s)
```

### TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm
2026/11/20 03:06:10 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:10 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm (0.15s)
```

### TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected
2026/11/20 03:06:10 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:10 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected (0.14s)
```

### TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm

```text
=== RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm
2026/11/20 03:06:10 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:10 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm (0.14s)
```

### TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread
2026/11/20 03:06:10 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:10 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread (0.15s)
```

### TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist
2026/11/20 03:06:10 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:10 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist (0.15s)
```

### TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread
2026/11/20 03:06:10 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:10 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread (0.15s)
```

### TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist

```text
=== RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist
2026/11/20 03:06:10 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:10 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist (0.15s)
```

### TestDeliveryACKActualCLICancelAtomicBoundary/claude

```text
=== RUN   TestDeliveryACKActualCLICancelAtomicBoundary/claude
2026/11/20 03:06:11 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:11 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/claude (0.15s)
```

### TestDeliveryACKActualCLICancelAtomicBoundary/codex

```text
=== RUN   TestDeliveryACKActualCLICancelAtomicBoundary/codex
2026/11/20 03:06:11 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:11 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/codex (0.15s)
```

### TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude

```text
=== RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude
2026/11/20 03:06:11 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:11 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude (0.23s)
```

### TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex

```text
=== RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex
2026/11/20 03:06:11 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:11 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex (0.23s)
```

### TestDeliveryACKActualCLILateWireTerminal

```text
=== RUN   TestDeliveryACKActualCLILateWireTerminal
2026/11/20 03:06:11 amr startup mode=route_all structured_failure_min_version=0.1.3.0
2026/11/20 03:06:11 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
    delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
--- SKIP: TestDeliveryACKActualCLILateWireTerminal (0.15s)
```

### TestFailureNoticeDriverTurnEndToEnd

```text
=== RUN   TestFailureNoticeDriverTurnEndToEnd
    failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
--- SKIP: TestFailureNoticeDriverTurnEndToEnd (0.00s)
```

### TestGroupReplyMCP

```text
=== RUN   TestGroupReplyMCP
    group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
--- SKIP: TestGroupReplyMCP (0.00s)
```

### TestHelperSelfUpdateEndToEnd/install_restart_confirm

```text
=== RUN   TestHelperSelfUpdateEndToEnd/install_restart_confirm
    helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
--- SKIP: TestHelperSelfUpdateEndToEnd/install_restart_confirm (0.00s)
```

### TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory

```text
=== RUN   TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory
    helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
--- SKIP: TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory (0.00s)
```

### TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason

```text
=== RUN   TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason
    helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
--- SKIP: TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason (0.00s)
```

### TestHelper0232MixedVersionEndToEnd

```text
=== RUN   TestHelper0232MixedVersionEndToEnd
    helper_update_e2e_test.go:55: explicit immutable release pins required
--- SKIP: TestHelper0232MixedVersionEndToEnd (0.00s)
```

### TestEnvelopeReadTimeoutEnvironmentChild

```text
=== RUN   TestEnvelopeReadTimeoutEnvironmentChild
    hub_timeout_contract_test.go:50: subprocess probe only
--- SKIP: TestEnvelopeReadTimeoutEnvironmentChild (0.00s)
```

### TestSessionHistoryTwentyAgentPublishP99

```text
=== RUN   TestSessionHistoryTwentyAgentPublishP99
    session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
--- SKIP: TestSessionHistoryTwentyAgentPublishP99 (0.00s)
```

### TestSpecMCPEndToEnd

```text
=== RUN   TestSpecMCPEndToEnd
    spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses
--- SKIP: TestSpecMCPEndToEnd (0.00s)
```

