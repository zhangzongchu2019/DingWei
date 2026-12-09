# Tasks

设计95307fcc已获业主㊿-补215批准D1～D7，并经2026-11-30T07:33:59Z第三项派单授权实现T-06～10。①②均已交候选；②最终e4a38b86通过d73ae79b018e回报后，现启动实现。T-10中的独立复核、正式正文和推行仍需外部结果；不自验收、不部署。

- [x] T-01 固定裁定212/213、两份规则样本、基线，按读取顺序核guide/Hub/MCP与CLI资料。 【结项证据：docs/reviews/default-rules-dist-impl-20261130/rework-429/REPORT.md @ dfe7cda765cc6c8701d285c1605c0b031364d060 ; docs/reviews/default-rules-dist-impl-review-20261130/REPORT.md @ c48ab354d6f4ea8fc11bf44f7e7d5e34dedee5ff 】
- [x] T-02 设计发布权限、不可变快照、认证拉取和原子缓存/失败；列PM D1～D7选项与建议。 【结项证据：docs/reviews/default-rules-dist-impl-20261130/rework-429/REPORT.md @ dfe7cda765cc6c8701d285c1605c0b031364d060 ; docs/reviews/default-rules-dist-impl-review-20261130/REPORT.md @ c48ab354d6f4ea8fc11bf44f7e7d5e34dedee5ff 】
- [x] T-03 逐CLI写增量入口、私有指令/续接/共享HOME限制，设计MCP双codec同源和分级观测。 【结项证据：docs/reviews/default-rules-dist-impl-20261130/rework-429/REPORT.md @ dfe7cda765cc6c8701d285c1605c0b031364d060 ; docs/reviews/default-rules-dist-impl-review-20261130/REPORT.md @ c48ab354d6f4ea8fc11bf44f7e7d5e34dedee5ff 】
- [x] T-04 写9条需求及异常场景、设计验收/撤修矩阵，明确未实现、未跑功能用例。 【结项证据：docs/reviews/default-rules-dist-impl-20261130/rework-429/REPORT.md @ dfe7cda765cc6c8701d285c1605c0b031364d060 ; docs/reviews/default-rules-dist-impl-review-20261130/REPORT.md @ c48ab354d6f4ea8fc11bf44f7e7d5e34dedee5ff 】
- [x] T-05 OpenSpec strict与仓库canonical门，核提交范围只在本change，普通push/ls-remote及交件。 【结项证据：docs/reviews/default-rules-dist-impl-20261130/rework-429/REPORT.md @ dfe7cda765cc6c8701d285c1605c0b031364d060 ; docs/reviews/default-rules-dist-impl-review-20261130/REPORT.md @ c48ab354d6f4ea8fc11bf44f7e7d5e34dedee5ff 】
- [x] T-06 【另单】PM确认后实现发布解析/激活、授权与迁移，先具备Hub能力协商。 【结项证据：docs/reviews/default-rules-dist-impl-20261130/rework-429/REPORT.md @ dfe7cda765cc6c8701d285c1605c0b031364d060 ; docs/reviews/default-rules-dist-impl-review-20261130/REPORT.md @ c48ab354d6f4ea8fc11bf44f7e7d5e34dedee5ff 】
- [x] T-07 【另单】实现helper snapshot屏障与各CLI精确版本适配；fresh/resume/respawn/共享目录及撤修。 【结项证据：docs/reviews/default-rules-dist-impl-20261130/rework-429/REPORT.md @ dfe7cda765cc6c8701d285c1605c0b031364d060 ; docs/reviews/default-rules-dist-impl-review-20261130/REPORT.md @ c48ab354d6f4ea8fc11bf44f7e7d5e34dedee5ff 】
- [x] T-08 【另单】实现MCP同源介绍/取全文/自报，逐codec与撤销鉴权测试。 【结项证据：docs/reviews/default-rules-dist-impl-20261130/rework-429/REPORT.md @ dfe7cda765cc6c8701d285c1605c0b031364d060 ; docs/reviews/default-rules-dist-impl-review-20261130/REPORT.md @ c48ab354d6f4ea8fc11bf44f7e7d5e34dedee5ff 】
- [x] T-09 【另单】实现规则周期报告、Console权限/TTL/证据等级，完成V-01～09正负例。 【结项证据：docs/reviews/default-rules-dist-impl-20261130/rework-429/REPORT.md @ dfe7cda765cc6c8701d285c1605c0b031364d060 ; docs/reviews/default-rules-dist-impl-review-20261130/REPORT.md @ c48ab354d6f4ea8fc11bf44f7e7d5e34dedee5ff 】
- [ ] T-10 【另单】独立复核、批准正文与失败/发布/运行期策略后另定版本与逐席推行/回退，不凭本设计上线。

