# KB 一期 B4-R2 交件报告 —— F-KB-B4-01 默认关零路由（增量返工）

- 承办：qwen38mvb4.zzc；日期：2026-12-05（UTC）。
- 分支：`qwen38mvb4/kb-phase1-20261203`（只追加）；基：B4 交件 `e2f6b83a`；复核：k31t2075/review-kb-b4-20261205 tip `9f6c97c0`（REPORT.md，F-KB-B4-01）。
- 范围：只闭合 F-KB-B4-01；其余已 PASS 项（授权传递、专用凭据、逐请求现解析、loopback、0600、只读、XSS、浏览器双引擎）零回退，原刀全部复跑。

## 一、缺陷与修法

**缺陷**：B4 在 `cmd/workpulse/console_routes.go:44-46` 无条件注册三条 Console KB 路由；默认关时仅 handler 内 KBReader nil ⇒ 503，不满足派单「开关关 ⇒ 零路由、零行为变化」。k31 独立注册表探针 `TestK31B4DefaultOffDoesNotRegisterKBRoutes` 候选 rc1（K31_B4_DEFAULT_OFF_ROUTE_REGISTERED）、干净 main rc0。

**修法（根因）**：
1. `internal/m8/console_kb_read.go` 新增导出访问器 `KBReadConfigured() bool`（＝KBReader != nil，即开关开且装配成功；新行 83-86）。
2. `cmd/workpulse/console_routes.go` 三条 KB 路由改为 `if prefixHub.KBReadConfigured() { … }` 条件注册（新行 44-49）。默认关／装配未成功 ⇒ 路由表与 main 逐项相同，请求走既有 404 兜底（不是 503）。
3. handler 内 KBReader nil ⇒ 503 保留为纵深防御（直调 handler 路径），不再作为零路由契约的替代。
4. `internal/m8/hub.go:111` 字段注释更正为「nil＝未启用/不可用（零路由；直调 handler 503）」。
5. Requirement 先行：KB-011 补场景「默认关零 Console KB 路由」（spec.md 新行 240-244）：默认关或装配未成功 MUST NOT 注册任何 KB 路由、404 兜底；开启且装配成功三条全注册且全挂 RequireConsolePrincipal。

## 二、注册表两侧测试（真实 registerConsoleRoutes）

新增 `cmd/workpulse/console_kb_routes_test.go`（95 行）`TestKBRouteRegistrationSides`：
- **default_off_zero_routes**：DW_KB_READ_ENABLED 空 ⇒ 真实注册表零条含 `/console/kb` 的 pattern（具名断言 KB_DEFAULT_OFF_ROUTE_REGISTERED）；三条路径实请求均 404（具名断言 KB_DEFAULT_OFF_FALLBACK_NOT_404，钉住「不是 503」）。
- **enabled_three_routes_authenticated**：开关开＋loopback 地址＋0600 隔离测试 token 文件 ⇒ 三条 pattern 全在（具名断言 KB_ENABLED_ROUTE_MISSING）；经 wireNewPlatform 真实认人缝，无会话请求：页 302 回登录、两 API 401（具名断言 KB_ROUTE_AUTH_MISSING，行为学证明 RequireConsolePrincipal 包裹）。

**k31 探针独立复现**：k31 原探针源码（evidence/default_routes_k31_test.go.txt，逐字取自复核分支）overlay 放入修后树 ⇒ **rc0 PASS**（evidence/k31-probe-fixed.log）；同一探针在「恢复无条件注册」变异下 ⇒ rc1 红在 K31_B4_DEFAULT_OFF_ROUTE_REGISTERED（K31-PROBE 刀，见下）。

## 三、撤修刀（11 条：原 8 复跑＋新 2＋k31 探针 1）

evidence/run-knives-b4-r2.py，全部 baseline0/mutant1/restore0、红在具名业务断言（KNIVES-RESULT.json＋逐刀三日志）：

| 刀 | 包 | 变异 | 红断言 |
| --- | --- | --- | --- |
| K-B4-NOCRED／SERVICEACCOUNT／ROLETRUST／SCOPED／UNIFIED／EMPTYSET／NOSTORE／METHOD | datad／kbwire／m8 | 同 B4 原刀（锚逐字未变） | 同 B4 原具名断言（复跑无回退） |
| **K-B4-DEFAULTOFF** | cmd/workpulse | `if prefixHub.KBReadConfigured()` → `if true`（恢复无条件注册） | TestKBRouteRegistrationSides：KB_DEFAULT_OFF_ROUTE_REGISTERED（＋KB_DEFAULT_OFF_FALLBACK_NOT_404） |
| **K-B4-ROUTEAUTH** | cmd/workpulse | 三条 KB 路由去 RequireConsolePrincipal 包裹 | TestKBRouteRegistrationSides：KB_ROUTE_AUTH_MISSING |
| **K31-PROBE** | cmd/workpulse | k31 原探针 overlay＋恢复无条件注册 | TestK31B4DefaultOffDoesNotRegisterKBRoutes：K31_B4_DEFAULT_OFF_ROUTE_REGISTERED |

