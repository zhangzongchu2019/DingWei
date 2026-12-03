> 历史检查点，仅覆盖HPC扩围前；最终报告以helper-progress-close-20261203/REPORT.md为准。

# P2b/P2c 在办检查点（r71插队，未正式交候选、不作自验收）

## 坐标与范围

分支 coder56solzzc/delivery-backlog-p2bc-20261203；基线70a8baf4e9fd793c72bbe81eda36065bc3668347（含1d5941bc）。产品SOURCE `7854288c06e15920a63e7ba3c61404f453324d19`，tree 24d1476548afe3520aa3c91162da8a41e01ef609。SOURCE之后只追加docs／openspec证据；P2a冻结分支未动，无main推送、部署、版本位或数据库迁移。

按6f9ae7dd第8节只实现P2b＋P2c；P2d撤回、P2e飞书fanout、P2f lite不做。session_delivery真实归属应用SQLite，已有字段足够，不为原预估造PG迁移。

## 最终行为与证据

- 取消传输年龄、尝试次数、能力确认等待时间三类自动终止。未确认持久收件的原投递保留delivery_id/source_message_id、ACK协议与代际；failed_count保留并饱和，指数退避封顶。长期离线等待，不以心跳缺失推断删除。
- 已协商ACKv2且未保存收件前的queue_full改15秒背压；重复ACK不续期、不虚假AckMessage、不发失败重发建议。迟到queue_full不覆盖received/injected证据。旧helper明确可重试failed才续投；不可重试且缺未提交证据的失败保留legacy_admission_unknown，不自动重投、不冒充永久失败，也不宣称已入场。晚到busy不能解除未知；真实晚到终端回执只按旧transport-only语义收口。
- delivered、injected、admission_unknown不因等待或重启回queued、不bump generation、不再次提交模型。N1c/N6的session_unavailable是原生绑定/明确拒绝已持久failed的既有合同，本单不把它改为新的模型执行许可。
- 独立维护扫描每页最多100条元数据，以5秒context传给依赖，原身份绑定与当前授权复核；只凭确证删除、世代/绑定不符、撤权终止。临时查库错误延后，不作撤权。CAS事务保护并发收件，通知失败回滚，通知幂等；不查正文。通知资格沿用原有来源/ACK/回程授权，不新增越权回程。无历史不可变目标ID的行不猜新身份。底层Store若不响应context，不能承诺强杀其阻塞调用；同Hub TryLock避免维护重叠。
- 每次实际传输保留身份/授权守卫；sticky接单前不放行未知授权，已受理后临时身份错误只延后。专用评审/任务业务自身期限与守卫不改，不把业务过期与transport TTL混为一谈。
- 真实SQLite关闭再打开，48小时原件35次失败后仍原ID、原代际续投，unknown不重放，旧dead不复活。真实WS格越过旧3次上限到5次后原件恢复收件，新信正常。既有通知离线重连丢ACK仍同通知ID。

代码入口：internal/store/sqlite.go、session_delivery_ack.go、failure_notice.go、delivery_custody.go；internal/m8/hub.go、delivery_ack_v2.go、delivery_custody.go、sub_agent.go、feishu_sticky.go、fresh_target_delivery.go。OpenSpec delivery-backlog-p2bc，9条增量。

## 门（同一干净SOURCE）

官方Go1.22.2、锁定Python；显式独立HOME/WP/短TMPDIR，allowlist剥继承SH_*/DINGWEI_*及现网凭据。每门START/RUN/df-before与命令原文在evidence/gates/verified。上述门启动时dirty=false；仅本机临时PG，不访问现网。最终所有门在同一7854288c上实际重跑，不用此前输入等价证明替代新门；此前各次rc1仍照留。


| 包 | PASS（含子用例） | SKIP | FAIL | 顶层PASS |
| --- | ---: | ---: | ---: | ---: |
| store | 756 | 5 | 0 | 475 |
| m8 | 1949 | 24 | 0 | 1129 |
| workpulse | 326 | 8 | 0 | 199 |

run-build-tests rc0，helper两profile：[{"actual": 1497, "actual_SH_DRIVER": "claude", "expected": 1497, "files": 109, "groups": [1485, 12], "profile": "claude", "rc": 0}, {"actual": 1497, "actual_SH_DRIVER": "codex", "expected": 1497, "files": 109, "groups": [1485, 12], "profile": "codex", "rc": 0}]；27个Python入口、2个shell入口，BUILD_TESTS_OK。OpenSpec all strict89/0。相关真实Console六页签浏览器 Chromium10/10、WebKit10/10；五邻页草稿/iframe不变，无业务POST；renderer状态31/31。没有声称全量浏览器runner通过（本单要求相关套件）。

SKIP具名在SKIPS.md，理由逐项原文见原始日志；没有折算rc0豁免或虚报执行。JSON顶层与含子用例计数分开，不把包数算用例数。

## 撤修矩阵

