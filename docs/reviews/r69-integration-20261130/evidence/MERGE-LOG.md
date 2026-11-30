# 合并记录（只 merge --no-ff，无 rebase、无改写）

基 main：80c6e75d778382561274acf9a673c3fdf9ee0bf4
候选共同基：3ee430cfc95f11b1543e060eb227d0e4793241aa

4ac0ec0cd 671993e82 fc22a00f2 merge: r69 item4 helper-stale-ack-block-20261130 fc22a00f (review qwen PASS 4f48b700)
671993e82 fe7e9d10e 8eb023bbc merge: r69 item3 mcp-auto-recv-impl-20261127 frozen 8eb023bb (review qwen PASS 0c4a0d7c; branch tip 3e93eaf4 docs-only ahead, not merged)
fe7e9d10e d0dcdcbcd 301671501 merge: r69 item2 hub-ingress-overflow-20261128 30167150 (review togpt60 PASS-WITH-CHANGES 38782b11)
d0dcdcbcd 80c6e75d7 5e8f698eb merge: r69 item1 console-view-startup-guard-20261129 5e8f698e (review togpt60 PASS 16fe96e8)

冲突：四件合并均 clean，零冲突（git status 无 UU/AA 等）。

## 逐件非 docs 一致性（ITEMS-VERIFY.json）
判据：候选自身非 docs patch（base→tip）与（main→head）patch 逐字一致（剔除 index/@@ 行号）。
item1 两件 blob 与候选 tip 不同系 main（r68 v2）同文件演进＋候选改动叠加：console_auth.go 补丁逐字同；run-browser-regressions.py 新增三行同、行号因 main 插入位移。其余各件 blob 级一致。
并集：head 相对 main 的非 docs 文件集 == 四件非 docs 文件并集（extra/missing 均 0，见 ITEMS-VERIFY 第一版 union 字段）。

## item6（2026-11-30T14:4xZ，组长 11:50:51Z 授权）
4f602d7a7 1519ce636 8a2742b6a merge: r69 item6 console-hide-dissolved-groups-20261130 8a2742b6 (review togpt60 PASS a5b6f0d8)
冲突：clean，零冲突。
复核锚：review/togpt60lunazzc/console-hide-dissolved-groups-review-20261130 组长锚 a5b6f0d8；开工实查远端头已前进至 9e8aef159950afc134bc8ae666f386dfc9e649bc，实核 a5b6f0d8 为其祖先、增量仅一提交「Record menu review conclusion」（docs），按冻结候选 tip 8a2742b6 并入。候选 SOURCE 7c8858fa2（fix 提交）＋8a2742b6a（docs 证据）。
共享文件：item6 与 item1 同改 internal/m8/console_auth.go 与 tools/run-browser-regressions.py。简单 base→tip==main→head 判据对共享文件不适用（含两件叠加）；改按实际合并顺序三方重构（item1 并入 main，再 item6 叠加，共同基 3ee430cf）逐字节等于 head，两件均 rc0、reconstructed_equals_head=true（SHARED-FILES-VERIFY.json），且两件新增行全在 head。叠加无丢失、无冲突。
并集：五件（1/2/3/4/6）非 docs 并集 35 == head 相对 main 非 docs 集 35，extra/missing 0（ITEMS-UNION.json）。

## 审计范围提交（组长裁定甲，2026-11-30T12:50:05Z 授权；14:5xZ 落地）
f75a36641 test(version): allow stale-ack helper test files in B-scope audit (r69 ruling 甲)
仅 internal/version/helper_0233_test.go，2 行增（一行注释引复核 PASS 4f48b700＋tests/test_ack_outbox.py、tests/test_connection_claim_cancellation.py 两路径）。锚点 5c64fdb5 未动、产品运行码未动、与 VERSION 提交分开。单跑 internal/version 三测 ok。解 item4 范围审计红。

## item5（2026-11-30T15:0xZ，组长 13:22:14Z 快进 main 信号）
80c7b915f 2757485a1 edb83a834 merge: r69 item5 new main edb83a83 (View hotfix into main)
main 80c6e75d→edb83a8345e4599caf938b65c36b38e453fdd9fd（快进无 force，80c6e75d 为 edb83a83 祖先实核）。新增三提交：2370ec66f Fix live view messages sorting before older history／6d4d9f373 test cross-generation view event ordering／edb83a834 Document View hotfix merge verification。
冲突：clean，零冲突（含共享 tools/run-browser-regressions.py 自动合并）。
item5 非 docs 三件：tools/run-browser-regressions.py（与 item1/item6 共享，按实际合并顺序三方重构 cur=2757485a1/base=80c6e75d/other=edb83a83 逐字节等于 head，rc0、item5 三新增行全在 head）、view-service/renderer-canary-sse.html（new==head，blob 9655cc77）、view-service/renderer-history-live-order-regression.js（new==head，blob 5f111a88）。
并集：六件非 docs 并集 37；head 相对旧 main 80c6e75d 非 docs 集 38；唯一 extra=internal/version/helper_0233_test.go（审计范围提交 f75a36641，已授权 test-only），missing 0（ITEMS-UNION.json）。
六件至此全部并入。
