# Tasks

- [x] T-01 核main现行漏收口与计数链，固定范围和兼容设计、先行真实inbox/adapter断言。证据 `68280b6fa75e18a1aeeca6eec0def9d41087c27c:docs/reviews/helper-progress-close-20261203/evidence/MAIN-AUDIT.json`。 【r72结项证据：docs/reviews/helper-progress-close-r3-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】
- [x] T-02 基线业务红与helper收口实现，所有未知写入/两提前返回各有真断言。证据 `68280b6fa75e18a1aeeca6eec0def9d41087c27c:docs/reviews/helper-progress-close-20261203/evidence/gates/baseline-helper/raw.log`；实现/专项 `51ef4c525a9d8711bd957e126e80a0a4eab23271:tools/sessionhelper/tests/test_inbox_progress.py`。 【r72结项证据：docs/reviews/helper-progress-close-r3-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】
- [x] T-03 同源只读计数、旧库零重放、同ID完成投影及新旧端兼容，保护新鲜度。证据 `51ef4c525a9d8711bd957e126e80a0a4eab23271:internal/m8/inbox_progress_close_test.go`、`51ef4c525a9d8711bd957e126e80a0a4eab23271:view-service/inbox-lag-regression.js`。 【r72结项证据：docs/reviews/helper-progress-close-r3-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】
- [x] T-04 各保护撤修业务红、双profile/PG/相关双引擎/strict门，以新SOURCE追加交件。证据 `68280b6fa75e18a1aeeca6eec0def9d41087c27c:docs/reviews/helper-progress-close-20261203/COUNTS.json`、`68280b6fa75e18a1aeeca6eec0def9d41087c27c:docs/reviews/helper-progress-close-20261203/SKIPS.md`。 【r72结项证据：docs/reviews/helper-progress-close-r3-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】

- [x] T-05 P2BC-R2仅追加runner环境登记，完成新SOURCE完整build及无筛选96套浏览器执行，按真实rc保留原失败与三次单跑。证据 `docs/reviews/helper-progress-close-r2-20261204/REPORT.md`；build最终0、browser2（93/96），并非独立验收通过。 【r72结项证据：docs/reviews/helper-progress-close-r3-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】

## 交接记录

2026-12-03 coder56solzzc；基4dfa23ad。完成：主线仍1d，设计及四条先行helper断言已入Git；为每change不超过十条，将HPC四条从P2bc九条中独立。阻塞：无授权阻塞；测试尚未运行，不报绿。下一步：固定此基线运行真实业务红，再实施。

2026-12-03 coder56solzzc：SOURCE 51ef4c525a9d8711bd957e126e80a0a4eab23271；同源完整canonical rc0（双profile各1504、27 Python＋2 shell），三包PG strict rc0、相关双引擎receipt全绿，strict90/0，HPC9＋P2bc14刀均业务红。原真失败与中止完整保留；孤立审计dedf经组长d90授权只加三路径，待独立复核后集成席补PASS坐标。本单候选不自验收、不归档，不动main/部署/版本。

2026-12-04 coder56solzzc（thread01a23f5b）：SOURCE 5c1c9cc6b69fc14fa307ec290664842548d93898，仅cherry-pick14f登记；完成：恢复后首轮build1，18次诊断全0，单独完整build复核0，完整browser96/96执行、aggregate2（Safari UX双引擎及PWA布局三项非零），原00:36证据保留。阻塞：完整browser仍红，不能报PASS；PWA已知r71锚修复不在本分支，Safari根因未定，不越权并其它产品。下一步：组长/k31增量复核；结论推送核远端后仅删本件scratch并补前后读数，不部署。

- [x] T-06 P2BC-R3仅修projection探针前提，保留原期限业务断言；三前提刀具名红、C/W合法null反例具名断言无TypeError，完整build0/无筛选96套aggregate0/strict0，F6固定提交和完成证据入REPORT。待k31独立复核，不自报PASS。 【r72结项证据：docs/reviews/helper-progress-close-r3-20261204/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】

2026-12-04 coder56solzzc；SOURCE a8b0f376dbe3eb348a614de17910726328bc8671：完成四测试文件修复与原文门、F6只读Git坐标核验；阻塞：无执行阻塞，待独立复核。 下一步：push/ls-remote后只清本件scratch并追加清理读数；不并main/不部署/不写产品，不继续L03。

2026-12-04 coder56solzzc：证据检查点855c8239f6fc737e486fcb03d8931bb8847b31f2已push/核远端，按令仅清本件S/T并附df，源码不变；待k31增量复核F4/F6。

2026-12-04 coder56solzzc；按㊿-补257追加merge main c3423c47，新SOURCE 36ec8c3a6dd2fddcb7becc3a53b1b6491259f2db：完成无冲突合并及原F4四blob不变核验，相关PG整包/canonical/双引擎/strict原始结果见 docs/reviews/p2bc-r3-main-merge-20261204/REPORT.md；阻塞与非0以原文为准，等待独立增量复核；下一步push核远端后只清本件scratch，不改写旧SOURCE、不部署。

2026-12-04 coder56solzzc：merge证据检查点57e7bd1cbe53d0ba9f5d3aa12a7e07becfe2f217推送核远端后，本件S/T已清理；原文与前后df见p2bc-r3-main-merge报告，不重跑未变门、不覆盖旧原红，待k31增量复核。

## r72 结项清账（2026-12-06）

qwen38mvb4.zzc；r72 发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29（产品 SOURCE a73d2715c010f4ae8b0df18314b7e9773056bfa1），上一结项 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。现网正式 PASS：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07（SWITCH_PASS 2026-12-06T10:35:12Z）。完成：逐条核对全部任务，补齐可 git cat-file 读取的证据坐标；P2BC-R3 与 main 合并门见 docs/reviews/p2bc-r3-main-merge-20261204/REPORT.md；随 r72 集成门与现网验收放行。阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。
