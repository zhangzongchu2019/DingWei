# P2d 旧 View cancel 与新 sender withdraw 差异表

本文是 P2d-c 的兼容边界说明，不授权迁移旧入口。旧 View `cancel` 原样保留；新撤回唯一写入口是 `send.py --withdraw DELIVERY_ID`。Console 只读展示状态与结果，不新增撤回按钮或第二套写接口。

| 维度 | 旧 View `cancel` | 新 `send.py --withdraw` |
| --- | --- | --- |
| 标识与调用方 | View 以 `message_id + delivery_id` 操作当前页面可见输入 | 只接受严格内部 `dw-dlv_[0-9a-f]{32}`；由持久原发送方调用，不收 caller request_id 或 `dw-ext_` |
| 授权 | 既有 View 写授权与目标寻址 | 每次核不可变 SourceAgentID／TargetAgentID、原 sender provenance 与当前通信授权；身份不符与不存在同口径 |
| 协议 | 既有 `delivery_cancel`／`delivery_cancel_ack` | `delivery_withdraw_request_v1`、`delivery_withdraw_v1`、`delivery_withdraw_ack_v1`、`delivery_withdraw_result_v1`，含能力、nonce、目标和连接代际 fence |
| Hub 持久状态 | 旧合同终态为 `cancelled`，不新增持久撤回前态 | queued／capability_pending 可 CAS 为 `withdrawn`；sent／delivered 先持久 `withdrawing` 和撤回前态，helper 证明后才落 `withdrawn` |
| worker 竞争 | 旧 View 预注入取消链 | Claim 与 queued 撤回同事务竞争；`withdrawing`／`withdrawn` 均从发送、重投和恢复候选排除 |
| helper 原子保证 | `state=received` 的旧取消合同，不能单独证明没有 model dispatch intent | 同一 SQLite 锁／事务内证明无 dispatch intent、未 admitted／injected／processed，先持久取消再 ACK；processing-pre-dispatch 也只能有一个胜者 |
| 在线旧 helper | 保持旧 View 行为 | 初次需要 helper 参与的撤回返回 `upgrade_required`，原状态不变，不虚构成功 |
| 离线 sent／delivered | 不提供本批持久续办保证 | 初次即持久 `withdrawing`（原 nonce、目标、非零连接代际），返回 `withdrawing`；新 helper 重连后按原 nonce 续办并回报 |
| 断线／重启／ACK 丢失 | 旧合同不变 | 不丢持久意图、不换 nonce、不让正文重入发送 worker；旧连接、旧 nonce、错误目标和迟到 ACK 无效 |
| admission unknown／已注入／处理中 | 旧入口按其原拒绝口径 | 不伪称撤回；返回 `not_withdrawable` 或 `unknown`，已注入、已处理或 admission unknown 均不变成成功 |
| 重复操作 | 旧 `cancelled` 合同不变 | 已 `withdrawn` 返回 `already_withdrawn`，幂等成功；已有持久意图继续返回 `withdrawing` |
| 公共结果与终态原因 | `cancelled` 与 `cancel_not_cancelable` 等旧文案 | `withdrawn/already_withdrawn/withdrawing/not_withdrawable/upgrade_required/denied/unknown`；`terminal_reason` 仅公共白名单 |
| CLI 退出码 | 不定义新 send.py 撤回 rc | `withdrawn/already_withdrawn` rc0；明确拒绝 rc1；`withdrawing/unknown` rc2 |
| 呈现 | View 继续显示“已取消”等旧状态 | send.py 与 Console 显示同一 `delivery_state/queue_position/terminal_reason/withdrawn`；未知不显示 0，withdrawing 不冒充 withdrawn |
| 正文与 ID | 旧重试仍是独立显式入口 | 不写 caller 发送 journal，不产生新 request_id、正文或 delivery_id；任何结果都不自动重发、换 ID 或终止长期离线投递 |

## 不迁移清单

- 不把旧 `cancelled` 改写成新 `withdrawn`，不回填历史行，不复活 processed／dead／cancelled／archived。
- 不把旧 `received` 当成新协议“尚未 dispatch”的充分证据，不让旧 View 绕过 dispatch intent／admission 检查。
- 不在本批把 Console 旧删除按钮改成新撤回，也不实现 lite／外部 `dw-ext_` 撤回。
- 是否在后续版本迁移旧入口，须另据本表另行评审；本件不作该决定。
