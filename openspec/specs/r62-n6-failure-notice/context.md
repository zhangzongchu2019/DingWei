# r63归档能力上下文

发布源：eb1d47a6b79e6ab2f8775e26a18855d411e68fc3，0.2.3.43。2026-11-23按方案甲把 `r62-n6-failure-notice` 的全勾任务归档为 `openspec/changes/archive/2026-11-23-r62-n6-failure-notice`，未改产品。归档只同步已冻结规格，不替代功能/生产验收；逐任务证据和未完成事项见 docs/reviews/r63-closeout-20261123/REPORT.md 与 MANIFEST.json，发布与G2依据为rulings补154。

现实现：internal/store/failure_notice.go、internal/m8/n6_failure_notice_history.go、internal/m8/hub.go/amr.go与View。应用SQLite0078～0081支持隔离通知、投影、子席路由和稳定身份。主规格保留原设计承诺，设计项完成不等于所有跨库bridge/外部consumer能力均已上线。r63 reply_to_origin 缺稳定 source_agent_id；本分支 r64a 补传当前工作项入口冻结身份；无身份时继续fail closed，禁止同名补投。

## 原冻结最小基线（历史，不冒称当前实现）

# Context

本变更新增 N-6 作废通知。实现基线为 R62 集成第二段 `444643076f5933c4657535f8b5f0e2511c16b4e4`，含 DCR PG migration 0115。N-1b 冻结件 `ed7259fa` 仅作互操作依据。C5-ARCHIVE `qwen38mvb4/c5-archive` `0f7bea51` design §2 将历史归档标为 `dead/archived_pre_upgrade`；该 reason 不得触发通知。

当前 Hub durable failure notice 由 `internal/store/failure_notice.go` 在部分 dead transition 中创建，稳定 ID 函数位于 `internal/model/failure_notice.go`；ACK v2 的 `session_unavailable` 现写 dead 但未调用该 notice helper。Hub delivery lifecycle events 在 `internal/m8/terminal.go` 发布，SessionHistory 为 owner-scoped 分离接口；现有 failure dock event 仅实时发布，不足以保证离线提示补收。extseat inbox/outbox 使用 PostgreSQL，组失效与消息过期终态在 `internal/extseat`，与 Hub SQLite 不共享事务。

派单原文与授权依据见 proposal 的 rulings 链接。N-3 history provenance requirement 仅适用于 canonical 来源证明；N-6 event 是 Hub 系统通知，不带/继承来源证明。本 change 不创建产品表、迁移、接口或 renderer 代码。

## r64a 修复位置
S-R64A-FIX：internal/m8/reply_to_origin.go 传冻结身份；cmd/workpulse/delivery_archive_cli.go 使用 internal/store/sqlite.go 的 OpenSQLiteZeroWrite，独立 CLI 子进程只读 WAL/SHM，缺库或不可读元数据拒绝、不迁移。变更与验收见 openspec/changes/r64a-reply-identity-archive-readonly。

## r64a结项同步（2026-11-24）

当前Hub发布源81b52f2f（0.2.3.44）已含N6-006回程身份修复；internal/m8/reply_to_origin.go冻结job.sourceAgentID传给durable reply，不取原请求席或同名现查。证据docs/reviews/r64a-fix-20261123/REPORT.md，变更现归档openspec/changes/archive/2026-11-24-r64a-reply-identity-archive-readonly。旧context提及未归档路径为历史，现以此路径为准。
