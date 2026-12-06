# S-R72-INTEGRATION 交件报告（r72 集成候选）

- 派单：组长 opus50tc2k.zzc，request_id dw-dlv_364dacaa5044dfe7bf6bd547a75dc966（2026-12-05T15:36Z）。
- 分支：qwen38mvb4/r72-integration-20261205；基 main c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。
- 状态：7 件全并＋两件 routed 修复（件2 去重 c96ff1ba／件5 kbpocdemo 8f4afe0b，组长 21:18Z／21:42Z 放行）＝9 merges（第 7 件组长 18:07Z 放行 dw-dlv_b3ec7097d7db8654bfd8bd0d8865cb30）；产品检查点 T3＝a73d2715c010f4ae8b0df18314b7e9773056bfa1（merge7 跟进修正 d0ed8ddbe＝T2 留档见 §2.B，两修复并入后前进至 T3）；整套门在 T3 按串行纪律跑（§4.14）；identity 门尾安静隔离 count=3 红经停报由组长 02:56Z (a) 裁定登记观察、不阻断（§4.15）。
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
| 7 | 飞书图片首片 B1–B6 | 3ef678d73801f2578f6fcc9d0830bf90486035be | f056dba09 | togpt60 B6 增量 PASS 95f09525 |
| 8 | 件2 去重修复（routed fix，c1b190ed 后继，不含 P2d-c） | c96ff1ba46a2ab75aa6124b7911ef80134a058ec | ef7a95fce | coder56 PASS ba3cc9a3（组长放行 dw-dlv_ada6eeb5a40de792586f2c571d1925a1） |
| 9 | 件5 kbpocdemo v3 刷新（routed fix，f70b1914 后继，不含 B4） | 8f4afe0b3697c4e852393f20d043d2895b4f1c37 | b6a7fda34 | k31 PASS de7242d8（组长放行 dw-dlv_1f244b940cf48bd151d1dad80a8f53f0） |

排除项核验：f9f4de80（P2d-c）与 e2f6b83a/58a1c3d7（KB B4）均非候选祖先（组长已核；交件前再核一次）。

两决断落定（组长 12-05T22:2xZ 两封放行信）：件2、件5 均走主路，**2026-12-06T12:00Z 决断点作废**，退路试合（§4.11）仅留档不启用。merge 8/9 均无文本冲突（修复件为被并已并 commit 的直系后继）。集成侧补提交 a73d2715c：helper_0233 允许清单审计注释补登去重修复 PASS 坐标（c96ff1ba／coder56 ba3cc9a3）；修复所改四路径 ipc_listener.py／outbound_recovery.py／send_dingwei.py／test_delivery_status.py **均已在允许清单内，无新增条目、无断言改动**（组长「若需补」条件未触发，按流程列出坐标）。产品检查点 T3＝a73d2715c。

## 2. 冲突解法（逐处）

### 2.0 merge 6（lite）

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

自动合并件核验：scripts/helper-test-files.txt 115 行（109＋withdraw＋5 lite）；tools/run-browser-regressions.py 并集（git 逐件核：main 94＋tree-b 8＋P2bc inbox_lag 2＋lite 4＝108 套，图片零新增；PGTEST_BIN 透传）；cmd/workpulse/console_routes_test.go 全扫描动态（112 钉值为 spec/task 子集，不受影响；lite L03_UNWIRED_EXTERNAL_ROUTES_FAIL_CLOSED 格保留）。

### 2.A merge 7（飞书图片首片，f056dba09）

文本冲突 8 文件＋语义冲突 2 处，全部取并集、按最终号更新，未删断言、未放宽（解法脚本 /tmp/qw-r72-merge6/resolve7.py，先在 /tmp/qw-r72-trial7 试合 135b50a6f 验证）：

1. PG 账本并集＋0125_feishu_inbound_media（最终 0123＋0125＋0126，Hub 域 28 条、全账 29 条）：
   - migrate_test.go：entries/rows/Skipped 28→29（二十九）；两处 want 名单在 0123 与 0126 之间插 0125。
   - ledger_test.go：Hub 域 27→28（二十八）；轨A 69→70 表（54＋6＋6＋2＋1＋1）；entry.Name 链＋0125。
   - domains_test.go：Hub 27→28；fixture ＋56→＋57 表、＋25→＋26 条；过滤器补 np_feishu_media_binding。
   - consent_test.go：deployed/before 25→26（R70_DEPLOYED_PG26）、Skipped 25→26、after/repeated 27→28（R70_PG28_LEDGER）；before 行补 0125 digest 检查；Applied 保留 HEAD 双条目。
   - migrate_refuse_test.go／claim_client_integration_test.go：名单插 0125。
2. deploy/test_build_entrypoints.py：115→118＝union109＋P2d withdraw 1＋L01 2＋L02 3＋图片 3（test_feishu_media、test_feishu_media_input、test_feishu_image_fullchain）；lite assertIn 块全保留。
3. internal/version/helper_0233_test.go：允许清单并集＝P2d 三条＋withdraw（PASS 535277b8）＋lite 21 路径（PASS c2888284）＋图片 8 路径（PASS b8ea94b3＋B6 95f09525）；package_release.py 只列一次（lite 块），图片块注明去重；lock 摘要断言未动。
4. console_routes.go／hub.go 自动合并：图片零新增 console 路由（仅飞书 ingress，DW_FEISHU_INBOUND_IMAGE_ENABLED 默认关）；hub.go 保留 tree-b/backlog/lite 字段＋图片 FeishuInboundImage* 字段。
5. fileservice 内部 mux 新增 token 门 /internal/files/feishu-media（IssuerToken，与既有 clarification-images 同类；不属 console 注册表探针面，§5 注明）。

### 2.B merge7 跟进修正（独立提交 d0ed8ddbe42695d3b4f0abd7cb06f3b0bc47dbcb，test-only）

trial7 整包 migrate 验证（gates/t7-migrate.log，rc1）暴露两处语义钉值漏改＋merge7 误纳三件临时探针：

1. domains_test.go:239 Hub 侧账数 len(rows) != 27 → 28（报错文案已改「二十八」而数字漏改）。
2. extconsole_test.go:28/71 L03 previous/Skipped 26 → 27（hub-minus-0126＝28−1）。
3. git rm 三件被 merge7 git add 误纳产品树的临时探针（cmd/workpulse/zz_r72_probe_test.go、internal/store/migrate/zz_r72_pg_upgrade_test.go、internal/store/zz_r72_sqlite_upgrade_test.go）；证据副本保留在 probes/ 目录。

验证：两原红测试 PG strict 复跑 ok 76.968s（修前红原文 gates/t7-migrate.log）。产品代码零改动、被并件零改动。产品检查点由 1481f8496 前进至 d0ed8ddbe；build/PG 链在新检查点重跑（旧 T 半成品日志留档 aborted-T/）。

## 3. 版本位

0.2.3.57 单独提交 1481f8496384e592fdb2db459ba83d4396104177（第 7 件并入后；7 文件 10 钉值）：VERSION、internal/version/version.go、internal/version/helper_0233_test.go（2 处）、tools/sessionhelper/sessionhelper/__init__.py、tools/sessionhelper/tests/test_setup.py、tools/sessionhelper/tests/test_sessionhelper.py（2 处）、tests/pilot-project-context/local_context_roundtrip.py（2 处）。页面源码不写版本号。

