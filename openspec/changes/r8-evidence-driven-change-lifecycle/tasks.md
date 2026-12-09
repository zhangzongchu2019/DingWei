# Tasks

仓库wego-ai/dingwei；变更r8-evidence-driven-change-lifecycle；执行者coder56solzzc.zzc单写，起点dfc95fd8。本单只写规格，实现排r45且待R6提供方接口确定后另派；分支opus50tc2k/openspec-r1-r8，禁force。

## 1. 规格交审

- [x] T-01 核固定决议/月计划/验收计划与真实代码，建立最小基线/context、R8-001～009、各步守卫表及正反场景。 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】
- [x] T-02 用OpenSpec1.16.0/Node>=22.12/遥测关闭执行validate --all --strict --no-interactive；核仅OpenSpec文档，记录tip/tree与读数后冻结交审。 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】

## 2. 依赖冻结（未开始）

- [ ] T-03 按已决R8-A05核R8-A01～04：GitHub/工蜂当前head/所需审阅集合/批准有效性及显式委员会标记字段、可信推进/结果/QA/发布主体、MR/PM及委员会范围按需R7完整当前事实、任务/场景集合与适用映射、发布关联、事务与幂等；补实际代码位置/接口和secret管理位置，核派单后规格并strict，依赖未知前不开放推进。 【乙；交接：真实 GitHub/工蜂有效审批、PM/委员会字段、可信主体与secret位置未核；prodops/提供方负责人补事实。】

## 3. 后续实现（另行派单）

- [x] T-04 实现R8-001/002/007的合法边、普通MR当前head所需批准+同SHA全部PM回应、显式委员会范围附加同SHA R7、幂等和提交重核；按R8-002-S01～S06及其它S01/S02逐格验证普通无Console可过、任一正向标记均需R7、风险/作者不推断类别、旧批准/撤回/漏人/未知集合/模糊或过期PM不放行、head/类别竞争重核。 【甲；证据：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395】 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】
- [x] T-05 实现R8-003/004/006的完整任务/交接、Scenario四态与追加修正；按S01/S02验证全勾缺交接、集合缺页、FAIL、缺证据/理由、错编号/身份/版本不放行，带理由未执行可归档但不显示全PASS。 【甲；证据：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395】 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】
- [x] T-06 实现R8-005/008的发布事实与工具动作分离；按S01/S02验证release_id/环境/成功覆盖依据缺一不可，预发不冒充生产，tasks/strict/CLI archive不洗绿FAIL/未执行，也不造发布。 【甲；证据：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395】 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】
- [x] T-07 实现R8-009及各守卫的Console/审计/权限；按S01/S02验证全长SHA、证据/环境/阻塞可定位、撤权缓存/跨提供方不泄漏、审计失败状态不分裂，并同步context实际路径。 【甲；证据：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395】 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】

## 4. 独立验收

- [ ] T-08 对R8全场景及各格记录PASS/FAIL/未执行/不适用和证据；用真实受控事实和隔离数据逐边验收，QA独立复核，不以stub通过代替R7/R9/提供方可用证明；另获预发授权再验证环境与申请GO。 【乙；交接：缺真实提供方受控事实及独立QA/预发授权；由 QA 与 owner 完成，不能以stub测试代替。】

OpenSpec status 的 planningComplete/isComplete 仅表示规划文件齐备，不表示产品场景执行、业务验收、归档或发布。后续实现必须按新冻结commit读取，并在变更被修改时先同步再继续。

## 交接记录
- 2026-11-01T03:14:18Z · coder56solzzc.zzc · content commit 098b773bd1016d1777de4e4dd1d079198a020b8e
  - 完成：T-01、T-02；依据固定决议 c2d9c9fd、草案/月计划6a204818与验收计划a433fc71，在dfc95fd8之上形成两能力最小基线/context、两变更proposal/design/增量/tasks；新需求17条、增量场景34个标题，逐条有正反格。OpenSpec1.16.0/Node22.23.1/OPENSPEC_TELEMETRY=0，validate --all --strict --no-interactive rc0，12项通过/0失败；全部需求正文<=500字、spec<30KiB，仅14个OpenSpec文件。最终tip/tree以承载本记录的提交为准。
  - 阻塞：组长独立审阅、R1-A01～04/R1-PM01和R8-A01～05的真实提供方/规则/身份/审批映射/证据/发布事实；T-03～08均未开始，产品场景未执行；strict不等于验收或发布。
  - 下一步：普通push新分支opus50tc2k/openspec-r1-r8，核远端后冻结交审；先写回依赖与决策再另派实施，不改产品代码、不实施R9、不迁移托管或部署重启。

