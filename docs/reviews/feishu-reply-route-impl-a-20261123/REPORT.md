# S-FEISHU-REPLY-ROUTE-IMPL-A 实施自测交件

状态：实现与本地自测完成，提交独立复核；internal/version 的既有基线红项未修，真实飞书三格待授权。本文不作独立验收或上线结论。

## 坐标与范围

- 仓库：工蜂 wego-ai/dingwei；实施分支 `coder56solzzc/feishu-reply-route-impl-a-20261123`。
- 基线：`2c16b482f210a4a454032aff9353a113cf5510fc`。冻结设计 `6b233430e2c00de1e8309b27f38008dd01e9f312`，独立设计复核 `fe617660e644882c65bb4910d8692318aabff3e1`。
- 首轮产品／测试源锚：`0aedbd05d5caed4c55cf7d19e8316ab5e1b9dfdf`；首轮交件 f5b977aa5 仅追加报告、证据与 OpenSpec 交接记录。REWORK-1 后续增量见末节。交付 tip/tree 见回信，避免把报告提交自身写入自身。
- 仅 Phase 1 A／M0：可信私聊 parent 回复命中原席；缺映射不投正文，提示并列本人候选。显式选择符仍优先；命中不续粘滞。B、M1、群聊、helper reply 均不实现。默认不开启。
- 未改 r64a 冻结分支、main、版本号；不出制品、不部署、不重启、不向真实飞书发信。独立验收由 qwen 做，本文仅为本席实施自测。

## 实现与边界

PG 身份域新增 0118，五张 FR1 表保存发送 intent／sent map／reply operation／技术 fence／guard state；不存正文与凭据原文。SQLite 0083 只加内部引用、operation 唯一索引及 latch 防重置触发器。实施前已对 main 与 r64a 重核占号；PG 账本条目由 21 到 22，SQLite 条目由 81 到 82（末编号 0083，不能把条目数写成 83）。

原始专属连接的 stable Agent ID 与凭据摘要在入口捕获，AMR 和 reply-to-origin 携带；迟到任务不按同名当前席猜身份。HMAC 对 redaction 后最终实际发送的 channel／ToID／ToType／Text 和冻结域／发送者规范化，worker 重算。发送必须先提交 sending，至多一次 Send；timeout／取消／丢回执诚实记 unknown。成功 msgID 的同 attempt 回填先原子写 map＋sent，再 Ack SQLite；Ack 丢失只补 Ack。技术 fence 永不自动清理，生产容量百万，测试可注入小容量。

SDK 与 standard verified webhook 记录独立 FR1 证明，后者不把现有 PM／澄清 Authenticated 改真。核 bot/app/tenant/epoch、真实 parent_id、原始 create_time、sender 及收件域；SDK oc_ ChatID 不直接与 personal 实体比较，按真实 subject 规范化。抄送副本仍先抑制，PG 错误和不完整证明不作为缺映射回落。

物理写前，取得实际连接 write gate，再核 operation／当前连接／稳定 ID／owner／凭据／域，以短 PG owner→Agent 行锁准入；提交释放 PG 锁后重核当前连接和有效期再写 socket。撤权事务无 PG 锁跨网络等待。撤权／换代在准入前发生即零新写；准入后的至多一个在途操作可结束并按既有收据如实结算，不强夺在途 syscall。

维护登记在 Hub owned 生命周期，关闭库前收齐，不依赖捕获或粘滞开关。每分钟最多十批，每批三张明细表合计最多二百，单批上下文二秒。PG 时间观察证据和 ever_enabled 不清理；时钟回拨拒绝新准入／入站决定／清理。SQLite latch 一旦 true，通用配置 upsert、CAS、delete 都不能复位；缺明细的旧引用继续拒绝。

## FR1 对照

