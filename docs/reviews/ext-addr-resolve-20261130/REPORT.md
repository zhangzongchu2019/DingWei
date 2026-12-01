# S-EXT-ADDR-RESOLVE-20261130 候选报告

## 结论与坐标

候选实现，待组长派独立复核；不自验收。目标 r70，未部署、未推 main、未修改其它冻结分支。

- 仓库：ssh://git@git.code.tencent.com/wego-ai/dingwei.git
- 分支：coder56solzzc/ext-addr-resolve-20261130
- 合并基：edb83a8345e4599caf938b65c36b38e453fdd9fd。
- 完整门固定 SOURCE：758567906f074ccae4a41e98e47e49420db6224d，tree ec7dd2af1486c9a83186643d44b40c7b0d5bc12f。
- 交件 tip/tree 与 ls-remote：以交件信及独立读取为准，最后追加仅报告、OpenSpec 状态和原始证据。
- 依据：rulings 997c7ea6，㊿-补222～224；诊断 cb7fadf8 第四、六节。

## EXT-OUT-1 按补223收口

原诊断的 OPEN 由业主补223补足：lgx 试 wwz、AG14、完整全名，只有完整全名能送达。定因为缺地址补全，并入 EXT-OUT-2。本单没有另修 Hub 持久缓存，不把无拒绝日志推导为发送成功。现网 lgx 当次 request_id/原回执并未因此凭空补齐；定因依据明确是业主新增事实和本机路径验证。修复候选须复核及后续发布才会改变现网。

## 实现与边界

internal/identity/send_target.go 先从认证发送方所在真实组的成员并集构造有权候选，逐个按当前身份、属主和通信权威校验；外部权威复用租户、普通组、真实 AG 及代际，不以 presence、From、同 owner 或 LIVE-TARGETS 代替授权。源、目标暂停/吊销、属主禁用均不作为可发送对象。数据库不可用返回固定 unavailable，候选超过 4096 明确失败，不截取出“唯一”。完整全名保留精确点查，不因别名候选上限失效。

四形态为精确两段 full、Agent 短名、有效配对 AG 对应外部席、可信已存显示名；同一稳定 ID 多别名只算一个，歧义只列有权 full/display/AG，上限 32 并带 total。ASCII 名不区分大小写，显示名 NFC；输入最多 512 UTF-8 字节，拒控制/Cf 字符。非法 dotted full 不回退显示名或前缀。内部 Agent 若实际名为 AG13，照统一 ID 集合规则匹配；没有把任意内部多人编组号解释成一个人。外部不提供前缀/子串；内部原前缀仅在精确零命中后，同 owner、有权、在线且唯一时兜底。

Hub selector、普通 Agent 路由及只读解析控制帧共用此服务。helper 工具/IPC 经同一只读解析；外部 MCP Agent 原发信 API 仍保留其精确全名协议，本单没有扩大它的工具输入约定。旧内部 selector 的“跨属主短名一律拒”测试按补224更新为“有权唯一送达，退出真实组后拒绝且不泄漏正文”；原 owner roster 隔离断言保留，禁用属主仍拒。

新能力 target_resolve_v1 默认不请求；按席位 SH_TARGET_RESOLVE_V1=1 才启用。Hub 先上后逐席启用，旧 Hub 不支持时不发新控制帧；完整全名保留旧路径。控制请求/响应均空正文，认证 WS、cap nonce、请求 nonce、sender stable ID 绑定，每连接每秒最多16次、32个并发等待，服务端单次查询2秒、helper等待3秒。所有 target_resolve_ 帧均不落业务/历史/模型；错误只含固定 reason 和有权候选，不含正文、凭据或原始数据库错误。

helper 接管新请求前拿唯一 target ID 和 canonical full，摘要保留原输入。已接管/unknown request ID 优先查持久原记录，断线、目录变化、改名均不重新解歧换目标；身份或名字不再有效时按原链路拒绝，不能改投别人。PG 外部入队事务重新核租户、身份、组、代际、过期/撤销和幂等。内部入队保留 full，避免已固定的跨属主对象被缩成短名而丢失路由；物理发送继续走原稳定 ID 防护。

