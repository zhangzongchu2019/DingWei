# REVIEW-KB-POC-K3 独立复核结论

- 复核人：qwen38mvb4.zzc（只读；不部署、不接现网、不改被审分支）
- 复核时刻：2026-12-02T15:59Z–17:3xZ（UTC，date -u 实取）
- 被审：`coder56solzzc/kb-poc-k1-20261126` tip `5eebdb14f7523a307be59da5addf7cc83ef43352`；SOURCE `84cb8f192e49354d6e7c244e491b89ba4e741c27`；答案冻结提交 `b6bbf7f813b97eb09dcbd5f7a56328d701789548`；基线 `ed4e516b403b2a5c1ba1edbbd0850916e2870a94`
- ls-remote 原行（TAB 分隔，逐字）：

```
5eebdb14f7523a307be59da5addf7cc83ef43352	refs/heads/coder56solzzc/kb-poc-k1-20261126
```

- 入口：docs/reviews/kb-poc-k3-20261202/REPORT.md；复跑入口 tools/kb-poc/README-K3.md；依据开工件 docs/design/KB-POC-KICKOFF-20261126.md:85 K3 行。
- 环境：本席 uid1006 宿主，官方 go1.22.2（bin SHA `0c400948a291e457…`）、全新隔离 venv（Python 3.12.3，按 requirements-runtime.lock 钉 websockets 15.0.1/pexpect 4.9.0/ptyprocess 0.7.0/certifi 2026.7.22）、env -i 允许清单剥尽继承 SH_/DINGWEI_、私有 0700 HOME/短 TMPDIR；浏览器用本席 r69 已审配方（Playwright shim Chromium 1.56.1＋WebKit 1.63.0、webkit-2359 用户态包装器＝浏览器 26.6）。作者配方路径属 uid1001 宿主，按 README-K3「异机替换为审核过的本机路径」办理，详见 evidence/ENVIRONMENT.json。

## 总结论：PASS（6/6；附具名预存红 O-1，非 K3 引入）

结构三核（与派单一致）：ed4e516b..tip 恰 112 文件**全部新增**（16473 插入、零既有文件改动）；冻结提交只含 internal/kbpocdemo/fixtures 三件 JSON；冻结后该目录零改动（git log b6bbf7f8..tip -- fixtures/ 为空）。SOURCE..tip 受测代码零改（internal/、scripts/、tools/kb-poc 脚本与 k3-demo 差集为 0，仅追加 README/文档/openspec）；internal/kbpoc（K1/K2 engine）相对基线零改。作者 VERIFY.py 本席复跑：92 证据＋10 输入＋112 只新增＋20 题 14/4/0/2 全绿。

## 逐项结论

### 1 二十题冻结与读数 — PASS
- **先冻结再实现**：提交链恰四枚——冻结 b6bbf7f8（15:37:53Z，只含 corpus/pins/answers 三 JSON）→ SOURCE 84cb8f19（15:43:06Z，首个 K3 实现）→ 两枚文档。冻结是 SOURCE 祖先（merge-base 实核）；冻结前分支无任何 kbpocdemo 实现。
- **冻结后未改**：fixtures 目录 b6bbf7f8..tip 零提交；answers.json 20 题 question==query 逐题成立（无关键词改写）；K2 engine（internal/kbpoc）相对基线零改——不存在按读数调题或调 engine。
- **独立复跑读数全等**：隔离环境 go test -count=1 -v ./internal/kbpoc ./internal/kbpocdemo → rc0，顶层 47 过＋子项 40 过＋1 具名 SKIP（TestK2AuditDedicatedPostgres，无专用 DSN，与作者 FOCUSED-COUNTS.json 逐项同）；20 条 K3_MEASURE 行与作者 TWENTY-RESULT.json rows 逐题比对 **diffs=[]**；合计 14 命中／4 漏召回／0 误报／2 正确排除（Q19/Q20 returned=0）。race rc0。
- **坐标级独立探针**：reviewer-only 测试经 Go overlay 并入包（不改工作树，git status 零改），14 个返回命中四元组逐条等于冻结期望（evidence/coord-probe.log，K3_REVIEW_COORD×14，无 UNEXPECTED/LEAK/PARTIAL）。
- **4 漏召回属实**：Q15～18 整句在全部合成正文中**非子串**（程序化核对空集）；其期望坐标与对应字面题（Q02/Q08/Q09/Q11）命中坐标**逐字相同**——答案确在固定坐标，漏召回纯因自然语言改写；pins 四 commit 由 Build 以真实 Git plumbing 重建并逐一校验（fixture.go:120 mismatch 即拒）。

