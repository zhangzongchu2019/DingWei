# S-R73-INTEGRATION 集成报告（qwen38mvb4.zzc）

派单：组长 opus50tc2k.zzc S-R73-INTEGRATION（先行令 2026-12-08；现行发版授权第 108 条）。目标版本 0.3.0.0（㊿-补262）。候选期限 2026-12-10T06:00Z。

## 1. 锚与分支

- 基 main `84e9181168d7db92a21eca2fdf4b994210ba312d`（ls-remote 核）。
- 分支 `qwen38mvb4/r73-integration-20261208`，工作树 /home/is3/dw-r73-integration。
- 合并口径：按 commit 并、--no-ff、不 squash、不改被并件；解冲突随对应 merge 提交、逐处取舍见 §3。
- 工具链：/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin/go，go version go1.22.2 linux/amd64，SHA256 `0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4`。

## 2. 冻结清单与合并链（八件全并；件 4 经组长补发确认后于 2026-12-08 并入）

| 件 | 内容 | 冻结 commit | 复核锚 | merge 提交 | 第二父核 |
|---|---|---|---|---|---|
| 1 | 投递积压 P2d-c | b4c1b5ea5c1e847780032f334d451325b3dd8aaf（SOURCE 11ea3175） | coder56 R2 PASS 7bcd4ce2 | 5031c0ae3 | b4c1b5ea5 ✓ |
| 2 | KB 一期 B4（B5 不并） | 58a1c3d7e9c78e91616c932711f869a07445ed96 | k31 R2 PASS 62026fca | 994af6b37 | 58a1c3d7e ✓ |
| 3 | lite 外部路由条件注册＋L05a＋L05b | 764fd05b51b57daecdffb0ab6b5fdaac98103d50（SOURCE e10a7dbb，含 1af39b55⊂） | k31 33e3f117 产品／安全 PASS | e5a9ea52e | 764fd05b5 ✓ |
| 4 | S-VERSION-030 | db4f75593ee07a973ff31029c6801a60c717365c（SOURCE 62766239） | coder56 PASS 2a3aaf5f；组长补发确认 dw-dlv_7123d46367facff84729faab4d22563f | 0f120c8fa | db4f75593 ✓ |
| 5 | S-NOTICE-TOAST | bed8e23409653dde602e22be21b9b5b8977f4f94 | k31 PASS 14245c28 | 03c645a6a | bed8e2340 ✓ |
| 6 | S-HELPER-NULL-ACK-BACKFILL | b0e3c5e8926e97b9df7ae6eb121a3f4249f05d35（SOURCE cd3e90f4） | togpt60 R2 PASS de5db78f | e2028ed07 | b0e3c5e89 ✓ |
| 7 | S-FIX-R31-ADMIN-DETIME（源码提交，证据不并） | 0d491b0208afc0bf0f0bfc749599bfb360ae30eb（与 08f106df 同 blob） | — | 7e6c9cfb5 | 0d491b020 ✓ |
| 8 | O-LITE-INSTALL-TEST-UMASK（源码提交，证据不并） | 7fb497c954b263306fd77f03ce00415f3c660fcc（与 66e78a83 同 blob） | — | 3fd211a9d | 7fb497c95 ✓ |

- 排除核验：fc4c9c286（飞书图片第二片，改归 r73.1 单独发）非 HEAD 祖先；联系人 B（r74）、KB B5、看守维护未并。件4 db4f7559 经组长确认后已并（merge 0f120c8fa，零冲突）；祖先核：main 84e91811、SOURCE 62766239、1aacb38b1、db4f7559 均为 HEAD 祖先。
- 基底旧件处理（PREP-R73 ae8c906d 口径）：件1 缺 r72 去重修 c96ff1ba、件2 缺 kbpocdemo v3 修 8f4afe0b、件1/2/3 缺 main 既有迁移（0123／0125／0126、SQLite 0086）——合并以 main 现有文件为准，逐件核验见 §3。
- 八件均无新增迁移号（PREP-R73 结论；合并后三迁移目录对 main 零差逐件复核）。

## 3. 解冲突取舍（逐处）

