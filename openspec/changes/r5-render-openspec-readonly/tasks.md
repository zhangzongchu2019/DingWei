# Tasks

派单坐标使用仓库、变更 r5-render-openspec-readonly、T 编号及 commit；单一执行者 coder56solzzc.zzc。本轮已派 T-03～T-06；GitHub 事实 e8b14b69 已读取并回写，真实权限验收 T-07/T-08 另派。

## 1. 规格就绪

- [x] T-01 依据固定来源与现有代码建立最小基线/context、proposal、固定编号增量及设计；核代码路径与新旧能力差异，列齐 prodops 所需接口/权限。 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】
- [x] T-02 在锁定 CLI 与关闭遥测环境运行 strict 并冻结 Git 坐标；以校验 rc、固定 tip/tree 和交接记录验证交付。 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】

## 2. 依赖与决策冻结

- [x] T-03 等 prodops 的仓库标识、主体映射/ACL、ref→commit、tree/blob、限流与凭据管理位置事实；落实已批 R5-PM01～04（首月管理员维护按提供方主体绑定，逐主体核权），写回 R5-A01～06、design/context，核对派单后规格变化并 strict 通过。接口和权限未核前不得进入 T-04。 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】

## 3. 读取与安全实现（本轮已授权）

- [x] T-04 按 CSR-001/003/004 实现受控仓库的固定版本只读适配、逐主体权限检查和路径/tree 类型校验；同步越权/撤权/服务中断/混淆路径/重定向/跨仓缓存测试，确认不能用服务凭据代替用户权限，并写回实际接口映射与 secret 管理位置。 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】
- [x] T-05 按 CSR-002/005 实现独立安全呈现策略；同步 HTML/属性/scheme/代码围栏与图片请求浏览器用例，确认恶意片段不执行且渲染/滚动无图片网络请求；回归公共渲染器其它页面并更新文档。 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】
- [x] T-06 按 CSR-001/006/007 实现可见坐标、同 commit 文档导航、原文编号与只读 tasks，以及已批 2 MiB 单文件限额和待核分页/超时失败反馈；同步 70 KB（另以 70 KiB 验证更强下界） 完整读取、末尾标记、恰好 2 MiB 完整/超出 1 字节拒绝与已批文案及来源链接、context.md 源码外链不代抓、各失败与无写请求测试，不把 archive/全勾选显示为验收或发布，并更新 context 中配置名称。 【r691b完成证据：docs/reviews/r66-closeout-20261126/TABLE.md @ bce1e1ee2eba1dfd9a003d5886ebab37a78f1956 】

## 4. 集成与证据

- [ ] T-07 按 CSR-S001～015 逐场景记录 PASS/FAIL/未执行/不适用和证据位置，复跑受影响门与 strict；用真实受控仓库托管提供方测试仓/获权与失权主体验证，模拟适配器通过不能冒充真实权限继承验收。 【乙；交接：缺真实受控 Git 托管测试仓及获权/失权主体完整CSR矩阵；由 QA 与提供方负责人补真实权限验证。】
- [ ] T-08 获预发授权后复核浏览器网络记录、API 访问审计、凭据不出服务端和固定坐标阅读；冻结干净提交交独立审阅。未获 GO 不部署，未获真实测试权限不做线上探测。 【乙；交接：缺获授权预发的网络/审计/凭据路径验收；由业主授权后 prodops 与独立审阅者执行。】

## Workflow follow-up

- 审过再按固定 commit 开实现；R6～R10 独立变更，不在此 tasks 中当作已完成。archive 不代表发布。

OpenSpec status 的 planningComplete/isComplete 只说明规划文件齐备，不代表实现、场景执行、业务验收或发布完成。

## 交接记录

- 2026-11-01T01:19:55Z · coder56solzzc.zzc · commit 518d46f61771de06db5832cce99bfc9a29330579
  - 完成：T-01、T-02；基于 a8bb5e5847884b62ba01f6f48fbce3772e2d8b04 与固定来源 c2d9c9fdd0416828739f7042d2ceb9bc71f603c6 形成规格；OpenSpec 1.16.0 / Node 22.23.1 / OPENSPEC_TELEMETRY=0，`openspec validate --all --strict --no-interactive` rc=0，2 个基线与 2 个变更全部通过、零 issue。首次 R11 校验发现场景标题身份不匹配，保留原完整标题后重验通过；config 仅补引号恢复原规格规则。
  - 阻塞：prodops 的 R5-A01～06 接口/权限事实、R5-PM01～04 与组长独立审阅；场景仍未执行，T-03～08 均未开始；不得从 CLI planningComplete/isComplete 推断业务完成。
  - 下一步：按交件 tip 冻结审阅；先完成 T-03 并回写未决项，再由组长另派实施。当前段只新增本交接记录，未改上述内容 commit 的规格正文；最终冻结 SHA/tree 以承载本记录的提交为准。

