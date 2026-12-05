# P2d-a F-P2D-A-01 返工交件

- 实施／交件：k31t2075；request_id：`k31t2075-p2d-a-f01-20261204-01`
- 分支：`k31t2075/delivery-backlog-p2d-20261204`
- SOURCE：`06c121f108c7acb035701604bac4633f37243ca0`
- 被修 SOURCE：`ad42ac66d29dfe4e6cda1b218bbac47be2615026`
- 基准：coder56 复核 F-P2D-A-01；P2d-b 证据 tip `9e0b98feebdd377cb228dc744af1cfb2c1115375`
- 本件是追加返工，未合 main、未部署、未新增迁移；结论待 coder56 独立增量复核。

## 1. 状态查询修复

`deliveryStatusForSender` 在读取／返回 `delivery_state`、`queue_position`、`terminal_reason`、`withdrawn` 前，核持久 `SourceAgentID`／`TargetAgentID` 与当前同名地址的不可变身份：

- 旧发送方、旧目标或部分 provenance 缺失均返回与未知 ID 相同的 `{ok:false,status:denied}`，不返回队列名次或持久状态。
- 历史双缺失行只保留既有 `phase`／`inbox_lag` 观测，不获得四个新字段；这不扩张为撤回授权。
- 合法原身份控制仍返回四个字段；`receiver_backlog` 继续受原不可变身份与 `/subagent/` 约束。
- OpenSpec delta 明确上述兼容边界。既有权威状态测试夹具补齐真实 provenance，未放宽断言。

## 2. coder56 探针固定回归

复核方原探针已收进 `internal/m8/delivery_identity_regression_test.go`，同名保留旧发送方／旧目标同地址两例，并增加合法字段控制、部分 provenance 与历史双缺失规则。

- 修前 `ad42ac66`＋复核方原探针：rc1；旧发送方 `queue_position=2`、旧目标 `queue_position=3`，红在 `P2D_REBUILT_IDENTITY_NEW_STATE_MUST_NOT_LEAK`。
- 修后 SOURCE：定向状态、撤回及真实认证 WS 用例 rc0。

原探针、修前／修后原始 JSON 均在 `probes/` 与 `evidence/`。

## 3. P2d-b 同类路径同步修复

发现撤回结果通知也有同地址身份重建后的返回风险，并同步收紧修改／续办路径：

1. 发送方初次撤回在 CAS 前同时核原发送方与原目标；历史无双 ID 行不再借地址级只读兼容获得修改授权。
2. 向 helper 发送撤回及重连续办前核当前目标不可变身份与持久目标；目标重建不得推进连接 fence 或收到原投递撤回请求。
3. helper ACK 结算前核原目标；结果通知原发送方前再核双身份与当前通信授权，重建发送方收不到原投递撤回结果。
4. 新回归覆盖合法撤回控制、其他发送方拒撤、重建目标不得 ACK／续办、重建源不得收结果。

## 4. 撤修刀

四把刀均以 SOURCE `06c121f10` 在独立 detached worktree 执行，非编译错、非仅靠 rc 判刀：

| 刀 | rc | 具名业务断言 |
| --- | --- | --- |
| 移除状态字段前的不可变身份门 | 1 | `P2D_REBUILT_IDENTITY_MUST_MATCH_UNKNOWN`；结果 map 同时显示新增字段与 queue_position |
| ACK 恢复原目标缺失时的地址回退 | 1 | `P2D_REBUILT_TARGET_ACK_SETTLED` |
| 撤回结果通知移除原发送方／目标门 | 1 | `P2D_REBUILT_SOURCE_WITHDRAW_RESULT_LEAK` |
| 续办与发送两处同时移除原目标门 | 1 | `P2D_REBUILT_TARGET_RESUME_SENT` |

详见 `evidence/mutations/results.json`、逐刀 diff 与原始 log。第四刀同时撤两层是证明整段保护链敏感；单独撤 resume 外层会被发送层兜底，不冒充单刀有效。

## 5. 门读数

| 门 | 结果 |
| --- | --- |
| m8 整包 PG strict，短真实 TMPDIR、清洁环境、`-p=1`、固定 helper venv | rc0；顶层 1128 PASS／0 FAIL／27 SKIP；含子测试 1930 PASS／0 FAIL／47 SKIP；具名 SKIP 见 `m8-pg-strict-summary.json` |
| `scripts/run-build-tests.sh` | rc0；`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`；claude／codex 各 1518（1506＋12），110 文件 |
| OpenSpec 1.16.0 `validate --all --strict --no-interactive` | rc0；93 passed／0 failed |
| Console receiver backlog Chromium | rc0；10 PASS／0 FAIL |
| Console receiver backlog WebKit | rc0；10 PASS／0 FAIL |
| renderer delivery status Chromium | 本机候选与 `9e0b98fee` 基线均在套件 :115 的既有 unknown snapshot 等待超时，rc2；本件未改 renderer 或该套件。Console 两个直接相关门为绿，不将此项写成 PASS |

浏览器使用本机既有 Playwright 1.45.3；未升级包或安装系统依赖。renderer 的候选／基线原日志并列保留；coder56 原复核亦记录其环境候选与基线同点红、其独立环境 31 checks 绿。

## 6. 范围

本件只处理 F-P2D-A-01 与 P2d-b 同类身份返回／修改保护；不实现 P2d-c、L04／P2f 或 `dw-ext_`，不改变旧 View cancel，不连接在线实例。跑门使用临时本地库与合成身份。跑前 df 原文见门 meta；当前 `/tmp` 与 `/data` 可用空间均高于 100GB。
