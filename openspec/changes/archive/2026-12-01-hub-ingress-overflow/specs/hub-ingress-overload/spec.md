# hub-ingress-overload Specification

## Purpose

本变更把 Hub 入站过载从仅靠整连接溢出结束改为先用隔离复现和分段测量确定问题、再按批准方案保护可靠业务并诚实呈现显示缺口，目的是降低事件突发牵连派单的风险。涉及 Hub 入站、历史事件与诊断，不影响本段未授权的现网部署和既有身份权限。

## ADDED Requirements

### Requirement: HIO-001 隔离复现与真实红判据
第一段 MUST 只读源码并在本机临时数据库/回环Hub上测试，显式HOME/WP_DB_PATH/WP_ADDR/WP_INTERNAL_ADDR且剥离SH_/DINGWEI_继承环境；假helper高速事件夹带真实业务帧，保护判据在现状 SHALL 因业务未达或连接断开而红，编译/环境失败不计有效红。

#### Scenario: HIO-S001 突发期间业务通道受保护
- **WHEN** 已证明空闲业务可达的同组真实WS发送4096个256字节文本事件并在第1000个后插入业务帧
- **THEN** 保护判据要求业务送达且连接未因事件过载结束，现状失败原日志被保留供第二段转绿

### Requirement: HIO-002 分段定位与候选边界
第一段 MUST 给出完整handler、持久Append、发布/锁的测量读数，至少比较两方案及View影响，并区分受控故障与生产事实；session_event中的AMR/终态/mention语义不得被当作纯显示静默丢弃。

#### Scenario: HIO-S002 历史开关与锁对照
- **WHEN** 相同合成事件分别启停历史、单测Append/发布并注入本地锁
- **THEN** 各段样本数/耗时/条件可复跑，结论不将独立采样拼成精确生产时耗或丢弃授权

### Requirement: HIO-003 无损候选的顺序与硬界
第二段实现A SHALL 保留唯一Reader、固定worker、有界lane和总预算；真实批量提交后按原事件顺序发布和业务收口。store.AppendBatch/SessionHistoryAppend/Result MUST 仅接受最多256条/256KiB整组，经同一有界writer一次入队并在提交后返回游标；大行与子scope保留原有序通路。跨lane只能重排已证明无因果依赖的工作，ACK确认仍须提交后，取消和换代不得泄漏预算或旧身份副作用。

#### Scenario: HIO-S003 慢历史与可靠ACK
- **WHEN** 未来实现对历史批提交施加阻塞/失败并在事件间穿插ACK与发信
- **THEN** 业务有独立处理机会，ACK不提前确认，事件按序提交或明确gap，预算归还且无法接管的可靠责任明确过载

### Requirement: HIO-004 有损显示候选必须先保全语义
第二段 MUST 不实施方案B，不对canonical事件合并或丢最旧；超预算仍明确过载，不靠调大2048规避。任何未来有损显示 SHALL 另行核准规格和View兼容，并保全业务语义及可见gap，不从本段授权推定。

#### Scenario: HIO-S004 显示缺口可见且业务完整
- **WHEN** 本段方案A遇到显示突发并夹有AMR文本/终态
- **THEN** 容量内可靠事件不缺不重，存储失败仍明确原history gap，超硬界明确过载而不静默丢弃

### Requirement: HIO-005 方案、实现和发布授权分段
第一段 MUST 仅交测试/测量/方案/提案任务，保留T-05/T-06未完成；组长核过方案另派第二段前不得写修复实现。canonical rc0与strict SHALL 如实报告源码版本和已知红的性质，独立复核不由作者替代。

#### Scenario: HIO-S005 第一段交件
- **WHEN** 第一段候选推到指定分支
- **THEN** 相对3ee只新增测试/工具/文档证据，交tip/远端原行，运行时文件不变，另外两条复核分支不被追加

### Requirement: HIO-006 无正文有界诊断
S-HUB-OVERFLOW-DIAG SHALL 在session_end按固定类型与认证来源记录有界计数、queued/active/reading口径和首次overflow快照；来源不信任envelope.From，不混入出站派单。记录不得含正文/凭据/原始异常，非阻塞且保留一次性/4096字节/全局速率/drop界。

#### Scenario: HIO-S006 伪造来源与满sink
- **WHEN** 未来诊断收到伪造From、多来源/未知类型、计数饱和、sink阻塞或重连风暴
- **THEN** 只按认证来源或unknown/other归桶，active/queued/reading守恒，细项有界且脱敏，Reader不等待日志，drop可观测

### Requirement: HIO-007 批突发、持续过载和真实账本
依据组长2026-11-28T07:19:24Z补充口径，实现 MUST 在并发整门负载下以8000事件/秒发4096条、夹业务与真实ACK，20轮全绿：连接保持、业务全达、canonical唯一有序且零丢；3ee同档须红。无节流5轮与重连补发1000/2000/4000条 SHALL 只作测量，不强制绿，不做Reader背压/丢事件/抬2048。ACK SHALL 按真实ledger代际及事务提交后确认，重发同逻辑出站身份不得生成第二投递。持续超消费能力时允许原硬界过载，但必须给出所测负载、速率区间及session_end计数，不承诺无限吞吐。

#### Scenario: HIO-S007 4096突发与ACK
- **WHEN** 假helper按8000事件/秒发送4096条事件，在中间夹普通业务和真实ACK，在并发整门负载下连续20轮
- **THEN** 20轮各自全部业务和ACK完成、连接保持，历史逐页核4096个唯一ID和顺序，ACK未越过前置提交和回调；同档3ee红，逐轮读数落文件

#### Scenario: HIO-S008 持续过载
- **WHEN** 同一测试环境分别施加低于和高于可持续消费能力的负载
- **THEN** 低档保持，高档在原2048项或原字节界明确过载，无节流5轮记录速率/断开/session_end；重连离线积压1000/2000/4000各档全速补发夹业务，记录是否形成循环并只建议后续段，原日志可核

### Requirement: HIO-008 组提交保全回调、gap及代际
实现 MUST 对组提交后的AMR、mention、unknown按原顺序处理且分别不缺不重；共享解析对象只读，不扩大身份权限。真实存储失败 SHALL 保留既有history gap且不伪造cursor、不关闭可靠业务。撤权/换代取消旧事件事务和回调责任，保持既有WS关闭码；所有阶段有固定worker、有界通道、取消与join。

#### Scenario: HIO-S009 回调与失败
- **WHEN** 分别注入完整/重复终态、历史批失败、旧连接取消或换代
- **THEN** AMR和mention各只产生一份完整结果，unknown只收口一次且不改成账本成功；失败显gap，旧代不产生新副作用

### Requirement: HIO-009 同源门与撤修证据
交件 MUST 保留不少于四把有效撤修，分别去lane隔离、去组提交、越过ACK屏障、诊断泄露正文；baseline/restore过而mutant红在对应业务断言，编译失败不计有效。跑门前df，完整canonical、m8整包-count=3 -v、cmd/workpulse整包PGstrict且短TMPDIR、OpenSpec strict SHALL 留完整输出、UTC、源坐标、失败/跳过名。

#### Scenario: HIO-S010 作者交审
- **WHEN** 实现固定到待交commit
- **THEN** 上述门与撤修逐项有真实读数和原始日志，保留首轮失败、不改门规则、不拿独立复核或部署当已完成
