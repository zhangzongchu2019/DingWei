# Design

## 基线与代码坐标

实现基线为 R62 集成第二段 `444643076f5933c4657535f8b5f0e2511c16b4e4`（含 DCR 迁移 0115）。N-1b 已接受设计/产品锚 `ed7259fa` 用于核对可复用实现。Hub SQLite 迁移从 0077 之后顺延；History DB 为独立迁移流。

- `internal/m8/delivery_ack_v2.go:20-110` 校验 ACK v2 身份、当前连接、phase 与 reason；`failed/session_unavailable/retryable=false` 经 `ApplySessionDeliveryACK` 落库后向 helper 确认，随后发布 dead 状态。
- `internal/store/session_delivery_ack.go:139-158` 将已写 `DeliveredAt`、未 injected 的 v2 failed ACK 置 `dead/session_unavailable`；该事务目前没有调用失败通知写入。
- `internal/model/failure_notice.go:9-21` 提供按原 delivery ID 生成稳定 notice ID；main allowlist 尚未包含 `session_unavailable`。
- `internal/store/failure_notice.go:19-140` 生成无正文的 `failure_notice` session delivery；校验来源/通知 reason，要求发送方 `session_endpoint.delivery_ack_v1=1`，按确定 notice ID `INSERT OR IGNORE`。同文件 `:159-190` 周期 sweep 为特定过期终态补建通知。
- `internal/store/sqlite.go:2198-2345,2376-2460` 覆盖 delivery expiry、capability pending expiry/unsupported、显式 dead reason 和 retry exhaustion；有的路径同事务调用 `enqueueDeliveryFailureNoticeTx`，有的由调用方再派发通知。
- `internal/m8/hub.go:4820-4865,4930-5055,5117-5140` 覆盖 ACK failed、retry exhaustion、drain 前检查拒绝和通知派发。并非每个 `dead` reason 都进入 allowlist 或通知路径。
- `internal/m8/terminal.go:290-355,587-705` 提供 owner-scoped persisted session history 的读写接口；`terminal.go:772-845` 已有 `hub_failure_notice` View error-dock event 形状。该 event 是实时发布，不构成离线持久 outbox。事件不带顶层 `delivery_id`/`turn_id`，关联值仅在 `data.source_id`，避免 renderer 把提示误并为原消息/回合。
- extseat 独立 PostgreSQL 路径：`internal/extseat/outbox.go:20-80` 是外部 Agent 发往内部 Agent 的 outbox，在 Hub 投影前可终止；`internal/extseat/inbox.go:98-160,210-240,320-355,430-451` 是内部 Agent 发往外部 Agent 的 inbox，可在 PG 侧终止。二者发信方存储位置不同，不能都写成 source seat inbox。
- N-1b 原文 `openspec/changes/r61-n1b-queue-full/design.md`（其分支 b81737d0）规定：新旧 helper 双向能力确认、仅协商 ACK v2 `failed/queue_full/retryable=false` 产生“未提交” notice；旧 Hub/旧 helper 不获得该语义。N-6 不放宽 queue_full 资格，也不改变其通知去重键。

### N-1b legacy reason 防绕过

queue_full 的“已确定未提交”通知资格必须同时来自 N-1b 双向能力协商、当前 ACK v2 连接/代际及原件接收边界检查；ACK v1 或旧端仅提供相同字符串 `queue_full` 不满足资格。N-6 不得把 `queue_full` 裸加进 legacy ACK reason allowlist，也不得把任意 helper `last_error` 当作终态通知分类。legacy 行耗尽后以实际持久 `dead_reason`（如 `retry_exhausted`、`delivery_expired`）走该 reason 原有通知路径；不能根据最后一次 wire reason 伪造 queue_full 的“未提交”语义。

## 终态路径分类

通知资格以 **Hub 已提交的终态记录** 为准，而不是某个临时错误文本或单次连接事件。规则表是本提案范围内的穷尽分类；新增 dead/failed reason 必须先进入这张表，默认不通知。