### 件1（merge 5031c0ae3）
1. openspec/changes/delivery-backlog-p2d/design.md 权威边界段：取 main 版（含 r72 去重回归定因锚 ad42ac66），为件1侧文本超集；件1侧缺锚不取。
2. openspec/changes/delivery-backlog-p2d/tasks.md 交接记录：并集——main 去重合同修正条目（含定因锚）＋件1新增「P2d-c F-P2DC-01 返工完成」条目（12-05 时序插在 r72 结项节前）＋main「r72 结项清账交接（2026-12-06）」节原文保留。T-09～T-12 勾选态随件1自动合并保留。
- 核验：c96ff1ba 四代码文件 ipc_listener.py／outbound_recovery.py／test_delivery_status.py 逐字保留；send_dingwei.py 仅增 P2d-c withdraw 段（checked_withdraw_cli_result＋状态文案），--status 本地投影区零触碰；三迁移目录对 main 零差；无删除。

### 件2（merge 994af6b37）
1. openspec/changes/kb-phase1-impl/tasks.md T-05：取件2详文（受权读者面＋Console 正式页全描述）＋追加 main 侧 r72 结项证据注记（@58a1c3d7／@62026fca、B4 冻结不进 r72 随 r73 裁定）。
2. 同文件交接记录：并集按时间序——main kbpocdemo v3 条目＋件2 B4／B4-R2 两条 12-05 交接＋main「r72 结项清账交接（2026-12-06）」节原文（结项节在最后）。
- 核验：internal/kbpocdemo 对 main 逐字相同（8f4afe0b v3 修复保留）；三迁移目录零差；console_routes.go 仅增 KBReadConfigured() 条件注册块（main 路由全保留）；hub.go 并集（KBReader＋configureKBRead 与件1 publishDeliveryUpdate 公共状态授权并存）；无删除。

### 件3（merge e5a9ea52e）
1. deploy/test_build_entrypoints.py 库存钉值：main 118（109＋P2d1＋L01 2＋L02 3＋slice1 3）vs 件3 115（109＋L01 2＋L02 3＋L05a1，旧基底缺 P2d／slice1）。按 merged scripts/helper-test-files.txt 实数重算＝119（唯一新增 test_lite_terminal.py），注释取并集；不删断言、不放宽。
2. openspec/changes/archive/2026-12-06-ext-helper-lite-l03/tasks.md（main 已归档、件3在原路径续写，git 随 rename 合并）：按归档后路径取并集——T-07 勾选归位顶部任务清单（T-06 后）；件3两条 12-05 交接插在「r72 结项清账（2026-12-06）」节前；结项节原文保留。
- 核验：三迁移目录零差（0126 保留）；无删除；浏览器注册表并集（＋lite_readonly_view chromium／webkit，L05b 新格）；r53_extseat.go 装配全部成功后才发布 ExternalConsole／ExternalConsoleLogin（晚拒零路由）；ext 三路由移出 newPlatformAuthExempt（件3原样）；条件注册缝在 internal/m8/external_console_login.go（ExternalConsole!=nil）。

### 件5（merge 03c645a6a）
- 无冲突（与组长试合一致）。

### 件6（merge e2028ed07）
1. deploy/test_build_entrypoints.py 库存钉值：HEAD 119（含 L05a）vs 件6 119（基于 main 118＋null-ack1，旧基底缺 L05a）——两侧数值巧合相同、成分不同。按实数重算＝120（109＋P2d1＋L01 2＋L02 3＋slice1 3＋L05a1＋null-ack1），注释取并集。
- 核验：三迁移目录零差；无删除。（组长试合「4、5、6 无冲突」系按旧序／旧基底；件6 在件3 之后并，库存钉值冲突按实数重算，语义不变。）

### 件7／件8（merge 7e6c9cfb5／3fd211a9d）
- 源码单提交（父均 main 84e91811），无冲突：件7 internal/identity/admin_agents_tx_test.go ＋55/−7；件8 tools/sessionhelper/tests/test_lite_install.py ＋1/−1。证据留原分支不并。

## 4. 预检（先行件并完即跑；SOURCE 3fd211a9d7ac445c3676196265a177415cfd506c）