## 本轮 PM 回写

业主 2026-11-01T02:23:43Z 答复与 02:3xZ 补充已纳入，R5-PM01～04 已决；旧交接记录的 PM 待批为当时状态。R5/R6/R10 共享读取契约按仓库托管提供方抽象；T-03～08 仍未完成，接口/权限事实及实现/产品验证待后续派单。

## T-03～T-06 本轮交件

- 本轮按派单从 3fd26ba6 新分支 opus50tc2k/r5-impl，普通 merge 68c178a5 得 a7c24704；产品实现 a118455e，安全测试补充 0e62fcbd。最终交件 tip/tree 见同分支 docs/reviews/r5-readonly/REPORT.md 的证据和交件消息（最终文档提交只增交件记录）。
- prodops e8b14b69 事实与缺口已回写 proposal R5-A01～06、design/context；OpenSpec strict 12/12 rc0。GitHub 适配器、管理员绑定表/API、默认关闭、新只读安全页面和 2 MiB 边界已实现。真实凭据、绑定均未读取或创建。
- run-build-tests rc0；完整 m8 与 workpulse 包通过；完整 store 首轮发现 0070 补账缺口，修复后整包 rc0，旧失败保留。新浏览器最终定向 19 检查通过（全套时 18 检查通过）；40 项防护变异均为断言转红。
- 全浏览器 26 套 24 rc0，aggregate rc2：旧 renderer_0206_file_render 与 renderer_flood_stress 对应已独立冻结的 browser-baseline-fix，未在本分支重复修改；详情与原日志见交件报告。不把全门禁写成全绿，r46 集成须带该独立子片。
- T-07/T-08 未执行：模拟测试不等于真实平台权限验收；令牌完整 scope、工蜂专用只读凭据与真实 Console/GitHub 绑定仍是后续事实缺口。未部署、重启或启用功能。

## S-R5-CRED-SYSTEMD 交接（2026-11-01T18:23:19+00:00）

- coder56solzzc.zzc 单写，分支 opus50tc2k/r5-cred-systemd，基于 r46 2af469dd；代码与测试提交 85beea907d7511206d08bb7c33a1fd22139189f9（tree a087b9b9a573547a133c53ec7f1902070c25a925）。仅 credential() 安全判定兼容精确 CREDENTIALS_DIRECTORY，外部路径维持 0077；其余读取/授权/开关逻辑不动。
- 完成：六格必测及额外边界/轮换均通过；13 目标变异均断言红，恢复 0077 令 0440 正格红。PG strict 下 specread 96 pass、m8 1206 pass/36 skip/0 fail；跳过名与条件见 docs/reviews/r5-cred-systemd/SKIPS.md。run-build-tests rc0（lock venv、剥继承变量），两个 profile 各 1092，Python27/shell2；OpenSpec strict 12/12 rc0。完整摘要与原始本地日志位置见同目录 REPORT.md、JSON。
- 阻塞/限制：本单只用临时目录和合成内容，没有真实 PAT/ACL 或 root:root、UID 991 的修复后实测；不能把单测认作预发验收。T-07/T-08 原状态不由本单改变。
- 下一步：证据提交后仅推工蜂并核远端 tip，冻结交组长独立审阅；等待另发预发复测令。不部署、不动 r46 或其它冻结分支。最终 tip/tree 以承载本记录的提交及交件消息为准。

### 本次清账交接（2026-11-08）
- T-07：缺真实受控 Git 托管测试仓及获权/失权主体完整CSR矩阵；由 QA 与提供方负责人补真实权限验证。 证据边界：docs/reviews/r5-readonly/REPORT.md @ 7f63b3805e5e741db073120dd648fd8be541ebc5。
- T-08：缺获授权预发的网络/审计/凭据路径验收；由业主授权后 prodops 与独立审阅者执行。 证据边界：docs/reviews/r5-readonly/REPORT.md @ 7f63b3805e5e741db073120dd648fd8be541ebc5。


## r63清账交接（2026-11-23）

