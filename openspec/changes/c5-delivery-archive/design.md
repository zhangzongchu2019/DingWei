# 设计：升级前旧「状态不明」信归档（S-C5-ARCHIVE）

基线 5248e813（r62 集成第一段）。本文行号均对该基线。需求编号见 specs/c5-delivery-archive/spec.md；决策点 PM01～PM04 见 proposal.md，本文按各项建议案展开，对口径冻结时以组长裁定为准。

## 1 现状与消费方审计

session_delivery 在 SQLite（0027 建表，state TEXT 无 CHECK；0065 ack v2；最新 0077）。三态停滞成因已由 C5-ROOTCAUSE（9f626605，组长核收）定因：.39 忙等 1800s 硬到期落 admission_unknown 且永不重投；v2 三态受 ExpireSessionDeliveries 的 NOT(ack_protocol=2 ∧ state∈三态) 保护不被到期清扫，故存量长期停滞。r61 N-1a 根治新发生，存量不自动排空（设计内）。

消费方对「新终态」的行为审计（回退安全判据）：

| 消费方 | 坐标 | 谓词形状 | 对 dead | 对新 state 值 'archived' |
| --- | --- | --- | --- | --- |
| ClaimSessionDelivery | sqlite.go:2337/2365 | 正向 IN(queued,sent,delivered) | 排除✓ | 排除✓ |
| ExpireSessionDeliveries | sqlite.go:2200-2212 | 负向 NOT IN(processed,dead,cancelled,legacy_received)＋NOT(v2∧三态)＋到期 | 排除✓ | **覆盖为 dead＋发通知✗** |
| ReleaseSessionDeliveryLeases | sqlite.go:2489 | 正向 IN(sent,delivered) | 排除✓ | 排除✓ |
| Cancel/ConfirmCancelled | sqlite.go:2509/2524 | 正向 queued／IN(sent,delivered) | 排除✓ | 排除✓ |
| UpdateSessionDeliveryBusy | sqlite.go:2473 | 负向 NOT IN(四终态) | 排除✓ | **可覆盖✗** |
| SweepSessionDeliveryFailures | failure_notice.go:208-210 | protocol<>2＋负向 NOT IN(四终态)＋到期 | 排除✓ | **覆盖为 dead＋发通知✗**（protocol<>2 行） |
| 追溯通知扫描 | failure_notice.go:220-222 | state=dead ∧ updated_at 窗 ∧ last_error∈allowlist | allowlist 外则排除✓ | 不适用 |
| ApplySessionDeliveryACK | session_delivery_ack.go:79-190 | 各 phase 正向前态守卫；dead 仅 failed 重放且 reason 匹配 | 拒绝✓（archived_pre_upgrade 非合法 FailureReason） | 多数拒绝，但 injected 重放路径需逐相位核 |
| BindSessionDeliveryACK | session_delivery_ack.go:18-52 | protocol=0 ∧ state∈(sent,queued) | 排除✓ | 排除✓ |
| ShutdownSnapshot | shutdown.go:10 | GROUP BY state | 计入 delivery_dead 既有桶✓ | 新增 delivery_archived 桶（诊断面） |
| 重试资格 | view_retry_v2.go:121、terminal.go:662 | 仅 admission_unknown＋model_admission_unknown＋v2 driver | 排除✓ | 排除✓ |
| 列扫描 | sqlite.go:2196 | 显式 21 列 | 忽略新列✓ | 忽略新列✓ |

## 2 载体决策（PM01，C5A-001／006）

建议甲：载体＝既有终态 dead＋last_error='archived_pre_upgrade'＋五个标记列（archived_at／archived_from／archive_cutoff／archive_batch／archive_operator）。理由：dead 在上表全部负向终态表内⇒旧二进制零覆盖、零通知、零重投、零崩溃，回退无需改任何旧查询；last_error 不在追溯通知 allowlist（delivery_ack_unsupported／delivery_capability_unconfirmed_expired／delivery_expired）⇒归档动作与追溯扫描都不发通知；archived_from 保留原 state⇒「历史·未送达」语义与可查性由标记列承载，新 Console／View 据 archived_at 渲染专属标签。

乙（新 state 值 'archived'）不取：ExpireSessionDeliveries 与 SweepSessionDeliveryFailures 的负向终态表不认识新值，旧二进制会把归档行覆盖为 dead 并入队失败通知（上表✗行），直接违背「旧二进制不当待投递、不通知」；修复须改全部负向查询，而旧二进制不可改⇒回退违约。语义直观性不足以抵销回退风险。

