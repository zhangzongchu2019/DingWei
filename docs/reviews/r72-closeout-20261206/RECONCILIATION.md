# r72 清账与归档边界

发布提交 `5fec7fa5335bbe4102f62d6ae7b31f7502422e29`（产品 SOURCE `a73d2715c010f4ae8b0df18314b7e9773056bfa1`，版本 0.2.3.57）。上一结项 `c3423c47eb96ea5a8cce83d4105c3cddf7793b6c`（r71）。现网正式 PASS：ruling ㊿-补265 @ `e8bb0157d6ba9daa1f52b0553235e3c746c2ae07`，SWITCH_PASS 2026-12-06T10:35:12Z。

本次清账共 39 个未归档变更、350 项任务（清账前 291 勾／59 未勾）。15 个变更为 r72 新增（上一结项无目录）；旧 24 个中 22 个 tasks 零漂移，2 个有漂移并已逐条核对：`external-send-result-b` 新增勾选 T-07（S-FIX-EXT-CAP-OUTAGE-RACE，仅测试夹具，k31 复核 PASS 62f4d113），`feishu-agent-sticky-default` 追加 S-FIX-R14-FAKECLOCK-RACE 交接记录（k31 复核 PASS 2414a5c5，未新勾任务）。

## 本次据证据补勾的 7 项任务

| 变更 | 任务 | 依据 |
|---|---|---|
| `kb-poc-k1` | T-09 | 独立复核 qwen PASS：docs/reviews/kb-k1-review-20261126/REVIEW.md @ 4b22472bab9bb08e65bf0339e8f88213992de679；K4 报告独立证据表同录。 |
| `kb-poc-k2` | T-06 | 独立复核 togpt60 派单更正后重判 PASS：docs/reviews/kb-poc-k2-review-20261129/REPORT.md @ d47646ca15a69271c133ac8a150306c8c2e1fe11；原 FAIL 与探针原文保留。 |
| `kb-poc-k3` | T-07 | 独立复核 qwen PASS 6/6：docs/reviews/kb-k3-review-20261202/REPORT.md @ c8f01b49058138f04b8cc33f8f0085c6f24e649f。 |
| `ext-helper-lite-impl` | T-04/T-05/T-06 | L01～L03 切片已随 r72 发布并通过合并独立复核 PASS c2888284cc25794846cbc40085e264091f2524b0；伞变更 T-07～T-11（L04～L08）保持未勾。 |
| `kb-phase1-impl` | T-05 | B4 已冻结于 SOURCE 58a1c3d7e9c78e91616c932711f869a07445ed96（k31 REVIEW-KB-B4-R2 PASS：docs/reviews/kb-phase1-b4-r2-independent-k31t2075-20261205/REPORT.md @ 62026fcab69e81501678f76bcffec7e39ba3c1d4）；B4 不进 r72、随 r73 集成，勾选仅记录实现与复核完成，不代表已集成。 |

## 归档名单（11 项，全部任务已勾）

- `delivery-backlog-p2bc`：9 项全勾；P2b＋P2c 随 r72 发布（c1b190ed 含 efc9bf9c），k31 复核 PASS 3ab20473、coder56 组合复核 PASS 535277b8、去重修复复核 PASS ba3cc9a3。
- `ext-helper-lite-l01`：4 项全勾；L01 随 r72 发布（2995607f），合并独立复核 PASS c2888284。
- `ext-helper-lite-l02`：5 项全勾；L02 随 r72 发布，合并独立复核 PASS c2888284，F-L02-EVID-01 补件增量核闭合。
- `ext-helper-lite-l03`：6 项全勾；L03 随 r72 发布（SOURCE 6a28dbda），合并独立复核 PASS c2888284。
- `helper-progress-close`：6 项全勾；R3 与 main 合并门见 p2bc-r3-main-merge-20261204 报告，随 r72 集成门与现网验收放行。
- `kb-poc-k1`：9 项全勾（本次据独立 PASS 补勾 T-09）；K1 独立复核 qwen PASS 4b22472b。
- `kb-poc-k2`：6 项全勾（本次据重判 PASS 补勾 T-06）；K2 独立复核 togpt60 派单更正后重判 PASS d47646ca，原 FAIL 原文保留。
- `kb-poc-k3`：7 项全勾（本次据独立 PASS 补勾 T-07）；K3 独立复核 qwen PASS 6/6 c8f01b49。
- `kb-poc-k4`：6 项全勾；K4 独立复核 qwen PASS c2ff69825，正式一期清单为 KB 一期立项输入。
- `p2bc-pwa-toolbar-fix`：5 项全勾；修复与上游 3b8bd09f 逐字节相同，三格归属基线既有、r71 已修，r72 复跑布局绿。
- `view-file-tree-b`：6 项全勾；P3 随 r72 发布（a8e37a9b，SOURCE 9d8c57c6），coder56 复核 PASS 49cd1d33。

## 未归档名单（28 项，仍有未勾任务）

| 变更 | 未完成任务 |
|---|---|
| `agent-http-mcp-gateway` | T-04、T-10、T-13 |
| `composer-bottom-fix` | T-07 |
| `console-hide-dissolved-rework` | T-05 |
| `console-safari-ux` | T-04 |
| `default-rules-dist` | T-10 |
| `delivery-backlog-p2d` | T-09、T-10、T-11 |
| `ext-helper-lite-impl` | T-07、T-08、T-09、T-10、T-11 |
| `external-mcp-target-reply` | T-05 |
| `external-send-result-b` | T-06 |
| `feishu-account-observation-b` | T-07 |
| `feishu-agent-sticky-default` | T-08、T-09 |
| `feishu-image-slice1` | T-11 |
| `feishu-pm-access` | T-05 |
| `feishu-reply-route-a` | T-08 |
| `feishu-visible-return-address-a` | T-07 |
| `hub-graceful-shutdown` | T-11 |
| `kb-phase1-impl` | T-06、T-07、T-08、T-09 |
| `mobile2` | T-10 |
| `pwa-console-entry` | T-10 |
| `r1-identify-high-risk-changes` | T-03、T-05、T-08 |
| `r11-freeze-legacy-console-spec` | T-05、T-07、T-08 |
| `r5-render-openspec-readonly` | T-07、T-08 |
| `r6-coordinate-review` | T-07、T-08 |
| `r62-live-consent-targets` | Integration follow-up |
| `r7-confirm-immutable-version` | T-03、T-04、T-05、T-06、T-07、T-08 |
| `r8-evidence-driven-change-lifecycle` | T-03、T-08 |
| `r9-pm-decision-request` | T-10 |
| `view-idle-stream` | T-04 |

未归档变更的逐项交接已追加至各自 tasks.md「r72 结项清账交接（2026-12-06）」节；真实验收、独立复核、外部事实或授权缺口不因 r72 整体上线自动闭合，不以集成门替代专项业务验收。

## 机器核对

`python3 docs/reviews/openspec-tasks-reconcile/check_coords.py`：checked=810 missing=0（rc0），原始输出 evidence/check-coords.log。TABLE.md 追加 r72 节 74 行；全部坐标 git cat-file／git grep 可取。逐变更勾/未勾计数见 evidence/TASK-AUDIT.json；清账脚本 evidence/reconcile-r72.py（只追加，不改写历史）。
