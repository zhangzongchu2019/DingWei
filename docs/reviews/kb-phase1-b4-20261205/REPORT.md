# KB 一期 B4 交件报告 —— 受权读者面与 Console 只读检索（落点甲）

- 承办：qwen38mvb4.zzc；日期：2026-12-05（UTC）。
- 分支：`qwen38mvb4/kb-phase1-20261203`（只追加）；基：`f70b1914`（B3 冻结，k31 增量 PASS f031c3ed）；架构定形件：`7cd736a3`（B4-READER-SURFACE.md）。
- 权威输入：组长 KB B4 三问裁定（回 7cd736a3）；PLAN.md §B4；B2-PLACEMENT-SUPPLEMENT.md（落点甲，组长 34329605 核批）；B3-NP-SEAM-NOTES.md（k31 复核 PASS）；冻结设计 KB-006／KB-008；本批新增 Requirement **KB-011**（先行写入 openspec，再改代码）。
- 范围：服务装配／读者面（必做项 4）。不接现网、不部署、不开通生产凭据；dw123 单元／用户／目录／凭据 provisioning 归 B6／prodops。

## 一、实现架构（落点甲的忠实实现）

```
浏览器 ──(登录会话 cookie)──> m8 Console KB 页／只读 HTTP 面
      RequireConsolePrincipal → consolePrincipalContextKey（唯一主体源）
      no-store／CSP script-hash／XSS 文本节点／GET-only 方法守卫／统一拒绝
                ▼  (hub-kb-reader 服务凭据 ＋ 已认证 principal，仅 loopback)
          datad KB-scoped 受权读者面（cmd/dingwei-datad 经 internal/kbwire 装配）
      convey：仅 hub-kb-reader 凭据可传主体；断言角色显式置空
      NPPrincipalSource ← ConveyedIdentity（仅「查谁」）→ NewResolveAccess 逐次现解析
      OwnerGrantSource = FileOwnerGrants(0600)；fail-closed 审计 DatadAudit{Store}
                ▼
          kbpoc.Provider ×4 ref ← bare 镜像（采集器换代，B2）
```

1. **Console 不装配 Provider、不读镜像／索引**：`internal/m8/console_kb_read.go` 是纯 HTTP loopback client，m8 不 import kbpoc／datad／kbwire。路由三条（`cmd/workpulse/console_routes.go`）：`GET /console/kb`（页）、`GET /api/console/kb-read`、`GET /api/console/kb-fetch`，全部挂 `RequireConsolePrincipal` 之后；principal 只取 `platformPrincipal(r)`（上下文），拒绝任何自报参数。
2. **避环装配**：kbpoc import datad ⇒ datad 不能 import kbpoc。受权 Provider 装配落在 `cmd/dingwei-datad`（main）＋新增 `internal/kbwire`（同时 import 两者，无环）：`ReadAdapter` 实现 `datad.KBReadProvider`，持 4 ref 的 `kbpoc.Provider`；`ConveyedPrincipalSource` 实现 B3 缝 `NPPrincipalSource`，只读 `datad.ConveyedIdentityFrom(ctx)`，忽略断言 Role。
3. **KB-scoped**：`DW_KB_READ_ENABLED=1` 时 `KBScoped=true`，legacy 非 KB 面（assignment/dispatch/config/skill 等）不注册不暴露；healthz 保留。监听地址经 `kbLoopbackAddr()` 强制 127.0.0.1。默认关（零值即 legacy 行为，`TestKBReadDefaultOff`／`TestKBNonScopedLegacyRoutesPreserved` 钉住）。
4. **统一拒绝**：`ErrKBHidden` → 404 `NOT_FOUND_OR_HIDDEN`；其余服务失败 → 503，不泄露存在性；m8 侧 `kbReadError` 同口径映射（hidden/unavailable/timeout/invalid）。
5. **fail-closed 审计（KB-008）**：kbwire 注入 `DatadAudit{Store}`，审计写失败即拒（`TestReadAdapterFailClosedAudit`）；B4 接线不产生无审计成功读取。datad 旧 void audit 仅服务 legacy 操作面，B5 正式化。
6. **每请求现解析**：`ReadAdapter.QueryPage/Fetch` 每次经 `RefreshVerifiedLocal`（LOCK_NB 非阻塞）重读 catalog 后走 `NewResolveAccess` 先过滤后检索；任何 ref 刷新失败且无成功 ref ⇒ `ErrKBHidden`（fail-closed）。

