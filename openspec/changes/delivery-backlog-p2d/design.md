# delivery-backlog-p2d 设计

## 基线与裁定
实施计划 `bac773e04ce4091d732b145c1aad467f9b7e7472:docs/design/delivery-backlog/P2D-IMPLEMENTATION-PLAN.md` 已获组长核准。基线为 P2bc SOURCE `36ec8c3a6dd2fddcb7becc3a53b1b6491259f2db`。P2a 归档原文和 P2bc 变更不修改；本 delta 演进当前主规格 Purpose 与 DBL-003，归档时 Purpose 应覆盖状态／撤回而不再写“不实施撤回”。

## 权威边界
`delivery_state`、队列位置与 withdrawn 来自 Hub SQLite 持久账；`phase` 仍是 helper 的有界观测投影，两者不得互相冒充。队列位置只针对 Claim 当前可派发候选，复用目标、活跃发送排除、fresh-first、`created_at,id` 次序，从 1 开始；非候选或读取未知为 null。该只读查询使用独立 WAL reader，不能占用唯一业务连接。

显式 `--status REQUEST_ID` 与自动恢复轮询只取本地受理结果，均不得发起 Hub 状态 RPC；即使 journal 已含内部 delivery_id，也不得借该入口补查。实时查询只由显式 `--backlog DELIVERY_ID`／`delivery_status_v1` 在既有已认证连接上执行，且有界、只读。远端只能附挂经闭集校验的四个状态字段和既有 backlog，不得触发重发。原 `status` 直接 API 的权威补查保留作内部能力，但不是 `send.py --status` 或恢复 IPC 的出口。该合同修正来自 r72 去重回归（定因 `ad42ac66`）裁定，明确以正确性和零新增等待优先于 request_id 实时性。

公共终态原因只映射白名单；原始 last_error、正文、连接 instance 和私有代际不出 Hub。`withdrawn` 只能由 Hub 已提交 withdrawn 推导。

## 阈值
沿用 `DW_DELIVERY_BACKLOG_NOTICE_SECONDS=1800` 与 `DW_DELIVERY_BACKLOG_ALERT_SECONDS=14400` 及严格大于比较。配置非法或倒挂回退默认。提示与告警不终止、不撤回、不重发。

## 撤回（P2d-b）
 queued 等尚未交 helper 的行由事务 CAS 撤回；sent／delivered 先持久 withdrawing，再经 `delivery-withdraw/v1`、nonce、目标身份和当前连接代际请求 helper。helper 必须在同一 SQLite 锁／事务内证明无 dispatch intent、未 admitted／injected／processed，先持久取消后 ACK；Hub 仅在校验 ACK 后落 withdrawn。断线或崩溃后续办，旧连接和迟到 ACK 无效。旧 helper 返回 upgrade_required；admission unknown 返回结果不明，不谎称已注入或已撤回。

应用 SQLite 迁移已登记为 `0086_delivery_withdraw.sql`：只新增五个 nullable 撤回字段与 `withdrawing` 部分索引，旧行默认无撤回意图，不改旧列、终态或显式列扫描。不得借 last_error 存态。旧 View `cancelled` 入口与语义原样保留，P2d-c 交差异表。

实际线协议使用下划线类型名：发送方为 `delivery_withdraw_request_v1`／`delivery_withdraw_result_v1`，目标 helper 为 `delivery_withdraw_v1`／`delivery_withdraw_ack_v1`。初次请求的 32 位十六进制 nonce 同时作发送方关联值和持久撤回 nonce；已有 withdrawing 的重复请求不得替换原 nonce。结果只含 DBL-005 的公共闭集，不包含正文、内部错误或目标连接代际。

queued／capability_pending 由 Hub 本地 CAS 直接落 withdrawn。sent／delivered 的目标离线时无法判定 helper 版本，初次请求也必须先持久 withdrawing、原 nonce、目标与非零连接代际并返回 withdrawing；目标以新能力重连后先推进连接代际 fence，再按原 nonce 续办，ACK 后向原发送方回报结果。在线且已确认是旧 helper 的初次请求返回 upgrade_required，不虚构撤回能力；已有持久意图遇到旧 helper 同样提示升级且保留意图，不重入发送 worker。helper 明确拒绝时 Hub 落 admission_unknown 而不重新排队；普通生命周期 ACK 不得覆盖 withdrawing／withdrawn。

状态与撤回都在读取权威字段或 CAS 前核持久 SourceAgentID／TargetAgentID 与当前不可变身份。任一ID不符或部分缺失时与不存在同口径拒绝；历史双缺失行只允许旧 phase／inbox_lag 观测，不返回四个新字段，也不得撤回。

CLI 复用既有认证 IPC／WS 连接，`send.py --withdraw` 不写 caller 发送 journal、不产生新 request_id 或正文。撤回与 already_withdrawn 为 rc0，withdrawing／unknown 为 rc2，其余明确拒绝为 rc1。

## lite L04／P2f（P2d-c，仅草案）
版本化状态与撤回 JSON 仅含公共字段；撤回 result 闭集为 withdrawn／already_withdrawn／withdrawing／not_withdrawable／upgrade_required／denied／unknown。P2f 另单实现外部接口和授权，不在本批接受 dw-ext_。

## P2d-c 呈现投影
`delivery_update` 加性携带与 send.py 相同的公共 `delivery_state/queue_position/terminal_reason/withdrawn`。实时发布路径不另查队列位置，故该字段未知时为 null，绝不以 0 冒充；明确状态查询仍可返回真实一基位置。Console 的 integrated View 只读显示 withdrawing、withdrawn、not_withdrawable 与未知状态，旧缺字段事件和旧 cancelled 继续按原合同显示，不增加撤回写按钮。

实时目标主事件、原发送方副本及其 SSE／Console 投影共用同一不可变身份与当前授权发布边界：仅当原 From 与目标地址当前解析出的 Agent 分别等于持久 SourceAgentID／TargetAgentID，且当前 AgentsCanCommunicate 仍允许双方通信时才附四个公共字段。任一身份重建、缺失、解析失败或授权撤销时保留旧 delivery_update，但不得携带四字段；旧 View cancel 没有持久双身份证明，同样只保留旧事件形状。显式查单与撤回 WS 继续沿用各自既有身份守卫，不以实时副本绕过。

Hub 撤回线协议继续保持旧四字段，避免旧 helper 的严格闭集把新 Hub 加性字段误判为 unknown。新 helper 严格接受旧四字段或后续六字段之一，拒绝额外私有字段、未知状态及 ok／withdrawn／state 矛盾；给 CLI 的公共投影按结果本身能确定的公共状态补齐 `delivery_state/terminal_reason`，denied 等不能确定持久状态的结果保持 unknown。所有结果文案均明确不自动重发。L04／P2f 的版本化外部六字段形状仅属草案，不回写当前 Hub 线协议。