## 4. 门（整套在产品检查点 d0ed8ddbe 跑；最终读数见 §4.7）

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

其余 102 套 rc0。套数更正（git 逐件 SUITES 计数）：并集 108＝main 94＋文件树 B 8（repo_tree_admin/copy/panel/preview 各双引擎）＋P2bc 2（inbox_lag_chromium/webkit，efc9bf9c 注册）＋lite 4；图片件零新增套。此前进度信「106」「main 92＋tree-b 10」均为误计，以本表与 browser-pre-receipt.json（108 行 suite rc）为准。正式全量门（第 7 件后）环境须带 GIO_EXTRA_MODULES 与隔离 HOME 缓存链接。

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
- 注意：退路若启用，console_mobile 锚修（§4.5）同样适用（件6 仍在），须随退路候选带上；v1 去件2 后浏览器并集 106 套（inbox_lag 2 套随件2 去）；v2 改窄保留 P2bc 则仍 108 套。
- 触发条件：件2 修复未在 12-06T12:00Z 前复核通过 ⇒ 组长裁退路，本席按此出候选。

**退路试合 v2（改窄：件2′＝P2bc efc9bf9c8e8ecf3804b2882c6082af4832142dd5，k31 PASS 3ab20473；组长 17:57Z 裁定 dw-dlv_b3781ba40a8c3d07197b7c3c85d3a887）**：同工作树重置 main 后按 1→2′→3→4→5→6 序 --no-ff。1～5 零冲突；merge6 冲突 8 文件（v1 七件＋hub.go）。
- hub.go：P2bc deliveryCustodyMu/Cursor 字段与 lite ExternalConsole/ExternalConsoleLogin 字段并集（同实际候选解法）。
- 七文件（console_routes.go、migrate_refuse_test.go、claim_client_integration_test.go、consent/domains/ledger/migrate_test.go）：P2bc 零迁移零路由，取实际候选解（已核零件2 引用）。
- P2d 专属面回退：SQLite 0086_delivery_withdraw 不存在；delivery_withdraw.go 不存在；entrypoints 114、manifest 114（去 test_delivery_withdraw.py）；helper_0233 允许清单＝P2bc 三条（inbox_lifecycle/inbox_progress/test_inbox_progress，PASS 坐标改注 k31 3ab20473）＋lite 21 路径，无 withdraw 条。
- console_mobile 锚修（§4.5）随退路带上（件6 仍在）。浏览器并集 108 套（P2bc inbox_lag 两套在）。
- 验证（GOMAXPROCS=2 同环境）：go build ./...、允许清单测试、entrypoints 全 rc0；两回归测试 ×3 轮全 rc0 绿 —— 读数 gates/fbn-*.log/.rc。仍只本地、不推。
- 主路不变：k31 修复件到、coder56 复核过即并修复件（c1b190ed 之上新分支，不带 P2d-c）。

### 4.7 最终门（产品检查点 d0ed8ddbe＝T2，12-05T18:3xZ 起跑；build/PG 链因 §2.B 检查点前进重跑，旧 T 半成品留档 gates/aborted-T/。🔴 两修复并入后检查点前进为 a73d2715c＝T3，本节 T2 读数留档，最终门按串行纪律在 T3 重跑，见 §4.14）

| 项 | 读数 | 日志 |
|---|---|---|
| 注册表零暴露探针（候选侧） | rc0，patterns=234（main 222＋tree-b 9＋lite 3） | gates/probe-cand-final.log |
| SQLite 顺序升级（空库） | rc0，ledger=85 含 0086 | gates/up-sqlite-final.log |
| SQLite 顺序升级（main 形状库） | rc0，84→85，added=[0086_delivery_withdraw.sql]，旧 digest 零变 | gates/up-sqlite-final.log |
| PG 顺序升级（空库） | rc0，applied=29 | gates/up-pg-final.log |
| PG 顺序升级（main 形状库 26 条） | rc0，26→29，applied=[0123_repo_grants, 0125_feishu_inbound_media, 0126_extconsole_session]，旧账 digest/applied_at 零变 | gates/up-pg-final.log |
| deploy/test_build_entrypoints.py | rc0，17/17 OK（库存 118） | gates/entrypoints-final.log |
| openspec validate --all --strict | rc0，105 passed / 0 failed | gates/openspec-final.log |
| merge7 两原红测试复跑 | ok 76.968s（PG strict） | §2.B；整包见 internal/store 行 |
| build.sh（官方工具链，SOURCE_COMMIT=d0ed8ddbe） | 首跑 rc1：helper 双 profile 1616/1616 rc0、库存 118；Go canonical 段红在 TestDeviceClaimAcrossActualClientAndPostgres/cancel_then_new＝claim_client_integration_test.go:70「cannot identify isolated PostgreSQL version」环境红（main count=3 同环境同现一轮，§4.10⇒ENV 佐证）。复跑（21:16Z，loadavg 15.50 起）rc1：claude profile 1616/1616 rc0；codex profile 红 1＝test_dispatch_lifecycle.AdmissionDeadlineTest.test_blocked_deliver_is_aborted_before_next_dispatch（test_dispatch_lifecycle.py:555 admission_unknown≠processed）＝**具名观察 O-ADMISSION-WINDOW**（既有登记，r71 REPORT 第 61 行；非新红）；Go canonical 段未达（build.sh 于 codex rc1 止）。main 同环境 helper 双 profile 对照 rc0（claude/codex 1497/1497，库存 109，loadavg 12～14；main 无 test_lite_oauth）。第二跑（21:56Z，loadavg 14.45）rc1：claude rc0；codex rc1＝**另一红** test_lite_oauth.LiteOAuthTests.test_cancel_timeout_and_post_never_exchange ERROR（lite_transport.py:65 http_unavailable_or_invalid，loopback 假提供者不可达）＝新红停报（22:14Z request 4f3f57886ce54934a6a7760052a2f5ea，delivery dw-dlv_e1748090577e68d34e63fecb3a96d4f1）。两红均时序/负载敏感形态；安静门收紧 loadavg<8，串行看守：codex 隔离诊断（test_lite_oauth＋AdmissionDeadlineTest 3 轮）→完整 build3。读数待收 | gates/final-build.log（首跑）、final-build-rerun.log/.rc（复跑1）、helper-main-cmp.log/.rc、final-build-rerun2.log/.rc（复跑2）、diag2-codex-r*.log/.rc（待收）、final-build3.log/.rc（待收）、aborted-T/ |
| PG strict 12 包链 | internal/m8 rc1（2063.760s）：两已知路由红（§4.2）＋第三红 TestExternalSeatSenderReplyRoundTripPGAndHub＝deadlock 40P01（隔离复跑 PASS 38.88s 不足以定性，按裁定做 main 同环境同负载 count=3 对照，§4.10）；**12 包收齐**：rc0 十包＝cmd/workpulse、internal/store、internal/datad、internal/extwire、internal/fileservice、internal/inboundimage、internal/feishu、internal/extconsole、internal/version、cmd/repotree-sync；rc1 两包＝internal/m8（两已知路由红候 k31 修复＋extseat deadlock 第三红，§4.10 对照）、internal/identity（1333.810s，R31 admin flake 簇三红，main 同环境同负载同三红，§4.12） | gates/final-*.log/.rc 全 12 包 |
| 补链：被并件涉及包（git 逐件 .go 目录并集减 12 包链）＋go build ./... | cmd/dingwei-datad、internal/kbpoc、internal/model、internal/repotree、internal/specread、tools/kb-poc/...、view-service/lite-external-console-fixture 均 rc0；**internal/kbpocdemo rc1＝新红停报（§4.9）**；go build ./... 首跑 rc1＝证据 probes/ 目录三件 .go 混包（migrate/main/store 同目录），已 git mv 改 .go.txt（B1-R2 先例），终 tip 复跑 | gates/final2-*.log |
| 全量浏览器 runner 双引擎 108 套 | rc2：107 套 rc0＋renderer_failure_dock_embedded rc2（腿二/四「没找到 iframe frame 对象——装置坏了」装置类红，loadavg≈19 并行负载下；预跑该套绿）。隔离复跑 rc0 ALL PASS 4/4（含阳性对照腿四；canary sha 0f21e6ee… 与首行同）⇒ 负载瞬态。receipt commit_sha=d0ed8ddbe | gates/browser-final.log、browser-final-receipt.json、dock-embedded-rerun.log |

