# r69 集成（最终：六件全并，SOURCE ea72111ad，VERSION 0.2.3.51）

依据组长 S-R69-INTEGRATION-20261130（2026-11-30T11:10:02Z）及后续信号：item6 授权（11:50:51Z）、裁定甲（12:50:05Z）、item5 快进 main 信号（13:22:14Z；14:53:56Z 正式信号内容相同，先到先用）。只 merge、不 rebase、不改写候选、不部署、不推 main、不升级席位、不上传制品。本件为最终交付：六件全部并入，SOURCE 已定，全门读数如下。中间件（items 1～4＋6、门初读、审计阻断发现）已另信交付并核收（6b901eeb38334b6ea54453346cf96103），其历史读数与分因证据全部保留于 evidence/。

## 输入与合并

- 基 main：80c6e75d778382561274acf9a673c3fdf9ee0bf4（r68 已结项）。候选共同基：3ee430cfc95f11b1543e060eb227d0e4793241aa。
- item5 期间 main 由组长无 force 快进：80c6e75d→edb83a8345e4599caf938b65c36b38e453fdd9fd（80c6e75d 为 edb83a83 祖先实核；ls-remote 原行见 evidence/ANCHORS.md）。
- 集成分支：qwen38mvb4/r69-integration-20261130；工作树 /home/is3/dw-r69-integration。
- 合并链（全部 --no-ff，父序＝集成头在前、候选在后；evidence/MERGE-LOG.md）：
  1. d0dcdcbcd：item1 coder56solzzc/console-view-startup-guard-20261129 tip 5e8f698ebe32ce7db3c00c7fb149d2945e2deb3c（复核 togpt60 PASS 16fe96e8）。
  2. fe7e9d10e：item2 coder56solzzc/hub-ingress-overflow-20261128 tip 3016715017ba75e3167968d682f5796eb1178a97（复核 togpt60 PASS-WITH-CHANGES 38782b11）。
  3. 671993e82：item3 coder56solzzc/mcp-auto-recv-impl-20261127 冻结坐标 8eb023bbc9cbb5e68fd4ba1fd1e6abdb985991b2（复核 qwen PASS 0c4a0d7c）。该分支远端头已前进至 3e93eaf49fff6cc00daa71205bcc9527552f5b9a，实核为 8eb023bb 之上仅 docs 增量；按派单冻结坐标并入，docs 增量未并入。
  4. 4ac0ec0cd：item4 fix/helper-stale-ack-block-20261130 tip fc22a00f2e0a019c312cc31ae679471c41f8067f（复核 qwen PASS 4f48b700）。
  5. 4f602d7a7：item6 coder56solzzc/console-hide-dissolved-groups-20261130 tip 8a2742b6aa57b06d2280e6be5fa016e5ae983a75（复核 togpt60 PASS a5b6f0d8；复核分支头续进 9e8aef15 仅 docs；候选 SOURCE 7c8858fa2）。
  6. 80c7b915f：item5 新 main edb83a8345e4599caf938b65c36b38e453fdd9fd（现网 View 热修入主干；新增三提交 2370ec66f 排序修复／6d4d9f373 跨代排序回归／edb83a834 验证文档；renderer-canary-sse.html blob 9655cc77 等于现网 renderer SHA ca9b180d 口径）。
- 非合并提交（依时间序）：1519ce636（中间证据）；34d472184（SHA 更正）；f75a36641（审计范围提交，裁定甲，见下节）；2757485a1（裁定甲落地 docs）；b63000a6d（item5 合并 docs）；ea72111ad（SOURCE）。
- 冲突：六件合并（1/2/3/4/6/5）全部 clean，零冲突，无逐处解决记录需要（含 item1/item6/item5 三件共享 tools/run-browser-regressions.py 的自动合并）。
- SOURCE：ea72111ad47337c7fb90c47b84951ca3ce726fac（tree 93f4643cc6f430238fe61fda78df223a22ce6838）。版本提交只动 r68 批准的 8 件版本文件：VERSION、internal/version/version.go、internal/version/helper_0233_test.go、internal/version/version_test.go、tools/sessionhelper/sessionhelper/__init__.py、tools/sessionhelper/tests/test_sessionhelper.py、tools/sessionhelper/tests/test_setup.py、tests/pilot-project-context/local_context_roundtrip.py；0.2.3.50→0.2.3.51，lastReleased pin 0.2.3.49→0.2.3.50。定在全部六件并完之后。

