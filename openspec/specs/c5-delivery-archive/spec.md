# c5-delivery-archive Specification

## Purpose
本变更把升级前长期未确认的投递从持续跟踪改为按席位、可信截止时刻和资格门显式归档，目的是保留原记录并停止无效重试与未知计数。涉及应用SQLite、运维CLI及View投影，不影响新投递、普通投递协议或消息正文。

## Requirements

### Requirement: C5A-001 范围与终态标记
系统 SHALL 仅对「创建时刻严格早于该席升级截止时刻（该席 helper 升级 0.2.3.41 后首次连接时刻，读法与资格门见 C5A-002）∧ state∈｛admission_unknown，injected，delivered｝ ∧ archived_at IS NULL」的 session_delivery 行置终态 dead、last_error='archived_pre_upgrade'，并写 archived_at／archived_from（原 state）／archive_cutoff／archive_batch／archive_operator；MUST NOT 触碰截止时刻及之后创建的行、其他状态行或已归档行，MUST NOT 删除任何行。

#### Scenario: C5A-S001 范围内归档
- **WHEN** 某席截止时刻前创建的 admission_unknown／injected／delivered 行被运维 apply
- **THEN** 这些行 state=dead、archived_from 保留原 state、五个标记列齐全，行仍在表内

#### Scenario: C5A-S002 边界与范围外
- **WHEN** 行 created_at 等于或晚于截止时刻，或 state 为 queued／sent／processed／dead／cancelled／legacy_received／capability_pending
- **THEN** 该行不被归档，任何列不变

#### Scenario: C5A-S002b 纳秒级边界精确比较
- **WHEN** created_at 与 cutoff 为 RFC3339Nano 可变小数位文本（整秒对小数秒、省尾零、相差 1ns、严格相等）
- **THEN** 候选清单与 apply 均按真实时间先后判定（等于或晚于 cutoff 不归档、早于 cutoff 归档），不归档行整行不变；MUST NOT 以 TEXT 字典序、毫秒或浮点舍入代替纳秒级比较

### Requirement: C5A-002 运维幂等执行（CLI 为主）
系统 SHALL 以 workpulse delivery-archive CLI 为运维执行面（--operator 必填、按席 --seat／--cutoff／--source，缺省 dry-run、--apply 执行），直接开应用库、与运行中 Hub 经 WAL＋busy_timeout 共存。dry-run MUST 先出该席清单与计数（含 endpoint version、cutoff、来源）；apply MUST 带 --expected-total，不符即中止零变更，≤500 行分批短事务，重复 apply 归档 0 行，每次写审计（operator、batch、cutoff／来源／endpoint version／计数）。cutoff SHALL 为该席升级 0.2.3.41 后首次连接时刻；输入校验、资格门（未升级席不执行）与来源复核见 C5A-S011／S012，违规该席 fail-closed 拒绝。Console 面板留后续片。

#### Scenario: C5A-S003 operator 缺失拒绝
- **WHEN** delivery-archive 的 --operator 缺失或为空
- **THEN** usage 错误拒绝，零行变更

#### Scenario: C5A-S004 幂等与护栏
- **WHEN** 同一 cutoffs 重复 apply，或 apply 时 expected_total 与实算不符
- **THEN** 前者归档 0 行并报告零，后者整批中止零变更

#### Scenario: C5A-S011 未升级席位拒绝
- **WHEN** dry-run 或 apply 的 --seat 席位 session_endpoint.version 为空或不等于 0.2.3.41
- **THEN** 该席拒绝并列违规项，零行变更

#### Scenario: C5A-S012 时刻来源复核与留痕
- **WHEN** helper_update_audit 源传入的 --cutoff 与重读的 confirmed 审计 ts 或 catalog 版本不符，或 --source 缺失／非法
- **THEN** 该席拒绝零变更；合规 apply 的批次审计含该席 cutoff、来源、endpoint version

### Requirement: C5A-003 不计状态栏不通知不重投
归档件 SHALL 不计入状态栏 unknown：Hub 转发 helper 自报 inbox_lag 时按「该席归档 ID∩上报 deliveries map 中 unknown 件」扣减 dispatch_unknown_count 并从 map 过滤归档 ID；逐件状态查询对归档件返回 archived 阶段。归档 MUST NOT 触发失败通知（含追溯扫描与 r63 N-6 投递作废通知；archived_pre_upgrade 属不通知类，DeliveryFailureReasonAllowed 不含、N-6 终态分类表显式不通知），MUST NOT 被 claim、重投或续租。

