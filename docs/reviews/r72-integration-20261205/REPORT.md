# S-R72-INTEGRATION 交件报告（r72 集成候选）

- 派单：组长 opus50tc2k.zzc，request_id dw-dlv_364dacaa5044dfe7bf6bd547a75dc966（2026-12-05T15:36Z）。
- 分支：qwen38mvb4/r72-integration-20261205；基 main c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。
- 状态：草稿（第 7 件待组长补发 commit；整套门在第 7 件并入后跑）。
- 零暴露门口径：组长 2026-12-05T16:30Z 裁定 A（dw-dlv_10a338106245945c0df15c6a235f5f7e），lite 3 条记「行为零暴露例外」，条件见 §5。

## 1. 合并序（按 commit、--no-ff、不改被并件）

| 序 | 件 | 被并 commit | merge 提交 | 复核锚 |
|---|---|---|---|---|
| 1 | 文件树 B P3 | a8e37a9bf98f8329759891a68c23aff34ee97a55 | 11db9c6fb | coder56 PASS 49cd1d33 |
| 2 | 投递积压 P2b+P2c+P2d-a+b | c1b190edeca9a0685c68792da4ce8bd3d6242960 | 2794ac36f | coder56 PASS 535277b8 |
| 3 | S-FIX ext-cap race | 1a57e59391c0123a688aa1bfd258b00532eb9f63 | 35d4f4f59 | k31 PASS 62f4d113 |
| 4 | S-FIX R14 fakeclock | a4e7c548172056f4b83795b5062882156b533cb0 | 817e891aa | k31 PASS 2414a5c5 |
| 5 | KB 一期 B2+B3 | f70b1914b8a79ae890f175b820ea6b4df5a4845d | 6453f7382 | k31 PASS f031c3ed |
| 6 | lite L01–L03 | 2995607f5592f9ec25d718d8d394ddef42b44672 | ea4ecd28f | qwen PASS c2888284 |
| 7 | 飞书图片首片 B1–B6 | 待组长补发 | — | togpt60 B6 复核中 |

排除项核验：f9f4de80（P2d-c）与 e2f6b83a/58a1c3d7（KB B4）均非候选祖先（组长已核；交件前再核一次）。

## 2. 冲突解法（merge 6，逐处）

文本冲突 9 文件＋语义冲突 2 处，全部取并集、按最终号更新，未删断言、未放宽：

