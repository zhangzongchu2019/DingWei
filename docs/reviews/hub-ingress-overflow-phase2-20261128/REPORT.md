# Hub 入站溢出第二段候选交件

状态：作者同源必需门与四刀完成的候选，待独立复核；没有部署。

## 坐标、授权与范围

仓库ssh://git@git.code.tencent.com/wego-ai/dingwei.git；同分支coder56solzzc/hub-ingress-overflow-20261128。基3ee430cfc95f11b1543e060eb227d0e4793241aa；第一段eeaffb4140c82c441e87f82bbe5d47888d9da65c保持祖先，未改写。固定产品及测试源dcce6c08283b686e62e5e41e828e8f93f95dd57a。随后仅追加文档、任务勾选和原始证据，最终tip以回执/远端原行及Git对象核验为准。

依据第二段派单及组长07:19:24Z补充（dw-dlv_2417cebaa1750ba03fb372fd5cf7dac3）：只做Hub/internal/m8及必要store，方案A＋诊断。固定8000/s×4096并发20轮全绿，同档3ee红；无节流5轮、重连积压1000/2000/4000只测量。helper、协议、VERSION、部署以及两个冻结分支均不在本段改动范围。

## 实现

唯一WS Reader按闭集元数据分业务和canonical lane；普通无依赖业务可越过显示等待，未知/控制元数据保守走完整原路。事件鉴权dispatcher独立于业务handler，保留From、握手和子scope权限边界，来源冻结于当前认证连接。三条有界通道共享原2048项/32MiB连接预算、65536项/256MiB全局原始字节预算，责任到回调完成才归还，不把通道容量相加扩容。这是原始帧界，不是RSS承诺；解析信封、正文和批次副本同样有界但增加常数内存。

事件组最多256条/256KiB/2ms，显式整组一次进入原32槽store队列，同事务生成cursor及保留配额、provenance和gap；普通Append仍原32条/2ms收集。单事务内16行参数化INSERT分块，避免锁定modernc驱动逐参数扫描大参数表的额外成本。没有JSONB新依赖，也不改schema。存储/有序回调两个固定阶段；回调沿publish→unknown→AMR→mention，复用只读解析对象。大型/子scope事件保留单条有序通路。

ACK及其它因果控制等前置事件提交/回调；未来事件等该控制完成。部分前缀在控制边界提前flush，不为凑批等待因果上尚不可处理的未来事件；完成前缀以广播唤醒所有等待者。撤权/换代取消旧事件ctx与事务，检查旧连接归属；沿原WS关闭流程，不改协议关闭码。Reader每32帧让出CPU，不等待业务/数据库，不sleep、不背压、不丢canonical。

历史批失败沿原gap路径：View仍收到_history_gap，且不带伪造_history游标；普通业务继续。没有“业务已接受”等于“持久已提交”的承诺。

## 逐格验收

| 格 | 真实测试与读数入口 | 结果 |
| --- | --- | --- |
| 4096＋业务/ACK | burst20-required-all：8000/s×4096，3业务FIFO、真ACK代际1，逐页验4096个事件ID/sequence唯一有序；并发canonical/m8/cmd整门 | 20/20绿；3ee同档断线业务红 |
| ACK屏障/代际/提交 | TestHIOACKWaitsForCanonicalAndLedgerCommit；真实SQLite Repository阻塞history和ApplyACK，未提交无confirm；既有WrongGeneration/RealWS用例在整包内 | 定向race绿，整包读数见门表 |
| 出站去重 | TestHIOBatchPrefixOutboundReplayKeepsOneDurableIdentity：真ledger同逻辑ID重发不生成第二Intent/Delivery | 定向race绿 |
| AMR | TestHIOBatchAMRRoutesOnceWithoutMissingFragments：多片段＋重复终态 | 完整结果一次，race绿 |
| 提及 | TestHIOBatchMentionReplyIsCompleteAndUnique：甲乙文本镜像 | 不缺不重，race绿 |
| unknown | TestHIOBatchUnknownConvergesOnceWithoutLedgerSuccess | 一次unconfirmed_retryable，账本仍admission_unknown，race绿 |
| 批失败/旧代 | TestHIOEventBatchFailureKeepsBusinessAndGap；TestHIOReplacementCancelsOldHistoryAndCallbacks | gap＋业务/ACK保持；旧待写ctx被取消不提交，race绿 |
| 慢历史业务隔离 | TestHIOBusinessContinuesWhileCanonicalCommitBlocked | 真实pre-Append门阻塞时业务仍送达，race绿 |
| 诊断 | PrivacySourceAndAccounting/ForgedFrom/JournalTruncatesDetailAndRemainsNonblocking | 来源、守恒、脱敏、饱和/截断、非阻塞与速率界均有断言，race绿 |

