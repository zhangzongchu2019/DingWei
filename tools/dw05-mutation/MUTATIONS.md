# 产品侧变异登记

跑法：`python3 tools/dw05-mutation/run.py`。每把刀在独立副本里改源码，要求指定用例红、且红在它自己的断言码上；编不过、红在别处、连带红都不算。本件只列形状，读数不进仓。

哪些断言码没有专属变异，由工具跑完按字面打印，不手写。

| 编号 | 改坏什么 | 红在哪一条 |
|---|---|---|
| `T-25a` | 把 ACK 改成写入即回（入队即判 given） | `TestDL001_S01_S02_AckIsGivenWriteIsOnlyStored`（ledger） |
| `T-25b` | 让设备离线参与三段判定 | `TestDL001_S08_OnlineStateDoesNotChangeSegment`（ledger） |
| `T-26` | 把 answered 放回状态集合 | `TestDL001_S03_AnsweredIsDerivedOnly`（ledger） |
| `T-77a` | 在投递路径里加一个读 answered 的分支（静态扫描面） | `TestDL001_S04_DeliveryPathDoesNotReadAnswered`（dwcheck） |
| `T-77b` | 让三段判定真的去看有没有回信（行为面） | `TestR6_DL001_S04_AnsweredDoesNotAffectDelivery`（ledger） |
| `T-27` | 给账本加一个阻塞等待方法 | `TestDL001_S05_S06_NoBlockingWaitInProtocol`（ledger） |
| `T-78` | 把去重登记从受理的原子提交里拆出去**单独先提交** | `TestR6_P02_AdmissionIsAtomic`（pipeline） |
| `T-79` | 把「查到入队凭据即判已交」接回去 | `TestDL003_S01_EnqueueReceiptProvesOnlyEnqueued`（ledger） |
| `T-80` | 把内容摘要掺进入队幂等键 | `TestR6_P16_KeysHaveIndependentExpectations`（pipeline） |
| `T-80b` | 把设备从入队键的**实际计算**里拿掉（行为面） | `TestR6_P16_KeysHaveIndependentExpectations`（pipeline） |
| `T-81` | 让迟到的交接尝试回退状态 | `TestDL003_S06_LateAckDoesNotRegress`（ledger） |
| `T-29` | 对账里跳过「先显式失效」直接补队列 | `TestDL003_S02_ReconcileThreeOutcomes`（ledger） |
| `T-82` | 失效入队记录时丢掉设备过滤（撤一台就全失效） | `TestDL003_S08_RevokedBindingRecomputesOverAllDevices`（ledger） |
| `T-89` | 把最终交接凭据的键（连同查询）加上设备 | `TestDL003_S04_S17_S18_S21_IdempotentHandoff`（ledger） |
| `T-89b` | 把最终交接凭据的**主键**加上设备（只改主键） | `TestR8_HandoffReceiptIsUniqueAtTheDatabaseLevel`（ledger） |
| `T-89c`（**不能稳定转红，不作依据**） | 把交接认领去掉（并发下两台都投，只有下游计数露馅） | `TestR8_ConcurrentHandoffCallsDownstreamOnce`（ledger） |
| `T-29d` | 撤掉那个部分唯一索引（**单补丁**，独立咬库级硬保） | `TestR10_SameKeyAcrossAttemptsIsEnforcedByTheIndex`（ledger） |
| `T-79b` | 把「查到入队凭据即判已交」接回去（对账那一支） | `TestDL003_S02_ReconcileThreeOutcomes`（ledger） |
| `T-29b` | 补件时顺手把旧记录也改回可用（末态留下两条可用记录） | `TestDL003_S02_ReconcileThreeOutcomes`（ledger） |
| `T-29c` | 补件之后把那条失效记录删掉（末态看不出失效过） | `TestDL003_S02_ReconcileThreeOutcomes`（ledger） |
| `T-78b` | 受理失败时把去重记录留下（过期绑定那一支） | `TestR6_P02_AdmissionIsAtomic/受理失败时去重记录也不留`（pipeline） |
| `T-94` | 让判定面以外的包 import 展示子包（取自述原值的口子） | `TestR8_S18_OnlyRenderMayImportTheDisplayPass`（pipeline） |
| `T-97` | 在公开入口里多加一次**事务外**的读 | `TestR9_SnapshotThroughPublicEntryUsesExactlyOneTransaction`（ledger） |
| `T-98` | 闭包里经**助手**间接调一个公开读面（一层扫描看不见） | `TestR9_ReadTxClosureAndItsHelpersOnlyUseTheQueryer`（ledger） |
| `T-99` | 只读事务的闭包里写一次库 | `TestR9_SnapshotThroughPublicEntryUsesExactlyOneTransaction`（ledger） |
| `T-94b` | 把展示面的能力凭据**转出去**（绕过那条结构判据） | `TestR9_S18_NobodyReExportsTheCapability`（pipeline） |
| `T-90` | 去掉「权威恢复后退出未知」那一步 | `TestDL002_S04_UnknownOnlyFromUnreachableAuthority`（ledger） |
| `T-91a` | 没有可用入队记录也准交接 | `TestR6_P01_HandoffRequiresUsableQueue`（ledger） |
| `T-91b` | 掐掉 Fail 的前置终态检查（只掐一段） | `TestR6_P01_FailCannotOverrideGiven`（ledger） |
| `T-91c` | 把终态守卫**两段一起**掐掉（前置检查 + SQL 的 WHERE） | `TestR6_P01_FailCannotOverrideGiven`（ledger） |
| `T-17` | 删掉首投拦截（没有规则时也猜一个落点） | `TestAD001_S01_FirstDeliveryGoesToInbox`（routing） |
| `T-70` | 去掉路由选择的可信人会话绑定（整段） | `TestR6_P15_ChooseRequiresTrustedHumanSession`（routing） |
| `T-20` | 把内容摘要移出签名覆盖面 | `TestAD002_SigningCoverageIsFourItems`（envelope） |
| `T-73` | 只留「签名能验过」，去掉四者一致的后三项 | `TestAD002_S01_FourWayConsistency`（envelope） |
| `T-75` | 把签名去重记录改回进程内内存 | `TestAD002_S05_ReplayRejectedAcrossRestart`（envelope） |
| `T-22` | 把自述文本接进落账的授权来源记录 | `TestR6_P16_LedgerLinkIsReadBackFromTheDatabase`（pipeline） |
| `T-76` | 让授权判定包直接 import 自述块的类型 | `TestAD002_S18_DecisionPackagesDoNotImportSelfStated`（pipeline） |
| `T-76b` | 让自述文本经旁路进到判定**结果**里（行为面） | `TestAD002_S07_ConflictTextDoesNotChangeAuthz`（pipeline） |
| `T-88` | 掐掉日志出口上的全部转义（含通用控制字符分支） | `TestR6_P16_LogSinkEscapesAndRedacts`（pipeline） |
| `T-R14L7` | 放行依据写两遍（咬 R7 那条记录完整性与条数） | `TestR7_P15_DeclaredIdentitiesAreRedactedBeforeEscaping`（pipeline） |
| `T-R14L8` | 掐掉转义（咬 R8 那条记录完整性） | `TestR8_P03_EveryDeclaredFieldIsMaskedInTheRealSink`（pipeline） |
| `T-R14L9` | 掐掉转义（咬 R9 那条记录完整性） | `TestR9_P01_IdentityFieldsAreStructurallyEncoded`（pipeline） |
| `T-24` | 把 adapter 钉的 schemaVersion 改一位 | `TestAD001_S08_S10_AgainstRealOrcaCLI`（orcadapter） |
| `T-35` | 忽略 resume 位置（每次都从头读） | `TestVP001_S02_ResumeNoReplayNoGap`（viewstream） |
| `T-37` | 把一条「已读」文案放进导出的状态文案里 | `TestVP001_S04_NoReadWordingAnywhere`（render） |
| `T-39` | 让 ACK 能确认到还没发出的位置 | `TestR6RegressP15AckBeyondStream`（viewstream） |
| `T-P15b` | 把 ACK 的上界改回整条流的长度（不看这个客户端收没收到） | `TestR7_P15_AckBoundedByWhatThisClientReceived`（viewstream） |
| `T-31` | 允许主端不可达时在本地代授 | `TestDL003_S15_MirrorReadOnlyAndNoFallbackGrant`（grant） |
| `T-92` | 回执未知时重试一次原子写 | `TestR6P92UnknownReceiptPerformsZeroWrites`（grant） |
| `T-P03` | 把原子写的版本条件换回「当前最新 OID」 | `TestR6RegressP03StaleWriteOverwrites`（grant） |
| `T-P02` | 去掉受理时的正文一致性门 | `TestR6_P02_BodyDigestGate`（pipeline） |
| `T-R13L` | 去掉写收件箱那一笔的放行依据留痕 | `TestR13_LocalBasisIsLogged`（pipeline） |
| `T-R13L2` | 去掉事务里那一笔自愈的留痕 | `TestR13_LocalBasisIsLogged`（pipeline） |
| `T-R13R` | 把自愈留痕挪到登记之前（闸门那一支） | `TestR14_SelfHealIsReportedOnlyAfterRegistration`（pipeline） |
| `T-R14O` | 登记时不记放行来历（ops 查不到该清谁） | `TestR14_OpsCanListLocalDevicesWithProvenance`（pipeline） |
| `T-R14B` | 把留痕挪进事务里（收件箱回滚之后痕迹还在） | `TestR13_LocalBasisIsLogged`（pipeline） |
| `T-R14H` | 在归属校验**之前**就报自愈（校验失败也留痕） | `TestR13_LocalBasisIsLogged`（pipeline） |
| `T-R14G` | 去掉闸门那一支的自愈留痕 | `TestR14_SelfHealIsReportedOnlyAfterRegistration`（pipeline） |
| `T-R15C` | 把自愈的截止时刻放宽到「含同毫秒」 | `TestR15_SameMillisecondEvidenceDoesNotSelfHeal`（pipeline） |
| `T-R15I` | 把插入冲突也报成「插进去了」 | `TestR15_InsertConflictIsNotCountedAsSelfHeal`（pipeline） |
| `T-R15R` | 把事务内那一笔自愈挪到事务外（回滚也留册行） | `TestR15_SelfHealedThenInboxFailsLeavesNothing`（pipeline） |
| `T-R15M` | 迁移只认「版本号为 0 的库」（中断的半库不补） | `TestR15_InterruptedMigrationRecoversOnReopen`（store） |
| `T-R15V` | v3 那批补列只补第一列（半库补不齐） | `TestR15_HalfAppliedV3DatabaseIsCompleted`（store） |
| `T-R15N` | 后到的那一次登记改写册上的来历 | `TestR15_ConcurrentLoginAndSelfHealKeepFirstBasis`（pipeline） |
| `T-R16G` | 闸门不消费插入冲突（零插入也记自愈） | `TestR16_GateConsumesInsertConflict`（pipeline） |
| `T-R16W` | 写入侧不消费插入冲突（零插入也当自愈） | `TestR16_WriteSideConsumesInsertConflict`（pipeline） |
| `T-R16Z` | 零插入且册上没有那一行时仍按自愈放行 | `TestR16_ZeroInsertWithoutRowIsRefusedOnBothSides`（pipeline） |
| `T-R16S` | 闸门那一侧的截止时刻含同毫秒 | `TestR16_GateRejectsSameMillisecondEvidence`（pipeline） |
| `T-R16E` | 依据那一条记错证据时刻（差一毫秒） | `TestR13_LocalBasisIsLogged`（pipeline） |
| `T-R16X` | 把读数专用的口子写回普通包 | `TestR16_NoForTestSymbolsInNormalBuild`（dwcheck） |
| `T-R18G` | 重读到有效册行之后改成拒绝交接 | `TestR16_GateConsumesInsertConflict`（pipeline） |
| `T-R18Fp` | 把截止取数故障折回「未知」继续往下走 | `TestR18_CutoffQueryFailureKeepsPendingAndLeavesNoSideEffect`（pipeline） |
| `T-R18P` | 闸门侧另写一遍取受理时刻（两侧不再共用） | `TestR18_BothSidesShareOneCutoffAndKeepFailures`（pipeline） |
| `T-R19G` | 闸门把取数故障吞掉（直接调 MayHandoff 才看得见） | `TestR19_GateReturnsTheScanErrorDirectly`（pipeline） |
| `T-R19E` | 把原 Scan 错误换成一个无关错误 | `TestR18_CutoffQueryFailureKeepsPendingAndLeavesNoSideEffect`（pipeline） |
| `T-R21T` | 取不到随机数时回退到确定值（带毫秒） | `TestR8_ClaimTokenHasNoFallback`（ledger） |
| `T-R22S` | 把 randRead 这个包私有接缝改成导出符号 | `TestR22_ExportedAPISurfaceIsReviewed`（dwcheck） |
| `T-P02b` | 去掉明确授权门（只看有没有报错） | `TestR6_P02_AuthzAllowGate`（pipeline） |
| `T-P14` | 只对活跃行校验摘要（去掉冻结） | `TestR6_P14_DigestFreezeBothReadings`（ledger） |
| `T-P15` | 把展示面的迟到判定改回按方向比较 | `TestR6RegressP15AdvanceBlocksAuthoritativeDowngrade`（render） |
