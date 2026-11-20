# 条件 SKIP 原样登记

下列来自正式全门JSONL；同一用例五轮重复保留于各轮元数据，这里按门逐项登记。N6 driver 条件另以锁定 Python 实跑补足。

## cmd-full

- `TestDCRAdditiveMigrationOldBinaryAndForward`
  === RUN   TestDCRAdditiveMigrationOldBinaryAndForward
      mcpgw_dcr_rollback_test.go:34: requires independently built frozen 4a349ee5 executable via DW_DCR_OLD_BINARY
  --- SKIP: TestDCRAdditiveMigrationOldBinaryAndForward (0.00s)
- `TestNPSessionPG8To9AndR50BinaryCompatibility`
  === RUN   TestNPSessionPG8To9AndR50BinaryCompatibility
      np_session_migration_binary_test.go:26: set independently built current and certified R50 binary paths
  --- SKIP: TestNPSessionPG8To9AndR50BinaryCompatibility (0.00s)
- `TestR31OldBinarySchemaReadCompatibility`
  === RUN   TestR31OldBinarySchemaReadCompatibility
      r31_rollback_compat_test.go:23: requires independently built R30 binary via R31_R30_BINARY
  --- SKIP: TestR31OldBinarySchemaReadCompatibility (0.00s)
- `TestHLCFaultProcessMatrix`
  === RUN   TestHLCFaultProcessMatrix
      shutdown_fault_process_test.go:94: isolated fault/watchdog runner tests/hlc/fault_matrix.py
  --- SKIP: TestHLCFaultProcessMatrix (0.00s)
- `TestHLCBindFailure`
  === RUN   TestHLCBindFailure
      shutdown_fault_process_test.go:329: isolated startup failure runner
  --- SKIP: TestHLCBindFailure (0.00s)
- `TestHLCLoadMatrix`
  === RUN   TestHLCLoadMatrix
      shutdown_load_test.go:563: isolated actual-process matrix: tests/hlc/process_matrix.py
  --- SKIP: TestHLCLoadMatrix (0.00s)
- `TestHLCS007Full`
  === RUN   TestHLCS007Full
      shutdown_mixed_fault_process_test.go:164: isolated full mixed fault: tests/hlc/s007_full.py
  --- SKIP: TestHLCS007Full (0.00s)

## store-full

- `TestConsoleTaskLegacyDODMigrationPendingProductionCount`
  === RUN   TestConsoleTaskLegacyDODMigrationPendingProductionCount
      console_task_lineage_test.go:135: K17 covers new writes only; legacy acceptance_json rows containing "DOD" await the production count before any 0049 migration decision
  --- SKIP: TestConsoleTaskLegacyDODMigrationPendingProductionCount (0.00s)
- `TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling`
  === RUN   TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling
      console_task_lineage_test.go:139: future K7: enforce at the start gate using console_spec_task_acceptance, never acceptance_json; creation remains allowed with zero links until that timing is sealed
  --- SKIP: TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling (0.00s)
- `TestFeishuStickyOldHubMigrationRollbackCompatibility`
  === RUN   TestFeishuStickyOldHubMigrationRollbackCompatibility
      feishu_sticky_compat_test.go:116: R14_OLD_HUB_BINARY not supplied; exact-r48 compatibility fixture is run by the R14 evidence gate
  --- SKIP: TestFeishuStickyOldHubMigrationRollbackCompatibility (0.00s)
- `TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy`
  === RUN   TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy
      task_dispatch_compat_test.go:196: exact-r48 binary not provided; supplied by the isolated R10 compatibility evidence gate
  --- SKIP: TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy (0.00s)
- `TestR10RestartChildAuthority`
  === RUN   TestR10RestartChildAuthority
      task_dispatch_restart_test.go:22: subprocess-only probe, exercised by TestR10SeparateProcessRestartPreservesAuthorityAndUnknownNotice
  --- SKIP: TestR10RestartChildAuthority (0.00s)

## oauth-wire-full

- `TestBrowserAuthorizeChainReachesLoopback`
  === RUN   TestBrowserAuthorizeChainReachesLoopback
      browser_e2e_test.go:31: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
  --- SKIP: TestBrowserAuthorizeChainReachesLoopback (0.00s)
- `TestBrowserCallbackExplainsMissingTarget`
  === RUN   TestBrowserCallbackExplainsMissingTarget
      browser_e2e_test.go:35: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
  --- SKIP: TestBrowserCallbackExplainsMissingTarget (0.00s)
