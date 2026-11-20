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

N1（组长 15:08:40Z 必补，PM01 认可 dead＋标记列）：**archived_pre_upgrade 属不通知类**。代码钩子 model.DeliveryFailureReasonAllowed（internal/model/failure_notice.go:16-22）的 allowlist（outbound_permission_denied／sub_agent_not_found／sub_agent_ended／sub_agent_generation_mismatch／retry_exhausted／delivery_ack_unsupported／delivery_capability_unconfirmed_expired／delivery_expired／queue_full）不含 archived_pre_upgrade ⇒ 返回 false ⇒ 现有失败通知与追溯扫描（failure_notice.go:220）均不触发。r63 N-6（投递作废通知，设计冻结 9cae701d＝togpt60lunazzc/r62-n6-design tip，togpt60 实现中）以 dead 为通知触发面，其终态分类表原则「新增 dead/failed reason 必须先进这张表，默认不通知」（N-6 design.md「终态路径分类」节）。

**N-6 终态分类表对接说明（本席写、组长转 togpt60 落实现）**：N-6 分类表须显式增一行——「dead/archived_pre_upgrade｜来源＝C5-ARCHIVE 运维归档（升级前旧停滞信终态标记，批量 UPDATE，非 ACK 驱动的投递失败）｜N-6 通知决定＝**不通知**｜依据＝归档是运维历史清理而非投递失败，DeliveryFailureReasonAllowed 不含该 reason，不得加入任何通知 allowlist 或分类表通知支路」。N-6 的 session_unavailable 等新通知支路只认其精确 ACK v2 资格（当前代际、已 DeliveredAt、无 InjectedAt、failed/retryable=false）；归档不经 ACK／markDead／enqueueDeliveryFailureNoticeTx，天然不触发 N-6。guard 格 G15／刀 K10（§8）：allowlist 误含 archived_pre_upgrade ⇒ 红。N-6 代码不在本片基线（5248e813，N-6 基 main 206d41b2）⇒ G15 本片先钉现有 DeliveryFailureReasonAllowed；N-6 合入后扩到其分类表／notice outbox 路径（r63 集成门项，实现期复核）。

## 3 范围谓词与迁移（C5A-001／007，PM03）

逐席谓词（key_id＋session_name 定位席）：created_at ＜ cutoff（严格早于；等于不归档）∧ state IN ('admission_unknown','injected','delivered') ∧ archived_at IS NULL。cutoff＝该席 helper 升级 0.2.3.41 后首次连接时刻（组长 14:44:07Z 口径；资格门与读法见 §4.1，未升级席不执行）。state='injected' 即 injected 未 processed、'delivered' 即 delivered 未 injected（processed 为独立终态），与派单三态逐字对应。queued／sent／capability_pending／processed／dead／cancelled／legacy_received 一律不碰。

🔴 C5-C1 精确时间比较（复核 259907cb 阻断修订＋组长 13:0xZ 补两点）：created_at 与 cutoff 均为 time.RFC3339Nano TEXT，Go 省小数尾零（整秒省整个小数部分），ASCII 小数点排在 Z 前⇒字典序不等于时间序，原 SQL created_at<? 会误归档晚行／漏归档早行。修法：SQL 只按席位/三态/未归档取候选（整表取候选，不做任何 TEXT 时间比较、不依赖 created_at 文本格式不变量——组长补点 1 备选；作者席只读核：三处写入 EnqueueSessionDelivery sqlite.go:2158／outbound_intent.go:136／failure_notice.go:121 均 .UTC().Format(RFC3339Nano)、无 UPDATE 改 created_at，但现网应用库不在作者席可触达范围、存量行格式无法逐行实证，故取最保守备选），先后由共享函数 sessionDeliveryArchiveCreatedBeforeCutoff 以 time.Parse 后纳秒级 Before 精确判定；候选清单与 apply（事务内同一函数复判）共用，排序按真实 (created_at,id) 时间序。不改写历史 created_at、不用毫秒／julianday／任何舍入。不可解析行一律不归档（fail-closed），其计数经 CountSessionDeliveryArchiveUnparseable 单列进 dry-run 输出（unparseable=N）与 apply 审计 detail（组长补点 2）。代价披露：候选取数为按席范围内扫描（三态∧未归档行集），离线运维 CLI 可接受；热路径零改动。

