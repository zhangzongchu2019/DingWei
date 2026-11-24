## Why

Console 当前把不确定投递压成页面事件与含混文案，既无法代表数据库全量，也会把“可能已送达”误说成 Agent 忙。admitted 长尾还缺少可见的终态证据缺项与只读对账视图。本变更依据冻结设计为每个 Agent owner 提供一致读取、持久归档与有界幂等重投，并将入站诊断限制为展示已有证据；不推断模型执行、不自动重发、不改 processed，也不清空存量。

## What Changes

- 实现 UI-001～UI-008 的按席只读全量快照、授权、持久归档、重投关联／幂等、并发与存量分批处置；UI-007 仅复核 r64a 已上线 CLI 零写行为。
- 修正 unknown 文案为证据分类，并新增 admitted 长尾只读对账入口，历史与当前运行分栏。
- 为实现建立正式 OpenSpec 增量；不改 helper、不部署、不推 main。

## Capabilities

### New Capabilities

- `unconfirmed-delivery-operations`：UI-001～UI-008 与 admitted 只读诊断需求。

### Modified Capabilities

- `view-unknown-ux`：只调整未知状态文案与证据分类语义，不改变既有投递状态或本地整理行为。

## Impact

影响 `internal/store`、`internal/m8`、`cmd/workpulse` 和 Console／View renderer 与浏览器回归。持久化变更仅用应用 SQLite，迁移号为组长分配的 0084；PG 仅在确需变更时使用 0120。未知与 admitted 诊断只读，不修改 helper ledger、session_delivery processed 或运行中投递。UI-007 不重做。

## 需求来源

- 冻结设计：`review/coder56solzzc/r64-design-20261123@73cfe6e6295e6697e11a716df0c13d1e4867788f:docs/reviews/r64-design-20261123/S-UNKNOWN-ITEMS.md`。
- 入站证据分类与只读对账：`review/coder56solzzc/inbound-stuck-ro-20261124@00328a0b7a9bac9fdffff0810a164726e9df81aa:docs/reviews/inbound-stuck-ro-20261124/FINDING.md` §七。
- 本任务派单：S-UNKNOWN-IMPL，2026-11-24。

## 待确认假设

- 仅从派单与冻结设计可确认生产 owner 授权规则；实现须复用可信 Console principal／agent grant，不以请求参数推导席位身份。若授权代际栅栏或跨数据库 Unit of Work 无法复用，保持 fail-closed 并报告阻断，不用缓存授权或拆分事务替代。
- admitted 长尾阈值只控制告警展示，不代表超时、失败或重投资格；实现采用设计所要求的证据字段，阈值以界面说明明确呈现。
- 告警默认阈值实现暂取 15 分钟；冻结设计未给数值，若组长另行指定则按新口径调整并保留阈值测试。

## 待 PM 决策

无新增产品决策。迁移编号按组长分配固定为 SQLite 0084；基线缺少已由飞书 A 占用的 0083，若连续性门拒绝跳号则记录原始读数，不改编号。归档／重投资格、三态全量口径、批次边界与文案风险遵守冻结设计原文。