- `TestBrowserClaudeCodeLocalhostConsentChains/immediate-302`
  === RUN   TestBrowserClaudeCodeLocalhostConsentChains/immediate-302
      browser_e2e_test.go:168: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
  --- SKIP: TestBrowserClaudeCodeLocalhostConsentChains/immediate-302 (0.00s)
- `TestBrowserClaudeCodeLocalhostConsentChains/consent-page`
  === RUN   TestBrowserClaudeCodeLocalhostConsentChains/consent-page
      browser_e2e_test.go:168: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
  --- SKIP: TestBrowserClaudeCodeLocalhostConsentChains/consent-page (0.00s)
- `TestBrowserCodexIPLoopbackConsentChains/immediate-302`
  === RUN   TestBrowserCodexIPLoopbackConsentChains/immediate-302
      browser_e2e_test.go:178: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
  --- SKIP: TestBrowserCodexIPLoopbackConsentChains/immediate-302 (0.00s)
- `TestBrowserCodexIPLoopbackConsentChains/consent-page`
  === RUN   TestBrowserCodexIPLoopbackConsentChains/consent-page
      browser_e2e_test.go:178: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
  --- SKIP: TestBrowserCodexIPLoopbackConsentChains/consent-page (0.00s)

## m8-full-r1

- `TestChangeEvidenceConsoleBrowser`
  === RUN   TestChangeEvidenceConsoleBrowser
      console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
  --- SKIP: TestChangeEvidenceConsoleBrowser (0.00s)
- `TestMuxProductHTTP1EightSeats`
  === RUN   TestMuxProductHTTP1EightSeats
      console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
  --- SKIP: TestMuxProductHTTP1EightSeats (0.00s)
- `TestConsolePlatformPayloadDump`
  === RUN   TestConsolePlatformPayloadDump
      console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
  --- SKIP: TestConsolePlatformPayloadDump (0.00s)
