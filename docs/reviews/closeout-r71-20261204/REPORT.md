# CLOSEOUT-R71-PREP 结项准备报告

## 坐标与授权边界

- 发布候选：`29657998e3a69abebd4da691dea9455948b5aa39`；产品 SOURCE `3b8bd09f33403c02d8b4ca41b31465daddf8903f`。
- 归档与 PG 门源锚：`bd0a127d661fd1513b5d47375260a57f7bdc144a`；之后仅追加本目录交件证据，OpenSpec 与产品树不再变化。
- 依据 `docs/runbooks/RELEASE-CLOSEOUT-OPENSPEC.md` 第 1～3 步；不推 main、不执行镜像、不部署、不改发布提交。
- 独立复核：docs/reviews/r71-integration-review-20261204/REPORT.md @ 61385d9c2140b4a26f99aaeaef938c544fb6ccc6。
- 生产 `SWITCH_PASS`：docs/ops/prodops-r71-prod-20261204/STEP4-5-SWITCH-PASS.md @ f5a843fe295b0712b5ae33a55b5c0dfd7190bef8，时刻 2026-12-03T23:54:49Z。

## 清账与归档

发布时有 28 个未归档变更、259 项任务（220 已勾、39 未勾）。上一结项 `1e94a7837bb75c6a86e7e8acbd201268aea80474` 后只有四个新增变更的 tasks 有变化，其余 24 个变更原 tasks 零漂移。逐任务原文见 `TASK-AUDIT.json`，未归档原因逐项见 `RECONCILIATION.md`。

归档四项，均有规格增量、未使用 `--skip-specs`：

1. `def-guide-staging` → `archive/2026-12-04-def-guide-staging`
2. `delivery-backlog-p2a` → `archive/2026-12-04-delivery-backlog-p2a`
3. `feishu-contact-role-copy` → `archive/2026-12-04-feishu-contact-role-copy`
4. `r71-integration` → `archive/2026-12-04-r71-integration`

其余 24 个变更保留 39 个未勾任务，不归档。`view-file-tree-b`、`feishu-image-slice1`、`kb` 不在本发布候选的未归档目录中，本件未触碰。

新主能力 `guide-staging` 与 `delivery-backlog` 的 Purpose 占位句已改写并补 `context.md`；既有 `feishu-pm-access`、`release-quality-gates` 接收规格增量。

## 机器坐标

- 原 `check_coords.py`：**605 checked / 0 missing，rc0**。
- 补充检查覆盖新增 TABLE 与四个归档 tasks 中 docs/reviews＋docs/ops 引用：47 次引用、6 个唯一坐标，**0 missing，rc0**。

## 最终门

| 门 | 源锚 | 结果 |
|---|---|---|
| OpenSpec 1.16.0 `validate --all --strict` | 最终 OpenSpec 字节 | **89 passed / 0 failed，rc0** |
| 八包 PG strict `-p 1` | `bd0a127d661fd1513b5d47375260a57f7bdc144a` | **rc0；1846 顶层 PASS／3294 含子测试 PASS；24 顶层具名 SKIP／42 含子测试；0 FAIL** |
| 锁定 Python 专项 `TestGroupReplyMCP`＋`TestSpecMCPEndToEnd` | 同一源锚 | **两项实际 PASS，rc0** |
| 非 docs/OpenSpec 产品 diff | 发布候选 → 结项树 | **空，rc0** |

八包结果：`cmd/workpulse`、`internal/changeflow`、`internal/coordinatereview`、`internal/specconfirm`、`internal/specread`、`internal/taskdispatch`、`internal/store`、`internal/m8` 全部 `ok`。24 个顶层 SKIP 的名称与原因见 `SKIPS.md`，没有因 PG 不可用而降级。整门中按既有环境条件跳过的 `TestGroupReplyMCP` 与 `TestSpecMCPEndToEnd` 已另用锁定 `DW_SPEC_E2E_PYTHON` 实际运行，两项均 PASS、rc0，原日志见 `evidence/gates/pg-spec-e2e/`。

PG 首轮使用 `/tmp/k31r71.*/tmp`，因 UNIX socket 全路径过长在 `TestNotifySocketFirstStopPreservesNewListenerAtReboundPath` 出现 `bind: invalid argument`；为避免无效长门，进程组被停止，rc-15 与原日志保留于 `evidence/gates/pg-long-tmp-invalid/`。改用 `/tmp/c71.*` 后完整八包 rc0，不把首轮环境失败换算为业务红，也不隐藏。

最终 PG 门使用 allowlist 环境、隔离 HOME/WP、短 TMPDIR、临时内嵌 PG，普通用户运行；无生产 DSN、现网连接或继承 `SH_*`／`DINGWEI_*`／`DW_*`／`DATAD_*`。开跑前 `/tmp` 与 `/data` 均高于 100GB，原文随门保存。

## 后续

由组长执行方案甲第 4～7 步（main 快进、镜像、rulings），并另派复核。本席不自行验收或推 main。
