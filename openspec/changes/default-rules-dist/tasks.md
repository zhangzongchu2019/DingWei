# Tasks

本单仅设计。T-01～05为本次交件；T-06～10为业主过目、PM定项并另派实现之后的工作，未授权、不勾选，不以设计strict通过冒充功能通过。

- [x] T-01 固定裁定212/213、两份规则样本、基线，按读取顺序核guide/Hub/MCP与CLI资料。
- [x] T-02 设计发布权限、不可变快照、认证拉取和原子缓存/失败；列PM D1～D7选项与建议。
- [x] T-03 逐CLI写增量入口、私有指令/续接/共享HOME限制，设计MCP双codec同源和分级观测。
- [x] T-04 写9条需求及异常场景、设计验收/撤修矩阵，明确未实现、未跑功能用例。
- [x] T-05 OpenSpec strict与仓库canonical门，核提交范围只在本change，普通push/ls-remote及交件。
- [ ] T-06 【另单】PM确认后实现发布解析/激活、授权与迁移，先具备Hub能力协商。
- [ ] T-07 【另单】实现helper snapshot屏障与各CLI精确版本适配；fresh/resume/respawn/共享目录及撤修。
- [ ] T-08 【另单】实现MCP同源介绍/取全文/自报，逐codec与撤销鉴权测试。
- [ ] T-09 【另单】实现规则周期报告、Console权限/TTL/证据等级，完成V-01～09正负例。
- [ ] T-10 【另单】独立复核、批准正文与失败/发布/运行期策略后另定版本与逐席推行/回退，不凭本设计上线。

## 交接记录

2026-11-29，coder56solzzc.zzc，基3ee430cfc95f11b1543e060eb227d0e4793241aa；设计在本分支首次提交。完成：读取裁定61e29245与规则e1cfed88、既有guide/driver/两codec规格，写发布/缓存/CLI/MCP/观测/层级及待决D1～D7，9条需求均带异常。阻塞：无本次设计权限阻塞；CLI逐席版本与resume/共享HOME仅列实现前置验证，策略待PM，不冒称已生效。下一步：strict、canonical、交付坐标；不改规则正文、产品或冻结分支。

2026-11-29T03:28:15Z，coder56solzzc.zzc，设计checkpoint814bf5fcd25d4554fb18c69a53ea8ebb43bbc515。完成：strict71/0与canonical rc0（helper双profile各1368、Python27、shell2）原件留存，派单三输入远端未变；补上设计自查的编码/配置保留/缓存与观测边界，末轮strict及仅本change范围核验后普通push交件，最终tip/回执见席位恢复件。阻塞：无本单设计阻塞；D1～D7未批、功能NOT_RUN。下一步：组长核收交业主过目；T-06～10须另单，不实施、不部署，旧候选冻结。
