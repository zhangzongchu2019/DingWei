# P2d-a／P2d-b 三项返工交件

- 实施／交件：k31t2075；request_id：`k31t2075-p2d-ab-f01-f02-20261205-01`
- 分支：`k31t2075/delivery-backlog-p2d-20261204`
- 新 SOURCE：`b260fe257470d513870ab83734af9652bc3b7f4c`
- 前一轮证据：`2adbbf5db422b5d4222264891fb94b3d5f935397`；身份修复 SOURCE：`06c121f108c7acb035701604bac4633f37243ca0`
- 被审发现：coder56 合并复核 `5ea2b8c4` 的 F-P2D-A-01、F-P2D-B-01、F-P2D-B-02。
- 本件只追加返工；未合 main、未部署、未新增迁移，结论待 coder56 独立增量复核。

## 1. F-P2D-A-01：新状态字段先核不可变身份

`deliveryStatusForSender` 在返回 `delivery_state`、`queue_position`、`terminal_reason`、`withdrawn` 前，核持久 `SourceAgentID`／`TargetAgentID` 与当前同名地址的不可变身份。旧发送方、旧目标或部分 provenance 缺失均与未知 ID 同口径 `{ok:false,status:denied}`；历史双缺失行只保留旧 `phase`／`inbox_lag` 观测，不获得四个新字段。

coder56 的旧发送方／旧目标探针已固定为 `TestReviewP2dRebuiltIdentityCannotReadNewState`。修前 `ad42ac66` 分别泄露队列名次 2／3，修后合法控制保留四字段、重建身份不泄露。修前原始读数见前一轮 `docs/reviews/delivery-backlog-p2d-a-f01-20261205/`，本轮在最终 SOURCE 再跑定向与撤修刀。

## 2. F-P2D-B-01：撤回修改权核原身份

初次撤回在 CAS 前同时核原发送方与原目标，不再复用地址级 `ok` 或回退缺失 TargetAgentID。向 helper 发送、重连续办、ACK 结算及结果通知也分别核持久目标／原发送方；同地址重建主体不得撤回、推进连接 fence、结算或接收结果。

固定测试 `TestReviewP2dWithdrawRequiresImmutableOriginalIdentities` 覆盖合法控制、previous-source、previous-target、missing-provenance。把该测试放到身份修复前 `9e0b98feebdd377cb228dc744af1cfb2c1115375`：

- rc1；合法控制通过；previous-source／previous-target／missing-provenance 均被错误改成 `withdrawn`，红在 `P2D_WITHDRAW_ORIGINAL_IDENTITIES_MUST_MATCH`。
- 当前 SOURCE 同一固定测试及真实认证 WS 控制通过；原状态不符时统一 denied，不泄露 queued／queue_position。

修前原始 JSON、探针与机器汇总见 `evidence/prefix-identity*`、`probes/p2d_withdraw_identity_regression_test.go`。

## 3. F-P2D-B-02：离线首次撤回持久并续办

删除 sent／delivered 在目标离线时直接返回 `unknown` 的提前返回。目标离线且能力未知时，初次请求先持久 `withdrawing`、原 nonce、目标与非零连接代际并返回 `withdrawing`；只有在线且已知旧 helper 才返回 `upgrade_required`。目标以新能力重连后推进连接代际，按原 nonce 续办，ACK 后向原发送方回报最终结果。已有意图遇旧 helper 保留意图且不结算。

`TestReviewP2dOfflineWithdrawalIntentMustPersist` 对 sent／delivered 各走完“离线请求→持久字段→重连续办→ACK→结果回报”；另一测试覆盖离线意图遇旧 helper 仍提示升级。

- 修前 `2adbbf5db`＋本轮同一离线探针：rc1，sent／delivered 均红在 `P2D_OFFLINE_WITHDRAWAL_INTENT_MUST_PERSIST`，没有可续办意图。
- 修后 SOURCE：上述两例及全部撤回／原身份定向用例 rc0。

本报告及新 OpenSpec delta 取代旧设计第 23 行“离线首次只返回 unknown”的缩小口径；历史交付报告原文不改写。

## 4. 修前／修后与撤修刀

修后定向共 13 个顶层用例、24 个含子测试用例，0 FAIL／0 SKIP；汇总见 `evidence/targeted-summary.json`。

五把刀均在 SOURCE `b260fe257` 的独立 detached worktree 执行，均为 rc1 且红在具名业务断言，不以编译错或仅凭 rc 判刀：

| 刀 | 具名业务断言 |
| --- | --- |
| 状态字段恢复到不可变身份核验前 | `P2D_REBUILT_IDENTITY_MUST_MATCH_UNKNOWN` |
| ACK 恢复原目标缺失时的地址回退 | `P2D_REBUILT_TARGET_ACK_SETTLED` |
| 撤回结果通知移除原发送方／目标门 | `P2D_REBUILT_SOURCE_WITHDRAW_RESULT_LEAK` |
| 续办与发送两层同时移除原目标门 | `P2D_REBUILT_TARGET_RESUME_SENT` |
| 恢复离线首次撤回丢弃意图的旧行为 | `P2D_OFFLINE_WITHDRAWAL_INTENT_MUST_PERSIST` |

逐刀 diff／原始 log 与机器结果见 `evidence/mutations/`。第四刀须同时撤两层；单撤 resume 外层会被发送层兜底，不冒充单刀有效。

## 5. 门读数

| 门 | 结果 |
| --- | --- |
| store 撤回 `-race -count=3` | rc0；7 个顶层／31 个含子测试用例（每个顶层运行 3 次），0 FAIL／0 SKIP／0 DATA RACE |
| m8 撤回与 P2d 回归 `-race -count=3` | rc0；13 个顶层／24 个含子测试用例（每个顶层运行 3 次），0 FAIL／0 SKIP／0 DATA RACE |
| store 整包 PG strict，短真实 TMPDIR、清洁 env、`-p=1` | rc0；顶层 485 PASS／0 FAIL／5 SKIP；含子测试 790 PASS／0 FAIL／5 SKIP |
| m8 整包 PG strict，短真实 TMPDIR、清洁 env、`-p=1` | rc0；顶层 1130 PASS／0 FAIL／27 SKIP；含子测试 1934 PASS／0 FAIL／47 SKIP |
| OpenSpec 1.16.0 `validate --all --strict --no-interactive` | rc0；93 passed／0 failed |
| `scripts/run-build-tests.sh` | rc0；`BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`；claude／codex 各 1518／1518（1506＋12），110 文件 |

PG 全部具名 SKIP 与计数见 `evidence/pg-strict-summary.json`；race 汇总见 `evidence/race-summary.json`。原始 JSON 以 gzip 保存，rc／meta／stderr 原样保留。

首轮 build 在祖先 `4147a9653` 与四个 Go 门并发时 rc1：claude profile 的 `test_actual_hung_candidate_deadline_is_independent` 未等到合成 marker；codex profile 的两个 helper control 用例未收到预期结果。原文保留为 `run-build-tests-initial.*`；本轮产品增量未改这些 Python 路径。为加强离线连接代际断言，第二次启动被主动中断（rc130），不作为业务红或最终门；最终 SOURCE 在无并发 Go 门时单跑的结果见上表。

## 6. 边界与复现

复跑命令见 `COMMANDS.md`。跑门使用临时本地 PG、合成身份与本机 helper venv，不连接在线实例。未改 P2d-c、L04／P2f、`dw-ext_` 或旧 View cancel。各门 meta 记录跑前 df；交件时 `/tmp` 与 `/data` 可用空间均高于 100GB。
