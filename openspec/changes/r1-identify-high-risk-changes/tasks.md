# Tasks

仓库wego-ai/dingwei；变更r1-identify-high-risk-changes；执行者coder56solzzc.zzc单写，起点dfc95fd8。本单只写规格，实施须另派；分支opus50tc2k/openspec-r1-r8，禁force。

## 1. 规格交审

- [x] T-01 核固定来源、代码最小基线/context，建立R1-001～008及逐条正反场景，明确提供方、非阻塞和R9边界。 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】
- [x] T-02 用OpenSpec1.16.0/Node>=22.12/遥测关闭执行validate --all --strict --no-interactive；核仅OpenSpec文档，记录tip/tree与读数后冻结交审。 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】

## 2. 依赖冻结（未开始）

- [ ] T-03 按已决R1-PM01 A核R1-A01～04，写回匹配语义/规则schema与合并方式、负责人/ACL、两种提供方diff/评论/合并接口与凭据管理位置；核派单后变化并strict，未知前不实施或开启评论。 【乙；交接：真实 GitHub/工蜂 ACL、审阅/评论/合并接口及凭据位置未核；由 prodops/提供方负责人补事实后更新规格。】

## 3. 后续实现（另行派单）

- [x] T-04 实现R1-001/002纯函数与规则版本；对S01/S02的七类×三路21格正例、21格近似反例、多路并集、仅新增行、截断/未知和重放逐格验证，补漏报/误报变异，不把默认表草案冒作运行事实。 【甲；证据：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395】 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】
- [ ] T-05 实现R1-003/004提供方和双端投递；验证各S01/S02的GitHub/工蜂、越权/撤权/缺scope、错误坐标、部分失败、查回去重、无源码/秘密外发，记录实际接口及secret位置。 【乙；交接：GitHub 与工蜂仍为 ErrUnavailable stub，真实权限及双端投递未接；由实现席按提供方事实接线并独立验证。】
- [x] T-06 实现R1-005/006知悉、合并时刻和追加commit；按各S01/S02验证负责人冒认/ACK、时刻不混淆、合并后追加命中仍双端再提醒、无命中不提醒及同输入重试幂等；另按R1-006-S03～S05验证同commit标签/规则变化更新原提醒、修订可追溯、集合变化重置/集合未变不重置、归零保留历史、重放/迟到旧知悉/取件失败及双端部分失败。 【甲；证据：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395】 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】
- [x] T-07 实现R1-007/008界面与边界；按各S01/S02验证风险/未知/投递失败均不新增合并门，知悉不替PM/委员会确认，R9未就绪不假闭环。 【甲；证据：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395】 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】

## 4. 独立验收

- [ ] T-08 按全部R1场景及其格逐一记PASS/FAIL/未执行/不适用和证据，重点用隔离MR实测双端而非仅mock；QA执行独立验收，获预发授权后才验证环境并另申GO。 【乙；交接：缺真实隔离 MR 双端验收与独立 QA；由 QA 用真实受控仓库完成，获得授权后再申预发GO。】

OpenSpec status 的 planningComplete/isComplete 仅表示规划文件齐备，不表示产品场景执行、业务验收、归档或发布。后续实现必须按新冻结commit读取，并在变更被修改时先同步再继续。

## 交接记录
- 2026-11-01T03:14:18Z · coder56solzzc.zzc · content commit 098b773bd1016d1777de4e4dd1d079198a020b8e
  - 完成：T-01、T-02；依据固定决议 c2d9c9fd、草案/月计划6a204818与验收计划a433fc71，在dfc95fd8之上形成两能力最小基线/context、两变更proposal/design/增量/tasks；新需求17条、增量场景34个标题，逐条有正反格。OpenSpec1.16.0/Node22.23.1/OPENSPEC_TELEMETRY=0，validate --all --strict --no-interactive rc0，12项通过/0失败；全部需求正文<=500字、spec<30KiB，仅14个OpenSpec文件。最终tip/tree以承载本记录的提交为准。
  - 阻塞：组长独立审阅、R1-A01～04/R1-PM01和R8-A01～05的真实提供方/规则/身份/审批映射/证据/发布事实；T-03～08均未开始，产品场景未执行；strict不等于验收或发布。
  - 下一步：普通push新分支opus50tc2k/openspec-r1-r8，核远端后冻结交审；先写回依赖与决策再另派实施，不改产品代码、不实施R9、不迁移托管或部署重启。