- 起 2026-12-07T23:54:48Z，LOAD 11.91 11.39 11.34，df 561G 空闲；串行单 PG 链、官方 go1.22.2、env -i、短 TMPDIR、GOMAXPROCS=2、HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0。
- 冲突标记全树扫描：0。
- go build ./...：rc0。
- deploy/test_build_entrypoints.py（库存 120）：rc0。
- openspec validate --all --strict：rc0，108 passed／0 failed。
- PG strict 整包（预检九包，串行单链）：internal/store rc0（23:59:44Z）、internal/datad rc0（00:00:00Z）、internal/kbwire rc0（00:00:09Z）、internal/kbpoc rc0（00:00:54Z）、internal/kbpocdemo rc0（00:01:06Z）、internal/store/migrate rc0（00:07:49Z）、internal/identity rc0（00:24:28Z，R31 修复生效）、cmd/workpulse rc1（00:48:08Z，两红见 §4.3）、internal/m8 rc0（01:15:00Z，1580.961s；当轮 env 缺 DW_DESKTOP_INTEGRATION_PYTHON，集成测试 t.Skip，具名 skip 以修正 env 复跑为准）。
- 预检尾注：脚本在 m8 运行期间被本席编辑（补 env）致收尾块未执行（PRECHECK_DONE 标记缺）；九包 PKG_RC 读数全部有效，孤儿临时目录已清，详见 precheck-tail-note.txt。教训：不在运行中编辑脚本。
- 修正 env 复跑（SOURCE 8e77b9056，含 golden 修复，串行单链，DW_DESKTOP_INTEGRATION_PYTHON 已设）：cmd/workpulse 整包 rc0（01:43:40Z，1388.838s，rerun-cmd-workpulse.log）；internal/m8 整包 rc0（02:12:28Z，1723.119s，零 FAIL，集成测试实跑，rerun-internal-m8.log）——§4.3 两红闭合。
- 预检结论：九包全绿（store／datad／kbwire／kbpoc／kbpocdemo／store-migrate／identity 原链 rc0；workpulse／m8 复跑 rc0）；markers 0、go build rc0、entrypoints 120 rc0、openspec 108/0；零暴露探针 ADDED=0／REMOVED=3 归属件3。候件4 确认后跑整套门。
- 零暴露探针（r72 固定项沿用；源码 zz_r73_probe_test.go.txt＝r72 探针原样，临时置 cmd/workpulse 跑后移除，两侧树净）：两侧 rc0。main 234 条 vs 候选默认关 231 条；ADDED=0；REMOVED=3（GET /console/ext/{seatID}、GET /api/console/ext/{seatID}/session、POST /api/console/ext/{seatID}/logout）——件3 条件注册（r72 登记后续项「开关关零路由」）落地，默认关三路由不再注册。请求面：三 ext 路径两侧均 404、响应体逐字节相同，候选仅少 4 个安全响应头（X-Frame-Options／Cache-Control／Referrer-Policy／Content-Security-Policy，main 由已注册 handler 附加；候选走既有兜底）——暴露严格减少。KB 三路径、feishu-image 两路径两侧 IDENTICAL。读数 probe-main.json／probe-candidate-off.json／probe-compare.txt。
- 门口径（组长已裁）：2026-12-08T00:01:37Z 确认信（delivery dw-dlv_26970709f835e0a8c9276a801cfaa960）——门口径改为「默认关新增路由为 0；减少项须逐条归属到冻结件」，不要求字面逐项相同，不改被并件。本候选 ADDED=0，REMOVED=3 逐条归属见下节。

### 4.1 零暴露门减少项归属（单列，组长裁定口径）

| 减少路由 | 归属冻结件 | 归属依据 |
|---|---|---|
| GET /console/ext/{seatID} | 件3 lite 外部路由条件注册（764fd05b 内源码提交 b790d6d6b，已核为件3祖先） | 冻结表「替代 r72 例外 A」：开关关零路由；默认关 404 兜底响应体与 main 逐字节相同 |
| GET /api/console/ext/{seatID}/session | 同上（b790d6d6b） | 同上 |
| POST /api/console/ext/{seatID}/logout | 同上（b790d6d6b） | 同上 |

- 除上表 3 条外无任何减少项；KB、feishu-image 及其余全部路径两侧 IDENTICAL；无新增路由（ADDED=0）。

### 4.2 浏览器套注册表并集（预核）

- main 84e91811：108 套；候选（先行件并完）：116 套；REMOVED=0。
- ADDED=8 逐条归属：lite_readonly_view_chromium／webkit → 件3 L05b 新格；notice_toast_ui_chromium／webkit、notice_toast_reconcile_chromium／webkit → 件5 S-NOTICE-TOAST；renderer_delivery_withdraw_chromium／webkit → 件1 P2d-c withdraw。
- 件4 只改既有测试文件（test_self_update_offer.py 等均已库存），不新增套；entrypoints 库存维持 120。

