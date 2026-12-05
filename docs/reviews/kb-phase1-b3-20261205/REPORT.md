# KB 一期 B3 交付报告（T-04 真实授权映射）

承办：qwen38mvb4.zzc；分支 qwen38mvb4/kb-phase1-20261203；基 B2 冻结 f88db7a6（main c3423c47 已并入）。门跑于提交前工作树（chain.meta SOURCE=f88db7a6＋本批 6 件改动），提交后树与受测树一致。
派单：S-KB-PHASE1 核准计划 B3（必做 3，4～7 人日）；组长准开工信（lite 合并复核 PASS 收讫信内「KB B3 准开工，先一行报计划与期限」）；开工一行已发（request_id 3c8728f16166450a8a4086d7f6324798）。
期限：2026-12-06T12:00Z（自报）。

## 1. 首任务：NP 稳定主体缝读码确认

docs/design/kb-phase1-impl/B3-NP-SEAM-NOTES.md。结论：缝存在且直接可用——
- internal/m8/console_auth.go:179 RequireConsolePrincipal 逐请求认证，session.PrincipalID 注入 consolePrincipalContextKey（:121 定义、:217 注入）；新平台 N3 走 newPlatformPrincipal＋投影，同键。
- internal/m8/console_platform.go:122 platformPrincipal 只读上下文值。
- internal/specread/permission.go:8 AuthorizeRead 逐次现解析、b.Principal==actor、不缓存、不经服务账号放权。
KB 映射层复刻同一契约；B4 Console 接线以该上下文值为唯一主体输入（kbpoc 不 import m8，缝以接口交付）。

## 2. Requirement 先行

openspec/changes/kb-phase1-impl/specs/knowledge-base/spec.md KB-004 补两场景（先于代码提交）：
- 「NP 会话主体唯一来源」：主体只来自已认证 NP 会话缝；自报身份与服务账号代用户一律拒。
- 「逐次现解析与默认零授权」：身份与授权逐次现读不缓存、中途撤权即拒；未知 principal 零授权；映射文件松权限/超界/坏 JSON/未知字段/无效项 fail-closed。

## 3. 产品改动（仅新增，不改既有机制）

internal/kbpoc/access_np.go（新文件，约 160 行）：
- NPIdentity{Principal, ServiceAccount}；NPPrincipalSource／OwnerGrantSource 两缝。
- NewNPResolveAccess：企业边界键只来自可信装配配置；每次解析＝身份现认证→授权现读→身份复核（中途变化即拒）→逐项校验；PolicyVersion=kb-np-access-v1（独立于路径策略）；失败统一 ErrHidden。
- FileOwnerGrants：0600 文件逐次现读（不缓存）、≤1MiB、模式严格等于 0600（非 0600 一律拒；B3-R2 按 F-KB-B3-01 收紧，见第 10 节）、严格 JSON（拒未知字段/尾随）、未知 principal 零授权、无效项 fail-closed。文件形状为占位机制（C6 已裁不重锚，正式词表按冻结版本取、与人判准入归 B5）。
Provider 既有机制（先过滤、统一拒绝、HMAC 绑定、fetch 现解析、record 双复核、闭标签审计）零改动；SandboxPolicy 仍只供合成测试。
cmd/dingwei-datad 服务装配按已批落点增补归 B4/B6（本批不接现网、不部署）；datad/kb.go 与 main.go 本批零改动。

## 4. 测试（17 件，internal/kbpoc/access_np_test.go；B3 16＋B3-R2 新增 1）