### 2 坐标／身份／no-store／raw — PASS
- **不可变四元组**：coordinate()＝ref@commit:path#chunk（server.go:107）；浏览器 K3_FOUR_REF_COORDINATES 以正则核 40 位 commit＋64 位 chunk 并点击详情核同受权块，双引擎过；探针 14/14 等冻结 pins。
- **切身份私有 canary 不可见**：Go TestK3IdentitySwitchAndReference——beta 正控 1 命中；`?identity=beta` 参数不自报身份；alpha 携 beta 的 source 引用 fetch → 404 且无 canary 正文（K3_STALE_IDENTITY_REFERENCE）；alpha 搜 canary 无片段（K3_IDENTITY_CANARY）。浏览器 K3_IDENTITY_SWITCH_CANARY 真导航切换清 DOM、新身份 0 命中、旧链接换 token 复用 → 404，双引擎过。
- **no-store**：server.go:135 所有响应（含 404/405/拒绝）先置 Cache-Control:no-store＋Pragma；Go 核 5 路由、浏览器 K3_NO_STORE 核首页/查询/missing 三路由，双引擎过。
- **缓存无个人正文**：浏览器 K3_CACHE_EMPTY 断言 localStorage/sessionStorage/caches/SW 全空且 reload 后 0 命中，双引擎过。**边界如实**：与作者一致，未做浏览器磁盘/操作系统缓存取证（O-2）。
- **raw 无命中而 REPORT 有命中**：合成正文中「原始探针」只在 main:docs/reviews/demo/raw/trace.md；CheckPath（internal/kbpoc/policy.go:57 KBK_RAW）排除 raw 目录段 → 不入索引；浏览器 K3_D11_RAW_REPORT 双引擎实证 raw 探针 0 命中、海鸥报告命中 docs/reviews/demo/REPORT.md。

### 3 三刀独立重做 — PASS
- 本席独立复跑 tools/kb-poc/test-k3-mutations.py（Go overlay 编译隔离二进制，SOURCE 零改，finally 断言原文未变）：基线 rc0；三刀 mutant rc1 且 failed_assertions **恰为对应唯一业务断言**——K3-XSS→[K3_XSS_ESCAPE]、K3-CACHE→[K3_NO_STORE]、K3-READONLY→[K3_READONLY]；每刀恢复 rc0。与作者矩阵逐字同（evidence/mutations/RESULT.json）。
- **刀够充分**：三处变异锚点各在 server.go 出现恰 1 次（脚本断言），分别精确移除真实保护——escaped() 改返 template.HTML（去上下文转义）、删 no-store 头行、方法守卫条件改 if false；均作用于演示产品代码本体而非测试或无关分支；浏览器断言核 DOM/字面文字（不把 CSP 拦执行冒充已转义）。

### 4 浏览器双引擎与登记 — PASS
- 本席复跑 run-k3-browser.py：**Chromium 141.0.7390.37 7/7、WebKit 26.6 7/7**，0 跳过，serverExited=True，真实 K3 服务器＋真实 K1/K2（非 mock）；两引擎版本与作者读数相同。
- 登记：新专项在 run-k3-browser.py SUITES 显式登记两条必跑（缺引擎 rc3 非 skip）；旧全量 tools/run-browser-regressions.py **零改**（112 新增中不含，派单「只新增优先于登记惯例」口径成立）。
- 跳过项逐条：浏览器 0 跳过；focused 唯一 SKIP＝TestK2AuditDedicatedPostgres（无 DSN 的条件测试，沿用 K2 原代码），随后专用 PG 门该用例及相关包 126 项全过——无其它 SKIP。

### 5 隔离与 K2 绑定 — PASS
- 不接现网：kbpocdemo 无任何外部 import/Hub 注册（cmd/、internal/hub、internal/m8 零命中）；k3-demo 只监听 127.0.0.1:0、无外部地址选项；演示代码 grep 无生产地址/凭据/SH_/DINGWEI_ 接线；浏览器只访问回环演示 URL。
- 不改 helper/main：112 文件全新增，tools/sessionhelper、view-service、cmd、internal/hub、internal/m8、旧 runner 差集为 0；无部署、无 catalog、未启动 K4。
- 沙箱负例独立复现：nonempty0700/symlink/permission0755 三案均 rc1 监听前拒、内容未变，stderr 与作者逐字同（evidence/sandbox-negative.json）。
- **K2 fetch 绑定未被绕过**：派单所指 K2 观察经 togpt60 复核分支 review/togpt60lunazzc/kb-poc-k2-review-20261129 tip d47646ca **重判 PASS**（派单更正：开工件 84 行只要求 cursor 绑定查询、旧引用在撤权/换主体/策略/代际变化时拒；Source/fetch 无须绑定发现它的查询，观察项不阻断；7/7 探针 ErrHidden）。K3 演示 fetch 路径直接调 K2 Provider.Fetch（server.go:187），无自实现旁路：Fetch（provider.go:508）逐次核绑定主体 access(ctx)＋代际 holdGeneration＋unseal/validate＋permitted 逐条核权＋审计成功才返正文；跨身份引用 404 由 Go 与浏览器双实证。