### 4.8 产物

**最终 T3 产物（SOURCE_COMMIT=a73d2715c010f4ae8b0df18314b7e9773056bfa1，build.sh rc0 attempt1，官方 go1.22.2；evidence/ARTIFACTS-T3.txt）**：
- helper-0.2.3.57.tar.gz：**369404 字节**，sha256 **31bd8e50e782db9e74f0360c72f58240e406cfb7bed881475bdeb0606b87bbf7**，commit a73d2715c，tree e5c24e1abc1566d89d8cac268ffe51de9a789893，lock_sha256 5ef8d581…（与钉值一致），version 0.2.3.57，tar 90 条目，package_release.py 官方 verify 通过、无凭据/私有路径（三处 broad 正则命中均为注释内 env 名，official SECRET 命中 0）。--repo /tmp/qw-r72-t3 --commit a73d2715c。未上传。
- workpulse sha256 **694a26ee415c24096c6876b0b7782cf488813360423838eea2e7713b3b4a7adc**（45306008 字节）；fcs **94bd130c19a5518b9b00f1ace369c086bf5721d5f2b20d84f68b82915bf5110c**；file-service **ab27b8505fd6a46ec20a20a64fc41880caae125a36e8f24c386e67d3e2d27a2f**；nodeagent **497badb35797571dc0d99e4ee99962b03c3672109dac3ebb66fa3aa5d2547fe7**。
- TOOLCHAIN-T3.txt：evidence/toolchain/TOOLCHAIN-T3.txt（官方 go1.22.2 readlink/version/sha256 0c400948…、python 3.12.3、node v22.23.1、SOURCE_COMMIT=a73d2715c）。
- go build ./... rc0（gates/fin3-gobuild.log）；go vet ./... rc1＝**O-VET-FEISHU-STICKY**（feishu_sticky_test.go／feishu_sticky_modes_test.go FeishuStickyKey unkeyed fields，main c3423c47 同类同文件同报，gates/fin3-govet.log／fin3-govet-main-m8.log；图片件改 feishu_sticky_test.go 致行号位移，警告类同；组长已登记 main 同报、非阻断）。

T2 留档（检查点 d0ed8ddbe，已被 T3 取代）：
- helper-0.2.3.57.tar.gz：369235 字节，sha256 a3707cd2d2b066b599578eb48024aa897e6d08a60ae10d2d5f3d3a290f09073c，commit d0ed8ddbe，tree 05b5d77cacf8eb891f4dffe80a8e89fe237ebbd9，lock_sha256 5ef8d5815239c3e165ae6ede14559fb545cce4f59cc144f49e20d8162453d2a0（与钉值一致），tar 90 条目。package_release.py 自 Git 对象构建（--repo /tmp/qw-r72-source --commit d0ed8ddbe）。未上传。
- workpulse／file-service／nodeagent 等二进制 SHA：待 build.sh 完成后自 final-build.log 尾部登记。
- TOOLCHAIN.txt：evidence/toolchain/（官方 go1.22.2 readlink/version/sha256、python 3.12.3、node v22.23.1、SOURCE_COMMIT=d0ed8ddbe）。

### 4.9 新红停报：internal/kbpocdemo（件5 KB 段引入；12-05T19:08Z 已报组长，request dcd04996c4ef478fb2e5f7d3528ba38e，delivery dw-dlv_0fa1c8d12da9793e9ff2302b0536287f）

- 红名：TestK3FrozenTwenty（K3_MEASURE K3-Q01…Q20 expected=1 returned=1 hit=0 miss=1 false_positive=1 ⇒ K3_UNEXPECTED_HIT）；TestK4FreshExistingAndRestoredSandbox（k4_bundle_test.go:223 K4_FALSE_POSITIVE K3-Q01）。
- 该包 main c3423c47 不存在（KB 件带入），无 main 对照基线；PoC bundle 门（run-k4-bundle.py go 段）曾含该包，v2 策略下绿。
- bisect（同环境 PG strict、GOMAXPROCS=2）：PoC tip b5e31412 绿 ok 13.437s；fb7973ab3 绿；**1c4603ea5 红（破坏提交）**；fd93c4520／34872a4f2／ca509fd49／d5af969ca／f70b1914 均红；件 tip 单独树同红 ⇒ 非集成互动。日志 gates/kbdemo-*.log、kbdemo-bisect.txt、kbpocdemo-main.log（main 无此包）。
- 机制（🔴 修复时更正，停报时的假设有误）：1c4603ea5＝B2 slice1 D-3 白名单扩展（policy kb-poc-path-v2→v3；组长批准 dw-dlv_06ce7add）。但 demo 语料闭集 8 文档中无 rulings docs/runbooks 路径文档，rulings 侧唯一文档 docs/rulings/decision.md 走 PathRulings 分支 v2/v3 均准入——准入面零变化。真机制＝chunk ID 公式含 PolicyVersion（internal/kbpoc/metadata.go makeChunkID），v2→v3 全部 chunk 坐标重算，冻结期望（v2 下测得）整体失配⇒每题 returned=1、hit=0、false_positive=1。命中文档集合与内容 digest 逐一不变。KB 件自家门（作者＋k31 B2/B3 复核）只跑 kbpoc＋datad，未跑 kbpocdemo，漏检。
- 修复已交（组长 19:11Z 裁定 dw-dlv_42b9cb56316403dfd19a6790ca4e6b23 第一节授权本席）：分支 qwen38mvb4/kb-b2-demo-v3-refresh-20261205，基 f70b1914（不含 B4），tip 8f4afe0b3697c4e852393f20d043d2895b4f1c37（ls-remote 已核）。独立推导器对 v2 期望自证 18/18 精确复现后仅换政策输入；answers.json 18 处 chunk 字符串（6 唯一坐标），测试/corpus 零改动；刀 PolicyVersion 回退红在 K4_FALSE_POSITIVE（k4_bundle_test.go:223）＋K3_UNEXPECTED_HIT（server_test.go:78）恢复绿；门 kbpocdemo 12.545s／kbpoc 46.720s／datad 14.197s 全 rc0（PG strict）；PLAN.md 第 8 节门清单增补（kbpocdemo 列入 KB 每批门）。证据 docs/reviews/kb-b2-demo-v3-refresh-20261205/（修复分支内）。交件信 request 3697807ed7a547f5b089784bb2f8ed22，delivery dw-dlv_56589c24a4b5af8d793f94d9c53cf4bb（hub_durable_queued）。候 k31 增量复核＋组长发 commit 并入；决断点 2026-12-06T12:00Z，未过则件5 整件退出 r72 顺延 r73。
- 路由提案（候裁定）：KB 实现方本席在 KB 分支新提交修复（按已批 v3 更新 demo 冻结期望或调整 demo 语料闭集，判定语义不放宽），k31 增量复核，组长发 commit 后并入 r72。本席不改被并件。