### 4.3 预检两红：定因与修复（红即报）

cmd/workpulse 预检 rc1（2026-12-08T00:48:08Z），两红：

1. TestExternalRealMCPHelperHubNativeQueryRoundTrip（0.00s 红）——环境类。预检脚本漏设 DW_DESKTOP_INTEGRATION_PYTHON（该测试缺此变量即 t.Fatal；r72 终门 rc0 证明当时已设）。已修预检与整套门脚本 PGENV；单测复跑 PASS rc0（4.88s，envfix-roundtrip.log）。非产品回归。internal/m8 同类集成测试缺变量时 t.Skip（非 Fatal），预检链当轮 m8 带具名 skip；链完后以修正 env 串行复跑 cmd/workpulse 与 internal/m8 整包。
2. TestLiteExtDefaultOffMatchesMainRouteTable（6/6 子测红）——钉值漂移。件3 golden 钉 main c3423c47（r72 前），r73 基 main 84e91811 多 9 条文件树 B 常开 repo 路由；got/want 差恰为这 9 条、零减少。按派单「钉值按最终号重算」口径，独立提交 8e77b9056：
   - 从 main 84e91811 真实注册器提取（main 工作树临时探针，与测试同序列：newplatHub＋wireNewPlatform(N3)＋wireR53(off)＋registerConsoleRoutes；DW_R53_EXTSEAT 三 flag 变体全同）：legacy=207／N3=234（golden-dump-main.log）。
   - 减去件3（b790d6d6b）条件化的 3 条 ext 路由（组长 2026-12-08T00:01:37Z 裁定归属）：新 golden legacy=204／N3=231。源自 main 真实注册器，绝不源自候选。
   - testdata 更名 lite_ext_routes_main_c3423c47.json → lite_ext_routes_main_84e91811.json；ReadFile 锚与注释同步；断言语义不变（整表严格相等，不放宽）。
   - 复跑 6/6 PASS rc0（golden-fix-verify.log）。交叉核验：候选默认关 = main 84e91811 恰减 3 条 ext（main−cand=3 ext，cand−main=∅），与零暴露探针 234/231 一致。merge 提交与被并件逻辑零触碰。

- 预检其余全绿：markers 0、go build rc0、entrypoints（120）rc0、openspec 108/0、internal/store／datad／kbwire／kbpoc／kbpocdemo／store/migrate／identity 均 rc0（identity R31 修复生效，00:24:28Z）。

## 5. 件4 并入与版本位核验（2026-12-08）

