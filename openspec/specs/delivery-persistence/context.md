# delivery-persistence 上下文

本主规格由已完成的 `delivery-backlog-p2bc` 变更归档形成（r72 结项，2026-12-06）。归档原文、任务与交接位于 `openspec/changes/archive/2026-12-06-delivery-backlog-p2bc/`。

## 实现与证据

- 实现面：helper 出站持久排队／封顶退避与恢复（tools/sessionhelper outbound 路径）、Hub m8／store 队列满背压与终止事实映射；原 ID、原租约重投，已入场不回退。
- 交付报告：docs/reviews/delivery-backlog-p2bc-20261203/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。
- r72 集成报告（含 k31 P2bc 复核 PASS 3ab20473、coder56 组合复核 PASS 535277b8、去重修复复核 PASS ba3cc9a3）：docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。
- 生产切换事实：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07（SWITCH_PASS 2026-12-06T10:35:12Z）。

## 边界

P2d-a＋b 的呈现与 withdraw 差异随同一发布列车上线，但 delivery-backlog-p2d 变更仍有未勾任务（P2d-c 返工中），不属本能力归档范围；后续 P2d／P2f 按其自身变更与验收记录处理。
