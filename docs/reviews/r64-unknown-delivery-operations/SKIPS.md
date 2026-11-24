# Author gate SKIPs

Each entry is a test-level SKIP from the final JSONL run; the reason is copied from the test output when present.

## m8 (45)

- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeviceClaimAcrossActualClientAndHub` — claim_client_integration_test.go:33: run scripts/test-desktop-hub-roundtrip.sh for cross-runtime enrollment
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeviceClaimAcrossActualClientAndPostgres` — claim_client_integration_test.go:45: run scripts/test-desktop-hub-roundtrip.sh for cross-runtime PostgreSQL enrollment
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestChangeEvidenceConsoleBrowser` — console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestMuxProductHTTP1EightSeats` — console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestConsolePlatformPayloadDump` — console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel` — console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude` — 2026/11/23 23:57:23 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex` — 2026/11/23 23:57:23 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit` — 2026/11/23 23:57:23 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected` — 2026/11/23 23:57:23 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm` — 2026/11/23 23:57:24 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected` — 2026/11/23 23:57:24 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm` — 2026/11/23 23:57:24 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread` — 2026/11/23 23:57:24 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist` — 2026/11/23 23:57:24 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread` — 2026/11/23 23:57:24 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist` — 2026/11/23 23:57:25 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLICancelAtomicBoundary/claude` — 2026/11/23 23:57:25 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLICancelAtomicBoundary/codex` — 2026/11/23 23:57:25 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude` — 2026/11/23 23:57:25 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex` — 2026/11/23 23:57:25 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDeliveryACKActualCLILateWireTerminal` — 2026/11/23 23:57:26 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestDesktopMCPRoundTripAcrossRealHub` — desktop_mcp_roundtrip_test.go:25: run scripts/test-desktop-hub-roundtrip.sh for the cross-runtime gate
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestFailureNoticeDriverTurnEndToEnd` — failure_notice_driver_e2e_test.go:24: set DW_FAILURE_NOTICE_PYTHON to locked helper runtime
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestGroupReplyMCP` — group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestHelperSelfUpdateEndToEnd/install_restart_confirm` — helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory` — helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason` — helper_update_e2e_test.go:75: set DW_HELPER_E2E_PYTHON to locked helper runtime Python
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestHelper0232MixedVersionEndToEnd` — helper_update_e2e_test.go:55: explicit immutable release pins required
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestHostedBodySendAcrossRealHub` — hosted_body_send_test.go:42: set explicit isolated integration interpreter
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestHostedBodySendSameRequestIDAcrossCLIProcesses` — hosted_body_send_test.go:42: set explicit isolated integration interpreter
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestEnvelopeReadTimeoutEnvironmentChild` — hub_timeout_contract_test.go:50: subprocess probe only
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestLegacyIngressSmallControlBlockedPhysicalWrite` — 2026/11/23 23:59:01 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestLegacyIngressBurstKeepsFIFOAndCommittedACK` — 2026/11/23 23:59:02 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestLegacyIngressReadPauseResumesWithoutDisconnect` — 2026/11/23 23:59:02 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestLegacyIngressSmallControlReadPause` — 2026/11/23 23:59:02 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestLegacyIngressLimitedWirePongCompetition` — 2026/11/23 23:59:02 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestLegacyIngressDefaultCycleLongBusinessKeepsPong` — 2026/11/23 23:59:02 amr startup mode=route_all structured_failure_min_version=0.1.3.0
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestPilotQuestionAcrossRealHTTPHelperIPCMCP` — pilot_question_roundtrip_test.go:17: set locked helper Python; canonical runs this local integration
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestPilotTemplateAcrossRealHTTPHelperIPCMCP` — pilot_template_roundtrip_test.go:17: set locked helper Python; canonical runs loopback integration
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestProjectContextAcrossRealHTTPHelperIPCMCP` — project_context_roundtrip_test.go:17: set DW_DESKTOP_INTEGRATION_PYTHON to the locked helper test venv; canonical shell gate runs the cross-runtime set
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestR60OutboundControlBackpressureRecoversWithSendStatus` — r60_outbound_joint_test.go:25: set explicit isolated integration interpreter
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestSessionHistoryTwentyAgentPublishP99` — session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestSpecMCPEndToEnd` — spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses
- `github.com/zhangzongchu2019/dingwei/internal/m8::TestBlockerAcrossRealHTTPHelperIPCMCP` — task_blocker_roundtrip_test.go:21: set locked helper Python; canonical runs this local integration