角色矩阵与先过滤（readSpy＋engine 双守卫、审计后过滤计数）；撤权失效 cursor＋fetch＋新查询；跨主体 cursor／reference（同一 provider 切换身份，排除实例密钥干扰）；revision 变化失效旧 cursor；跨 ref scope（强制两命中、cursor 非空硬断言＋同 ref 翻页正例＋preprod 正例＋main cursor/fetch 拒；B3-R2 补强）；服务账号拒（授权lookup前拒＋用户不借用）；无效主体/源失败/空企业/nil 源拒；解析中途撤权拒（直接解析断言）；企业边界错配拒＋Access 形状；统一拒绝无侧信道（零授权与无匹配同串、拒绝审计无计数/来源）；fetch 撤权复核；GrantsFor 只收已认证主体；文件源未知主体零授权（mallory 反例＋alice 正例）；0644 拒；文件源新鲜度与撤权（改写即生效）；坏形 12 例 fail-closed（缺文件/坏 JSON/未知字段/尾随/空 revision/坏项 revision/D9/world/坏 owner/超界/空主体/取消 ctx/空路径）；严格 0600 模式表（0600 正例＋0400/0700/0644 负例＋恢复 0600 正例，B3-R2 新增）。

## 5. 八刀（overlay，不改受测树；evidence/run-knives-b3.py）

新层四刀：K-B3-SERVICE（去服务账号拒）、K-B3-RECHECK（去中途身份复核）、K-B3-FILEMODE（去 0600 检查）、K-B3-ZEROFAIL（未知主体改给全量授权）。
保护四刀（经 NP 解析器）：K-B3-SELECTOR（先过滤失效）、K-B3-UNIFORM（统一拒绝串改私有细节）、K-B3-BINDING（cursor/source 去主体绑定）、K-B3-FRESH（适配层加缓存→撤权后旧 cursor/fetch 复活）。
读数：8/8 baseline rc0、mutant rc1 且红在具名业务断言、restore rc0（evidence/KNIVES-RESULT.json、逐刀三相日志）。
首跑两刀未红（RECHECK 被 record 双复核兜住、BINDING 被跨实例 HMAC 密钥兜住）——已改测试打真实守卫（直接解析断言；同 provider 切换身份且 bob 全授权），复跑全红；原委如实记录，不以兜底冗余冒充刀有效。
B3-R2：9 刀复跑（原 8＋新增 K-B3-STRICT0600：严格 0600 还原为组/其他位检查，红在 TestFileOwnerGrantsStrictMode 具名断言）；FILEMODE 刀锚随严格表达式更新；读数与日志见第 10 节（r2 前缀，B3 原始证据保留不改）。

## 6. 门（读数见 evidence/chain.meta 与各日志）

- go build ./...：rc0（build.log）。
- go vet ./internal/kbpoc：rc0（vet-scoped.log）。
- kbpoc＋datad 私有临时 PG strict（HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、PGTEST_BIN 缓存包装、短 TMPDIR、-p 1、剥继承 env）：**KB_RC=0**，`ok internal/kbpoc 33.546s`、`ok internal/datad 13.945s`（kb-gates.log）。
- openspec validate --all --strict（1.16.0 钉版、env -i OPENSPEC_TELEMETRY=0）：**OPENSPEC_RC=0，95 passed／0 failed**（openspec.log）。
- 完整 scripts/run-build-tests.sh（剥继承 env、官方 Go 1.22.2、venv python 3.12.3；00:43:19Z～00:57:42Z 约 14 分钟）：**CANONICAL_RC=0**，末行 `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`；双 profile 各 1497/1497（HELPER_GATE_RESULT claude/codex 均 rc0、files=109）；m8 整包 123.629s ok（canonical.log）。
- 跑前 df：overlay 3.7T 已用 2.8T 余 714G（≥100GB，㊿-补256 相容）。

## 7. 边界与未决（不宣称）

- C4／C6 前置核已回（交件后追记，第 9 节）：owner 词表机制不变，正式词表（按冻结版本取）与人判准入归 B5；R5 授权面只在预发 Hub 开启，现网未配，不写成现网已启用。
- 本批不接现网、不部署、不改 helper、不动他人分支；服务装配与 Console 面归 B4/B6（落点增补已批）。
- K3 O-2/O-3 沿用边界不变；一期不宣称补齐。
- 真实规模「成功成代」读数随 B5（组长裁定）。

## 8. 证据清单

