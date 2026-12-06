# Tasks

- [x] T-01 回执冻结令，独立新分支读取设计与现有账本/规格，固定范围及已核实交互。 【r72结项证据：docs/reviews/delivery-backlog-p2bc-20261203/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】
- [x] T-02 固定三类transport终止、离线重启、ACK代际/未知不重放与存量不复活的基线红/绿判据。 【r72结项证据：docs/reviews/delivery-backlog-p2bc-20261203/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】
- [x] T-03 实现持久排队/封顶退避，保持原ID、原租约重投和已入场不回退。 【r72结项证据：docs/reviews/delivery-backlog-p2bc-20261203/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】
- [x] T-04 队列满背压、终止事实映射、原子通知与存量只读盘点；每项独立业务撤修。 【r72结项证据：docs/reviews/delivery-backlog-p2bc-20261203/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】
- [x] T-05 新SOURCE完整run-build-tests、m8/store/cmd PG strict、相关浏览器与混合版本兼容，SKIP具名（7854288c仅覆盖扩围前旧范围）。 【r72结项证据：docs/reviews/delivery-backlog-p2bc-20261203/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】
- [x] T-06 原始日志/SHA/报告与不可变远端坐标交件，独立复核另派。 【r72结项证据：docs/reviews/delivery-backlog-p2bc-20261203/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】
- [x] T-07 S-HELPER-PROGRESS-CLOSE：逐项核main未知写入、两提前返回及app异常；基线业务红、收口与独立撤修。 【r72结项证据：docs/reviews/delivery-backlog-p2bc-20261203/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】
- [x] T-08 同源待交付/结果不明投影、旧库存量零重放、同ID完成证据与加性观测协商，保护原ACK及新鲜度。 【r72结项证据：docs/reviews/delivery-backlog-p2bc-20261203/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】
- [x] T-09 扩围SOURCE的双profile、PG/浏览器/严格规格门与新旧端兼容；原始失败、SKIP与有界不完整语义入报告。 【r72结项证据：docs/reviews/delivery-backlog-p2bc-20261203/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/r72-integration-20261205/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29。】

## 交接记录

2026-12-03 coder56solzzc，基5719f3bc：文件树P2独立复核7358392f已交，恢复本单并纳入S-HELPER-PROGRESS-CLOSE（000d05f9、1b2e7756）。main1d5941bc仍有driver两提前返回及app异常漏progress；扩围前785整门绿不代表新范围通过，T05撤勾。先追加真实inbox/adapter基线断言，再实施只读显示投影；不改持久ACK、不自动重发、不动任何冻结件。完成：范围/现行路径已核；阻塞：无授权阻塞；下一步：T07基线红。

2026-12-03 coder56solzzc，基70a8baf4：完成T01。阻塞：无授权阻塞；尚需实核ACKv2 session_unavailable与queue_full的不同持久链、应用SQLite/PG归属，不凭旧设计猜迁移。下一步T02基线红格。联系人B令到即保存进度切换；本变更在办，不是完成候选，不动P2a。

2026-12-03 coder56solzzc，基70a8baf4加入两个新合同前置测试：真实SQLite两格业务红（TTL、maxFailed）；OpenSpec strict89/0。完成T02的首两格，其他矩阵未完成不勾选。阻塞：无新增权限阻塞；ACKv2 failed链与永久原因映射尚在核实。下一步补矩阵后实施；本提交只是可恢复在办件，完整门NOT_RUN，不报完成候选。

2026-12-03 coder56solzzc（002独立复核已交FAIL后返回）：T03核心已写，三类时间/次数终止和全局sweep不再作废原件，queue_full事务背压/原代际/重复不续期，旧dead不动；新增核心6项含V2三态矩阵专项绿。阻塞：无权限阻塞。T02/T04仍未全勾；待补真实重启、当前授权临时故障/永久判定与旧合同回归更新，然后定SOURCE跑整门，当前非候选交件。P2a冻结不动。

2026-12-03 coder56solzzc，基5363d9e3：T04新增独立元数据维护与原身份CAS/通知事务，四项初测绿；重启真实SQLite专项绿（原ID、35次失败计数、原ACK代际、unknown不重放、旧dead不复活）。旧store合同按新业主要求更新，全集专项绿；Hub生命周期、真实WS超过旧cap续投/恢复和queue_full专项绿。原始失败及纠正过程保留。阻塞：无。下一步临时身份读取测试与整包门、撤修，不勾最终交件。

2026-12-03 coder56solzzc：31116661 整包发现 R8 同步 drain 再入身份锁，取本席测试 SIGQUIT 栈后保留失败；修正为沿用既有延后唤醒、不绕过鉴权。下一步目标格与新SOURCE整包重跑，旧整门不报绿。

2026-12-03 coder56solzzc：a5ae9b46完整canonical rc0（helper1497×2，27 Python＋2 shell）；PG整包仅TestMentionReplyMirror/a_dead_mention_delivery_shows_a_status_line红，原合同把legacy cli_unavailable作为永久失败。只更新此旧测试：先钉原件queued且无假失败卡，再独立注入Hub确证unsupported事实保留永久状态回流断言；不改产品。下一步完整m8重跑，cmd/store已单包rc0须附测试闭包等价证明，不把整命令rc1换算rc0。

2026-12-03 coder56solzzc：339837f3 m8整包已rc0，但复核CLI retry_failed代码发现旧非重试失败统一重排过宽；追加保守legacy_admission_unknown，不把未知当未提交。新真WS与store定向格绿（旧helper不可重试、晚到busy/receipt、queued原ID续投分开），T02/T04追加新刀；将以新SOURCE重新跑全门，不把旧绿冒称新SOURCE结果。

2026-12-03 coder56solzzc，SOURCE7854288c06e15920a63e7ba3c61404f453324d19：T02～T05完成；完整同源门/14业务红原始件见docs/reviews/delivery-backlog-p2bc-20261203/evidence/gates/verified与verified-mutations，实际计数COUNTS.json、SKIP逐项SKIPS.md。T06未完，当前不是冻结候选：按组长新令先做r71，保存本检查点后回归。无部署、版本/迁移/协议变化，P2a冻结不动。

2026-12-03 coder56solzzc：T05～T09以扩围SOURCE 51ef4c525a9d8711bd957e126e80a0a4eab23271完成，未复用785绿代替。完整证据 `68280b6fa75e18a1aeeca6eec0def9d41087c27c:docs/reviews/helper-progress-close-20261203/REPORT.md`、`68280b6fa75e18a1aeeca6eec0def9d41087c27c:docs/reviews/helper-progress-close-20261203/COUNTS.json`、`68280b6fa75e18a1aeeca6eec0def9d41087c27c:docs/reviews/helper-progress-close-20261203/SHA256SUMS`。23刀各业务红，37个含子例SKIP具名原文，不折算PASS；源后仅docs/openspec追加。候选待独立复核，非部署或主线合入。

## r72 结项清账（2026-12-06）

qwen38mvb4.zzc；r72 发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29（产品 SOURCE a73d2715c010f4ae8b0df18314b7e9773056bfa1），上一结项 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。现网正式 PASS：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07（SWITCH_PASS 2026-12-06T10:35:12Z）。完成：逐条核对全部任务，补齐可 git cat-file 读取的证据坐标；P2b＋P2c 独立复核 k31t2075 PASS 3ab20473；P2d-a＋b 组合 coder56solzzc PASS 535277b8；r72 去重修复 c96ff1ba 复核 PASS ba3cc9a3（坐标均见 r72 集成报告第1节）。阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。
