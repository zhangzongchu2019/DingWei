# 实施设计（对齐冻结设计，不另起架构）

## 1. 权威与对齐原则

架构权威是冻结设计 openspec/changes/kb-phase1/design.md（commit 2e8f6561，§1～15）：数据流、Ref/路径白名单、强类型 Meta、三类锚、授权 selector、Console、入站安全、审计、实测责任、验收刀、兼容与运维风险均以冻结件为准。本件只记录实施期的对齐增量与复用映射，不重写冻结架构；冻结分支不改写。范围权威是 K4 正式一期清单（b5e31412，本席复核 PASS c2ff6982）；批次/决策/请示的完整文本见 docs/design/kb-phase1-impl/PLAN.md。

规格增量沿用冻结编号 KB-001～004、KB-006～008（编号永不修改），场景逐字沿用，仅一处明示适配：KB-006 场景一 THEN 的「页面与 Agent 使用同一授权策略」改为「页面与只读 HTTP 面使用同一授权策略」。原因是 KB-005（helper 两工具）按 D-7 建议延后另单，本 change 无法验收 Agent 分面；待 KB-005 变更落地时以 MODIFIED 增量恢复 Agent 一致性表述。其余场景与冻结件逐字相同。

主规格 openspec/specs/knowledge-base/ 按仓内先例在结项归档时建立（Purpose 改写为实际用途＋context.md）；本 change 期只携带增量与 change 内 context.md。PoC 变更使用 knowledge-base-poc／kb-poc-demo／kb-poc-bundle 能力名，与本能力不冲突。

## 2. K4 清单 ↔ 批次 ↔ Requirement 映射

| K4 条目 | 人日 | 批次 | Requirement |
|---|---:|---|---|
| 必做 1 FSGrep 关闭或改造 | 2～4 | B1 | KB-004／KB-007／KB-008（旧面旁路关闭） |
| 必做 2 真实四 ref | 3～5 | B2 | KB-001／KB-003 |
| 必做 3 真实授权映射 | 4～7 | B3 | KB-004 |
| 必做 4 Console 正式页 | 3～6 | B4 | KB-006 |
| 必做 5 部署配置 | 3～5 | B6 | KB-001（suspect 不读）／KB-008（审计位置） |
| 配套 6 可信 Meta 与内容准入 | 2～4 | B5 | KB-002／KB-007 |
| 配套 7 正式审计与观测 | 2～4 | B5 | KB-008 |
| 配套 8 容量/质量及独立验收 | 3～6 | B6 | 全部七条＋冻结 §13 刀 |
| O-1 canonical 离线 PG 参数 | 0.5～1 | B1 | 门工具修复，无产品 Requirement |
| PoC 基座并入 | 0.5～1 | B1 | 复用基座，无新增 Requirement |
| O-2 guide_staging 预存红 | 已并入 | B0 | DEF-GUIDE 修复 27efefd5（merge 94652d322） |

KB-005／冻结 T-05（4～9 人日）不在本 change（D-7）。D-10 文件服务收口为独立外部依赖，只引用交付坐标与启用状态。

## 3. PoC 复用映射（b5e31412）

- internal/kbpoc/interfaces.go：LocalGitReader／ContentGate／GenerationBuilder 缝 → B2 真实镜像采集适配、B5 内容 gate 接真实词表。
- internal/kbpoc/local_git.go＋generation.go：只读 Git 遍历与整代原子换代 → B2 直接复用，补真实体量限额与失败不覆盖旧代。
- internal/kbpoc/metadata.go：强类型 Meta 与缺项拒 → B5 接可信源生成。
- internal/kbpoc/policy.go：selector 先过滤后检索 → B3 接 NP 真实主体映射。
- internal/kbpoc/provider.go＋audit_datad.go：KBProvider 面与审计缝 → B1 替换旧 FSGrep 面、B5 以返回错误的审计 adapter 替换 datad void audit（main server.go:120-130）。
- internal/kbpoc/sandbox_policy.go：路径/类型限制 → B2 白名单与 raw 排除。
- internal/kbpocdemo：隔离 loopback 演示，不入生产；合成身份切换器不入生产（B4 负测证明）。
- tools/kb-poc：run-k4-bundle／run-k2-pg／run-k3-browser／test-k*-mutations／k3-browser-regression → 各批门与刀的基座；新 Console 回归另登记 runner，旧全量 runner 不改。

