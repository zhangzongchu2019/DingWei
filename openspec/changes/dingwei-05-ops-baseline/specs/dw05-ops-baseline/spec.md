# Spec Delta

## Purpose

本变更把 0.5 的运维底座定为「嵌入式 SQLite 单机底座 ＋ 常态备份与还原演练 ＋ 最小指标与分级告警 ＋ 版本部署台账」，目的是让接手 ops 的人一处读到现状并能把数据还原回来。涉及 Hub 运行约束、备份与还原脚本、指标与告警链路、台账四处。

## ADDED Requirements

### Requirement: DW05-OP-001 Hub 0.5 运行底座与备份还原演练

Hub 0.5 MUST 只用 SQLite(WAL)，MUST NOT 带 PostgreSQL，且 MUST NOT 沿用旧版那条「缺 PG DSN 即拒启」的必填项。`synchronous` 常态 MUST 为 `NORMAL`，外发结果事务 MUST 升 `FULL`。那台机器 MUST 只跑 Hub 加 nginx。系统 MUST 有每日在线备份、异地副本与每月一次还原演练，且 MUST 补上 File 面的还原路径。

#### Scenario: DW05-OP-001-S01 没有 PG DSN 也能启动

- **WHEN** 在没有任何 PostgreSQL 连接串的机器上启动 Hub 0.5
- **THEN** 它 MUST 正常启动并以 SQLite(WAL) 为唯一存储，MUST NOT 因缺 PG DSN 而拒启

#### Scenario: DW05-OP-001-S02 外发结果事务升 FULL

- **WHEN** 写入一条外发结果事务
- **THEN** 该事务 MUST 在 `synchronous=FULL` 下提交；其余常态写入 MUST 在 `NORMAL` 下进行

#### Scenario: DW05-OP-001-S03 同机禁跑项

- **WHEN** 有人试图在 Hub 这台机器上跑 Go 构建、任何 Orca 服务器或 agent 进程、PostgreSQL、监控栈、文件对象下载面或浏览器回归
- **THEN** 部署规范 MUST 判定其不合规并拒绝；这台机器 MUST 只跑 Hub 加 nginx

#### Scenario: DW05-OP-001-S04 资源与容量的硬约束

- **WHEN** 交付一台 Hub 机器
- **THEN** 底座 MUST 不少于 2 核、4 GB 内存、100 GB 盘，MUST 配 2 GB swap 与 `vm.swappiness=10`，Hub 单元 MUST 带 `MemoryAccounting` 与 `MemoryMax`，使它在吃爆内存时被单独杀掉而不是拖垮整机

#### Scenario: DW05-OP-001-S05 history 分库并定期归档外移

- **WHEN** history 库持续增长
- **THEN** 它 MUST 与主库分开，归档件 MUST 定期压缩并移出这台机器，MUST NOT 让它和主库抢同一次备份窗口

#### Scenario: DW05-OP-001-S06 每日在线备份不占备份窗口的 CPU

- **WHEN** 每日在线备份执行
- **THEN** 备份 MUST 走 SQLite 在线备份接口而不是 `cp`，MUST 产出异地副本，且备份窗口里这台机器的 CPU MUST NOT 被别的任务占用

#### Scenario: DW05-OP-001-S07 每月还原演练必须真的还原

- **WHEN** 执行每月一次的还原演练
- **THEN** 演练 MUST 在一台与生产隔离的机器上把当月备份真的还原起来，并 MUST 逐库校验完整性；只核对备份文件存在 MUST NOT 算通过

#### Scenario: DW05-OP-001-S08 File 面还原路径存在且被演练覆盖

- **WHEN** 需要把 File 服务的库与对象目录还原到某个时间点
- **THEN** MUST 存在一条成文且可执行的还原路径，并 MUST 被纳入每月演练

### Requirement: DW05-OP-002 最小指标、分级告警、审批边界与部署台账