### 4.10 extseat deadlock 归因对照（组长 19:11Z 裁定第二节；跑中）

- 第三红 TestExternalSeatSenderReplyRoundTripPGAndHub（m8 整包负载下 deadlock 40P01）隔离复跑绿不足以定性。按裁定：main c3423c47 与候选 T2 同环境（env -i、官方 Go 1.22.2、PG strict、GOMAXPROCS=2）同负载（双侧同时跑）`go test -count=3 -p=1 -timeout 150m ./internal/m8/...`，整包计数≥3。
- 19:25Z 起跑，预计 21:10Z 前后收；日志 gates/deadlock-main.log/.rc、deadlock-t2.log/.rc，负载快照 deadlock-loadavg-start/end.txt。
- 判据：main 同现 deadlock⇒登记 O-EXTSEAT-PG-DEADLOCK（附双侧原文，§6）；main 不现⇒新红停报。T2 侧两已知路由红（§4.2）每轮预期出现，不属本对照判据。
- **对照已收（21:10Z）**：main rc1（4569.977s）唯一红＝TestDeviceClaimAcrossActualClientAndPostgres/new 一轮（claim_client_integration_test.go:70「cannot identify isolated PostgreSQL version」，与 T2 build 首跑 ENV 红逐字同，main 负载下同现⇒佐证 ENV 分类）；extseat 三轮全绿、零 40P01。T2 rc1（6305.456s）：两已知路由红各三轮确定性红；extseat 三轮全绿、零 40P01；claim_client 三轮绿；**另新红名 TestReceiverBacklogReadyCacheRechecksConnectionAndDeadline 一轮（§4.13）**。
- 判读：deadlock 双侧 count=3 均未复现，唯一出现＝T2 count=1 链（并行负载）＋隔离复跑绿。按裁定「main 不死锁⇒新红停报」已停报（21:18Z request c1955e3d16cb45b380f7681cf128fa43，delivery dw-dlv_3010230099f8e7e11d00b5f10828fa4f）。
- **组长分类裁定（21:17Z dw-dlv_c300609f4f7218064327849e20505a11）**：列观察 **O-EXTSEAT-PG-DEADLOCK-LOAD**（候选单次、超载 loadavg 17～18、双侧 count=3 均不复现、隔离绿），**不阻断 r72**。附两条件：
  1. 决断后最终 tip 串行整门里该测试须绿；再出 40P01 即停报，不再按观察放行。
  2. 首次红原文 PG 死锁详情摘入观察条目：**无详情**——原文仅 extseat_sender_e2e_test.go:186「ERROR: deadlock detected (SQLSTATE 40P01)」，全日志无 DETAIL/HINT/涉及表・语句・进程信息（grep DETAIL 零命中）。死锁为真实 PG 事件，组长登记 r72 后另立排查项。
- 双侧原文 gates/deadlock-main.log/.rc、deadlock-t2.log/.rc、deadlock-loadavg-start/end.txt；首红原文 gates/final-internal-m8.log。

### 4.11 件5退出退路试合（保险件，12-05T19:5xZ；未推远端）

- 场景：组长 12-06T12:00Z 决断时 KB 修复未过 k31 复核⇒件5（KB B2＋B3）整件退出 r72 顺延 r73（裁定 dw-dlv_42b9cb56316403dfd19a6790ca4e6b23 第一节）。
- 试合树 /tmp/qw-r72-trial-exit5（detached，本地）：自 main c3423c47 按序 merge 1→2→3→4→6→7（跳过件5），冲突解法逐文件取自原集成 merge 提交（ea4ecd28f／f056dba09；KB 零触及 m8/workpulse/migrate/deploy，解法与 KB 在场时相同）；cherry-pick 锚修 9cfb1e227、版本位 1481f8496、跟进修正 d0ed8ddbe（extconsole_test 一处按 T2 终值 27 取齐）。试合 tip 52ffdf483（仅本地）。
- 结构验证：试合树 vs T2 树 diff 633 件＝KB 件 78 非 docs 文件全量缺席＋KB docs＋集成证据目录（交付时重生成）；internal/version、console_routes.go、hub.go、internal/store/migrate 产品面 diff 为空⇒迁移钉值与 KB 无关（KB 零新增迁移），退出仅减包不改钉值。
- 若触发：以该试合解法重建正式分支（非快进，需组长批准后 force 或新分支名），重跑受影响门（datad 包减 kb_test、build 全门、零暴露探针——KB 默认关零路由已由 §5 探针证实，退出后候选侧 patterns 预期 234 不变）。
- 双退路试合（件2′＝efc9bf9c P2bc-only ＋ 件5退出，场景 d）：/tmp/qw-r72-trial-exit25（detached，本地），merge 1→2′→3→4→6→7；lite 冲突解法取自已验退路 v2（bace0a506），image 冲突 PG 钉值取 f056dba09（PG 迁移集与 T2 同），test_build_entrypoints.py 并集钉值 117（109＋lite5＋image3，无 P2d withdrawal 1）；锚修/版本位/跟进修正同 cherry-pick。验证：exit25 树 vs exit5 树对称差＝恰 263 件 P2d delta（efc9bf9c..c1b190ed 全量），SQLite 止于 0085、无 0086；库存钉值 117。证据 evidence/fallback/exit25-trial-chain.txt、exit25-vs-exit5.txt、p2d-delta-files.txt。
- 四场景就绪度：a 双修复过＝T2＋第8/9件 merge；b 仅 KB 退＝exit5 试合；c 仅 m8 退＝退路 v2（缺 image，触发时按 exit25 解法补 merge7）；d 双退＝exit25 试合。全部仅结构验证（文本级），触发后仍须整门重跑。

### 4.12 identity 整包三红停报（12-05T20:12Z 已报组长，request 8a291e4a31874bda8f8a9a22e0e93581，delivery dw-dlv_51bb9f63582d063fffee05ed12976435）