- 2026-11-01T04:10:08Z · coder56solzzc.zzc · R1-PM01决策回写（最终tip/tree以本记录提交为准）
  - 来源：组长opus50tc2k.zzc转达业主workpulse对话2026-11-01T04:0xZ批准A；原时间范围照录，不补造分钟。proposal标已决，同步R1-004/005/006、design与context；新增R1-006-S03～S05，覆盖标签/规则变化、集合变更与不变、重放、历史知悉、归零、迟到旧请求和不完整判定。R1增量19场景标题，两变更合计17需求/41场景标题。
  - 校验：OpenSpec1.16.0、Node22.23.1，OPENSPEC_TELEMETRY=0 openspec validate --all --strict --no-interactive，12通过/0失败；git diff --check通过，R1需求正文均<=500字；仅5个R1 OpenSpec Markdown文件。
  - 剩余：R1-A01～04与真实提供方接口仍待核；本次不代表T-03整项完成，T-04～08未执行，产品场景未执行。R1／R8实现仍排r45并另派；R8文件不变，无迁移、部署、重启或真实评论。过渡期只推工蜂。

### 本次清账交接（2026-11-08）
- T-03：真实 GitHub/工蜂 ACL、审阅/评论/合并接口及凭据位置未核；由 prodops/提供方负责人补事实后更新规格。 证据边界：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395。
- T-05：GitHub 与工蜂仍为 ErrUnavailable stub，真实权限及双端投递未接；由实现席按提供方事实接线并独立验证。 证据边界：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395。
- T-08：缺真实隔离 MR 双端验收与独立 QA；由 QA 用真实受控仓库完成，获得授权后再申预发GO。 证据边界：docs/reviews/r1-r8-core/REPORT.md @ 397fafb1c307f624742e4bf477c0ad68d40a2395。


## r63清账交接（2026-11-23）

- 执行者coder56solzzc.zzc，发布源 eb1d47a6b79e6ab2f8775e26a18855d411e68fc3；当前清账commit以本分支Git为准，不自引用。
- 完成：逐项核对本文件勾选与源对象，原已勾项保持原完成层次；本次补勾 无。证据：eb1d47a6b79e6ab2f8775e26a18855d411e68fc3:openspec/changes/r1-identify-high-risk-changes/tasks.md。
- 阻塞／未完成：T-03真实Git托管主体/ACL/接口事实；T-05双提供方实际接线；T-08隔离MR双端独立验收待补。
- 下一步：保留本change，按上述责任补证后复核，不归档。

## r64a清账交接（2026-11-24）

- 执行者coder56solzzc.zzc；发布Hub源81b52f2f、热修源57c3e86700ec3faba706b4e658c12ab235a9c80f；本次清账commit以本分支Git为准，不自引用。
- 完成：逐条核本文件任务；原已勾项保持其实现/设计/自测层次。已完成项 T-01, T-02, T-04, T-06, T-07 的证据：docs/reviews/r63-closeout-20261123/REPORT.md @ 2c16b482f210a4a454032aff9353a113cf5510fc。历史项沿用r63逐条核收坐标，不据本次上线冒称补齐真实提供方验收。
- 本次补勾：无。
- 阻塞／未完成：T-03 按已决R1-PM01 A核R1-A01～04，写回匹配语义/规则schema与合并方式、负责人/ACL、两种提供方diff/评论/合并接口与凭据管理位置；核派单后变化并strict，未知前不实施或开启评论。 【乙；交接：真实 GitHub/工蜂 ACL、审阅/评论/合并接口及凭据位置未核；由 prodops/提供方负责人补事实后更新规格。】；T-05 实现R1-003/004提供方和双端投递；验证各S01/S02的GitHub/工蜂、越权/撤权/缺scope、错误坐标、部分失败、查回去重、无源码/秘密外发，记录实际接口及secret位置。 【乙；交接：GitHub 与工蜂仍为 ErrUnavailable stub，真实权限及双端投递未接；由实现席按提供方事实接线并独立验证。】；T-08 按全部R1场景及其格逐一记PASS/FAIL/未执行/不适用和证据，重点用隔离MR实测双端而非仅mock；QA执行独立验收，获预发授权后才验证环境并另申GO。 【乙；交接：缺真实隔离 MR 双端验收与独立 QA；由 QA 用真实受控仓库完成，获得授权后再申预发GO。】
- 下一步：保留本change与未勾项，待责任方补证后再复核；本次不归档。