#### Scenario: C5A-S005 状态栏扣减
- **WHEN** helper 自报 unknown 含已归档 ID
- **THEN** 转发计数减去交集、map 不含归档 ID，状态栏与明细不再列该件

#### Scenario: C5A-S006 零通知零重投
- **WHEN** 归档后运行 ExpireSessionDeliveries、SweepSessionDeliveryFailures、追溯通知扫描与 ClaimSessionDelivery
- **THEN** 归档行零变更、零通知入队、零 claim

#### Scenario: C5A-S017 不通知类钉值
- **WHEN** 查询 DeliveryFailureReasonAllowed('archived_pre_upgrade') 并经 N-6 通知路径检查归档件
- **THEN** 返回 false、零通知入队；若该 reason 被误加入 allowlist 或 N-6 分类表通知支路则钉值格红

### Requirement: C5A-004 行保留可查与投影标签
系统 SHALL 永久保留归档行并可按 archived_at 过滤查询（含原 state、截止时刻、批次、操作者）；新投影对归档件显示终态标签「历史·未送达（已归档）」，不带重试入口。

#### Scenario: C5A-S007 可查
- **WHEN** 运维经 batches／查询面或 SQL 按归档过滤
- **THEN** 返回归档行及 archived_from 原 state 与批次元数据

### Requirement: C5A-005 刷新与回放稳定
系统 SHALL 保证任何回放路径（eventRing 晚订阅、断线 from-seq 重放）中归档件的投递事件被改写为终态 archived 投影（清除 model_admission_unknown／unconfirmed_retryable reason）；渲染器 MUST 在收到 archived 终态时把该件移出 unknown 跟踪，刷新或重连后归档件不再进状态栏 unknown 列表与待提交区。

#### Scenario: C5A-S008 刷新重连
- **WHEN** 归档后刷新页面或断线重连回放旧 unknown 事件
- **THEN** 归档件显示「历史·未送达（已归档）」，不在 unknown 列表、无重试按钮

### Requirement: C5A-006 旧二进制回退
旧二进制 SHALL 能在迁移后 schema 上正常运行：显式列扫描忽略新列不崩；dead 在其全部终态排除表内⇒归档件不被 claim、重投、续租、清扫覆盖或通知；last_error='archived_pre_upgrade' 不在追溯通知 allowlist。回退时状态栏恢复 helper 未扣减自报（显示降级，不违约束）须如实披露。

#### Scenario: C5A-S009 旧查询零变更
- **WHEN** 以基线旧 SQL（claim／expire／sweep／ACK／release／cancel）作用于归档行
- **THEN** 零行变更、零通知、无错误

### Requirement: C5A-007 迁移与账本
本变更 SHALL 仅新增**应用库** SQLite 迁移 0082_c5_delivery_archive.sql（internal/store/migrations/，五个可空列＋归档部分索引），同步应用库 schema_migrations 账本断言；history 库 session_history_migrations 系列（另有 0078_history_provenance，不同库不同账本）不动；迁移本身 MUST NOT 回填或修改任何数据行（归档只由运维 CLI 执行）。

#### Scenario: C5A-S010 迁移幂等
- **WHEN** 重复执行迁移并运行账本测试
- **THEN** 不重复加列建索引，账本含 0082 且全绿，数据行零变更

### Requirement: C5A-008 缺省预览逻辑物理零写
delivery-archive MUST 在缺省 dry-run 使用独立进程的严格只读连接，不调用 Migrate 或写操作；数据库、WAL、SHM 的内容、mtime 和目录项 MUST 不变。显式 apply 保留既有行为。

#### Scenario: C5A-S018 活跃 WAL 预览
- **WHEN** 活跃库存在已提交 WAL 数据且操作员以任一合法截止来源执行缺省预览
- **THEN** 返回正确候选计数，行状态、审计与所有数据库文件及目录元数据不变，即使迁移账本缺行也不修复

#### Scenario: C5A-S019 缺库或不兼容结构
- **WHEN** 数据库不存在、结构过旧或 WAL 元数据不可只读访问
- **THEN** 命令拒绝且不创建数据库、WAL、SHM，不执行迁移或降级为可写连接
