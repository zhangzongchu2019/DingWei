# kb-poc-bundle 上下文

本主规格由已完成的 `kb-poc-k4` 变更归档形成（r72 结项，2026-12-06）。归档原文、任务与交接位于 `openspec/changes/archive/2026-12-06-kb-poc-k4/`。

## 实现与证据

- 实现面：tools/kb-poc/run-k4-bundle.py 单命令整包与 README-K4；复用真实 K1／K2／K3，不 mock 检索。
- 交付报告：docs/reviews/kb-poc-k4-20261202/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。
- 独立复核 PASS：docs/reviews/kb-k4-review-20261202/REPORT.md @ c2ff69825fe32f7261ceebef645b5c8b5e89e883。
- 生产切换事实：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07。

## 边界

无真实 NP／SP3 身份映射、无真实四 ref 索引、无生产接线；FORMAL-PHASE1-CHECKLIST.md 为 KB 一期立项输入（业主 ㊿-补248 批准），一期实施按 kb-phase1-impl 变更推进，B4 以后不进 r72。
