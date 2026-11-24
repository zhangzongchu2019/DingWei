# Strict gate skips

Each row is a Go JSON `Action=skip` Test event. The condition is copied from the test’s emitted skip line.

## `internal/m8` — 45 skips

| Test | Skip condition |
|---|---|
| `TestDeviceClaimAcrossActualClientAndHub` | run scripts/test-desktop-hub-roundtrip.sh for cross-runtime enrollment |
| `TestDeviceClaimAcrossActualClientAndPostgres` | run scripts/test-desktop-hub-roundtrip.sh for cross-runtime PostgreSQL enrollment |
| `TestChangeEvidenceConsoleBrowser` | set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration |
| `TestMuxProductHTTP1EightSeats` | set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration |
| `TestConsolePlatformPayloadDump` | 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT) |
| `TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel` | K13 deferred: task case record model does not exist, so started state cannot be derived mechanically |
| `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLICancelAtomicBoundary/claude` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLICancelAtomicBoundary/codex` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDeliveryACKActualCLILateWireTerminal` | INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance |
| `TestDesktopMCPRoundTripAcrossRealHub` | run scripts/test-desktop-hub-roundtrip.sh for the cross-runtime gate |
| `TestFailureNoticeDriverTurnEndToEnd` | set DW_FAILURE_NOTICE_PYTHON to locked helper runtime |
| `TestGroupReplyMCP` | requires locked helper Python; set DW_SPEC_E2E_PYTHON |
| `TestHelperSelfUpdateEndToEnd/install_restart_confirm` | set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| `TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory` | set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| `TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason` | set DW_HELPER_E2E_PYTHON to locked helper runtime Python |
| `TestHelper0232MixedVersionEndToEnd` | explicit immutable release pins required |
| `TestHostedBodySendAcrossRealHub` | set explicit isolated integration interpreter |
| `TestHostedBodySendSameRequestIDAcrossCLIProcesses` | set explicit isolated integration interpreter |
| `TestEnvelopeReadTimeoutEnvironmentChild` | subprocess probe only |
| `TestLegacyIngressSmallControlBlockedPhysicalWrite` | set explicit isolated integration interpreter for real legacy helper |
| `TestLegacyIngressBurstKeepsFIFOAndCommittedACK` | set explicit isolated integration interpreter for real legacy helper |
| `TestLegacyIngressReadPauseResumesWithoutDisconnect` | set explicit isolated integration interpreter for real legacy helper |
| `TestLegacyIngressSmallControlReadPause` | set explicit isolated integration interpreter for real legacy helper |
| `TestLegacyIngressLimitedWirePongCompetition` | set explicit isolated integration interpreter for real legacy helper |
| `TestLegacyIngressDefaultCycleLongBusinessKeepsPong` | set explicit isolated integration interpreter for real legacy helper |
| `TestPilotQuestionAcrossRealHTTPHelperIPCMCP` | set locked helper Python; canonical runs this local integration |
| `TestPilotTemplateAcrossRealHTTPHelperIPCMCP` | set locked helper Python; canonical runs loopback integration |
| `TestProjectContextAcrossRealHTTPHelperIPCMCP` | set DW_DESKTOP_INTEGRATION_PYTHON to the locked helper test venv; canonical shell gate runs the cross-runtime set |
| `TestR60OutboundControlBackpressureRecoversWithSendStatus` | set explicit isolated integration interpreter |
| `TestSessionHistoryTwentyAgentPublishP99` | set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate |
| `TestSpecMCPEndToEnd` | set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses |
| `TestBlockerAcrossRealHTTPHelperIPCMCP` | set locked helper Python; canonical runs this local integration |

## `internal/store/...` — 5 skips

| Test | Skip condition |
|---|---|
| `TestConsoleTaskLegacyDODMigrationPendingProductionCount` | K17 covers new writes only; legacy acceptance_json rows containing "DOD" await the production count before any 0049 migration decision |
| `TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling` | future K7: enforce at the start gate using console_spec_task_acceptance, never acceptance_json; creation remains allowed with zero links until that timing is sealed |
| `TestFeishuStickyOldHubMigrationRollbackCompatibility` | R14_OLD_HUB_BINARY not supplied; exact-r48 compatibility fixture is run by the R14 evidence gate |
| `TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy` | exact-r48 binary not provided; supplied by the isolated R10 compatibility evidence gate |
| `TestR10RestartChildAuthority` | subprocess-only probe, exercised by TestR10SeparateProcessRestartPreservesAuthorityAndUnknownNotice |

## `cmd/workpulse` — 9 skips

| Test | Skip condition |
|---|---|
| `TestR64AArchiveChild` | standalone CLI subprocess helper |
| `TestDCRAdditiveMigrationOldBinaryAndForward` | requires independently built frozen 4a349ee5 executable via DW_DCR_OLD_BINARY |
| `TestUpgradeRotationKeepsNewCredentialOnSharedWork` | Helper Python lacks the `websockets` module (`ModuleNotFoundError: No module named 'websockets'`). |
| `TestNPSessionPG8To9AndR50BinaryCompatibility` | set independently built current and certified R50 binary paths |
| `TestR31OldBinarySchemaReadCompatibility` | requires independently built R30 binary via R31_R30_BINARY |
| `TestHLCFaultProcessMatrix` | isolated fault/watchdog runner tests/hlc/fault_matrix.py |
| `TestHLCBindFailure` | isolated startup failure runner |
| `TestHLCLoadMatrix` | isolated actual-process matrix: tests/hlc/process_matrix.py |
| `TestHLCS007Full` | isolated full mixed fault: tests/hlc/s007_full.py |