### 6 门 — PASS（附具名预存红 O-1；本席宿主整门 rc1 如实报）
- **专用临时 PG**：按作者入口 run-k2-pg.py（pgtool 由本席从被审树 tools/pgtest 以官方 go1.22.2 构建，SHA c9fb2a3a…；pg-cache 本席既有）→ rc0，**126 过/0 败/0 跳过**与作者全等；owned postgres 残留 0、私有根已删、DSN 不出证据（evidence/pg/RESULT.json）。
- **run-build-tests**：完整重跑三次（attempt2/3/4；attempt1 因本席初建 venv 缺锁单依赖早红，属本席环境搭建失误，装齐钉值后修正，原日志保留 evidence/canonical.log）。三次读数一致：**claude profile 1368/1368 rc0**；**codex profile 1368 例全跑、恰 1 红**＝test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two（2 秒界超时）。脚本 set -eu 于 helper 门 rc1 即止，故三次整门均未跑到其后 python27/shell2 段、无 BUILD_TESTS_OK 标记——与作者 rc0 的差异**全部**由该单点预存红造成。
- **python27/shell2 段按脚本原清单单独补跑**（evidence/run-tail-stages.sh，逐字提取脚本 PYTHON_TESTS/SHELL_TESTS 清单）：首跑 rc1，唯一红＝shell 段 test-desktop-hub-roundtrip.sh 内 m8 TestDeviceClaimAcrossActualClientAndPostgres/new——本席全新隔离 HOME 无内嵌 PG 二进制缓存、首案向 repo1.maven.org 下载失败（环境项，后续子案缓存就绪后全绿，原日志 evidence/tail-stages-attempt1.log）；把本席已审 PG 缓存（/home/is3/.embedded-postgres-go，与专用 PG 门同源）符号链接入隔离 HOME 后重跑 **rc0，TAIL_STAGES_OK python=27 shell=2**（evidence/tail-stages.log）。至此整门各组件全部实跑：helper 双 profile＋python27＋shell2＋专用 PG。
- **预存实证（非 K3 引入）**：①K3 对 tools/sessionhelper 零字节改动（112 全新增）；②基线 ed4e516b 临时树同环境单测 **3/3 同红**（evidence/baseline-guide-staging-repro.log）；③根因日志命中本席 r64a 复核在案缺陷：失败案内 `[driver-adapter][FAILED] … '_DeliveryStore' object has no attribute 'get_by_envelope'`（canonical2.log:10245 附近），即 openCodeDriver._DeliveryStore 缺 get_by_envelope、driver_adapter never_sent 探测触发，r64b 候选、当时已报另单；④该红绿随宿主时序窗变化（r64a REWORK-3 记录在案），作者宿主（load≈3）绿、本席宿主当前窗单测 7/7 红。
- 按团队既有口径（DEF-R691B-001「已定因、非回归」；r70 确认码单「m8 唯一允许的红」具名预存红先例），该红**具名排除、不阻断 K3**；修复属另单（r64b 候选），不在本单范围，本席未改任何冻结件。
- 补充门：OpenSpec 1.16.0 validate --all --strict rc0，**74 过/0 败**与作者同；kbpocdemo race rc0；沙箱三负例见第 5 项。

## 观察项（均非阻断）
- **O-1（预存红，另单）**：guide_staging claude 边界案在 codex profile 于本席宿主确定性红（基线同红、根因 _DeliveryStore.get_by_envelope 缺失，r64a 在案/r64b 候选）。建议组长沿用 DEF-R691B-001 口径登记「已定因、非 K3 回归、修复另单」；K3 交件不受阻。
- **O-2（取证边界）**：缓存核查止于浏览器存储 API 层（local/session/caches/SW 全空），未做磁盘/OS 缓存取证——作者已如实声明，本席确认其声明与实测一致。
- **O-3（度量边界）**：20 题只度量固定合成资料（四 ref 为合成 Git 对象，非现网全文），不构成真实中文质量、真实认证或语义检索结论；Top5 分母 18 正例、2 排除负例另列，作者未以 14 字面题作分母虚报 100%——本席复核其口径诚实。

## 证据与复跑
- evidence/：focused.log、race.log、coord-probe.log＋k3_review_probe_test.go＋overlay.json（坐标探针）、canonical.log（attempt1 环境失误留档）、canonical2/3/4.log（三次整门原文）、tail-stages-attempt1.log＋tail-stages.log＋run-tail-stages.sh（python27/shell2 段补跑）、baseline-guide-staging-repro.log（基线同红）、pg/（RESULT.json＋datad.log＋lifecycle.txt）、browser/（双引擎 RESULT＋raw）、mutations/（三刀逐轮 RESULT＋raw）、sandbox-negative.json、openspec.log、comparison.json＋review-compare.py（读数比对可复跑）、ENVIRONMENT.json、pg-console.log。
- SHA256SUMS 覆盖本目录全部件；.log 以 git add -f 入库。
- 复跑口径：README-K3 命令＋本席 ENVIRONMENT.json 配方；坐标探针 go test -vet=off -overlay=… -run TestReviewK3TwentyCoordinates ./internal/kbpocdemo。

## 边界声明
- 只读复核：未改被审分支/冻结件/main，未部署、未登录现网 Console/PWA/Hub，未跑 helper 子命令接入生产；刀与探针全在 overlay/临时树，工作树 git status 零改。
- 基线临时树 /tmp/qwen-kb-k3-base（detached ed4e516b）仅用于预存红实证。
- 本 PASS 为独立复核结论，K4/真实用户/生产接线不在本单范围；发布授权另归组长。