别名索引为 alias→候选 ID 集合，旧唯一表只保留真正唯一项，不覆盖/删除 outbox 与 unknown 围栏。新索引另绑定认证 sender；旧 helper 回退、换发送方、再升级时只从该发送方的旧可信表重新建索引，不沿用另一发送方的候选。解析失败不回落旧索引；离线仅沿用既有可信绑定，不猜一个新显示名。已协商的无#输入只走 Agent 解析，ou_/oc_前缀不会自动回退飞书 API；显式飞书地址保持原命名空间。飞书能力响应不撤销 Agent 解析协商。

LIVE-TARGETS/OAuth ConsentGuard 没有改动，不伪造 Binding；现有撤权语义保持。VERSION 未改；部署、helper 升级和上线验收另派。

## 专项回归对应

| 验收 | 实际用例/判据 |
|---|---|
| 四形态×内/外×在线/离线 | TestSendTargetMatrixPG；16格，真实 Hub/WS、隔离PG、内部离线持久入队后重连；内部8件逐件核 ACK v2 已在真实账本 delivered，外部8件真实 Check/Wait/Ack |
| 真实 helper 完整链路 | TestExternalTargetOldAndNewHelperPG；真实 Python helper 协商后的 full/short/AG/display，逐格 Hub 持久、外部拉取及 ACK；与 Go 手拼协议矩阵分别列证据 |
| .47 full 兼容 | Git不可变源48a4affa929038f4b71fc5c1cc36b9227af84340，实际导出运行，完整全名 Hub durable+拉取+ACK；.41原兼容腿保留 |
| 歧义、越权、AG碰撞 | TestSendTargetFourFormsAndUnauthorizedNames / AmbiguityDedupAndInvalidFull / AGCollisionStatesAndBounds；PG矩阵另建不同租户的同显示名真实外部席，候选不泄漏 |
| 撤权后提交 | PG矩阵：非配对内部发送方先经普通组解析外部席，退出该组后直接调用真实 EnqueueFromHelper，必须失败且收件箱零新行；原AG解散后的 Hub 发送也拒绝 |
| 稳定ID/重连/旧缓存 | test_resolve_before_admission_and_reconnect_does_not_retarget；同请求在目录换成另一个ID后离线重放仍是原ID；旧版换发送方再升级格不沿用旧索引，原围栏不删 |
| 连接、nonce、来源与限额 | TestSendTargetControlConnectionAndLimits；test_wrong_connection_nonce_source_sender_are_ignored；撤销能力、限速、非法input、候选总量上限、full大目录兼容 |
| 普通内部前缀 | ControlConnection用例 opus 前缀只命中同owner在线内部源；原整包 selector/路由回归同时运行 |

## 五类撤修

run_mutations.py 只用 Go overlay 和独立 helper 包副本，不改工作树，不用编译红、环境红或缺依赖充数。每类要求 rc非零、业务标记和真实断言失败同时出现。

| 类别 | 删除保护 | 业务断言 |
|---|---|---|
| scope | 忽略候选权限判定 | SAR_AUTH_SCOPE：越权完整名不能出现唯一目标 |
| unique | 将多候选也当唯一 | SAR_UNIQUENESS：同名应明确歧义 |
| pin | 重放时改用目录新绑定并覆盖原目标 | SAR_PIN_STABLE_ID：持久目标必须仍为原ID/full |
| transaction | 普通组授权查询不再要求目标成员，只检查发送方成员 | SAR_TRANSACTION_REAUTHORIZE：退组目标不得入队 |
| overwrite | 吞掉本地候选集合的歧义 | SAR_NO_AMBIGUOUS_OVERWRITE：歧义新请求必须拒绝 |

最终结果和完整撤修源码/日志在 evidence/mutations-final4。恢复源的绿证据来自同一 SOURCE 的专项及完整门。

## 完整门

所有必需门固定 SOURCE `758567906f074ccae4a41e98e47e49420db6224d`，独立冻结工作树运行，开跑/结束均为干净树；每门先 df，RUN.json 记命令、UTC、SOURCE、状态，完整输出保留。白名单环境显式 HOME/WP_DB_PATH/WP_ADDR/WP_INTERNAL_ADDR/短 TMPDIR，剥继承 SH_/DINGWEI_；仅本机隔离 PG。Go1.22.2、锁定Python3.12.3 venv。

