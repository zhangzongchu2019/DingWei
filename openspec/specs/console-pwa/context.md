# console-pwa 上下文

本主规格由已完成的 `p2bc-pwa-toolbar-fix` 变更归档形成（r72 结项，2026-12-06）。归档原文、任务与交接位于 `openspec/changes/archive/2026-12-06-p2bc-pwa-toolbar-fix/`。

## 实现与证据

- 实现面：Console 页面装饰锚点（legacyLoginWriter 抽取锚）与真实模板回归；修复与上游 S-R71-PWA-ANCHOR-FIX 3b8bd09f 两 Go 文件逐字节相同。
- 归属补证：docs/reviews/helper-progress-close-r2-safari-attribution-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29（Safari／PWA 三格基线既有、r71 已修，非 R2 新引入）。
- r72 集成报告（布局复跑绿）：docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。
- 生产切换事实：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07。

## 边界

本能力只覆盖 PWA 工具栏流布局与真实模板保护，不影响身份、持久投递、ACK 或通用页面兼容；真机安装／冷启动验收归 pwa-console-entry T-10（未归档）。