## 负载与重连测量

固定20轮原始读数、逐轮发送实测速率与起止时刻见burst20-required-all；并发门区间见concurrency-final.json和各RUN.json，20轮完整包含于三项整门区间。不能把这组读数当作所有主机、正文大小、DB和View负载的吞吐承诺。

无节流夹ACK五轮测得约35677～52711事件/秒，五轮均过载。另持续无节流五轮约18559～39314/s也触发原2048界；1000/s低档五轮不断。这些是各自独立运行区间，不构造精确稳态临界值。写入socket成功不等于Hub接收/持久，已写总数可大于overflow瞬间accepted。

重连模型：先主动断线，再在离线期间构造N条带稳定ID的积压，重连后全速补发、在中间夹普通业务。若连接自行断开，保守重放整个未确认积压，最多3次；若健康则观察至drained后主动关连接收集session_end，forced_close_after_observation明确标注，不能把主动结束算溢出。该策略是假的helper模型，不宣称现网helper如此实现。

| 离线积压 | 五轮结果 | 业务 | 循环 |
| --- | --- | --- | --- |
| 1000 | 5/5首个补发完成且drained，无自行断开 | 每轮1条已观察 | 未复现 |
| 2000 | 5/5首个补发完成且drained，无自行断开 | 每轮1条已观察 | 未复现 |
| 4000 | 5/5每轮连续3次自行溢出断开，15次断开 | 各次夹带业务均观察到1条，但积压未清 | 该模型复现 |

4000轮首发约4.3万～7.2万/s，重试最高约12.3万/s；原始每次速率、发了几条、断开/主动关闭标志及session_end全保留。稳定ID重放会碰到原存储唯一ID约束并走失败隔离/gap，因此不能由本实验推断真实helper会保留哪些未确认事件，也不能把重复重放当新增canonical零丢验收。

建议第三段：先由组长/运维核实际helper的离线队列、稳定ID、重放与确认策略；优先评估helper端受限补发速率、抖动退避与公平给业务机会。若选择Hub按lane背压，需另行证明Ping/Pong/业务、控制屏障、预算、取消及重连语义。第二段不实现这些方向，不宣称4000积压循环已修复。

## 诊断字段解释

session_end及首次session_ingress_overflow使用11个固定类型桶：other/session_event/terminal_output/delivery_ack/delivery_ack_v2/outbound/status_query/session_heartbeat/capabilities/invalid/receipt。未知type进other，不生成任意key。入站count_columns为accepted、handled、abandoned、validation_rejected、bytes；validation_rejected是独立的验证结果维度：通常拒绝后计入handled，若拒绝后连接取消也可能计入abandoned；不参与守恒扣减，也不与handled/abandoned重复相加。accepted－handled－abandoned为仍归本连接负责的已分类项，另列未完成读取reading；queued＋active＋reading＝items。溢出快照与session_end时刻不同，分别保留。

来源仅当前认证root连接或unknown，不信From；出站另列outbound_types/columns(attempt,written,failed)和固定Hub来源，不计入入站积压。uint64饱和而不回绕，saturated标志；一次session_end/overflow、全Hub200条/秒、非阻塞sink及diagnostic_drop沿原设计。单条4096字节硬界，必要时detail_truncated后删细类保留汇总，不伪造完整细项。诊断不写正文、headers、URL、凭据、原始异常、消息或投递ID；整套测试日志中其它已有业务日志不属于新增session_end字段。

## 四把撤修

运行tools/hub-ingress-overflow-mutate.py；Go overlay只改变临时副本，不改工作树。所有四把同源baseline/mutant/restore均0/1/0，且mutant包含指定业务断言，无编译失败/panic。

1. 去lane隔离：同一pre-Append阻塞门下，普通业务被历史阻塞，红在“HIO separated business lane stalled behind canonical history commit”。
2. 去组提交：退回逐条Append，在固定8000/s×4096业务连接结束，红在HIO-S001。
3. ACK跳过完成前缀：真实ledger提前进入未提交history，红在“HIO ACK crossed uncommitted event barrier”。
4. 诊断写active正文：红在“HIO diagnostic leaked body/identity data”。

