# 设计

## 范围与基线

实现基线为 `coder56solzzc/r64a-composer-float-20261124@e29d27cb5ec073d090a6fc210d4c6c04d4aff4eb`。需求逐条遵守冻结设计 `S-UNKNOWN-ITEMS.md` 的 UI-001～UI-008。UI-007 的 CLI 已在 r64a 上线，本变更只核查零写门和既有测试，不重做。入站只增加证据分类文案与 admitted 长尾只读诊断，不实现自动补投或大历史对账，不触碰 helper。

## 读模型与接口边界

- 权威记录是应用库 `session_delivery`；已存在 `OpenSQLiteReadOnly`，读取不得触发 migrate、DDL/DML 或状态更新。
- 现有 `model.SessionDelivery` 提供 delivery ID、source message、state、ACK protocol/mode/generation、injected_at、turn_id、turn_outcome、source identity；归档标记由既有 archive schema/read model 提供。新读模型只暴露 ID、状态、稳定身份、创建／更新时间、admitted 时刻、turn、归档／重投关联和缺失证据枚举，不读取或返回 envelope 正文。
- 全量列表按服务端认证主体解析的 `(owner, stable Agent ID, key_id, session_name)` 过滤。分页通过同一只读事务物化 ID 与元数据快照；cursor 绑定主体和 Agent 身份，快照内存 TTL 5 分钟并设行数／预算上限，越界显式拒绝并保留准确总数，不静默截断。
- admitted 对账入口只返回原 delivery／turn、admitted age、last progress 和缺证据字段；历史记录与当前运行快照分别标记及采样时刻。它没有重试/写入动作，不将长尾时长当作重投授权。
- 若实现发现当前授权模型无法证明 owner 的稳定 Agent 代际、快照事务不能一致读取或 archive/retry 操作无法原子提交，写入口 fail-closed，提交阻断证据，不降级为宽权限或先发网络请求。

## 证据分类文案

只根据明确事件／reason 分类：`delivery_waiting_agent_idle` 显示“排队等待目标空闲”；`model_admission_unknown`、`unconfirmed_retryable` 等不确定接收证据显示“可能已送达，但尚未确认目标是否接收”；`cli_injected`／`turn_terminal_unknown` 显示“已进入会话，尚缺回合结束记录”。没有足够状态证据时用通用“投递阶段未知，请核对状态证据”，不得称“Agent 忙”。这些措辞不改变重试资格或投递状态。

## 持久化与并发

按冻结设计统一归档与重投的现有 C5/R52 事务核心；归档是原行终态化与投影，不删除原件；重投保留原 ID 并建立唯一 original→retry 关系，操作幂等记录与审计同事务。确认票绑定 actor、Agent 代际、动作、固定 ID 集合、版本及请求摘要。所有读写重新检查授权与现态；不可证明则拒绝。组长分配 SQLite 迁移号 0084；本地基线缺 0083，跳号被迁移门拒绝时记录原始读数，仍按 0084 交件，集成时先并飞书 A。PG 0120 仅在确有需要时占用。迁移只追加；回退会移除操作、审计、重投关联元数据及 target_agent_id 列，但不得删除或重放已入队的普通 delivery 行。

## REWORK-1 复核闭环

- newplat 的未知条目读写路由在完成 full_name 所属校验后，从同一 N3 cookie 重新解析已认证用户会话，并同步身份垫片；投影的 `ConsoleSession` 与主体只写入 request context，不采信请求参数。该投影也是提交事务重新授权所需的 durable session 记录。
- 派生件通过持久 `unknown_delivery_retry_link.retry_delivery_id` 或 envelope `meta.r52_retry_of` 识别；HTTP 预演/提交与 SQLite 事务均 fail closed，阻止 A→B→C。
- `archive_cutoff` 记录操作所用未知快照的 `sampled_at`，而 `archived_at` 和 `updated_at` 记录实际提交时间。多行批次共享同一快照 cutoff。
- 归档资格允许 seat 范围内缺 target 的行；重投资格要求 `target_agent_id` 精确等于当前授权 Agent。列表的 `can_retry` 与预演采用同一 target 规则。

## 验证映射

8 个 UI 需求、入站 ①② 各有行为用例；撤修刀至少 10 把，覆盖 owner、Origin/确认、全量谓词、快照分页、唯一关联、事务先后、归档计数、跨 owner、Agent 忙文案、helper/processed 不变更。浏览器门 Chromium 全量并覆盖 393px；本地 WebKit 按具名 SKIP，复核补跑。OpenSpec strict、Go／helper／浏览器完整门按派单执行。