## 二、组长裁定逐条合规

| 裁定 | 实现 | 钉住测试／刀 |
| --- | --- | --- |
| (1a) 仅有效 Hub 专用凭据可传主体；无凭据／非 Hub 凭据带主体拒；ServiceAccount 拒；解析失败 fail-closed 统一 NOT_FOUND_OR_HIDDEN | `convey()`：`id.Role != RoleHubKBReader` → deny；`principal==""` 或 `service_account` → 404 统一拒绝；datad 鉴权先于 handler（无凭据 401） | `TestKBReadNoCredentialRejected`、`TestKBReadNonHubCredentialRejected`、`TestKBReadServiceAccountRejected`、`TestKBReadEmptyPrincipalRejected`、`TestKBReadUnifiedDeny`；刀 K-B4-NOCRED／K-B4-SERVICEACCOUNT／K-B4-UNIFIED |
| (1b) 断言只作「查谁」；每请求 NPPrincipalSource 现解析；不信断言角色/权限 | `convey()` 显式 `Role:""`；`ConveyedPrincipalSource` 忽略 Role；授权只取 FileOwnerGrants(0600) 逐次现读 | `TestReadAdapterAssertionRoleNotTrusted`、`TestKBReadHubCredentialConveysPrincipal`（mock 捕获 ConveyedIdentity 断言 Role 为空）；刀 K-B4-ROLETRUST |
| (1c) 只听 127.0.0.1；凭据不进日志/页面/SW | `kbLoopbackAddr()` 强制 loopback；m8 token 只从 0600 文件读、只入 Authorization 头；页面 CSP script-hash、img-src none、无凭据渲染；浏览器 KB_CACHE_EMPTY 断言 localStorage/sessionStorage/CacheStorage/SW 全空 | `TestConfigureKBReadLoopbackOnly`、`TestConfigureKBReadTokenFile0600`、`TestKBReadPagePolicyAndNoCredential`；浏览器 KB_CACHE_EMPTY／KB_NO_REMOTE |
| (1d) 三刀各红在具名断言 | 见 §五 | K-B4-NOCRED／K-B4-SERVICEACCOUNT／K-B4-ROLETRUST 均 baseline0/mutant1/restore0 |
| (2) DATAD_TOKENS_FILE 独立条目 hub-kb-reader，最小权限只读，不复用 coordinator；生产开通归 B6 | `RoleHubKBReader="hub-kb-reader"`；该角色只达 KB 读端点，legacy 面在 KB-scoped 不注册；本批全部用隔离测试 token | `TestKBReadNonHubCredentialRejected`（coordinator 角色带主体被拒）；KB-scoped 刀 K-B4-SCOPED |
| (3) DW_KB_* 命名空间，默认关，不与 DW_OPENSPEC_* 混用 | `DW_KB_READ_ENABLED`／`DW_KB_MIRROR_ROOT`／`DW_KB_OWNER_GRANTS_FILE`／`DW_KB_ENTERPRISE`；零 grep 命中 DW_OPENSPEC_ 混用 | `TestKBReadDefaultOff`；KB-011 Scenario「只听 loopback 与非 KB 面不暴露」 |

**新增装配参数（如实申报，均在 DW_KB_* 命名空间内）**：
- `DW_KB_REPOSITORY`（cmd 装配）：Builder 状态文件含 RepositoryID，四 ref 镜像属同一数字仓库（C4：1441460280，预发-only），装配必需参数。
- `DW_KB_DATAD_ADDR`／`DW_KB_DATAD_TOKEN_FILE`（m8 client）：Console 代理目标地址（仅接受 loopback）与 hub-kb-reader token 文件（强制 0600）。