| 终态/原因 | 来源与当前行为 | N-6 通知决定 | 依据/文案边界 |
| --- | --- | --- | --- |
| `dead/session_unavailable` | ACK v2 helper 对预提交会话/身份暂不可用作不可重试 failed；实现基线已终结但未写 N-6 隔离队列 | **新增通知**。仅接受当前代际、已 `DeliveredAt`、无 `InjectedAt`、精确 `failed/session_unavailable/retryable=false` ACK | 这是明确拒绝且 Hub 已决定不重投；文案只说“已作废/未完成”，不复述 helper 细节或原文。N-1c 负责把可恢复暂错留在 FIFO，不把它们改成该终态。
| `dead/queue_full` | N-1b 新 helper＋新 Hub 的双向协商 ACK v2，确认目标 inbox 在持久接收前已满；不协商时沿旧 busy 路径 | **已有通知，保持一条**；N-6 不再追加 | 必须保持 N-1b 的 not-submitted 文案、能力检查、DeliveredAt/InjectedAt 防线与 deterministic ID；legacy/v1 处理不能走该通知支路。
| ACK v1 raw `queue_full` / legacy raw `last_error` | 仅为旧 wire reason 或错误文本，不证明已通过 N-1b 的能力/接收边界；持久 dead reason 可能实际是 `retry_exhausted` 等 | **不取得 N-1b queue_full 资格**；仅按真实持久终态 reason 的既有通知路径处理 | 不把 `queue_full` 裸加到 ACK v1 allowlist；不以 `last_error` 覆盖真实 `dead_reason`。
| `dead/retry_exhausted` | 可重试 helper failed 到上限；现有 `FailSessionDeliveryRetryable`/Hub 通知逻辑 | **已有通知，保持一条** | 只能从 durable terminal row 建 notice；最后一次 helper 自由文本不得进入用户通知。
| `dead/delivery_expired` | ACK v1/legacy queued/sent 记录超重试/TTL，或可过期旧协议记录；当前 ACK v2 delivered/injected/admission_unknown 有保护 | **已有通知**（对已有受支持来源）；N-6 不重复补发。新路径仍按当前 sweep 的受限回填窗 | 这是“不再继续投递”终态，但不能说“从未提交”；用通用“已作废/未能完成投递”固定文案。
| `dead/delivery_ack_unsupported`, `dead/delivery_capability_unconfirmed_expired` | capability pending 被确认不支持或到期；已有 durable notice/backfill | **已有通知**，复用原 notice ID | capability 协议失败不自动推断目标曾/未曾处理；文案只表达不能完成或无法确认。
| `dead/archived_pre_upgrade` | C5-ARCHIVE 运维批量标记升级前旧停滞信，不是 ACK 驱动的新失败 | **不通知** | 历史归档不代表本次投递失败；该 reason 必须在通知 allowlist 之外。依据 qwen `c5-archive` `0f7bea51` design §2。
| `dead/outbound_permission_denied`, `sub_agent_not_found`, `sub_agent_ended`, `sub_agent_generation_mismatch` | Hub 在重检权限/子 Agent 路由时作永久拒绝；N-1b durable notice allowlist 已覆盖 | **已有通知**，保持原受限路由与稳定 ID | 不回显任意 error、权限内部细节或被撤销凭据；仅安全 reason code 映射到固定短句。
| Hub `dead/r14_target_unavailable`, `malformed_envelope`, `legacy_spec_frozen`, `coordinate_review_unavailable_or_revoked`, `spec_review_expired_or_unsupported` | drain 前检查/控制任务拒绝；目前若 reason 不在 allowlist，可能只有 delivery_update 或内部结果，无统一 failure notice | **可路由且源身份可验证时新增通用 notice**；malformed/无稳定发送方身份时不向猜测地址通知，记运维可见终态 | 通知只描述“目标/请求已作废”，不得包含原文、凭据、审核内容；专用 API 已能给同步拒绝结果时仍按 notice ID 去重，避免重复提示。
| extseat outbox 在 Hub 投影前 dead：`message_expired`、`seat_revoked`、`group_unavailable`、`target_not_in_ag`、`target_unavailable` | 外部 Agent → 内部 Agent 的 PG outbox；尚未投影时原发送方仍是 PG 中的外部 seat | 对身份仍有效的 source seat 生成 PG system notice；seat 已撤销则仅留审计 | 同 PG 事务写 dead＋notice inbox，ID 从原 delivery 派生；不涉及 Hub SQLite。
| extseat inbox dead：`message_expired`、`group_unavailable`、`target_unavailable` | 内部 Agent → 外部 Agent 的 PG inbox；发信方没有 PG seat inbox | 通过 PG→Hub durable bridge 通知原内部 sender | 同 PG 事务写 dead＋`failure_notice_to_hub` outbox；Hub 按稳定 sender identity／notice ID 原子入 Hub durable notice/history，再回 durable receipt；PG 收到确认后标记 bridge complete。丢确认时重试同 ID，由 Hub 唯一键去重。
| extseat outbox 已 projected 后 Hub 原 delivery dead | 外部 Agent → 内部 Agent 已跨入 Hub SQLite，终态发生在 Hub | 通过 Hub→PG bridge 补收给原外部 sender | Hub dead＋SQLite `failure_notice_to_extseat` outbox 同事务；worker 用已验证 source seat ID 和同一 notice ID 请求 PG，PG 在本地事务插入 system notice 并建立幂等 receipt；Hub 只在收到 durable receipt 后标记 bridge complete。绝不声称跨库原子提交。
| `admission_unknown`、已 delivered/injected 但未 terminal、transport timeout/ACK unknown、临时 `busy`/`queued`、registry/storage unavailable | 结果仍不确定或仍可恢复；ACK v2 admission_unknown 不被 expiry sweep 终结 | **不通知为作废、不自动改 dead**；仅继续 status/timeline，unknown 按人工处置 | 避免把“可能已提交”误报为未送达，防止用户重发造成重复执行。N-1a/N-1c FIFO 与 marker 语义优先。
| `cancelled` 或 sender 自己撤回 | 明确的用户主动取消 | **不发失败通知** | 既有取消确认/原卡状态足够；避免同一动作再弹失败告警。

