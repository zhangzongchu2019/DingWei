# P2d-c F-P2DC-01 返工交件

- 分支：`k31t2075/delivery-backlog-p2d-20261204`
- 基线：`40f8e865a8641c116e1b7785f7e8fae76fd25d6a`（已含 r72 去重修复三件）
- 产品 SOURCE：`11ea317513e5ed98d31ec00e901ec8b01ccb1e93`
- 被修复核：`review/coder56solzzc/delivery-backlog-p2d-c-20261205` tip `c743a150a8dcc3c4bd94772f852fc3492d008073`
- 范围：只修 F-P2DC-01 及其当前授权保护；L04／P2f 继续仅草案，不开外部入口，不部署、不并 main。

## 1. 发布边界修复

在 `publishDeliveryUpdateForDelivery` 的 publisher 分发点统一计算 `includePublicState`：

1. 解析持久信封原 From；地址、持久 SourceAgentID／TargetAgentID 或当前身份注册不可用即 fail closed。
2. 原 From 与目标地址当前解析的 Agent 必须分别等于持久 SourceAgentID／TargetAgentID。
3. 当前 `AgentsCanCommunicate` 必须仍允许双方通信。
4. 只有三项全部成立才把 `delivery_state/queue_position/terminal_reason/withdrawn` 附到目标主事件与原发送方副本；否则保留原 delivery_update，不附四字段。合法目标 ACK 的持久结算不回滚。

逐出口核对：

| 出口 | 本轮处理 |
| --- | --- |
| 目标主 SSE | 经上述 publisher 守卫后才调用附字段构造函数 |
| 原发送方副本 SSE | 与主事件共用同一守卫；不能绕过后续 WS 身份门 |
| Console 实时呈现 | 只消费上述事件，没有另设附字段旁路；本轮无 Console 产品代码改动 |
| 通用 `publishDeliveryUpdate[WithMetadata]` | 默认 `includePublicState=false`，无持久双身份证明的旧调用不造权威投影 |
| 旧 View cancel | 继续走原 `deliveryUpdateEvent`，保持旧事件形状，不附四字段 |
| 显式查单／撤回 WS | 保留 A-01／B-01／B-02 既有身份与授权门，不以 SSE 守卫替代或放宽 |

调用面原文见 `evidence/outlet-inventory.log`。OpenSpec DBL-004 已补“实时发布不绕原身份与当前授权”场景，design 与 tasks 同步。

## 2. 负例与合法控制

`internal/m8/delivery_presentation_identity_regression_test.go` 固定以下业务断言：

- 原身份合法：目标主事件和源副本均能看到 withdrawn 公共投影。
- 旧源同地址新身份、旧目标同地址新身份、双 provenance 缺失：两个出口均只留旧事件，四字段逐项不存在。
- 当前通信授权撤销：两个出口均不泄字段；合法授权先作正控制。
- 旧 View cancel：事件保留但不得新造四字段。

本轮三项测试 `count=3` rc0。coder56 两份原探针逐字 overlay 后 `count=3` rc0：源侧走真实合法目标 ACK 并核持久 withdrawn，目标侧打 publisher 边界；原合法控制均绿。原文：

- `evidence/focused-count3.log`
- `evidence/coder56-probes-count3.log`
- `probes/independent_p2dc_projection_identity_test.go`

## 3. 撤修刀

三把新刀均为编译后业务红：

| 刀 | 具名红 |
| --- | --- |
| 目标主事件强制 `includePublicState=true` | `P2DC_REBUILT_TARGET_SSE_MUST_NOT_LEAK` |
| 源副本强制 `includePublicState=true` | `P2DC_REBUILT_SOURCE_SSE_MUST_NOT_LEAK` |
| 身份相符后绕过当前通信授权 | `P2DC_REVOKED_COMMUNICATION_GRANT_MUST_NOT_PUBLISH` |

作者原 10 刀与 coder56 原 2 刀也全部复跑，仍红在原业务断言；原独立两刀仅适配提取 helper 后的赋值形式，替换串与语义见 `evidence/author-knives/coder56-knife-equivalents.json`。合计 15/15 有效业务红，机器汇总 `evidence/knives-summary.json`，未把编译／依赖失败计为刀效。

## 4. 前片与兼容回归

- A-01／B-01／B-02 原探针：rc0，13 个顶层用例全过，0 skip；`evidence/original-a-b-b02.log`。
- 旧 b260 客户端与当前 HEAD 客户端各 8 种撤回结果，共 16 格：原生 rc 全部相同，`P2DC_OLD_NEW_FOUR_FIELD_CLI_PARITY_PASS cases=16`；`evidence/legacy-cli-16.log`。
- 旧 helper 四字段线协议：7/7 子格绿；公共状态映射、renderer golden、cancellable 旧语义同批绿；`evidence/wire-and-golden.log`。
- 合法目标 ACK 持久 withdrawn、旧 cancel 事件保留分别由 coder56 原探针和本轮固定测试覆盖，未用阻止合法结算制造安全绿。

## 5. 增量门

- 官方 Go：`go1.22.2 linux/amd64`，binary SHA256 `0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4`。
- m8 PG strict：`rc0，1998 PASS／0 FAIL／29 SKIP（含子测试 action；逐项与条件见具名 skips.json）`；原始 JSON、stderr、rc、机器计数和具名 SKIP 见 `evidence/pg-strict-m8-final.*`。
- OpenSpec 1.16.0 `validate --all --strict`：93 passed／0 failed；`evidence/openspec-strict.log`。
- 其余双引擎全量 98/98、build、store/datad/workpulse PG strict 与 SHA 完整性按派单记为已核；本轮不改其对应面，不重复宣称新读数。

首次整包误用空 HOME 且未给锁定 Python，出现 PG 下载／websockets 环境失败并人工中止，原文保留为 `evidence/pg-strict-m8-environment-invalid.*`，不计业务红，也不覆盖最终门。

## 6. 边界

未改 L04／P2f 合同草案，未新增 `dw-ext_` handler、token／OAuth、迁移或外部服务。复核方只需在本 SOURCE 上增量核 F-P2DC-01 与受影响面；最终 PASS／FAIL 由 coder56 判定。