1. internal/store/migrate/migrate_test.go（6 hunks）：PG 账本并集 28 条（0123_repo_grants＋0126_extconsole_session）；两处 want 名单插 0126；并发格 27→28（原24＋0120＋0122＋0123＋0126）；终态账 27→28；空转二十七→二十八。
2. internal/store/migrate/ledger_test.go（3 hunks）：Hub 域 Applied 名单插 0126、二十六→二十七；空转 26→27；轨A 68→69 表（54＋6＋6＋2＋1）；trackA 过滤器补 0126；注释「Hub 域二十四条」更正为二十七条。
3. internal/store/migrate/domains_test.go（6 hunks）：hub 名单与两处 Applied 名单插 0126；账 26→27；fixture ＋55→＋56 表、＋24→＋25 条；过滤器补 np_extconsole_session。
4. internal/store/migrate/consent_test.go（2 hunks）：0108 格与 R70 格 deployed/before 25（27−2）、Applied 保留 HEAD 双条目（0108＋0123／0120＋0123）、Skipped 24→25、after/repeated 26→27；before 断言补 0126 digest 检查（lite 侧行）。
5. cmd/workpulse/migrate_refuse_test.go：wantMigrations 并集（0123＋0126），计数断言动态 len(wantMigrations) 不变。
6. internal/m8/claim_client_integration_test.go：Applied 名单插 0126。
7. cmd/workpulse/console_routes.go：两边逻辑都保留——tree-b 9 条 repo 路由（RequireConsolePrincipal／PlatformAdmin 包裹原样）＋ lite prefixHub.RegisterExternalConsoleRoutes(mux)（注册顺序：repo 路由后、default-rules 前）。
8. internal/m8/hub.go：两边字段都保留——deliveryCustodyMu/deliveryCustodyCursor（P2d）与 ExternalConsole/ExternalConsoleLogin（lite）；extconsole import 自动合并已在。
9. deploy/test_build_entrypoints.py：库存 110/114 → 115＝union109＋P2d 1＋L01 2＋L02 3；lite assertIn 块全保留。
10. 语义冲突 internal/store/migrate/extconsole_test.go（lite 新增、无文本标记）：hub-minus-0126 钉值 25→26（并集后 27−1）。
11. 语义冲突 internal/version/helper_0233_test.go（允许清单，测试自注「集成席在独立复核后补 PASS 坐标」流程）：
    - ＋21 条 lite 路径（install-lite.sh、run-lite.sh、package_release.py、sessionhelper/launch.py、sessionhelper/mcp_shim.py、8 个 lite_* 模块、3 个 fixture、5 个 test_lite_*）：SOURCE 6a28dbda、独立 PASS c2888284（review/qwen38mvb4/lite-l01-l02-review-20261204，冻结 tip 2995607f）。config.py 亦经 lite L02 修订，路径已列 R70 组，不重复登记。
    - ＋tests/test_delivery_withdraw.py：P2d 3184e6a1b 新增，随被审 commit c1b190ed 经 coder56 PASS 535277b8；P2d 自身门只跑 store/m8 未及 internal/version，集成席补坐标。
    - S-HELPER-PROGRESS-CLOSE 三路径注释补 PASS 坐标 535277b8（dedfbd85b 为 c1b190ed 祖先，已核）。
    - lock 摘要断言（5ef8d581…）与其余断言未动。

自动合并件核验：scripts/helper-test-files.txt 115 行（109＋withdraw＋5 lite）；tools/run-browser-regressions.py 并集（main 92 套→106 套：＋10 tree-b/inbox-lag、＋4 lite、PGTEST_BIN 透传）；cmd/workpulse/console_routes_test.go 全扫描动态（112 钉值为 spec/task 子集，不受影响；lite L03_UNWIRED_EXTERNAL_ROUTES_FAIL_CLOSED 格保留）。

## 3. 版本位

0.2.3.57 单独提交（第 7 件并入后）：VERSION、internal/version/version.go、internal/version/helper_0233_test.go（2 处）、tools/sessionhelper/sessionhelper/__init__.py、tools/sessionhelper/tests/test_setup.py、tools/sessionhelper/tests/test_sessionhelper.py（2 处）、tests/pilot-project-context/local_context_roundtrip.py（2 处）。页面源码不写版本号。

## 4. 门（整套在第 7 件并入后跑；读数待补）

- build.sh：SOURCE_COMMIT＝候选 tip，env -i，官方钉定工具链（readlink＋go version 记 TOOLCHAIN.txt；Ubuntu go1.22.2 不算）。
- PG strict 整包：cmd/workpulse、internal/m8、internal/store、internal/datad＋被并件涉及包；SKIP 具名带原因。
- openspec validate --all --strict。
- 全量浏览器 runner 双引擎（并集套数登记；WebKit 缺库如实 ENV NOT_RUN）。
- 迁移顺序升级实跑：SQLite 0086、PG 0123/0125/0126，空库与 main 现网形状库各一次（探针源码与读数入证据）。
- 默认关零暴露探针：见 §5。

### 4.1 预检（1～6 并完，正式门前的早期信号）