每次原始log、UTC、源/变异SHA、命令、退出码与必需断言见mutations-final/RESULTS.json。首次WIP刀的编译失败或baseline失败不计入四把，亦保留。

## 门与失败历史

| 门 | 源 | rc | UTC开始～结束 | 顶层PASS/SKIP/FAIL |
| --- | --- | --- | --- | --- |
| canonical（canonical-final） | dcce6c082 | 0 | 2026-11-28T07:32:07.788930+00:00 ～ 2026-11-28T07:41:54.520768+00:00 | 6/0/0 |
| m8（m8-count3-required） | dcce6c082 | 0 | 2026-11-28T07:38:03.013190+00:00 ～ 2026-11-28T08:01:57.893729+00:00 | 3252/33/0 |
| cmd（cmd-pg-required） | dcce6c082 | 0 | 2026-11-28T07:40:57.299493+00:00 ～ 2026-11-28T07:45:54.736435+00:00 | 199/8/0 |
| strict（strict-final） | dcce6c082 | 0 | 2026-11-28T07:32:53.602139+00:00 ～ 2026-11-28T07:32:54.272692+00:00 | 0/0/0 |
| store（store-final） | dcce6c082 | 0 | 2026-11-28T07:32:52.431647+00:00 ～ 2026-11-28T07:35:16.859717+00:00 | 456/5/0 |
| race（race-final） | dcce6c082 | 0 | 2026-11-28T07:32:19.183106+00:00 ～ 2026-11-28T07:34:09.342554+00:00 | 12/0/0 |
| burst20（burst20-required-all） | dcce6c082 | 0 | 2026-11-28T07:40:58.462982+00:00 ～ 2026-11-28T07:41:16.647891+00:00 | 20/0/0 |
| measure5（measure5-final） | dcce6c082 | 0 | 2026-11-28T07:32:19.115268+00:00 ～ 2026-11-28T07:32:39.170430+00:00 | 15/0/0 |

原始完整输出及RUN元数据见evidence对应目录；不是只截成功摘要。顶层PASS可能含全部子用例被Skip的Go父测试，不能推导真实CLI已执行；所有子Skip也在SKIPS.md逐项列出。OpenSpec strict为71/0，文档/任务收尾后再次strict rc0（evidence/strict-post-docs），其dirty=true仅为新增证据与OpenSpec上下文/任务文档；不把它称为干净产品门。canonical包含helper双profile及Python27/shell2。跳过名/原条件见SKIPS.md，失败探索名见evidence/FAILURE-NAMES.json。

保留首轮与探索失败：f779夹ACK无节流整包3轮失败；cmd首轮缺DW_DESKTOP_INTEGRATION_PYTHON，后按显式隔离测试解释器补配；新增重连测量首轮编译通道类型不符，次轮在连接尚未发布时读取nil，均已修复测试fixture；JSON/JSONB和部分批大小实验没有被当作通过；运行中改源码的旧门不作最终同源证据。

额外手工启用DW_SPEC_E2E_PYTHON的GroupReplyMCP在当前源与3ee均因unconfirmed_legacy_receipt失败；没有修改其断言。额外手工启用DW_ACK_V2_E2E_PYTHON真实CLI/View套件出现5项顶层失败：QueuedAdmissionAndTerminal、ReplaysPredecessorAcrossDisconnect、CancelAtomicBoundary、LegacyUpgradeKeepsPerDeliveryProvenance、LateWireTerminal。View浏览器未产生ready，原因未完成定位，不声称通过；原3ee控制也复现Replay/Cancel两项Codex终态/取消超时。最终要求的整包按原显式可选开关运行，真实CLI开关不启用，跳过名及条件逐条列出，不改测试或扩大本单至helper/浏览器。该探索不构成本次真实CLI/View端到端验收。

## 复核入口

取最终远端精确tip，python3 docs/reviews/hub-ingress-overflow-phase2-20261128/VERIFY.py核源字节、允许范围、原日志SHA、Git对象、20轮/并发区间和四刀。复核自跑，不以作者读数代替独立结论。重跑使用普通用户、隔离HOME/WP变量、清理SH_/DINGWEI_继承环境和专用临时PG；精确命令及测试解释器配置随证据提供。无发布/重启/合main操作。
