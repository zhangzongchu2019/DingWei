# 变更上下文

## 基线实件

- 源码锚：`coder56solzzc/r64a-composer-float-20261124@e29d27cb5ec073d090a6fc210d4c6c04d4aff4eb`。
- 未知文案与本地整理：`view-service/renderer-canary-sse.html`。
- 投递事实、归档字段与只读入口：`internal/store/session_delivery_archive.go`、`internal/store/sqlite.go`、`internal/m8/view_retry_v2.go`、`internal/m8/delivery_archive.go`。
- Console 身份授权：`internal/m8/newplat_view.go`、`internal/m8/console_auth.go` 与 `cmd/workpulse/console_routes.go`。
- CLI UI-007 已采用 `OpenSQLiteZeroWrite` 做默认 dry-run；本任务只核现有门，不复写。

## 本变更新增位置

- 一致未知快照 store 读取：`internal/store/session_delivery_unknown_read.go` 与同名测试；只查元数据，不取正文。
- admitted 对账 read model：`internal/store/session_delivery_reconciliation.go`。
- owner 授权后的 admitted 与未知快照 HTTP 读入口：`internal/m8/session_delivery_reconciliation.go`、`internal/m8/unknown_delivery_list.go`；路由在 `cmd/workpulse/console_routes.go`。
- 当前分页游标签名及进程内元数据快照：`internal/m8/unknown_delivery_snapshot.go`。
- 浏览器回归：`view-service/renderer-delivery-status-regression.js`。

## 环境与未决实现依赖

- Go module 要求 `go 1.22`、`toolchain go1.22.2`；当前本机运行版本需在最终门记录中重新实取。
- 浏览器回归使用临时 `NODE_PATH` 下的 Playwright，不修改仓库 package manifest；Chromium 下载到用户缓存。本机 WebKit 不能运行，按派单具名 SKIP。
- 冻结设计要求应用 SQLite 增加持久 operation/result 与 original→retry 唯一关系。组长已分配应用 SQLite 迁移 `0084_unknown_delivery_operations.sql`；基线不含已被飞书 A 占用的 0083，若本地连续性门拒绝跳号，保留 0084 并记录原始门读数，集成时先并入飞书 A。PG 迁移仅在确有需要时用 0120，本实现目前不新增 PG migration。
- helper 不在本变更修改范围；`scripts/run-build-tests.sh` 是最后完整门之一。
