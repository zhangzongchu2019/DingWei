# r73 清账与归档边界（方案甲 1～4、6 步）

发布提交 `913cc1bef69e009391f74e288fa167d29e5f74aa`（产品 SOURCE `091a9cc682f9a1da3856c4cde427aae5b55cf795`，版本 0.3.0.0）。上一结项 `80787f2dedbc8cae33e6ece9a673a65a193f09cd`（r72）。现网正式 PASS：ruling ㊿-补273 @ `3133a7fc24893b3294178917d88e37d2865ebc83`（GO-R73-PROD-20261209，双件 READY 2026-12-09T20:42:59Z，Hub 0.3.0.0）；集成复核 coder56 cd1998b9、预发 PASS 4c63449a（含回切演练）。

本次清账共 **34 个未归档变更、329 项任务**（清账前 280 勾／49 未勾）。**7 个变更全部任务已勾（58 项）→ 归档**；**27 个变更仍有未勾任务（49 项）→ 写交接、不归档**。本次无据证据补勾项（7 个归档变更的任务在实现与独立复核交件时已勾全）。

## 与上一结项（r72）的漂移

- `delivery-backlog-p2d`：r72 交接时 T-09/T-10/T-11 未勾（P2d-c 阻断返工未进 r72）；r73 件1 b4c1b5ea（SOURCE 11ea3175，coder56 R2 PASS 7bcd4ce2）并入后 T-09～T-12 全勾，F-P2DC-01 返工闭合 ⇒ 本次转归档。
- `kb-phase1-impl`：r73 件2 B4（58a1c3d7）并入追加交接记录；T-05 已于 r72 据独立 PASS 勾选，仍开放 T-06～T-09（B5/B6），不归档。
- `ext-helper-lite-l03`（r72 已归档）：r73 件3 在归档路径续写交接（git 随 rename 合并），不在本次未归档清单。
- 其余 26 个未归档变更 tasks 及证据坐标零漂移，既有完成与失败读数不改写。

## 归档名单（7 项，全部任务已勾，均有规格增量）

- `delivery-backlog-p2d`：12 项全勾；P2d-c 随 r73 发布（件1 b4c1b5ea），coder56 R2 PASS 7bcd4ce2。证据 docs/reviews/delivery-backlog-p2d-c-r2-20261205/REPORT.md。
- `ext-helper-lite-l05a`：6 项全勾；L05a 整片随 r73 发布（件3 764fd05b，SOURCE e10a7dbb），k31 产品／安全 PASS 33e3f117。证据 docs/reviews/lite-l05a-whole-20261207/REPORT.md。
- `ext-helper-lite-l05b`：4 项全勾；L05b 独立只读框架随 r73 发布（件3），k31 PASS 33e3f117。证据 docs/reviews/lite-l05b-readonly-framework-20261206/REPORT.md。
- `version-030`：5 项全勾；S-VERSION-030 随 r73 发布（件4 db4f7559，SOURCE 62766239），coder56 PASS 2a3aaf5f、组长确认 dw-dlv_7123d463。证据 docs/reviews/version-030-20261206/REPORT.md。
- `view-failure-notice-toast`：12 项全勾；S-NOTICE-TOAST 项1～3/4/6 随 r73 发布（件5 bed8e234），k31 PASS 14245c28。证据 docs/reviews/notice-toast-impl-20261206/REPORT.md。
- `helper-null-ack-backfill`：6 项全勾；随 r73 发布（件6 b0e3c5e8，SOURCE cd3e90f4），togpt60 R2 PASS de5db78f。证据 docs/reviews/helper-null-ack-backfill-20261206/REPORT.md。
- `view-delivery-terminal-reconciliation`：13 项全勾；S-NOTICE-TOAST 项5 随 r73 发布（件5），k31 PASS 14245c28。证据 docs/reviews/notice-toast-impl-20261206/REPORT.md。

## 未归档名单（27 项，仍有未勾任务）

| 变更 | 未完成任务 |
|---|---|
| `agent-http-mcp-gateway` | T-04、T-10、T-13 |
| `composer-bottom-fix` | T-07 |
| `console-hide-dissolved-rework` | T-05 |
| `console-safari-ux` | T-04 |
| `default-rules-dist` | T-10 |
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

未归档变更的逐项交接已追加至各自 tasks.md「r73 结项清账交接（2026-12-09）」节；真实验收、独立复核、外部事实或授权缺口不因 r73 整体上线自动闭合，不以集成门替代专项业务验收。

## 机器核对

`python3 docs/reviews/openspec-tasks-reconcile/check_coords.py`：**checked=933 missing=0**（rc0），原始输出 evidence/check-coords.log。TABLE.md 追加 r73 节 58 行（7 归档变更逐任务甲字坐标，末任务附 ruling ㊿ @ 3133a7fc）；全部坐标 git cat-file／git grep 可取（发布提交内交付报告 @ 913cc1bef）。逐变更勾/未勾计数见 evidence/TASK-AUDIT.json；清账脚本 evidence/reconcile-r73.py（只追加，不改写历史）。
