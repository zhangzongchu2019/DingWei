# Go具名SKIP

PG strict=1/skip_ok=0；下列为测试本身具名跳过，不把缺PG环境当通过。完整原句见原始日志。

|包|测试|原因|
|---|---|---|
|workpulse|TestR64AArchiveChild|delivery_archive_readonly_test.go:158: standalone CLI subprocess helper|
|workpulse|TestDCRAdditiveMigrationOldBinaryAndForward|mcpgw_dcr_rollback_test.go:34: requires independently built frozen 4a349ee5 executable via DW_DCR_OLD_BINARY|
|workpulse|TestNPSessionPG8To9AndR50BinaryCompatibility|np_session_migration_binary_test.go:26: set independently built current and certified R50 binary paths|
|workpulse|TestR31OldBinarySchemaReadCompatibility|r31_rollback_compat_test.go:23: requires independently built R30 binary via R31_R30_BINARY|
|workpulse|TestHLCFaultProcessMatrix|shutdown_fault_process_test.go:94: isolated fault/watchdog runner tests/hlc/fault_matrix.py|
|workpulse|TestHLCBindFailure|shutdown_fault_process_test.go:329: isolated startup failure runner|
|workpulse|TestHLCLoadMatrix|shutdown_load_test.go:563: isolated actual-process matrix: tests/hlc/process_matrix.py|
|workpulse|TestHLCS007Full|shutdown_mixed_fault_process_test.go:164: isolated full mixed fault: tests/hlc/s007_full.py|
|m8|TestDeviceClaimAcrossActualClientAndHub|claim_client_integration_test.go:33: run scripts/test-desktop-hub-roundtrip.sh for cross-runtime enrollment|
|m8|TestDeviceClaimAcrossActualClientAndPostgres|claim_client_integration_test.go:45: run scripts/test-desktop-hub-roundtrip.sh for cross-runtime PostgreSQL enrollment|
|m8|TestChangeEvidenceConsoleBrowser|console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration|
|m8|TestMuxProductHTTP1EightSeats|console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration|
|m8|TestConsolePlatformPayloadDump|console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)|
|m8|TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel|console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically|
|m8|TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude|delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex|delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit|delivery_ack_real_cli_e2e_linux_test.go:373: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected|delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm|delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected|delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm|delivery_ack_real_cli_e2e_linux_test.go:475: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread|delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist|delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread|delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist|delivery_ack_real_cli_e2e_linux_test.go:527: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLICancelAtomicBoundary/claude|delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLICancelAtomicBoundary/codex|delivery_ack_real_cli_e2e_linux_test.go:592: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude|delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex|delivery_ack_real_cli_e2e_linux_test.go:675: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDeliveryACKActualCLILateWireTerminal|delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|m8|TestDesktopMCPRoundTripAcrossRealHub|desktop_mcp_roundtrip_test.go:25: run scripts/test-desktop-hub-roundtrip.sh for the cross-runtime gate|
|m8|TestFailureNoticeDriverTurnEndToEnd|failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime|
|m8|TestGroupReplyMCP|group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON|
|m8|TestHelperSelfUpdateEndToEnd/install_restart_confirm|helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python|
|m8|TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory|helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python|
|m8|TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason|helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python|
|m8|TestHelper0232MixedVersionEndToEnd|helper_update_e2e_test.go:55: explicit immutable release pins required|
|m8|TestHostedBodySendAcrossRealHub|hosted_body_send_test.go:42: set explicit isolated integration interpreter|
|m8|TestHostedBodySendSameRequestIDAcrossCLIProcesses|hosted_body_send_test.go:42: set explicit isolated integration interpreter|
|m8|TestEnvelopeReadTimeoutEnvironmentChild|hub_timeout_contract_test.go:50: subprocess probe only|
|m8|TestLegacyIngressSmallControlBlockedPhysicalWrite|ingress_control_backpressure_linux_test.go:70: set explicit isolated integration interpreter for real legacy helper|
|m8|TestLegacyIngressBurstKeepsFIFOAndCommittedACK|ingress_legacy_compat_test.go:227: set explicit isolated integration interpreter for real legacy helper|
|m8|TestLegacyIngressReadPauseResumesWithoutDisconnect|ingress_legacy_compat_test.go:337: set explicit isolated integration interpreter for real legacy helper|
|m8|TestLegacyIngressSmallControlReadPause|ingress_legacy_compat_test.go:380: set explicit isolated integration interpreter for real legacy helper|
|m8|TestLegacyIngressLimitedWirePongCompetition|ingress_legacy_compat_test.go:492: set explicit isolated integration interpreter for real legacy helper|
|m8|TestLegacyIngressDefaultCycleLongBusinessKeepsPong|ingress_legacy_compat_test.go:567: set explicit isolated integration interpreter for real legacy helper|
|m8|TestPilotQuestionAcrossRealHTTPHelperIPCMCP|pilot_question_roundtrip_test.go:17: set locked helper Python; canonical runs this local integration|
|m8|TestPilotTemplateAcrossRealHTTPHelperIPCMCP|pilot_template_roundtrip_test.go:17: set locked helper Python; canonical runs loopback integration|
|m8|TestProjectContextAcrossRealHTTPHelperIPCMCP|project_context_roundtrip_test.go:17: set DW_DESKTOP_INTEGRATION_PYTHON to the locked helper test venv; canonical shell gate runs the cross-runtime set|
|m8|TestR60OutboundControlBackpressureRecoversWithSendStatus|r60_outbound_joint_test.go:25: set explicit isolated integration interpreter|
|m8|TestSessionHistoryTwentyAgentPublishP99|session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate|
|m8|TestSpecMCPEndToEnd|spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses|
|m8|TestBlockerAcrossRealHTTPHelperIPCMCP|task_blocker_roundtrip_test.go:21: set locked helper Python; canonical runs this local integration|
|store|TestConsoleTaskLegacyDODMigrationPendingProductionCount|console_task_lineage_test.go:135: K17 covers new writes only; legacy acceptance_json rows containing "DOD" await the production count before any 0049 migration decision|
|store|TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling|console_task_lineage_test.go:139: future K7: enforce at the start gate using console_spec_task_acceptance, never acceptance_json; creation remains allowed with zero links until that timing is sealed|
|store|TestFeishuStickyOldHubMigrationRollbackCompatibility|feishu_sticky_compat_test.go:116: R14_OLD_HUB_BINARY not supplied; exact-r48 compatibility fixture is run by the R14 evidence gate|
|store|TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy|task_dispatch_compat_test.go:196: exact-r48 binary not provided; supplied by the isolated R10 compatibility evidence gate|
|store|TestR10RestartChildAuthority|task_dispatch_restart_test.go:22: subprocess-only probe, exercised by TestR10SeparateProcessRestartPreservesAuthorityAndUnknownNotice|

真实飞书 LIVE-A-01/02/03：SKIP，尚未获真实发送/部署窗口；详见REPORT。