- `TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel`
  === RUN   TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel
      console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
  --- SKIP: TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel (0.00s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude
  2026/11/20 14:57:00 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:00 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude (0.18s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex
  2026/11/20 14:57:00 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:00 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex (0.20s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit
  2026/11/20 14:57:00 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:00 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit (0.18s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected
  2026/11/20 14:57:00 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:00 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected (0.20s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm
  2026/11/20 14:57:00 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:00 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm (0.21s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected
  2026/11/20 14:57:01 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:01 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected (0.19s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm
  2026/11/20 14:57:01 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:01 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm (0.18s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread
  2026/11/20 14:57:01 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:01 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread (0.20s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist
  2026/11/20 14:57:01 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:01 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist (0.21s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread
  2026/11/20 14:57:01 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:01 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread (0.20s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist
  2026/11/20 14:57:02 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:02 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist (0.19s)
- `TestDeliveryACKActualCLICancelAtomicBoundary/claude`
  === RUN   TestDeliveryACKActualCLICancelAtomicBoundary/claude
  2026/11/20 14:57:02 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:02 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/claude (0.18s)
- `TestDeliveryACKActualCLICancelAtomicBoundary/codex`
  === RUN   TestDeliveryACKActualCLICancelAtomicBoundary/codex
  2026/11/20 14:57:02 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:02 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/codex (0.18s)
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude`
  === RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude
  2026/11/20 14:57:02 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:02 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude (0.30s)
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex`
  === RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex
  2026/11/20 14:57:02 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:02 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex (0.32s)
- `TestDeliveryACKActualCLILateWireTerminal`
  === RUN   TestDeliveryACKActualCLILateWireTerminal
  2026/11/20 14:57:03 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 14:57:03 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILateWireTerminal (0.21s)
- `TestFailureNoticeDriverTurnEndToEnd`
  === RUN   TestFailureNoticeDriverTurnEndToEnd
      failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
  --- SKIP: TestFailureNoticeDriverTurnEndToEnd (0.00s)
- `TestGroupReplyMCP`
  === RUN   TestGroupReplyMCP
      group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
  --- SKIP: TestGroupReplyMCP (0.00s)
- `TestHelperSelfUpdateEndToEnd/install_restart_confirm`
  === RUN   TestHelperSelfUpdateEndToEnd/install_restart_confirm
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/install_restart_confirm (0.00s)
- `TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory`
  === RUN   TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory (0.00s)
- `TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason`
  === RUN   TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason (0.00s)
- `TestHelper0232MixedVersionEndToEnd`
  === RUN   TestHelper0232MixedVersionEndToEnd
      helper_update_e2e_test.go:55: explicit immutable release pins required
  --- SKIP: TestHelper0232MixedVersionEndToEnd (0.00s)
- `TestEnvelopeReadTimeoutEnvironmentChild`
  === RUN   TestEnvelopeReadTimeoutEnvironmentChild
      hub_timeout_contract_test.go:50: subprocess probe only
  --- SKIP: TestEnvelopeReadTimeoutEnvironmentChild (0.00s)
- `TestSessionHistoryTwentyAgentPublishP99`
  === RUN   TestSessionHistoryTwentyAgentPublishP99
      session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
  --- SKIP: TestSessionHistoryTwentyAgentPublishP99 (0.00s)
- `TestSpecMCPEndToEnd`
  === RUN   TestSpecMCPEndToEnd
      spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses
  --- SKIP: TestSpecMCPEndToEnd (0.00s)

## m8-full-r2

- `TestChangeEvidenceConsoleBrowser`
  === RUN   TestChangeEvidenceConsoleBrowser
      console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
  --- SKIP: TestChangeEvidenceConsoleBrowser (0.00s)
- `TestMuxProductHTTP1EightSeats`
  === RUN   TestMuxProductHTTP1EightSeats
      console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
  --- SKIP: TestMuxProductHTTP1EightSeats (0.00s)
- `TestConsolePlatformPayloadDump`
  === RUN   TestConsolePlatformPayloadDump
      console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
  --- SKIP: TestConsolePlatformPayloadDump (0.00s)
- `TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel`
  === RUN   TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel
      console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
  --- SKIP: TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel (0.00s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude
  2026/11/20 15:03:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude (0.19s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex
  2026/11/20 15:03:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex (0.18s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit
  2026/11/20 15:03:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit (0.18s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected
  2026/11/20 15:03:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected (0.18s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm
  2026/11/20 15:03:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm (0.17s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected
  2026/11/20 15:03:54 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:54 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected (0.19s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm
  2026/11/20 15:03:55 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:55 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm (0.20s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread
  2026/11/20 15:03:55 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:55 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread (0.20s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist
  2026/11/20 15:03:55 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:55 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist (0.22s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread
  2026/11/20 15:03:55 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:55 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread (0.20s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist
  2026/11/20 15:03:55 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:55 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist (0.18s)
- `TestDeliveryACKActualCLICancelAtomicBoundary/claude`
  === RUN   TestDeliveryACKActualCLICancelAtomicBoundary/claude
  2026/11/20 15:03:56 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:56 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/claude (0.19s)
- `TestDeliveryACKActualCLICancelAtomicBoundary/codex`
  === RUN   TestDeliveryACKActualCLICancelAtomicBoundary/codex
  2026/11/20 15:03:56 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:56 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/codex (0.18s)
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude`
  === RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude
  2026/11/20 15:03:56 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:56 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude (0.30s)
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex`
  === RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex
  2026/11/20 15:03:56 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:56 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex (0.31s)
- `TestDeliveryACKActualCLILateWireTerminal`
  === RUN   TestDeliveryACKActualCLILateWireTerminal
  2026/11/20 15:03:57 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:03:57 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILateWireTerminal (0.20s)
- `TestFailureNoticeDriverTurnEndToEnd`
  === RUN   TestFailureNoticeDriverTurnEndToEnd
      failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
  --- SKIP: TestFailureNoticeDriverTurnEndToEnd (0.00s)
- `TestGroupReplyMCP`
  === RUN   TestGroupReplyMCP
      group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
  --- SKIP: TestGroupReplyMCP (0.00s)
- `TestHelperSelfUpdateEndToEnd/install_restart_confirm`
  === RUN   TestHelperSelfUpdateEndToEnd/install_restart_confirm
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/install_restart_confirm (0.00s)
- `TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory`
  === RUN   TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory (0.00s)
- `TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason`
  === RUN   TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason (0.00s)
- `TestHelper0232MixedVersionEndToEnd`
  === RUN   TestHelper0232MixedVersionEndToEnd
      helper_update_e2e_test.go:55: explicit immutable release pins required
  --- SKIP: TestHelper0232MixedVersionEndToEnd (0.00s)
- `TestEnvelopeReadTimeoutEnvironmentChild`
  === RUN   TestEnvelopeReadTimeoutEnvironmentChild
      hub_timeout_contract_test.go:50: subprocess probe only
  --- SKIP: TestEnvelopeReadTimeoutEnvironmentChild (0.00s)
- `TestSessionHistoryTwentyAgentPublishP99`
  === RUN   TestSessionHistoryTwentyAgentPublishP99
      session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
  --- SKIP: TestSessionHistoryTwentyAgentPublishP99 (0.00s)
- `TestSpecMCPEndToEnd`
  === RUN   TestSpecMCPEndToEnd
      spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses
  --- SKIP: TestSpecMCPEndToEnd (0.00s)

## m8-full-r3

- `TestChangeEvidenceConsoleBrowser`
  === RUN   TestChangeEvidenceConsoleBrowser
      console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
  --- SKIP: TestChangeEvidenceConsoleBrowser (0.00s)
- `TestMuxProductHTTP1EightSeats`
  === RUN   TestMuxProductHTTP1EightSeats
      console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
  --- SKIP: TestMuxProductHTTP1EightSeats (0.00s)
- `TestConsolePlatformPayloadDump`
  === RUN   TestConsolePlatformPayloadDump
      console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
  --- SKIP: TestConsolePlatformPayloadDump (0.00s)
- `TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel`
  === RUN   TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel
      console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
  --- SKIP: TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel (0.00s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude
  2026/11/20 15:10:44 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:44 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude (0.17s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex
  2026/11/20 15:10:44 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:44 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex (0.17s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit
  2026/11/20 15:10:44 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:44 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit (0.17s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected
  2026/11/20 15:10:45 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:45 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected (0.17s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm
  2026/11/20 15:10:45 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:45 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm (0.17s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected
  2026/11/20 15:10:45 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:45 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected (0.17s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm
  2026/11/20 15:10:45 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:45 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm (0.18s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread
  2026/11/20 15:10:45 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:45 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread (0.17s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist
  2026/11/20 15:10:45 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:45 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist (0.18s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread
  2026/11/20 15:10:46 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:46 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread (0.17s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist
  2026/11/20 15:10:46 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:46 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist (0.17s)
- `TestDeliveryACKActualCLICancelAtomicBoundary/claude`
  === RUN   TestDeliveryACKActualCLICancelAtomicBoundary/claude
  2026/11/20 15:10:46 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:46 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/claude (0.17s)
- `TestDeliveryACKActualCLICancelAtomicBoundary/codex`
  === RUN   TestDeliveryACKActualCLICancelAtomicBoundary/codex
  2026/11/20 15:10:46 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:46 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/codex (0.17s)
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude`
  === RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude
  2026/11/20 15:10:46 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:46 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude (0.27s)
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex`
  === RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex
  2026/11/20 15:10:47 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:47 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex (0.28s)
- `TestDeliveryACKActualCLILateWireTerminal`
  === RUN   TestDeliveryACKActualCLILateWireTerminal
  2026/11/20 15:10:47 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:10:47 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILateWireTerminal (0.17s)
- `TestFailureNoticeDriverTurnEndToEnd`
  === RUN   TestFailureNoticeDriverTurnEndToEnd
      failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
  --- SKIP: TestFailureNoticeDriverTurnEndToEnd (0.00s)
- `TestGroupReplyMCP`
  === RUN   TestGroupReplyMCP
      group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
  --- SKIP: TestGroupReplyMCP (0.00s)
- `TestHelperSelfUpdateEndToEnd/install_restart_confirm`
  === RUN   TestHelperSelfUpdateEndToEnd/install_restart_confirm
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/install_restart_confirm (0.00s)
- `TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory`
  === RUN   TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory (0.00s)
- `TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason`
  === RUN   TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason (0.00s)
- `TestHelper0232MixedVersionEndToEnd`
  === RUN   TestHelper0232MixedVersionEndToEnd
      helper_update_e2e_test.go:55: explicit immutable release pins required
  --- SKIP: TestHelper0232MixedVersionEndToEnd (0.00s)
- `TestEnvelopeReadTimeoutEnvironmentChild`
  === RUN   TestEnvelopeReadTimeoutEnvironmentChild
      hub_timeout_contract_test.go:50: subprocess probe only
  --- SKIP: TestEnvelopeReadTimeoutEnvironmentChild (0.00s)
- `TestSessionHistoryTwentyAgentPublishP99`
  === RUN   TestSessionHistoryTwentyAgentPublishP99
      session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
  --- SKIP: TestSessionHistoryTwentyAgentPublishP99 (0.00s)
- `TestSpecMCPEndToEnd`
  === RUN   TestSpecMCPEndToEnd
      spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses
  --- SKIP: TestSpecMCPEndToEnd (0.00s)

## m8-full-r4

- `TestChangeEvidenceConsoleBrowser`
  === RUN   TestChangeEvidenceConsoleBrowser
      console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
  --- SKIP: TestChangeEvidenceConsoleBrowser (0.00s)
- `TestMuxProductHTTP1EightSeats`
  === RUN   TestMuxProductHTTP1EightSeats
      console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
  --- SKIP: TestMuxProductHTTP1EightSeats (0.00s)
- `TestConsolePlatformPayloadDump`
  === RUN   TestConsolePlatformPayloadDump
      console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
  --- SKIP: TestConsolePlatformPayloadDump (0.00s)
- `TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel`
  === RUN   TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel
      console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
  --- SKIP: TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel (0.00s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude
  2026/11/20 15:17:16 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:16 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude (0.18s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex
  2026/11/20 15:17:16 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:16 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex (0.19s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit
  2026/11/20 15:17:16 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:16 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit (0.17s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected
  2026/11/20 15:17:17 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:17 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected (0.19s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm
  2026/11/20 15:17:17 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:17 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm (0.18s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected
  2026/11/20 15:17:17 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:17 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected (0.17s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm
  2026/11/20 15:17:17 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:17 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm (0.18s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread
  2026/11/20 15:17:17 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:17 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread (0.17s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist
  2026/11/20 15:17:17 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:17 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist (0.17s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread
  2026/11/20 15:17:18 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:18 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread (0.17s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist
  2026/11/20 15:17:18 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:18 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist (0.17s)
- `TestDeliveryACKActualCLICancelAtomicBoundary/claude`
  === RUN   TestDeliveryACKActualCLICancelAtomicBoundary/claude
  2026/11/20 15:17:18 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:18 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/claude (0.17s)
- `TestDeliveryACKActualCLICancelAtomicBoundary/codex`
  === RUN   TestDeliveryACKActualCLICancelAtomicBoundary/codex
  2026/11/20 15:17:18 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:18 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/codex (0.17s)
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude`
  === RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude
  2026/11/20 15:17:18 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:18 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude (0.27s)
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex`
  === RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex
  2026/11/20 15:17:19 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:19 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex (0.28s)
- `TestDeliveryACKActualCLILateWireTerminal`
  === RUN   TestDeliveryACKActualCLILateWireTerminal
  2026/11/20 15:17:19 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:17:19 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILateWireTerminal (0.17s)
- `TestFailureNoticeDriverTurnEndToEnd`
  === RUN   TestFailureNoticeDriverTurnEndToEnd
      failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
  --- SKIP: TestFailureNoticeDriverTurnEndToEnd (0.00s)
- `TestGroupReplyMCP`
  === RUN   TestGroupReplyMCP
      group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
  --- SKIP: TestGroupReplyMCP (0.00s)
- `TestHelperSelfUpdateEndToEnd/install_restart_confirm`
  === RUN   TestHelperSelfUpdateEndToEnd/install_restart_confirm
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/install_restart_confirm (0.00s)
- `TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory`
  === RUN   TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory (0.00s)
- `TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason`
  === RUN   TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason (0.00s)
- `TestHelper0232MixedVersionEndToEnd`
  === RUN   TestHelper0232MixedVersionEndToEnd
      helper_update_e2e_test.go:55: explicit immutable release pins required
  --- SKIP: TestHelper0232MixedVersionEndToEnd (0.00s)
- `TestEnvelopeReadTimeoutEnvironmentChild`
  === RUN   TestEnvelopeReadTimeoutEnvironmentChild
      hub_timeout_contract_test.go:50: subprocess probe only
  --- SKIP: TestEnvelopeReadTimeoutEnvironmentChild (0.00s)
- `TestSessionHistoryTwentyAgentPublishP99`
  === RUN   TestSessionHistoryTwentyAgentPublishP99
      session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
  --- SKIP: TestSessionHistoryTwentyAgentPublishP99 (0.00s)
- `TestSpecMCPEndToEnd`
  === RUN   TestSpecMCPEndToEnd
      spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses
  --- SKIP: TestSpecMCPEndToEnd (0.00s)

## m8-full-r5

- `TestChangeEvidenceConsoleBrowser`
  === RUN   TestChangeEvidenceConsoleBrowser
      console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
  --- SKIP: TestChangeEvidenceConsoleBrowser (0.00s)
- `TestMuxProductHTTP1EightSeats`
  === RUN   TestMuxProductHTTP1EightSeats
      console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
  --- SKIP: TestMuxProductHTTP1EightSeats (0.00s)
- `TestConsolePlatformPayloadDump`
  === RUN   TestConsolePlatformPayloadDump
      console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
  --- SKIP: TestConsolePlatformPayloadDump (0.00s)
- `TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel`
  === RUN   TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel
      console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
  --- SKIP: TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel (0.00s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude
  2026/11/20 15:23:45 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:45 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude (0.17s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex
  2026/11/20 15:23:45 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:45 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex (0.17s)
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit`
  === RUN   TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit
  2026/11/20 15:23:45 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:45 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit (0.17s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected
  2026/11/20 15:23:45 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:45 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected (0.17s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm
  2026/11/20 15:23:45 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:45 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm (0.17s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected
  2026/11/20 15:23:46 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:46 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected (0.17s)
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm`
  === RUN   TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm
  2026/11/20 15:23:46 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:46 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm (0.17s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread
  2026/11/20 15:23:46 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:46 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread (0.17s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist
  2026/11/20 15:23:46 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:46 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist (0.17s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread
  2026/11/20 15:23:46 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:46 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread (0.17s)
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist`
  === RUN   TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist
  2026/11/20 15:23:46 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:46 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist (0.17s)
- `TestDeliveryACKActualCLICancelAtomicBoundary/claude`
  === RUN   TestDeliveryACKActualCLICancelAtomicBoundary/claude
  2026/11/20 15:23:47 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:47 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/claude (0.17s)
- `TestDeliveryACKActualCLICancelAtomicBoundary/codex`
  === RUN   TestDeliveryACKActualCLICancelAtomicBoundary/codex
  2026/11/20 15:23:47 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:47 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLICancelAtomicBoundary/codex (0.17s)
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude`
  === RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude
  2026/11/20 15:23:47 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:47 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude (0.27s)
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex`
  === RUN   TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex
  2026/11/20 15:23:47 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:47 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex (0.26s)
- `TestDeliveryACKActualCLILateWireTerminal`
  === RUN   TestDeliveryACKActualCLILateWireTerminal
  2026/11/20 15:23:47 amr startup mode=route_all structured_failure_min_version=0.1.3.0
  2026/11/20 15:23:47 replay guard: amr_completed_ttl=24h0m0s amr_completed_per_session=4096 amr_completed_total=100000 reply_dedup_ttl=24h0m0s reply_dedup_max=200000 session_touch_min_interval=5s
      delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
  --- SKIP: TestDeliveryACKActualCLILateWireTerminal (0.17s)
- `TestFailureNoticeDriverTurnEndToEnd`
  === RUN   TestFailureNoticeDriverTurnEndToEnd
      failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
  --- SKIP: TestFailureNoticeDriverTurnEndToEnd (0.00s)
- `TestGroupReplyMCP`
  === RUN   TestGroupReplyMCP
      group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
  --- SKIP: TestGroupReplyMCP (0.00s)
- `TestHelperSelfUpdateEndToEnd/install_restart_confirm`
  === RUN   TestHelperSelfUpdateEndToEnd/install_restart_confirm
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/install_restart_confirm (0.00s)
- `TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory`
  === RUN   TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory (0.00s)
- `TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason`
  === RUN   TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason
      helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
  --- SKIP: TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason (0.00s)
- `TestHelper0232MixedVersionEndToEnd`
  === RUN   TestHelper0232MixedVersionEndToEnd
      helper_update_e2e_test.go:55: explicit immutable release pins required
  --- SKIP: TestHelper0232MixedVersionEndToEnd (0.00s)
- `TestEnvelopeReadTimeoutEnvironmentChild`
  === RUN   TestEnvelopeReadTimeoutEnvironmentChild
      hub_timeout_contract_test.go:50: subprocess probe only
  --- SKIP: TestEnvelopeReadTimeoutEnvironmentChild (0.00s)
- `TestSessionHistoryTwentyAgentPublishP99`
  === RUN   TestSessionHistoryTwentyAgentPublishP99
      session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
  --- SKIP: TestSessionHistoryTwentyAgentPublishP99 (0.00s)
- `TestSpecMCPEndToEnd`
  === RUN   TestSpecMCPEndToEnd
      spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses
  --- SKIP: TestSpecMCPEndToEnd (0.00s)

