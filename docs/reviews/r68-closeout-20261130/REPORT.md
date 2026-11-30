# S-R68-CLOSEOUT B 结项清账与归档

## 坐标与范围

- 发布候选基线：`coder56solzzc/r68-integration-v2-20261128` commit `a1c2a44f931c714cfb3e7b5d3e274613b596eff8`，tree `bd08f27a513b45c1abffcb91447eb9e3a3fa4245`；SOURCE `a9b8023dfa06253d43dac7400aa3bfadcb8810ed`。
- 本 B 分支从该发布候选直接创建；不修改候选产品提交、不推 main、不部署。
- A 只读结项复核为 PASS，复核分支 `review/togpt60lunazzc/r68-closeout-review-20261130` commit `74f9e39cc40202989e467fdc2e5ed56efe7ef62f`，已含官方 Go 1.22.2 复打及逐项 SHA 证据。

## 1. OpenSpec 清账与交接

逐项读取候选 `openspec/changes/*/tasks.md`。发布候选有两个变更的任务全勾；其中 `r68-integration-v2` 可归档。`console-hide-dissolved-rework` 按业主特别指示保留未归档：原四项返工任务仍勾选，新增未勾 T-05，明确记录左侧菜单业主验收未通过、编组条目仍显示，待 coder56 修复后由业主重验及独立复核。

本轮 evidence/ruling 坐标最终检查：`python3 docs/reviews/openspec-tasks-reconcile/check_coords.py` rc `0`，`checked=383 missing=0`（基线清账 377 项，本次增加 5 项 r68 已完成任务及 1 项左侧菜单交接证据）。首轮因交接坐标后紧接中文句号被检查器当作 commit 一部分，得到 `383/1`；分隔符修正后先得到 `383/0` 再执行归档。首轮原始输出保留在 `evidence/coords-first-attempt.log`。

仍未完成、保留在 `openspec/changes/` 的 22 项及未勾任务数如下；各未完成任务的下一责任方和完成条件记录在对应 `tasks.md` 的任务行交接中：

| 变更 | 未勾任务 |
|---|---:|
| agent-http-mcp-gateway | 3 |
| composer-bottom-fix | 1 |
| console-hide-dissolved-rework | 1 |
| console-safari-ux | 1 |
| external-mcp-target-reply | 1 |
| external-send-result-b | 1 |
| feishu-account-observation-b | 1 |
| feishu-agent-sticky-default | 2 |
| feishu-reply-route-a | 1 |
| feishu-visible-return-address-a | 1 |
| hub-graceful-shutdown | 1 |
| mobile2 | 1 |
| pwa-console-entry | 1 |
| r1-identify-high-risk-changes | 3 |
| r11-freeze-legacy-console-spec | 3 |
| r5-render-openspec-readonly | 2 |
| r6-coordinate-review | 2 |
| r62-live-consent-targets | 1 |
| r7-confirm-immutable-version | 6 |
| r8-evidence-driven-change-lifecycle | 2 |
| r9-pm-decision-request | 1 |
| view-idle-stream | 1 |
| **合计** | **37** |

## 2. 归档

在坐标检查最终为 0 缺后，只归档全勾且非业主例外的 `r68-integration-v2`。命令：`openspec archive -y r68-integration-v2`（OpenSpec 1.16.0）。归档目录为 `openspec/changes/archive/2026-11-30-r68-integration-v2/`；归档工具创建 `openspec/specs/r68-integration-v2/spec.md`，增加 3 项 Requirement。未对 `console-hide-dissolved-rework` 运行 archive。

## 3. 门

- 坐标：`checked=383 missing=0`，rc `0`。
- OpenSpec strict：72 passed / 0 failed，rc `0`。
- 相关 PG strict 整包：命令、隔离变量、开始/结束 UTC、原始 JSON-lines、逐用例及包计数见 `evidence/pg-strict-final.*`；正式运行结果：rc `0`；test events `pass=3312, skip=42`；顶层用例 `pass=1825, skip=24`；package events `pass=10`，无失败。UTC `2026-11-30T10:08:33Z` 至 `2026-11-30T10:21:49Z`。完整命令与隔离环境见 `evidence/pg-run-final.txt`，原始 JSON-lines 与 rc/摘要均保留。
- PG 首轮原样保留在 `evidence/pg-strict-first-attempt.*`。失败原因为环境准备：没有注入 `DW_DESKTOP_INTEGRATION_PYTHON`、临时目录过长导致三条 UNIX socket 用例 `bind: invalid argument`、PATH 未含锁定 Python venv 导致 ext target 测试缺 `websockets`。修正后完整整包重跑，最终读数以 final 命名的日志为准。
- A 阶段官方完整 `build.sh` rc0，双 helper profile 各 1368/1368、Python 27、shell 2、`internal/m8` PASS；workpulse、fcs、file-service、nodeagent 四 SHA 全部匹配候选和现网。详情和首轮非官方版本字符串工具链的不匹配记录见 A 报告与 `review/togpt60lunazzc/r68-closeout-review-20261130`。

## Runbook lessons

新增 `docs/runbooks/R68-PROD-LESSONS.md`，记录三项执行教训：GO 明列控制器 `LOCK_OWNER`、`LOCK_REQUEST_ID` 与 preflight `CONTROLLER_SHA`，可判核阶段只读执行锁门；manifest `session_conn_seq` 使用完整 endpoint 键集并独立计数；巡检判据仅变更 `go_id`、`hub_pid`、`hub_version`、`hub_exe_sha256` 时执行方可按已批流程安装，其他差异停止交审。