| 门 | 实际读数 | 原件 |
|---|---|---|
| SOURCE=锚 run-build-tests | rc0；Python执行 3068 次（含两个helper配置重复执行，非独立功能数）；helper_profiles=2、Python组27、shell组2；BUILD_TESTS_OK | evidence/gates/build-final4 |
| cmd/workpulse 整包 PG strict | rc0；条目 P/S/F=326/8/0；根执行=199/8/0 | evidence/gates/cmd-final4-pg-strict |
| internal/m8 整包 -count=3 PG strict | rc0；条目 P/S/F=5574/87/0；根执行=3213/33/0；1082个不同根名称，每个恰好执行3次 | evidence/gates/m8-count3-45m |
| identity专项恢复源 | rc0；条目 P/S/F=4/0/0；根执行=4/0/0 | evidence/gates/identity-final4 |
| 五类撤修 | 驱动rc0；5/5有效业务红，每把rc1；源码及断言全文留档 | evidence/mutations-final4 |
| OpenSpec --all --strict | rc0，74 passed /0 failed；本change单独strict也rc0 | evidence/gates/strict-all-final4 |

Go条目包含根与子例，根执行另列；count=3的重复也显式计数，不混成独立场景。8个cmd跳过均为子进程入口、独立故障/负载runner或未给认证旧可执行文件；不是PG初始化跳过，详见 evidence/cmd-skips.json。m8逐项（含子例）跳过的原文见 evidence/m8-skips.json，涉及未显式设置的浏览器/CLI端到端夹具、延期模型、旧版混跑pin等；不算通过，不冒称缺系统依赖。本单真实helper、.47完整全名、PG四形态和真实ACK提交另有绿证据。

默认命令第一次 -count=3 触发Go整包默认10分钟watchdog（rc1），当时无断言失败，在第二轮的 TestDesktopDurableReceiptNeverPublishesCLIInjection 进入时被总时限终止。保留 evidence/gates/m8-final4-count3 全栈；随后同SOURCE只增加 `-timeout=45m`，保持完整包、三轮、PG strict和全部断言，整跑rc0。未将watchdog记录改成通过。

最终交件的产品文件逐字节等同上述SOURCE，见 evidence/PRODUCT-SHA256SUMS；后续追加仅报告、OpenSpec状态和证据。未以旧SOURCE等价论证代替本次完整三轮重跑。

## 真实失败与证据限制

开发中真实失败保留：别名路由提前绕过目标连接发布屏障（TestPublicationDiagnosticAuthenticatedRoutingAndWireNotice，真实整包失败，修后保留原拒绝语义与线上错误正文）、初版 queryRow 扫描编译错、测试夹具签名/权限/expiry参数错、旧 owner-scoped selector 断言与新契约冲突、旧能力回包覆盖协商、ou_AG短名误判飞书、含空格请求的离线重查，以及首版事务刀的 SQL 占位参数无效。修复后另跑，不覆盖原日志。数次整门为补强真实 ACK/旧版换席缓存验证而主动停止，STOPPED/RUN负退出码照存，不算通过；旧源码5刀有效记录亦不替代最终 SOURCE 的重跑。

开发期 dirty/untracked 日志只是过程记录，其 RUN.json 实录输入hash和状态，不能冒充某个已提交 tip 的完整门；最终候选只据干净 75856790 的 final4 日志。时间取各 RUN.json 本机 UTC 原值。正文和变异源码均仅经私有 Git 交付；无文件服务源码件、无真实凭据、无现网写入或部署。

## 交付布局与复核入口

核心：internal/identity/send_target.go、send_target_pg.go；Hub控制/共享路由：internal/m8/target_resolve.go（hub.go、outbound_receipt.go、outbound_recovery.go接线）；helper：tools/sessionhelper/sessionhelper/target_resolver.py（config.py、app.py及outbound三模块接线）。正式新增回归在 internal/identity/send_target_test.go、internal/m8/target_resolve_test.go、tools/sessionhelper/tests/test_target_resolver.py；旧owner/完整全名兼容测试按批准契约补强，清单仍完整。变更为 openspec/changes/ext-addr-resolve/。19个非docs/openspec改动路径与SHA均在 evidence/PRODUCT-SHA256SUMS。