## 四、其余已 PASS 项零回退

- datad／kbwire 产品文件本批**零改动**；m8 仅＋访问器与注释；浏览器页／JS／fixture **零改动**。
- 浏览器双引擎基线 9/9 复跑＋html／anchors 变异刀双引擎复跑（读数见门表）。
- 原 8 Go 刀全部复跑（见三）。

## 五、门读数（env -i 剥继承，Go 1.22.2，GOMAXPROCS=2）

| 门 | 读数 | 证据 |
| --- | --- | --- |
| go build ./... | rc0 | evidence/b4-r2-build.log |
| go vet 核心五包 | rc0 | evidence/b4-r2-vet-scoped.log |
| go vet 六包 | rc1＝预存 O-VET-FEISHU-STICKY（B4 已核两文件对 main 零差量） | evidence/b4-r2-vet.log |
| PG strict 五包（kbpoc/datad/kbwire/m8/cmd/workpulse，-p=1，SKIP_OK=0） | **rc0 全 ok**：kbpoc 44.847s／datad 14.480s／kbwire 8.180s／m8 1311.804s／cmd/workpulse 1293.405s；零跳过 | evidence/b4-r2-pg-strict.log |
| openspec validate --all --strict | rc0，95 passed／0 failed | evidence/b4-r2-openspec.log |
| 浏览器双引擎＋4 变异腿 | chromium 153／webkit 26.6 各 9/9 PASS、skip 0、serverExited true；html／anchors×双引擎 4 腿均 rc1 红在 KB_XSS_ESCAPE | evidence/browser/＋browser-mutations-*.log |
| run-build-tests.sh 全门 | **第三跑 rc0：BUILD_TESTS_OK helper_profiles=2 python=27 shell=2**（claude 1497 rc0＋codex 1497 rc0，14:55Z～15:12Z）；首跑 rc1：claude 唯一红＝test_default_rules_client…test_monitor_update_only_reports_pending_without_native_or_cache_install（RulesError: no_cache，见下注），codex 1497/1497 rc0；第二跑 rc1：claude 1497 rc0，codex 唯一红＝test_helper_control_commands…test_usage_fallback_scope_and_totals（result_frames 0≠2，负载敏感同簇）；前两跑红原样保留 | evidence/b4-r2-canonical-a3.log＋.meta；首跑 b4-r2-canonical.log、第二跑 b4-r2-canonical-a2.log |

**canonical 前两跑唯一红注记（预存 helper 间歇簇，非 R2 引入）**：no_cache 与 usage_fallback result_frames 均属 k31 在 B2-R2 复核已报的 helper 标准 build 间歇红簇（no_cache／None body／admission_unknown 等负载敏感格），组长当时裁定与本件无关部分不需处理。R2 对 tools/sessionhelper/ 与 scripts/ **零差量**（对 e2f6b83a 与 main 均零）；负载窗（loadavg≈12-21）下 mock 握手／帧计数超时即红。处置：各跑红原样保留，第三跑整门 rc0（含 python27／shell2）；不在本批修 helper。

预存观察沿用 B4 登记：O-VET-FEISHU-STICKY、O-M8-SESSIONDIAG-1S-LOAD、O-SELFUPDATE-HUNG-02S（k31 复核第 6 节已独立归因既有，不归责 B4）；若本批整门再遇同格负载红，按 B4 同纪律保留原样＋复跑取绿。

## 六、改动清单

- 修改 4 件（＋16／−4）：cmd/workpulse/console_routes.go（44-49）、internal/m8/console_kb_read.go（83-86）、internal/m8/hub.go（111）、openspec kb-phase1-impl spec.md（240-244）。
- 新增 1 件：cmd/workpulse/console_kb_routes_test.go（95 行）。
- 证据：docs/reviews/kb-phase1-b4-r2-20261205/evidence/（刀运行器＋11×3 日志＋KNIVES-RESULT.json＋k31 探针源码与读数＋门链日志）。SHA256SUMS 覆盖本报告与全部证据。