0082_c5_delivery_archive.sql（**应用库** SQLite 系列 internal/store/migrations/，go:embed sqlite.go:31、账本 schema_migrations sqlite.go:176/433；基线实读止 0077_outbound_intent.sql；PM03 组长 15:08:40Z 确认 0078；🔴 编号后按组长 45873c54 令改 0082——0078～0081 归 r63 N-6 等片，本片应用库迁移占 0082，基线 5248e813 实读止 0077，编号空档由迁移器 fs.Glob＋sort 容忍，r63 集成时账本合流）。🔴 辨库（PM03 组长要求）：**history 库**系列 internal/store/history_migrations/（go:embed session_history.go:32、账本 session_history_migrations session_history.go:155/171/186）已有 0078_history_provenance.sql——不同库、不同账本、同号不冲突；迁移文件头注释、设计与账本测试均写明所属库，避免运维混淆。与 DEDUP-A 的 PG 0116 又不同系列：

    -- 应用库（internal/store/migrations/，schema_migrations 账本）；history 库另有 0078_history_provenance，勿混淆
    ALTER TABLE session_delivery ADD COLUMN archived_at TEXT;
    ALTER TABLE session_delivery ADD COLUMN archived_from TEXT;
    ALTER TABLE session_delivery ADD COLUMN archive_cutoff TEXT;
    ALTER TABLE session_delivery ADD COLUMN archive_batch TEXT;
    ALTER TABLE session_delivery ADD COLUMN archive_operator TEXT;
    CREATE INDEX IF NOT EXISTS idx_session_delivery_archived
      ON session_delivery(key_id, session_name, archived_at) WHERE archived_at IS NOT NULL;

无数据回填（归档只由运维 CLI 执行）；**应用库** schema_migrations 账本断言同步（0077 锚见 outbound_intent_test.go:99/105 删 version='0077_outbound_intent.sql' 验账本拒收；migration_ledger_test.go 重启幂等格；实现期追加 0082_c5_delivery_archive.sql 计数/digest）。**history 库 session_history_migrations 账本不动**（session_history_provenance_test.go 属 history 库，本片不触）。旧二进制显式 21 列扫描忽略新列⇒不崩。

## 4 运维执行面（C5A-002，PM04 已裁 CLI 为主）

PM04 组长 15:08:40Z 改裁：**以 CLI 为主执行面**。依据：现网先例 workpulse helper-update-register（cmd/workpulse/helper_update_cli.go，--operator 必填、config.LoadBootstrap→store.OpenSQLite(bs.DBPath)→db.Migrate→m8.New(db, m8.ConsoleAuthMode{})→hub 方法，直接开应用库、与运行中 Hub 共存）今天已由运维身份执行过；Console platform-admin 需业主登录态，运维拿不到。Console 面板留作后续片，本片不强求。