## r64b清账交接（2026-11-25）

- 执行者coder56solzzc.zzc；发布源434e151837100ff262ccfa994677940f6bafb2da，清账基62a75ebc；当前承载commit由交件回执给出。
- 完成：逐条核8项，补勾无；其余原已勾保持原实现/设计/自测层次，不据上线扩大为真实QA。
- 可取证据：docs/reviews/r64a-closeout-20261124/TABLE.md @ 5e7bd343d2766ea08ef5d9a6803d8dd04e6abb82。
- 未完成/边界：真实提供方ACL/审阅评论合并接线及独立MR双端QA待补，当前stub不洗绿。
- 下一步：保留此change与未勾项，由上述责任方补证后复核；本次不归档。


## r64c清账交接（2026-11-25）

- 执行者coder56solzzc.zzc；发布源21952da1ea9401c0ff8697dda4a2870953170fe9，清账基5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7。
- 完成：逐条复核8项；原已勾保持原层次，本次不新增完成勾选。可取证据：docs/reviews/r64b-closeout-20261125/TABLE.md @ 642815479a346a41c48d9b68da08e689ed675cbc。
- 未完成/边界：T-03/05/08真实提供方ACL/双端评论与隔离MR独立QA未齐；当前stub不算接通。
- 下一步：保留change与未勾项，由所列责任方补证再复核；本次不归档，不新增真实环境/部署授权。

## S-R65-CLOSEOUT 交接（2026-11-25，coder56solzzc）

- 已核：逐条原任务与Git坐标见本次docs/reviews/r65-closeout-20261125/TABLE.md；原证据 docs/reviews/r64c-closeout-20261125/TABLE.md @ adbd9451bc8104761832db27f4e775536c41cb12。不改原实现/设计/自测勾选层次。
- 完成：r65源码48a4affa的运维结项证据已只读核验；本变更不因通用发布而自动取得专项业务验收。
- 阻塞／下一步：T-03/05/08真实提供方ACL/双端评论与隔离MR独立QA未齐；当前stub不算接通。


## S-R66-CLOSEOUT 交接

2026-11-26 coder56solzzc；发布SOURCE 22887ead7f0a0ebe3721e6e5204291bb8bf94a6e、结项基 71f8a18d6995c379d067ac8d7468a7eb901ecd4c。完成：本变更原已勾任务逐条核对并保持原完成层次，可取证据见 docs/reviews/r66-closeout-20261126/TABLE.md；本次A运维复核 37908bed4504c49f5932633ea3629fe3e4d0d4f4 通过。阻塞/未完成：T-03/05/08真实提供方ACL/双端评论与隔离MR独立QA未齐；当前stub不算接通。 下一步：组长/业主/独立QA按原缺口另排，未获新增业务验收不改勾、不归档；不执行方案甲第4～7步。


## S-R67-CLOSEOUT 交接

