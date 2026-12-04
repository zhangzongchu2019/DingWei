## 任务
- [x] T-01 实核报错对象与协议选择，保存未改源码基线诊断。 【r71结项证据：docs/reviews/def-guide-staging-20261203/REPORT.md @ a6bf267964a9d4480fe8125b08dbad8ccba7ce8a；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】
- [x] T-02 最小夹具绑定与延迟回归；原 2 秒期限不变。 【r71结项证据：docs/reviews/def-guide-staging-20261203/REPORT.md @ a6bf267964a9d4480fe8125b08dbad8ccba7ce8a；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】
- [x] T-03 同条件修前红、连续 20 轮绿、撤修业务红及恢复绿。 【r71结项证据：docs/reviews/def-guide-staging-20261203/REPORT.md @ a6bf267964a9d4480fe8125b08dbad8ccba7ce8a；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】
- [x] T-04 run-build-tests 双 profile 完整三轮、OpenSpec strict。 【r71结项证据：docs/reviews/def-guide-staging-20261203/REPORT.md @ a6bf267964a9d4480fe8125b08dbad8ccba7ce8a；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】
- [x] T-05 归档证据与 Git 交件，独立复核另派。 【r71结项证据：docs/reviews/def-guide-staging-20261203/REPORT.md @ a6bf267964a9d4480fe8125b08dbad8ccba7ce8a；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】

## 写回
2026-12-02 coder56solzzc：修前延迟夹具在 codex profile 业务红；修后 guide staging 整模块 codex 通过。下一步两 profile 20 轮、撤修及三次完整门；无部署。

2026-12-02 coder56solzzc：SOURCE c73fcac75a8a6a545b0036425b062dbd4c1499ba；同延迟修前codex3/3业务红、claude3/3绿；修后两profile各连续20绿，撤修业务红、恢复绿；完整run-build-tests三轮rc0（首轮提交前输入明确留证，后两轮干净SOURCE），每轮双profile各1485例、其余319例/27文件与shell2，无SKIP；strict93/0。证据 docs/reviews/def-guide-staging-20261203/REPORT.md；独立复核与集成未执行。T-05 已备妥证据与复算器，随本候选提交推送并核远端后发信；不把候选交件当独立复核通过。

## r71 结项清账交接（2026-12-04）

k31t2075.zzc；发布候选 29657998e3a69abebd4da691dea9455948b5aa39，上一结项 1e94a7837bb75c6a86e7e8acbd201268aea80474。完成：逐条核对全部任务，补齐可 git cat-file 读取的报告坐标；r71 集成独立复核 PASS，生产于 2026-12-03T23:54:49Z SWITCH_PASS，本变更任务全勾。阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。