在独立工作树从同SOURCE逐刀撤修，每刀还原文件再下一刀；全部14/14红在对应业务断言，无编译/依赖红充数。INPUT.diff、源SHA、命令和原始日志在evidence/gates/verified-mutations。

| 刀 | 真用例 | 读数 |
| --- | --- | --- |
| ttl | ^TestDeliveryPersistenceTransportAgeDoesNotTerminate$ | rc1，业务断言红 |
| sweep | ^TestFailureNoticeGlobalSweepPreservesNonterminalStates$ | rc1，业务断言红 |
| retry-cap | ^TestDeliveryPersistenceRetryBudgetDoesNotTerminate$ | rc1，业务断言红 |
| queue-full | ^TestDeliveryPersistenceQueueFullKeepsOriginalGenerationAndDeadline$ | rc1，业务断言红 |
| custody-receipt | ^TestDeliveryCustodyPageAndACKCompareAndSwap$ | rc1，业务断言红 |
| custody-temp | ^TestDeliveryCustodyOfflineTemporaryReadIsNotRevocation$ | rc1，业务断言红 |
| custody-binding | ^TestDeliveryCustodyNeverRetargetsImmutableName$ | rc1，业务断言红 |
| sticky-temp | ^TestDeliveryCustodyStickyStorageFailureDefersWithoutRelaxingAuthorization$ | rc1，业务断言红 |
| owned-no-replay | ^TestDeliveryPersistenceNeverReplaysV2OwnedOrUnknown$ | rc1，业务断言红 |
| old-dead | ^TestDeliveryPersistenceOldDeadOnlyInventoryNoResurrection$ | rc1，业务断言红 |
| legacy-no-replay | ^TestLegacyNonretryableFailureHoldsUnknownAndIgnoresLateBusy$ | rc1，业务断言红 |
| legacy-retry-hold | ^TestDeliveryPersistenceLegacyNonretryableUnknownCannotReplay$ | rc1，业务断言红 |
| legacy-busy-hold | ^TestDeliveryPersistenceLegacyNonretryableUnknownCannotReplay$ | rc1，业务断言红 |
| legacy-native-boundary | ^TestDeliveryPersistenceLegacyNonretryableUnknownCannotReplay$ | rc1，业务断言红 |

## 真失败与修正

前置两格在原基线因TTL/maxFailed业务红，原日志保留；初稿新增代码/测试曾有未用import、Selfhost夹具误用Hosted suspend、subagent.Fail原因前缀误传，均修正并保留原失败。旧store/Hub用例把TTL/cap/queue_full作为终态，按业主新合同改为持久等待，同时保留原通知隐私、事务回滚、ACK世代与能力协商断言，不删测试凑数。

31116661首次整包停在TestR8HTTPRealReliableReviewAndHumanOnlyFinalize。仅向本席m8.test发SIGQUIT取栈，确认WithOwnedAgentAuthorization持锁回调同步drain后新GetAgent再入相同锁；该次rc1，不算绿。随后a5ae9b46沿用现有PM/coordinate延后唤醒，对带内部不可变目标上下文的业务派发不再同步重入；背景drain从头鉴权，绝无跳过授权。旧构建因SOURCE变化由本席终止，标SUPERSEDED，不充作完整门；a5ae9b46的canonical rc0，但整条PG仅提及回流旧合同断言红。339837f3修旧测试后m8整包rc0。继续实核CLI retry_failed路径发现非重试旧ACK不能推断未提交，7854288c改为保守未知且增加原子/晚到ACK保护，最终在7854288c重新跑完整门，不拿此前绿代替新SOURCE。新测试曾因取消websocket读会关闭连接而无法发后续真实回执，修正夹具保留活连接，原失败保留。首轮撤修编排读日志路径错误及中止后残留的单刀工作树被排除，最终逐刀校验SOURCE与单文件delta再复跑14刀。

## 兼容、存量与限制

无helper产品差异（相对70a）、无新协议协商/状态、旧完整全名与旧ACK路径不变；未协商V2 queue_full扩展ACK仍被拒；纯旧ACK的queue_full仅在未收件时沿legacy背压，不覆盖已有受理证据；旧busy分支及显式协商场景在m8整包。P2a查单零等待和可见性实现不改；OBS-P2A-BASELINE-CLI-WINDOW仍是已登记的原有无ACK短租约物理重投窗口，本单不把未确认传输宣称为exactly-once模型执行。

历史dead只读盘点方案见HISTORICAL-INVENTORY.md；本次不查现网、不复活、不自动重发。已提交notice outbox照旧可送。回退到旧Hub会恢复旧TTL/次数政策，数据可读不代表新等待承诺继续成立，发布前需负责人明确；本件没有部署或回退操作。

请独立复核；不自验收，不开启P2d/e/f。

## 当前暂停点

2026-12-03：002-R2与KB B1复核已交，收到S-R71-INTEGRATION插队令（b3abe9efc6794c92bf4898f33dfc379d）。本目录保存7854288c全门与14刀证据；当前仅在办检查点，不报冻结候选、不请求复核、不并入r71。r71完成后再回本单核交件边界与远端坐标。