| 判据 | 可复跑测试／验证器 | 撤修 |
|---|---|---|
| FR1-001 装配／持久引用 | TestFR1Journal schema、TestFR1SQLiteMarkersAndConflictChecks、迁移固定清单 | M01_marker |
| FR1-002 原始身份 | TestFR1OriginalIdentityCapture、TestFR1ReplyOriginCarriesOriginalJobIdentity（真队列边界） | M02_original_job |
| FR1-003 信任与域 | TestFR1HubRoutingAndBoundaries 下 unverified／wrong-tenant／wrong-app／missing-time／old-time／root-not-parent／proxy／cross-recipient；TestFR1StandardWebhookSeparateAuthority | M03_proof、M03_tenant、M03_native_runtime、M03_provenance |
| FR1-004 单次发送／诚实 unknown | TestFR1ProductionOutboundLoopAckLoss；真实 PG 的 single-send、unknown、receipt-retry、ambiguous-begin、late-receipt、capacity | M04_unknown、M04_hmac、M04_capacity |
| FR1-005 跨库去重 | N1 SQLite 明确失败保持 pending、原决定恢复；PG checkpoint 失败独立维护补账；accepted 回执丢失唤醒原行；accepted 缺 SQLite 拒绝；引用冲突 | M05_ref_conflict、M05_missing_accepted、M05_reconcile_hmac／wiring／settled／tick |
| FR1-006 独立物理准入 | TestFR1GuardAfterFeatureOffAndWriteGate、TestFR1ConnectionReplacementDuringAdmission；PG revoke/rotation、owner-Agent-lock-order | M06_outgoing_revoke、M06_socket_revoke、M06_generation、M06_N4_reverse_locks |
| FR1-007 M0／优先级 | hit-dedup-no-sticky-renewal、M0-no-body-own-candidates、selector-before-reply | M07_miss_fallthrough、M07_view_observation |
| FR1-008 清理／恢复 | off-cleanup-and-unmarked-source-replay、clock-rollback、TestFR1MaintenanceOwnedAndIndependentOfFlags、latch reset 三路径、混合记录合计清理上限 | M08_forget_fence、M08_clock、M08_latch_reset、M08_cleanup_budget |
| FR1-009 B 采集排除 | PG no-B-schema、SCOPE_VERIFY.py：不新增观察表／union_id／提醒许可 | M09_B_schema |
| FR1-010 B 展示排除 | SCOPE_VERIFY.py：不新增本人账号查看／解绑／提醒入口 | M10_B_API |

FR1-009／010 是本单的负向范围检查，不能据此声称已交付 B。

## N-1～N-4

N-1：维护按既有 SQLite 行分页核原入站与冻结 HMAC，补 PG 检查点并唤醒同一条投递；PG 实际已 accepted 但回执丢失也只唤醒旧行，无需第三方回调。缺 SQLite 行不自动造新提交。PG 已接受“冻结决定”但 SQLite 明确失败时，operation 仍 pending；同一 operation 重入时只按原 target 读回／补入，不再走选择器；维护自身无 SQLite 证据则保持待确认。PG state 已 accepted 而 SQLite 不存在是另一格：视为损坏，不自动重投。两格均有用例，不能混称。

N-2：PG.capacity 构造值生产固定百万；同 guard 行锁中计数并拒绝，单测缩小容量，未暴露线上降保护环境开关。

N-3：降级 runbook 明写双库同时回到启用前快照会同时丢启用证据，程序无法区分从未启用；必须先外部冻结并恢复 fence 证据，不能声称双库同回滚自动安全。

N-4：write gate→PG 观察／owner→Agent 短事务→提交→代际重核→有界物理写；没有 PG 锁等待连接 gate。真实 PG 测试持 owner 锁并尝试改 Agent，与准入并发；反转锁序刀必须因 deadlock 转红。HMAC 使用共用纯函数，字段固定顺序，保留原正文／AMR 业务语义。

## 改了／删了什么

没有删除原断言或测试文件，没有改 helper inventory／entrypoints、lock、Console 页面／浏览器脚本。

- cmd/workpulse/migrate_refuse_test.go：固定 wantMigrations 清单原全部条目保留，仅在 0117 后追加 0118；逐条账本检查和空库不建账号断言保留。
- internal/m8/claim_client_integration_test.go：生产迁移完整字符串原条目保留，仅插入 0118，重跑幂等与 CheckSchema 断言保留。
- internal/store/r63_integrated_migration_inventory_test.go：`len(entries)!=81`→`!=82`（81+FR1一条），固定 tail 原五项保留，末尾追加 0083；不改为从待测迁移器动态生成 expected。
- internal/store/session_delivery_ack_v2_migration_test.go：历史 ACK-v2 夹具原样施加旧迁移；与已有 source_agent_id shape 补齐同理，加空默认 fr1_operation_id 以供当前 reader，历史内容／计数／时间／unknown 断言保留并增加 FR1 引用必须为空。
- 其余测试为新增。产品由原 writer 的直接 Send／Fail 路径前加 FR1 管理分支，普通未标记且无 fence 仍走原路径；未知的 FR1 不进入普通 Fail 自动重试。source capture 对缺稳定身份的历史／系统件不发明映射。

## 现场 SKIP 与验收前置

三格真实飞书均 SKIP：FR1-LIVE-01 原席消息回复命中、FR1-LIVE-02 无映射提示且正文零投、FR1-LIVE-03 parent 与显式 #席位并存时显式优先。原因：本单未授权真实飞书发送／现网操作。后续须组长批准窗口，按 runbook 备份双库、配置原生渠道域和密钥、核迁移／latch／fence 后执行；本地 Fake gateway 与真实 HTTP/WS 不冒充真实飞书现场。

