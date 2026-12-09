# delivery-backlog-p2d Tasks

## P2d-a 状态查询（在办）
- [x] T-01 实核现有 request_id／delivery_id 入口、阈值、SQLite 与旧 View cancel 边界，计划获组长核准。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-02 实现 Hub 权威四字段、Claim 同源 queue_position、公共终态原因和独立只读池。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-03 实现 --status 纯本地零 RPC、--backlog／delivery_status_v1 有界实时查询、闭集校验及新旧 CLI rc 对照；r72 补充分路测试与双撤修刀。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-04 完成 store／m8／helper 专项、授权与慢查询测试、撤修刀、阈值与浏览器格（Chromium 10/0；WebKit 缺库 ENV NOT_RUN，完整双引擎归 T-11）。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-05 交 P2d-a SOURCE、完整相关门、证据与检查点，coder56 复核另派。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】

## P2d-b 撤回
- [x] T-06 SQLite 持久 withdrawing 迁移开写前报号；旧行和终态兼容。证据：`docs/reviews/delivery-backlog-p2d-20261204/P2D-B.md`，SOURCE `5c68b1491`。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-07 实现 Hub/helper 版本化撤回、同锁 CAS、nonce／代际、断线重启恢复和旧版本拒撤。证据：同片 P2D-B 与真实认证 WS／重连测试。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-08 完成全状态矩阵、真实竞态、至少六把撤修刀及旧 View cancel 零回归。证据：同片九刀 9/9、race 三轮与整包门。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】

## P2d-c 呈现与总门
- [x] T-09 统一 send.py／Console 呈现，交旧 cancel 与新 withdraw 差异表。证据：`docs/reviews/delivery-backlog-p2d-c-20261205/`，SOURCE `a02075697`。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-10 交 lite L04／P2f 合同草案，不实现 dw-ext_ 或 token／OAuth 改动。证据：`docs/design/delivery-backlog/P2D-L04-P2F-CONTRACT.md`。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-11 run-build-tests rc0；store／m8／datad／workpulse PG strict 与 OpenSpec strict 均 rc0；canonical 全量 runner 因 WebKit 宿主缺库 rc3／ENV NOT_RUN，诊断续跑 98 套并同前片 96 套逐项对照，新增 Chromium 格绿，不宣称双引擎 PASS。完整证据：`docs/reviews/delivery-backlog-p2d-c-20261205/`，最终 SOURCE `a02075697`。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】
- [x] T-12 修复 F-P2DC-01：实时主事件、源副本、SSE／Console 与旧 cancel 均在不可变身份和当前授权核验后才附四个公共字段；旧源／旧目标逐出口负例与撤修刀、A-01／B-01／B-02 原探针回归。证据：`docs/reviews/delivery-backlog-p2d-c-r2-20261205/`，等待 coder56 增量复核。 【r73结项证据：docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa；docs/reviews/r73-integration-20261208/REPORT.md @ 913cc1bef69e009391f74e288fa167d29e5f74aa。】

## 交接记录

- 2026-12-05，k31t2075，本提交（P2d-b 实施）：完成 SQLite 0086、store/helper/Hub/IPC/CLI 首版实现与定向测试；完成 queued／sent 状态矩阵、真实认证 WS 往返、nonce／连接代际、旧 helper 拒撤、重启续办和 helper 原子竞态。下一步：全量相关门、至少六把撤修刀、证据与复核交件；阻塞：无。

- 2026-12-05，k31t2075，P2d-b 完成：SOURCE `5c68b1491`；SQLite 0086、九刀、store／m8 PG strict、helper／CLI、OpenSpec 与完整 build 读数见 P2D-B。下一步：P2d-c Console 呈现、旧／新入口差异表、L04／P2f 合同草案及全量浏览器总门；阻塞：无。

- 2026-12-05，k31t2075，r72 去重修复合同修正：按组长裁定将 request_id 的 `--status` 与自动恢复统一为本地受理投影，实时 Hub 查询仅保留 delivery_id／`--backlog`；同步修订 DBL-003、设计、CLI 帮助和 IPC 错误提示。定因 `ad42ac66` 的实时补查造成自动恢复越过重试点，不得以旧 T-03 文案恢复。

- 2026-12-05，k31t2075，P2d-c F-P2DC-01 返工完成：coder56 完整报告仅有此项阻断；目标主事件／源副本统一不可变身份与当前通信授权发布守卫，旧 cancel 保持旧形状。两原探针 count3 绿，A-01／B-01／B-02、CLI 16 格、线协议 7 子格无回退，作者 10 刀＋coder56 2 刀＋新 3 刀全业务红；m8 PG strict 1998 pass／0 fail／29 具名 skip，OpenSpec 93/0。下一步：coder56 增量复核；阻塞：无。

## r72 结项清账交接（2026-12-06）

qwen38mvb4.zzc；r72 发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29，上一结项 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。完成：与上一结项逐任务比较，本变更为 r72 新增（上一结项 c3423c47 无此目录），逐任务按现 tasks 与不可变证据核对。阻塞/保留：仍未完成 T-09、T-10、T-11。P2d-a＋b 已随 r72 发布（c1b190ed，coder56 复核 PASS 535277b8）；P2d-c（分支 tip f9f4de80）有阻断返工未进 r72。仍未完成 T-09/T-10/T-11：统一呈现差异表、lite L04/P2f 合同草案与最终整门，由 k31t2075 按返工令续做。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r72 整体上线替代专项业务验收。

## r73 结项清账（2026-12-09）

qwen38mvb4.zzc；r73 发布提交 913cc1bef69e009391f74e288fa167d29e5f74aa（产品 SOURCE 091a9cc682f9a1da3856c4cde427aae5b55cf795），上一结项 80787f2dedbc8cae33e6ece9a673a65a193f09cd（r72）。现网正式 PASS：ruling ㊿-补273 @ 3133a7fc24893b3294178917d88e37d2865ebc83（双件 READY 2026-12-09T20:42:59Z，0.3.0.0）。完成：逐条核对全部任务已勾，补齐可 git cat-file 读取的证据坐标；P2d-c 已随 r73 发布（件1 b4c1b5ea，SOURCE 11ea3175），coder56 R2 复核 PASS 7bcd4ce2（坐标见 r73 集成报告第2节）；T-09～T-12 由 r72 交接的未勾转完成，F-P2DC-01 返工闭合。阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。
