# S-DELIVERY-BACKLOG-P2D — P2d-a 状态查询检查点

- 实施 request_id：`k31t2075-delivery-backlog-p2d-a-checkpoint-20261204-01`
- 分支：`k31t2075/delivery-backlog-p2d-20261204`
- 产品／OpenSpec SOURCE：`ad42ac66d29dfe4e6cda1b218bbac47be2615026`
- 基线：P2bc SOURCE `36ec8c3a6dd2fddcb7becc3a53b1b6491259f2db`，证据 `efc9bf9c8e8ecf3804b2882c6082af4832142dd5`
- 本检查点只交 P2d-a。未实现 P2d-b 撤回状态迁移，未新增 SQLite／PG 迁移，未实现 `dw-ext_`，未并 main、未部署、未升版本位。

## 实现范围

1. Hub 在原发送方归属与当前授权检查后，加性返回 `delivery_state`、`queue_position`、`terminal_reason`、`withdrawn`；原 `phase` 与 inbox 投影不变。公共状态与终态原因均走闭集，原始 `last_error` 不外泄。
2. `queue_position` 复用 Claim 当前候选、fresh-first、`created_at,id` 次序及活跃发送排除；退避、活跃发送阻塞、非队列态或未知为 `null`。查询使用独立只读 WAL pool。
3. `send.py --status` 仍只收 caller request_id；仅在本地 journal 已有内部 `dw-dlv_` 时，经既有认证连接做有界附加查询。远端不能覆盖本地 outcome／phase，失败或撤权不缓存越权状态，不重发正文。
4. `--backlog` 仍只收 delivery_id；30 分钟／4 小时沿用 P2a 的 1800／14400 秒阈值。外部 `dw-ext_` 不进入内部查询。
5. OpenSpec delta 演进 DBL-003 并登记 DBL-004／005；DBL-005 的实现任务仍在 P2d-b，不因本检查点勾成完成。

## 门读数

| 门 | 结果 | 证据 |
| --- | --- | --- |
| `scripts/run-build-tests.sh` | rc0；`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2` | `evidence/gates/run-build-tests.log` |
| store 定向 | rc0 | `evidence/gates/store-targeted.log` |
| m8 定向 | rc0 | `evidence/gates/m8-targeted.log` |
| helper `test_delivery_status.py` | 21 tests，OK，rc0 | `evidence/gates/helper-delivery-status.log` |
| store 整包 PG strict，清洁 env、真实短 TMPDIR、`-p 1` | rc0；顶层 478 PASS／0 FAIL／5 SKIP；含子测试 759 PASS／0 FAIL／5 SKIP | `evidence/gates/pg-strict-store-summary.json` |
| m8 整包 PG strict，清洁 env、真实短 TMPDIR、`-p 1` | rc0；顶层 1117 PASS／0 FAIL／27 SKIP；含子测试 1910 PASS／0 FAIL／47 SKIP | `evidence/gates/pg-strict-m8-summary.json` |
| OpenSpec `--all --strict` | 93 passed／0 failed | `evidence/gates/openspec-all-strict.log` |
| Console backlog Chromium | 10 PASS／0 FAIL | `evidence/browser/console-receiver-chromium.log` |
| Console backlog WebKit | ENV NOT_RUN：宿主缺库；未安装 root 依赖，不换算 PASS | `evidence/browser/console-receiver-webkit.log` |
| renderer delivery status Chromium | 候选两轮与基线 36ec 均在同一既有 unknown snapshot 确认等待超时；不归本件，也不写 PASS | `evidence/browser/renderer-delivery-*.log` |
| SQLite／PG 迁移差 | 零差，rc0 | `evidence/gates/migrations-zero-diff.*` |

store 五项具名 SKIP：`TestConsoleTaskLegacyDODMigrationPendingProductionCount`、`TestConsoleTaskStartRequiresAcceptanceLinkPendingStartGateRuling`、`TestFeishuStickyOldHubMigrationRollbackCompatibility`、`TestR10OldR48HubUpgradeAndRollbackOnIsolatedCopy`、`TestR10RestartChildAuthority`。

store 与 m8 的全部具名 SKIP（含跳过子测试）逐项列于 `evidence/gates/PG-STRICT-SKIPS.md`；机器生成计数与名单分别见两份 `pg-strict-*-summary.json`。

### 初次非最终 Go 跑的归属与复跑

保留 `go-store-m8-p1-prelim.log`：该次继承 SH／DW 环境，不作为 strict 门。m8 曾有两类红：

- `TestExternalTargetOldAndNewHelperPG` 子进程缺 `websockets`；改用 `/opt/dingwei/sessionhelper-venv/bin` 的清洁 PATH 后消失。
- `TestExternalSeatSenderReplyRoundTripPGAndHub` 曾出现一次 PG `deadlock detected (SQLSTATE 40P01)`。没有仅凭一次红宣称既有或本件回归；候选与基线 36ec 在同环境、同 `-count=3` 定向复跑均 rc0（各含 old/new helper 与 sender reply 两组，各 135.482s／131.195s）。最终结论以本次完整 strict 整包为准。

`go vet` 候选与基线均只报既有七项 `FeishuStickyKey` unkeyed，原文与 rc 均保存，归 O-VET-FEISHU-STICKY；不作为本件新增问题。

## 撤修刀

五把均在独立 detached worktree 修改后恢复，非零退出且红在指定业务断言，不用编译错冒充：

| 刀 | 业务断言 | rc |
| --- | --- | --- |
| 队列同刻 ID 次序反向 | `QUEUE_POSITION` | 1 |
| 公共终态原因改为原始 `lastError` | `P2D_STATE_PHASE_SEPARATION` | 1 |
| 远端覆盖本地受理 outcome | `P2D_REMOTE_CANNOT_OVERWRITE_LOCAL` | 1 |
| 删除 CLI 状态展示 | `P2D_BACKLOG_STATE_PRESENTATION` | 1 |
| 删除 sender 地址归属检查 | `other sender can inspect delivery` | 1 |

原文见 `evidence/mutations/`。

## 环境与边界

- 浏览器：Node v22.23.1、Playwright 1.45.3、Chromium 127.0.6533.17；版本与 WebKit runner 路径／SHA 见 `evidence/browser/ENVIRONMENT.txt`。
- 每次大门前的 df 原文随对应日志保存；当前宿主 `/`、`/tmp`、`/data` 可用空间均高于 100GB。
- SOURCE 后只追加本报告、测试证据与 OpenSpec tasks 勾选；产品路径零差证明随最终证据保存。
- P2d-c 才跑完整双引擎 runner 与更多受影响包；本片浏览器红、WebKit ENV NOT_RUN 均如实保留，不冒充完整门。

## 复现

最终 PG strict 使用下列共同环境，分别对 `./internal/store` 与 `./internal/m8` 执行：

```bash
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/bin:/bin \
  HOME=/home/is3 TMPDIR=/tmp HUB_TEST_PG_STRICT=1 \
  GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod \
  GOCACHE=/home/is3/.cache/go-build \
  go test -json -p 1 -timeout 30m -count=1 ./internal/store # 或 ./internal/m8
```

`evidence/gates/summarize_go_test_json.py` 从原始 JSON 生成用例计数与具名 SKIP；`SHA256SUMS` 覆盖本报告及全部原始证据。