## 逐件非 docs 一致性（六件全核）

判据：候选自身非 docs 补丁（base→tip）与并入后（main→集成头）补丁逐字一致（剔除 index 行与 @@ 行号位移）；另附 blob 级对照（evidence/ITEMS-VERIFY.json、SHARED-FILES-VERIFY.json，脚本 evidence/r69-verify-items.py）。

- item1：4 个非 docs 文件。internal/m8/console_auth.go 与 tools/run-browser-regressions.py 两件 blob 与候选 tip 不同，系 main（r68 v2）同文件已有演进＋候选改动叠加：前者补丁逐字同；后者同为新增三行、行号因 main 插入位移。其余两件 blob 相同。
- item2：18 个非 docs 文件，blob 级全同。
- item3（冻结 8eb023bb）：9 个非 docs 文件，blob 级全同。
- item4：3 个非 docs 文件（app.py、test_ack_outbox.py、test_connection_claim_cancellation.py），blob 级全同。
- item6：3 个非 docs 文件。前两件与 item1 共享：按实际合并顺序三方重构（item1 并入 main、再 item6 叠加，共同基 3ee430cf）逐字节等于 head，两步均 rc0、reconstructed_equals_head=true，新增行全在 head ⇒ 叠加无丢失。第三件 blob 级同。
- item5：3 个非 docs 文件。tools/run-browser-regressions.py 与 item1/item6 共享，按实际合并顺序三方重构（cur=2757485a1／base=80c6e75d／other=edb83a83）逐字节等于 head，rc0、item5 三新增行全在 head；view-service/renderer-canary-sse.html（blob 9655cc77）与 view-service/renderer-history-live-order-regression.js（blob 5f111a88）new==head。
- 并集核验（evidence/ITEMS-UNION.json）：六件非 docs 并集 37；集成头相对旧 main 80c6e75d 非 docs 集 38；唯一 extra＝internal/version/helper_0233_test.go（已授权审计范围提交 f75a36641，test-only），missing＝0。

## 审计范围提交（组长裁定甲，孤立供单独核）

internal/version TestExternalHelperPathsAndLockRemainBounded 的 B 范围 allowlist 不含 item4 改动的两测试文件 ⇒ 中间门唯一红。隔离实核：fix fc22a00f 单跑即红、main 同测绿、allowlist 在 fix 基线与 main 逐字相同 ⇒ 候选自身携带，非合并引入（evidence/GO-ATTEMPT1-ANALYSIS.md、AUDIT-ISOLATION.txt）。

组长 12:50:05Z 裁定甲落地为孤立提交 f75a36641：仅 internal/version/helper_0233_test.go，2 行增（一行注释引 S-HELPER-STALE-ACK 复核 PASS review/qwen38mvb4/helper-stale-ack-review-20261130 4f48b700＋tests/test_ack_outbox.py、tests/test_connection_claim_cancellation.py 两测试路径）。不改候选、不改产品运行码、不动锚点 5c64fdb5、与 VERSION 提交分开。单跑 TestExternalHelperPathsAndLockRemainBounded／TestR60ReleasePins／TestHubOnlyHelperProductBlobsUnchanged 均 ok。

## 最终门（SOURCE ea72111ad，干净 tracked 树）

环境：普通 UID、隔离 HOME、锁定 Python 3.12.3 venv（/tmp/qwen-staleack-venv，websockets 15.0.1）、官方 go1.22.2（build.sh 用 /usr/bin/go；浏览器门用 /tmp/r65-official-toolchain 官方发行件，二者同版）、GOPROXY=goproxy.cn、GOMODCACHE/GOCACHE 共享本地缓存、短 TMPDIR。原始日志与元数据在 evidence/；压缩前 SHA256 在 evidence/LOG-HASHES.json；attempt1 原日志全留，不抹不改。