## 三、改动文件与行号

修改（5 件，＋135／−23）：
- `cmd/dingwei-datad/main.go`：新行 10、14、19-20、39-85（configureKBRead）、127-131、136-138（kbLoopbackAddr 接线）。
- `cmd/workpulse/console_routes.go`：新行 44-46（三条 KB 路由）。
- `internal/datad/server.go`：新行 36-39（Config.KBRead/KBScoped）、47-48、65、67-95（KB-scoped 路由分流＋KB 读端点注册）。
- `internal/m8/hub.go`：新行 111-112（KBReader 字段）、513（configureKBRead 调用）。
- `openspec/changes/kb-phase1-impl/specs/knowledge-base/spec.md`：新行 206-239（KB-011 Requirement＋6 Scenario）。

新增（产品 4＋测试 3＋页面 3＋浏览器 1＋runner 1）：
- `internal/datad/kb_read.go`（135 行）：KBReadProvider 接口、ErrKBHidden、RoleHubKBReader、ConveyedIdentity、convey 守卫、两个 handler。
- `internal/kbwire/wire.go`（149 行）：ConveyedPrincipalSource、NewResolveAccess、ReadAdapter（4 ref 合并 top-K）、ReadConfig/NewReadAdapter（fail-closed 启动）。
- `internal/m8/console_kb_read.go`（239 行）：kbReadService client、configureKBRead、HandleKBRead/HandleKBFetch、错误映射。
- `internal/m8/console_kb_read_page.go`（31 行）＋`.html`（6 行）＋`.js`（52 行）：嵌入式只读页，CSP script-hash、no-store、文本节点渲染。
- 测试：`internal/datad/kb_read_test.go`（268 行，13 例）、`internal/kbwire/wire_test.go`（267 行，8 例，真 bare 镜像夹具）、`internal/m8/console_kb_read_test.go`（274 行，11 例）。
- `view-service/console-kb-read-browser-regression.js`（66 行，9 检查＋2 变异刀）；`tools/kb-phase1/run-kb-b4-browser.py`（20 行，双引擎 runner，缺引擎 rc3 非 skip）。冻结全局 runner 与 PWA 零改动。

## 四、测试与门

新增 32 例（datad 13＋kbwire 8＋m8 11）全绿。门读数（干净环境，剥继承 SH_／DINGWEI_，env -i，GOMAXPROCS=2，Go 1.22.2）：

| 门 | 读数 | 证据 |
| --- | --- | --- |
| go build ./... | rc0 | evidence/b4-build.log |
| go vet（六包） | rc1＝**预存** O-VET-FEISHU-STICKY（feishu_sticky_test.go／feishu_sticky_modes_test.go unkeyed fields，7 处；两文件对新 main c3423c47 零差量，组长已登记 main 同报，非 B4） | evidence/b4-vet.log |
| go vet（核心五包 kbpoc/datad/kbwire/cmd×2） | rc0 | evidence/b4-vet-scoped.log |
| PG strict（kbpoc/datad/kbwire/m8，-p=1，HUB_TEST_PG_STRICT=1 SKIP_OK=0） | kbpoc ok 38.411s／datad ok 14.200s／kbwire ok 6.376s（首跑即绿）；m8 首跑 1138.086s 唯一红＝TestSessionDiagnosticsRevokeAndShutdownReasons/revoked（1s waitFor 负载敏感，见下注），**m8 整包复跑 ok 1314.383s rc0**；SKIP_OK=0 严格模式零跳过 | evidence/b4-pg-strict.log＋b4-pg-strict-m8-rerun.log＋.meta |
| openspec validate --all --strict | 95 passed／0 failed（95 items） | evidence/b4-openspec.log |
| 浏览器双引擎（chromium＋webkit） | chromium 153.0.8010.12：9/9 PASS；webkit 26.6：9/9 PASS；skip 0；serverExited true；runner rc0 | evidence/browser/RESULT.json＋各引擎 RESULT.json |
| run-build-tests.sh 全门 | **第三跑 rc0：BUILD_TESTS_OK helper_profiles=2 python=27 shell=2**（claude 1497 rc0＋codex 1497 rc0，三质量闸绿，10:33Z～10:49Z）；首跑／第二跑 rc1 均 claude 唯一红同一格（见下注，原样保留） | evidence/b4-canonical-a3.log＋.meta；首跑 b4-canonical.log、第二跑 b4-canonical-rerun.log |