- 组长补发确认（delivery dw-dlv_7123d46367facff84729faab4d22563f）：S-VERSION-030 复核 PASS（coder56 review/coder56solzzc/version-030-20261208 tip 2a3aaf5f，被审 db4f7559／SOURCE 62766239）。本席 11:4xZ merge --no-ff db4f7559 → 0f120c8fa886c8f38f9db35bdff0224d49246d81，零冲突，被并件未改。
- 版本位（按组长 2026-12-08T00:01:37Z 裁定口径）：11 处钉值核验全 PIN_OK——VERSION、internal/version/version.go（const Version）、helper_0233_test.go（bundledHelperVersion／release）、version_test.go（lastReleased=0.2.3.57 有意保留）、tests/pilot-project-context/local_context_roundtrip.py 两处、tools/sessionhelper/sessionhelper/__init__.py、test_sessionhelper.py 两处、test_setup.py。残留 0.2.3.57 逐条归类均为有意件：lastReleased 兼容断言（m8 helper_release_order_test／hub_test／version_test）、console-helper-update-regression.js 升级场景夹具（0.2.3.57→0.3.0.0，件4 源码提交 1aacb38b1 自带）、test_self_update_offer.py 降级场景、null_ack_backfill_hub_client.py 旧 helper 连通夹具、openspec 历史文档（feishu-image-slice1 tasks／version-030 设计件）。__pycache__ 非跟踪件。产品非测试代码无 0.3.0.0 页面源码字面量（version.go 常量除外，属版本位本体）。⇒ **版本位随件 4，全树核验零差，不做空提交**。读数 qw-r73-version-check-item4.log。
- extwire（组长确认信点名）：internal/extwire 已在 41 包 PG strict 清单内（预检时已按反查依赖纳入），无需补。
- 整套门已起跑（2026-12-08T11:47:26Z，FULLGATE_SOURCE=0f120c8fa886c8f38f9db35bdff0224d49246d81，净树核验过）：串行单 PG 链、等 load＜8（90×60s 窗口）；build.sh（SOURCE_COMMIT＝候选 tip、env -i、SHELL=/bin/sh、官方 go1.22.2 sha 0c400948…、TOOLCHAIN.txt、含 run-build-tests 双 profile）→ 41 包 PG strict（GOMAXPROCS=2、-p 1、短 TMPDIR、隔离 HOME＋embedded-postgres 软链、HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、DW_DESKTOP_INTEGRATION_PYTHON 已设）→ openspec strict → 浏览器双引擎全量（--receipt）→ WebKit 独立 L05b → 零暴露探针 off/on/main 三侧（on 侧临时 0600 隔离 token，跑后删）→ PG 顺序升级探针（空库＋main 形状库，S2_PG_MAIN_DIR 指向 main 84e91811 迁移目录）。跑前 df：/ 余 551G（≥100GB 规则满足）。读数见 §6。
- PG 整包集（41，串行单链）：r72 终门 20 包基集＋r73 改动包与反查依赖有测试者——cmd/dingwei-datad、cmd/repotree-sync、cmd/subagent-rollback、cmd/workpulse、internal/admin、internal/bus、internal/consenttargets、internal/coordination、internal/datad、internal/evidence、internal/extconsole、internal/extseat、internal/extwire、internal/fcs、internal/feishu、internal/feishulogin、internal/fileservice、internal/hosted、internal/identity、internal/identity/httpapi、internal/inboundimage、internal/kbpoc、internal/kbpocdemo、internal/kbwire、internal/m8、internal/model（无测试文件，rc0 记名）、internal/portal、internal/reminder、internal/repotree、internal/schedule、internal/scheduler、internal/specread、internal/store、internal/store/migrate、internal/taskdispatch、internal/tempgroup、internal/version、internal/worker、tools/kb-poc/pgfixture、tools/kb-poc/k2pgfixture、view-service/lite-external-console-fixture（无测试文件，rc0 记名）。internal/inboundpost 不存在于 r73 树（图片第二片归 r74，未并），不列。
- 0.3.0.0 滚动升级演练归 prodops PREP-R73（ae8c906d）正式 GO（先 Hub 后 helper、旧 0.2.3.x 连通）；本席无预发部署授权，候选交件后由 prodops 按 GO 执行（回执已报组长，如另示授权再办）。
- 后续（组长 2026-12-08T00:50:38Z 通知 dw-dlv_4736740499704cc177222a98cf81fe77，㊿-补270；01:38:11Z 核收 dw-dlv_d43c1ed49788171f6ed3f6e98dd960db）：飞书图片第二片改 r73.1 单独发（r73 上现网并结项后，目标 12-12～12-13Z）；togpt60 整片实现复核 PASS（759c3589），实现冻结 fc4c9c28，本席不再改；r73 交件后候组长另发 r73.1 集成令（基 r73 结项 main、只并 fc4c9c28）。第二片仍不进 r73（已核 fc4c9c286 非祖先）。组长明示：现在先把 r73 集成做完。
- 版本位口径：实读 db4f7559，VERSION-030 已含 VERSION=0.3.0.0、八处当前钉值（VERSION／internal/version/version.go／helper_0233_test.go 两处／__init__.py／test_setup.py／test_sessionhelper.py 两处）、lastReleased=0.2.3.57、helperUpdaterVersion 严格四段≥0.2.3.1、WS 显式兼容表。件4 并后做全树钉值一致性核验：零差则按裁定不做空提交、报告写明「版本位随件 4，全树核验零差」；有遗漏则补只含版本文件的提交。

## 6. 整套门读数（run3 单跑 SOURCE=091a9cc682f9a1da3856c4cde427aae5b55cf795；待门完成后填）

### 6.0 前两轮与五红处置（历史读数，非最终交件依据；组长裁定 dw-dlv_247cc112785aab6670ee6a2a2e166e59）

