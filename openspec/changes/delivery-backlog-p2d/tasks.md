# delivery-backlog-p2d Tasks

## P2d-a 状态查询（在办）
- [x] T-01 实核现有 request_id／delivery_id 入口、阈值、SQLite 与旧 View cancel 边界，计划获组长核准。
- [x] T-02 实现 Hub 权威四字段、Claim 同源 queue_position、公共终态原因和独立只读池。
- [x] T-03 实现 --status 纯本地零 RPC、--backlog／delivery_status_v1 有界实时查询、闭集校验及新旧 CLI rc 对照；r72 补充分路测试与双撤修刀。
- [x] T-04 完成 store／m8／helper 专项、授权与慢查询测试、撤修刀、阈值与浏览器格（Chromium 10/0；WebKit 缺库 ENV NOT_RUN，完整双引擎归 T-11）。
- [x] T-05 交 P2d-a SOURCE、完整相关门、证据与检查点，coder56 复核另派。

## P2d-b 撤回
- [x] T-06 SQLite 持久 withdrawing 迁移开写前报号；旧行和终态兼容。证据：`docs/reviews/delivery-backlog-p2d-20261204/P2D-B.md`，SOURCE `5c68b1491`。
- [x] T-07 实现 Hub/helper 版本化撤回、同锁 CAS、nonce／代际、断线重启恢复和旧版本拒撤。证据：同片 P2D-B 与真实认证 WS／重连测试。
- [x] T-08 完成全状态矩阵、真实竞态、至少六把撤修刀及旧 View cancel 零回归。证据：同片九刀 9/9、race 三轮与整包门。

## P2d-c 呈现与总门
- [ ] T-09 统一 send.py／Console 呈现，交旧 cancel 与新 withdraw 差异表。
- [ ] T-10 交 lite L04／P2f 合同草案，不实现 dw-ext_ 或 token／OAuth 改动。
- [ ] T-11 run-build-tests、受影响 Go 整包 PG strict、OpenSpec strict、全量双引擎 runner、完整证据与最终 SOURCE。

## 交接记录

- 2026-12-05，k31t2075，本提交（P2d-b 实施）：完成 SQLite 0086、store/helper/Hub/IPC/CLI 首版实现与定向测试；完成 queued／sent 状态矩阵、真实认证 WS 往返、nonce／连接代际、旧 helper 拒撤、重启续办和 helper 原子竞态。下一步：全量相关门、至少六把撤修刀、证据与复核交件；阻塞：无。

- 2026-12-05，k31t2075，P2d-b 完成：SOURCE `5c68b1491`；SQLite 0086、九刀、store／m8 PG strict、helper／CLI、OpenSpec 与完整 build 读数见 P2D-B。下一步：P2d-c Console 呈现、旧／新入口差异表、L04／P2f 合同草案及全量浏览器总门；阻塞：无。

- 2026-12-05，k31t2075，r72 去重修复合同修正：按组长裁定将 request_id 的 `--status` 与自动恢复统一为本地受理投影，实时 Hub 查询仅保留 delivery_id／`--backlog`；同步修订 DBL-003、设计、CLI 帮助和 IPC 错误提示。定因 `ad42ac66` 的实时补查造成自动恢复越过重试点，不得以旧 T-03 文案恢复。

## r72 结项清账交接（2026-12-06）

qwen38mvb4.zzc；r72 发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29，上一结项 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。完成：与上一结项逐任务比较，本变更为 r72 新增（上一结项 c3423c47 无此目录），逐任务按现 tasks 与不可变证据核对。阻塞/保留：仍未完成 T-09、T-10、T-11。P2d-a＋b 已随 r72 发布（c1b190ed，coder56 复核 PASS 535277b8）；P2d-c（分支 tip f9f4de80）有阻断返工未进 r72。仍未完成 T-09/T-10/T-11：统一呈现差异表、lite L04/P2f 合同草案与最终整门，由 k31t2075 按返工令续做。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r72 整体上线替代专项业务验收。