- 红名（均 context deadline exceeded）：TestR31AdminAgentPGNodeProjectionFailureRollsBackAudit（admin_agents_tx_test.go:84）、TestR31AdminAgentPGConcurrentRevokeListFirst（:95）、TestR31AdminAgentPGConcurrentRevokeFirst（:157）。整包 1333.810s，loadavg≈17～18（PG 链＋deadlock 对照并行）。
- 不在派单具名观察清单⇒按「其余任何红即停报」停报，不自行按已知红放行。
- 已知簇证据：图片件 IDENTITY-FLAKE-NOTE.md（docs/design/feishu-image-slice1/evidence/wiring/，随件7 并入）记录同三用例负载敏感 flake（三跑各红一不同用例、隔离单跑均绿）；组长图片 B5 裁定「identity 间歇 flake 簇照旧单列、不改写为绿」。
- 代码面：候选相对 main 的 internal/identity 改动仅图片件 feishu_inbound_media.go/.sql/_test.go＋pgstore.go（schema 拼接＋required tables）；admin_agents 产品/测试七件均零改动。
- 对照已收（12-05T20:36Z 报组长，request aa1694e6f309488c8aaf6dde6d6be3f8，delivery dw-dlv_bcb94c24090a56f5fd3179796f37057e）：**main c3423c47 同环境同负载 rc1（1168.212s），三红逐字同名同断言行**（admin_agents_tx_test.go:84/95/157，context deadline exceeded）⇒既有负载敏感簇、非集成新红。负载快照 identity-cmp-loadavg-start/end.txt（起 25.66／收 19.23，双侧同窗口）。
- T2 隔离三用例复跑在 loadavg≈25 下亦三红（identity-t2-isolated.log，79.836s）——与图片件注「隔离单跑均绿」不矛盾（该注隔离绿在安静负载取得）；安静负载隔离复跑已排（deadlock 对照收后、build 复跑前自动执行），读数 identity-t2-quiet.log/.rc（待收）。
- **组长裁定（20:35Z dw-dlv_f73652b28a89718770bce7e331d0cd21，回 20:36Z 对照信）**：准登记具名观察 O-IDENTITY-R31-LOAD-FLAKE，双侧原文入证据。放行附一条件：安静负载（loadavg 低于 16 并记读数）下候选隔离三用例须绿——绿即本项闭合；安静下仍红按新红停报。预裁（20:15Z dw-dlv_e6cf0fa111fab75599ddcbde6674bae9）第 1 条同口径。
- **安静隔离复跑已收、本项闭合**：rc0 ok internal/identity 19.986s；loadavg 起 12.38（<16）／收 16.47 两读数均记（gates/identity-t2-quiet.log/.rc、quiet-loadavg.txt、quiet-loadavg-end.txt）。你 20:35Z 裁定闭合条件（安静负载隔离三用例绿）达成，O-IDENTITY-R31-LOAD-FLAKE 登记＋闭合。
- 🔴 负载纪律（预裁第 3 条，20:35Z 信重申）：loadavg 17～18 已超本机有效核数、门读数噪声太大；deadlock 对照收后起，终门各包串行、同一时刻只开一条 PG 链（对照与候选可交替不并行），开跑前与结束各记一次 loadavg；决断后最终 tip 整门按此口径。本轮已收读数（链＋对照并行期）按当时裁定口径留档，最终 tip 整门重跑。

### 4.13 m8 count=3 新红名：TestReceiverBacklogReadyCacheRechecksConnectionAndDeadline（停报候诊断）

- T2 count=3 第一轮红（receiver_backlog_test.go:527「condition not met before timeout (3s): backlog aggregate ready」，3.37s，约 19:55Z loadavg≈25）；第二三轮绿。main 同名测试三轮全绿；T2 count=1 整包链该测试绿。
- 代码面：件2（c1b190ed）不改 receiver_backlog.go/_test.go，但改 internal/m8 26 文件（hub.go、delivery_ack_v2、inbox_lag、delivery_custody 等）；3 秒条件等待超时属负载敏感形态，归属未定。
- 不在具名清单⇒随 21:18Z 停报（request c1955e3d16cb45b380f7681cf128fa43）报组长。组长 21:17Z 裁定认可诊断顺序，🔴 补一条：诊断须在含 k31 去重修复的树上也跑一次（修复动投递恢复路径可能改时序）——修复 commit 待 coder56 复核 PASS 后组长补发（k31 tip c96ff1ba，SOURCE 474c8313），届时一并跑。
- **T2 安静诊断已收：rc0，ok internal/m8 1.296s（count=3，-run 单测试），loadavg 起 15.46／收 14.76（均<16）**⇒按组长认可口径作瞬态证据（gates/backlog-diag-t2.log/.rc、backlog-diag-loadavg-start/end.txt）。k31 修复树诊断候组长发 commit（k31 tip c96ff1ba，SOURCE 474c8313，coder56 复核 PASS 后）补跑。
- **T3（含 k31 去重修复）诊断已排**：组长放行 c96ff1ba 后并入为 merge 8，按 21:17Z 裁定补条在 T3 树隔离 count=3 复跑（loadavg<16 看守），读数见 §4.14。

### 4.14 两决断落定、修复并入与 T3  targeted 检查（12-05T22:2xZ 起）

- 组长两封放行信：件2 去重修复 coder56 REVIEW-R72-P2-DEDUP-FIX PASS（review/coder56solzzc/r72-p2-dedup-fix-20261205 tip ba3cc9a3；修复冻结 c96ff1ba，SOURCE 474c831357d4a0165ebcb2912df678f79021b401，c1b190ed 为其祖先）；件5 kbpocdemo 修复 k31 REVIEW-R72-KB-DEMO-V3 PASS（k31t2075/review-r72-kb-demo-v3-20261205 tip de7242d8；修复冻结 8f4afe0b，f70b1914 为其祖先）。12:00Z 决断点作废，两退路不启用。
- 并入：merge 8＝ef7a95fce（第二父 c96ff1ba，ls-remote 逐字核）、merge 9＝b6a7fda34（第二父 8f4afe0b，ls-remote 逐字核）；均 --no-ff、无冲突。排除再核：f9f4de80（P2d-c）、e2f6b83a/58a1c3d7（KB B4）均非 T3 祖先。
- 修复增量（非 docs）：件2 四 helper 文件（ipc_listener.py＋3／outbound_recovery.py 56 行改／send_dingwei.py 7 行改／test_delivery_status.py＋59）；件5 internal/kbpocdemo/fixtures/answers.json。范围核验 INTEGRATION-SCOPE-FINAL.json：候选 262／并集 255，candidate_only 仍仅 7 个集成侧文件（版本位＋锚修），union_only＝[]。
- helper_0233 允许清单：四路径均已在清单（见 §1 注），集成侧补提交 a73d2715c 仅补审计注释坐标，无断言改动。deploy/test_build_entrypoints.py 库存钉值 118 不变（修复未新增测试文件，仅增方法）。
- **Q15～Q18 措辞更正（组长转 k31 意见，交件更正）**：件5 修复报告（docs/reviews/kb-b2-demo-v3-refresh-20261205/REPORT.md 第 33 行，冻结于 8f4afe0b 不改）「全 18 题新命中」不准——k31 复核指出 **Q15～Q18 在 v2/v3 两版均无命中**，应为「Q1～Q14 共 14 题命中即原冻结答案文档本身；Q15～Q18 两版均无命中」。以本句为准。组长已登记观察 O-KB-CHUNK-POLICY-COORD-STABILITY。
- T3 targeted 检查（串行单链、每步前后记 loadavg；日志 gates/t3-*）**全绿（12-05T22:3xZ 收齐）**：
  - internal/version 整包 rc0（ok 3.275s；helper_0233 三钉值＋允许清单审计含新注释）。
  - 两目标测试 GOMAXPROCS=2 **count=5 rc0**（ok 41.062s，20 个 RUN＝(1＋3 子测试)×5，用例数非零已核）：TestHostedBodySendSameRequestIDAcrossCLIProcesses＋TestReceiverBacklogSlowQueriesDoNotDelayOriginalDoubleCLI/delay/hang。loadavg 起 15.62／收 21.37。
  - ReadyCache 隔离 count=3 rc0（ok 1.360s，3 RUN；**含 k31 去重修复的 T3 树**，21:17Z 裁定补条达成）；该轮 loadavg 21.37～21.50（>16），为严格满足「loadavg<16」口径，fin3 门内另排安静复跑（gates/fin3-readycache-quiet.*）。
  - internal/kbpocdemo 整包 rc0（ok 13.035s）；internal/kbpoc rc0（ok 45.724s）；internal/datad rc0（ok 14.555s）⇒组长「合后 kbpocdemo／kbpoc／datad 整包绿」达成。
  - helper test_delivery_status 聚焦 rc0（含修复新增 DBL_STATUS_NEVER_RESENDS／local acceptance 等格；DBL_COMPAT_ROW 为诊断输出非红）。