| 项 | 读数 | 日志 |
|---|---|---|
| go build ./... | rc0 | gates/pre-build.log |
| internal/store/migrate 整包 PG strict | ok 419.110s | gates/t-migrate.log |
| internal/extwire 整包 PG strict | ok 61.083s | gates/t-migrate.log |
| internal/version 整包 | ok 3.135s（允许清单补坐标后） | gates/t-version2.log |
| workpulse 路由全扫描＋migrate refuse 三格 | ok 50.968s | gates/t-wp.log |
| m8 外部 console＋device claim PG | ok 114.397s | gates/t-m8.log |
| deploy/test_build_entrypoints.py | 17/17 OK | gates/pre-entrypoints.log |
| openspec validate --all --strict | 104 passed / 0 failed | gates/pre-openspec.log |
| internal/store 整包 PG strict | rc0（321＋482＋53s 三段） | gates/pre-internal-store.log |
| internal/datad 整包 PG strict | rc0（14s） | gates/pre-internal-datad.log |
| internal/m8 整包 PG strict 预检 | rc1：3 FAIL（extcap＝PATH 环境，修正后绿；另两真红见 §4.2） | gates/pre-internal-m8.log |
| cmd/workpulse 整包 PG strict（修正 PATH 后） | rc0（1249.508s） | gates/pre2-cmd-workpulse.log |

### 4.2 真红停报（12-05T17:45Z 已报组长，request 848699a0a9a54b9ab5e474a13d47b6bd，delivery dw-dlv_f23992681cf8e89afb9a7891cbfc4229）

**红一：m8 同 request_id 跨 CLI 去重回归 —— 归因件2（c1b190ed，产品树＝P2d SOURCE b260fe25，其间仅 docs 提交 c1b190ede）。**

- TestHostedBodySendSameRequestIDAcrossCLIProcesses：hosted_body_send_test.go:176，2 wire deliveries / 1 committed creations（不变量：350ms 窗口恰 1 条）。
- TestReceiverBacklogSlowQueriesDoNotDelayOriginalDoubleCLI/delay：3 wire / 1 creation；/hang：HOSTED_DIAGNOSTIC phase=first_cli_acceptance class=TimeoutError。

同环境 bisect（PG strict、GOMAXPROCS=2、同隔离）：

| 树 | Ubuntu go1.22.2 | 官方钉定 go1.22.2 | 日志 |
|---|---|---|---|
| main c3423c47 | 绿 rc0 | 绿 rc0 | gates/main-m8-reds.log、gates/bisect-main-official.log |
| merge1 11db9c6fb（仅 tree-b） | 绿 rc0 | — | gates/bisect-m1.log |
| merge2 2794ac36f | 红 rc1 | — | gates/bisect-m2.log |
| c1b190ed 单独（main＋backlog） | 红 rc1 | 红 rc1 | gates/bisect-item2.log、gates/bisect-item2-official.log |
| 候选 ea4ecd28 | 红 ×3（整包／隔离并行／隔离串行） | — | gates/pre-internal-m8.log、gates/pre2-m8-reds-par.log、gates/pre2-m8-reds.log |

⇒ 非 tree-b 交互、非工具链差异；件2 产品差量引入。日志机制：第二 CLI 连接 lease release decision=requeue reason=session_reconnected released=0 后重投（main 亦有该行但绿）。嫌疑面：delivery_custody.go（新）、delivery_withdraw.go（新）、hub.go ±157、inbox_lag.go ＋124、delivery_ack_v2 queued 分支、fresh_target_delivery.go defer revalidateDeliveryCustody。件2 自家门证据（p2d-ab-r2 pg-m8.json，1130 pass）记两测试 PASS ⇒ 环境／时序差异或负载敏感，候组长路由。本席不改被并件。

**红二：console_mobile 源文锚断裂 —— 归因件6（lite L03 commit 3180b5a26，含于冻结 2995607f）。**