evidence/：chain.meta、build.log、vet-scoped.log、kb-gates.log、openspec.log、canonical.log、run-knives-b3.py、KNIVES-RESULT.json、8 刀×3 相日志（24 件）。SHA256SUMS 见本目录。
B3-R2 增补：r2-chain.meta、r2-build.log、r2-vet-scoped.log、r2-kb-gates.log、r2-openspec.log、r2-canonical.log、r2-focused.log、r2-knives-run.log、r2-knives.meta、run-knives-b3-r2.py、KNIVES-RESULT-r2.json、9 刀×3 相日志（27 件，r2 前缀）、k31-contract/access_np_k31_test.go.txt（取自 k31 复核分支 3fdd37f0 同名证据）、r2-k31-contract-prefix.log（修前红）、r2-k31-contract-postfix.log（修后绿）。

## 9. C4/C6 前置核更新（交件后追记，docs-only）

交件信发出前后收到组长两封（均「无需回执」）：
1 「KB B3 准开工（计划一行已收）。前置核口径」：C6 组长裁——OpenSpec 全面切换后旧 Spec 冻结只读（研发管理委员会 10-31 决议），不重锚；一期按冻结只读原样纳入，SP3 词表按冻结版本取。C4 当时已派 prodops 只读核；期限 12-06T12:00Z 照准。
2 「KB-C4 结果」：R5 数字仓库 ID 1441460280 指向 GitHub 私有仓 zhangzongchu2019/dingwei-dev（node_id R_kgDOVerwOA），按 ID／按名／再按 ID 三次一致；R5 代码在解析与授权环节重验数字 ID。既有授权面只在预发 Hub 开启（DW_OPENSPEC_READ_ENABLED=1、REPOSITORY_IDS=1441460280、systemd ImportCredential）；现网主 Hub 未配 R5——不得写成现网已启用。组长明示「B3 可把 C4 占位换成此事实并注明出处」。

出处与本席复核：ops/prodops-kb-c4-readonly-20261205 tip e50b2c68f7b66ecad311148840f32516b4ebf5f9（本席 ls-remote 原行一致）。
处置：本节与 B3-NP-SEAM-NOTES.md 第四节、tasks.md 追记把「C4/C6 未回」更新为上述已裁事实；映射层代码、测试、刀与门读数零改动（docs-only 追加提交）；FileOwnerGrants 文件形状仍为机制占位，正式词表按 C6 裁定取冻结版本、接入归 B5；本批仍不接现网、不部署。

## 10. B3-R2 返工（F-KB-B3-01＋cursor 夹具补强）

派单：组长 2026-12-05T04:2xZ「KB B3 复核 FAIL ⇒ B3-R2 小修」，期限 2026-12-05T18:00Z。复核：k31t2075/review-kb-b3-20261205 tip 3fdd37f0951557d4eb25c57cda5873e69fc28e83（本席 ls-remote 原行一致），报告 docs/reviews/kb-phase1-b3-independent-k31t2075-20261205/REPORT.md。其余项 k31 全 PASS，本节只做两件事。

### 10.1 F-KB-B3-01：FileOwnerGrants 模式严格等于 0600

- 根因：access_np.go GrantsFor 只查 `info.Mode().Perm()&0077 != 0`（拒组/其他位），0400／0700 被接受，违反 KB-004 规格原文「owner 映射文件非 0600 … 一律 fail-closed」（specs/knowledge-base/spec.md 第 78 行）。规格在 B3 即已钉 0600，实现偏宽；**规格零改动**，实现对齐。
- 修法（产品仅 1 行）：`info.Mode().Perm()&0077 != 0` → `info.Mode().Perm() != 0600`。
- k31 契约测试逐字 overlay 复跑（测试源取自其 evidence/targeted/access_np_k31_test.go.txt，存 evidence/k31-contract/；overlay 新增文件需 -vet=off，vet 按真实路径查文件）：
  - 修前 rc1：红在 `K31_B3_NON0600_ACCEPTED mode=0400 err=<nil>` 与 `mode=0700 err=<nil>`（r2-k31-contract-prefix.log，与 k31 原行一致）。
  - 修后 rc0：TestK31B3* 5 件全绿（r2-k31-contract-postfix.log）。