**canonical 唯一红注记（预存自更新时序族，非 B4 引入）**：claude profile 的 `test_actual_hung_candidate_deadline_is_independent` 以 `now=time.time()-119.8` 武装候选（距 120s deadline 仅 0.2s 余量），整套件高负载上下文下候选子进程未在窗口内起跑 ⇒ marker 文件未写 ⇒ FileNotFoundError。两次整门（首跑＋复跑）claude 均唯一红此格、codex 均 1497/1497 rc0。判定依据：
- B4 对 tools/sessionhelper/ 与 scripts/run-build-tests.sh **零差量**（对新 main c3423c47）；
- 单格探针：B4 树与干净 main 树（/tmp/qw-b4-main，detach c3423c47）同环境交替各 10 轮，**20/20 全绿**（loadavg≈11）⇒ 红只现于整套件负载上下文，与 r64a guide_staging「负载敏感时序窗」同型；
- 干净 main 整门对照（/tmp/qw-b4-main，detach c3423c47，同 env -i 配方，10:09Z～10:27Z，loadavg≈11）：**rc0，BUILD_TESTS_OK helper_profiles=2 python=27 shell=2**，claude／codex 均 1497 rc0（b4-main-canonical.log＋.meta）⇒ 该格为概率性负载时序窗（0.2s 余量），非确定性红；helper 代码零差量 ⇒ 非 B4 引入；
- 该测试属组长已登记的自更新时序观察族（O-SELFUPDATE-10S，归属未定，集成时 10 轮对照）。
处置：首跑／第二跑红原样保留不重写；第三跑整门 rc0（含 python27／shell2）；不在本批修 helper。登记观察 O-SELFUPDATE-HUNG-02S（0.2s 余量格在整套件负载下概率性超时，helper 零差量、main 同配方整门绿、单格 20/20 绿；与 O-SELFUPDATE-10S 同族，归集成时对照定归属）。

**m8 首跑唯一红注记（负载敏感预存机制，非 B4 引入）**：`TestSessionDiagnosticsRevokeAndShutdownReasons/revoked` 在整包高负载下 1s waitFor「lifecycle reason」超时（session_diag_test.go:237；该测试历史读数通常 0.15s 级，r62 集成证据多轮 pass）。判定依据：session_diag_test.go 与会话诊断/撤销路径文件对新 main c3423c47 **零差量**；B4 对 hub.go 仅＋3 行（KBReader 字段＋configureKBRead 调用），且 DW_KB_READ_ENABLED 未设时 configureKBRead 首行即 return（测试环境零作用）。处置：整包静载复跑取绿读数（b4-pg-strict-m8-rerun.log），首跑红原样保留不重写；登记观察 O-M8-SESSIONDIAG-1S-LOAD（1s 硬等待在整包负载下可超时，机制预存，归后续加固，不在本批修）。

## 五、撤修刀（8 Go＋2 浏览器，全部红在具名业务断言）

Go overlay 刀（evidence/run-knives-b4.py，baseline0/mutant1/restore0）：