## 交接记录

2026-11-29，coder56solzzc.zzc，基3ee430cfc95f11b1543e060eb227d0e4793241aa；设计在本分支首次提交。完成：读取裁定61e29245与规则e1cfed88、既有guide/driver/两codec规格，写发布/缓存/CLI/MCP/观测/层级及待决D1～D7，9条需求均带异常。阻塞：无本次设计权限阻塞；CLI逐席版本与resume/共享HOME仅列实现前置验证，策略待PM，不冒称已生效。下一步：strict、canonical、交付坐标；不改规则正文、产品或冻结分支。

2026-11-29T03:28:15Z，coder56solzzc.zzc，设计checkpoint814bf5fcd25d4554fb18c69a53ea8ebb43bbc515。完成：strict71/0与canonical rc0（helper双profile各1368、Python27、shell2）原件留存，派单三输入远端未变；补上设计自查的编码/配置保留/缓存与观测边界，末轮strict及仅本change范围核验后普通push交件，最终tip/回执见席位恢复件。阻塞：无本单设计阻塞；D1～D7未批、功能NOT_RUN。下一步：组长核收交业主过目；T-06～10须另单，不实施、不部署，旧候选冻结。

2026-11-30，coder56solzzc，基设计95307fcc：③已按顺序启动，新分支coder56solzzc/default-rules-dist-impl-20261130。首个快照格式组件实现并在隔离HOME下通过规范hash跨语言向量、篡改/重复键/路径/体积/私有内存隔离负例；PG0120迁移正在实现，无运行迁移/现网动作。真实正文commit仍待组长定稿，测试只用合成规则；下一步T-06发布/CAS及认证装配，再helper屏障/MCP/观测。


2026-11-30，coder56solzzc，基95307fcc的实现工作区。完成：PG不可变发布/CAS/授权解析、固定Git来源、双文档原子缓存、协商规则控制帧、MCP双codec、初始native启动/新thread屏障和独立Console状态页接线；快照/缓存18例、native7例、真实WS+隔离PG控制测试及UI两引擎首轮通过。完整mcpgw首轮发现应用错误误用MCP保留码，已修为1014，原失败留存；另有旧迁移清单计数和测试夹具时钟/缺属性失败，均保留原件。阻塞：无独立机制开发阻塞，正式规则正文仍待定稿；精确CLI矩阵仅启用已检查入口，未知路径明确拒绝。下一步：完成管理/Console边界测试、撤修矩阵、干净固定源码canonical和PG/browser整门、strict；当前不勾T-06～09完成，不自验收、不部署。


2026-11-30，coder56solzzc，基95307fcc的未提交实现恢复。完成：拒绝持久化和代际token竞争、首轮不可达缓存启动/拒绝后不反复重启、状态快照锁/失效报告不带pin、D7真实transport旧thread拒绝及输入前校验、Report限速释放与异步后容量重核；五个原缺陷均先业务红后绿，36例和三个PG例通过。真实Claude/Codex在隔离HOME+loopback模拟provider证明私有/内置保留；不是模型服从或生产加载证据。阻塞：无机制实现授权阻塞，正式正文仍待组长指定。下一步：固定SOURCE前补撤修矩阵/整包与canonical/全browser/strict，不将WIP读数冒充最终门，不自发布。

2026-11-30，coder56solzzc，SOURCEa012882f首轮canonical在repo-boundary-gate红：新增PG夹具及一个拒绝SystemCtx的负例使内部调用点17→25。未改基线/允许清单：夹具使用明确测试租户管理员AccessCtx，系统上下文拒绝负例移至其类型归属的repo外部测试，仍保留同一ErrForbidden断言。产品和浏览器输入字节不变；原全browser继续固定a012根工作区，修复源在隔离gate-repair工作树，后续精确列同源码门/有限字节等价边界，旧失败原件保留。