2026-11-27 qwen38mvb4；发布SOURCE 147a1cfcde249bba2208d41a3f565f0ab95621ae、结项基 09952ed533324cf8ae290921dfb2151a3a465298。完成：本变更原已勾任务逐条核对并保持原完成层次（与r66清账逐条原文/状态比对零漂移），可取证据见 docs/reviews/r67-closeout-20261127/TABLE.md；本次A运维结项复核 138ced6f77997cd122cb4836915435352f4b51d9 通过（r67现网SafetyHold＋㊿-补195裁定五MANUAL_ACCEPT，非SWITCH_PASS，不构成本变更专项业务验收）。阻塞/未完成：T-03/05/08真实提供方ACL/双端评论与隔离MR独立QA未齐；当前stub不算接通。 下一步：组长/业主/独立QA按原缺口另排，未获新增业务验收不改勾、不归档；不执行方案甲第4～7步。


## r691b 结项交接（2026-12-01）

coder56solzzc；发布基 acc84f98cf1f871acfc36e48196573d6d8ef9a0f。完成：逐项复核，已勾项所附Git坐标可cat-file读取。阻塞/保留：保留未归档；未完成：T-03,T-05,T-08。下一步：由组长或原任务owner落实上列未完成项，取得真实证据后再勾；本次不归档。

## r70/r70.1 结项清账交接（2026-12-03）

coder56solzzc；合并提交 5fd5f9b69f914e56af52dd35ce07390080c1b0dc。完成：逐任务与不可变证据对照，既有历史记录不删。 阻塞/保留：尚未完成 T-03 按已决R1-PM01 A核R1-A01～04，写回匹配语义/规则schema与合并方式、负责人/ACL、两种提供方diff/评论/合并接口与凭据管理位置；核派单后变化并strict，未知前不实施或开启评论。 【乙；交接：真实 GitHub/工蜂 ACL、审阅/评论/合并接口及凭据位置未核；由 prodops/提供方负责人补事实后更新规格。】；T-05 实现R1-003/004提供方和双端投递；验证各S01/S02的GitHub/工蜂、越权/撤权/缺scope、错误坐标、部分失败、查回去重、无源码/秘密外发，记录实际接口及secret位置。 【乙；交接：GitHub 与工蜂仍为 ErrUnavailable stub，真实权限及双端投递未接；由实现席按提供方事实接线并独立验证。】；T-08 按全部R1场景及其格逐一记PASS/FAIL/未执行/不适用和证据，重点用隔离MR实测双端而非仅mock；QA执行独立验收，获预发授权后才验证环境并另申GO。 【乙；交接：缺真实隔离 MR 双端验收与独立 QA；由 QA 用真实受控仓库完成，获得授权后再申预发GO。】。下一步：组长协调原 owner/外部验收取得真实证据后再勾，本次不归档。

## r71 结项清账交接（2026-12-04）

k31t2075.zzc；发布候选 29657998e3a69abebd4da691dea9455948b5aa39，上一结项 1e94a7837bb75c6a86e7e8acbd201268aea80474。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移，既有完成与失败读数不改写。阻塞/保留：仍未完成 T-03, T-05, T-08，原交接所列真实验收、独立复核、外部事实或授权缺口不因 r71 整体上线自动闭合。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不执行方案甲第4～7步。

## r72 结项清账交接（2026-12-06）

qwen38mvb4.zzc；r72 发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29，上一结项 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移，既有完成与失败读数不改写。阻塞/保留：仍未完成 T-03、T-05、T-08。真实 GitHub/工蜂 ACL、提供方接口与凭据位置未核，实现与隔离 MR 双端验收未完成。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r72 整体上线替代专项业务验收。

## r73 结项清账交接（2026-12-09）

qwen38mvb4.zzc；r73 发布提交 913cc1bef69e009391f74e288fa167d29e5f74aa，上一结项 80787f2dedbc8cae33e6ece9a673a65a193f09cd（r72）。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移（上一结项 r72 80787f2de 以来），既有完成与失败读数不改写。阻塞/保留：仍未完成 T-03、T-05、T-08。真实 GitHub/工蜂 ACL、提供方接口与凭据位置未核，实现与隔离 MR 双端验收未完成。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r73 整体上线替代专项业务验收。
