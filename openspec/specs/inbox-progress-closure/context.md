# inbox-progress-closure 上下文

本主规格由已完成的 `helper-progress-close` 变更归档形成（r72 结项，2026-12-06）。归档原文、任务与交接位于 `openspec/changes/archive/2026-12-06-helper-progress-close/`。

## 实现与证据

- 实现面：helper inbox 生命周期收口（tools/sessionhelper inbox 路径）与 internal/m8 只读阶段投影、view-service/inbox-lag-regression.js。
- 交付报告：docs/reviews/helper-progress-close-r3-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；main 合并门 docs/reviews/p2bc-r3-main-merge-20261204/REPORT.md @ 同提交。
- r72 集成报告：docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。
- 生产切换事实：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07。

## 边界

本能力只约束收口与显示投影，不改持久 ACK、不自动重发；S-NOTICE-TOAST 的未确认条目侧栏与愈合对账为后续变更，按其自身验收记录处理。