- 2026-11-01T03:19:18Z · coder56solzzc.zzc · content commit fb0301548e96d993d3ccda4fcc74c0bb41e6433b
  - 完成：按平台架构组/组长2026-11-01T03:1xZ裁定关闭R8-A05；R8-002改为普通MR当前head所需批准＋同SHA全部PM明确回应，任一人工显式委员会标记再加同SHA R7确认；同步R8-007/009、proposal/design/tasks/context，R8-002保留S01/S02并新增S03～S06。R8仍9条需求、22个场景标题，R1/R8合计17条/38个增量场景标题。strict12/12、rc0、diff --check通过，修改仅5个R8 Markdown，R1-PM01及R1全部文件保持不变。
  - 阻塞：R1-PM01仍待业主定；R8-A01～04及GitHub/工蜂当前head/所需审阅/批准/标签/PM接口事实待核，A05不再待决；T-03～08未开始、产品场景未执行，无实现或上线授权。
  - 下一步：普通push追加提交后核远端并冻结交审；实现排r45，待R6提供方接口确定后另派。最终tip/tree以承载本记录的提交为准，不修改其它产品或已交R1规格。

### 本次清账交接（2026-11-08）
- T-03：真实 GitHub/工蜂有效审批、PM/委员会字段、可信主体与secret位置未核；prodops/提供方负责人补事实。 证据边界：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395。
- T-08：缺真实提供方受控事实及独立QA/预发授权；由 QA 与 owner 完成，不能以stub测试代替。 证据边界：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395。


## r63清账交接（2026-11-23）

- 执行者coder56solzzc.zzc，发布源 eb1d47a6b79e6ab2f8775e26a18855d411e68fc3；当前清账commit以本分支Git为准，不自引用。
- 完成：逐项核对本文件勾选与源对象，原已勾项保持原完成层次；本次补勾 无。证据：eb1d47a6b79e6ab2f8775e26a18855d411e68fc3:openspec/changes/r8-evidence-driven-change-lifecycle/tasks.md。
- 阻塞／未完成：T-03真实审批/PM/委员会/主体事实和T-08真实受控事实独立验收未齐。
- 下一步：保留本change，按上述责任补证后复核，不归档。

## r64a清账交接（2026-11-24）

- 执行者coder56solzzc.zzc；发布Hub源81b52f2f、热修源57c3e86700ec3faba706b4e658c12ab235a9c80f；本次清账commit以本分支Git为准，不自引用。
- 完成：逐条核本文件任务；原已勾项保持其实现/设计/自测层次。已完成项 T-01, T-02, T-04, T-05, T-06, T-07 的证据：docs/reviews/r63-closeout-20261123/REPORT.md @ 2c16b482f210a4a454032aff9353a113cf5510fc。历史项沿用r63逐条核收坐标，不据本次上线冒称补齐真实提供方验收。
- 本次补勾：无。
- 阻塞／未完成：T-03 按已决R8-A05核R8-A01～04：GitHub/工蜂当前head/所需审阅集合/批准有效性及显式委员会标记字段、可信推进/结果/QA/发布主体、MR/PM及委员会范围按需R7完整当前事实、任务/场景集合与适用映射、发布关联、事务与幂等；补实际代码位置/接口和secret管理位置，核派单后规格并strict，依赖未知前不开放推进。 【乙；交接：真实 GitHub/工蜂有效审批、PM/委员会字段、可信主体与secret位置未核；prodops/提供方负责人补事实。】；T-08 对R8全场景及各格记录PASS/FAIL/未执行/不适用和证据；用真实受控事实和隔离数据逐边验收，QA独立复核，不以stub通过代替R7/R9/提供方可用证明；另获预发授权再验证环境与申请GO。 【乙；交接：缺真实提供方受控事实及独立QA/预发授权；由 QA 与 owner 完成，不能以stub测试代替。】
- 下一步：保留本change与未勾项，待责任方补证后再复核；本次不归档。

## r64b清账交接（2026-11-25）

- 执行者coder56solzzc.zzc；发布源434e151837100ff262ccfa994677940f6bafb2da，清账基62a75ebc；当前承载commit由交件回执给出。
- 完成：逐条核8项，补勾无；其余原已勾保持原实现/设计/自测层次，不据上线扩大为真实QA。
- 可取证据：docs/reviews/r64a-closeout-20261124/TABLE.md @ 5e7bd343d2766ea08ef5d9a6803d8dd04e6abb82。
- 未完成/边界：真实批准/PM/委员会/可信主体事实与独立QA/预发仍未完成。
- 下一步：保留此change与未勾项，由上述责任方补证后复核；本次不归档。


## r64c清账交接（2026-11-25）

- 执行者coder56solzzc.zzc；发布源21952da1ea9401c0ff8697dda4a2870953170fe9，清账基5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7。
- 完成：逐条复核8项；原已勾保持原层次，本次不新增完成勾选。可取证据：docs/reviews/r64b-closeout-20261125/TABLE.md @ 642815479a346a41c48d9b68da08e689ed675cbc。
- 未完成/边界：T-03真实审批/PM/委员会/可信主体事实和T-08独立QA/预发未完成。
- 下一步：保留change与未勾项，由所列责任方补证再复核；本次不归档，不新增真实环境/部署授权。

## S-R65-CLOSEOUT 交接（2026-11-25，coder56solzzc）

