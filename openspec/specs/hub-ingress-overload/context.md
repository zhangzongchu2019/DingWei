# hub-ingress-overload 上下文

本主规格由r691b结项方案甲归档建立；发布SOURCE acc84f98cf1f871acfc36e48196573d6d8ef9a0f。归档是文档结项，不新增发布或产品授权。

session_ingress.go、session_event_batch.go、session_diag.go 与 store/session_history.go 实现双lane和有界组提交，连接总预算仍2048。ACK依赖前序提交和回调；容量内canonical不丢。INGRESS-P3仍开放：合成4000条重连积压存在循环，现网helper不等同稳定ID全量重放模型，第三段不在本次归档实现范围。

任务逐项证据见 docs/reviews/r691b-openspec-closeout-20261201/TABLE.md；未完成项及独立缺陷见同目录HANDOFF.md。

## 原变更上下文（历史记录）

## 第二段固定源与证据入口

固定产品及测试源dcce6c08283b686e62e5e41e828e8f93f95dd57a；交件的后续提交只追加文档/证据。新测量在internal/m8/session_ingress_replay_test.go；可复跑撤修在tools/hub-ingress-overflow-mutate.py。报告/原日志/SHA/Git对象核验见docs/reviews/hub-ingress-overflow-phase2-20261128/REPORT.md及VERIFY.py。20轮按8000/s全绿；无节流和重连为测量，4000稳定ID积压在假helper模型下五轮均连续三次过载，本段不修第三段方向。两个旧候选分支保持冻结。

## 2026-11-28T07:19:24Z 组长补充口径（当前覆盖）

经DingWei原信dw-dlv_2417cebaa1750ba03fb372fd5cf7dac3核实：8000事件/秒×4096，夹业务和至少一个真实ACK，在并发整门负载下20/20全绿，同档3ee基线须红，逐轮落文件；无节流5轮只测量，不要求绿；新增重连离线积压N=1000/2000/4000全速补发夹业务，记录是否反复溢出断线。模拟选择同稳定事件ID、断线未确认则重放整个离线积压，最多3次；这是假helper测试模型，不宣称现网helper确如此实现。若出现循环，只提第三段方向供组长核定。本段仍不做Reader背压、不丢canonical、不调2048、不改helper/协议/VERSION，不部署。下方待确认速率文字为更早历史，已由本条解决。

# 第二段实施覆盖（2026-11-28，组长明确派单）

第一段eeaffb4140c82c441e87f82bbe5d47888d9da65c已核收；同分支追加方案A＋诊断，期限2026-12-01T12:00Z。不做B、不调大2048、不改helper/协议/VERSION；独立复核另派，无部署授权。下方第一段边界仅作历史。

实现位置：session_ingress.go唯一Reader、双lane和跨lane前缀计数；session_event_batch.go独立事件鉴权分派/有界存储与回调流水线；session_frame_counts.go和session_diag.go闭集计数；terminal/amr/view_mention_reply复用一次已解析事件而保持原回调顺序；agent_ws在撤权时先取消事件责任再沿原关闭码结束WS。store/session_history.go新增受限AppendBatch，只给现有writer一个有界整组，仍由同一事务路径生成cursor、保留provenance/容量/gap及坏行隔离。

每连接仍2048项/32MiB、全Hub65536项/256MiB原始字节，包括Reader、业务active、事件验证、待提交/回调；这些不是RSS上限。解析后信封与正文副本同样有界，但会增加相对原始字节的内存系数。原三类通道均有静态容量且共享同一预算，不把各通道容量相加当新增配额。事件存储/回调之间只有一个待处理批次；固定worker数量，无每事件goroutine。

批上限实测选256条/256KiB/2ms：32条原型仍不足以通过夹ACK的4096突发；不改变2048入站界。普通单条Append的原writer32条窗口保持，整组API独立受限256条，存储队列仍32槽；一个槽可装受限整组，已入队不等于持久确认。大单事件和子Agent保留单条有序路径，跨lane未知控制保守设屏障。已认证的事件dispatcher与普通业务handler独立；Reader解析结果复用，不反复解码大正文。事件Meta只允许已知显示/子scope字段走快lane，带其它控制元数据的帧仍走原完整业务路径。