新增 workpulse delivery-archive 子命令（分发照 main.go:87-88 helper-update-register 先例加 case＋usage 串 :91；实现文件拟 cmd/workpulse/delivery_archive_cli.go）：
- 用法：workpulse delivery-archive --operator <ops-id> --seat <key_id:session_name> --cutoff <RFC3339> --source <helper_update_audit|ops_host_record> [--job-id <id>（源一必填）] [--expected-total <N>] [--apply]。缺省 dry-run；--apply 才执行。--operator 必填（TrimSpace 空⇒usage 错误，照先例 helper_update_cli.go:29）；**按席执行**（--seat 单席，多席逐次调用，避免跨席长事务）。
- 开库：config.LoadBootstrap→store.OpenSQLite(bs.DBPath)（sqlite.go:61/72，WAL＋busy_timeout(5000)＋synchronous NORMAL＋单写者纪律 :85）⇒ 与运行中 Hub 共存、**busy 等待已内置**；db.Migrate 幂等（先例 :38）。
- dry-run：校验 cutoff 可解析、过去时刻、席存在、来源合法、§4.1 资格门（读 session_endpoint.version 逐字＝0.2.3.41）、源一重读 audit_log＋app_config catalog 复核；输出该席 endpoint_version＋cutoff＋source＋匹配计数＋样本 ID＋batch_token（匹配集哈希）。违规 fail-closed 列违规项、退出码非 0。
- apply：--expected-total 必填护栏，重算谓词与全部校验（含资格门，dry-run 后席位状态可能变化），不符即中止零变更；**≤500 行分批短事务**（每批一事务，busy_timeout 等待 Hub 写锁，避免长锁）；置 dead＋last_error='archived_pre_upgrade'＋五标记列＋审计（actor＝--operator、batch、该席｛cutoff，source，endpoint_version，job_id｝、计数；审计走与 Console 路径同一 WriteAudit sqlite.go:3646，action＝delivery_archive_applied）；幂等 archived_at IS NULL 守卫⇒重跑 0 行。输出 DELIVERY_ARCHIVE_APPLIED seat=… archived=N batch=…（照先例输出 token 风格）。
- 查询：归档行按 archived_at 过滤可查（archived_from 原态、archive_batch/operator/cutoff）；批次历史经 audit_log action='delivery_archive_applied' 回查。本片 CLI 不给独立 batches 子命令（审计＋SQL 可查），Console 面板后续片再做。

安全面：CLI 在 Hub 宿主以运维身份运行、直接开应用库（与先例同），访问控制＝宿主文件权限＋--operator 审计归因（非 Console 登录态）；原 Console management 角色门（RequireConsolePlatformAction console_platform.go:52）随面板留后续片，本片不以角色门为判据（G9／K7 改钉 --operator 必填）。单写者纪律：CLI 写连接与 Hub 写连接经 WAL＋busy_timeout 串行化，分批短事务最小化锁占。

### 4.1 截止时刻读法与升级资格门（组长 14:44:07Z 口径；PM05 组长 15:27:06Z 裁甲）

口径：cutoff＝该席 helper 升级到 0.2.3.41 后首次连接时刻；未升级的席位不执行。分两层：资格门（Hub 持久、精确、所有席位必经）与时刻来源（按升级方式二选一，逐席记 provenance）。

甲层 资格门（Hub 读）：session_endpoint.version 必须逐字等于 '0.2.3.41'。该列由每次活跃注册从已认证连接的 version 查询参数写入：SQLite 0028_session_endpoint_version.sql 加列；HandleSessionWS 取参 hub.go:1052、HandleAgentWS 取参 agent_ws.go:102；serveSession 注册 hub.go:1167（Version: clientVersion、Active: true）→ registerSessionEndpoint hub.go:1599 → UpsertSessionEndpoint sqlite.go:3789，version 写入规则 :3807（active=1 覆盖、active=0 保留末次活跃值⇒断线不清空）。helper 两条连接路径都自报版本（现网 0.2.3.39 包只读核，/opt/dingwei/sessionhelper-src：旧账号路径 config.py:110、专属凭据路径 enroll.py:498，query 均含 version=__version__；该包不在本仓，坐标以现网包为锚）。读法：CLI 直接 SQL 读应用库 session_endpoint（SELECT version WHERE key_id=? AND session_name=?；或 ListSessionEndpoints sqlite.go:3846），Console 席位投影后续片同源。version 为空或≠0.2.3.41 ⇒ 判未升级，该席 dry-run／apply fail-closed 拒绝（CLI 按席执行；C5A-S011）。

