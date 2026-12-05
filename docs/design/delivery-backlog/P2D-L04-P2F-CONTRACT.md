# delivery-backlog P2d：lite L04／P2f 公共合同草案

状态：**仅合同草案，未实现、未联调、未授权外部启用**。本件不新增 `dw-ext_` 状态／撤回 handler，不改 token／OAuth，不开放新凭据或外部服务。P2f 实施前须另单评审授权、标识映射、错误码与 rc。

## 1. 共同边界

- JSON 为版本化、语言中立的加性公共投影；`schema` 必填且精确匹配。lite 只透传本文公共字段，不透传正文、原始 envelope、SQL／内部错误、连接 instance、私有连接代际或 withdraw nonce。
- 内部标识只接受严格 `dw-dlv_[0-9a-f]{32}`。caller request_id 不双义解析；外部 `dw-ext_...` 不得进入本批内部 handler。P2f 若以后要接受外部 ID，须另单定义经授权的映射，不能拼接或猜测内部 ID。
- `delivery_state` 与 `withdrawn` 来自 Hub 已提交持久账；`phase` 仅为 helper 有界观测投影，不能互相冒充。
- `queue_position` 是 Hub 当前等待派发候选中的一基位置；非候选、读取失败或未知必须为 `null`，不得写成 0，也不得与 `hub_queued` 或总积压序号混用。
- `terminal_reason` 只允许公共白名单；未知扩展值按未知处理，不回显原值。提示／告警只呈现，不终止、不撤回、不重发。

## 2. 状态查询

### 2.1 后续传输请求形状（草案）

```json
{
  "schema": "delivery-status-query/v1",
  "delivery_id": "dw-dlv_0123456789abcdef0123456789abcdef"
}
```

请求不带正文。P2f 必须在调用内部查询前完成外部调用者到原发送方的可信绑定；不得接受客户端自报 sender identity 作为授权依据。

### 2.2 公共响应

```json
{
  "schema": "delivery-status/v1",
  "delivery_id": "dw-dlv_0123456789abcdef0123456789abcdef",
  "delivery_state": "queued",
  "queue_position": 1,
  "terminal_reason": null,
  "withdrawn": false,
  "phase": "unknown",
  "receiver_backlog": {
    "hub_queued": 1,
    "receiver_local_pending": null,
    "receiver_busy": null,
    "receiver_long_turn": null,
    "oldest_pending_age_seconds": null,
    "as_of": null,
    "stale": true
  },
  "receiver_backlog_level": "unknown"
}
```

`delivery_state` 当前闭集：

```text
queued capability_pending leased sent delivered injected processed
admission_unknown legacy_admission_unknown legacy_received failed dead
cancelled archived withdrawing withdrawn unknown
```

`receiver_backlog_level` 为 `normal|notice|alert|unknown`；缺新字段的旧响应保持兼容，不补造 fresh／0。`receiver_backlog.stale=true` 或快照过期时，本地计数与忙态显示未知。notice／alert 沿用 1800／14400 秒及严格 `>`，阈值配置不属于外部请求。

防枚举失败使用既有不存在／拒绝同口径，不返回四字段来泄露目标状态。查询失败不覆盖本地 accepted／unknown／definitive_failure，不改原 rc，不缓存越权视图，不触发正文重发；原发送受理路径不增加该查询。

## 3. 撤回

### 3.1 后续传输请求形状（草案）

```json
{
  "schema": "delivery-withdraw/v1",
  "delivery_id": "dw-dlv_0123456789abcdef0123456789abcdef"
}
```

外部请求不含内部 nonce／连接代际；这些值只能由 Hub 在核权后生成和持久绑定。P2f 不得把该公共请求直接伪装成 helper ACK。

### 3.2 公共结果

```json
{
  "schema": "delivery-withdraw-result/v1",
  "delivery_id": "dw-dlv_0123456789abcdef0123456789abcdef",
  "ok": true,
  "result": "withdrawn",
  "delivery_state": "withdrawn",
  "terminal_reason": "withdrawn_by_sender",
  "withdrawn": true
}
```

`result` 闭集与 CLI 映射：

| result | 公共含义 | send.py rc | `delivery_state`／动作 |
| --- | --- | --- | --- |
| `withdrawn` | 本次已由 Hub 持久确认撤回 | 0 | `withdrawn`；不自动重发 |
| `already_withdrawn` | 同一单已撤回，幂等成功 | 0 | `withdrawn`；不自动重发 |
| `withdrawing` | 撤回意图已持久，等待目标 helper 证明或恢复续办 | 2 | `withdrawing`；保留原 delivery_id，可再查询 |
| `not_withdrawable` | 当前状态不能确定地撤回 | 1 | 状态未知或按授权查询另取；不得假定未注入 |
| `upgrade_required` | 旧 helper 不能保证撤回 | 1 | 初次请求不改原状态；提示升级后用原 ID 重试 |
| `denied` | 越权／原身份不符／不存在，防枚举同口径 | 1 | `unknown`；不泄露持久状态 |
| `unknown` | 传输、存储或结果不明 | 2 | `unknown`；不得自动重发正文或换 ID |

成功结果的 `terminal_reason=withdrawn_by_sender`，`withdrawn=true`；withdrawing 的 reason 为 null、`withdrawn=false`。其余拒绝不能把私有持久状态或原始错误塞进公共结果。旧 helper 本地 `unsupported` 不属于此外部 result 闭集，P2f 须显式映射成兼容错误，不能新增线枚举。

## 4. 版本与兼容反例

后续消费者测试至少覆盖：

1. 旧响应缺 `delivery_state/queue_position/terminal_reason/withdrawn`：保留旧语义，不崩溃、不伪造 0。
2. 新未知 state／level／result：按 unknown／明确拒绝处理，不把未知枚举当 queued、withdrawn 或 fresh。
3. 内部严格 handler 遇额外私有字段、错误类型、正文、错误 ID、`dw-ext_`、双义 request_id：拒绝，不做宽松合并。
4. `withdrawn=true` 但 state 非 withdrawn、成功 result 与 `ok/withdrawn` 矛盾、queue_position=0：均视为无效响应。
5. 缺 capability 的旧 helper、断线、迟到响应、错误 nonce／目标／连接代际：不伪成功、不自动重发。

## 5. 授权与不实施项

- 每次状态／撤回都重新核原 sender provenance、不可变 SourceAgentID／TargetAgentID、目标有效性与当前通信授权；地址同名不能替代不可变身份，撤权后旧 cursor／连接不能继续读取。
- Console 在本批只读；lite 不获得 Console 写权限。token／OAuth、外部席位开通、真实 `dw-ext_` 路由与联调均归 P2f 另单。
- 本草案不授权自动终止长期离线投递，不授权历史终态迁移，不授权任何自动重发。
