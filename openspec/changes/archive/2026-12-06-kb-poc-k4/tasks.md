## 任务
- [x] T-01 对照 K4 原行与 K3 独立核收，冻结沿用原20题和四ref。 【r72结项证据：docs/reviews/kb-poc-k4-20261202/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k4-review-20261202/REPORT.md @ c2ff69825fe32f7261ceebef645b5c8b5e89e883。】
- [x] T-02 新增已有索引重开、身份重测、失败关闭及可信恢复测试。 【r72结项证据：docs/reviews/kb-poc-k4-20261202/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k4-review-20261202/REPORT.md @ c2ff69825fe32f7261ceebef645b5c8b5e89e883。】
- [x] T-03 新增隔离整包入口与进程/目录清理探针。 【r72结项证据：docs/reviews/kb-poc-k4-20261202/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k4-review-20261202/REPORT.md @ c2ff69825fe32f7261ceebef645b5c8b5e89e883。】
- [x] T-04 完整核心/增补刀矩阵、相关Go与PG、双引擎、canonical、strict。 【r72结项证据：docs/reviews/kb-poc-k4-20261202/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k4-review-20261202/REPORT.md @ c2ff69825fe32f7261ceebef645b5c8b5e89e883。】
- [x] T-05 正式一期接线清单、人日区间、既有复核证据与读数归档。 【r72结项证据：docs/reviews/kb-poc-k4-20261202/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k4-review-20261202/REPORT.md @ c2ff69825fe32f7261ceebef645b5c8b5e89e883。】
- [x] T-06 推送、新空克隆SHA复算、交候选；独立复核另派。 【r72结项证据：docs/reviews/kb-poc-k4-20261202/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k4-review-20261202/REPORT.md @ c2ff69825fe32f7261ceebef645b5c8b5e89e883。】

## 写回
2026-12-02 coder56solzzc：K3 已由组长核收；DEF-GUIDE 已先交27efefd53。本单仅新增，K4两例真实定向测试通过；新建/重开/恢复20题一致，正例14/18，4漏召回/0误报/2正确排除。下一步整包门，未接现网。

2026-12-02 coder56solzzc：SOURCE 0cb82e59921e9ad25fda055d03cdc7f6ce79c842，完整整包10阶段rc0；34刀业务红恢复绿、六类核心齐；两引擎各7/7，专用PG127/0/0补核具名SKIP，strict75/0、canonical双profile各1368且全尾段过；三个sandbox阶段20题/身份一致，PID及私有根均收尾，旧源零改。正式一期清单、既有独立报告与SHA已归档。本候选推送/新克隆核过后发信，K4独立复核仍另派。

## r72 结项清账（2026-12-06）

qwen38mvb4.zzc；r72 发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29（产品 SOURCE a73d2715c010f4ae8b0df18314b7e9773056bfa1），上一结项 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。现网正式 PASS：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07（SWITCH_PASS 2026-12-06T10:35:12Z）。完成：逐条核对全部任务，补齐可 git cat-file 读取的证据坐标；独立复核（qwen38mvb4）PASS c2ff69825；正式一期清单经复核 PASS 作为 KB 一期立项输入（业主 ㊿-补248 批准）。阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。