乙层 时刻来源（逐席二选一，provenance 入批次审计；PM05 组长 15:27:06Z 裁甲：本轮各席经业主在 Console 点升级、属 Hub 驱动⇒源一为主轨，源二仅少数手工升级席）：

- 源一 helper_update_audit（Hub 驱动升级，helper-update/v1 凭据席；本轮主轨——组长 15:27:06Z：本轮各席经业主在 Console 点升级，属 Hub 驱动，cutoff 取 helper_update_confirmed 审计时刻、服务端复核）：读 audit_log action='helper_update_confirmed' 行——detail JSON 在 target 列（WriteAudit sqlite.go:3646-3651，ts 为 RFC3339 UTC），json_extract(target,'$.agent_id') 定位席、'$.release_id' 反查 app_config 'helper_update.catalog.<sha>' 的 Version 必须＝0.2.3.41（writeHelperUpdateAudit detail 只含 job_id/agent_id/release_id/revision、无 version 字段，helper_update.go:144-159；catalog 结构 :28-36）。confirmed 语义＝重启后首次连接上的健康确认：守卫强制 stage∈｛installed,restarted｝ ∧ c.connSeq＞ActivationConnSeq ∧ c.version＝job.Version（confirmHelperUpdateHealth helper_update.go:473，守卫 :487-505，审计写入 :518；ActivationConnSeq 在重启前旧连接的 receipt 上冻结 :633-636）。ts＝该次确认时刻≥连接建立时刻，差＝重启后健康检查耗时（正常秒级；外沿 job ExpiresAt＝offer＋30min，:320；若首连未及发健康即断线，确认顺延到后续连接）。方向披露：cutoff 取 confirmed ts 略晚于真实首次连接⇒归档窗略大；窗内新建行在 0.2.3.41（N-1a）下正常处理、到执行日仍停滞的概率≈0，如实披露不冒称逐字相等。交叉核：同 job 的 'helper_update_restarted' receipt 审计 ts ≤ confirmed ts。CLI 重读应用库审计行＋catalog 复核版本与 ts，不信任 --cutoff 传入时刻（源一须与审计 confirmed ts 相符；C5A-S012）。
- 源二 ops_host_record（少数手工升级席；组长 15:27:06Z 裁定本轮以 Hub 驱动为主、手工为少数）：🔴 Hub 库不持久版本切换时刻，证据——session_endpoint 单行覆盖（version/last_seen_at/conn_seq 均无历史；last_seen_at 被 runSessionTouch 与 ping/pong scheduleTouch 持续刷新，hub.go:1192-1206、TouchSessionEndpoint sqlite.go:3838；conn_seq 只计数不带时刻，sqlite.go:3822、hub.go:1224）；SQLite 迁移系列（0001～0077）无连接历史表；np_agent.last_source_at（PG 0103）仅末次、无版本、限 selfhost 活跃席（identity/agent_connection.go:26、agent_ws.go:106-114 注册回调）；session_capabilities.helper_version（helper app.py:783）Hub Go 代码零消费（rg helper_version internal/ 0 命中）；np_session 是 Console 登录态（PG 0100/0104、identity/pgstore.go:492）非 helper 连接。⇒ 该时刻无法单从 Hub 库重建。取法：宿主 launcher 捕获的 helper stdout 每连接一行「[sessionHelper] connected self=席地址 version=版本」（app.py:827，WS 握手成功即打）；运维取包替换后首条 version=0.2.3.41 行的时刻＝helper 自观测的升级后首次连接时刻，逐席提供并记 source='ops_host_record'。Hub 侧仍过甲层资格门＋过去时刻＋席存在校验；时刻本身的真实性由运维记录背书（审计留 operator），Hub 无法独立复核——此为对「由运维从 Hub 读」的时刻部分偏差，PM05 组长 15:27:06Z 已裁甲：认可此偏差（运维背书＋审计留痕）；乙（版本切换观测表）本片不做。
- 丙（可选加固；PM05 已裁甲、此观测表〔即 proposal PM05 选项乙〕本片不做，留后续轮次若另令再并入）：注册时版本切换观测表 session_version_transition(key_id,session_name,prev_version,version,conn_seq,observed_at)，仅当上报版本≠库内版本且均非空时写一行，observed_at＝注册时间＝首次上报新版本的连接时刻；此后各轮升级读法＝SELECT MIN(observed_at) WHERE version='0.2.3.41'（按席）。时序约束：本片随 r62 部署，晚于本轮 .41 升级（r61）⇒本轮切换观测不到，仍须源一／源二回填；丙只惠及后续轮次。回退安全（旧二进制不识新表、零消费）。若并入则加 G14／K9（删切换写⇒读法空⇒格红）。
- 拒绝的代理读法（均不满足「首次 .41 连接时刻」语义）：last_seen_at（持续 touch，非连接时刻）；升级时轮询 version 翻转＋last_seen_at（touch 粒度近似、事后不可重建）；np_agent.last_source_at（末次覆盖、无版本绑定）；capabilities.helper_version（不落盘）；升级后最早 processed 投递时刻（闲席无投递、且是处理时刻非连接时刻）。

