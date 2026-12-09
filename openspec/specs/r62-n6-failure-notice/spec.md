# r62-n6-failure-notice Specification

## Purpose
本变更把确定作废投递从仅有状态记录改为给可验证发送方的固定系统通知，并使同一通知可安全持久、补收和投影到View历史，目的是避免未知状态冒报失败与同名身份串投。涉及通知队列、身份绑定及历史提示，不影响原消息正文或自动重投。

## Requirements

### Requirement: N6-001 确定作废终态产生固定失败通知
Hub MUST 仅在可信目标/授权/代际或明确原生预提交拒绝证明不可达、且原投递事务落确定终态后建立固定通知。MUST 不带原正文、凭据或任意helper错误文本。时间/次数/队列压力不再是新终止或新失败通知的依据；历史原件不复活，已提交notice保持逻辑唯一。

#### Scenario: Helper 明确拒绝且 Hub 原投递尚未被注入
- **WHEN** 当前ACKv2对DeliveredAt存在、InjectedAt为空的原件报告经过预提交检查的session_unavailable且代际相符
- **THEN** 原确认拒绝与notice原子提交，再确认ACK，不把明确绑定不可用改为自动模型重放

#### Scenario: queue_full 已由 N-1b 建立失败通知
- **WHEN** 历史版本已提交原queue_full终态及notice
- **THEN** 原事实不改写，不复制notice；新queue_full走持久背压且不新建终态通知

#### Scenario: C5 升级前归档信不产生 N-6 通知
- **WHEN** dead原因是archived_pre_upgrade
- **THEN** 不进入失败通知allowlist或outbox

### Requirement: N6-002 不确定和非作废阶段不冒报失败
Hub MUST NOT 把 `admission_unknown`、已 delivered/injected 但尚无确定终态、busy/queued 或传输 ACK 不确定状态当成已作废；此类状态 MUST 保持既有 lifecycle/manual 语义，不能自动创建 N-6 notice。

#### Scenario: admission 结果不明
- **WHEN** delivery 仍为 `admission_unknown` 或已可能提交而没有终态拒绝证据
- **THEN** Hub 不创建“已作废/未送达”通知，也不自动重新投递该原文

#### Scenario: helper 返回确定预提交拒绝
- **WHEN** helper 经过 N-1c 预提交检查后报告不可恢复的 `session_unavailable`，且 Hub 验证当前 ACK 代际及无注入证据
- **THEN** Hub 先提交 terminal dead 与 notice outbox，再确认 ACK；若条件任一不满足则不通知并沿现有 stale/unknown 保护处理

### Requirement: N6-003 通知离线可补收且逻辑唯一
Hub MUST 使用由原 delivery ID 确定的 notice ID 去重，并在发信方离线时保留通知直至可安全补收。View event history 投影 MUST 使用同一稳定 event ID 重试；重复投递不得变成多条逻辑通知。

#### Scenario: 发信方离线后重新上线
- **WHEN** terminal notice 已提交而发信方不在线，随后该已验证的 Agent session 或 View owner/session 恢复
- **THEN** durable 队列或 owner-scoped history 返回相同 notice ID 的一条通知
- **AND** 重复 ACK、Hub 重启、History Append 重试或 SSE/history 重叠不会创建第二条逻辑通知

#### Scenario: 通知持久化/投影暂时失败
- **WHEN** notice commit 成功但异步 History 投影暂时失败
- **THEN** Hub 保留可重试 outbox 行并用相同 notice ID 重试，不回滚原 delivery dead 状态、不静默丢失提示

#### Scenario: extseat 投递尚未跨库投影时作废
- **WHEN** 外部 Agent 的 extseat outbox 在 Hub projection 前于 PostgreSQL 终结，且 source seat 身份仍有效
- **THEN** 同一 PG 事务记录 dead 状态与 source seat 的 system notice
- **AND** 通知由原 delivery ID 派生，不依赖 Hub SQLite

#### Scenario: 内部发件人的 extseat inbox 投递作废
- **WHEN** 内部 Agent 发往外部 Agent 的 extseat inbox 在 PG 终结
- **THEN** 同一 PG 事务写 dead 状态与发往 Hub 的 bridge outbox，而不写不存在的 PG source-seat inbox
- **AND** 仅在 Hub 以同一 notice ID 幂等持久接收并回 receipt 后，PG 才将 bridge 标完成

