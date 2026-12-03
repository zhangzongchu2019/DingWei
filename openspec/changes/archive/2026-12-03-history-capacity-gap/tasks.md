# Tasks

- [x] T-01 读取派单/裁定与能力基线，固定范围、保留限制和存量非目标。 【结项证据：docs/reviews/history-capacity-gap-20261130/REPORT.md @ 6a87ec5f7e3db6ec42e91c5410c2a6aa9c1a4380 ; docs/reviews/history-capacity-gap-review-20261130/REVIEW.md @ 8a1adef0e5e3f6e512b20ec72418539a89dfbbe2 】
- [x] T-02 实现同事务相邻容量合并与稳定gap_id/分页边界，补跨原因/身份/代际/回滚测试及120写入回归。 【结项证据：docs/reviews/history-capacity-gap-20261130/REPORT.md @ 6a87ec5f7e3db6ec42e91c5410c2a6aa9c1a4380 ; docs/reviews/history-capacity-gap-review-20261130/REVIEW.md @ 8a1adef0e5e3f6e512b20ec72418539a89dfbbe2 】
- [x] T-03 实现View分类提示/同ID去重/相邻范围合并，注册Chromium与WebKit回归与撤修刀。 【结项证据：docs/reviews/history-capacity-gap-20261130/REPORT.md @ 6a87ec5f7e3db6ec42e91c5410c2a6aa9c1a4380 ; docs/reviews/history-capacity-gap-review-20261130/REVIEW.md @ 8a1adef0e5e3f6e512b20ec72418539a89dfbbe2 】
- [x] T-04 完整run-build-tests、store整包PGstrict、全量浏览器、strict，记录所有失败/SKIP及撤修读数。 【结项证据：docs/reviews/history-capacity-gap-20261130/REPORT.md @ 6a87ec5f7e3db6ec42e91c5410c2a6aa9c1a4380 ; docs/reviews/history-capacity-gap-review-20261130/REVIEW.md @ 8a1adef0e5e3f6e512b20ec72418539a89dfbbe2 】
- [x] T-05 报告存量离线方案与热修试合，固定源码/证据、普通push/ls-remote及交件；不部署、不处理生产存量。 【结项证据：docs/reviews/history-capacity-gap-20261130/REPORT.md @ 6a87ec5f7e3db6ec42e91c5410c2a6aa9c1a4380 ; docs/reviews/history-capacity-gap-review-20261130/REVIEW.md @ 8a1adef0e5e3f6e512b20ec72418539a89dfbbe2 】

## 交接记录

2026-11-30，coder56solzzc，基3ee430cf。完成：M7返工复核5eb6fdd8交件后按插队顺序启动本单，读取裁定219/220并建变更。阻塞：无实现授权阻塞；一次补充fetch的SSH卡住已取消，复用此前成功fetch的完整对象，目标基线固定且本地可核。下一步：实现事务合并及正式红绿回归，不变更容量、不碰冻结分支。

2026-11-30，coder56solzzc，源码检查点提交前。完成：事务直接邻居合并、真实120写入、稳定gap_id和页面边界、分类/同ID去重/范围合并及双引擎回归。基线120写入14条缺口业务断言红；候选1条/14events/106保留记录/63,621,644 bytes；UI撤修四把×双引擎均0/1/0。阻塞：无。后端撤修脚本首轮因非唯一文本锚点先失败，未运行任何刀，保留日志后改为UPDATE后首个错误分支；正式门待清洁源码提交后跑。补充fetch已成功，main更新为80c6e75d7，但本单按原派单保持3ee基，不偷偷换基。下一步：清洁源码固定后完整构建、store PG strict、全量浏览器、strict，试合并热修并写存量离线方案。

2026-11-30，coder56solzzc，原SOURCE3db3963e3。完成：store整包738通过/5既有SKIP/0失败；原strict71/0。复查发现合并节点反向键集合未随去重映射淘汰，补上同步有界收口及20,010身份压力断言，原全量浏览器主动中断，非PASS；隔离build仍固定旧源码不受改动。下一步：以新SOURCE重跑canonical/全量browser/strict；store源码字节不变，738读数明确绑定原SOURCE，不伪称在新提交跑过。

2026-11-30，coder56solzzc，0f6993786之后追加。全量browser发现renderer_initial_history的limit格红；不是可忽略夹具问题，独立换真实persist_error开放边界也红，确认为分开显示失败卡造成页高变化、旧贴底/观察器状态挡明确上翻。新增双引擎100独立失败卡分页回归；手势仅在既有顶部/游标/互斥约束下覆盖滞后标志，未合并或隐藏失败。原初始历史fixture保持不变，r15撤修锚点随源码更新；原失败整门继续跑完并留存，不计PASS。下一步新SOURCE重跑完整门。

2026-11-30，coder56solzzc，4e4516414后测试稳定化：新失败卡分页mouse夹具首轮WebKit有一次失败，后续整格/撤修绿仍不抹去；查到强制scrollTop=0与未结算follow rAF可竞态。故障格现在先等字体/渲染、结束replay并取消待执行follow，再明确注入旧贴底/观察器状态，DOM WheelEvent同步触发真实监听/HTTP分页，业务断言不减；原renderer_initial_history七格真实mouse回归保持。v3部分构建/全浏览器主动停，保留日志；新SOURCE再次整跑，不宣称中断门通过。

2026-11-30，coder56solzzc，cd855b051之后仅修新增测试的结算顺序：先注入scrollTop后再等两帧/确认跟随帧与加载皆无，触发手势的同一任务不再修改scrollTop，避免待处理scroll事件提供旁路。两个引擎各10轮0/1/0，共60次全符合，原假绿矩阵保留且不计有效刀。产品文件与cd855b051逐字相同；完整门仍在该产品提交跑，最终新夹具脚本/撤修矩阵双引擎复跑并精确列源码绑定，不冒称完整门跑在含证据的tip上。

2026-11-30T12:00Z后，coder56solzzc，6f7abc932追加语义补漏：独立反例坐实同批连续淘汰可跨persist_error（1行/lost3，预期2行），同时间戳乱序容量卡也能跨已知失败点（1卡，预期2卡）；两份业务红原件留存。现按批内真实失败分段，界面按全部当前已知after_seq二分阻断，不只靠DOM顺序。专项六个Go测试及新界面格双引擎转绿，原120写入仍一行。新增第9格与两把撤修，旧whole cd只作前版本记录，产品已有变化，之前30,035路径等价证明不适用于本次，须在新SOURCE重跑所有必需门。

2026-11-30T12:55Z，coder56solzzc，SOURCE161追加测试隔离。完成：v6完整构建/store739通过5跳过/strict/专项双引擎/19组撤修皆绿，全浏览器75/76，唯一红为旧R15撤修混用观察器与手势；新增无显式手势的自动顶部格，六把原刀均业务红，观察器原件/撤修/恢复为0/2/0（浏览器断言进程rc2）。没有删除常规R15任何断言，产品字节不变。旧v4整门另有R15同类失败及flood速率前提失败两项，均保留。下一步：固定测试源码重跑完整浏览器与必需门，不把修探针后的单跑冒充整门。

## r70/r70.1 结项清账交接（2026-12-03）

coder56solzzc；合并提交 5fd5f9b69f914e56af52dd35ce07390080c1b0dc。完成：逐任务与不可变证据对照，既有历史记录不删。 只交离线压缩方案，未执行生产存量清理；64MB 不变。真实写入失败仍单独显示，不能按容量缺口吞并。 阻塞：本变更任务清单无未完成项。下一步：按方案甲归档；本清账不授权部署或数据清理。