| 门 | 读数 | 证据 |
| --- | --- | --- |
| build.sh（官方 go1.22.2，含 run-build-tests 全量） | attempt2 rc0：BUILD_TESTS_OK helper_profiles=2 python=27 shell=2；双 profile 各 1369/1369（claude／codex）；四制品 SHA 见 ARTIFACTS.json。attempt1 rc1 唯一红＝codex guide_staging 2s 边界负载 flake（r64b O-2 已知预存），单跑隔离 25 绿，原日志保留 | evidence/build/（RUN.json）、build-attempt1/、ARTIFACTS.json |
| identity/extseat/m8/cmd/workpulse/version 整包 PG strict（HUB_TEST_PG_STRICT=1 SKIP_OK=0，-p 1） | rc0：2615 PASS／37 SKIP／0 FAIL（含子项；顶层 1496／19／0）；15:23→16:15Z | evidence/go-final/ |
| 同口径 main 基线 edb83a83（/tmp/wt-r69-main-edb） | attempt2 rc0：2594 PASS／37 SKIP／0 FAIL（含子项；顶层 1480／19／0），与 r68 main 基线计数口径一致。attempt1 rc1 唯一红＝m8 TestExternalSeatSenderReplyRoundTripPGAndHub PG 死锁 SQLSTATE 40P01 负载瞬态（同用例集成 SOURCE 侧绿），重跑未复现；attempt1 原日志与分因 NOTE 保留 | evidence/go-main-edb/、go-main-edb-attempt1/ |
| SKIP 双向差集 vs main edb83a83 | 0（双方各 37 跳过，逐名双向差集空；对 attempt2 重算） | evidence/SKIP-DIFF-FINAL.json |
| 全量浏览器 runner 不选格（Chromium＋WebKit） | 82 格不选格：80 格 rc0；唯 console_hide_dissolved_chromium／webkit rc2（各 1 例 HD2 超时）＝item6 与 main 预存 HD2 的规格冲突，非负载非环境（隔离复跑仍红、main 同环境绿、main＋item6 单件即红），定因与候裁定选项见 evidence/HD2-CONFLICT-FINDING.md；aggregate_rc=2 | evidence/browser-final/ |
| PWA WebKit 两腿专项（组长点名） | console_pwa_webkit rc0、console_pwa_real_webkit rc0（本席 WebKit 26.6 实跑绿；togpt60 宿主缺依赖 rc3 问题在本席不存在） | evidence/browser-final/browser-full.receipt |
| OpenSpec 1.16.0 strict --all | rc0：77 passed／0 failed（含 item5 新 change view-live-history-order-hotfix） | evidence/openspec-final/ |
| check_coords | rc0：checked=383／missing=0 | evidence/coords-final/ |
| helper 0.2.3.51 Linux 包 | 打包 rc0＋验证 rc0：72 成员，commit ea72111ad、tree 93f4643cc、lock_sha256 5ef8d581…（批准哈希未动）；SHA256 0a916b2c9943704864b7d6b304c21bf51df1e9b8ddcd7af3b74fdde64e50a247，312652 字节；制品 /tmp/r69-helper-release-0.2.3.51.tar.gz，不上传、不推席位 | evidence/package/（PACKAGE-VERIFIED.json、RUN.json） |

四制品 SHA256（官方 go1.22.2 build.sh，evidence/ARTIFACTS.json）：
- fcs：ff7abeb0773c90d5fb9a3c0b50b8111b3ed82203747ff99595b007002079b4e7（15618200 字节）
- file-service：6f6ac7baf2a8c0358bec4cfafc6fc8f0fd88e3eefc4c86ec7d5e1c82f94e6e30（9420952 字节）
- nodeagent：8bd21d59a80cde79c3f73653001591dd4b3529e2474dae0f77da9ad341fb3163（6099096 字节）
- workpulse：b3931fc8b7643b000e4a0f6381220d25fbf3e4a19056b1840d737eeb66ce1584（44343448 字节）

