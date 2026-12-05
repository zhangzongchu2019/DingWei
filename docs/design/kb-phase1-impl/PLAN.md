# 知识库一期实施计划（S-KB-PHASE1）

- 派单：S-KB-PHASE1（request_id dw-dlv_fb446cbd66ef1ca6eb301fc27e6a4d58）；业主裁定 ㊿-补248 第②条（rulings 986fbf9e，现 tip 13ae82ca）。
- 承办：qwen38mvb4.zzc；分支 qwen38mvb4/kb-phase1-20261203；基线 main 1d5941bc（㊿-补249 快进，镜像 SYNC_OK）。
- 本件性质：实施计划（先核准后按批实施）。凡需新增凭据、外部服务或现网部署的步骤均在 §4 单列请示，不自行开通。
- 已做：DEF-GUIDE-STAGING-001 修复 27efefd5 已并入（merge 94652d322，无冲突；O-2 guide_staging 预存红解决）；openspec 变更记录 kb-phase1-impl 已建。

## 0. 权威输入与坐标

| 输入 | 坐标 | 用途 |
|---|---|---|
| 业主裁定 | rulings 13ae82ca docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md ㊿-补248② | 一期启动；范围＝K4 清单；检索含 rulings 与 runbooks |
| K4 正式一期清单 | b5e31412 docs/reviews/kb-poc-k4-20261202/FORMAL-PHASE1-CHECKLIST.md | 本单范围权威（必做 5＋配套 3）；本席复核 PASS c2ff6982 |
| 一期冻结设计 | 2e8f6561 openspec/changes/kb-phase1/（design/proposal/specs/tasks） | 架构与八条 Requirement 权威；不改写冻结分支 |
| PoC 开工对齐 | b5e31412 docs/design/KB-POC-KICKOFF-20261126.md | 旧面事实、helper 少升级、D-K1-01、PoC 边界 |
| PoC 代码 | b5e31412 internal/kbpoc（引擎）＋internal/kbpocdemo（隔离演示）＋tools/kb-poc（门/刀/回归） | 复用基座；K1～K4 复核全 PASS |
| 整合调研 | 12f5214b docs/reviews/kb-integration-survey/SURVEY.md §十一/十二 | 原总体估算 35～86 人日（K4 清单不替代它） |
| 阅读导引 | rulings docs/rulings/READING-GUIDE-REGION-KB-20261119.md | D-07/D-11/D-12 已裁口径 |
| 旧 KB 面 | main internal/datad/kb.go（FSGrepProvider 全目录枚举后计分）；server.go:81-82（POST /v1/kb/query、/v1/kb/ingest）；server.go:120-130（void audit，fail-open） | 必做项 1 关闭/改造对象 |
| 授权复用面 | internal/specread（AuthorizeRead 模式）；internal/m8/console_openspec_read.go:73/95/104（platformPrincipal＋no-store） | 必做项 3/4 复用 |
| O-1 坐标 | b5e31412 tools/kb-poc/run-k4-bundle.py:85（--pg-cache 仅专用 pg 段）、:107（私有 HOME）、:138（canonical 段无缓存参数） | K4 O-1 离线参数缺口 |

## 1. 范围与人日