范围说明：分类表按实现基线 `44464307` 覆盖 Hub `session_delivery` dead 写入点，以及当前 extseat outbox/inbox 的 dead reason；Slice A 已复核 Hub 写点，PG 写点由 Slice C 实现核验。终态分类不把 helper 本地 `failed` 当作 Hub 终态。`failed/session_unavailable` 是 ACK wire phase；只有 Hub 事务已把对应原件转 `dead` 后才写隔离 notice outbox。没有可验证的 sender（例如 malformed envelope 无法解析、账户/seat 已撤销）时不猜收件人，改留运维状态。

extseat N-6 只覆盖已 durable accepted 的投递；`Send`/`EnqueueFromHelper` 在受理前同步拒绝（包括显式绑定不匹配）不生成异步失败通知。按冻结的 EXTSEAT-AMEND `eb194143`：临时配对是可选并可与普通组并存。新 Send 若以当前有效普通组授权，可在临时 AG 失效时仍正常受理；若该件在发送时显式绑定 AG，绑定失效后不得回退到普通组或同名目标。已受理件继续严格使用当时记录的绑定；没有受理就没有后续通知。N-6 notice 使用原始已验证 sender principal/seat 绑定，不重建 AG，也不扩大普通业务权限。

Hub 的 `session_delivery` 不以 `failed` 作常规持久状态：ACK 的 phase `failed` 是 wire 输入，Hub 映射为 `dead` 并把 reason 落 `last_error`。helper 本地 inbox 的 `failed` 生命周期不代表 Hub 已终结；只有 Hub 终态事务提交后才有 N-6 通知资格。`admission_unknown` 超时没有被“作废”；N-6 不新增 unknown deadline。

## 通知 envelope 与幂等

对可通知终态生成固定模板：

```text
【投递失败】原投递 {original_delivery_id} 已作废，发往「{safe_recipient_name}」的消息未能完成投递。请确认目标状态后再决定是否重发。
```

变量仅为 Hub 解析并安全规范化的原 delivery ID、目标显示名；受限 reason code 可单独作为机器字段，不拼入自由文本。queue_full 继续使用 N-1b 已定的“本条未提交”专用固定文案，不能被通用模板覆盖。原文、原始 `From/To` 地址、用户提及、helper `detail`、任意 `last_error`、凭据一律不复制。不存在稳定/安全目标名时显示固定占位“目标 Agent”，不回显原地址。

推荐稳定逻辑通知 ID 沿用 `FailureNoticeDeliveryID(original_delivery_id)`，唯一键为原 delivery ID；如果 notice 格式版本升级，ID 命名空间带版本但同一终态只能有一个活动版本，迁移映射需在实施稿确认。通知 payload 含 `source_message_id` 与 `failed_delivery_id` 两个原始关联字段及规范 reason enum；不带原文。