ACK/控制记录接收边界的前置事件计数；事件记录前置业务屏障ordinal。ACK等前置事件提交与回调都完成，后续事件等该业务屏障完成，两个lane内部各FIFO，普通纯发信可独立。取消有独立事件ctx，不提前关闭WS影响4401/replaced原关闭码；事务跟随参与者取消、冻结owner/agent/凭据，换代后不发布旧回调。

诊断固定11类型桶，列accepted/handled/abandoned/validation_rejected/bytes，rejected是独立验证结果维度，可与handled或取消后的abandoned重叠，不参与守恒扣减。queued+active+reading=items；accepted-handled-abandoned=已接完整帧未结责任，reading尚未完整接收单列。来源按当前认证连接只需top1，未建任意来源全局map；出站发起实体记Hub，与helper入站分开，不从转发的From猜业务发起方。饱和置标记，超过4096字节优先舍细项且detail_truncated=true、保留总数及原字段；原200条/秒与非阻塞sink/drop保留。

测试：session_ingress_lanes/callbacks/load_test.go、store/session_history_batch_test.go；第一段带标签回归保留供红绿比较，历史基线观察测试只适用于第一段固定SHA。所有门用普通uid、允许列表环境、显式HOME/WP与短TMPDIR；PG仅新建临时专用实例，缓存工具从当前未改pgtest源码重编译，禁止共享旧运行目录清理。阶段二原日志/tmp/hio-phase2；最终坐标和读数后续写回，不拿WIP作为独立PASS。

# S-HUB-INGRESS-OVERFLOW-20261128 第一段上下文

基线 main `3ee430cfc95f11b1543e060eb227d0e4793241aa`；交分支 `coder56solzzc/hub-ingress-overflow-20261128`。本段只新增带标签的本地测试、工具、方案与证据，不修改运行时代码，不部署。自动收信/K2 两分支冻结，K3 不开工。

已按顺序读取 hub-session-keepalive、console-session-history 的 context/spec、进行中的 hub-graceful-shutdown；时间线据主规格的 r60 入站修订及 r67 main 结项，不虚构独立平台时间线接口。诊断授权来自 rulings ㊿-补206，精确来源见 proposal。该裁定只授权诊断；改变投递/事件处理的实现须组长核方案后另发第二段。

现状：`internal/m8/session_ingress.go` 唯一 Reader 将所有应用帧放进同一通道，worker 在 hub.go 解码并依次处理。2048 项包含 active/正在读取责任；32MiB/全局65536项、256MiB界同时有效。overflow 时 CloseNow 整条 WS。`terminal.go` 的 session_event 同步串行等待 SessionHistory.Append、publishSessionEvent，再交 AMR、unknown 收口及 mentionMirror。`internal/store/session_history.go` 的历史 writer 最多32条、收集窗口2ms；单连接 worker 每次只提交一个请求并等待，不能独自凑出32条。发布订阅通道满时非阻塞，发布前取 Hub.mu 并维护受限 ring。

**重要语义**：session_event 不全是显示垃圾。AMR 根据回合文本/结束事件解析发信，mentionMirror 和 admission_unknown 也依赖它。现行 HKF-002/RIF-001 禁止静默丢 canonical 事件，故本提案不把整类事件擅自改成可丢。

新位置：`internal/m8/ingress_overflow_probe_test.go` 使用 `ingress_overflow_probe` 标签；`tools/hub-ingress-overflow/run-probes.py` 以 env 允许列表运行真实回环 HTTP/WS、临时 SQLite、MemStore 合成身份。显式 HOME/WP_DB_PATH/WP_ADDR/WP_INTERNAL_ADDR，不继承 SH_/DINGWEI_/DW_/生产凭据。Hub 是测试进程内真实 Hub，不是现网进程；newTestHub 另外创建测试专用 m8.db，显式 WP_DB_PATH 是防误接护栏而非该 fixture 实际路径。端口由 httptest 分配回环临时端口；不启动完整 workpulse 进程、不接真实 helper/模型/PG。

依赖沿仓库 go.mod（Go1.22.2）、锁定 Python 环境、OpenSpec1.16.0/Node22。既有 canonical 门照跑；已知必红的未来保护测试显式独立运行，不把其 rc1 说成产品门通过。

