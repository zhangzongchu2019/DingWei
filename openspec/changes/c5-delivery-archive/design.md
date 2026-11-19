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

逐席谓词（key_id＋session_name 定位席）：created_at ＜ cutoff（严格早于；等于不归档）∧ state IN ('admission_unknown','injected','delivered') ∧ archived_at IS NULL。cutoff＝该席 helper 升级 0.2.3.41 后首次连接时刻（组长 14:44:07Z 口径；资格门与读法见 §4.1，未升级席不执行）。state='injected' 即 injected 未 processed、'delivered' 即 delivered 未 injected（processed 为独立终态），与派单三态逐字对应。queued／sent／capability_pending／processed／dead／cancelled／legacy_received 一律不碰。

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
- POST dry-run：入参 cutoffs＝［｛key_id，session_name，cutoff（RFC3339），source∈｛helper_update_audit，ops_host_record｝，job_id（源一必填）｝］；校验可解析、过去时刻、席存在、无重复、来源合法、§4.1 资格门（endpoint version 逐字＝0.2.3.41）、源一服务端复核，违规整批 fail-closed 并列违规项；返回逐席 endpoint_version＋cutoff＋source＋匹配计数＋总计＋样本 ID（分页）＋batch_token（匹配集哈希）。
- POST apply：入参 cutoffs＋expected_total＋batch_token；单事务（或每席≤500 行分批事务，避免长锁）重算谓词与全部校验（含资格门，dry-run 后席位状态可能变化），expected_total 不符即整批中止；置 dead＋标记列＋审计（actor、batch、逐席｛cutoff，source，endpoint_version，job_id｝、逐席计数）；返回逐席归档数。幂等：archived_at IS NULL 守卫⇒重跑归档 0 行。
- GET batches：批次历史与逐席计数；归档行查询按 archived_at 过滤（archived_from 原态可查）。

不另给离线 CLI（Hub 为 SQLite 单写者，离线直写有并发风险；PM04 请组长定）。

### 4.1 截止时刻读法与升级资格门（组长 2026-11-19T14:44:07Z 口径，PM05）

口径：cutoff＝该席 helper 升级到 0.2.3.41 后首次连接时刻；未升级的席位不执行。分两层：资格门（Hub 持久、精确、所有席位必经）与时刻来源（按升级方式二选一，逐席记 provenance）。

甲层 资格门（Hub 读）：session_endpoint.version 必须逐字等于 '0.2.3.41'。该列由每次活跃注册从已认证连接的 version 查询参数写入：SQLite 0028_session_endpoint_version.sql 加列；HandleSessionWS 取参 hub.go:1052、HandleAgentWS 取参 agent_ws.go:102；serveSession 注册 hub.go:1167（Version: clientVersion、Active: true）→ registerSessionEndpoint hub.go:1599 → UpsertSessionEndpoint sqlite.go:3789，version 写入规则 :3807（active=1 覆盖、active=0 保留末次活跃值⇒断线不清空）。helper 两条连接路径都自报版本（现网 0.2.3.39 包只读核，/opt/dingwei/sessionhelper-src：旧账号路径 config.py:110、专属凭据路径 enroll.py:498，query 均含 version=__version__；该包不在本仓，坐标以现网包为锚）。读法：ListSessionEndpoints（sqlite.go:3846）或 Console 席位投影，按 key_id＋session_name 取 version。version 为空或≠0.2.3.41 ⇒ 判未升级，dry-run／apply 整批 fail-closed 拒绝并列违规席（C5A-S011）。

乙层 时刻来源（逐席二选一，provenance 入批次审计）：