Hub session delivery 的 dead 转换与创建 Hub notice/bridge outbox 必须处于同一 SQLite 事务。ACK confirm 只在该事务提交后回 helper；重复 ACK/confirm 丢失时对同一 notice ID `INSERT OR IGNORE`，不产生新记录。内部 Agent N-6 通知必须进入独立于普通 `session_delivery` 的 durable system-notice 队列/表；不得把可消费通知行留在 `session_delivery`。专用 fetch/claim 与 ACK 仅对已双向协商 `failure_notice_v1` 的 consumer 开放。普通 `ClaimSessionDelivery`、通用 drain、legacy ACK/BindACK1 均不得读取、claim 或改变该队列，通知不会进入普通 user-input adapter。兼容 N-1b 的既有 notice 时复用原 notice ID，并在原子事务中建立/引用隔离队列项；旧普通 claim 路径看不到它，不创建第二条逻辑通知。sender reconnect 且具备能力后由专用 consumer 补收。extseat 跨库桥按上一节的两种方向各自执行“写本地 outbox→对端幂等插入→收到对端 durable receipt→本地标完成”，各端可在任一步重启；未知回执只重试同一 notice ID。transport 是至少一次尝试，不声称 socket exactly-once；**逻辑通知恰一条**由每端持久唯一键和消费方按 notice ID 去重。

为 Console/View 提示支持离线，推荐在同一 SQLite transaction 再写轻量 `delivery_failure_notice_view_outbox` 记录（notice ID 唯一、source recipient identity、source delivery ID、固定 reason enum、safe target label、created_at、view event state；不含正文）。投影到独立 session-history 数据库时使用相同 notice ID 作为 event ID；Append 失败保留 outbox 并重试，重复 Append 由历史 event ID 幂等。成功后 View 可通过既有 owner-scoped `/history` 重建提示。N-3 history DB 不与主 SQLite 跨库事务耦合，必须走 outbox，不可先标投影成功再 Append。

sender 解析必须来自已验证的 ingress/outbound route 记录或 N-1b 所用的持久 route sidecar，不得只信 envelope `From` 字符串。跨 SQLite/PG 的终态方向严格按“dead 发生在哪个库、发信方 inbox 属于哪个库”选择上述 bridge；不得在当前库猜写另一个系统的 inbox，也不得在另一库未确认 durable insert 前清理本地 outbox。每个桥接消息携带稳定原始 delivery ID、来源库/表与规范 reason；对端按 `(source_store, original_delivery_id, notice_kind)` 唯一约束返回 durable receipt。若 source 身份已撤销或无法验证，保持审计/运维状态，不投给同名新 seat 或 owner。

## 发信方类型与兼容

| 发信方 | durable 收件面 | View 提示 | 无 ACK v2 的行为 |
| --- | --- | --- | --- |
| 内部 Agent/普通 helper | 新 helper 显式协商 `failure_notice_v1` 安全系统通知能力后，才从隔离于 `session_delivery` 的专用系统通知队列 fetch/ACK；离线时 durable 暂存，恢复且具备能力后同 ID 补收 | 在线/离线仍由 owner/session history notice 显示 | ACK v1/v2 与安全消费能力是两件事。旧 helper 未声明 `failure_notice_v1` 时普通 claim/drain 看不到 N-6 notice，不向可能启动模型的普通 user-input adapter 投递；notice 留在隔离队列与 View/status outbox，升级后再同 ID 补收。不得把 ACK v1 收件能力当成不会触发模型的证明，也不得降级 ACK 校验。
| 人通过 Console/View 发出 | 原失败状态消息仍通过既有 `delivery_update` 更新原卡；另由 View outbox/history event 向发件 View 显示固定 notice | View 在线时实时提示；离线时重开会话由 `/history` 回放同一事件并提示 | 与 helper ACK capability 无关；View 页身份/owner scope 是收件授权。无稳定发件 View identity 时只保留 delivery 状态，不猜浏览器目标。
| 外部 MCP Agent | 在独立系统 notice 面按 seat/principal 稳定 ID fetch/ack；不混入业务 inbox/claim | 不伪造内部 View event | 外部 MCP 客户端自行决定是否调用其 LLM；服务端只能提供明确 `system_notice` 类型、独立读取面和无回复路由，不能保证任意客户端不启动模型。通知 ID 幂等，不扩大既有 token scopes。