provenance 落审计不落新列：apply 审计 detail 逐席｛cutoff，source，endpoint_version，job_id（源一）｝；行上 archive_cutoff＋archive_batch 已可回查批次审计，不加第六列。dry-run 输出逐席 endpoint_version＋cutoff＋source，供运维核对后再 apply。

## 5 状态栏扣减（C5A-003，PM02）

事实：状态栏 inboxLagStat／inboxUnknownDetails（renderer-canary-sse.html:1229-1230）的 unknown 计数来自 helper 自报 inbox-progress/v1 的 dispatch_unknown_count（inbox_lag.go inboxLagSample），Hub 只缓存转发（inboxLagForClient）；helper 本地行不在本片修改⇒自报原值仍含归档件。故 Hub 转发时调整：
- 取该席归档 ID 集（部分索引查询，缓存于 sessionClient，归档 apply 后失效）；
- adjusted_unknown＝max(0，reported_unknown－|归档∩上报 deliveries map 中 stage=unknown 的 ID|)；
- 转发 map 过滤归档 ID（或改标 archived，逐件查询 deliveryStatusForSender 对归档件返回 phase='archived'）。

披露：helper map 上限 256（validInboxSample），截断时交集为下界⇒扣减可能不完全、残余显示如实披露（每席 unknown 通常远小于 256，978 为全平台合计）。PM02 组长 15:08:40Z 接受：256 截断为下界、可能残余显示，接受并披露；helper 侧归档不做。渲染器明细列表由 waitingDeliveries 事件驱动（isUnknownDelivery :1914），归档件经 §6 回放改写与看门狗 untrack 不再入列；aggregate 行「helper 上报 M 条」用调整后 M。

## 6 回放与刷新稳定（C5A-005）

投递事件经 publishDeliveryUpdateWithMetadata（terminal.go:987）→publishSessionEvent→retainEventLocked（event_ring.go）入环形缓冲与留存；晚订阅回放 eventRing（subscribeSessionEvents），断线按 from-seq 重放留存事件。归档件旧 unknown 事件若在回放窗内，原样重放会让渲染器重新 unknown 跟踪。

做法（Hub 侧权威，单一事实源）：回放出口对 delivery_update 事件按 observed_delivery_id 查归档集，命中即改写为终态 archived 投影——delivery_stage='archived'、清除 reason（model_admission_unknown／unconfirmed_retryable）、delivery_status='archived'、cancellable=false。旧渲染器兼容：reason 清空⇒isUnknownDelivery=false⇒不入 unknown 列表、无重试（旧 View 不认 archived 标签但显示为普通终态更新，不崩）。新渲染器：stage/status='archived' 映射标签「历史·未送达（已归档）」中性卡（无重试按钮）；isUnknownDelivery 显式排除 archived；看门狗逐件查询收 archived 即 untrack（实现期核 waitingDeliveries 看门狗对终态结果的处理路径）。