- 源一 helper_update_audit（Hub 驱动升级，helper-update/v1 凭据席）：读 audit_log action='helper_update_confirmed' 行——detail JSON 在 target 列（WriteAudit sqlite.go:3646-3651，ts 为 RFC3339 UTC），json_extract(target,'$.agent_id') 定位席、'$.release_id' 反查 app_config 'helper_update.catalog.<sha>' 的 Version 必须＝0.2.3.41（writeHelperUpdateAudit detail 只含 job_id/agent_id/release_id/revision、无 version 字段，helper_update.go:144-159；catalog 结构 :28-36）。confirmed 语义＝重启后首次连接上的健康确认：守卫强制 stage∈｛installed,restarted｝ ∧ c.connSeq＞ActivationConnSeq ∧ c.version＝job.Version（confirmHelperUpdateHealth helper_update.go:473，守卫 :487-505，审计写入 :518；ActivationConnSeq 在重启前旧连接的 receipt 上冻结 :633-636）。ts＝该次确认时刻≥连接建立时刻，差＝重启后健康检查耗时（正常秒级；外沿 job ExpiresAt＝offer＋30min，:320；若首连未及发健康即断线，确认顺延到后续连接）。方向披露：cutoff 取 confirmed ts 略晚于真实首次连接⇒归档窗略大；窗内新建行在 0.2.3.41（N-1a）下正常处理、到执行日仍停滞的概率≈0，如实披露不冒称逐字相等。交叉核：同 job 的 'helper_update_restarted' receipt 审计 ts ≤ confirmed ts。工具服务端重读审计行＋catalog 复核版本与 ts，不信任客户端传入时刻（C5A-S012）。
- 源二 ops_host_record（运维手工／宿主升级，本轮 .39→.41 的实际方式）：🔴 Hub 库不持久版本切换时刻，证据——session_endpoint 单行覆盖（version/last_seen_at/conn_seq 均无历史；last_seen_at 被 runSessionTouch 与 ping/pong scheduleTouch 持续刷新，hub.go:1192-1206、TouchSessionEndpoint sqlite.go:3838；conn_seq 只计数不带时刻，sqlite.go:3822、hub.go:1224）；SQLite 迁移系列（0001～0077）无连接历史表；np_agent.last_source_at（PG 0103）仅末次、无版本、限 selfhost 活跃席（identity/agent_connection.go:26、agent_ws.go:106-114 注册回调）；session_capabilities.helper_version（helper app.py:783）Hub Go 代码零消费（rg helper_version internal/ 0 命中）；np_session 是 Console 登录态（PG 0100/0104、identity/pgstore.go:492）非 helper 连接。⇒ 该时刻无法单从 Hub 库重建。取法：宿主 launcher 捕获的 helper stdout 每连接一行「[sessionHelper] connected self=席地址 version=版本」（app.py:827，WS 握手成功即打）；运维取包替换后首条 version=0.2.3.41 行的时刻＝helper 自观测的升级后首次连接时刻，逐席提供并记 source='ops_host_record'。Hub 侧仍过甲层资格门＋过去时刻＋席存在校验；时刻本身的真实性由运维记录背书（审计留 operator），Hub 无法独立复核——此为对「由运维从 Hub 读」的时刻部分偏差，PM05 请组长裁定（甲＝认可此偏差；乙＝加观测表惠及后续轮次但本轮仍须回填）。
- 丙（可选加固，若组长令并入 0078）：注册时版本切换观测表 session_version_transition(key_id,session_name,prev_version,version,conn_seq,observed_at)，仅当上报版本≠库内版本且均非空时写一行，observed_at＝注册时间＝首次上报新版本的连接时刻；此后各轮升级读法＝SELECT MIN(observed_at) WHERE version='0.2.3.41'（按席）。时序约束：本片随 r62 部署，晚于本轮 .41 升级（r61）⇒本轮切换观测不到，仍须源一／源二回填；丙只惠及后续轮次。回退安全（旧二进制不识新表、零消费）。若并入则加 G14／K9（删切换写⇒读法空⇒格红）。
- 拒绝的代理读法（均不满足「首次 .41 连接时刻」语义）：last_seen_at（持续 touch，非连接时刻）；升级时轮询 version 翻转＋last_seen_at（touch 粒度近似、事后不可重建）；np_agent.last_source_at（末次覆盖、无版本绑定）；capabilities.helper_version（不落盘）；升级后最早 processed 投递时刻（闲席无投递、且是处理时刻非连接时刻）。