- 范围＝K4 清单必做项（15～27 人日）＋配套项（7～14 人日），合计 22～41；另加 O-1 入口修复（0.5～1）、PoC 基座并入（0.5～1）、计划/openspec 记录（0.5～1）≈ 23.5～44 人日。清单明言条目可重叠、不能直接相加作上线承诺；低值不是承诺。
- 检索范围按业主决定含 rulings 与 runbooks：rulings ref docs/rulings/**＋tasks/v0.1-B runbooks/**（D-07 已裁）；main/preprod 路径白名单按冻结设计 §4；docs/runbooks 别名问题（D-K1-01）列决策 D-3。
- 不在本单范围：helper 两个只读工具 dw_kb_search/dw_kb_fetch（冻结设计 KB-005/T-05，4～9 人日）——K4 清单未列，开工件按 ㊿-补163 helper 少升级原则把入口交付交组长另裁（决策 D-7）；导出/推送（后期公开子集）；多企业/多租户/区域隔离（PM-KB-03）；PG 正式存储迁移（依赖 SP7a/P4-A，另期）；语义检索（现阶段仅子串，增加另提方案）。
- 沿用边界（不据此扩实现）：K3 O-2 缓存核查止于浏览器存储 API 层，未做磁盘/OS 取证；K3 O-3 四个自然改写仍漏召回（仅子串检索）。列为容量/质量验收的可选深度项（决策 D-8），一期不宣称已补齐。
- D-10 文件服务非源码扩展名收口为独立依赖，本 change 只引用其交付坐标与启用状态，不代做、不计人日。

## 2. 批次拆分

每批交付物均含：代码/文档、用例与撤修刀（红在业务断言）、证据与 SHA256SUMS、门日志。门通用口径：隔离 venv、env -i 剥继承 SH_/DINGWEI_、私有 HOME、短 TMPDIR、先 df；Go 整包 HUB_TEST_PG_STRICT=1、普通用户前台、SKIP 逐名写原因；浏览器双引擎（Chromium＋WebKit）；openspec validate --all --strict。每批交件后由别席（建议 coder56）交叉复核，组长核收再进下一批。

### B0 准备（已做，0.5～1 人日）
- 基线 main 1d5941bc；并入 DEF-GUIDE 修复 27efefd5（merge 94652d322，干净）；建 openspec/changes/kb-phase1-impl；本计划。
- 门（实读）：openspec validate --all --strict 89/89 绿（1.16.0 钉版，隔离环境）。guide_staging 抽跑：claude profile 25/25 绿；codex profile 全套件 24/25，红格为 test_claude_stream_json_user_frame_boundary_counts_zero_one_two（2 秒界超时）；单格连跑 5 次 3 绿 2 红（宿主 loadavg≈10）。
- 🔵 O-B0-1（新登记残余，非并入回归）：红格机制已定位——首条业务投递完成后，负载把时序推过 transport-unknown 窗口，恢复线程触发；夹具的 _build_driver mock 仅在构造期生效，恢复重建的替换驱动不带夹具钩子（原夹具 FakeProc 缺 kill 致恢复 AttributeError→FIFO 隔离；scratch 补 kill/terminate/wait 后恢复「成功」但替换驱动仍无钩子→SECOND 投递 failed→2 秒超时，5 次仍 2 红，证明补 kill 不充分）。test_guide_staging.py 与 helper 产品代码对 27efefd5/c73fcac7 逐字节相同（git diff 空）⇒ 该负载敏感夹具隔离缺口预存于 DEF-GUIDE 候选本身，本席复核期 20 连绿未触发该窗口。最小修复方向（test-only，另派小单由组长定）：把 _build_driver patch 生命周期延至 helper 全程使恢复重建同一夹具驱动，并补全 FakeProc 进程 API；或在夹具内钉住 transport-unknown 触发窗口。B1 整门若未获该修复，须把此格按具名已知红记录（负载条件＋机制），不得静默 SKIP。
- 依赖：无。风险：O-B0-1 负载敏感残余（见上）；B1 整门口径需组长对该格处置裁定。

### B1 PoC 基座并入＋旧面关闭/改造＋O-1（必做项 1，2～4；＋并入 0.5～1＋O-1 0.5～1）
- 并入 b5e31412（试合 merge-tree rc0 干净，树 97dcf981；纯新增 244 件含 internal/kbpoc、internal/kbpocdemo、tools/kb-poc、openspec/changes/kb-poc-k1..k4、docs 证据）。保留 K1～K4 已复核出处；若组长倾向只取代码子集（决策 D-1），改按代码目录提取＋出处注记。
- 盘点 internal/datad/kb.go 与旧 query/ingest 全部调用者（含测试与脚本），出清单。
- 关闭或改造旧面：按冻结设计 §14，旧 POST /v1/kb/ingest 改造完成前 MUST 关闭；旧无授权 query 不得继续作旁路。方案：datad KBProvider 接 kbpoc 受权 provider（先过滤后检索），或旧端点在独立 KB 开关下置 501/关闭；保留接口可测边界。
- O-1 修复：run-k4-bundle.py canonical 段补与专用 pg 段同源的缓存参数（--canonical-pg-cache 或允许 PGTEST_BIN 继承），README 同步；离线宿主无需人工符号链接即可整门绿。
- 交付物：并入提交、旧面调用者清单、关闭/改造代码＋负测（旧旁路必红）、O-1 入口修复＋离线复跑证据。
- 门：datad＋kbpoc 包测试（PG strict 适用包）、run-build-tests 整门（guide_staging 修复后双 profile 应全绿）、openspec strict（含 kb-poc-k1..k4）、旧面关闭刀。
- 依赖：D-1（并入方式）。风险：PoC openspec 记录与 main 归档口径需过 strict（K4 已验，预期过）；旧面调用者遗漏（盘点兜底）。

### B2 真实四 ref＋可信只读镜像（必做项 2，3～5）
- 批准真实仓库 ID 与 main/preprod/review/opus50tc2k/rulings/tasks/v0.1-B 固定 commit（决策 D-2，组长批）。
- 独立可信只读镜像（本机 bare 克隆，复用 kbpoc local_git.go LocalGitReader 缝＋generation.go 整代原子换代）；对象完整性、路径/类型限制（冻结设计 §4＋D-3）、增量整代替换、资源预算；运行中不凭服务账户偷 fetch。
- 路径白名单：main/preprod openspec/**、docs/*.md、docs/design*/**、runbooks/**/*.md、docs/reviews 三件降档；rulings 加 docs/rulings/**（裁定按编号分块）；tasks/v0.1-B 仅 runbooks/** 获准 Markdown；raw 任意深度排除。
- prodops 只读前置核（C1 datad 是否运行、C2 DATAD_KB_DIR 与目录件数、C5 既有检索进程）——经组长转 prodops，不读秘密值、不改现网（§4 请示）。
- 实测真实体量：文件/候选/拒绝数、字节/时间/RSS，定正式限额（冻结设计 §12）；分块参数已知答案样本实测。
- 交付物：镜像与采集器代码、四 ref 钉值清单、体量实测报告、换代/失败不覆盖旧代测试。
- 门：采集与换代测试、ref 白名单/raw 排除刀、真实规模重建读数；suspect 旧代不冒充当前。
- 依赖：D-2/D-3；C1/C2/C5；镜像磁盘预算（§4）。风险：真实体量超预期（先实测再定限额）；ref 前进重建频率（PM-KB-01，决策 D-6）。

### B3 真实授权映射（必做项 3，4～7）
- NP 真实会话→稳定主体/企业/权限域；R5/SP3 或经批准的授权来源与可信 owner 映射（复用 specread AuthorizeRead 模式＋console platformPrincipal；kbpoc policy.go selector 缝）。先读码确认 NP 身份面暴露的稳定主体缝（本批首任务）。
- 先过滤后检索（企业边界键＋principal＋visibility 候选集先于枚举/计分）；统一 NOT_FOUND_OR_HIDDEN；逐次撤权/版本变化；cursor/fetch 绑定 principal/企业/查询/scope/policy version/ref generation/排序位置；拒浏览器自报身份与服务账号代用户。
- C4（R5 数字仓库 ID 指向，组长/prodops）、C6（SP3 是否重锚 SpecDoc v3.77，SP3 owner）前置核（§4 请示）。
- 交付物：授权映射代码、owner 词表映射、授权矩阵用例（角色/撤权/跨 ref）、负测（企业键错配、服务账号有权用户无权、计数/timing 侧信道）。
- 门：授权矩阵全绿；先过滤后检索/deny 统一错误/cursor 主体绑定/fetch 复核授权四刀必红在业务断言。
- 依赖：B2 真实数据；C4/C6；SP3 词表。风险：NP 主体缝不直接（读码先行，必要时经组长定授权来源）；一期单企业，enterprise 仅边界键。

### B4 Console 正式页（必做项 4，3～6）
- internal/m8 Console 增一个只读检索页：查询框、命中列表、详情（标题/ref/完整 commit/path/锚/active-suspect/索引时刻）；复用 R5 主体授权、specReadError timeout/forbidden/invalid/notfound/large/limit 映射（KB 无权仍统一 NOT_FOUND_OR_HIDDEN）、现有登录/CSP/Markdown 同步规则。
- 独立 KB 开关命名空间（避开 DW_OPENSPEC_*）；API/详情/个人结果 no-store、不进 SW/CacheStorage；不覆盖 PWA bootstrap、不退回旧 renderer。
- 保留 PoC k3-demo 的 XSS/方法守卫/未知拒绝；合成身份切换器不入生产；20 题之外补真实资料与角色测试。
- 交付物：Console 页＋只读 HTTP 面、开关、浏览器双引擎回归（新 runner 登记、旧全量 runner 不改）。
- 门：Chromium＋WebKit 双引擎；只读 Console/XSS/no-store 刀；无编辑/ingest/导出/推送入口证明。
- 依赖：B3 授权、B2 真实数据。风险：Console 既有 CSP/渲染契约（复用不新起 SSR）。

### B5 可信 Meta 准入＋正式审计（配套项 6＋7，2～4＋2～4）
- Meta 从可信源生成 owner/domain/type/state/version/anchors（kbpoc metadata.go）；缺项默认拒；D-11 三件与 raw 排除不为召回率放宽；部署锚不得代替有效证据；强类型替换 json.RawMessage（冻结设计 §5）。
- 内容级入站 §22.5（模式/词表/高熵，机器判形状人判实质，判不准按更高密级 fail-closed）；拒收反馈白名单仅 rule_id/category/policy_version，三禁（回显原值/命中串 digest/位置偏移长度）。
- 正式审计 fail-closed：KB 路径以返回错误的审计 adapter（kbpoc audit_datad.go 缝）替换 datad void audit（server.go:120-130）；成功读取在可靠审计后才返回正文；query_id/principal/企业/scope/ref-generation/授权后候选与命中计数/允许或拒绝与结构化理由/时刻；不记查询正文、命中正文、无权标题路径摘要、秘密匹配值、完整外部 URL query；审计失败拒绝读取。保留期与阅读角色按 PM-KB-04（决策 D-4，建议复用既有审计保留）。
- 交付物：Meta 准入＋内容 gate 代码、审计 adapter、负测（缺字段/错枚举/空 owner/未知锚/旧代；凭据形状/raw 任意深度/symlink/拒收不回显；审计不可用→拒读）。
- 门：Meta 必填/deploy 锚拒绝/入站 fail-closed/无权正文审计抑制/拒收反馈三禁刀；审计失败 fail-closed 用例。
- 依赖：B2 真实数据、B3 principal；D-4。风险：内容 gate 误拒（fail-closed 方向，白名单反馈可诊断）。

### B6 部署配置＋容量/质量＋独立验收（必做项 5＋配套项 8，3～5＋3～6）
- 冻结服务组件、目录属主/权限、索引/审计位置、预算/保留期、开关、健康检查与回退；prodops 按批准运行手册走预发/观察（🔴 预发启用与生产启用均另获授权，§4 请示，PM-KB-05 决策 D-5）。
- 失败旧代 suspect 不读、可信重建恢复、不用缓存掩盖源不可用；采集临时区/索引容量/审计容量有界并纳入既有清理；一期不做跨区复制。
- 容量/质量：真实四 ref 规模时延/RSS/限额与重建；真实已知答案、角色/撤权/跨 ref 矩阵、所有刀（冻结设计 §13 十一保护＋三拒收反馈刀）与预发验收。
- 独立复核由别席执行（T-09）：八条 Requirement（本单七条，KB-005 另单）、全场景、删保护变异、分面证据、D-10 外部依赖坐标、逐名 SKIP；作者自跑不替代复核。
- 交付物：部署配置与运行手册（prodops 协同）、容量报告、验收矩阵、独立复核件。
- 门：run-build-tests 整门＋8 包 PG strict＋浏览器双引擎＋openspec strict；独立复核 PASS；预发观察读数（授权后）。
- 依赖：B1～B5 全部；prodops；业主/组长授权（D-5）。风险：生产授权不在本单（预发先行）；真实规模容量（B2 实测兜底）。

## 3. 决策项请示（需组长/业主裁定，附建议）

| 号 | 项 | 选项 | 建议 |
|---|---|---|---|
| D-1 | PoC 基座并入方式 | 甲全量 merge b5e31412（试合干净）；乙只取代码子集＋出处注记 | 甲（保留 K1～K4 已复核出处，纯新增） |
| D-2 | 真实仓库 ID＋四 ref 初始固定 commit | 组长批 | 批准后 B2 钉值；ref 前进按新 tip 重建不混代 |
| D-3 | D-K1-01 docs/runbooks 别名范围 | 甲 main/preprod/rulings 的 docs/runbooks/**/*.md 纳入；乙仅根 runbooks/（tasks 板）＋冻结设计 §4 白名单 | 业主已裁「rulings 与 runbooks 纳入」，建议甲并请组长确认口径（冻结设计 §4 main/preprod 白名单原不含 docs/runbooks） |
| D-4 | PM-KB-04 审计保留期与阅读角色 | 复用既有审计保留；仅组长与获授权审计角色可读拒绝理由 | 复用既有，不新建审计库 |
| D-5 | PM-KB-05 预发/生产启用顺序 | 先独立复核→预发只读启用四 ref→生产另获业主明确授权 | 按此；本单不含生产授权 |
| D-6 | PM-KB-01 探测周期与重建失败告警阈值 | 甲 datad 内定时 ls-remote 探测；乙既有授权 webhook | 甲为基线（初始 60 秒＋三次有界重试由组长按资源实测定），乙可选加速 |
| D-7 | PM-KB-02 helper 两工具交付 | 甲读取契约审定后另派受控 helper 版本（冻结设计 KB-005/T-05，4～9 人日，独立过门）；乙一期仅 Console＋只读 HTTP 面，工具延后 | 乙（本单范围＝K4 清单，未列工具；按 ㊿-补163 少升级原则另派）；外部 mcpgw 不加 KB 工具 |
| D-8 | K3 O-2 浏览器磁盘/OS 取证 | 列为容量/质量验收可选深度项；一期不做 | 可选深度项，避免验收口径争议；一期不宣称补齐 |