- 新增 TestFileOwnerGrantsStrictMode：0600 正例（grants=1、revision=alice-r1）→ 0400／0700／0644 逐模式 ErrHidden（具名断言「must fail closed (strict 0600)」）→ 恢复 0600 正例；同一 FileOwnerGrants 实例模式变更即时生效（兼证 stat 逐次现读）。负例迭代前 os.Remove 再重写（0400 无属主写位，直接 WriteFile 会 permission denied——夹具细节，不改判据）。
- 撤修刀 K-B3-STRICT0600：严格表达式还原为 `&0077 != 0`（即修前代码）→ mutant rc1 红在 TestFileOwnerGrantsStrictMode 具名断言，baseline／restore rc0。
- 原 K-B3-FILEMODE 刀锚随严格表达式更新（去整个模式检查），仍红在 TestFileOwnerGrantsLooseModeRejected（0644）。

### 10.2 非阻断：TestNPCrossRefCursorRejected 夹具补强

- 根因（k31 §2 证据改进项）：alice 仅 npPubGrant 单授权、夹具只 1 命中，pageSize=1 时 cursor 为空，`if page.Cursor != ""` 守卫使跨 ref cursor 负例从未执行。
- 修法：alice 改 {npPubGrant, npPrivGrant} 双授权（与其他 cursor 测试一致）→ 强制两命中；首页硬断言 `len(Hits)==1 且 Cursor 非空`；新增同 ref 翻页正例（page2 经 cursor 取第二命中、路径不同）；去掉两处空值守卫，跨 ref cursor 拒与跨 ref fetch 拒成为无条件断言。
- 本测试不是刀靶（BINDING 刀靶为 TestNPCrossPrincipalCursorRejected），补强不改刀语义；9 刀复跑全红可证。

### 10.3 门与读数（r2 前缀证据；B3 原始证据保留不改）

- 聚焦：TestNP*＋TestFileOwnerGrants* **17/17 PASS rc0**（r2-focused.log）。
- 9 刀×3 相：**9/9** baseline rc0、mutant rc1 且红在具名业务断言、restore rc0；`ALL_B3R2_KNIVES_OK`（KNIVES-RESULT-r2.json、r2-knives-run.log、KNIVES_RC=0）。
- go build ./... rc0；go vet kbpoc／datad／cmd-dingwei-datad rc0（r2-build.log、r2-vet-scoped.log）。
- kbpoc＋datad 私有真实短 TMPDIR、剥继承 env、PG strict（HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、PGTEST_BIN 缓存包装、-p 1）：**KB_RC=0**，`ok internal/kbpoc 42.595s`、`ok internal/datad 14.152s`（r2-kb-gates.log）。
- openspec validate --all --strict（1.16.0 钉版、env -i OPENSPEC_TELEMETRY=0）：**95 passed／0 failed**（r2-openspec.log）。
- 完整 scripts/run-build-tests.sh（剥继承 env、官方 Go 1.22.2、venv python 3.12.3；04:36:26Z～04:54:02Z 约 17.6 分钟）：**CANONICAL_RC=0**，末行 `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`；双 profile 各 **1497/1497**（1485＋12，files=109，claude／codex 均 rc0）；m8 整包 **109.362s ok**（r2-canonical.log）。
- 跑前 df：overlay 3.7T 已用 2.8T 余 702G（≥100GB，㊿-补256 相容）。
- 门树＝本提交工作树（r2-chain.meta SOURCE 记提交前 HEAD 9f624021；代码差量即本节所述，提交后以远端回读为准）。

### 10.4 范围

产品仅 access_np.go 1 行；测试 access_np_test.go（＋1 测试、CrossRef 补强）；文档缝说明／REPORT／tasks；证据 r2 前缀新增。Provider、迁移、服务装配、helper、他人分支零改动；不接现网、不部署、无新增凭据。