provenance 落审计不落新列：apply 审计 detail 逐席｛cutoff，source，endpoint_version，job_id（源一）｝；行上 archive_cutoff＋archive_batch 已可回查批次审计，不加第六列。dry-run 输出逐席 endpoint_version＋cutoff＋source，供运维核对后再 apply。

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

格：G1 dry-run 逐席清单计数＋边界（created_at＝cutoff 不归档）；G2 apply 精确范围＋标记列＋archived_from 原态＋行保留；G3 幂等重跑 0 行＋审计；G4 截止后行不动；G5 范围外状态不动；G6 零通知（Expire／Sweep／追溯扫描窗覆盖 apply 时刻）＋零 claim；G7 状态栏扣减＋map 过滤＋逐件 archived phase；G8 浏览器：刷新／重连后归档件非 unknown、标签「历史·未送达（已归档）」、无重试；G9 非 management 拒绝＋审计；G10 expected_total 不符中止＋逐席 cutoff 隔离＋输入校验 fail-closed；G11 旧 SQL 兼容（基线 claim／expire／sweep／ACK／release／cancel 原语句对归档行零变更零错误）；G12 迁移幂等＋账本＋数据行零变更；G13 升级资格门＋来源复核（endpoint version＝.39／空⇒整批拒绝零变更；源一 cutoff 与审计 ts／catalog 版本不符⇒拒绝；合规 apply 审计含逐席 cutoff／source／endpoint_version）。若 PM05 裁并入丙：G14 版本切换观测写＋读法（注册版本变化写一行、MIN(observed_at) 读法正确、同版本重连不写）。

刀（每把编译 0／业务红／还原绿）：K1 删 created_at＜cutoff 范围条件 ⇒ G1／G4 红（派单必核）；K2 删 state IN 范围 ⇒ G5 红；K3 删状态栏交集扣减 ⇒ G7 红；K4 删回放出口改写 ⇒ G8 红；K5 归档改置 queued ⇒ G6／G11 claim 红；K6 last_error 改 'delivery_expired'（入 allowlist）⇒ G6 追溯通知红；K7 删 management 角色门 ⇒ G9 红；K8 删升级资格门（version 校验）⇒ G13 红（未升级席被归档）。若并入丙：K9 删版本切换写 ⇒ G14 红。

门（按派单与集成令口径）：m8 全包 -count=1 落文件（Z-3 三格白名单照旧）、全量浏览器 runner（不选格）、run-build-tests、openspec strict、focused race、迁移账本；负载限额按组长令。性能：归档一次性分批事务；inbox_lag 调整每转发一次索引查询（缓存归档集）；回放改写仅解析回放窗内 delivery_update⇒有界，热路径 claim／send 零改动。

## 9 披露与待决

- 状态栏 unknown 为 helper 自报，本片不改 helper；扣减为 Hub 投影调整，map 256 截断时为下界（PM02）。
- 回退显示降级（状态栏可能再现 unknown 显示）约束上可接受，请组长确认（PM02）。
- 载体 dead＋标记列而非新 state 值，回退审计为据（PM01）；若组长坚持新 state 值，须另列全部负向查询改造与旧二进制违约风险，不建议。
- 回放触点实现期精确定位（A3）；迁移号 0078 待对号（PM03）；运维面是否加 CLI 待决（PM04）。
- 本片不动现网数据：设计期只读；归档执行须运维在实现冻结、部署后按席 cutoff 操作，不在本单执行。
- cutoff 读法（§4.1）：资格门 session_endpoint.version 为 Hub 持久精确读；时刻部分——Hub 驱动升级有审计 confirmed ts（略晚于连接建立、秒级差、30min 外沿，方向与界如实披露）；手工升级 Hub 库无版本切换时刻持久记录（单行覆盖、无连接历史，证据列 §4.1），本轮时刻取宿主 launcher 连接日志、运维背书，PM05 待组长裁定；丙观测表只惠及后续轮次（本片部署晚于本轮升级）。helper 版本自报坐标以现网 0.2.3.39 包为锚（不在本仓），实现期按部署包复核。