前置实测请示（只读，经组长转相应责任方，不改现网、不读秘密值）：C1/C2/C5→prodops；C4→组长/prodops；C6→SP3 owner；Git 可执行件/四 ref 体量/资源→datad 接手席＋prodops；分块已知答案→datad 接手席＋复核人。D-10 交付坐标与启用状态→独立依赖方。

## 4. 新增外部服务/凭据/现网步骤请示（不自行开通）

- 一期核心零新组件：不新起知识库进程、不引外部检索组件/向量库/连接器开放接口（冻结设计 proposal/§3）。无新增外部服务、无新增凭据。
- 镜像磁盘预算：datad 宿主本机 bare 克隆四 ref 的磁盘配额，请 prodops 核定分配（资源请求，非新服务）。
- 只读前置核 C1/C2/C4/C5/C6：经组长转 prodops/SP3 owner，只读、不取值泄露、不含生产变更授权。
- 预发启用：prodops 按批准运行手册走预发/观察，需组长核准运行手册＋预发动作授权（D-5）。
- 生产启用：另获业主明确授权，不由本设计/本单自动触发（D-5）。
- helper 工具（若 D-7 改判甲）：受控 helper 版本发布另派、独立过门、发版授权另获；本单不自行升级 helper。
- R5 数字仓库 ID（C4）：复用既有授权面只读核，不复制令牌、不新增凭据。
- 凡上述任一项未获批，不以降低授权/安全/审计要求换取进度（冻结设计 §14）。