归档工具直接 UPDATE 置 dead＋标记，**不经** markDead／enqueueDeliveryFailureNoticeTx 路径（通知是转移触发，归档是运维终态化，故意不发通知）；同事务写审计。

## 3 范围谓词与迁移（C5A-001／007，PM03）

逐席谓词（key_id＋session_name 定位席）：created_at ＜ cutoff（严格早于；等于不归档）∧ state IN ('admission_unknown','injected','delivered') ∧ archived_at IS NULL。state='injected' 即 injected 未 processed、'delivered' 即 delivered 未 injected（processed 为独立终态），与派单三态逐字对应。queued／sent／capability_pending／processed／dead／cancelled／legacy_received 一律不碰。

0078_c5_delivery_archive.sql（SQLite 系列，基线实读止 0077；与 DEDUP-A 的 PG 0116 不同系列，交件前对号）：

    ALTER TABLE session_delivery ADD COLUMN archived_at TEXT;
    ALTER TABLE session_delivery ADD COLUMN archived_from TEXT;
    ALTER TABLE session_delivery ADD COLUMN archive_cutoff TEXT;
    ALTER TABLE session_delivery ADD COLUMN archive_batch TEXT;
    ALTER TABLE session_delivery ADD COLUMN archive_operator TEXT;
    CREATE INDEX IF NOT EXISTS idx_session_delivery_archived
      ON session_delivery(key_id, session_name, archived_at) WHERE archived_at IS NOT NULL;

无数据回填（归档只由运维工具执行）；schema_migrations 账本断言同步（实现期定位计数格，0077 锚见 outbound_intent_test.go:99/105）。旧二进制显式 21 列扫描忽略新列⇒不崩。

## 4 运维执行面（C5A-002，PM04）

Console platform-admin 面板＋三个 API（复用 RequireConsolePlatformAction，console_platform.go:52，须先 RequireConsolePrincipal；新增动作常量 archive，仅 management 角色放行，owner 拒绝；新平台角色由 newplat_console.go 身份用户类型推出，同源）：
- POST dry-run：入参 cutoffs＝［｛key_id，session_name，cutoff（RFC3339）｝］；校验可解析、过去时刻、席存在、无重复，违规整批 fail-closed 并列违规项；返回逐席匹配计数＋总计＋样本 ID（分页）＋batch_token（匹配集哈希）。
- POST apply：入参 cutoffs＋expected_total＋batch_token；单事务（或每席≤500 行分批事务，避免长锁）重算谓词，expected_total 不符即整批中止；置 dead＋标记列＋审计（actor、batch、cutoffs、逐席计数）；返回逐席归档数。幂等：archived_at IS NULL 守卫⇒重跑归档 0 行。
- GET batches：批次历史与逐席计数；归档行查询按 archived_at 过滤（archived_from 原态可查）。

不另给离线 CLI（Hub 为 SQLite 单写者，离线直写有并发风险；PM04 请组长定）。

## 5 状态栏扣减（C5A-003，PM02）

事实：状态栏 inboxLagStat／inboxUnknownDetails（renderer-canary-sse.html:1229-1230）的 unknown 计数来自 helper 自报 inbox-progress/v1 的 dispatch_unknown_count（inbox_lag.go inboxLagSample），Hub 只缓存转发（inboxLagForClient）；helper 本地行不在本片修改⇒自报原值仍含归档件。故 Hub 转发时调整：
- 取该席归档 ID 集（部分索引查询，缓存于 sessionClient，归档 apply 后失效）；
- adjusted_unknown＝max(0，reported_unknown－|归档∩上报 deliveries map 中 stage=unknown 的 ID|)；
- 转发 map 过滤归档 ID（或改标 archived，逐件查询 deliveryStatusForSender 对归档件返回 phase='archived'）。

披露：helper map 上限 256（validInboxSample），截断时交集为下界⇒扣减可能不完全、残余显示如实披露（每席 unknown 通常远小于 256，978 为全平台合计）。渲染器明细列表由 waitingDeliveries 事件驱动（isUnknownDelivery :1914），归档件经 §6 回放改写与看门狗 untrack 不再入列；aggregate 行「helper 上报 M 条」用调整后 M。

## 6 回放与刷新稳定（C5A-005）

投递事件经 publishDeliveryUpdateWithMetadata（terminal.go:987）→publishSessionEvent→retainEventLocked（event_ring.go）入环形缓冲与留存；晚订阅回放 eventRing（subscribeSessionEvents），断线按 from-seq 重放留存事件。归档件旧 unknown 事件若在回放窗内，原样重放会让渲染器重新 unknown 跟踪。

