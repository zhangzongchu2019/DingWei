# r69 集成（中间件：items 1～4＋6，共 5／6；item5 候快进 main）

依据组长 S-R69-INTEGRATION-20261130（2026-11-30T11:10:02Z）。只 merge、不 rebase、不改写候选、不部署、不推 main、不升级席位。本件为中间交付：items 1～4 已并入并报门初读；item6（菜单隐藏已解散编组）经 togpt60 复核 PASS（a5b6f0d8）、组长 11:50:51Z 授权后于 14:4xZ 并入（merge 4f602d7a7）。现 5／6 件已并，仅余 item5（现网 View 热修，候组长快进进 main，togpt60 期限 12-01T06:00Z）。item4 范围审计阻断候组长裁定（甲／乙，见下节）；SOURCE 与全门定在六件并完＋审计处置后。VERSION 抬 0.2.3.51 与 SOURCE 提交定在全部六件并完之后，本中间件不动版本位（仍 0.2.3.50）。

## 输入与合并

- 基 main：80c6e75d778382561274acf9a673c3fdf9ee0bf4（r68 已结项）。候选共同基：3ee430cfc95f11b1543e060eb227d0e4793241aa。
- 集成分支：qwen38mvb4/r69-integration-20261130；工作树 /home/is3/dw-r69-integration。
- 合并链（全部 --no-ff，父序＝集成头在前、候选在后）：
  1. d0dcdcbcd：item1 coder56solzzc/console-view-startup-guard-20261129 tip 5e8f698ebe32ce7db3c00c7fb149d2945e2deb3c（复核 togpt60 PASS 16fe96e8）。
  2. fe7e9d10e：item2 coder56solzzc/hub-ingress-overflow-20261128 tip 3016715017ba75e3167968d682f5796eb1178a97（复核 togpt60 PASS-WITH-CHANGES 38782b11）。
  3. 671993e82：item3 coder56solzzc/mcp-auto-recv-impl-20261127 冻结坐标 8eb023bbc9cbb5e68fd4ba1fd1e6abdb985991b2（复核 qwen PASS 0c4a0d7c）。注意：该分支远端头已前进至 3e93eaf49fff6cc00daa71205bcc9527552f5b9a，实核为 8eb023bb 之上仅 docs 增量（祖先关系成立）；按派单冻结坐标并入，docs 增量未并入，见 merge 提交说明与 evidence/ANCHORS.md。
  4. 4ac0ec0cd：item4 fix/helper-stale-ack-block-20261130 tip fc22a00f2e0a019c312cc31ae679471c41f8067f（复核 qwen PASS 4f48b700）。
  5. （证据提交 1519ce636：中间报告与门初读。）
  6. 4f602d7a7：item6 coder56solzzc/console-hide-dissolved-groups-20261130 tip 8a2742b6aa57b06d2280e6be5fa016e5ae983a75（复核 togpt60 PASS a5b6f0d8；复核分支头续进 9e8aef15 仅 docs，候选冻结 tip 并入；候选 SOURCE 7c8858fa2）。
- 冲突：五件合并（1/2/3/4/6）全部 clean，零冲突，无逐处解决记录需要（evidence/MERGE-LOG.md）。
- 中间合并 tip：4ac0ec0cd（items 1～4）→ 4f602d7a7（＋item6）；证据提交 1519ce636。当前分支头见交件信 ls-remote。

## 逐件非 docs 一致性

判据：候选自身非 docs 补丁（base→tip）与并入后（main→集成头）补丁逐字一致（剔除 index 行与 @@ 行号位移）；另附 blob 级对照。四件全部 patch_preserved=true（evidence/ITEMS-VERIFY.json，脚本 evidence/r69-verify-items.py）：

- item1：4 个非 docs 文件。internal/m8/console_auth.go 与 tools/run-browser-regressions.py 两件 blob 与候选 tip 不同，系 main（r68 v2）同文件已有演进＋候选改动叠加：前者补丁逐字同；后者同为新增三行、行号因 main 插入位移。其余两件 blob 相同。
- item2：18 个非 docs 文件，blob 级全同。
- item3（冻结 8eb023bb）：9 个非 docs 文件，blob 级全同。
- item4：3 个非 docs 文件（app.py、test_ack_outbox.py、test_connection_claim_cancellation.py），blob 级全同。

- item6：3 个非 docs 文件（internal/m8/console_auth.go、tools/run-browser-regressions.py、view-service/console-temp-group-menu-regression.js）。前两件与 item1 共享：简单 base→tip==main→head 判据对共享文件不适用（含两件叠加），改按实际合并顺序三方重构（item1 并入 main、再 item6 叠加，共同基 3ee430cf）逐字节等于 head，两步均 rc0、reconstructed_equals_head=true，两件新增行全在 head（evidence/SHARED-FILES-VERIFY.json）⇒ 叠加无丢失。第三件 blob 级同。

并集核验：集成头相对 main 的非 docs 文件集 == 五件（1/2/3/4/6）非 docs 文件并集（35），extra=0、missing=0（evidence/ITEMS-UNION.json）。

## 门初读（中间 tip 4ac0ec0cd）

环境：普通 UID、隔离 HOME=/tmp/r69-rbt-home、锁定 Python 3.12.3 venv（/tmp/qwen-staleack-venv，哈希锁与 stale-ack 复核同）、官方 go1.22.2（/usr/bin/go）、GOPROXY=goproxy.cn、GOMODCACHE 共享本地缓存、短 TMPDIR。原始日志与元数据在 evidence/。