## 5. 风险与缓解

| 风险 | 缓解 |
|---|---|
| PoC 并入与前进 main 冲突 | 试合 merge-tree rc0 已验干净；B1 正式合并再验，冲突即报组长 |
| 旧面调用者遗漏致旁路残留 | B1 全量盘点＋关闭负测必红；独立复核刀 |
| NP 稳定主体缝不直接 | B3 首任务读码确认；必要时经组长定授权来源，不拿服务账户代用户 |
| 真实体量/容量未知 | B2 先实测再定限额；超限 fail-closed 给坐标不静默截断 |
| SP3 词表/C6 重锚未定 | B3 依赖前置核；未关闭前不把生产前提写成事实 |
| helper 少升级 vs 冻结设计工具 | D-7 决策；本单范围不含工具，Console＋HTTP 面先行 |
| 审计保留期未裁 | D-4 建议复用既有；未裁前按既有策略，不新建库 |
| 生产授权不在本单 | B6 预发先行，生产另获业主授权 |
| guide_staging 预存红 | 已并入修复 27efefd5（确定性协议错配已解）；残余 O-B0-1 负载敏感夹具隔离缺口已定位并登记，B1 整门按组长裁定处置（另派 test-only 小修或具名已知红） |
| 内容 gate 误拒 | fail-closed 方向＋白名单反馈（rule_id/category/policy_version）可诊断 |
| K3 O-2/O-3 边界被误读为已补齐 | 计划/验收明写沿用边界，不宣称补齐 |

