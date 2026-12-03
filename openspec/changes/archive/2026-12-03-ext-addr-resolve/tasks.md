# Tasks

- [x] T-01 核main、补223/224和已批设计，建立唯一写者与恢复件。 【结项证据：docs/reviews/ext-addr-resolve-20261130/REPORT.md @ 51f6e1240f64c2c4a7bc0e13be369f3a4d080a12 】
- [x] T-02 实现权限候选与四形态唯一解析、PG和内存判据。 【结项证据：docs/reviews/ext-addr-resolve-20261130/REPORT.md @ 51f6e1240f64c2c4a7bc0e13be369f3a4d080a12 】
- [x] T-03 实现Hub协商控制帧与各发送入口共用、边界与限额。 【结项证据：docs/reviews/ext-addr-resolve-20261130/REPORT.md @ 51f6e1240f64c2c4a7bc0e13be369f3a4d080a12 】
- [x] T-04 实现helper按席位启用、当前连接验证、多候选与稳定持久绑定。 【结项证据：docs/reviews/ext-addr-resolve-20261130/REPORT.md @ 51f6e1240f64c2c4a7bc0e13be369f3a4d080a12 】
- [x] T-05 落实四形态/在线离线/歧义越权/撤权重连真测试及五类业务红刀，旧.47full兼容。 【结项证据：docs/reviews/ext-addr-resolve-20261130/REPORT.md @ 51f6e1240f64c2c4a7bc0e13be369f3a4d080a12 】
- [x] T-06 固定SOURCE跑完整构建、cmd PG strict、m8 count3、strict；记录SKIP及原失败。 【结项证据：docs/reviews/ext-addr-resolve-20261130/REPORT.md @ 51f6e1240f64c2c4a7bc0e13be369f3a4d080a12 】
- [x] T-07 报告更新补223定因、工作边界与源码证据，普通push/lsremote/send.py交件。 【结项证据：docs/reviews/ext-addr-resolve-20261130/REPORT.md @ 51f6e1240f64c2c4a7bc0e13be369f3a4d080a12 】

## 交件状态（2026-11-30）

SOURCE 758567906f074ccae4a41e98e47e49420db6224d。T-05/06已完成：构建rc0；cmd PG strict 326/8/0；m8完整三轮5574/87/0（根3213/33/0，各根恰三次）；五刀5/5有效业务红；OpenSpec全仓strict74/0。.47完整全名与真实helper四形态链路绿。原10分钟整包watchdog及开发失败照存，三轮以仅增-timeout=45m后的完整rc0为准。19个产品文件与SOURCE逐字节同一。T-07交件件已备齐，推送/ls-remote/send.py结果以交件信和外部回执为准；不自验收，独立复核/上线仍由组长另派。开发过程记录及原失败见Git历史与交件evidence。

## 协商阻断返工
- [x] T-08 普通路由按当前连接协商门控，edb同测试15格对照、full兼容和启用正例。 【结项证据：docs/reviews/ext-addr-resolve-20261130/REPORT.md @ 51f6e1240f64c2c4a7bc0e13be369f3a4d080a12 】
- [x] T-09 撤协商保护业务红、固定新SOURCE三整门、报告/原始证据/只追加推送交件。 【结项证据：docs/reviews/ext-addr-resolve-20261130/REPORT.md @ 51f6e1240f64c2c4a7bc0e13be369f3a4d080a12 】

2026-11-30，coder56solzzc，基3d37973c：完成T08，15格基线与候选相同测试文件逐行相等，五模式full可投；候选启用正例绿。阻塞：原18:45/19:00时限无法覆盖18:58:29才收到后的基线/整门，已当场回报；下一步新SOURCE撤修和三整门。保留版本0.2.3.51，不改写已推版本提交；未部署、不自验收。

2026-11-30，coder56solzzc：T09首轮b086的m8出现两条真实业务断言失败，未计通过；证实原候选旧测试的未协商期望错误。原始legacy文件恢复edb字节，独立协商后internal跨owner正例/退组反例补回，三专项rc0。产品与b086字节相同；下一步提交测试修正SOURCE，重跑全三门并记录首轮失败。

## r70/r70.1 结项清账交接（2026-12-03）

coder56solzzc；合并提交 5fd5f9b69f914e56af52dd35ce07390080c1b0dc。完成：逐任务与不可变证据对照，既有历史记录不删。 阻塞：本变更任务清单无未完成项。下一步：按方案甲归档；本清账不授权部署或数据清理。
