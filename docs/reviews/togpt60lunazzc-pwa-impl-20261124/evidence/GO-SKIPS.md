# Go gate named skips

Source: final strict JSONL run of `HUB_TEST_PG_STRICT=1 TMPDIR=/tmp/pwa-tmp go test -json ./internal/m8 ./cmd/workpulse -count=1 -p 1 -timeout 90m`. Each name below is an `Action=skip` event. Conditions are the test's explicit opt-in/integration requirements.

## `internal/m8` (45 skip events)

| Test / subtest | Skip condition |
|---|---|
| `TestDeviceClaimAcrossActualClientAndHub` | Cross-runtime enrollment script is opt-in. |
| `TestDeviceClaimAcrossActualClientAndPostgres` | Cross-runtime PostgreSQL enrollment script is opt-in. |
| `TestChangeEvidenceConsoleBrowser` | Requires `CHANGEFLOW_PLAYWRIGHT`. |
| `TestMuxProductHTTP1EightSeats` | Requires `MUX_PUPPETEER`. |
| `TestConsolePlatformPayloadDump` | Runs only when the browser gate supplies `DW_CONSOLE_PLATFORM_PAYLOAD_OUT`. |
| `TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel` | Deferred K13 record model is not implemented. |
| `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude` | Actual CLI ACK-v2 integration requires `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLICancelAtomicBoundary/claude` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLICancelAtomicBoundary/codex` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDeliveryACKActualCLILateWireTerminal` | Same: `DW_ACK_V2_E2E_PYTHON`. |
| `TestDesktopMCPRoundTripAcrossRealHub` | Requires the desktop cross-runtime Hub script. |
| `TestFailureNoticeDriverTurnEndToEnd` | Requires `DW_FAILURE_NOTICE_PYTHON`. |
| `TestGroupReplyMCP` | Requires the isolated `DW_SPEC_E2E_PYTHON` integration interpreter. |
| `TestHelperSelfUpdateEndToEnd/install_restart_confirm` | Requires locked helper E2E Python and immutable helper pins. |
| `TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory` | Same locked helper E2E environment. |
| `TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason` | Same locked helper E2E environment. |
| `TestHelper0232MixedVersionEndToEnd` | Requires locked helper E2E Python and explicit immutable pins. |
| `TestHostedBodySendAcrossRealHub` | Requires an isolated integration Python for hosted-body Hub flow. |
| `TestHostedBodySendSameRequestIDAcrossCLIProcesses` | Same isolated hosted-body integration Python. |
| `TestEnvelopeReadTimeoutEnvironmentChild` | Subprocess-only environment child; not enabled in this parent run. |
| `TestLegacyIngressSmallControlBlockedPhysicalWrite` | Requires isolated legacy-ingress integration Python. |
| `TestLegacyIngressBurstKeepsFIFOAndCommittedACK` | Same isolated legacy-ingress integration Python. |
| `TestLegacyIngressReadPauseResumesWithoutDisconnect` | Same isolated legacy-ingress integration Python. |
| `TestLegacyIngressSmallControlReadPause` | Same isolated legacy-ingress integration Python. |
| `TestLegacyIngressLimitedWirePongCompetition` | Same isolated legacy-ingress integration Python. |
| `TestLegacyIngressDefaultCycleLongBusinessKeepsPong` | Same isolated legacy-ingress integration Python. |
| `TestPilotQuestionAcrossRealHTTPHelperIPCMCP` | Requires the locked helper Python integration environment. |
| `TestPilotTemplateAcrossRealHTTPHelperIPCMCP` | Same locked helper Python integration environment. |
| `TestProjectContextAcrossRealHTTPHelperIPCMCP` | Same locked helper Python integration environment. |
| `TestR60OutboundControlBackpressureRecoversWithSendStatus` | Requires isolated outbound integration interpreter. |
| `TestSessionHistoryTwentyAgentPublishP99` | Opt-in performance gate `DW_SESSION_HISTORY_PERF=1`. |
| `TestSpecMCPEndToEnd` | Requires `DW_SPEC_E2E_PYTHON`. |
| `TestBlockerAcrossRealHTTPHelperIPCMCP` | Requires the locked helper Python integration environment. |

## `cmd/workpulse` (9 skip events)

| Test | Skip condition |
|---|---|
| `TestR64AArchiveChild` | Standalone CLI child-process scenario. |
| `TestDCRAdditiveMigrationOldBinaryAndForward` | Requires independently built frozen old binary via `DW_DCR_OLD_BINARY`. |
| `TestUpgradeRotationKeepsNewCredentialOnSharedWork` | Requires `DW_HELPER_TEST_PYTHON` with `websockets>=15`; selected interpreter could not import it. |
| `TestNPSessionPG8To9AndR50BinaryCompatibility` | Requires independently built current and certified R50 binary paths. |
| `TestR31OldBinarySchemaReadCompatibility` | Requires independently built R30 binary via `R31_R30_BINARY`. |
| `TestHLCFaultProcessMatrix` | Isolated `tests/hlc/fault_matrix.py` runner. |
| `TestHLCBindFailure` | Isolated startup-failure runner. |
| `TestHLCLoadMatrix` | Isolated `tests/hlc/process_matrix.py` actual-process runner. |
| `TestHLCS007Full` | Isolated full mixed-fault `tests/hlc/s007_full.py` runner. |

## Other pending acceptance

| Case | Condition |
|---|---|
| PWA Chromium/WebKit dual-engine gate | WebKit launch is environment-unavailable on this host due missing dynamic libraries; coder56 is assigned to run all PWA WebKit cases during independent review; see `WEBKIT-ENVIRONMENT.txt`. |
| PWA iOS Safari installation/cold start and login/logout revocation | Physical iOS device and owner acceptance pending. |
| PWA Android Chrome installation/cold start and login/logout revocation | Physical Android device and owner acceptance pending. |