## 6. 验收与独立复核

- 每批：作者自跑门＋刀（红在业务断言）＋证据；别席交叉复核；组长核收。
- 终验（B6）：别席独立复核七条 Requirement（KB-001～004/006～008；KB-005 另单）、全场景、冻结设计 §13 十一保护刀＋三拒收反馈刀、helper/Console 分面证据（helper 若另派）、D-10 外部依赖坐标、逐名 SKIP；Go 整包 HUB_TEST_PG_STRICT=1 普通用户前台落日志；生产/预发验证不在设计授权内（预发另批）。
- 不把 PoC 门读数折算为生产验收；不以索引重建成功/tasks 勾选推断业务验收。

## 7. 复用与新增代码面（坐标附录）

- 复用（PoC b5e31412）：internal/kbpoc/{interfaces,local_git,generation,metadata,policy,provider,audit_datad,sandbox_policy}.go（LocalGitReader/ContentGate/GenerationBuilder 缝）；internal/kbpocdemo（隔离演示，不入生产）；tools/kb-poc/{run-k4-bundle,run-k2-pg,run-k3-browser,test-k*-mutations,k3-browser-regression}。
- 改造（main）：internal/datad/kb.go（FSGrep 旧面）、server.go:81-82（query/ingest 端点）、server.go:120-130（void audit）；internal/m8（Console 新页＋开关）；internal/specread＋console_openspec_read.go（授权复用，不改其行为）。
- 新增：真实镜像采集适配、NP 主体映射、Console KB 页、部署配置/运行手册（prodops 协同）、kb-phase1-impl openspec 记录。
- 不改：helper（本单）、外部 mcpgw、PWA bootstrap、旧 renderer、冻结设计分支、他人分支。

## 8. 门清单增补（2026-12-05，kbpocdemo 冻结期望刷新单）

- 授权：组长第二次停报裁定 dw-dlv_42b9cb56316403dfd19a6790ca4e6b23 第一节第 4 条；证据 docs/reviews/kb-b2-demo-v3-refresh-20261205/REPORT.md。
- 自本增补起，KB 每批交付门清单**必须包含 internal/kbpocdemo 整包**（PG strict，与 kbpoc／datad 同口径）；B2 及以前批次门清单未列该包，导致 PolicyVersion v2→v3 后冻结期望失配未被批次门捕获（r72 集成门捕获）。
- **PolicyVersion 变更纪律**：chunk ID 公式含 PolicyVersion（internal/kbpoc/metadata.go makeChunkID），任何政策版本推进都会重算全部 chunk 坐标。凡改 PolicyVersion，必须同批按独立推导口径刷新 internal/kbpocdemo/fixtures/answers.json 冻结期望：以公式重实现推导器先对旧版期望自证精确复现，再换政策输入算新坐标；不得抄引擎实测输出作期望；语料闭集与判定语义零改动；配撤修刀（回退 PolicyVersion 必红在 K3_UNEXPECTED_HIT／K4_FALSE_POSITIVE 具名断言）。