#### Scenario: 已投影的外部消息在 Hub 终结
- **WHEN** extseat outbox 已投影到 Hub，随后原 delivery 在 SQLite 终结
- **THEN** Hub 同事务写 dead 状态与发往 PG 的 bridge outbox
- **AND** 仅在 PG 对原 source seat 以同一 notice ID 持久去重接收并回 receipt 后，Hub 才将 bridge 标完成

### Requirement: N6-004 View 提示可单独关闭并遵从时间线
View MUST 将失败提示作为与原 delivery lifecycle 分离的 presentation layer；提示可以单独关闭但关闭不得删除 durable notice 或改变原投递状态。提示 event MUST 用稳定 notice ID 去重并按 terminal event 后的历史顺序回放，不得伪装成带 provenance 的原始 user input。

提示呈现 MUST 为非阻塞气泡：role=status、无 aria-modal、不抢焦点、不遮挡输入、aria-live=polite。同一交互轮次（键＝data.source_id，缺失按 notice ID 自成一组）多条失败 MUST 合并到一个气泡逐条列出；新失败到达 MUST 重置自动消失计时（15 秒），总展示时长 MUST 不超过 60 秒。并发气泡 MUST 不超过 3 条，超出移除最旧。自动消失／被挤出／手动关闭 MUST 按 notice ID 记「已展示」持久化，回放/刷新不重复弹出。每条 hub_failure_notice MUST 仍进错误看板；看板记录不得被气泡化删除。

#### Scenario: 终态与提示进入同一会话时间线
- **WHEN** View 接收原 delivery 的 dead 状态及相应 N-6 notice event
- **THEN** 原卡仅更新既有状态，另显示一层非阻塞合并气泡提示
- **AND** dismiss 只隐藏提示层；时间线 notice 与看板卡仍可查，刷新/重连不重复弹出已关闭的 notice ID

#### Scenario: N-3 history 回放无来源证明
- **WHEN** N-6 synthetic failure notice 被写入 N-3 owner-scoped history 并刷新回放
- **THEN** history 以稳定 event ID 去重，提示关联原 delivery ID
- **AND** notice 不生成或继承 agent provenance 图标，也不被并入原输入卡/turn

#### Scenario: 非阻塞不抢焦点
- **WHEN** hub_failure_notice 气泡弹出时用户正聚焦输入框
- **THEN** 气泡 role=status、无 aria-modal，焦点仍在输入框；NT_TOAST_NON_MODAL 具名断言绿
- **AND** 恢复 alertdialog/抢焦点写法 ⇒ NT_TOAST_NON_MODAL 红

#### Scenario: 同轮合并与计时
- **WHEN** 同一 source_id 的两条失败先后到达
- **THEN** 只有一个气泡、逐条列出两条文案；第二条到达重置 15 秒计时；NT_TOAST_MERGE_SAME_SOURCE 具名断言绿
- **AND** 撤掉合并（按 notice ID 各自气泡）⇒ NT_TOAST_MERGE_SAME_SOURCE 红

#### Scenario: 15 秒自动消失与 60 秒总上限
- **WHEN** 气泡无新失败到达
- **THEN** 自最后一条起 15 秒后自动消失并记已展示；持续到达时总展示不超过自第一条起 60 秒；NT_TOAST_AUTO_DISMISS_15S／NT_TOAST_TOTAL_CAP_60S 具名断言绿
- **AND** 去掉自动消失计时 ⇒ NT_TOAST_AUTO_DISMISS_15S 红

#### Scenario: 并发上限与看板留痕
- **WHEN** 四个不同 source_id 的失败先后到达
- **THEN** 气泡至多 3 条、最旧被挤出并记已展示；错误看板保留全部 4 张卡；NT_TOAST_MAX3_EVICT／NT_TOAST_B_DOCK_RECORD 具名断言绿
- **AND** 去掉 renderError 的 appendDockCard 支 ⇒ NT_TOAST_B_DOCK_RECORD 红

### Requirement: N6-005 安全通知消费能力与兼容
Hub MUST 将 N-6 system notice 存在普通 `session_delivery` 之外的独立 durable queue，并仅经显式协商 `failure_notice_v1` 的专用 consumer 读取；ACK v1/v2 能力本身 MUST NOT 代表安全消费能力。普通 Claim/drain 和 legacy ACK 路径 MUST NOT 看见或改变该队列。无该能力的旧 helper MUST NOT 收到普通 CLI user-input 注入。外部 notice 使用独立读取面；服务端不能保证任意 MCP client 不调用自己的 LLM。

