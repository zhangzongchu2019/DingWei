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
候选A SHALL 保留唯一Reader、固定worker、有界lane和总预算；真实批量提交后按原事件顺序发布和业务收口。跨lane只能重排已证明无因果依赖的工作，ACK确认仍须提交后，取消和换代不得泄漏预算或旧身份副作用。

#### Scenario: HIO-S003 慢历史与可靠ACK
- **WHEN** 未来实现对历史批提交施加阻塞/失败并在事件间穿插ACK与发信
- **THEN** 业务有独立处理机会，ACK不提前确认，事件按序提交或明确gap，预算归还且无法接管的可靠责任明确过载

### Requirement: HIO-004 有损显示候选必须先保全语义
候选B MUST 在关键事件可靠保全后才合并/丢弃显示副本；未知语义不得默认可丢，显示过载不应关闭可靠lane。持久前缺失 SHALL 有真实有界gap，现有cursor可补回与永久丢失必须区分；采用前须核准规格与View兼容。

#### Scenario: HIO-S004 显示缺口可见且业务完整
- **WHEN** 未来批准B且显示lane满并夹有AMR文本/终态
- **THEN** 可靠语义无缺失/重复，View补回已持久部分并明确不能补回的计数/区间或未知，不显示为完整历史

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