实时面零改动：dead 不在 publishDeliveryUpdate 状态 allowlist（hub.go:4832），归档件无新实时事件；失败看板 publishFailureDockEvent 仅转移触发，归档不调用。精确回放触点（retainEventLocked／from-seq 重放函数）实现期定位（假设 A3），判据＝浏览器格「刷新／重连后归档件非 unknown、标签正确」＋刀「删改写⇒该格红」。

## 7 回退（C5A-006）

旧二进制（含 5248e813 及更早）在迁移后 schema：显式列扫描忽略新列✓；dead 全终态表排除⇒不 claim／不重投／不续租／不覆盖✓；last_error 不在通知 allowlist（含 r63 N-6 分类表不通知类，§2 N1）⇒零通知✓；ACK dead 守卫拒绝（archived_pre_upgrade 非合法 FailureReason）✓；重试资格仅 admission_unknown⇒归档件无重试✓。显示降级：旧 Hub 无 §5 扣减与 §6 改写⇒状态栏恢复 helper 未扣减自报、回放旧 unknown 事件原样⇒归档件可能再现 unknown 显示；但不重投、不通知、不崩，约束满足，如实披露（PM02 组长 15:08:40Z 已接受——如实写进回退手册；helper 侧归档不做）。DB 级回退（备份恢复）会抹去归档标记与 dead 终态⇒恢复旧停滞态，属备份恢复语义，披露。

## 8 测试与刀（实现期）

格：G1 dry-run 逐席清单计数＋边界（created_at＝cutoff 不归档）；G2 apply 精确范围＋标记列＋archived_from 原态＋行保留；G3 幂等重跑 0 行＋审计；G4 截止后行不动；G5 范围外状态不动；G6 零通知（Expire／Sweep／追溯扫描窗覆盖 apply 时刻）＋零 claim；G7 状态栏扣减＋map 过滤＋逐件 archived phase；G8 浏览器：刷新／重连后归档件非 unknown、标签「历史·未送达（已归档）」、无重试；G9 --operator 缺失／空拒绝（usage 错误）＋合规 apply 审计含 operator；G10 expected_total 不符中止＋逐席 cutoff 隔离＋输入校验 fail-closed；G11 旧 SQL 兼容（基线 claim／expire／sweep／ACK／release／cancel 原语句对归档行零变更零错误）；G12 迁移幂等＋账本＋数据行零变更；G13 升级资格门＋来源复核（endpoint version＝.39／空⇒该席拒绝零变更；源一 cutoff 与审计 ts／catalog 版本不符⇒拒绝；合规 apply 审计含逐席 cutoff／source／endpoint_version）。G14（版本切换观测写＋读法：注册版本变化写一行、MIN(observed_at) 读法正确、同版本重连不写）本片不执行——PM05 裁甲、观测表不做（后续轮次若并入再启用）。G15 N-6 不通知类钉值（DeliveryFailureReasonAllowed("archived_pre_upgrade")==false；归档件经 Expire／Sweep／追溯／N-6 通知路径零通知入队；N-6 合入后扩其分类表／outbox，r63 集成门项）——组长 N1 必补格。C5-C1 永久格（TestDeliveryArchiveCutoffNanosecondPrecision／TimeOrderingAndBatchLimit／MalformedTimestampFailClosed）：整秒对小数秒双向、省尾零、严格相等（等于 cutoff 不归档）、相差 1ns 两侧，候选与 apply 各测、不归档行整行不变；真实时间序排序＋同刻 id 平局＋分批按时间序取首；不可解析 created_at fail-closed 不归档。断言签名 C5_CUTOFF_LEXICAL_CANDIDATE／C5_CUTOFF_LEXICAL_APPLY。