- 主集成分支已推：9cfb1e227→**a73d2715c**（快进，ls-remote 原行 a73d2715c010f4ae8b0df18314b7e9773056bfa1，12-05T22:39Z 核）。
- T3 全套门（fin3：20 项 PG 逐包串行＋openspec＋零暴露/升级探针＋entrypoints＋ReadyCache 安静复跑＋codex 隔离诊断 3 轮＋build.sh 官方钉定工具链 SOURCE_COMMIT=a73d2715c＋浏览器双引擎全量）12-05T22:42Z 起跑，每步前后记 loadavg。读数（gates/fin3-*）：
  - **PG 逐包串行 19/20 rc0**：internal/m8 ok 1940.469s（**零 FAIL**——两去重路由红经修复转绿、extseat 整包内绿无 40P01⇒21:17Z 裁定条件1达成、ReadyCache 绿）；cmd/workpulse ok（~23min）；internal/store（含 migrate/pgtest）rc0；datad/extwire/fileservice/feishu/inboundimage/extconsole/version/repotree-sync/dingwei-datad/kbpoc/kbpocdemo/model/repotree/specread/tools-kb-poc/lite-external-console-fixture 均 rc0。**internal/identity rc1**＝R31 簇复发两红（TestR31AdminAgentPGNodeProjectionFailureRollsBackAudit／TestR31AdminAgentPGConcurrentRevokeFirst，admin_agents_tx_test.go context deadline exceeded；loadavg 22.90→20.05 高负载）；门尾安静隔离 count=3 复跑红（3/9），按 01:17Z 裁定第4条「红即停报」停报，组长 02:56Z (a) 裁定登记观察 O-IDENTITY-R31-LOAD-FLAKE 同形复发、不阻断 r72（详见 §4.15／本节末 bullet）。
  - openspec validate --all --strict rc0（**105 passed / 0 failed**）。
  - 零暴露探针 rc0：main 222／候选 T3 234，added 恰 12（文件树 B 9＋lite 3）、removed 0；lite 三路径 404 响应体逐字节同 main、净增四安全头（X-Content-Type-Options 与 main 同值）；KB 三路径＋图片两路径与 main 兜底逐字段同（gates/fin3-zero-exposure-compare.txt＝REQUESTS_OK；probes/probe-candidate-t3.json）。
  - 迁移升级探针 rc0：SQLite 空库 ledger=85 含 0086、main 形状库 84→85 added=[0086_delivery_withdraw.sql]；PG 空库 applied=29、main 形状 26→29 added=[0123_repo_grants,0125_feishu_inbound_media,0126_extconsole_session]，旧账零变。
  - deploy/test_build_entrypoints.py rc0（17 tests OK，库存 118）。
  - ReadyCache 安静复跑（含修复 T3 树）rc0：count=3、3 RUN、ok 1.121s，loadavg 14.51→14.39（**<16**）⇒21:17Z 裁定补条安静口径严格达成。
  - **codex 隔离诊断 3 轮全 rc0**（test_lite_oauth＋test_dispatch_lifecycle.AdmissionDeadlineTest，各 Ran 14 tests OK，loadavg 14.58→13.84；诊断阈值按组长 <16 纪律，原自定 <8 因宿主负载振荡 11～15 长时间不达而放宽至组长口径并记读数）。两先前红格均实跑非跳过：test_cancel_timeout_and_post_never_exchange ok×3、test_blocked_deliver_is_aborted_before_next_dispatch ok×3 ⇒**两红定性为 build.sh 双 profile 并行自负载下的时序/负载瞬态**（admission＝具名观察 O-ADMISSION-WINDOW；lite_oauth＝瞬态，诊断绿证附）。
  - build.sh（SOURCE_COMMIT=a73d2715c，官方钉定 Go 1.22.2）：首跑 rc1（gates/fin3-build.log，claude profile 两红＝O-ADMISSION-WINDOW admission＋test_lite_oauth.test_wrong_issuer_business loopback ERROR；codex rc0）＝双 profile 并行自负载瞬态（隔离诊断绿×3，续 22:14Z 停报报组长 request 4d2d1e810b514aca8578c68771d10e7d）。**安静复跑 attempt1 rc0**（loadavg<10 看守，起 9.19／收 16.07；gates/fin3c-build1.log/.rc、fin3c-build.done＝BUILD_RC0_attempt1）：claude/codex 双 profile **1618/1618 rc0**、库存 118、BUILD_TESTS_OK helper_profiles=2 python=27 shell=2、Go canonical 段全绿（含 internal/m8 ok 109.132s）、四二进制＋helper tar 产物齐（§4.8）。两先前红格安静完整 build 不复现 ⇒ 瞬态定性成立，最终 build 以 rc0 为准。
  - 浏览器双引擎全量 rc0（**aggregate_rc=0**，108 套全绿，commit_sha=a73d2715c；gates/fin3-browser.log、fin3-browser-receipt.txt）。
  - **identity R31 簇：第4条原条件未达 ⇒ 停报 ⇒ 组长 (a) 裁定登记观察（不写「定性闭合」）**：01:17Z 裁定第4条原条件＝门尾安静隔离三用例 count=3 复跑须绿。实跑 rc1、9 跑 3 红（gates/fin3-identity-isolated.log/.rc，T3=a73d2715c 树 /tmp/qw-r72-t3，loadavg 起 12.32／收 13.82，均低于16）：TestR31AdminAgentPGConcurrentRevokeListFirst ×1（15.98s）、TestR31AdminAgentPGConcurrentRevokeFirst ×2（16.34s／20.37s），TestR31AdminAgentPGNodeProjectionFailureRollsBackAudit 3/3 绿；三红均 context deadline exceeded（admin_agents_tx_test.go）。**原条件（安静隔离 count=3 绿）未达**，本席按「红即停报」停报组长（request 5571bc0a5b8641ecbe800391096c7c50／delivery dw-dlv_4653f98571fe3abf5d9d9c1d7f8e46e4，12-06T02:51Z），不自行闭合。补充对照读数（原样列出，供裁定，非自行放行依据）：T3 链 identity rc1 两红（loadavg 22.90→20.05）；T3 隔离 count=1 安静（12.64→13.64）2/3 红、count=5 安静（12.14→14.25）**2/15 红**；main c3423c47 隔离 count=1 安静（13.55→12.47）绿、count=5 安静（14.23→13.42）**3/15 红**。**组长 02:56Z 裁定 (a)**（dw-dlv_fcec080daa56c03e51f782f5e7cb7666，答停报，「停报正确」）：据①同宿主同安静负载 count=5 对照 main 红率（3/15）不低于候选（2/15）、②候选相对 main 的 admin_agents 产品与测试七件零改动且三红均 context deadline 与 O-IDENTITY-R31-LOAD-FLAKE（main 同现）同形、③T2→T3 两修复不触 identity ⇒ 登记 O-IDENTITY-R31-LOAD-FLAKE 同形复发为观察、不阻断 r72；组长另立 r73 后续项 S-FIX-R31-ADMIN-DETIME（R31 admin 并发撤销三用例去时序化，不归本席）。证据 gates/fin3-id-cand5.*、fin3-id-main5.*、fin3-identity-quiet.*、fin3-identity-main-quiet.*、fin3-identity-isolated.*。