| 门 | 读数 | 证据 |
| --- | --- | --- |
| run-build-tests.sh（完整） | rc0；BUILD_TESTS_OK helper_profiles=2 python=27 shell=2；双 profile 各 1369/1369（claude／codex，groups 1357＋12）；inventory files=100 | evidence/rbt-intermediate.log.gz、rbt-intermediate-RUN.json |
| identity/extseat/m8/cmd/workpulse/version 整包 PG strict（HUB_TEST_PG_STRICT=1 SKIP_OK=0，-p 1） | 首跑 rc1（三红，两属 runner 环境缺项、一属 item4 范围审计红，见下节）；修正环境 attempt2 rc1：2614 PASS／37 SKIP／1 FAIL（含子项；顶层 1495／19／1），唯一红＝TestExternalHelperPathsAndLockRemainBounded（item4 范围审计，候裁定）；环境两红转绿 | evidence/go-intermediate-attempt1/、evidence/go-intermediate/ |
| 同口径 main 基线（80c6e75d7，/tmp/wt-r69-main） | 首跑主动中止留档；修正环境 attempt2 rc0：2594 PASS／37 SKIP／0 FAIL（顶层 1480／19／0），与 r68 main 基线计数逐字同 | evidence/go-main-attempt1/、evidence/go-main/ |
| SKIP 双向差集 vs main | 0（双方各 37 跳过，逐名差集空） | evidence/SKIP-DIFF.json |
| OpenSpec 1.16.0 strict --all | rc0，74 passed / 0 failed | evidence/openspec-strict-intermediate.log |
| check_coords | rc0，checked=383 / missing=0 | evidence/coords-intermediate.log |

计数口径：含子项与顶层分列（SKIP-DIFF.json／各 PARSED.json）；集成相对 main 净增 20 个通过用例（2614−2594），唯一失败为 item4 范围审计（候裁定）。identitytest 空包 skip 不计入被跳过测试。原始日志压缩前 SHA256 在 evidence/LOG-HASHES.json；attempt1（含环境缺陷与主动中止）原日志全留，不抹不改。

浏览器全量（Chromium＋WebKit 不选格）、官方 build.sh 四制品、helper 0.2.3.51 包坐标与 SHA 属最终门，待六件并完、SOURCE 定稿后在干净树执行；本中间件不冒称已跑。本席浏览器环境已预核在位（r67 补件配方：Chromium Playwright 1.56.1＋WebKit 1.63.0 经本席 Node shim、webkit-2359 用户态包装器、GIO TLS 模块；node v22.23.1、官方 go1.22.2）。

## 阻断发现与处置：item4 撞 helper B 范围锁审计（组长裁定甲，已解）

internal/version TestExternalHelperPathsAndLockRemainBounded 的 allowlist 不含 tests/test_ack_outbox.py 与 tests/test_connection_claim_cancellation.py，而 item4 恰改这两件（＋29／＋3 行）。单测隔离：fix fc22a00f 单跑即红、main 80c6e75d 同测绿；allowlist 在 fix 基线与 main 逐字相同 ⇒ 候选自身携带，非合并引入。stale-ack 复核派单门范围（run-build-tests＋helper python 整包）不含 internal/version Go 包，故当时未暴露；本件如实报为新门范围内的新增发现。

组长 2026-11-30T12:50:05Z 裁定甲：授权集成分支单独追加一个审计范围提交，只在 TestExternalHelperPathsAndLockRemainBounded 允许清单加 tests/test_ack_outbox.py 与 tests/test_connection_claim_cancellation.py 两测试路径，清单旁一行注释引 S-HELPER-STALE-ACK 复核 PASS（review/qwen38mvb4/helper-stale-ack-review-20261130 4f48b700），只放行测试文件；不改候选、不改产品运行码、不动锚点 5c64fdb5、与 VERSION 提交分开。

已落地：审计范围提交 f75a36641（仅 internal/version/helper_0233_test.go，2 行增：一行注释＋两测试路径）。单跑 TestExternalHelperPathsAndLockRemainBounded／TestR60ReleasePins／TestHubOnlyHelperProductBlobsUnchanged 均 ok（internal/version 1.469s）。锚点 5c64fdb5 未动、产品运行码未动。此提交孤立，供集成复核方单独核。

计数推论：修正环境 attempt2 全量唯一红即本审计测试（2614 PASS／37 SKIP／1 FAIL）；本提交使其转绿 ⇒ 当前树逻辑读数 2615 PASS／37 SKIP／0 FAIL。权威全量以六件＋SOURCE 定稿后的干净树整跑为准（item5 并入后 main 再前进，须重跑）。分因与隔离证据：evidence/GO-ATTEMPT1-ANALYSIS.md、evidence/AUDIT-ISOLATION.txt。

## 待办与边界

- item5：togpt60lunazzc/view-hotfix-merge-20261130 开工实查尚未建分支；候组长把它快进进 main 后，fetch 新 main 并入本分支。
- item6：已并入（4f602d7a7，togpt60 PASS a5b6f0d8，组长 11:50:51Z 授权）。
- 全部六件并完后：SOURCE 版本提交（8 件版本文件 0.2.3.50→0.2.3.51，按 r68 批准清单），随后全门。
- 本件无生产操作、无部署、无席位升级、无制品上传。
