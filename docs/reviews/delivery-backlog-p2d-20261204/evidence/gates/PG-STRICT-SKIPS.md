# P2d-a PG strict 具名 SKIP

- store：顶层 {'pass': 478, 'fail': 0, 'skip': 5}；含子测试 {'pass': 759, 'fail': 0, 'skip': 5}。
- m8：顶层 {'pass': 1117, 'fail': 0, 'skip': 27}；含子测试 {'pass': 1910, 'fail': 0, 'skip': 47}。

## internal/store

- `TestConsoleTaskLegacyDODMigrationPendingProductionCount`
- `TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling`
- `TestFeishuStickyOldHubMigrationRollbackCompatibility`
- `TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy`
- `TestR10RestartChildAuthority`

## internal/m8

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
