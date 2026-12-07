# S-NOTICE-TOAST 项5 定因收窄＋修法方案（涉 Hub，先报候核准）

基线 r72 产品 SOURCE `a73d2715c010f4ae8b0df18314b7e9773056bfa1`；分支 `qwen38mvb4/notice-toast-impl-20261206`。诊断数据：组长 helper 只读＋prodops Hub 只读（`ops/prodops-diag-view-unfinished-delivery-20261206` tip `11f54c3470efb5891d752c0af842b780d786cdcb`，REPORT.md）。例1 `dw-dlv_3d872a1b66017b7dffd2043da309568d`，session opus50tc2k。

## 一、数据三角互证（各证明什么／不证明什么）

- helper：本地 processed／completed，ack cursor confirmed_sequence=3，queued／injected／processed 全确认 ⇒ ACK 回路完整，Hub 已收到并确认 processed ACK。
- Hub `session_delivery`：state=processed、turn_outcome=completed、ack_protocol=2、driver、ack_generation=1、injected_at 03:34:18、processed_at 03:35:37.542977、updated_at 03:35:39.139738 ⇒ **状态机 apply 成功、终态已持久**。
- Hub journal：仅一条 durable_queued 路由决策（03:34:17），另两条 03:35:39 为 reply-origin 查找／跳过诊断；**无 processed 转换日志**。核代码：ACK processed 路径（delivery_ack_v2.go:104）与投影发布（hub.go:5189／terminal.go:757）**均无 log.Printf** ⇒ journal 无 processed 行属**正常**，不能据此判投影未产生。
- View 页面库 `view-pages.db`：仅 view_control_commands／view_control_nonces／view_pages 三表，**本就不按 delivery_id 持久**（只存页面元数据）；exact-ID 0 行属**正常**。`hub_failure_notice_view_projection` 按 notice_id 键，成功 processed 投递无失败通知 ⇒ 0 行属**正常**。prodops 已注明「此库检不能确立某浏览器渲染了什么」。
- ⇒ 三项 absence 均非缺陷信号。**环（eventRing）为易失内存、采样时（04:58）早已转掉**，无法 retrospectively 直接观测 turn_processed 是否曾入环。

## 二、定因收窄（据此回答组长三问）

1. **该事件是否产生**：`handleDeliveryACKV2` apply＋confirm 后**无条件**调 `publishDeliveryUpdateForDelivery(*result,"processed","turn_processed",…)`（delivery_ack_v2.go:104）。唯一「不产生」支＝B1：`subViewObservation`（sub_agent_view.go:283）投影时瞬态解析失败返回空键串 ⇒ `publishDeliveryUpdateWithMetadata`（terminal.go:1015）首行空值检查**静默 return**。对本例（session opus50tc2k 无点、普通 timer 投递 route=nil），subViewObservation 正常返回原键 ⇒ B1 需 SessionDeliverySubRoute 在投影瞬时报错（负载下可能，但无持久证据）。**B2 更可能**：opus50tc2k 为最忙协调席，eventRing cap 1000 条数分钟转满；03:35:37 的 turn_processed 若遇 View SSE 任何断线（网络抖动／页面刷新／休眠），重连 after 早于环最旧 ⇒ overflow，事件永失。**B1／B2 触发支无法 retrospectively 钉死其一，但二者后果同形、根因同类**（见下）。
2. **经哪条通道到 View**：SSE 实时（`HandleInternalViewEvents`／C2 内网口，terminal.go:1196）＋重连按 seq 回放 eventRing（`selectLegacySnapshotReplay` event_ring.go:88／`selectSSEReplay` terminal.go:1166）。**delivery_update 仅入环、不写 SessionHistory**（terminal.go:757 publishSessionEvent→retainEventLocked）⇒ 无持久副本，overflow 无法从历史补缺。
3. **View 以何键摘除**：`waitingDeliveries.get(norm.deliveryId)`，norm.deliveryId=事件 observed_delivery_id；stage∈[…turn_processed…] 或 reason∈[legacy_injection_unknown,desktop_inbox_saved] ⇒ delete＋建卡（renderer:3158-3161）。T-074 后两侧统一 dw-dlv_ ⇒ **键对称，D 排除**（D 探针 rc0 实证）。

**共同根因（代码钉死，B1／B2 同归）**：View 消息流等待条**仅由 SSE 终态 delivery_update 事件摘除**；该事件**仅环形缓冲、无持久副本**；View 对 overflow 仅 `noteIntegrityIssue('history')`＋补**消息历史**（handleReplayGap renderer:6637），而 turn_processed **不在历史** ⇒ 一旦终态事件被丢（B1）或转掉＋断线（B2），等待条**永无持久收尾通道**。View 既有 `admitted-reconciliation`／`unconfirmed-deliveries` 面为**手动只读诊断**，渲染面板但**不自动收尾等待条**（loadAdmittedReconciliation renderer:2128；refreshUnknownDeliveryViews 仅隐藏过期／已阅，不据 Hub 终态摘除）。