## 4. 旧面关闭与改造（B1）

main 旧面坐标：internal/datad/kb.go（FSGrepProvider 全目录枚举后计分，无文档授权）；server.go:81-82（POST /v1/kb/query、/v1/kb/ingest）；server.go:120-130（void audit，fail-open）。按冻结 §14：旧 ingest 在改造完成前 MUST 关闭；旧 query 关闭或接入同一授权/审计，全量盘点调用者，关闭负测必红（不能全库读后再过滤、不能旁路 ingest）。审计替换在 B5 完成前，旧面不得以「已接新引擎」名义保留 fail-open 路径。

## 5. O-1 门工具修复（B1）

坐标：tools/kb-poc/run-k4-bundle.py:85（--pg-cache 仅作用专用 pg 段）、:107（私有 HOME）、:138（canonical 段 sh scripts/run-build-tests.sh 无缓存参数）。修复：新增 --canonical-pg-cache（或 PGTEST_BIN 继承）把离线 PG 参数传入 canonical 段，README-K4 写明用法；不改 canonical 门本身的判据与计数。撤修刀：去掉该参数传递后离线环境 canonical 段必红在 PG 可用性断言。

## 6. 授权与错误语义（B3/B4，复用不新起）

- 授权复用 internal/specread AuthorizeRead 模式与 internal/m8/console_openspec_read.go:73/95/104（platformPrincipal＋no-store）；不改其行为。
- 拒绝统一 NOT_FOUND_OR_HIDDEN（KB-004）；Console 错误映射复用 specReadError 的 timeout/forbidden/invalid/notfound/large/limit（KB-006），KB 无权仍统一 NOT_FOUND_OR_HIDDEN。
- 状态仅 active／suspect（KB-002）；拒收反馈仅 rule_id／category／policy_version（KB-007）。本件不引入新错误码、新状态或新接口；如有新增须先补 Requirement。
- cursor 绑定主体/企业/查询/scope/policy version/ref generation/排序位置（KB-004）；fetch 逐次重新授权。

## 7. 门与验收口径

每批：隔离 venv、env -i 剥继承 SH_/DINGWEI_、私有 HOME、短 TMPDIR、先 df；Go 整包 HUB_TEST_PG_STRICT=1、普通用户前台、SKIP 逐名写原因；浏览器双引擎（Chromium＋WebKit）；openspec validate --all --strict（1.16.0 钉版，OPENSPEC_TELEMETRY=0）。撤修刀红在业务断言。每批交件后别席（建议 coder56）交叉复核，组长核收再进下一批。终验按冻结 §13 十一保护刀＋三拒收反馈刀；不把 PoC 门读数折算为生产验收。沿用边界：K3 O-2 止于浏览器存储 API 层、O-3 四个自然改写漏召回，一期不宣称补齐（D-8）。

## 8. 部署与授权边界（B6）

冻结服务组件、目录属主/权限、索引/审计位置、预算/保留期、开关、健康检查与回退由 prodops 协同落运行手册；预发启用需组长核准（D-5），生产另获业主明确授权。失败旧代 suspect 不读、可信重建恢复、不用缓存掩盖源不可用；采集临时区/索引/审计容量有界并纳入既有清理；一期不做跨区复制。凡新增凭据、外部服务或现网步骤先列 PLAN §4 请示，不自行开通；未获批不以降低授权/安全/审计要求换取进度（冻结 §14）。
