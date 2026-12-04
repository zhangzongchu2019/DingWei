# Tasks

- [x] T-01 回执、固定设计与裁定、读取基线既有收件进度/状态/心跳机制。 【r71结项证据：docs/reviews/delivery-backlog-p2a-20261203/REPORT.md @ 6c0c5369280df991a452e2a5c6b265cda118b8b1；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】
- [x] T-02 helper 本席聚合快照、ACK/心跳附挂、忙态与异常隔离及旧Hub兼容。 【r71结项证据：docs/reviews/delivery-backlog-p2a-20261203/REPORT.md @ 6c0c5369280df991a452e2a5c6b265cda118b8b1；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】
- [x] T-03 Hub 权威排队与身份/连接代际/顺序/新鲜度合并，复用受权状态及指标接口。 【r71结项证据：docs/reviews/delivery-backlog-p2a-20261203/REPORT.md @ 6c0c5369280df991a452e2a5c6b265cda118b8b1；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】
- [x] T-04 send.py与Console呈现统一字段、可配置30分钟/4小时等级，不改变outcome/rc。 【r71结项证据：docs/reviews/delivery-backlog-p2a-20261203/REPORT.md @ 6c0c5369280df991a452e2a5c6b265cda118b8b1；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】
- [x] T-05 真测试、关键业务撤修、旧helper/旧send.py兼容实跑。 【r71结项证据：docs/reviews/delivery-backlog-p2a-20261203/REPORT.md @ 6c0c5369280df991a452e2a5c6b265cda118b8b1；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】
- [x] T-06 干净SOURCE完整构建、m8/cmd PG strict、相关双引擎浏览器及OpenSpec strict，逐条SKIP。 【r71结项证据：docs/reviews/delivery-backlog-p2a-20261203/REPORT.md @ 6c0c5369280df991a452e2a5c6b265cda118b8b1；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】
- [x] T-07 报告/原始日志/SHA/远端坐标交件；独立复核与发布由组长另派。 【r71结项证据：docs/reviews/delivery-backlog-p2a-20261203/REPORT.md @ 6c0c5369280df991a452e2a5c6b265cda118b8b1；集成独立复核PASS docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。】

## 交接记录

2026-12-03 coder56solzzc，基1d5941bc690182d7c54250833e665229f9614cb5。完成：ACK已发，设计/补248原文已读；基线已有InboxProgress、inbox_lag与受权逐件状态，将复用代际和身份守卫而非重复通道。阻塞：无实施授权阻塞；新main尚未推进，推进后合并。下一步：固定精确观测口径、写业务红/绿再接线。联系人A/B旧冻结件不动，联系人新实施令到达时安全点暂停并推送在办分支。

2026-12-03 coder56solzzc，本提交：完成helper只读采样/ACK与协商心跳、Hub七字段合并/权限/过期、send.py/Console呈现；开发态专项、真实WS和持久outbox读状态通过。阻塞：无；origin/main仍0a67d284，已包含于基线，无新main可合。下一步：固定干净SOURCE跑整门、撤修和兼容证据；不把开发态读数冒充冻结件读数。

2026-12-03 coder56solzzc，1b82522ae445f8a6ef705f29d7af9695444e42da 后追加：整包发现外部dw-ext_状态附加读取误入P2a，既有EXT_TARGET_CLI_CONFIRM先红并造成后续未ACK计数连锁红。收窄到dw-dlv_，不改既有兼容断言，并补常驻P2f排除格；原门中止、原日志保留。下一步：新SOURCE重跑完整门，不使用中止门声称通过。

2026-12-03 coder56solzzc，f1aa7d73638ee081642882b9f05f0b55729d715d 后追加：整包查到新观测遇查询限速等待1秒，使未ACK的幂等夹具观察到正常租约重投（仅1次创建），现把附加观测等待硬限50ms，补真future无响应时延回归；同时队列标量查询外层复用专用认证绑定，托管席不受OS资源守卫误挡。构建门还发现无新cap的旧IPC夹具没有新loop属性，调度点改为仅协商cap时启动，可选观测不影响旧WS路径；未放宽原断言/允许清单。下一步：定新SOURCE，重跑所有完整门，保留失败原文。

2026-12-03 coder56solzzc，按组长07:54Z补充（本席入信0c0d3d3616c549bc87ace8030a6dd3e7）改零等待：普通本地submit/status还原；Hub受理/查单只读就绪缓存、冷缓存省略，新增独立--backlog复用已有只读IPC；后台聚合单Agent1项/全局8并发/4096项/50ms预算，缓存5秒，旧连接失效。实际慢2秒与挂起下，原双CLI各1创建/1物理投递、托管WS先返原状态，两模式均绿。下一步：恢复同步等待的真撤修、基线同类租约窗口验证、新SOURCE完整门。

2026-12-03 coder56solzzc，d3dabd667后补连接池隔离：新回归持有唯一业务SQLite连接时，积压读取红DBL_BACKLOG_SEPARATE_READ_POOL；改为启动时规范路径生成独立mode=ro/query_only连接，继承零写模式，不占业务连接、不建缺失库。另已实跑原基线1d原幂等格绿，仅晚1200ms观测就2物理/1创建、attempts=2，证明既有1秒租约窗口，非客户端新建；列既有测试时序风险，不改原重投或判据。下一步：新SOURCE重跑全门。

2026-12-03 coder56solzzc，fde687c9e构建门在repo-boundary先红（裸sql.Open从5增6），未放宽闸/允许清单，改为复用repo.OpenSQLite+真实keyID/AgentID AccessCtx；保持独立只读池和SQL精确过滤，不用SystemCtx/PendingCtx。保留原门红，下一步新SOURCE整门。

2026-12-03 coder56solzzc，17919b932的完整构建rc0；PG整包真实红TestNewInitializesEveryHubMap（receiverBacklogViews为nil），补New构造器初始化map与8槽channel，未改断言或懒初始化兼容路径。原日志保留，下一步新SOURCE复跑门。

2026-12-03 coder56solzzc，实施SOURCE 16aeae10d828e9f37fef9d832231f3cedd3311b8；T05/T06/T07证据可git cat-file读取6c0c5369280df991a452e2a5c6b265cda118b8b1:docs/reviews/delivery-backlog-p2a-20261203/REPORT.md、evidence/DELIVERY-SUMMARY.json与SKIPS.md。完整门与双profile、PG三包、strict、两引擎和11类撤修均有原文；独立复核/发布由组长另派，不标记其通过。交件main仍0a67d284（祖先），无新main可合。

交件证据不可变坐标：6c0c5369280df991a452e2a5c6b265cda118b8b1:docs/reviews/delivery-backlog-p2a-20261203/evidence/DELIVERY-SUMMARY.json（完整门与撤修）及6c0c5369280df991a452e2a5c6b265cda118b8b1:docs/reviews/delivery-backlog-p2a-20261203/SKIPS.md；输入代码/常驻断言坐标16aeae10d828e9f37fef9d832231f3cedd3311b8。作者新远端检出校验1126/1126，OpenSpec88/0；独立复核尚未进行。

## r71 结项清账交接（2026-12-04）

k31t2075.zzc；发布候选 29657998e3a69abebd4da691dea9455948b5aa39，上一结项 1e94a7837bb75c6a86e7e8acbd201268aea80474。完成：逐条核对全部任务，补齐可 git cat-file 读取的报告坐标；r71 集成独立复核 PASS，生产于 2026-12-03T23:54:49Z SWITCH_PASS，本变更任务全勾。阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。