- **run1**（11:47:26Z 起跑，SOURCE 0f120c8fa）：build rc0＋18 PG 包绿后，于 internal/hosted 段被 **15:21:53Z 容器级重启**杀掉（setsid nohup 只免 CLI 重启、不免容器重启；PID 1 etime 归零实核）。部分日志留档 `/tmp/qw-r73-fullgate-partial-killed-20261208T1521Z`，不作交付读数。
- **run2**（恢复后 15:30:16Z 重跑，SOURCE 0f120c8fa）：QUIET_TIMEOUT（90 分钟等负载未＜8）后照跑；**FULLGATE_DONE 20:53:00Z**。build rc0、41 PG 包 37 绿、openspec rc0、浏览器 116 套 rc0、零暴露探针 off/on/main rc0、PG 顺序升级 rc0；**五红**：HELPER_PKG_RC=1、internal/fileservice=1、internal/m8=1、internal/version=1、WEBKIT_STANDALONE_RC=1。日志留档 `/tmp/qw-r73-fullgate-run2-5reds-20261208T2053Z`。
- **定因与处置**（安静复跑读数 `/tmp/qw-r73-red-recheck/`，随证据）：
  - 红1 helper-package＝**环境残留**：run1 旧产物 helper-0.3.0.0.tar.gz 独占写 FileExistsError。清旧重跑 **rc0**（sha e5d0d361…，与 run1 产物逐字节相同＝可复现佐证）。门脚本已加打包前清旧（幂等）。
  - 红2 webkit-standalone＝**脚本环境**：误用 /usr/bin/node 18.19.1（Playwright 需 20＋）。改 /usr/local/bin/node 22.23.1 重跑 **rc0**；node 路径已写进门脚本。
  - 红3 fileservice＝**负载 flake**：TestFeishuMediaSweeperReclaimsExpired context deadline（run2 内负载 11.5）；安静复跑（起跑负载 7.36）**rc0**。run1 同包亦 ok 16.8s。
  - 红4 m8＝**负载 flake**：TestExternalSeatSenderReplyRoundTripPGAndHub PG deadlock 40P01（run2 内负载约 11.5）；安静复跑 **rc0**（ok 1629.219s，起跑负载 7.36、结束 16.29 如实记）。precheck m8 在 8e77b9056 亦 rc0。
  - 红5 version＝**合并语义缺口**：TestExternalHelperPathsAndLockRemainBounded 报 unexpected helper path。件3（764fd05b，SOURCE e10a7dbb，k31 33e3f117 PASS）新增 sessionhelper/lite_terminal.py＋tests/test_lite_terminal.py；件6（b0e3c5e8，SOURCE cd3e90f4，togpt60 R2 PASS de5db78f）新增 tests/null_ack_backfill_hub_client.py＋tests/test_null_ack_backfill.py——4 路径未入件4 helper_0233_test.go 夹具 allowed 范围（合并无文本冲突）。**组长照准**后独立提交 **091a9cc68**（仅 helper_0233_test.go ＋8 行：4 精确路径＋来源注释；不前缀/通配、不放宽断言）；具名测试修后 **ok 1.376s**。其余 M 路径逐条核均已登记。
- **run3**（23:21:16Z 起跑，SOURCE **091a9cc68**，净树、无升级安排 journal pending=None、df 539G、官方 go1.22.2 sha 0c400948…）：以下 §6 读数为 run3 单跑、一个环境一套读数（裁定④）；run1/run2 旧读数一律作废。