## 已知基线项

internal/version.TestR60ReleasePins 钉 0.2.3.40，与 main 2c16b482 的 0.2.3.43 不一致，原 main 原字节整包复跑同红。沿用组长此前登记 r64b 的口径，本单不改该无关版本测试，不把四包门混报全绿。完整读数及基线原始日志附 evidence；其余门已完成，见下表与 GATES.json。


## 最终门与复跑证据

最终产品／测试锚 0aedbd05d；Go 与 helper 均在该锚、UID1001、隔离 HOME、新短 TMPDIR 下运行，剥离继承的 SH_／DINGWEI_／DW_／DATAD_ 环境。Go 1.22.2 来自 Ubuntu 包，仅用于测试；无发版构建。原始带 UTC 的 Go JSON、helper 日志和逐名 SKIP 见 evidence。

| 门 | rc／读数 | 证据 |
|---|---|---|
| cmd/workpulse 整包 PG strict | 0；296 pass／8 skip | go-release.jsonl.gz |
| internal/m8 整包 PG strict | 0；1710 pass／45 skip | 同上 |
| internal/store 整包 PG strict | 0；706 pass／5 skip | 同上 |
| internal/version 整包 | 1；4 pass，唯一 TestR60ReleasePins 红 | 同上＋baseline-version.log.gz |
| internal/feishu、internal/feishureply 整包 | 均 0；23 pass／1 skip、18 pass／0 skip | 同上 |
| 完整 scripts/run-build-tests.sh | 0；claude／codex 各1299/1299，97文件；Python27／shell2，真实HTTP/IPC/PG尾门完成 | helper-release.log.gz |
| 全量浏览器 runner（未选格） | 0；59/59；Playwright1.56.1／Chromium141.0.7390.37 | browser.log.gz、browser-receipt.txt |
| OpenSpec validate --all --strict | 58 passed／0 failed | openspec.log.gz |
| 撤修刀矩阵／恢复 | 27/27 业务红；恢复 rc0 | MUTATIONS.json、mutations/、restored.log.gz |

Go 合并命令 rc1，不能记为全门绿；原因仅上述版本钉值。pass／skip 为 Go 测试事件数，含子测试，不与 Python unittest 数量混算。逐名跳过原因在 SKIPS.json；本单 FR1 真 PG 正向与变异未跳过。浏览器于 b9bc9f6b 跑完，整棵 view-service 与 runner 在基线、该锚、最终0aed间逐字节相同（BROWSER_SOURCE_EQUIVALENCE.json）；未把 Chromium 结果冒称 WebKit 或真实飞书验收。

复跑：python3 docs/reviews/feishu-reply-route-impl-a-20261123/VERIFY.py 核源码／证据哈希及记录完整性，不替代独立执行。MUTATE.py --help 给出隔离 worktree 撤修命令，每刀的原命令、UTC、rc、首个红句与日志 SHA 在 MUTATIONS.json；最终27刀均以0aed为基准，编译失败不计业务红。SCOPE_VERIFY.py 是 FR1-009／010 的负向范围判据。

中间开发轮曾因迁移固定清单未补、边写边跑及复用 TMPDIR 的旧 SQLite 账本而失败，均未用作最终通过证据；最终使用稳定源码和全新短 TMPDIR 重跑。首轮 helper 环境失败日志单列 first-helper-failed.log.gz，后续完整双 profile 及尾门 rc0 替代它；不能将局部通过拼成完整门通过。

下一步：qwen 独立复核，重点核 HMAC 规范化、锁序、跨库恢复和逐条撤修红句；真实飞书三格须另获组长窗口。若 r64a 上线后需换基，等待组长明确令，当前不 rebase。实施分支交审后只追加，不改写。

## REWORK-1 增量（首轮结论由本节更新）

qwen 独立复核 b2f98bec532a84f851213aa16f16db54575d0d2a 为 REWORK，唯一阻断 R1 是出站 Prepare 失败／提交不明没有专用可红负测。本轮新增正式用例，未改已有出站错误处理逻辑；O-1 统一 hmac.Equal，O-3 补 PG 故障可用性说明。最新产品／测试锚 7f4b7966b，四包与 Q3 读数见 [rework1/REPORT.md](rework1/REPORT.md)，后续独立复核仍待 qwen。O-2 空正文 prepare／writer 规范化不一致登记后续处理，本轮不改。首轮27刀及 Go/version基线读数保留历史，不冒充本轮重跑。