`failure_notice_v1` 由 helper 在 `session_capabilities` 中声明，Hub 握手响应明确确认后才算协商成功；仅一侧声明、旧 Hub 未回确认或端点能力状态未知均按未协商处理。该能力表示 helper 有专用、不会进入 CLI/model adapter 的 notice consumer，不等价于 ACK v2；ACK version、notice-consumer capability 与 View 可见性分别判定。上线到旧 helper 时 N-6 notice 保持 View/status pending，helper 后续升级并完成能力握手后按原 ID 补收。该能力不能使 Hub 倒退接受不受信任的 ACK。

如果源 endpoint 已撤销、owner/seat 映射失效或稳定收件身份不可验证，则通知不得投给当前同名 session、新 owner 或任意 Feishu 联系人；保留 pending/manual/operational signal 并标明路由不可用。不得用“有消息没送达”的文案暴露他人原文。

### 外部 Agent system notice 读取面

新增/复用独立的 `system_notices` 持久队列及 fetch/receipt 路由，只返回该稳定 seat/principal 的 N-6 系统通知，不返回普通 inbox、历史业务正文或可发送目标。允许读取的身份条件为 bearer token 未撤销且未过期、audience 与固定 scope 合法、token/seat `auth_generation` 一致、seat 与 external principal 的稳定映射仍存在且未撤销。该读取面不调用 `authTx`/`RecheckGroup`，不要求 AG 仍有效，也不重建临时组；失效 AG 只阻断原显式/旧 AG-only 绑定且没有其它有效授权的业务操作；若发送方与目标当前仍有有效普通组授权，新发 `Send` 可按该组正常受理。已受理旧件始终按当时记录的显式目标/AG 绑定处理，不得借普通组重授权或改写目标路由。相应的普通 `Claim`、`Ack`、`Receipt` 仍按各自原绑定授权校验。复用当前完整固定 scope 中的 wait/ack 能力，不新增 scope，不提供任意目标或普通队列读取。按 EXTSEAT-AMEND `eb194143` 的显式绑定原则，notice 只按原 accepted delivery 绑定的 source seat/principal 寻址；不得在临时配对失效后回退到普通组或同名 seat。若 seat/token 本身撤销或 principal 映射不再有效，拒绝 system notice fetch，通知留在原端的审计/人工状态，不转交同名 seat。

## View 提示与 N-2/N-3 时间线

- 保留 N-2 的原 delivery 生命周期更新：原 `message_id`、原 delivery ID、`stage/status/reason` 继续更新原输入卡，不由 N-6 生成第二个生命周期事件、不回写为另一条用户输入。
- 提示是 durable notice 的一层可关闭 UI，不是第二份通知。使用 deterministic notice ID 做客户端幂等键，关闭按钮、Escape 和非模态关闭均只写该 notice ID 的 dismissed 状态；不删除时间线事件/Agent durable message。刷新或跨 tab 时按 dismissed ID 不重复弹。实现前确定存储按 user+agent+session 隔离，不存原文；登出/换 owner 时清理或切换命名空间。
- 在线时 Hub 可先发布原 delivery terminal `delivery_update`，再发布 `kind=error` 的 notice event。事件携带 `schema_version=delivery.v2`、唯一 `message_id=notice_id`，关联原投递只放 `data.source_id=original_delivery_id`，不带顶层 `delivery_id` 或 `turn_id`，遵循 `publishFailureDockEvent` 已核过的 renderer 分流约束。该 event 只消费 Hub 固定短句，不复制 Envelope body。
- 离线补收依靠持久 View outbox → N-3 History Append；实时 event 与 history replay 用 `generation/seq/event_id` 去重。事件应排在原 dead 阶段之后，历史回放保留该顺序。Append 失败时有显式 retry/gap/告警，不把缺事件解释成“没有失败”。
- N-3 provenance sidecar 只证明 canonical 入站 input 来源；Hub synthetic failure notice 不得创建/继承 provenance，不得显示 Agent 来源图标。它作为系统提示事件走独立 `message_id`，source delivery 仅作关联，不伪装为原文卡或 turn。
- View 提示推荐非阻塞 toast/dialog：含安全收件名、失败短句、原 delivery ID，可“关闭”；不抢焦点、不阻止输入、不自动触发 resend。关闭不等于原信重试/删除，是否另提供复制 ID 操作属于实施 UI 细节。