## store (5)

- `github.com/zhangzongchu2019/dingwei/internal/store::TestConsoleTaskLegacyDODMigrationPendingProductionCount` — console_task_lineage_test.go:135: K17 covers new writes only; legacy acceptance_json rows containing "DOD" await the production count before any 0049 migration decision
- `github.com/zhangzongchu2019/dingwei/internal/store::TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling` — console_task_lineage_test.go:139: future K7: enforce at the start gate using console_spec_task_acceptance, never acceptance_json; creation remains allowed with zero links until that timing is sealed
- `github.com/zhangzongchu2019/dingwei/internal/store::TestFeishuStickyOldHubMigrationRollbackCompatibility` — feishu_sticky_compat_test.go:116: R14_OLD_HUB_BINARY not supplied; exact-r48 compatibility fixture is run by the R14 evidence gate
- `github.com/zhangzongchu2019/dingwei/internal/store::TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy` — task_dispatch_compat_test.go:196: exact-r48 binary not provided; supplied by the isolated R10 compatibility evidence gate
- `github.com/zhangzongchu2019/dingwei/internal/store::TestR10RestartChildAuthority` — task_dispatch_restart_test.go:22: subprocess-only probe, exercised by TestR10SeparateProcessRestartPreservesAuthorityAndUnknownNotice

## cmd-workpulse (9)

- `github.com/zhangzongchu2019/dingwei/cmd/workpulse::TestR64AArchiveChild` — delivery_archive_readonly_test.go:158: standalone CLI subprocess helper
- `github.com/zhangzongchu2019/dingwei/cmd/workpulse::TestDCRAdditiveMigrationOldBinaryAndForward` — mcpgw_dcr_rollback_test.go:34: requires independently built frozen 4a349ee5 executable via DW_DCR_OLD_BINARY
- `github.com/zhangzongchu2019/dingwei/cmd/workpulse::TestUpgradeRotationKeepsNewCredentialOnSharedWork` — newplat_upgrade_cred_e2e_test.go:42: helper 端到端需要装有 websockets>=15 的 python（DW_HELPER_TEST_PYTHON="python3" 不满足：exit status 1 Traceback (most recent call last):
- `github.com/zhangzongchu2019/dingwei/cmd/workpulse::TestNPSessionPG8To9AndR50BinaryCompatibility` — np_session_migration_binary_test.go:26: set independently built current and certified R50 binary paths
- `github.com/zhangzongchu2019/dingwei/cmd/workpulse::TestR31OldBinarySchemaReadCompatibility` — r31_rollback_compat_test.go:23: requires independently built R30 binary via R31_R30_BINARY
- `github.com/zhangzongchu2019/dingwei/cmd/workpulse::TestHLCFaultProcessMatrix` — shutdown_fault_process_test.go:94: isolated fault/watchdog runner tests/hlc/fault_matrix.py
- `github.com/zhangzongchu2019/dingwei/cmd/workpulse::TestHLCBindFailure` — shutdown_fault_process_test.go:329: isolated startup failure runner
- `github.com/zhangzongchu2019/dingwei/cmd/workpulse::TestHLCLoadMatrix` — shutdown_load_test.go:563: isolated actual-process matrix: tests/hlc/process_matrix.py
- `github.com/zhangzongchu2019/dingwei/cmd/workpulse::TestHLCS007Full` — shutdown_mixed_fault_process_test.go:164: isolated full mixed fault: tests/hlc/s007_full.py

## WebKit

- `console_pwa` WebKit browser leg — SKIP: local `playwright.webkit.launch({headless:true})` returned rc 3 because `/home/dev/.cache/ms-playwright/webkit-2215/pw_run.sh` is absent. No system packages or root install attempted; reviewer with WebKit should run the PWA suite.
