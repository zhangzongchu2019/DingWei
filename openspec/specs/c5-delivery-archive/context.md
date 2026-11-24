# r63归档能力上下文

发布源：eb1d47a6b79e6ab2f8775e26a18855d411e68fc3，0.2.3.43。2026-11-23按方案甲把 `c5-delivery-archive` 的全勾任务归档为 `openspec/changes/archive/2026-11-23-c5-delivery-archive`，未改产品。归档只同步已冻结规格，不替代功能/生产验收；逐任务证据和未完成事项见 docs/reviews/r63-closeout-20261123/REPORT.md 与 MANIFEST.json，发布与G2依据为rulings补154。

现实现：internal/store/session_delivery_archive.go、cmd/workpulse/delivery_archive_cli.go、internal/m8/delivery_archive.go 与renderer。应用库0082，history库编号独立。r63 遗留缺陷：dry-run 在 Migrate 之后分支；本分支 r64a 改为严格只读预览且仅 apply 迁移；生产尚未执行归档，不声称已有生产apply读数。

## 原冻结最小基线（历史，不冒称当前实现）

# 上下文

冻结基线 r62 集成第一段 5248e813a11443f1f0a2948508337fd1e6ee5eec。Hub 投递权威在 SQLite session_delivery（internal/store/migrations/0027_session_delivery.sql 建表，state TEXT 无 CHECK；0065 ack v2 扩列；最新 0077_outbound_intent.sql，schema_migrations 账本）。状态机 internal/store/session_delivery_ack.go：delivered→injected→processed，admission_unknown 由 delivered 落入（:128-144）；终态 processed／dead／cancelled／legacy_received。消费方审计（design §1 表）：ClaimSessionDelivery（sqlite.go:2337，正向表 queued/sent/delivered）、ExpireSessionDeliveries（sqlite.go:2200，负向终态表＋NOT(ack_protocol=2 ∧ 三态) 保护＋到期发通知）、ReleaseSessionDeliveryLeases（:2489）、Cancel/ConfirmCancelled（:2509/:2524）、UpdateSessionDeliveryBusy 负向表（:2473）、SweepSessionDeliveryFailures（failure_notice.go:208，COALESCE(ack_protocol,0)<>2＋负向表）、追溯通知扫描（failure_notice.go:220，state=dead ∧ last_error∈allowlist）、ShutdownSnapshot（shutdown.go:10，GROUP BY state）。列扫描显式 21 列（sqlite.go:2196 sessionDeliveryColumns）。

状态栏：View renderer-canary-sse.html inboxLagStat／inboxUnknownDetails（:1229-1230），数据源 helper 自报 inbox-progress/v1（internal/m8/inbox_lag.go inboxLagSample.dispatch_unknown_count＋deliveries map≤256），Hub inboxLagForClient 转发；逐件查询 deliveryStatusForSender（inbox_lag.go）。unknown 明细由渲染器 waitingDeliveries 事件驱动（isUnknownDelivery :1914 认 reason=model_admission_unknown／unconfirmed_retryable）。投递事件经 publishDeliveryUpdateWithMetadata（terminal.go:987）→publishSessionEvent→retainEventLocked（event_ring.go）入环形缓冲与留存，晚订阅／断线 from-seq 回放。重试资格 view_retry_v2.go:121 仅 admission_unknown＋model_admission_unknown＋protocol2＋driver。Console 角色门 RequireConsolePlatformAction（console_platform.go:52，须先 RequireConsolePrincipal；management／owner 两个角色，新平台角色由 newplat_console.go 身份用户类型推出）。

需求来源见 proposal.md（派单 14:20:16Z、rulings ㊿-补139② cc2179ae、C5 定因 9f626605）。本能力首次变更，本文件即最小基线。