- 执行者coder56solzzc.zzc，发布源 eb1d47a6b79e6ab2f8775e26a18855d411e68fc3；当前清账commit以本分支Git为准，不自引用。
- 完成：逐项核对本文件勾选与源对象，原已勾项保持原完成层次；本次补勾 无。证据：eb1d47a6b79e6ab2f8775e26a18855d411e68fc3:openspec/changes/r5-render-openspec-readonly/tasks.md。
- 阻塞／未完成：T-07真实托管仓获权/失权主体CSR矩阵、T-08授权预发网络/审计/凭据路径验收未齐。
- 下一步：保留本change，按上述责任补证后复核，不归档。

## r64a清账交接（2026-11-24）

- 执行者coder56solzzc.zzc；发布Hub源81b52f2f、热修源57c3e86700ec3faba706b4e658c12ab235a9c80f；本次清账commit以本分支Git为准，不自引用。
- 完成：逐条核本文件任务；原已勾项保持其实现/设计/自测层次。已完成项 T-01, T-02, T-03, T-04, T-05, T-06 的证据：docs/reviews/r63-closeout-20261123/REPORT.md @ 2c16b482f210a4a454032aff9353a113cf5510fc。历史项沿用r63逐条核收坐标，不据本次上线冒称补齐真实提供方验收。
- 本次补勾：无。
- 阻塞／未完成：T-07 按 CSR-S001～015 逐场景记录 PASS/FAIL/未执行/不适用和证据位置，复跑受影响门与 strict；用真实受控仓库托管提供方测试仓/获权与失权主体验证，模拟适配器通过不能冒充真实权限继承验收。 【乙；交接：缺真实受控 Git 托管测试仓及获权/失权主体完整CSR矩阵；由 QA 与提供方负责人补真实权限验证。】；T-08 获预发授权后复核浏览器网络记录、API 访问审计、凭据不出服务端和固定坐标阅读；冻结干净提交交独立审阅。未获 GO 不部署，未获真实测试权限不做线上探测。 【乙；交接：缺获授权预发的网络/审计/凭据路径验收；由业主授权后 prodops 与独立审阅者执行。】
- 下一步：保留本change与未勾项，待责任方补证后再复核；本次不归档。

## r64b清账交接（2026-11-25）

- 执行者coder56solzzc.zzc；发布源434e151837100ff262ccfa994677940f6bafb2da，清账基62a75ebc；当前承载commit由交件回执给出。
- 完成：逐条核8项，补勾无；其余原已勾保持原实现/设计/自测层次，不据上线扩大为真实QA。
- 可取证据：docs/reviews/r64a-closeout-20261124/TABLE.md @ 5e7bd343d2766ea08ef5d9a6803d8dd04e6abb82。
- 未完成/边界：真实仓库获权/失权主体CSR矩阵、授权预发网络/审计验收未齐。
- 下一步：保留此change与未勾项，由上述责任方补证后复核；本次不归档。


## r64c清账交接（2026-11-25）

- 执行者coder56solzzc.zzc；发布源21952da1ea9401c0ff8697dda4a2870953170fe9，清账基5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7。
- 完成：逐条复核8项；原已勾保持原层次，本次不新增完成勾选。可取证据：docs/reviews/r64b-closeout-20261125/TABLE.md @ 642815479a346a41c48d9b68da08e689ed675cbc。
- 未完成/边界：T-07真实仓库获权/失权主体CSR矩阵与T-08授权预发网络/审计验收未齐。
- 下一步：保留change与未勾项，由所列责任方补证再复核；本次不归档，不新增真实环境/部署授权。

## S-R65-CLOSEOUT 交接（2026-11-25，coder56solzzc）

- 已核：逐条原任务与Git坐标见本次docs/reviews/r65-closeout-20261125/TABLE.md；原证据 docs/reviews/r64c-closeout-20261125/TABLE.md @ adbd9451bc8104761832db27f4e775536c41cb12。不改原实现/设计/自测勾选层次。
- 完成：r65源码48a4affa的运维结项证据已只读核验；本变更不因通用发布而自动取得专项业务验收。
- 阻塞／下一步：T-07真实仓库获权/失权主体CSR矩阵与T-08授权预发网络/审计验收未齐。


## S-R66-CLOSEOUT 交接

