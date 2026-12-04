# delivery-backlog 上下文

本主规格由已完成的 `delivery-backlog-p2a` 变更归档形成，覆盖 P2a 积压可见性，不覆盖 P2b～P2f 的终态、撤回、续投或重试改造。归档原文、任务与交接位于 `openspec/changes/archive/2026-12-04-delivery-backlog-p2a/`。

## 实现位置

- `internal/model/receiver_backlog.go`：七字段视图。
- `internal/store/delivery_backlog.go`：本席只读聚合与独立只读连接池。
- `internal/m8/receiver_backlog.go`：真实连接及 Agent 身份绑定、新鲜度与权威队列合并；ACK、capability、status 复用既有入口。
- `tools/sessionhelper/sessionhelper/`：`app.py`、`inbox.py`、`driver_adapter.py`、`outbound_receipt.py`、`outbound_recovery.py` 与 `send_dingwei.py` 的本席快照、附挂和显式只读查询。
- `internal/m8/console_auth.go` 与 `view-service/console-receiver-backlog-regression.js`：Console 展示及双引擎回归。

## 证据与运行边界

- 原实现门、兼容与撤修证据：docs/reviews/delivery-backlog-p2a-20261203/REPORT.md @ 6c0c5369280df991a452e2a5c6b265cda118b8b1。
- r71 集成报告：docs/reviews/r71-integration-20261203/REPORT.md @ 29657998e3a69abebd4da691dea9455948b5aa39。
- 独立集成复核 PASS：docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。
- 生产切换事实：docs/ops/prodops-r71-prod-20261204/STEP4-5-SWITCH-PASS.md @ f5a843fe295b0712b5ae33a55b5c0dfd7190bef8。

默认提示与告警阈值分别为三十分钟和四小时。普通提交与查单不等待积压观测；无缓存、旧 helper、过期或失败样本保持未知，不伪造新鲜零。测试使用隔离 HOME、数据库、回环地址、短 TMPDIR 与本机临时 PG，剥继承 `SH_*`／`DINGWEI_*`，不连接在线 helper、现网库或凭据。无新增 schema、权限或外部服务。