- 起跑 2026-12-08T23:21:16Z LOAD 16.26 13.91 12.15，df / 余 539G；安静等待 90 分钟窗口未达 load＜8（宿主他席负载），QUIET_TIMEOUT LOAD=13.02 12.89 13.70 后照跑并全程逐步记 loadavg（fullgate.meta 原文）；BUILD_BEGIN 00:51:17Z。结束 2026-12-09T04:47:22Z LOAD 15.58 15.51 13.73，df / 余 530G。
- build.sh（run3）：**BUILD_RC=1**（01:06:28Z）——RBT **claude profile FAILED errors=2**（test_helper_control_commands 的 test_codex_unsupported_does_not_send_turn:241／test_usage_fallback_scope_and_totals:165，item=None TypeError＝2s 窗负载 flake），codex profile rc0（1676/1676）；set -e 致 python27/shell2 段未跑、制品未重建。**具名观察 O-RBT-LOAD-TIMING**：安静窗重试 attempt1 **rc0**（07:45:14Z，QUIET_OK load 6.08 起跑、结束 15.68；/tmp/qw-r73-build-retry/build-attempt1.log）——RBT **claude 1676/1676 rc0、codex 1676/1676 rc0**（files=120、groups=[1664,12]）、**BUILD_TESTS_OK helper_profiles=2 python=27 shell=2**、commit=091a9cc68，制品随之重建。归因：test_helper_control_commands.py／control_commands.py／test_dispatch_lifecycle.py／test_pce_retention.py／dispatch_lifecycle.py 对 main 84e91811 **零差量**；run2 同合并树 RBT 双 profile rc0＋BUILD_TESTS_OK（实核）；复跑另见 dispatch_lifecycle admission 竞态／pce_retention owner-crash 时序件（claude failures=3／codex failures=2，均零差量）＝负载时序 flake 非回归。
- helper 包（run3）：package_release.py **rc0**（HELPER_PKG_RC=0），产物 commit 091a9cc68。
- 产物 SHA（四件＝build 重试 artifacts.sha；helper 包＝run3 package；均 SOURCE 091a9cc68）：
  - workpulse `ee524f94c6126e23ede672deb2cb4b9bea76f51e4bd512037ebbbf354bd09d36`
  - fcs `2dd948bee61cc467332bb7a16c4e3ca479a267bc3180253e834286d6efd6f4f7`
  - file-service `3354c3d78abdd615b0ebbb38b40d92eaed1b8a05f67b4deed9ac3f51a6d73b07`
  - nodeagent `9d5e5311eeaf4524627c68322d979a2f468042efd042e59f69f5815d0c100c3a`
  - helper-0.3.0.0.tar.gz `09276dbf5f396b3abc729901176cebe97eb394792768a7270f56160a0dac76dd`
  - 产物 commit 字段核：workpulse 内嵌 091a9cc682f9a1da3856c4cde427aae5b55cf795 恰 1 处、-dirty 0 处（strings 实数）。TOOLCHAIN.txt＝fullgate.meta 起跑段（readlink go、go version go1.22.2 linux/amd64、go 本体 sha 0c400948…）。
- PG strict 41 包逐包 PKG_RC：**41/41 全 rc0**（串行单链、GOMAXPROCS=2、-p 1、短 TMPDIR、隔离 HOME；逐包 BEGIN/RC＋loadavg 原文在 fullgate.meta）。run2 三红 internal/fileservice、internal/m8、internal/version 本轮全绿（version 夹具补登记 091a9cc68 生效）。internal/model、view-service/lite-external-console-fixture 无测试文件 rc0 记名。
- openspec strict：**rc0，109 passed／0 failed**（openspec.log）。
- 浏览器双引擎（run3）：**115/116 rc0，aggregate_rc=2**——唯一红 history_event_object（waitForHistory frame undefined TypeError，history-event-object-regression.js:189，**基建崩溃非断言红**；浏览器段负载 12→18）。**具名观察 O-BROWSER-HISTORY-EVENT-OBJ-LOAD**：安静复跑 **116/116 rc0、aggregate_rc=0**（07:24:36Z，/tmp/qw-r73-run3-recheck/browser.log＋browser.receipt）。归因：history-event-object-regression.js／renderer.js／view-service.py 对 main 零差量；flood_stress 本轮 rc0。116 套注册表并集核：main 108＋ADDED 8 归属见 §4.2，REMOVED=0。
- WebKit 独立 L05b：**rc0**（run3，/usr/local/bin/node 22.23.1；门脚本 node 路径已改准）。
- 零暴露探针三侧：main **234** 条 vs 候选默认关 **231** 条、候选开 **234** 条；**ADDED=0；REMOVED=3**（ext 三路由逐条归属件3 b790d6d6b，404 兜底响应体与 main 逐字节相同）；on 侧 KB 三路由注册且认人。读数 probe-main.json／probe-candidate-off.json／probe-candidate-on.json。
- PG 顺序升级（空库＋main 形状库）：**TestS2PGUpgradeProbe PASS rc0**（18.73s），delta=∅（八件无新增迁移）。
- 具名观察与对照：**O-RBT-LOAD-TIMING**（build 段负载时序 flake，安静重试 rc0 绿证＋制品重建）／**O-BROWSER-HISTORY-EVENT-OBJ-LOAD**（浏览器 history_event_object 负载基建崩溃，安静复跑 116/116 绿证）——两者涉及文件对 main 零差量、run2 同树绿、安静复跑绿，故无需 main 同环境对照（非回归）。run2 五红处置历史见 §6.0。无新增路由、无断言放宽。
- SHA256SUMS strict 自核：**rc0（96 件全 OK，evidence/sums-verify.log）**；全新克隆核：推后对交付 tip 执行 SHA256SUMS -c，rc0 读数见交件信与板件（freshclone-verify）。