2026-11-26 coder56solzzc；发布SOURCE 22887ead7f0a0ebe3721e6e5204291bb8bf94a6e、结项基 71f8a18d6995c379d067ac8d7468a7eb901ecd4c。完成：本变更原已勾任务逐条核对并保持原完成层次，可取证据见 docs/reviews/r66-closeout-20261126/TABLE.md；本次A运维复核 37908bed4504c49f5932633ea3629fe3e4d0d4f4 通过。阻塞/未完成：T-07真实仓库获权/失权主体CSR矩阵与T-08授权预发网络/审计验收未齐。 下一步：组长/业主/独立QA按原缺口另排，未获新增业务验收不改勾、不归档；不执行方案甲第4～7步。


## S-R67-CLOSEOUT 交接

2026-11-27 qwen38mvb4；发布SOURCE 147a1cfcde249bba2208d41a3f565f0ab95621ae、结项基 09952ed533324cf8ae290921dfb2151a3a465298。完成：本变更原已勾任务逐条核对并保持原完成层次（与r66清账逐条原文/状态比对零漂移），可取证据见 docs/reviews/r67-closeout-20261127/TABLE.md；本次A运维结项复核 138ced6f77997cd122cb4836915435352f4b51d9 通过（r67现网SafetyHold＋㊿-补195裁定五MANUAL_ACCEPT，非SWITCH_PASS，不构成本变更专项业务验收）。阻塞/未完成：T-07真实仓库获权/失权主体CSR矩阵与T-08授权预发网络/审计验收未齐。 下一步：组长/业主/独立QA按原缺口另排，未获新增业务验收不改勾、不归档；不执行方案甲第4～7步。


## r691b 结项交接（2026-12-01）

coder56solzzc；发布基 acc84f98cf1f871acfc36e48196573d6d8ef9a0f。完成：逐项复核，已勾项所附Git坐标可cat-file读取。阻塞/保留：保留未归档；未完成：T-07,T-08。下一步：由组长或原任务owner落实上列未完成项，取得真实证据后再勾；本次不归档。

## r70/r70.1 结项清账交接（2026-12-03）

coder56solzzc；合并提交 5fd5f9b69f914e56af52dd35ce07390080c1b0dc。完成：逐任务与不可变证据对照，既有历史记录不删。 阻塞/保留：尚未完成 T-07 按 CSR-S001～015 逐场景记录 PASS/FAIL/未执行/不适用和证据位置，复跑受影响门与 strict；用真实受控仓库托管提供方测试仓/获权与失权主体验证，模拟适配器通过不能冒充真实权限继承验收。 【乙；交接：缺真实受控 Git 托管测试仓及获权/失权主体完整CSR矩阵；由 QA 与提供方负责人补真实权限验证。】；T-08 获预发授权后复核浏览器网络记录、API 访问审计、凭据不出服务端和固定坐标阅读；冻结干净提交交独立审阅。未获 GO 不部署，未获真实测试权限不做线上探测。 【乙；交接：缺获授权预发的网络/审计/凭据路径验收；由业主授权后 prodops 与独立审阅者执行。】。下一步：组长协调原 owner/外部验收取得真实证据后再勾，本次不归档。

## r71 结项清账交接（2026-12-04）

k31t2075.zzc；发布候选 29657998e3a69abebd4da691dea9455948b5aa39，上一结项 1e94a7837bb75c6a86e7e8acbd201268aea80474。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移，既有完成与失败读数不改写。阻塞/保留：仍未完成 T-07, T-08，原交接所列真实验收、独立复核、外部事实或授权缺口不因 r71 整体上线自动闭合。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不执行方案甲第4～7步。

## r72 结项清账交接（2026-12-06）

qwen38mvb4.zzc；r72 发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29，上一结项 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移，既有完成与失败读数不改写。阻塞/保留：仍未完成 T-07、T-08。T-07/T-08 真实受控 Git 托管提供方全场景矩阵与预发授权未完成。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r72 整体上线替代专项业务验收。

## r73 结项清账交接（2026-12-09）

qwen38mvb4.zzc；r73 发布提交 913cc1bef69e009391f74e288fa167d29e5f74aa，上一结项 80787f2dedbc8cae33e6ece9a673a65a193f09cd（r72）。完成：与上一结项逐任务比较，原 tasks 及证据坐标零漂移（上一结项 r72 80787f2de 以来），既有完成与失败读数不改写。阻塞/保留：仍未完成 T-07、T-08。T-07/T-08 真实受控 Git 托管提供方全场景矩阵与预发授权未完成。下一步：由原任务 owner 与组长按原交接补证后再勾；本次不归档，不以 r73 整体上线替代专项业务验收。
