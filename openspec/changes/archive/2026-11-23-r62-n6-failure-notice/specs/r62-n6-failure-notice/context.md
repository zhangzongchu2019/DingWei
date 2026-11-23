# Context

本变更新增 N-6 作废通知。实现基线为 R62 集成第二段 `444643076f5933c4657535f8b5f0e2511c16b4e4`，含 DCR PG migration 0115。N-1b 冻结件 `ed7259fa` 仅作互操作依据。C5-ARCHIVE `qwen38mvb4/c5-archive` `0f7bea51` design §2 将历史归档标为 `dead/archived_pre_upgrade`；该 reason 不得触发通知。

当前 Hub durable failure notice 由 `internal/store/failure_notice.go` 在部分 dead transition 中创建，稳定 ID 函数位于 `internal/model/failure_notice.go`；ACK v2 的 `session_unavailable` 现写 dead 但未调用该 notice helper。Hub delivery lifecycle events 在 `internal/m8/terminal.go` 发布，SessionHistory 为 owner-scoped 分离接口；现有 failure dock event 仅实时发布，不足以保证离线提示补收。extseat inbox/outbox 使用 PostgreSQL，组失效与消息过期终态在 `internal/extseat`，与 Hub SQLite 不共享事务。

派单原文与授权依据见 proposal 的 rulings 链接。N-3 history provenance requirement 仅适用于 canonical 来源证明；N-6 event 是 Hub 系统通知，不带/继承来源证明。本 change 不创建产品表、迁移、接口或 renderer 代码。
