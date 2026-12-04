# delivery-backlog-p2d 设计

## 基线与裁定
实施计划 `bac773e04ce4091d732b145c1aad467f9b7e7472:docs/design/delivery-backlog/P2D-IMPLEMENTATION-PLAN.md` 已获组长核准。基线为 P2bc SOURCE `36ec8c3a6dd2fddcb7becc3a53b1b6491259f2db`。P2a 归档原文和 P2bc 变更不修改；本 delta 演进当前主规格 Purpose 与 DBL-003，归档时 Purpose 应覆盖状态／撤回而不再写“不实施撤回”。

## 权威边界
`delivery_state`、队列位置与 withdrawn 来自 Hub SQLite 持久账；`phase` 仍是 helper 的有界观测投影，两者不得互相冒充。队列位置只针对 Claim 当前可派发候选，复用目标、活跃发送排除、fresh-first、`created_at,id` 次序，从 1 开始；非候选或读取未知为 null。该只读查询使用独立 WAL reader，不能占用唯一业务连接。

显式 `--status` 先取本地受理结果，只有 journal 已含内部 delivery_id 时才在既有已认证连接上做有界查询。远端只能附挂经闭集校验的四个状态字段和既有 backlog，不得改写本地 phase／outcome，不得触发重发。发送受理路径不增加该查询。

公共终态原因只映射白名单；原始 last_error、正文、连接 instance 和私有代际不出 Hub。`withdrawn` 只能由 Hub 已提交 withdrawn 推导。

## 阈值
沿用 `DW_DELIVERY_BACKLOG_NOTICE_SECONDS=1800` 与 `DW_DELIVERY_BACKLOG_ALERT_SECONDS=14400` 及严格大于比较。配置非法或倒挂回退默认。提示与告警不终止、不撤回、不重发。

## 撤回（P2d-b）
 queued 等尚未交 helper 的行由事务 CAS 撤回；sent／delivered 先持久 withdrawing，再经 `delivery-withdraw/v1`、nonce、目标身份和当前连接代际请求 helper。helper 必须在同一 SQLite 锁／事务内证明无 dispatch intent、未 admitted／injected／processed，先持久取消后 ACK；Hub 仅在校验 ACK 后落 withdrawn。断线或崩溃后续办，旧连接和迟到 ACK 无效。旧 helper 返回 upgrade_required；admission unknown 返回结果不明，不谎称已注入或已撤回。

应用 SQLite 如需新增前态／nonce 列，开写前单独报号；不得借 last_error 存态。旧 View `cancelled` 入口与语义原样保留，P2d-c 交差异表。

## lite L04／P2f（P2d-c，仅草案）
版本化状态与撤回 JSON 仅含公共字段；撤回 result 闭集为 withdrawn／already_withdrawn／withdrawing／not_withdrawable／upgrade_required／denied／unknown。P2f 另单实现外部接口和授权，不在本批接受 dw-ext_。
