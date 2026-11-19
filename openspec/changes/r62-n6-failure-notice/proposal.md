# Proposal

## Why

投递进入终态后，发送者目前只能从不同路径的阶段事件或部分特定通知中发现消息没有送达；部分终态没有稳定通知，离线期间发出的临时提示也可能丢失。业主已批准信件确实作废时给发信方固定文字通知，并表示“弹个提示即可”。本变更把可通知的确定终态、持久去重、离线补收和 View 提示层统一为一项设计，避免误报尚可能提交的投递，也避免把原消息正文带入通知。

## What Changes

- 为 Hub delivery 与外部席位 delivery 建立终态通知分类表，明确可通知、已有通知、不通知和仅记录的原因。
- 对确实作废的入站投递，建议以原 delivery ID 建立持久幂等通知；Hub/PG 各自在本地事务写 outbox，跨库方向使用对端幂等 durable receipt，补齐 Console/View 离线恢复所需的持久投影。
- 设计一个可单独关闭、不会阻断会话的 View 提示层；提示与时间线共用通知 ID，不产生第二条逻辑通知。
- 保持 `admission_unknown` 等提交结果不明状态不自动通知为“已作废”；新 helper 通过独立安全 notice 能力接收，旧 helper 不被注入普通 CLI 输入；为外部 MCP Agent 设计独立 PG 系统通知读取面与按稳定身份补收。
- 本 change 只冻结设计与验收，不改 Hub、helper、View、SQLite/PostgreSQL schema 或发布配置。

## Capabilities

### New Capabilities

- `r62-n6-failure-notice`：投递作废通知的资格、持久送达、View 呈现、兼容与防回环。

### Modified Capabilities

无。本 change 通过 delta 规格定义新通知合同；不改 N-1b queue-full 的已接受协议边界，也不重写 N-2 的原投递阶段更新或 N-3 的来源证明规则。

## Impact

后续实现预计涉及 `internal/store` 的终态事务与通知 outbox、`internal/m8` 的 ACK/终态调用及历史事件投影、`internal/extseat` 的 PostgreSQL 终态与回执队列，以及 View 的会话历史和非阻塞提示层。Hub delivery 与 extseat 数据位于不同存储事务域，不能伪称一个跨库原子事务；二者各自在本地事务中写终态和通知 outbox，再以稳定通知 ID 幂等投递。通知只含固定模板字段、原 delivery ID 和安全收件显示名，不复制原文、凭据或任意错误文本。

## 来源

业主裁定：[`review/opus50tc2k/rulings` ㊿-补132，第⑦条](https://git.code.tencent.com/wego-ai/dingwei/blob/148f1be7146c0cac59d5a04de478230b7fe0daee/docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md#L1077-L1088)，业主原话“信件被作废时，要不要给发信方发一条固定文字的失败通知。——可以，弹个提示即可”。组长于 2026-11-18T21:50:53Z 的 S-R62-N6-DESIGN 派单说明 View 弹框在用户确认前与固定通知一并设计，弹框可单独关闭。实现基线为 R62 集成第二段 `444643076f5933c4657535f8b5f0e2511c16b4e4`；复用依据为 N-1b 冻结件 `ed7259fa`。本次 A 切片仅写 Hub SQLite 隔离 notice outbox，后续切片接入 View、专用 consumer 与 extseat bridge。

## 已定边界与假设

- N-6 已获授权；只能通知持久化终态已确认作废的投递。`admission_unknown`、已投递但仍待确认、传输结果不明均不得推断为“未送达”或自动转 dead。
- queue_full 已由 N-1b 定义为协商后的确定未提交拒收；沿用其 durable notice、能力门、legacy 不发 queue-full 新语义的边界，不重复通知。
- 暂按组长要求同时设计发信方 durable 固定文字通知与 View 独立提示层；业主是否要求两种呈现均启用仍待明确。设计建议提示为非阻塞、可关闭 toast/dialog，关闭只消除提示，不删除持久通知。
- 外部 MCP Agent 的消息状态在 PostgreSQL extseat 表中，与 Hub SQLite 分离；下文给出各自本地事务和投影方案，不能跨库声称原子或 exactly-once transport。

## 待 PM 决策

- **N6-PM01：View 呈现形式。** A. 固定文字会话通知加可关闭提示层（建议，符合组长当前设计口径）；B. 只在时间线增加通知卡，不自动弹出。建议先按 A 设计，实施前以业主最终答复冻结默认值。
- **N6-PM02：外部席位发送方的补收终点。** A. 外部 MCP Agent 的 durable inbox 为唯一必达面，归属人 Feishu copy 为可选镜像（建议，遵守 Agent 通信边界）；B. 外部 Agent inbox 与 owner Feishu 均作为必达面。当前设计按 A，不默认把通知正文再镜像给 owner。
