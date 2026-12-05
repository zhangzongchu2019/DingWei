# S-R72-P2-DEDUP-FIX 定因与修复

## 结论

回归由 P2d-a `ad42ac66` 引入，不在 P2bc，也不是 request_id 入账去重失效。最终 SOURCE 为 `474c831357d4a0165ebcb2912df678f79021b401`。核心修复 `a0f2d315` 只改两个 helper 产品文件；其后按组长补充裁定增加 CLI 文案、规格合同与两格分路回归测试，未修改既有测试断言或放宽不变量。

## 定因

`ad42ac66` 在通用 `OutboundRecovery.status` 内增加一次 Hub `query_status`。自动恢复轮询与显式 CLI 都经过同一个 `mcp_send_status` IPC，因此原应为本地受理读取的路径也开始等待远端：

1. 正常情形下，连续补查可撞 Hub 既有 100ms 静默节流，后一次查询等满 helper 的 2 秒超时；这段时间越过首次写出的 1 秒未 ACK 重试点。
2. delay／hang 故障下，新增查询再增加 2 秒或不定等待，导致首个 CLI 受理超时。
3. request_id 仍只创建一个持久 delivery；重复的是同一 `delivery_id` 的物理重试写出，所以出现 2／3 wire 对 1 creation。`session_reconnected released=0` 不是本次重复写出的根因。

对照：P2bc `36ec8c3a6` 在 GOMAXPROCS=2 下 5／5 全绿；`c1b190ed` 在 GOMAXPROCS=2 与默认并发度下均为主测试 5／5 红、delay 5／5 红、hang 5／5 红。

## 修复与边界

- 保留原本地状态读取为 `local_status`；`mcp_send_status` 的 request_id IPC 固定走该路径，恢复 P2bc 的零新增网络等待。
- 直接调用权威 `status` API 的补查与校验不变；既有 `delivery_status_v1`／`send.py --backlog DELIVERY_ID` 实时查询不变。
- **口径变化**：`send.py --status REQUEST_ID` 回到本地受理投影，不再为该 IPC 轮询执行实时 Hub 补查。这是为恢复投递关键路径不变量所作的窄化，不冒充仍提供实时补查。
- P2d-c 已依次 cherry-pick 核心修复 `bf8f2804d` 与合同补充 `c471fba91`、`40f8e865a`；首次 cherry-pick 前后 F-P2DC-01 在办 diff 逐字节相同，第二次 tasks.md 追加冲突已保留双方记录，所有在办产品修改仍在工作树。

## 读数

| 项目 | 结果 | 原始证据 |
|---|---|---|
| c1b／GOMAXPROCS=2／count5 | 主测试、delay、hang 各 5／5 红 | `evidence/c1b-gmp2-count5.log` |
| c1b／默认／count5 | 主测试、delay、hang 各 5／5 红 | `evidence/c1b-default-count5.log` |
| P2bc／GOMAXPROCS=2／count5 | 全部绿 | `evidence/p2bc-36ec-gmp2-count5.log` |
| SOURCE／GOMAXPROCS=2／count10 | 两测试及 delay／hang 10／10 全绿 | `evidence/fix-local-status-gmp2-count10.log` |
| SOURCE／默认／count5 | 两测试及 delay／hang 5／5 全绿 | `evidence/fix-local-status-default-count5.log` |
| helper `test_delivery_status.py` | 21／21 | `evidence/helper-delivery-status.log` |
| helper `test_outbound_queue.py` | 54／54 | `evidence/helper-outbound-queue.log` |
| 撤修刀 | rc1；红在 `hosted_body_send_test.go:176` 与 hang `first_cli_acceptance` | `evidence/mutation-restore-remote-status.log` |
| m8 PG strict | rc0；1967 通过／0 失败／29 具名 SKIP | `evidence/pg-strict-m8.json`、`evidence/pg-strict-summary.json` |
| run-build-tests | rc0；`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2` | `evidence/run-build-tests.log` |

## 2026-12-05 合同分路补充

组长检查后明确要求修正原 P2d 计划与 delta 中的 request_id 实时补查。现已同步修改 DBL-003、设计、计划附则、proposal／tasks、`send.py` 帮助与 IPC 错误提示：`--status REQUEST_ID` 只读本地受理；`--backlog DELIVERY_ID`／`delivery_status_v1` 保留有界实时 Hub 查询。

新增两格真实 Unix-socket IPC 测试：

- `test_request_id_ipc_local_acceptance_never_queries_hub`：本地已有 delivery_id 仍零 Hub RPC；恢复远端 `status` 的撤修刀红在 `P2D_REQUEST_ID_ZERO_HUB_RPC`。
- `test_delivery_id_ipc_remains_live_hub_query`：经实际 `_make_delivery_status_handler` 与 WS 夹具取得实时结果；关闭实时查询的刀红在 `P2D_DELIVERY_ID_LIVE_HUB_RESULT`。

| 项目 | 结果 | 原始证据 |
|---|---|---|
| helper 状态套件 | 23／23 | `evidence/helper-status-suites-r2.log` |
| helper outbox 套件 | 54／54 | `evidence/helper-outbound-queue-r2.log` |
| request_id 撤修刀 | rc1，具名零 RPC 断言红 | `evidence/mutation-request-id-remote-r2.log` |
| delivery_id 实时性刀 | rc1，具名实时结果断言红 | `evidence/mutation-delivery-id-not-live-r2.log` |
| OpenSpec strict | rc0，93／93 | `evidence/openspec-strict-r2.log` |
| 最终 SOURCE／GOMAXPROCS=2／count10 | 两测试及 delay／hang 全绿 | `evidence/fix-final2-gmp2-count10.log` |
| 最终 SOURCE／默认／count5 | 两测试及 delay／hang 全绿 | `evidence/fix-final2-default-count5.log` |
| 最终 m8 PG strict | rc0；1967 通过／0 失败／29 具名 SKIP | `evidence/pg-strict-m8-final.json`、`evidence/pg-strict-summary-final.json` |
| 最终 run-build-tests | rc0；`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2` | `evidence/run-build-tests-final.log` |

兼容性自查：补充过程中曾给每次 `--status` 增加 stderr 提示，整包与隔离 count3 均红在 `EXT_TARGET_CLI_CONFIRM`，四个 resolve 子格连带失败。该提示并非裁定所需，已在 `474c83135` 移除；帮助、模块说明与 IPC 错误提示仍明确分路。修正后 `TestExternalTargetOldAndNewHelperPG` 同环境 count3 全绿（`evidence/ext-target-final-count3-after-stderr-fix.log`），最终整包重跑不沿用失败轮次冒充 rc0。

文件清单与摘要见 `SHA256SUMS`。推送与 `ls-remote` 结果以最终交件消息为准。