升级资格与 cutoff 读法基线（组长 2026-11-19T14:44:07Z 确认信，design §4.1）：session_endpoint.version（SQLite 0028）由每次活跃注册从已认证连接 version 查询参数写入（hub.go:1052／agent_ws.go:102 取参，hub.go:1167→1599 注册，UpsertSessionEndpoint sqlite.go:3789、version 规则 :3807 active=1 覆盖／active=0 保留），helper 两路径均自报（现网 0.2.3.39 包 config.py:110、enroll.py:498，包不在本仓）。Hub 驱动升级留 audit_log action='helper_update_confirmed'（detail JSON 在 target 列，WriteAudit sqlite.go:3646；守卫 helper_update.go:487-505 强制重启后新连接＋版本相符，审计 :518；catalog app_config 反查版本）。手工升级无版本切换时刻持久记录：session_endpoint 单行覆盖（last_seen_at 持续 touch sqlite.go:3838、conn_seq 无时刻 :3822）、SQLite 无连接历史表、np_agent.last_source_at 仅末次无版本（PG 0103、identity/agent_connection.go:26）、capabilities.helper_version Hub 零消费、np_session 为 Console 登录态（pgstore.go:492）；时刻取宿主 launcher 捕获的 helper 每连接日志行（app.py:827）首条 .41。PM05 组长 15:27:06Z 裁甲：本轮各席经业主在 Console 点升级属 Hub 驱动，cutoff 取源一 confirmed 审计 ts（服务端复核）为主轨；源二仅少数手工升级席，运维背书＋审计留痕，偏差认可；版本切换观测表本片不做。

初审裁定基线（组长 2026-11-19T15:08:40Z，design §2／§3／§4）：PM04 CLI 先例 workpulse helper-update-register（cmd/workpulse/helper_update_cli.go：--operator 必填 :29、config.LoadBootstrap→store.OpenSQLite(bs.DBPath)→db.Migrate→m8.New(db, ConsoleAuthMode{})→hub 方法；分发 main.go:87-88、usage :91）；OpenSQLite（sqlite.go:61/72）WAL＋busy_timeout(5000)＋synchronous NORMAL＋单写者纪律 :85⇒CLI 与运行中 Hub 共存、busy 等待内置。PM03 双库：应用库 internal/store/migrations/（go:embed sqlite.go:31、账本 schema_migrations sqlite.go:176/433、0077 锚 outbound_intent_test.go:99/105、migration_ledger_test.go 重启幂等）；history 库 internal/store/history_migrations/（go:embed session_history.go:32、账本 session_history_migrations :155/171/186、已有 0078_history_provenance.sql、session_history_provenance_test.go）——不同库不同账本同号不冲突。N1 不通知类钩子 model.DeliveryFailureReasonAllowed（internal/model/failure_notice.go:16-22，allowlist 不含 archived_pre_upgrade）；r63 N-6 设计冻结 9cae701d＝togpt60lunazzc/r62-n6-design（基 main 206d41b2，不在本片基线；只读 fetch 核其 design.md「终态路径分类」原则「新增 dead/failed reason 必须先进表，默认不通知」、N6-001/002 精确 ACK 资格），对接说明组长转 togpt60；G15 本片先钉现有 allowlist，N-6 合入后扩（r63 集成门项）。

## r64a 修复位置
S-R64A-FIX：internal/m8/reply_to_origin.go 传冻结身份；cmd/workpulse/delivery_archive_cli.go 使用 internal/store/sqlite.go 的 OpenSQLiteZeroWrite，独立 CLI 子进程只读 WAL/SHM，缺库或不可读元数据拒绝、不迁移。变更与验收见 openspec/changes/r64a-reply-identity-archive-readonly。

## r64a结项同步（2026-11-24）

当前Hub发布源81b52f2f（0.2.3.44）已含严格零写dry-run修复；C5A-008并入，见cmd/workpulse/delivery_archive_cli.go、internal/store/sqlite.go OpenSQLiteZeroWrite及独立CLI物理元数据测试。默认预览不迁移，--apply才走迁移/写事务。docs/reviews/r64a-fix-20261123/REPORT.md记录撤修与PG整包；prodops 270b8d80的raw/dry-run.log记录现网只读预览前后DB/WAL/SHM不变，不等于生产apply已执行。
