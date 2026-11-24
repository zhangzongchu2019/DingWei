## 工作任务
- [x] T-01 核对基线、现有规格和派单身份边界。
- [x] T-02 产品分提交修回程上下文与归档严格只读。
- [x] T-03 测试分提交覆盖真实 WS 和独立 CLI 物理文件检查。
- [x] T-04 撤修变异、完整构建、PG strict 全包与规格严格门，证据落盘。
- [x] T-05 仅推工作分支并交独立复核。

## 交接记录
2026-11-23 coder56solzzc，产品 3de594472 / f522c2e49 / 481f9e881，测试 97f1f694c。完成：两修复与定向测试；阻塞：无；下一步：T-04/05，未部署、不推 main。

2026-11-23 coder56solzzc，代码 481f9e88189cb02535c7f47e6f81f624d851fab8。完成：run-build-tests、cmd/workpulse/internal/m8/internal/store PG strict 四门 rc0，三刀业务红、两次恢复绿，OpenSpec strict 57/0；证据 docs/reviews/r64a-fix-20261123/REPORT.md。阻塞：无；下一步：随本交审提交推工作分支并报组长，等待独立复核；未部署、不推 main。

## r64a清账交接（2026-11-24）

- 执行者coder56solzzc.zzc；发布Hub源81b52f2f、热修源57c3e86700ec3faba706b4e658c12ab235a9c80f；本次清账commit以本分支Git为准，不自引用。
- 完成：逐条核本文件任务；原已勾项保持其实现/设计/自测层次。已完成项 T-01, T-02, T-03, T-04, T-05 的证据：docs/reviews/r64a-fix-20261123/REPORT.md @ 57c3e86700ec3faba706b4e658c12ab235a9c80f。历史项沿用r63逐条核收坐标，不据本次上线冒称补齐真实提供方验收。
- 本次补勾：无。
- 阻塞／未完成：本change定义的任务已全勾；不代表未纳入范围的现场动作已经完成。
- 下一步：全部任务已勾，按runbook归档；仅做第1～3步，不推main。
