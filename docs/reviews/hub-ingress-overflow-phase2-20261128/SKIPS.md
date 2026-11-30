# 最终必需门的实际跳过

不删测试、不改断言；条件按原始日志中的RUN名称关联t.Skip输出。重复轮保留。Go顶层PASS可能含全部子用例被Skip的父测试，不能由父PASS推导真实CLI已执行。额外可选套件的失败另保留，也不因这里的Skip转为通过。

| 门 | 实际Skip用例 | 原始条件输出 |
| --- | --- | --- |
| m8-count3-required | TestChangeEvidenceConsoleBrowser | console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration |
| m8-count3-required | TestMuxProductHTTP1EightSeats | console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration |
| m8-count3-required | TestConsolePlatformPayloadDump | console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT) |
| m8-count3-required | TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel | console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically |
| m8-count3-required | TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude | delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex | delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit | delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLICancelAtomicBoundary/claude | delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLICancelAtomicBoundary/codex | delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude | delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex | delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLILateWireTerminal | delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestFailureNoticeDriverTurnEndToEnd | failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime |
| m8-count3-required | TestGroupReplyMCP | group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON |
| m8-count3-required | TestHelperSelfUpdateEndToEnd/install_restart_confirm | helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| m8-count3-required | TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory | helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| m8-count3-required | TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason | helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| m8-count3-required | TestHelper0232MixedVersionEndToEnd | helper_update_e2e_test.go:55: explicit immutable release pins required |
| m8-count3-required | TestEnvelopeReadTimeoutEnvironmentChild | hub_timeout_contract_test.go:50: subprocess probe only |
| m8-count3-required | TestSessionHistoryTwentyAgentPublishP99 | session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate |
| m8-count3-required | TestSpecMCPEndToEnd | spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses |
| m8-count3-required | TestChangeEvidenceConsoleBrowser | console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration |
| m8-count3-required | TestMuxProductHTTP1EightSeats | console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration |
| m8-count3-required | TestConsolePlatformPayloadDump | console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT) |
| m8-count3-required | TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel | console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically |
| m8-count3-required | TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude | delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex | delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit | delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLICancelAtomicBoundary/claude | delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLICancelAtomicBoundary/codex | delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude | delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex | delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLILateWireTerminal | delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestFailureNoticeDriverTurnEndToEnd | failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime |
| m8-count3-required | TestGroupReplyMCP | group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON |
| m8-count3-required | TestHelperSelfUpdateEndToEnd/install_restart_confirm | helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| m8-count3-required | TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory | helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| m8-count3-required | TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason | helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| m8-count3-required | TestHelper0232MixedVersionEndToEnd | helper_update_e2e_test.go:55: explicit immutable release pins required |
| m8-count3-required | TestEnvelopeReadTimeoutEnvironmentChild | hub_timeout_contract_test.go:50: subprocess probe only |
| m8-count3-required | TestSessionHistoryTwentyAgentPublishP99 | session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate |
| m8-count3-required | TestSpecMCPEndToEnd | spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses |
| m8-count3-required | TestChangeEvidenceConsoleBrowser | console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration |
| m8-count3-required | TestMuxProductHTTP1EightSeats | console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration |
| m8-count3-required | TestConsolePlatformPayloadDump | console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT) |
| m8-count3-required | TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel | console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically |
| m8-count3-required | TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude | delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex | delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit | delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm | delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist | delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLICancelAtomicBoundary/claude | delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLICancelAtomicBoundary/codex | delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude | delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex | delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestDeliveryACKActualCLILateWireTerminal | delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| m8-count3-required | TestFailureNoticeDriverTurnEndToEnd | failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime |
| m8-count3-required | TestGroupReplyMCP | group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON |
| m8-count3-required | TestHelperSelfUpdateEndToEnd/install_restart_confirm | helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| m8-count3-required | TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory | helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| m8-count3-required | TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason | helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| m8-count3-required | TestHelper0232MixedVersionEndToEnd | helper_update_e2e_test.go:55: explicit immutable release pins required |
| m8-count3-required | TestEnvelopeReadTimeoutEnvironmentChild | hub_timeout_contract_test.go:50: subprocess probe only |
| m8-count3-required | TestSessionHistoryTwentyAgentPublishP99 | session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate |
| m8-count3-required | TestSpecMCPEndToEnd | spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses |
| cmd-pg-required | TestR64AArchiveChild | delivery_archive_readonly_test.go:158: standalone CLI subprocess helper |
| cmd-pg-required | TestDCRAdditiveMigrationOldBinaryAndForward | mcpgw_dcr_rollback_test.go:34: requires independently built frozen 4a349ee5 executable via DW_DCR_OLD_BINARY |
| cmd-pg-required | TestNPSessionPG8To9AndR50BinaryCompatibility | np_session_migration_binary_test.go:26: set independently built current and certified R50 binary paths |
| cmd-pg-required | TestR31OldBinarySchemaReadCompatibility | r31_rollback_compat_test.go:23: requires independently built R30 binary via R31_R30_BINARY |
| cmd-pg-required | TestHLCFaultProcessMatrix | shutdown_fault_process_test.go:94: isolated fault/watchdog runner tests/hlc/fault_matrix.py |
| cmd-pg-required | TestHLCBindFailure | shutdown_fault_process_test.go:329: isolated startup failure runner |
| cmd-pg-required | TestHLCLoadMatrix | shutdown_load_test.go:563: isolated actual-process matrix: tests/hlc/process_matrix.py |
| cmd-pg-required | TestHLCS007Full | shutdown_mixed_fault_process_test.go:164: isolated full mixed fault: tests/hlc/s007_full.py |
| store-final | TestConsoleTaskLegacyDODMigrationPendingProductionCount | console_task_lineage_test.go:135: K17 covers new writes only; legacy acceptance_json rows containing "DOD" await the production count before any 0049 migration decision |
| store-final | TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling | console_task_lineage_test.go:139: future K7: enforce at the start gate using console_spec_task_acceptance, never acceptance_json; creation remains allowed with zero links until that timing is sealed |
| store-final | TestFeishuStickyOldHubMigrationRollbackCompatibility | feishu_sticky_compat_test.go:116: R14_OLD_HUB_BINARY not supplied; exact-r48 compatibility fixture is run by the R14 evidence gate |
| store-final | TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy | task_dispatch_compat_test.go:196: exact-r48 binary not provided; supplied by the isolated R10 compatibility evidence gate |
| store-final | TestR10RestartChildAuthority | task_dispatch_restart_test.go:22: subprocess-only probe, exercised by TestR10SeparateProcessRestartPreservesAuthorityAndUnknownNotice |