刀（每把编译 0／业务红／还原绿）：K1 删 created_at＜cutoff 范围条件 ⇒ G1／G4 红（派单必核）；K2 删 state IN 范围 ⇒ G5 红；K3 删状态栏交集扣减 ⇒ G7 红；K4 删回放出口改写 ⇒ G8 红；K5 归档改置 queued ⇒ G6／G11 claim 红；K6 last_error 改 'delivery_expired'（入 allowlist）⇒ G6 追溯通知红；K7 删 --operator 必填校验 ⇒ G9 红；K8 删升级资格门（version 校验）⇒ G13 红（未升级席被归档）。K9（删版本切换写 ⇒ G14 红）本片不执行（观测表不做，PM05 裁甲）。K10 把 archived_pre_upgrade 加入 DeliveryFailureReasonAllowed allowlist ⇒ G15 红（N-6 误含该 reason 即红，组长 N1 必补）。K13（C5-C1）把共享判定函数改回 TEXT 字符串比较 ⇒ C5-C1 永久格业务红（编译 0／原 SHA 还原绿）。

门（按派单与集成令口径）：m8 全包 -count=1 落文件（Z-3 三格白名单照旧）、全量浏览器 runner（不选格）、run-build-tests、openspec strict、focused race、迁移账本；负载限额按组长令。性能：归档一次性分批事务；inbox_lag 调整每转发一次索引查询（缓存归档集）；回放改写仅解析回放窗内 delivery_update⇒有界，热路径 claim／send 零改动。

## 9 披露与裁定（PM01～PM05 全部已裁）

- 状态栏 unknown 为 helper 自报，本片不改 helper；扣减为 Hub 投影调整，map 256 截断时为下界（PM02 组长 15:08:40Z 接受）。
- 回退显示降级（状态栏可能再现 unknown 显示）PM02 组长 15:08:40Z 已接受，如实写进回退手册；helper 侧归档不做。
- 载体 dead＋标记列 PM01 组长 15:08:40Z 认可；N1 必补已落（§2：archived_pre_upgrade 属不通知类＋N-6 分类表对接说明＋G15／K10 误含红格，组长转 togpt60 落实现）。
- 回放触点实现期精确定位（A3）；PM03 应用库 0078 组长确认（history 库 0078_history_provenance 另系列，§3 辨库）；PM04 组长改裁 CLI 为主（workpulse delivery-archive，§4），Console 面板留后续片。
- 本片不动现网数据：设计期只读；归档执行须运维在实现冻结、部署后按席 cutoff 操作，不在本单执行。
- cutoff 读法（§4.1）：资格门 session_endpoint.version 为 Hub 持久精确读；时刻部分——Hub 驱动升级有审计 confirmed ts（略晚于连接建立、秒级差、30min 外沿，方向与界如实披露）；手工升级 Hub 库无版本切换时刻持久记录（单行覆盖、无连接历史，证据列 §4.1），本轮时刻取宿主 launcher 连接日志、运维背书，PM05 组长 15:27:06Z 已裁甲（本轮 Hub 驱动为主取源一 confirmed ts 服务端复核、少数手工席源二偏差认可）；观测表本片不做（只惠及后续轮次，本片部署晚于本轮升级）。helper 版本自报坐标以现网 0.2.3.39 包为锚（不在本仓），实现期按部署包复核。
- PM05（cutoff 时刻来源，§4.1）组长 2026-11-19T15:27:06Z 裁定：甲。本轮各席经业主在 Console 点升级，属 Hub 驱动，cutoff 取 helper_update_confirmed 审计时刻（服务端复核，源一为主轨）；少数手工升级席取宿主 launcher 日志首条 0.2.3.41 行，运维背书＋审计留痕，此偏差组长认可（源二）；乙（版本切换观测表）本片不做。PM01～PM05 至此全部已裁，待组长单独冻结本片定实现期限。