### 4.15 门尾安静隔离 identity count=3 红 ⇒ 停报 ⇒ 组长 (a) 裁定登记观察、授权收尾（12-06T02:5xZ）

- 🔴 组长 01:17Z 裁定（dw-dlv_9d17a15198608d6da5e4e817d1189e4d，答本席 01:16Z 信 request 4d2d1e810b514aca8578c68771d10e7d）第4条：「identity 两红：按你排的门尾安静隔离三用例 count=3 复跑，绿即归已闭合观察 O-IDENTITY-R31-LOAD-FLAKE 同形复发；红即停报。」
- 门尾安静隔离 count=3 复跑已执行（gates/fin3-identity-isolated.log/.rc，T3=a73d2715c 树 /tmp/qw-r72-t3）：rc1，9 跑 3 红；loadavg 起 12.32／收 13.82（均低于16）。红名：ConcurrentRevokeListFirst ×1、ConcurrentRevokeFirst ×2（context deadline，admin_agents_tx_test.go）；NodeProjectionFailureRollsBackAudit 3/3 绿。
- ⇒ 第4条「红即停报」触发。本席停报组长（request 5571bc0a5b8641ecbe800391096c7c50／delivery dw-dlv_4653f98571fe3abf5d9d9c1d7f8e46e4，hub_durable_queued，12-06T02:51Z），不自行闭合、不推最终交件。
- **组长 02:56Z 裁定 (a)**（dw-dlv_fcec080daa56c03e51f782f5e7cb7666，答停报，「停报正确」）：登记 O-IDENTITY-R31-LOAD-FLAKE 同形复发为观察、不阻断 r72；另立 r73 后续项 S-FIX-R31-ADMIN-DETIME（R31 admin 并发撤销三用例去时序化，不归本席）；授权收尾交件。§4.14 已按裁定改写：第4条原条件（安静隔离 count=3 绿）未达→停报→(a) 登记观察，count=3 红 3/9 与 count=5 双侧对照读数原样列出，不写「定性闭合」。
- 其余裁定条件（第1～3、5条）已达成：build 安静 attempt1 完整 rc0（双 profile 1618/1618、Go canonical、四产物＋helper tar、TOOLCHAIN 官方 go1.22.2、干净树无 -dirty）；浏览器双引擎 108 套 aggregate_rc0；openspec 105/0；零暴露 222/234 added12 removed0；迁移 SQLite85/PG29 旧账零变；PG 串行 19/20 rc0（identity 唯一 rc1）。详见 §4.14／§4.8／§5。
- 收尾（按裁定第2、3条）：产品 tip 仍 a73d2715c（证据尾只 docs/evidence、产品树零改动）；证据尾提交＋SHA256SUMS（strict 自核）＋最终推送＋全新克隆核 SUMS rc0＋ls-remote 核一致；交件写明产品 SOURCE、证据 tip、四件 SHA＋helper 包 SHA、TOOLCHAIN；交件即冻 tip、此后只追加。

## 5. 默认关零暴露门（裁定 A 例外节）

探针：probes/zz_r72_probe_test.go.txt、zz_r72_sqlite_upgrade_test.go.txt、zz_r72_pg_upgrade_test.go.txt（证据源码以 .go.txt 存放，避免同目录混包破 go build ./...——B1-R2 先例；复跑时复制到对应产品目录为 .go 临时件：cmd/workpulse/、internal/store/、internal/store/migrate/，跑毕删除，不入候选产品树）。注册表探针与 run 同一注册路径 wireNewPlatform＋registerConsoleRoutes，默认关 env。两侧读数：probes/probe-main.json（main c3423c47，222 条）、probes/probe-candidate.json（产品检查点 d0ed8ddbe，234 条；gates/probe-cand-final.log）。升级探针 env：R72_SQLITE_SHAPE＝main 形状库（mkshape 自 main c3423c47 runner 生成）、R72_PG_MAIN_DIR＝main 冻结迁移 26 件（gates/mkshape.log）。

最终差集核验（第 7 件并入后）：added 恰 12 条＝文件树 B 9＋lite 3（下表），removed 0；图片件零新增 console 路由；KB 三路径（B4 不在 r72）与图片两探测路径两侧均 404 且响应体、响应头与 main 兜底逐字节相同（Content-Type＋X-Content-Type-Options 两键）。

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

例外实测（默认关，无凭据；probe-candidate.json requests 对 probe-main.json 逐字段核）：三路径均 404，响应体与 main 兜底逐字节相同（"404 page not found\n"）。lite 404 响应带五个安全响应头（逐个列名与值如下，Content-Type 与 main 同）；其中 X-Content-Type-Options: nosniff 与 main 兜底同值（main 404 亦发 nosniff——见上文 KB／图片路径两侧响应头逐字节同＝Content-Type＋X-Content-Type-Options 两键），故相对 main **净增四个**（Cache-Control／Referrer-Policy／X-Frame-Options／CSP）。探针实测 gates/fin3-zero-exposure-compare.txt 三路径均「+4 net security headers (nosniff shared with main)」，与本节一致。裁定 A 条件1「五个」为 lite 安全头全集（逐个列名值如下），净增以探针实测四为准；§4.14／交件信「净增四」同口径：
- Cache-Control: no-store
- Referrer-Policy: no-referrer
- X-Frame-Options: DENY
- Content-Security-Policy: default-src 'none'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'
- X-Content-Type-Options: nosniff（与 main 兜底同值，非净增）

裁定条件 2 已核：差集无第 13 条。fileservice 内部 mux 的 token 门 /internal/files/feishu-media（§2.A 第 5 条）不属 console 注册表面，IssuerToken 鉴权与既有 clarification-images 同类，登记于此。