做法（Hub 侧权威，单一事实源）：回放出口对 delivery_update 事件按 observed_delivery_id 查归档集，命中即改写为终态 archived 投影——delivery_stage='archived'、清除 reason（model_admission_unknown／unconfirmed_retryable）、delivery_status='archived'、cancellable=false。旧渲染器兼容：reason 清空⇒isUnknownDelivery=false⇒不入 unknown 列表、无重试（旧 View 不认 archived 标签但显示为普通终态更新，不崩）。新渲染器：stage/status='archived' 映射标签「历史·未送达（已归档）」中性卡（无重试按钮）；isUnknownDelivery 显式排除 archived；看门狗逐件查询收 archived 即 untrack（实现期核 waitingDeliveries 看门狗对终态结果的处理路径）。

实时面零改动：dead 不在 publishDeliveryUpdate 状态 allowlist（hub.go:4832），归档件无新实时事件；失败看板 publishFailureDockEvent 仅转移触发，归档不调用。精确回放触点（retainEventLocked／from-seq 重放函数）实现期定位（假设 A3），判据＝浏览器格「刷新／重连后归档件非 unknown、标签正确」＋刀「删改写⇒该格红」。

## 7 回退（C5A-006）

旧二进制（含 5248e813 及更早）在迁移后 schema：显式列扫描忽略新列✓；dead 全终态表排除⇒不 claim／不重投／不续租／不覆盖✓；last_error 不在通知 allowlist⇒零通知✓；ACK dead 守卫拒绝（archived_pre_upgrade 非合法 FailureReason）✓；重试资格仅 admission_unknown⇒归档件无重试✓。显示降级：旧 Hub 无 §5 扣减与 §6 改写⇒状态栏恢复 helper 未扣减自报、回放旧 unknown 事件原样⇒归档件可能再现 unknown 显示；但不重投、不通知、不崩，约束满足，如实披露（PM02 请组长确认接受；回退显示一致须 helper 侧归档，另片）。DB 级回退（备份恢复）会抹去归档标记与 dead 终态⇒恢复旧停滞态，属备份恢复语义，披露。

## 8 测试与刀（实现期）

格：G1 dry-run 逐席清单计数＋边界（created_at＝cutoff 不归档）；G2 apply 精确范围＋标记列＋archived_from 原态＋行保留；G3 幂等重跑 0 行＋审计；G4 截止后行不动；G5 范围外状态不动；G6 零通知（Expire／Sweep／追溯扫描窗覆盖 apply 时刻）＋零 claim；G7 状态栏扣减＋map 过滤＋逐件 archived phase；G8 浏览器：刷新／重连后归档件非 unknown、标签「历史·未送达（已归档）」、无重试；G9 非 management 拒绝＋审计；G10 expected_total 不符中止＋逐席 cutoff 隔离＋输入校验 fail-closed；G11 旧 SQL 兼容（基线 claim／expire／sweep／ACK／release／cancel 原语句对归档行零变更零错误）；G12 迁移幂等＋账本＋数据行零变更。

刀（每把编译 0／业务红／还原绿）：K1 删 created_at＜cutoff 范围条件 ⇒ G1／G4 红（派单必核）；K2 删 state IN 范围 ⇒ G5 红；K3 删状态栏交集扣减 ⇒ G7 红；K4 删回放出口改写 ⇒ G8 红；K5 归档改置 queued ⇒ G6／G11 claim 红；K6 last_error 改 'delivery_expired'（入 allowlist）⇒ G6 追溯通知红；K7 删 management 角色门 ⇒ G9 红。

门（按派单与集成令口径）：m8 全包 -count=1 落文件（Z-3 三格白名单照旧）、全量浏览器 runner（不选格）、run-build-tests、openspec strict、focused race、迁移账本；负载限额按组长令。性能：归档一次性分批事务；inbox_lag 调整每转发一次索引查询（缓存归档集）；回放改写仅解析回放窗内 delivery_update⇒有界，热路径 claim／send 零改动。

## 9 披露与待决

- 状态栏 unknown 为 helper 自报，本片不改 helper；扣减为 Hub 投影调整，map 256 截断时为下界（PM02）。
- 回退显示降级（状态栏可能再现 unknown 显示）约束上可接受，请组长确认（PM02）。
- 载体 dead＋标记列而非新 state 值，回退审计为据（PM01）；若组长坚持新 state 值，须另列全部负向查询改造与旧二进制违约风险，不建议。
- 回放触点实现期精确定位（A3）；迁移号 0078 待对号（PM03）；运维面是否加 CLI 待决（PM04）。
- 本片不动现网数据：设计期只读；归档执行须运维在实现冻结、部署后按席 cutoff 操作，不在本单执行。
