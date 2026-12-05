# race 红项逐名归属

SOURCE `6a28dbda97cf34c3a2333f0e03be37775c4452d9`；完整覆盖聚合rc1，不报PASS。原始完整分片红项均保留，下面对照不改写任何原结果。命令、UTC、每次run/pass/fail与源锚见evidence中的race-observation-matrix和各RUN/log；大JSON按MANIFEST以gzip无损保存。

| 原分片具名红项 | 归属及限制 |
| --- | --- |
| `TestAdmissionUnknownStaysPendingUntilAnySameSessionTurnEnds` | 具体用例基线三轮未复现 |
| `TestAnotherMessagesTurnEndConvergesUnknownDelivery` | 具体用例基线同夹具组复现 |
| `TestBlockerAcrossRealHTTPHelperIPCMCP` | 具体用例基线复现 |
| `TestBlockerAcrossRealHTTPHelperIPCMCP/missing_identity_ack_returns_to_hub` | 具体用例基线复现 |
| `TestExternalCapabilitySurvivesDirectoryOutageWithoutLegacyFallback` | 具体用例基线复现 |
| `TestHIO4096EventsBusinessAndACKStayConnected` | 具体用例基线复现 |
| `TestHelperSelfUpdateEndToEnd` | 原超时归属未定；单跑及基线前序组三轮未复现 |
| `TestHelperSelfUpdateEndToEnd/install_restart_confirm` | 原超时归属未定；单跑及基线前序组三轮未复现 |
| `TestLateAdmissionAndProcessedConfirmationsSupersedeUnknownProjection` | 具体用例基线同夹具组复现 |
| `TestLateAdmissionAndProcessedConfirmationsSupersedeUnknownProjection/processed` | 具体用例基线三轮未复现 |
| `TestR14LateReconciliationPreservesNewerBinding` | 同旧假时钟机制；具体用例基线三轮未复现 |
| `TestR14PendingMaintenanceJoinsLifetime` | 具体用例基线同夹具组复现 |
| `TestR14S007TTLAndClockRollback` | 同旧假时钟机制；具体用例基线三轮未复现 |
| `TestR14S007TTLAndClockRollback/rollback` | 同旧假时钟机制；具体用例基线三轮未复现 |
| `TestR14S008ActualAgentLateReplyDoesNotRenew` | 具体用例基线同夹具组复现 |
| `TestR14S011CandidateOrdering` | 同旧假时钟机制；具体用例基线三轮未复现 |
| `TestR14S015RestartPreservesExpiry` | 同旧假时钟机制；具体用例基线三轮未复现 |
| `TestR14S019CommitFailureVisibleAndBlocked` | 同旧假时钟机制；具体用例基线三轮未复现 |
| `TestReceiverBacklogAuthenticatedWireReceiptAndQuery` | 具体用例基线复现 |
| `TestReceiverBacklogFreshnessReplayAndReplacement` | 具体用例基线复现 |
| `TestReceiverBacklogHostedScalarQueryDoesNotEnableOSMetrics` | 具体用例基线复现 |
| `TestReceiverBacklogReadyCacheRechecksConnectionAndDeadline` | 具体用例基线复现 |
| `TestReceiverBacklogSenderOwnDeliveryImmutableIdentityAndCurrentACL` | 具体用例基线复现 |

“同旧假时钟机制”只表示源码/栈及公共夹具的既有问题被证实，不声称该具体用例在main一定复现。父项与子项分别列出，避免用父项红替代具体子项归属。所有对照不作豁免，不把race原红改成通过。

## O-EXT-CAP-OUTAGE-FIXTURE-RACE 组长裁定补记

本项已按组长定为基线夹具，L03内不修、原红保留。两边固定commit/path/blob/解压原文SHA与独立小单坐标见 [裁定与原文](OUTAGE-FIXTURE-RACE-RULING.md)。其它原失败及归属未定逐项保持，原完整race aggregate1不改写；整门余项口径已3ea0047e2eb9核对，待明确后追加。本次只文档，不改变SOURCE6a28dbda或0126。