- lite 改 console_login.go HandleConsoleLoginPage：fmt.Fprintf(w, ` → fmt.Fprintf(h.legacyLoginWriter(w), `。
- main 套件 console-mobile-regression.js:53 以旧锚抽取登录页源文 ⇒ AssertionError（浏览器启动前）。
- 核：2995607f 源文新锚 1 处旧锚 0 处；同 commit 套件仍钉旧锚 ⇒ 件6 单独即 break。lite 自家门与 L01～L03 复核均未要求跑该套，集成并集门捕获。
- 提案（候裁定）：test-only 更新抽取锚为 fmt.Fprintf(h.legacyLoginWriter(w), `（抽取字节不变、零断言放宽），或退 coder56 随件6 返工。

### 4.3 浏览器预跑（108 套，aggregate rc3）红套分类

| 套 | 初读数 | 分类 | 修复后复跑 |
|---|---|---|---|
| lite_external_console_webkit | rc1 TLS support is not available | 环境：缺 GIO_EXTRA_MODULES（12-03 全量门先例带 /tmp/r67supp-h2-tls/gio） | rc0（deployments=2 failed=0）gates/tlsfix-lite-ext-webkit.log |
| console_view_startup_webkit | rc1 同上 TLS | 同上 | rc0 gates/tlsfix-view-startup-webkit.log |
| renderer_idle_stream_http2_webkit | rc3 ENVIRONMENT_UNAVAILABLE TLS | 同上 | rc0 gates/tlsfix-http2-webkit.log |
| mcp_zero_consent | rc1 isolated Hub failed | 环境：launcher 不认 PGTEST_BIN、隔离 HOME 缺内嵌 PG 缓存、Maven 被阻；main 同环境同红（gates/zc-main.log rc1）⇒ 预存 | 补 .embedded-postgres-go 符号链接后 rc0（四模式 realHub/realTemporaryPG 全 true）gates/zc-rerun2.log；首红原文 gates/zc-first-red-hub-stdout.log |
| history_capacity_webkit | rc1 waitForFunction 30s 超时 | 负载敏感（并行 runner 期间）；单跑 rc0 9/9 | gates/hist-webkit-rerun.log rc0 |
| console_mobile | rc1 锚缺失 | 真红，见 §4.2 红二；已按裁定修（§4.5） | 修后 rc0 passed=38 failed=0；main 对照 rc0 passed=38 failed=0（断言数相同）gates/mobile-candidate-fixed.log、gates/mobile-main.log |

其余 102 套 rc0。套数更正：并集 108＝main 92＋文件树 B 10＋lite 4＋P2bc 2（inbox_lag_chromium/webkit，efc9bf9c 注册）；此前进度信「106」为误计，以本表与 browser-pre-receipt.json（108 行 suite rc）为准。正式全量门（第 7 件后）环境须带 GIO_EXTRA_MODULES 与隔离 HOME 缓存链接。

### 4.4 环境节（裁定三：三处环境修正，变量值／来源／何时加）

| 修正 | 值 | 来源 | 何时加 |
|---|---|---|---|
| GIO_EXTRA_MODULES | /tmp/r67supp-h2-tls/gio | 本席 12-03 文件树 B P1 复核全量门先例（review/qwen38mvb4/view-file-tree-b-p1-review-20261203 REVIEW.md 环境行）；WebKit WPE 的 gio TLS 模块补充目录，缺则 https 页面「TLS support is not available」 | 12-05T17:4xZ 浏览器预跑三 https WebKit 套红后补入复跑环境；正式全量门环境须带 |
| 隔离 HOME 内嵌 PG 缓存 | ln -s /home/is3/.embedded-postgres-go /tmp/qw-r72-bt/.embedded-postgres-go | 12-03 先例（mcp_zero_consent launcher 不认 PGTEST_BIN，隔离 HOME 缺缓存则 pgtest 拉 Maven 被网络阻） | 12-05T17:4xZ zc-rerun 红后补；zc-rerun2 rc0 |
| PATH 前置 venv | PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin | 系统 python3 缺 websockets，TestExternalTargetOldAndNewHelperPG 与 helper 相关格需要 venv python3 | 12-05T17:0xZ 首次 workpulse/m8 预检红后修正；pre2 系列与全部对照均用此 PATH |

首红原文均留：gates/pre-internal-m8.log（extcap ENV 红）、gates/zc-first-red-hub-stdout.log（Maven 被阻）、browser-pre.log（TLS 三套）。复跑读数：gates/tlsfix-*.log、gates/zc-rerun2.log、gates/pre2-m8-reds.log（extcap 修正后绿）。

### 4.5 console_mobile 锚修（裁定二批准；独立提交 9cfb1e227058152418f645e94dc6523b5d7b6f69）

- 只改 view-service/console-mobile-regression.js 第 53 行抽取锚：fmt.Fprintf(w, ` → fmt.Fprintf(h.legacyLoginWriter(w), `。产品代码零改动、零断言删改。
- 来源：lite L03 commit 3180b5a26（冻结 2995607f）改写 console_login.go HandleConsoleLoginPage 的 writer 包装；登录页模板字节未变。
- 抽取字节证据（evidence/mobile-anchor/EXTRACTION-SHA256.json）：main 旧锚抽取 raw sha256 1a4fa9550fdaf1c4969697ee0b0b352f26f1503deb37b5bdaee5efd571e519db（2271 字节）、served sha256 c480e1bc86821a6035193a9311d6e57759861df859b68048d16bcde193ecfcd9（2285 字节）；候选新锚抽取两者逐字相同 ⇒ 与 main 抽取结果零差。
- 套件读数：修后 rc0 passed=38 failed=0；main c3423c47 同环境 rc0 passed=38 failed=0（断言数相同）。
- 撤修刀：锚改回旧值 ⇒ rc1红在 AssertionError「fmt.Fprintf(w, ` missing」（template 锚断言，浏览器启动前）；恢复后文件 sha256 与修后逐字节一致（evidence/mobile-anchor/mobile-fixed-file.sha，sha256sum -c OK）。gates/mobile-knife-revert.log/.rc。
- togpt60 集成复核单列核此提交。

### 4.6 P2bc 归因读数与退路试合（裁定一）

**P2bc 三轮（efc9bf9c8，同环境 GOMAXPROCS=2、PG strict、-run 精确名）：rc0／rc0／rc0，每轮 4 RUN（用例数非 0），两测试全 PASS** ⇒ 回归在 P2d 段（efc9bf9c..b260fe25 产品差量），非 P2bc。已 send.py 抄送 k31t2075 与组长（request 45afa7ab854a45a382bfbb0c11872ffd／4b73f43500914ffe846329f155cc65dd，均 hub_durable_queued）。日志 gates/p2bc-round1/2/3.log/.rc。

**退路试合 v1（去件2，已被 17:57Z 裁定改窄取代；留档）**：/tmp/qw-r72-fallback，基 main c3423c47，按 1→3→4→5→6 序 --no-ff 试合。本地提交 9d9a68b86（detached，不推）。
- 冲突面：仅 merge6 七文件（console_routes.go、migrate_refuse_test.go、claim_client_integration_test.go、consent/domains/ledger/migrate_test.go）；件2 无 PG 迁移，七文件取实际候选解（已核零件2 引用）即成立。
- 件2 专属面回退：SQLite 0086_delivery_withdraw 不存在（回 main 84 件）；entrypoints 库存 114（109＋L01 2＋L02 3）；helper_0233 允许清单去件2 四条（inbox_lifecycle/inbox_progress/test_inbox_progress/test_delivery_withdraw）、补 lite 21 路径（与实际候选同块）。
- 可行性读数：go build ./... rc0（gates/fb-build.log）；允许清单测试 rc0（gates/fb-allowlist.log）；entrypoints 17/17 rc0（gates/fb-entrypoints.log）；**两回归测试 rc0 绿**（gates/fb-m8-reds.log）⇒ 去件2 后其余各件独立成立。
- 注意：退路若启用，console_mobile 锚修（§4.5）同样适用（件6 仍在），须随退路候选带上；浏览器 runner 并集仍 106 套（件2 零新增套）。
- 触发条件：件2 修复未在 12-06T12:00Z 前复核通过 ⇒ 组长裁退路，本席按此出候选。

**退路试合 v2（改窄：件2′＝P2bc efc9bf9c8e8ecf3804b2882c6082af4832142dd5，k31 PASS 3ab20473；组长 17:57Z 裁定 dw-dlv_b3781ba40a8c3d07197b7c3c85d3a887）**：同工作树重置 main 后按 1→2′→3→4→5→6 序 --no-ff。1～5 零冲突；merge6 冲突 8 文件（v1 七件＋hub.go）。
- hub.go：P2bc deliveryCustodyMu/Cursor 字段与 lite ExternalConsole/ExternalConsoleLogin 字段并集（同实际候选解法）。
- 七文件（console_routes.go、migrate_refuse_test.go、claim_client_integration_test.go、consent/domains/ledger/migrate_test.go）：P2bc 零迁移零路由，取实际候选解（已核零件2 引用）。
- P2d 专属面回退：SQLite 0086_delivery_withdraw 不存在；delivery_withdraw.go 不存在；entrypoints 114、manifest 114（去 test_delivery_withdraw.py）；helper_0233 允许清单＝P2bc 三条（inbox_lifecycle/inbox_progress/test_inbox_progress，PASS 坐标改注 k31 3ab20473）＋lite 21 路径，无 withdraw 条。
- console_mobile 锚修（§4.5）随退路带上（件6 仍在）。浏览器并集 108 套（P2bc inbox_lag 两套在）。
- 验证（GOMAXPROCS=2 同环境）：go build ./...、允许清单测试、entrypoints、两回归测试 ×3 轮 —— 读数 gates/fbn-*.log（待收）。仍只本地、不推。
- 主路不变：k31 修复件到、coder56 复核过即并修复件（c1b190ed 之上新分支，不带 P2d-c）。

## 5. 默认关零暴露门（裁定 A 例外节）

探针：probes/zz_r72_probe_test.go（临时件，不入候选产品树；与 run 同一注册路径 wireNewPlatform＋registerConsoleRoutes，默认关 env）。两侧读数：probes/probe-main.json（main c3423c47，222 条）、probes/probe-candidate.json（候选最终 tip，待第 7 件后重跑）。

注册表差集（候选−main，逐条标来源）：

| 路由 | 来源 | 本门处置 |
|---|---|---|
| GET /api/console/repos | 文件树 B | 设计常开、handler 层授权，不属本门 |
| GET /api/console/repo-branches | 文件树 B | 同上 |
| GET /api/console/repo-tree | 文件树 B | 同上 |
| GET /api/console/repo-preview | 文件树 B | 同上 |
| GET /api/console/repo-image | 文件树 B | 同上 |
| GET /api/console/repo-download | 文件树 B | 同上 |
| GET /console/repo-grants | 文件树 B | 同上 |
| GET /api/console/repo-grants | 文件树 B | 同上 |
| POST /api/console/repo-grants | 文件树 B | 同上 |
| GET /console/ext/{seatID} | lite L03 | 行为零暴露例外（裁定 A） |
| GET /api/console/ext/{seatID}/session | lite L03 | 行为零暴露例外（裁定 A） |
| POST /api/console/ext/{seatID}/logout | lite L03 | 行为零暴露例外（裁定 A） |

例外实测（默认关，无凭据）：三路径均 404，响应体与 main 兜底逐字节相同（"404 page not found\n"）；仅多五个安全响应头：
- Cache-Control: no-store
- Referrer-Policy: no-referrer
- X-Frame-Options: DENY
- Content-Security-Policy: default-src 'none'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'
- X-Content-Type-Options: nosniff

裁定条件 2：第 7 件并入后差集若多出任何非文件树 B、非上述 3 条的路由（含图片占位）⇒ 门红停报。KB（B4 不在 r72）与图片新入口路径两侧 404 对照随最终探针读数。

## 6. 具名观察（出红须附 main 同环境对照）

O-ADMISSION-WINDOW、O-DRC-BUDGET、O-USAGE-FALLBACK、O-M8-SESSIONDIAG-1S-LOAD、O-SELFUPDATE-HUNG-02S、O-INBOX-LAG-EXPIRY-CLOCK。其余任何红即停报。

## 7. 交件坐标（待补）

集成 tip、解冲突提交、版本位提交、helper/workpulse 产物 SHA、TOOLCHAIN.txt、SHA256SUMS、ls-remote 原行。
