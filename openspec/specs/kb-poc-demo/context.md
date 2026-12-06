# kb-poc-demo 上下文

本主规格由已完成的 `kb-poc-k3` 变更归档形成（r72 结项，2026-12-06）。归档原文、任务与交接位于 `openspec/changes/archive/2026-12-06-kb-poc-k3/`。

## 实现与证据

- 实现面：internal/kbpocdemo 与 tools/kb-poc/k3-demo；固定输入冻结于 b6bbf7f813b97eb09dcbd5f7a56328d701789548。
- 交付报告：docs/reviews/kb-poc-k3-20261202/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。
- 独立复核 PASS 6/6：docs/reviews/kb-k3-review-20261202/REPORT.md @ c8f01b49058138f04b8cc33f8f0085c6f24e649f。
- 生产切换事实：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07。

## 边界

合成身份不是生产认证；二十题 14 命中／4 漏召回／0 误报／2 正确排除为固定口径，Q15～Q18 自然语言改写漏召回保留为已知边界，不宣称语义检索。