| 刀 | 包 | 变异 | 红断言测试 |
| --- | --- | --- | --- |
| K-B4-NOCRED | datad | convey 去掉凭据角色校验 | TestKBReadNonHubCredentialRejected |
| K-B4-SERVICEACCOUNT | datad | convey 放行 ServiceAccount | TestKBReadServiceAccountRejected |
| K-B4-ROLETRUST | datad | convey 保留断言 Role | TestKBReadHubCredentialConveysPrincipal |
| K-B4-SCOPED | datad | KB-scoped 仍注册 legacy 面 | TestKBScopedNonKBRoutesHidden |
| K-B4-UNIFIED | datad | ErrKBHidden 改泄露性错误 | TestKBReadUnifiedDeny |
| K-B4-EMPTYSET | kbwire | 零授权改「成功＋空集」 | TestReadAdapterZeroGrantUnifiedDeny |
| K-B4-NOSTORE | datad | 去掉 no-store | TestKBReadNoStore |
| K-B4-METHOD | m8 | 去掉 GET-only 守卫 | TestKBReadMethodGuard |

浏览器变异刀（双引擎各跑，evidence/browser-mutations/）：
- 新 runner 登记：`tools/kb-phase1/run-kb-b4-browser.py --out <evidence>/browser`（chromium＋webkit 各一套件；env 供 NODE_PATH=playwright、PLAYWRIGHT_BROWSERS_PATH、PW_WEBKIT_EXECUTABLE=已复核本地 wrapper；缺引擎 rc3＝环境非 skip；冻结全局 runner tools/run-browser-regressions.py 与 PWA 零改动）。
- `--mutation=html`（escaped 文本节点→innerHTML）：chromium rc1／webkit rc1，红在 **KB_XSS_ESCAPE**（注入节点存在＋window.pwned 执行）。
- `--mutation=anchors`（锚列表 li.textContent→li.innerHTML，夹具锚含 img onerror 载荷）：chromium rc1／webkit rc1，红在 **KB_XSS_ESCAPE**「no executable/remote node in detail」。
- 基线双引擎 9/9 绿（KB_NO_STORE／READONLY_METHOD／COORDINATES／READONLY_DOM／XSS_ESCAPE／ANCHORS_TEXT／UNIFIED_DENY／CACHE_EMPTY／NO_REMOTE）。
- 诚实注记：初稿第三把「coordinate」变异（坐标 a.textContent→innerHTML）因坐标串不含 HTML 而空转，已替换为 anchors 刀并重跑；不以空转刀计数。

## 六、边界与 B6 交接（如实列）

1. **每请求刷新成本**：QueryPage/Fetch 每次 RefreshVerifiedLocal（LOCK_NB 非阻塞、fail-closed、不与采集器死锁），正确但高频读有成本；B6 可优化为代次通知缓存。
2. **启动顺序**：NewReadAdapter 要求 4 ref 全部已采集成功才启动读者面（fail-closed）；B6 部署须先跑采集器成代再起 datad-kb 单元。
3. **合并 top-K 无分页 cursor**：ReadAdapter 合并 4 ref top-K，cursor 参数忽略（每 ref cursor 绑定在 B3 Provider 层已实现并复核）；跨 ref 统一分页留后续片，不宣称已支持。
4. **新增 env**：DW_KB_REPOSITORY／DW_KB_DATAD_ADDR／DW_KB_DATAD_TOKEN_FILE（§二申报），生产值随 B6 GO 由 prodops 核定。
5. **生产开通归 B6/prodops**：dw123 建用户/目录/单元、hub-kb-reader 生产 token、反代路由；本批只用隔离测试 token，未触现网。
6. **预存观察**：O-VET-FEISHU-STICKY（main 同报，组长已登记）不在本批修。

## 七、证据索引

`evidence/`：b4-chain.meta（门链时间线）、b4-build.log、b4-vet.log、b4-vet-scoped.log、b4-pg-strict.log、b4-openspec.log、b4-browser.log＋browser/（双引擎 RESULT.json）、b4-canonical.log、run-knives-b4.py＋knives-run.log＋KNIVES-RESULT.json＋K-B4-*-｛baseline,mutant,restore｝.log、browser-mutations/（html/anchors×双引擎＋基线复核）。SHA256SUMS 覆盖本报告与全部证据。
