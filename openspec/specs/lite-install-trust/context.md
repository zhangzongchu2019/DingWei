# lite-install-trust 上下文

本主规格由已完成的 `ext-helper-lite-l01` 变更归档形成（r72 结项，2026-12-06）。归档原文、任务与交接位于 `openspec/changes/archive/2026-12-06-ext-helper-lite-l01/`。

## 实现与证据

- 实现面：tools/sessionhelper/install-lite.sh 与 sessionhelper/lite_install.py；固定根 0444／trust 0700，不随同源替根；下载有界、无代理、无重定向。
- 交付报告：docs/reviews/lite-helper-l01-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。
- 合并独立复核 PASS（L01～L03）：docs/reviews/lite-l01-l02-review-20261204/REVIEW.md @ c2888284cc25794846cbc40085e264091f2524b0。
- 生产切换事实：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07。

## 边界

Mac 原生、真实发布根、公网分发、CLI 启动与 current 激活为 NOT_RUN，归 L07／收口；真实资源验收不因 r72 上线自动闭合。lite 条件注册（开关关零路由）为组长登记的后续项，随 L05 做。