## 回归与变异判据

下表是 N-6 实现必须交付的测试矩阵；Go/store、Hub ACK、extseat PG、View/browser 按各自测试层落地。每一刀都须在原测试树复跑为业务断言失败，再还原后通过；不得以 panic、编译失败或 SKIP 作为“变异被杀”。

| 格 | 正向判据 | 必须杀死的变异 |
| --- | --- | --- |
| ACK v2 `session_unavailable` | 当前连接、DeliveredAt 非空、InjectedAt 空时 dead 与 notice 同一 SQLite 事务提交；ACK 确认晚于提交 | 删 notice 写入或把 ACK confirm 移到事务提交前，分别在 durable row / failpoint 业务断言红 |
| stale ACK／已提交／unknown | stale generation、InjectedAt 非空、admission_unknown、busy、ACK unknown 均不作废、不通知、不重投 | 移除任一 marker/generation 守卫，在对应“不通知且不重投”断言红 |
| 通知矩阵与 N-1b queue_full | 每个 reason 精确映射；queue_full 仅 N-1b 双向协商 ACK v2 路径产一条原 ID 通知；ACK v1/legacy raw reason 不套用新 queue_full 语义 | 删 queue_full 能力协商门、或让 N-6 再插第二行，legacy/唯一计数格红 |
| notice 安全与去重 | 固定模板含原 delivery ID、安全 target；无 body、凭据、raw error；重复 ACK/重启后唯一 ID 与唯一逻辑 notice | 将 body/raw error 拼入 payload，或把 deterministic ID 改随机，安全扫描/唯一性断言红 |
| notice 隔离、离线补收与旧 helper 回退 | pending N-6 notice 存在独立队列；旧 Hub/旧 helper 的通用 Claim/drain 不可见、adapter 调用 0；前滚并协商后同 ID 恰补收一次；外部 Agent 走独立 notice 面 | 把 notice 放回 `session_delivery` 使旧 Claim 可领、移除能力门后投普通 helper input，或混入外部普通 inbox，回退/安全格红 |
| View outbox 与 N-3 history | History Append 失败时 outbox 保留；重启、SSE 与 history 重叠仅一条；terminal event 顺序先于 notice | Append 后不记投影/重试用新 event ID，或绕过 outbox 直接“已投影”，重放/故障格红 |
| View 提示关闭 | 原卡状态与独立提示并存；dismiss 按 owner/session+notice ID 持久去重，刷新不再弹；时间线事件仍可查 | 删除 dismissed-ID 判断或把关闭实现为删除 notice，browser 断言红 |
| extseat 双向跨库 dead 路径 | outbox 未投影、inbox dead、outbox 已投影后 Hub dead 三个阶段分别走 PG 本地 notice、PG→Hub bridge、Hub→PG bridge；两端均以对端 durable receipt 后确认 | 将任一 dead 与本地 outbox 分事务、没有跨库 receipt 时标完成、或按同名 seat 路由，阶段/回放/identity 断言红 |
| 失效 AG 后系统通知与业务授权隔离 | token/principal 仍有效时可读取与 ACK 自己的 system notice；新 Send 若有有效普通组授权可用；仅依赖已失效 AG 的旧绑定业务操作仍拒绝；seat/token revoked 时不可读取 | 给 notice fetch 重新调用 AG 校验、拒绝有效普通组新 Send，或让旧 AG 显式绑定件改走普通组，正反授权格红 |
| 回环 | notice 为 Hub 私有 terminal/no-reply；收件不触发模型回合、reply-origin、Feishu mirror 或第二条 notice | 去掉私有 provenance/no_reply/no_mirror 检查，递归派生计数断言红 |

兼容矩阵至少覆盖：旧 Hub＋旧 helper（pending 独立 notice 不可见、adapter 调用 0）；新 Hub＋无 `failure_notice_v1` 的旧 helper（普通 claim/drain 不可见，notice 留存且不投 CLI，仅保留 View/status）；新 Hub＋新 helper（协商安全 notice consumer 后可补收）；新 Hub＋ACK v1 旧 helper（保留原 ACK 行为，ACK v1 不自动授予 N-6 system notice 能力）；旧 Hub＋新 helper（新能力未协商，不期待 N-6 notice）；回滚后前滚（保留同 ID notice 并恰补收一次）；外部 MCP Agent＋extseat PG（独立 system notice 面，客户端模型行为不作服务端保证）。每格记录真实进程/协议结果，合成测试不得冒称线上端到端。

