# P2d-c PG strict 用例数与具名 SKIP

以下名单由同目录原始 Go JSON 生成。SKIP 不冒充 PASS；各包进程 rc 均为 0。

## internal/store

- 顶层：485 PASS／0 FAIL／5 SKIP
- 含子测试：790 PASS／0 FAIL／5 SKIP
- 具名 SKIP（含子测试）：

  - `TestConsoleTaskLegacyDODMigrationPendingProductionCount`
  - `TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling`
  - `TestFeishuStickyOldHubMigrationRollbackCompatibility`
  - `TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy`
  - `TestR10RestartChildAuthority`

## internal/m8

- 顶层：1132 PASS／0 FAIL／27 SKIP
- 含子测试：1948 PASS／0 FAIL／47 SKIP
- 具名 SKIP（含子测试）：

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

## internal/datad

- 顶层：41 PASS／0 FAIL／12 SKIP
- 含子测试：51 PASS／0 FAIL／12 SKIP
- 具名 SKIP（含子测试）：

  - `TestPGA2ConcurrentUnique`
  - `TestPGACLThreeRoles`
  - `TestPGAssignFull`
  - `TestPGB3CrossTask`
  - `TestPGB4PutAssignInterleave`
  - `TestPGC1CrossTaskConcurrentSameRID`
  - `TestPGC1LockOrderNoDeadlock`
  - `TestPGC1ResponseLossRetry`
  - `TestPGGCFirstResults`
  - `TestPGIntegration`
  - `TestPGMigrateOnly`
  - `TestPGRoleNoLeak`

## cmd/workpulse

- 顶层：199 PASS／0 FAIL／8 SKIP
- 含子测试：326 PASS／0 FAIL／8 SKIP
- 具名 SKIP（含子测试）：

  - `TestDCRAdditiveMigrationOldBinaryAndForward`
  - `TestHLCBindFailure`
  - `TestHLCFaultProcessMatrix`
  - `TestHLCLoadMatrix`
  - `TestHLCS007Full`
  - `TestNPSessionPG8To9AndR50BinaryCompatibility`
  - `TestR31OldBinarySchemaReadCompatibility`
  - `TestR64AArchiveChild`

## 环境说明

- `internal/datad` 的 12 项真 PG 集成由其既有 `DATAD_TEST_PG_*_DSN` 门控；本件未获新外部数据库或凭据授权，因此保留具名 SKIP，MemStore 同套核心流已实际执行。
- 其余包的 SKIP 含真实外部桌面／旧二进制／性能或特定集成前置，均逐项列名；没有用省略子测试的计数替代整包。
- 最终 `cmd/workpulse` 显式提供既有本地 helper venv Python，真实本地 MCP 往返已执行并通过。
