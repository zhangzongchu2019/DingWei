# P2d-b PG strict 具名 SKIP

机器汇总分别为 `p2db-pg-strict-store-final-summary.json` 与 `p2db-pg-strict-m8-final-summary.json`；以下含全部具名跳过子测试。

## internal/store

顶层 485 PASS／0 FAIL／5 SKIP；含子测试 790 PASS／0 FAIL／5 SKIP。

- `TestConsoleTaskLegacyDODMigrationPendingProductionCount`
- `TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling`
- `TestFeishuStickyOldHubMigrationRollbackCompatibility`
- `TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy`
- `TestR10RestartChildAuthority`

## internal/m8

顶层 1123 PASS／0 FAIL／27 SKIP；含子测试 1916 PASS／0 FAIL／47 SKIP。

- `TestBlockerAcrossRealHTTPHelperIPCMCP`
- `TestChangeEvidenceConsoleBrowser`
- `TestConsolePlatformPayloadDump`
- `TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel`
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/dispatch_sent_receipt_unread`
- `TestDeliveryACKActualCLIAdmissionCrashWindows/claude/receipt_before_admitted_persist`
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/dispatch_sent_receipt_unread`
- `TestDeliveryACKActualCLIAdmissionCrashWindows/codex/receipt_before_admitted_persist`
- `TestDeliveryACKActualCLICancelAtomicBoundary/claude`
- `TestDeliveryACKActualCLICancelAtomicBoundary/codex`
- `TestDeliveryACKActualCLILateWireTerminal`
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/claude`
- `TestDeliveryACKActualCLILegacyUpgradeKeepsPerDeliveryProvenance/codex`
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude`
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/claude_explicit`
- `TestDeliveryACKActualCLIQueuedAdmissionAndTerminal/codex`
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected`
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/claude/drop_injected_confirm`
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected`
- `TestDeliveryACKActualCLIReplaysPredecessorAcrossDisconnect/codex/drop_injected_confirm`
- `TestDesktopMCPRoundTripAcrossRealHub`
- `TestDeviceClaimAcrossActualClientAndHub`
- `TestDeviceClaimAcrossActualClientAndPostgres`
- `TestEnvelopeReadTimeoutEnvironmentChild`
- `TestFailureNoticeDriverTurnEndToEnd`
- `TestGroupReplyMCP`
- `TestHelper0232MixedVersionEndToEnd`
- `TestHelperSelfUpdateEndToEnd/install_restart_confirm`
- `TestHelperSelfUpdateEndToEnd/new_layout_rejected_keeps_factory_and_projects_reason`
- `TestHelperSelfUpdateEndToEnd/sha_mismatch_keeps_factory`
- `TestHostedBodySendAcrossRealHub`
- `TestHostedBodySendSameRequestIDAcrossCLIProcesses`
- `TestLegacyIngressBurstKeepsFIFOAndCommittedACK`
- `TestLegacyIngressDefaultCycleLongBusinessKeepsPong`
- `TestLegacyIngressLimitedWirePongCompetition`
- `TestLegacyIngressReadPauseResumesWithoutDisconnect`
- `TestLegacyIngressSmallControlBlockedPhysicalWrite`
- `TestLegacyIngressSmallControlReadPause`
- `TestMuxProductHTTP1EightSeats`
- `TestPilotQuestionAcrossRealHTTPHelperIPCMCP`
- `TestPilotTemplateAcrossRealHTTPHelperIPCMCP`
- `TestProjectContextAcrossRealHTTPHelperIPCMCP`
- `TestR60OutboundControlBackpressureRecoversWithSendStatus`
- `TestReceiverBacklogSlowQueriesDoNotDelayOriginalDoubleCLI/delay`
- `TestReceiverBacklogSlowQueriesDoNotDelayOriginalDoubleCLI/hang`
- `TestSessionHistoryTwentyAgentPublishP99`
- `TestSpecMCPEndToEnd`