2026-11-30T14:13:41.185685+00:00，coder56solzzc，迁移固定清单补齐：a012整包PG出现两个顶层失败（设备claim五个子场景、Hub空库迁移）；均因0100～0119原固定清单未列新增0120，而非迁移或授权断言被移除。补入两份独立固定清单，保留逐名/幂等/空账号断言。修复仍仅Go测试，产品和浏览器输入与a012逐字一致；前轮完整日志保留，新SOURCE重跑相关完整门。

2026-11-30T14:21:24.400093+00:00，coder56solzzc，构建入口独立清单补齐：1da完整helper双profile各1405通过，canonical随后在deploy/test_build_entrypoints.py的固定100文件断言红；新增三套默认规则测试后应为103。只补独立数量，保留每个文件和manifest项被删都必须红的全部循环。当前无新增产品失败；旧日志保留，先跑canonical余部查漏，再在独立工作树完成全canonical。

2026-11-30，coder56solzzc，T-06～09机制候选完成，证据见docs/reviews/default-rules-dist-impl-20261130/REPORT.md；各门来源与有限字节等价分开记。正式规则正文、独立复核、启用和部署均未执行，T-10保持未完成。

## 复核返工 2026-11-30
- [x] T-11 接单、429独立限流状态/禁止缓存/退避恢复回归；说明0120关闭开关仍加schema的影响。 【结项证据：docs/reviews/default-rules-dist-impl-20261130/rework-429/REPORT.md @ dfe7cda765cc6c8701d285c1605c0b031364d060 ; docs/reviews/default-rules-dist-impl-review-20261130/REPORT.md @ c48ab354d6f4ea8fc11bf44f7e7d5e34dedee5ff 】
- [x] T-12 新撤修业务红、同组整门、报告/原始证据、原分支追加推送核lsremote、send.py交件。 【结项证据：docs/reviews/default-rules-dist-impl-20261130/rework-429/REPORT.md @ dfe7cda765cc6c8701d285c1605c0b031364d060 ; docs/reviews/default-rules-dist-impl-review-20261130/REPORT.md @ c48ab354d6f4ea8fc11bf44f7e7d5e34dedee5ff 】

交接记录：2026-11-30，coder56solzzc，基25ac732e：已按2b117371修429，不改其他HTTP分类、不改DDL，新增监督回归两例及报告词表用例。当前focused16例绿；无实现阻塞，下一步固定SOURCE新撤修及同组门。正式文本/部署/推行仍外部待定，不自验收。

## r70/r70.1 结项清账交接（2026-12-03）

coder56solzzc；合并提交 5fd5f9b69f914e56af52dd35ce07390080c1b0dc。完成：逐任务与不可变证据对照，既有历史记录不删。 429 差异独立复核 PASS；T-10 仍未完成：正式正文未发布，现网 DW_DEFAULT_RULES 未设，尚无逐席启用/回退验收。组长安排正文与启用，不能以机制已集成替代推行。 阻塞/保留：尚未完成 T-10 【另单】独立复核、批准正文与失败/发布/运行期策略后另定版本与逐席推行/回退，不凭本设计上线。。下一步：组长协调原 owner/外部验收取得真实证据后再勾，本次不归档。

## r71 结项清账交接（2026-12-04）

k31t2075.zzc；发布候选 29657998e3a69abebd4da691dea9455948b5aa39，上一结项 1e94a7837bb75c6a86e7e8acbd201268aea80474。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移，既有完成与失败读数不改写。阻塞/保留：仍未完成 T-10，原交接所列真实验收、独立复核、外部事实或授权缺口不因 r71 整体上线自动闭合。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不执行方案甲第4～7步。

## r72 结项清账交接（2026-12-06）

qwen38mvb4.zzc；r72 发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29，上一结项 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移，既有完成与失败读数不改写。阻塞/保留：仍未完成 T-10。T-10 另单：独立复核、批准正文与策略后另定版本与逐席推行/回退，不凭本设计上线。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r72 整体上线替代专项业务验收。

## r73 结项清账交接（2026-12-09）

qwen38mvb4.zzc；r73 发布提交 913cc1bef69e009391f74e288fa167d29e5f74aa，上一结项 80787f2dedbc8cae33e6ece9a673a65a193f09cd（r72）。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移（上一结项 r72 80787f2de 以来），既有完成与失败读数不改写。阻塞/保留：仍未完成 T-10。T-10 另单：独立复核、批准正文与策略后另定版本与逐席推行/回退，不凭本设计上线。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r73 整体上线替代专项业务验收。
