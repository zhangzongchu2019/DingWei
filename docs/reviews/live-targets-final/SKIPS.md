# 全件条件跳过（重复运行合并列名）

原始逐次记录在evidence/SKIPS-FINAL.json；父项若没有自己的Skip消息，列出同轮子项条件。

## pg-workpulse

- TestHLCBindFailure：shutdown_fault_process_test.go:329: isolated startup failure runner
- TestHLCFaultProcessMatrix：shutdown_fault_process_test.go:94: isolated fault/watchdog runner tests/hlc/fault_matrix.py
- TestHLCLoadMatrix：shutdown_load_test.go:563: isolated actual-process matrix: tests/hlc/process_matrix.py
- TestHLCS007Full：shutdown_mixed_fault_process_test.go:164: isolated full mixed fault: tests/hlc/s007_full.py
- TestNPSessionPG8To9AndR50BinaryCompatibility：np_session_migration_binary_test.go:26: set independently built current and certified R50 binary paths
- TestR31OldBinarySchemaReadCompatibility：r31_rollback_compat_test.go:23: requires independently built R30 binary via R31_R30_BINARY

## pg-gateway

- TestBrowserAuthorizeChainReachesLoopback：browser_e2e_test.go:31: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
- TestBrowserCallbackExplainsMissingTarget：browser_e2e_test.go:35: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
- TestBrowserClaudeCodeLocalhostConsentChains/consent-page：browser_e2e_test.go:168: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
- TestBrowserClaudeCodeLocalhostConsentChains/immediate-302：browser_e2e_test.go:168: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
- TestBrowserCodexIPLoopbackConsentChains/consent-page：browser_e2e_test.go:178: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
- TestBrowserCodexIPLoopbackConsentChains/immediate-302：browser_e2e_test.go:178: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>

## pg-store

- TestConsoleTaskLegacyDODMigrationPendingProductionCount：console_task_lineage_test.go:135: K17 covers new writes only; legacy acceptance_json rows containing "DOD" await the production count before any 0049 migration decision
- TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling：console_task_lineage_test.go:139: future K7: enforce at the start gate using console_spec_task_acceptance, never acceptance_json; creation remains allowed with zero links until that timing is sealed
- TestFeishuStickyOldHubMigrationRollbackCompatibility：feishu_sticky_compat_test.go:116: R14_OLD_HUB_BINARY not supplied; exact-r48 compatibility fixture is run by the R14 evidence gate
- TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy：task_dispatch_compat_test.go:196: exact-r48 binary not provided; supplied by the isolated R10 compatibility evidence gate
- TestR10RestartChildAuthority：task_dispatch_restart_test.go:22: subprocess-only probe, exercised by TestR10SeparateProcessRestartPreservesAuthorityAndUnknownNotice

## m8-r1

- TestChangeEvidenceConsoleBrowser：console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
- TestConsolePlatformPayloadDump：console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
- TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel：console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
- TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLICancelAtomicBoundary/claude：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLICancelAtomicBoundary/codex：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILateWireTerminal：delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestEnvelopeReadTimeoutEnvironmentChild：hub_timeout_contract_test.go:50: subprocess probe only
- TestFailureNoticeDriverTurnEndToEnd：failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
- TestGroupReplyMCP：group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
- TestHelper0232MixedVersionEndToEnd：helper_update_e2e_test.go:55: explicit immutable release pins required
- TestHelperSelfUpdateEndToEnd/install_restart_confirm：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestMuxProductHTTP1EightSeats：console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
- TestSessionHistoryTwentyAgentPublishP99：session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
- TestSpecMCPEndToEnd：spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses

## m8-r2

- TestChangeEvidenceConsoleBrowser：console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
- TestConsolePlatformPayloadDump：console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
- TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel：console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
- TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLICancelAtomicBoundary/claude：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLICancelAtomicBoundary/codex：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILateWireTerminal：delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestEnvelopeReadTimeoutEnvironmentChild：hub_timeout_contract_test.go:50: subprocess probe only
- TestFailureNoticeDriverTurnEndToEnd：failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
- TestGroupReplyMCP：group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
- TestHelper0232MixedVersionEndToEnd：helper_update_e2e_test.go:55: explicit immutable release pins required
- TestHelperSelfUpdateEndToEnd/install_restart_confirm：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestMuxProductHTTP1EightSeats：console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
- TestSessionHistoryTwentyAgentPublishP99：session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
- TestSpecMCPEndToEnd：spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses

## m8-r3

- TestChangeEvidenceConsoleBrowser：console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
- TestConsolePlatformPayloadDump：console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
- TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel：console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
- TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLICancelAtomicBoundary/claude：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLICancelAtomicBoundary/codex：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILateWireTerminal：delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestEnvelopeReadTimeoutEnvironmentChild：hub_timeout_contract_test.go:50: subprocess probe only
- TestFailureNoticeDriverTurnEndToEnd：failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
- TestGroupReplyMCP：group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
- TestHelper0232MixedVersionEndToEnd：helper_update_e2e_test.go:55: explicit immutable release pins required
- TestHelperSelfUpdateEndToEnd/install_restart_confirm：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestMuxProductHTTP1EightSeats：console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
- TestSessionHistoryTwentyAgentPublishP99：session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
- TestSpecMCPEndToEnd：spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses

## m8-r4

- TestChangeEvidenceConsoleBrowser：console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
- TestConsolePlatformPayloadDump：console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
- TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel：console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
- TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLICancelAtomicBoundary/claude：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLICancelAtomicBoundary/codex：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILateWireTerminal：delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestEnvelopeReadTimeoutEnvironmentChild：hub_timeout_contract_test.go:50: subprocess probe only
- TestFailureNoticeDriverTurnEndToEnd：failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
- TestGroupReplyMCP：group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
- TestHelper0232MixedVersionEndToEnd：helper_update_e2e_test.go:55: explicit immutable release pins required
- TestHelperSelfUpdateEndToEnd/install_restart_confirm：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestMuxProductHTTP1EightSeats：console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
- TestSessionHistoryTwentyAgentPublishP99：session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
- TestSpecMCPEndToEnd：spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses

## m8-r5

- TestChangeEvidenceConsoleBrowser：console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
- TestConsolePlatformPayloadDump：console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
- TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel：console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
- TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist：delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLICancelAtomicBoundary/claude：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLICancelAtomicBoundary/codex：delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILateWireTerminal：delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex：delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex：delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm：delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance
- TestEnvelopeReadTimeoutEnvironmentChild：hub_timeout_contract_test.go:50: subprocess probe only
- TestFailureNoticeDriverTurnEndToEnd：failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
- TestGroupReplyMCP：group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
- TestHelper0232MixedVersionEndToEnd：helper_update_e2e_test.go:55: explicit immutable release pins required
- TestHelperSelfUpdateEndToEnd/install_restart_confirm：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory：helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- TestMuxProductHTTP1EightSeats：console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
- TestSessionHistoryTwentyAgentPublishP99：session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
- TestSpecMCPEndToEnd：spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses

## race

- TestBrowserClaudeCodeLocalhostConsentChains/consent-page：browser_e2e_test.go:168: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
- TestBrowserClaudeCodeLocalhostConsentChains/immediate-302：browser_e2e_test.go:168: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
- TestBrowserCodexIPLoopbackConsentChains/consent-page：browser_e2e_test.go:178: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>
- TestBrowserCodexIPLoopbackConsentChains/immediate-302：browser_e2e_test.go:178: browser E2E is opt-in: DW_BROWSER_E2E=1 NODE_PATH=<playwright>