## 防通知回环

Hub durable notice 使用私有 provenance（复用/扩展 `FailureNoticeProvenance`）和受信 `source_type=failure_notice`；安全 helper consumer 通过协商能力进入专用 system-notice handler，不调用普通 input/model adapter。`Meta` 的 terminal/no-reply/no-mirror 标志只作额外防线，不能替代专用分流；旧 helper 无能力时不投 CLI。外部 MCP notice 在独立 system-notice API 中返回明确 type 并且服务端不对其触发任何回路，但任意客户端是否调用自己的 LLM 不受服务端控制。View 合成 `kind=error` event 不会作为新 `session_delivery` 重新路由。

## 迁移、回退与工作量

- Hub SQLite：预计本地 notice outbox、跨库 bridge receipt/idempotency 共 1～2 项 schema；编号以实施锚当前最后一条 migration 复核后顺延。终态与本地 notice/outbox 原子提交；跨库仅在收到对端 durable receipt 后推进桥接状态。
- History DB：尽量复用 N-3 append 与 event ID 去重，不新增来源 sidecar；若 N-3 的 API 尚未可并入，N-6 实现必须等待 N-3 定锚，或由主 SQLite notice outbox作为独立待投影队列。禁止复制一套 history DB 内存队列。
- extseat PostgreSQL：需分别为外部 system notice inbox 与 PG→Hub/Hub→PG bridge outbox/receipt 设计幂等键与迁移；与 SQLite 不共享迁移序号。每次只在 PG 本地事务写当前库 dead＋本地 notice 或 bridge outbox；绝不假设 PG 与 Hub SQLite 同事务。
- 回退：先停止新通知投影与专用消费 worker/关闭 View 弹层；保留隔离队列行和 outbox 数据，不删除、不重新开放已 dead 原投递。旧 Hub＋旧 helper 期间，旧通用 Claim/drain 不可见隔离队列，旧 adapter 调用数必须为 0。前滚新 Hub＋新 helper 后，按相同 notice ID 从专用队列恰补收一次。数据库向前迁移为加法，不提供向下删除 migration；任何回退都不得把 pending notice 复制或迁入普通 `session_delivery`。
- 粗估（未拆细，待实现锚复核）：Hub reason mapping + SQLite atomic outbox 与测试 3–6 人日；View history outbox + popup/dismiss dedupe + browser suites 3–7 人日；extseat PG inbox notice + old/new MCP fetch tests 3–6 人日；集成、回归和迁移/回退演练 2–5 人日；总计约 11–24 人日，区间不含真实在线 Feishu/外部 Agent 验收与独立安全复核。

## 风险与待核实

- 专用 system-notice 队列必须与 `session_delivery` 的表/索引/claim 查询隔离；实现时审计所有通用 Claim、drain、ACK/BindACK1 SQL，确保旧二进制不可能读取 notice。若复用 N-1b notice，迁移/引用必须保留同一 notice ID 且不形成第二条逻辑通知。

- 原始 envelope `From` 与 source route sidecar 是否覆盖所有 Console/Agent/external senders，需对终态写入调用点逐一核实；缺来源只 fail closed，不做字符串猜测。
- N-1b 既有 queue_full notice 资格仍按其双向能力协商后的 ACK v2/durable inbox 合同；新增 N-6 helper system notice 则必须有独立的 `failure_notice_v1` 安全 consumer capability。二者不能互相推导；实现须核实各协议版本的实际收件能力，不得把“已入 outbox”称为“用户已看到”。
- helper notice 兼容以“是否显式协商安全 system-notice consumer”为判据；ACK v1 端点和 legacy user-input adapter 不自动视为安全消费者。
- extseat PG 与 Hub SQLite 两个 bridge 的路由 API、receipt 身份校验和部署顺序需实现前冻结；任何跨库链路均须在对端 durable receipt 后才本地标完成。
- `session_history.Append` 与主 store 是分开的事务域，可靠性依赖主库 outbox、稳定 event ID 和重试；需覆盖 Append 成功后确认丢失、Hub 重启和多 View reader。
- “弹个提示”是自动 toast 还是仅用户可见的 notice card 尚未直接裁定；Proposal 中 N6-PM01 保留这个待决项，设计按两者并存、提示可单独关。