浏览器环境（r67 补件配方）：node v22.23.1、Playwright shim Chromium 1.56.1＋WebKit 1.63.0、PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh（webkit-2359 用户态包装器）、GIO_EXTRA_MODULES=/tmp/r67supp-h2-tls/gio、PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright。开工探针 WEBKIT_LAUNCH_OK version=26.6（evidence/WEBKIT-PROBE.json）⇒ togpt60 宿主缺依赖致两 PWA WebKit 腿 rc3 的问题在本席环境不存在，本件实跑确认（见上表专项行）。

## 浏览器门唯一红：item6 与 main 预存 HD2 规格冲突（候组长裁定，集成方不自行处置）

全量浏览器唯一红＝console_hide_dissolved 两引擎的 HD2「history stays」断言（waitForFunction 8000ms 超时）。定因闭环（evidence/HD2-CONFLICT-FINDING.md＋browser-hd2-isolate／browser-hd2-mainedb／browser-hd2-mainplus6／browser-hd2-probe）：

- 隔离复跑仍红（load 9.4）⇒ 非负载 flake；main edb83a83 同环境隔离绿 ⇒ 非本席环境；main＋item6 scratch 单件合并即红 ⇒ 非多件相互作用。
- HD2 属 main 预存格（fec4f5a31 引入，r68 线；不在 item6 候选基线 3ee430cf 内 ⇒ item6 复核门从未跑过 HD2）。HD2 要求解散后左栏 #tempGroupsList 仍含 AG8＋「已解散」。
- item6 按自家已复核规格实现：TGM-001 左栏隐藏解散项（renderTempGroups 过滤 #tempGroupsList）；TGM-002 管理表 #tempGroupItems 保留全部历史（item6 自家新格断言「management history retains all six groups」，两引擎 rc0）。定点探针实证：集成树左栏仅 AG7、管理表含 AG7＋AG8（已解散（owner））；main 树左栏含 AG8 已解散。
- 定性：两件均已复核、对同一 DOM 元素编码互斥要求；item6 实现与自家规格自洽，冲突在规格层。集成方无权改写候选或 main 回归，候组长裁定（甲＝授权孤立 test-only 回归对齐提交把 HD2 历史断言改指管理表；乙＝退 item6 返工；丙＝剔除 item6 五件先发）。裁定前分支冻结于 SOURCE＋证据提交。

## 已知预存 flake（不修，另单口径）

- codex guide_staging 2s 边界时序（r64b O-2）：负载敏感，build attempt1 红、attempt2 绿、单跑隔离绿。零引用本批改动代码。
- m8 TestExternalSeatSenderReplyRoundTripPGAndHub PG 死锁 SQLSTATE 40P01：main edb83a83 基线 attempt1 唯一红，负载瞬态；同用例集成 SOURCE 侧绿。main edb83a83 基线 attempt2 复跑 rc0（2594／37／0），死锁未复现；attempt1 原日志与分因 NOTE 保留（evidence/go-main-edb-attempt1/NOTE.txt）。

## 边界与未做

- 无生产操作、无部署、无席位升级、无制品上传、不推 main。
- item3 分支 docs 增量（3e93eaf4）与 item6 复核分支 docs 增量（9e8aef15）未并入（按冻结坐标口径）。
- 开放项 O-1（死信头行永久滞留）、O-2（有未确认头时重连白等 3 秒）、R68-O1 均另单，本件不处置。
- 后续小单 S-HUB-CONFIRM-HELPER-EVIDENCE-20261130 与 S-HISTORY-CAPACITY-GAP-REVIEW 排本件之后，未插队。
- scratch 对照树（只读实证用，未推任何分支）：/tmp/wt-r69-main-edb（main edb83a83）、/tmp/wt-r69-item6（候选 tip 8a2742b6）、/tmp/wt-r69-mainplus6（main＋item6 试并）。HD2 冲突候裁定期间集成分支不再追加产品改动。