SHA256SUMS覆盖evidence下除清单自身外全部交件文件，原日志按原字节保存，包含首版失败、受控停止、默认10分钟超时及五刀撤修源码；无效刀未计入有效五刀。源码只经私有Git，分支末尾为文档/证据追加。独立复核和上线由组长安排。

最终OpenSpec文档状态另复检全仓strict74/0，见 evidence/document-checks/strict-delivery-final（明确记录dirty文档状态，不替代冻结SOURCE上的完整门）。

## r68.1 / 0.2.3.51 版本位追加（2026-11-30）

来源：组长r68.1版本令，18:45Z期限，收到时实际18:44:14Z。已立即回执、形成版本SOURCE并启动三门；18:45Z进度信明确整门运行中，SOURCE先推供准备构建，不冒充门已通过；本节为实际结束读数。未改其他功能，未用原758门替代新SOURCE门。FAST已作废，不再推进。

新SOURCE `5449fac34a0b50d66b11c8966347dbd2ee9c0e01`，tree `677929bcb4bcab529513fb343b10f13ab562208b`；父bd893653含ENABLE文档。本SOURCE只改7个文件的.50→.51字面值：VERSION、Go常量、Go钉值测试、helper __init__、两个helper测试、pilot-context钉值。逐路径前后SHA及仅字面替换证明在 evidence/r681-version/VERSION-ONLY.json。页面源码没有写入版本号，没有SQL/迁移路径变化。原功能候选为f2ed4478，本节不再宣称所有产品文件与原758全字节相同；差别明确限于这次获批版本位。

|门|实际结果|读数|
|---|---|---|
|build-source|rc0，2026-11-30T18:44:41.094473+00:00～2026-11-30T18:54:29.198148+00:00|helper两profile各1376、101文件；Python配置执行合计3068、27入口、shell2|
|m8-whole|rc0，2026-11-30T18:44:41.093503+00:00～2026-11-30T18:53:28.961393+00:00|{'PASS': 1858, 'SKIP': 29, 'FAIL': 0, 'root_pass': 1071}（含子用例终态，根执行单列）；-count=1 -timeout=45m|
|cmd-pg-strict|rc0，2026-11-30T18:44:41.093438+00:00～2026-11-30T18:49:58.091689+00:00|{'PASS': 326, 'SKIP': 8, 'FAIL': 0, 'root_pass': 199}（含子用例终态，根执行单列）；PG strict|
|version-pins|rc0，2026-11-30T18:46:13.879494+00:00～2026-11-30T18:46:15.983314+00:00|5个版本钉值专项通过（明确选格，不是version整包）|

SOURCE所有门开跑/结束均干净，环境白名单剥继承SH_/DINGWEI_，显式隔离HOME/WP_DB_PATH/WP监听/短TMPDIR，每门先df。PG只走本机临时实例，不是现网。SKIP逐名及前置原因在evidence/r681-version/SKIPS.json，未把缺冻结旧二进制或专门子进程入口算执行绿，也未因缺PG绕过strict。原日志按原字节压缩保存。

ENABLE.md已明确lgx升级0.2.3.51 helper之后，在该helper自己的启动环境设置SH_TARGET_RESOLVE_V1=1并受控重启，逐条验证四形态/实际全名及目标取信；关回为置0并受控重启。按组长已核本单无迁移，平台回退由prodops换回r68 exe；旧Hub未协商新能力时helper不发新解析控制请求，完整名旧路径保留。本文不增加删库、清outbox或重发业务的步骤。本席没有部署、换exe、升级席位或启用生产开关；上线与独立复核仍由组长安排。

最终本节/ENABLE/证据追加为docs-only，实际构建SOURCE固定上面完整commit；交件同时报SOURCE tree与分支文档tip，避免把最后报告提交误当已测试源码。