helper_0233 允许清单 PASS 坐标（逐路径组）：P2d 三条＋withdraw＝coder56 535277b8；lite 21 路径＝qwen c2888284（冻结 2995607f）；图片 8 路径＝togpt60 b8ea94b3＋B6 增量 95f09525；package_release.py 单列 lite 块。internal/version 整包读数见 §4.7。

## 6. 具名观察（出红须附 main 同环境对照）

O-ADMISSION-WINDOW、O-DRC-BUDGET、O-USAGE-FALLBACK、O-M8-SESSIONDIAG-1S-LOAD、O-SELFUPDATE-HUNG-02S、O-INBOX-LAG-EXPIRY-CLOCK。其余任何红即停报。

O-IDENTITY-R31-LOAD-FLAKE：T2 经组长 20:35Z 批准登记＋闭合（§4.12，main／候选同环境同负载同三红原文附；T2 安静 loadavg 12.38 隔离三用例 rc0 ok 19.986s）。**T3 同形复发**：链两红（loadavg 22.90→20.05）＋门尾安静隔离 count=3 红 3/9（12.32→13.82）⇒ 01:17Z 裁定第4条「红即停报」触发，本席停报（§4.15）；**组长 02:56Z 裁定 (a)**（dw-dlv_fcec080daa56c03e51f782f5e7cb7666，「停报正确」）据 count=5 双侧安静对照（main 3/15 不低于候选 2/15）＋admin_agents 产品/测试七件零改动＋T2→T3 修复不触 identity，登记同形复发为观察、不阻断 r72；组长另立 r73 后续项 S-FIX-R31-ADMIN-DETIME（R31 admin 并发撤销三用例去时序化，不归本席）。
已登记（组长 21:17Z 裁定 dw-dlv_c300609f4f7218064327849e20505a11）：O-EXTSEAT-PG-DEADLOCK-LOAD（§4.10，不阻断 r72；条件1＝最终 tip 串行整门该测试须绿、再出 40P01 即停报；条件2＝首红原文详情「无详情」，仅 SQLSTATE 40P01 一行，r72 后组长另立排查项）。
已闭合：TestReceiverBacklogReadyCacheRechecksConnectionAndDeadline（§4.13）——含 k31 去重修复的 T3 树安静隔离 count=3 rc0（ok 1.121s，loadavg 14.51→14.39，低于16；gates/fin3-readycache-quiet.*），21:17Z 裁定补条安静口径严格达成；T2 count=3 一轮 3s 条件超时为负载瞬态。
已登记（组长 01:17Z 裁定第1条 dw-dlv_9d17a15198608d6da5e4e817d1189e4d）：O-LITE-OAUTH-LOOPBACK-LOAD（build.sh 双 profile 并行自负载下 test_lite_oauth loopback 假提供者 HTTP 超时瞬态，与 O-ADMISSION-WINDOW 同类；证据＝codex 隔离诊断 3 轮 rc0＋两先前红格非跳过实跑 ok×3；安静完整 build attempt1 rc0 不复现，以最终 rc0 为准；§4.14）。
已登记（组长 KB B1-R2 核收信，main 同报）：O-VET-FEISHU-STICKY（go vet ./internal/m8 FeishuStickyKey unkeyed fields，main c3423c47 同类同文件同报；§4.8，非阻断）。
已登记（组长 12-05T22:2xZ 放行信）：O-KB-CHUNK-POLICY-COORD-STABILITY（k31 REVIEW-R72-KB-DEMO-V3 指出，Q15～Q18 两版均无命中；§4.14 措辞更正）。
另：main count=3 同现 claim_client ENV 红一轮（cannot identify isolated PostgreSQL version），与 T2 build 首跑逐字同⇒ENV 分类佐证（§4.7 build 行）。

## 7. 交件坐标（两决断已落定；identity 经停报由组长 (a) 裁定登记观察、授权收尾——见 §4.15）

已定坐标：
- 基 main c3423c47eb96ea5a8cce83d4105c3cddf7793b6c；合并序与逐 merge commit 见 §1；解冲突取舍见 §2.0／2.A／2.B。
- 锚修独立提交 9cfb1e227058152418f645e94dc6523b5d7b6f69（console-mobile-regression.js:53，裁定二批准）。
- merge7 跟进修正（test-only＋证据探针改名）d0ed8ddbe42695d3b4f0abd7cb06f3b0bc47dbcb＝产品检查点 T2（留档）。
- merge 8＝ef7a95fce（件2 去重修复 c96ff1ba）；merge 9＝b6a7fda34（件5 kbpocdemo 修复 8f4afe0b）；允许清单审计注释补提交 a73d2715c＝**产品检查点 T3**（fin3 整门 SOURCE_COMMIT）。
- 版本位 0.2.3.57 独立提交 1481f8496384e592fdb2db459ba83d4396104177（7 文件 10 钉值；页面源码不写版本号）。
- 远端状态：主集成分支 qwen38mvb4/r72-integration-20261205 已快进推送 9cfb1e227→**a73d2715c010f4ae8b0df18314b7e9773056bfa1**（12-05T22:39Z ls-remote 核；两修复主路放行后决断点作废，退路不启用）；WIP 备份分支 qwen38mvb4/r72-integration-wip-20261205＝d0ed8ddbe（裁定4要求，ls-remote 已核，留档）。
- helper 产物（T2 首跑）：helper-0.2.3.57.tar.gz 369235 字节，sha256 a3707cd2d2b066b599578eb48024aa897e6d08a60ae10d2d5f3d3a290f09073c，commit d0ed8ddbe、tree 05b5d77c…、lock_sha256 5ef8d581…（与钉值同）、90 tar 条目、内容扫描无凭据/库。build 复跑后以最终读数为准（§4.7）。
- TOOLCHAIN.txt：evidence/toolchain/TOOLCHAIN.txt（SOURCE_COMMIT=d0ed8ddbe；官方 Go 1.22.2 sha256 0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4）。
- 最终坐标：产品 SOURCE／产品 tip＝a73d2715c010f4ae8b0df18314b7e9773056bfa1（T3；证据尾只 docs/evidence、产品树零改动）；证据 tip＝最终集成 tip＝SHA256SUMS 提交（坐标见交件信＋ls-remote 原行）；版本位 0.2.3.57 提交 1481f8496。fin3 整门读数已收（§4.14）：build 安静 attempt1 rc0、浏览器双引擎 108 套 rc0、openspec 105/0、零暴露 222/234 added12 removed0、迁移 SQLite85/PG29 旧账零变、PG 串行 19/20（identity 唯一 rc1，经停报由组长 (a) 登记观察）。T3 四产物 SHA＋helper tar＋TOOLCHAIN-T3 见 §4.8／evidence/ARTIFACTS-T3.txt／evidence/toolchain/TOOLCHAIN-T3.txt。停报 request 5571bc0a5b8641ecbe800391096c7c50／delivery dw-dlv_4653f98571fe3abf5d9d9c1d7f8e46e4；组长 (a) 裁定 dw-dlv_fcec080daa56c03e51f782f5e7cb7666。