## 三、复现夹具＋读数（本环境 GOMAXPROCS=2，官方 Go 1.22.2；playwright 1.63.0 chromium-1194）

| 夹具 | 读数 | 证明 |
| --- | --- | --- |
| 晚到链对照 `internal/m8/delivery_ack_v2_late_chain_test.go` | rc0 PASS | 正常链投影健康，非状态机普遍断。 |
| B1 刀 `testdata/notice_toast/b1_subview_empty_repro.go.txt` | rc1 红 `NOTICE_TOAST_B1_PROJECTION_LOST` | 确认 processed＋durable processed，零 turn_processed 投影（投影静默丢弃机制成立）。 |
| B2 刀 `testdata/notice_toast/b2_ring_rotation_repro.go.txt` | rc1 红 `NOTICE_TOAST_B2_RECONNECT_GAP`（seq=4 转掉、lostThrough=54、overflow） | 环转＋重连 overflow 无法补缺机制成立。 |
| D 探针 `view-service/notice-toast-d-key-mechanism-probe.js` | rc0，3 格 PASS | 对称键收尾／不对称键卡死 ⇒ 新投递排除 D。 |
| **愈合缺口探针** `view-service/notice-toast-healing-gap-probe.js` | rc2 红 `NOTICE_TOAST_HEALING_GAP`（WAITING_ENTRY_STUCK／HEALING_DATA_AVAILABLE／NO_PAGE_ERRORS 均 PASS） | **Hub 终态数据经 reconciliation 可得，但 View 等待条不收尾**＝共同根因 View 侧实证。 |

运行器 `internal/m8/testdata/notice_toast/run-repro.sh`（修前 rc1／修后 rc0）；浏览器探针 `NODE_PATH=/home/is3/pwrun/node_modules node <probe>`。`go build ./...` rc0；`go vet ./internal/m8` rc1＝既有 O-VET-FEISHU-STICKY（main 同现），非本件。日志均在本目录 evidence/。

## 四、修法方案（涉 Hub 先报候核准；均不改失败判定／投递语义，只修状态收尾／呈现）

### 甲（推荐）：View 驱动的持久终态对账收尾
- View 在 **SSE 重连（onopen 二次起）＋ replay_gap ＋ 有等待条时低频周期**，经既有受权只读面取本席投递持久终态，对 waitingDeliveries 中「Hub 已终态（processed／dead／cancelled）」者走既有摘除／建卡路径收尾。
- 数据源：`admitted-reconciliation` 的 history **已含 processed 终态行**（ListSessionDeliveryReconciliation 取该席全部未归档已 injected 投递，无窗口；本例在内）。
- **正确文案所需的最小 Hub 加性改动（候核准）**：reconciliation item JSON 现仅序列化 state／turn_id／时间／missing_evidence，**未序列化 turn_outcome／ack_protocol／processing_mode**（行内已有，store/session_delivery_reconciliation.go）。补序列化这三字段（**纯加性、无 schema／迁移改**），View 即可合成正确 driver 终态收尾，避免降级门（renderer:2681）误降为 legacy 文案。
- **无 Hub 改动的退路（甲′）**：View 仅据 history state=processed 直接收尾（绕过事件归一），文案用通用「已处理」；不新增后端字段。缺点：忙席 reconciliation 载荷无上限（仅在重连／gap 且有等待条时拉，限频）；文案略简。
- 刀：愈合缺口探针修后转绿（撤愈合即红）；§12.4 例1 类刀（收尾后仍转圈即红）保留。
- 影响面：View renderer（呈现）；甲含 Hub reconciliation handler 加性三字段（先报）。**不改投递／ACK／失败语义**。

### 乙：Hub 持久终态 gap-fill（较大，候核准）
- 终态 delivery_update 落持久（或 overflow 重连时从 session_delivery 重建终态事件并回放，带全 metadata）。愈 B2（及 B1 若发布亦落持久）。需 seq→时间映射或持久终态事件日志，面较大。

### 丙：Hub 发布韧性（仅愈 B1 触发，候核准）
- publishDeliveryUpdateForDelivery 对 subViewObservation 瞬态空不静默丢（回退原键／重试／持久 outbox）。仅治 B1 触发，不治 B2 后果。

**推荐甲**（治共同根因、无论触发支、只读加性、不改语义）；正确文案取甲（Hub 加性三字段，候核准），若组长倾向零 Hub 改动则甲′。乙／丙作后续硬化另单。

## 五、请组长裁定

1. 修法方向：甲（含 Hub reconciliation 加性三字段）／甲′（纯 View）／乙／丙？
2. 若甲：核准 Hub `HandleSessionDeliveryReconciliation` item 加性序列化 turn_outcome／ack_protocol／processing_mode（无 schema／迁移）。
3. 触发支 B1／B2 无法 retrospectively 钉死其一（环易失），是否接受「按共同根因修、不另追触发支」？
4. 实现期限 2026-12-08T18:00Z 不变；核准后按批实现＋整门＋撤修刀。
