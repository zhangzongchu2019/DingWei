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