#### Scenario: 旧 helper 无安全 notice 能力
- **WHEN** sender 只有既有 ACK v1 能力，未协商 `failure_notice_v1`
- **THEN** Hub 不把 N-6 notice 注入普通 CLI 输入
- **AND** notice 留在 durable pending 与 View/status 面，待安全 consumer 可用后按原 ID 补收

#### Scenario: 新 helper 通过专用 consumer 补收
- **WHEN** helper 已协商 `failure_notice_v1` 且 sender 离线期间有待收 notice
- **THEN** 专用 handler 将其作为 system notice 处理，不调用普通 user-input/model adapter
- **AND** 重复 fetch 或确认丢失仍按同一 notice ID 去重

#### Scenario: AG 失效后仍可读取身份绑定的 system notice
- **WHEN** seat/principal 映射与 token 仍有效，但原 AG 已失效
- **THEN** 专用 system-notice fetch/receipt 只访问绑定该稳定 seat/principal 的 notice
- **AND** 读取 notice 不重建 AG，也不改变普通业务操作各自的授权判定：仅靠失效 AG 的操作仍拒绝，有效普通组可按既有规则授权新业务流；原显式 AG 绑定的已受理件不得借普通组授权改写目标或路由
- **AND** token、seat 或 principal 已撤销时不得把通知转给同名新 seat

#### Scenario: 有效普通组授权不因失效 AG 阻断新 Send

- **WHEN** 原临时 AG 已失效，但发送方与目标仍有有效普通组授权，且用户发起一条新的普通组 Send
- **THEN** 新 Send 按普通组规则正常受理，不依赖或重建失效 AG

#### Scenario: 已受理显式 AG 绑定不回退

- **WHEN** 一条旧 delivery 在受理时显式绑定的 AG 已失效，而发送双方另有普通组授权
- **THEN** 该旧 delivery 保留原绑定并按其原终态处理，不重授权、不改目标、不经普通组重路由

#### Scenario: 旧 Hub 与旧 helper 回退不触发 adapter

- **WHEN** 旧 Hub 与旧 helper 运行期间专用 notice 队列中有 pending N-6 notice
- **THEN** 旧通用 Claim/drain 不可见该通知，旧 helper adapter 调用数为 0，pending notice 保留

#### Scenario: 前滚后按同一 ID 恰补收

- **WHEN** 新 Hub 与支持的 helper 恢复并双向协商 `failure_notice_v1`
- **THEN** 专用 consumer 按原 notice ID 恰补收一次，重试或确认丢失不创建重复逻辑通知

#### Scenario: 外部 MCP 客户端决定如何处理通知
- **WHEN** 外部 MCP client 从独立 system-notice 面取得一条明确标记的 failure notice
- **THEN** 服务端不将其路由成新的业务消息或自动回复
- **AND** 设计明确不声称服务端能阻止任意客户端调用其 LLM

#### Scenario: legacy queue_full reason 不绕过 N-1b 协商
- **WHEN** ACK v1/legacy sender 仅提交原始 reason `queue_full`，未通过 N-1b 双向 ACK v2 能力协商
- **THEN** 不得按 N-1b 的“确定未提交”资格建立 queue_full notice
- **AND** 该终态只按其实际持久 terminal reason 的既有 legacy 规则处理，不因 raw `last_error` allowlist 扩展而升级

#### Scenario: 通知收件侧处理 notice
- **WHEN** helper、Agent 或 View 收到具有 Hub 私有 failure-notice provenance 的 notice
- **THEN** Hub 不从该 notice 派生回复或第二条 failure notice；安全 helper consumer 不启动模型
- **AND** 对任意外部 MCP client 的本地模型行为不作服务端保证

### Requirement: N6-006 回程持久化当前发送席身份
Hub MUST 将 reply_to_origin 当前工作项入口冻结的 sourceAgentID 传给 durable 投递；MUST NOT 使用原请求发送席身份或事后同名查询补齐。

#### Scenario: N6-S006 A 请求 B 后 B 回程
- **WHEN** 已认证 A 向 B 发 expect_reply，B 的普通 assistant 输出走自动回程
- **THEN** A 收到的 durable reply.source_agent_id 非空且等于 B 的入口身份，不等于 A

#### Scenario: N6-S007 冻结身份缺失
- **WHEN** 工作项没有冻结发送身份
- **THEN** 不从同名新身份恢复来源，沿既有缺身份安全处理