- 已核：逐条原任务与Git坐标见本次docs/reviews/r65-closeout-20261125/TABLE.md；原证据 docs/reviews/r64c-closeout-20261125/TABLE.md @ adbd9451bc8104761832db27f4e775536c41cb12。不改原实现/设计/自测勾选层次。
- 完成：r65源码48a4affa的运维结项证据已只读核验；本变更不因通用发布而自动取得专项业务验收。
- 阻塞／下一步：T-03真实审批/PM/委员会/可信主体事实和T-08独立QA/预发未完成。


## S-R66-CLOSEOUT 交接

2026-11-26 coder56solzzc；发布SOURCE 22887ead7f0a0ebe3721e6e5204291bb8bf94a6e、结项基 71f8a18d6995c379d067ac8d7468a7eb901ecd4c。完成：本变更原已勾任务逐条核对并保持原完成层次，可取证据见 docs/reviews/r66-closeout-20261126/TABLE.md；本次A运维复核 37908bed4504c49f5932633ea3629fe3e4d0d4f4 通过。阻塞/未完成：T-03真实审批/PM/委员会/可信主体事实和T-08独立QA/预发未完成。 下一步：组长/业主/独立QA按原缺口另排，未获新增业务验收不改勾、不归档；不执行方案甲第4～7步。


## S-R67-CLOSEOUT 交接

2026-11-27 qwen38mvb4；发布SOURCE 147a1cfcde249bba2208d41a3f565f0ab95621ae、结项基 09952ed533324cf8ae290921dfb2151a3a465298。完成：本变更原已勾任务逐条核对并保持原完成层次（与r66清账逐条原文/状态比对零漂移），可取证据见 docs/reviews/r67-closeout-20261127/TABLE.md；本次A运维结项复核 138ced6f77997cd122cb4836915435352f4b51d9 通过（r67现网SafetyHold＋㊿-补195裁定五MANUAL_ACCEPT，非SWITCH_PASS，不构成本变更专项业务验收）。阻塞/未完成：T-03真实审批/PM/委员会/可信主体事实和T-08独立QA/预发未完成。 下一步：组长/业主/独立QA按原缺口另排，未获新增业务验收不改勾、不归档；不执行方案甲第4～7步。


## r691b 结项交接（2026-12-01）

coder56solzzc；发布基 acc84f98cf1f871acfc36e48196573d6d8ef9a0f。完成：逐项复核，已勾项所附Git坐标可cat-file读取。阻塞/保留：保留未归档；未完成：T-03,T-08。下一步：由组长或原任务owner落实上列未完成项，取得真实证据后再勾；本次不归档。

## r70/r70.1 结项清账交接（2026-12-03）

coder56solzzc；合并提交 5fd5f9b69f914e56af52dd35ce07390080c1b0dc。完成：逐任务与不可变证据对照，既有历史记录不删。 阻塞/保留：尚未完成 T-03 按已决R8-A05核R8-A01～04：GitHub/工蜂当前head/所需审阅集合/批准有效性及显式委员会标记字段、可信推进/结果/QA/发布主体、MR/PM及委员会范围按需R7完整当前事实、任务/场景集合与适用映射、发布关联、事务与幂等；补实际代码位置/接口和secret管理位置，核派单后规格并strict，依赖未知前不开放推进。 【乙；交接：真实 GitHub/工蜂有效审批、PM/委员会字段、可信主体与secret位置未核；prodops/提供方负责人补事实。】；T-08 对R8全场景及各格记录PASS/FAIL/未执行/不适用和证据；用真实受控事实和隔离数据逐边验收，QA独立复核，不以stub通过代替R7/R9/提供方可用证明；另获预发授权再验证环境与申请GO。 【乙；交接：缺真实提供方受控事实及独立QA/预发授权；由 QA 与 owner 完成，不能以stub测试代替。】。下一步：组长协调原 owner/外部验收取得真实证据后再勾，本次不归档。

## r71 结项清账交接（2026-12-04）

k31t2075.zzc；发布候选 29657998e3a69abebd4da691dea9455948b5aa39，上一结项 1e94a7837bb75c6a86e7e8acbd201268aea80474。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移，既有完成与失败读数不改写。阻塞/保留：仍未完成 T-03, T-08，原交接所列真实验收、独立复核、外部事实或授权缺口不因 r71 整体上线自动闭合。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不执行方案甲第4～7步。

## r72 结项清账交接（2026-12-06）

qwen38mvb4.zzc；r72 发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29，上一结项 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移，既有完成与失败读数不改写。阻塞/保留：仍未完成 T-03、T-08。真实提供方审批/委员会字段与 secret 位置未核，全场景独立 QA 与预发授权未完成。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r72 整体上线替代专项业务验收。

## r73 结项清账交接（2026-12-09）

qwen38mvb4.zzc；r73 发布提交 913cc1bef69e009391f74e288fa167d29e5f74aa，上一结项 80787f2dedbc8cae33e6ece9a673a65a193f09cd（r72）。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移（上一结项 r72 80787f2de 以来），既有完成与失败读数不改写。阻塞/保留：仍未完成 T-03、T-08。真实提供方审批/委员会字段与 secret 位置未核，全场景独立 QA 与预发授权未完成。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r73 整体上线替代专项业务验收。