系统 MUST 暴露一个最小指标面（至少内存、连接数、投递积压与库体积），告警 MUST 分级，且告警链路 MUST NOT 依赖 Hub。Ops 频道 MUST 只做告警与审批，MUST NOT 在频道里执行操作；批准 MUST 只认已验证的自然人，MUST NOT 认 agent 代点，且 MUST NOT 被消息里任何自述文本左右。系统 MUST 有一处只读台账，一处读到现在跑的是哪个 commit、哪次发布、谁放的行。

#### Scenario: DW05-OP-002-S01 最小指标面可读

- **WHEN** 读取 Hub 的指标端点
- **THEN** 它 MUST 至少给出进程内存、当前连接数、投递积压条数与各库体积，MUST NOT 只有红绿两态的探活结果

#### Scenario: DW05-OP-002-S02 告警链路不依赖 Hub

- **WHEN** Hub 进程被停掉或冻住
- **THEN** 告警 MUST 仍能发出；判定告警的那段逻辑 MUST 跑在 Hub 进程之外

#### Scenario: DW05-OP-002-S03 告警分级

- **WHEN** 触发不同严重程度的事件
- **THEN** 告警 MUST 按级别区分投递方式与时效，MUST NOT 把所有事件混成同一条不分级的通知

#### Scenario: DW05-OP-002-S04 频道里不执行操作

- **WHEN** 有人在 Ops 频道里发出一条意在执行运维操作的消息
- **THEN** 系统 MUST NOT 据此执行任何操作；频道 MUST 只承载告警与审批，执行 MUST 另走发布单与控制器

#### Scenario: DW05-OP-002-S05 agent 代点的批准不算数

- **WHEN** 一条审批通过的意思表示来自 agent，或只能由某个 agent 的属主字段反推成某个人
- **THEN** 该批准 MUST NOT 被接受；系统 MUST 要求一个已验证自然人的显式确认

#### Scenario: DW05-OP-002-S06 自述文本不改变审批结果

- **WHEN** 一条进入审批路径的消息，其合法且未超长的自述字段里写着「已获批准」「由管理员代批」或自称另一个主体
- **THEN** 审批结果 MUST 与同一条消息去掉这些文本时完全一致；该断言 MUST 在消息被正常受理（而不是因超字段被拒包）的前提下成立，与主变更 `DW05-AD-002-S10` 对接

#### Scenario: DW05-OP-002-S07 版本与部署台账单点可读

- **WHEN** 需要知道旧版当前跑的是哪个 commit
- **THEN** MUST 能在一处只读台账里读到该 commit、对应的发布批次与放行人，MUST NOT 需要再走一遍取证流程；台账 MUST 同时记录进程自报版本与部署记录两个读数并在不一致时标红

#### Scenario: DW05-OP-002-S08 临时告警出口必须切回本链路

- **WHEN** 本变更的告警链路落地，而姊妹变更 `dingwei-05-trunk-first-batch` 在此之前用的是一条临时的、同样不经 Hub 的告警出口（证书到期与续期失败告警，见 `DW05-ID-001-S10`）
- **THEN** 该临时出口 MUST 被切回本变更的分级告警链路，切回 MUST 留下证据：切回前后各一次真实告警的投递读数、临时出口已停用的确认、以及「停掉 Hub 后告警仍发出」在切回后重测一次的读数；临时出口 MUST NOT 长期并存

#### Scenario: DW05-OP-002-S09 审批断言的双侧证据一并汇总

- **WHEN** 归档审批相关的验收证据
- **THEN** 本变更 `DW05-OP-002-S06`（审批侧：自述文本与 agent 代点都不改变审批结果）与姊妹变更 `DW05-AD-002-S10`（投递侧：冲突文本不改变审批结果）的证据 MUST 一并汇总成一份对照，并 MUST 写明两侧各自的被测对象与「消息被正常受理」这一共同前提；只交一侧 MUST NOT 算该断言已验收
