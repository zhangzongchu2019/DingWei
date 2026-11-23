# Tasks

- [x] T-01 Hub SQLite dead 写点逐项对照分类表：ACK terminal (`session_unavailable`/协商 queue_full)、expiry (`delivery_expired`)、capability pending (`delivery_capability_unconfirmed_expired`/`delivery_ack_unsupported`)、retry exhaustion、explicit dead reason、sub-agent rollback (`sub_agent_ended`)；只有精确已知 terminal reason 走通知路径，裸 legacy `last_error` 不扩大资格。C5 `archived_pre_upgrade` 明列不通知；extseat PG dead 路径由 C 切片核。
- [x] T-02 冻结 Hub/PG 本地 outbox 字段、唯一键和终态事务边界；跨库按 Hub→PG 与 PG→Hub 两方向定义对端幂等 durable receipt，不能将 SQLite 与 PG 写成同一事务。
- [x] T-03 冻结发信方身份解析：内部 Agent、Console/View、Feishu/source seat 与外部 MCP seat 分路；extseat 的 dead 阶段与 sender inbox 所在库不同时必须经 durable bridge，无稳定身份时 fail closed。
- [x] T-04 设计 View notice event、N-3 History Append 重试、弹层关闭与跨刷新去重，并确保原 delivery update 不被复制或覆盖。
- [x] T-05 设计 extseat PostgreSQL 的本地 dead＋本库 notice 或 bridge outbox 原子路径；按 sender inbox 所在库选择本地 notice 或跨库 receipt，不跨 PG/SQLite 声称原子提交。
- [x] T-06 补全 reason 矩阵、通知固定文案、ACK v1/ACK v2/legacy helper/安全 notice consumer/外部 seat 兼容表、回环和回退条款；不得用 ACK v1 raw queue_full reason 绕过 N-1b 协商门。
- [x] T-07 对本 change 执行 OpenSpec 1.16.0 `openspec validate r62-n6-failure-notice --strict`；初稿 2026-11-18 UTC 与本次补正 2026-11-19T04:42Z 均 rc=0，输出：`Change 'r62-n6-failure-notice' is valid`。
- [x] T-08 coder56 对设计与终态 reason 穷尽表独立复核；未获实现派单前不改产品代码。
- [x] Review R1：区分外部→内部投影前 PG outbox dead、内部→外部 extseat inbox dead，以及投影后 Hub SQLite dead；分别定义本库 outbox、对端 idempotency receipt 与仅在 receipt 后本地确认。
- [x] Review R2：提供仅按有效稳定 token/seat/principal 读取自身 system notice 的独立面；失效 AG 不重建，seat/token/principal 撤销时不转投同名 seat；对齐 EXTSEAT-AMEND `eb194143` 的显式绑定与无受理不发通知。
- [x] Review R2-58：限定失效 AG 对业务授权的影响范围；保留有效普通组的新 Send，同时禁止旧显式 AG 绑定 delivery 借普通组重授权或改路由。
- [x] Review R3：仅显式协商 `failure_notice_v1` 的新 helper 可进入专用 consumer；旧 helper 不投普通 CLI input。外部 MCP client 的本地 LLM 行为不声称由服务端控制。
- [x] Review R3-58：内部 notices 使用普通 `session_delivery` 外的隔离 durable queue；旧 Claim/drain 不可见；增加旧 Hub/旧 helper adapter 调用 0 与前滚按同 ID 恰补收一次的回退格。
- [x] Review D1：queue_full “未提交”通知资格仍要求 N-1b 双向协商与 ACK v2 受限边界；legacy raw reason/last_error 不扩大 allowlist。
- [x] R63-C5：归档旧信 `dead/archived_pre_upgrade` 不进入 N-6 通知 allowlist；持久终态回归覆盖该 reason，加入通知 allowlist 的变异必须在业务断言处失败。
- [x] Slice A: SQLite migration 0078 adds isolated `hub_failure_notice_outbox`; exact `failed/session_unavailable` ACK writes the notice in the same transaction as `dead`, stable notice ID deduplicates, and ordinary `session_delivery` Claim/drain remains unable to read it.
- [x] Slice A C5 guard: archived reason regression red under allowlist-inclusion mutation.
- [x] Slice B: SQLite migration 0079 creates an isolated, restart-safe History projection state table; existing notice IDs are backfilled idempotently, and new state is inserted with each N-6 notice.
- [x] Slice B History projection: bounded leased retries use stable-ID `AppendIdempotent`; a History gap is logged with a fixed error class, and the live event is published only after durable History append.
- [x] Slice B View notice: fixed notice renders in the Activity dock with a closable non-modal alert; owner/session/notice-ID dismissal survives History replay and cross-tab refresh without duplicate prompts.
- [x] Slice B regression: real SQLite + History DB covers append failure, retry, lease reclaim/crash window, fixed payload, and no duplicate row; renderer regression covers close, duplicate live event, refresh/history replay, and positive delivery-ID exclusion.
- [x] Slice A F1: resolve a subagent sender from the persisted, validated source-delivery route; preserve its root/node/generation identity in the isolated notice route record; fail closed if the persisted binding is absent or inconsistent. Regression covers dead-to-notice, duplicate ACK, and same-name endpoint collision.
- [x] REWORK A-2: distinguish a child source from a child target using the authenticated `From` route; a root sender routed to a child target still receives exactly one notice, while child-source binding checks remain fail-closed. Regression: `TestN6RootSenderToChildTargetStillGetsNotice` (rc=0 at b2a98e0f).
- [x] REWORK B-3: start the History projector only after `wireNewPlatform` completes identity-mode wiring. Regression: `TestN6ProjectorStartsAfterIdentityWiring` (rc=0 at b2a98e0f).
- [x] REWORK B-4: snapshot the authenticated stable source Agent ID on the durable delivery and carry it into the notice outbox; revoked/missing original identity stays pending and cannot bind to same-name re-enrollment. Regressions: `TestRouteToSessionPersistsAuthenticatedSenderAgentID`, `TestN6PendingRootNoticeKeepsOriginalIdentityAfterSameNameReenrollment`, and `TestN6LegacyRootNoticeWithoutStableIdentityFailsClosed` (rc=0 at b2a98e0f).
- [x] Final implementation gates at product source `c60e0eaa5364e379350b679fb1526bc70e7e35e2`: canonical via `./build.sh --test-only` rc=0 (532.748s); PG strict `./internal/store -count=3` rc=0 (272.068s); PG strict `./cmd/workpulse -count=1` rc=0 (226.055s); PG strict `./internal/store/... -count=3` rc=0. Initial serial m8 Z-3 rounds rc `0/0/0/0/1`; fifth-round failure was `TestNewSessionNameNotifiesFeishuOnceAndReconnectFlappingStaySilent`, `hub_test.go:3741`, SQLite `interrupted (9)`. Follow-up: targeted `-count=30` was c60 30/0 PASS/FAIL, while corrected merge-base `444643076f5933c4657535f8b5f0e2511c16b4e4` was 28/2; both failures were the same SQLite interruption. The test file and directly exercised `HandleSessionWS` and `SQLite.ListSessionEndpoints` functions are unchanged between these anchors. Independent full-package m8 rounds 6 and 7 on c60 both rc=0 (PASS=1657, FAIL=0, SKIP=45 each; 268.740s and 266.602s). JSONL evidence and SHA-256 are in `/tmp/n6-gates-c60e0eaa` and `/tmp/n6-m8-reruns`; no standalone retry replaced a full round. This follow-up records an intermittent baseline failure and leaves final freeze disposition to the lead. `HUB_TEST_PG_STRICT=1`, Go 1.22.2, user `dev`.

## 交接记录

- 2026-11-18 · togpt60lunazzc.zzc · 建立于 main `206d41b26dab646c0e50a111eed5a45ccf7c72f6`。完成：终态分类、通知与 View 提示、N-2/N-3 时间线、helper/外部 Agent 兼容、防回环、回归/变异、回退与估算；strict valid（OpenSpec 1.16.0，rc=0）。待 coder56 独立复核及实现前 sender route 核验；本分支仅设计，不含产品代码。
- 2026-11-19 · rework · 修订 R1 双向 PG/SQLite outbox-confirm 链、R2 失效 AG 下受限 system notice fetch 与 EXTSEAT-AMEND 显式绑定、R3 safe helper consumer 双向协商及外部 client LLM 保证边界，并加 D1 legacy raw queue_full 防绕过场景；只改 openspec，OpenSpec 1.16.0 strict rc=0，待 coder56 复核。
- 2026-11-19 · 第二轮 REWORK · 限定失效 AG 仅阻断无其它授权的原绑定；有效普通组的新 Send 可用，已受理显式 AG 旧件不得改路由。内部 notice 改为普通 `session_delivery` 外的独立队列；补旧 Hub＋旧 helper adapter=0、前滚按同 ID 恰补收一次的场景。只改 openspec；OpenSpec 1.16.0 strict 输出 `Change 'r62-n6-failure-notice' is valid`（rc=0），`git diff --check` 通过。
- 2026-11-20 · togpt60lunazzc.zzc · REWORK 4E78 修复核对：确认 A-2/B-3/B-4 的实现已在分支提交 7105e2f5，回归覆盖提交 c111629b 与 b2a98e0f；本会话针对性运行 A-2 测试 rc=0、B-3/B-4 四测 rc=0。当前检查点记录为 b2a98e0f；全量 canonical、store count3、cmd/workpulse、m8 五轮尚待在最终冻结 tip 串行完成。下一步运行并记录全量门，门通过后冻结并报远端坐标。
- 2026-11-20 · togpt60lunazzc.zzc · 在产品源 c60e0eaa 完成全门：canonical/store count3/cmd-workpulse 均 rc=0；m8 Z-3 五轮四轮 rc=0，第五轮唯一中断为既有允许格 `TestNewSessionNameNotifiesFeishuOnceAndReconnectFlappingStaySilent` 的 `interrupted (9)`，符合 4/5 窄例外，不做择优或单测覆盖。原始日志位于 `/tmp/n6-gates-c60e0eaa`。A-2/B-3/B-4 定向回归均 rc=0。helper PID 1/7/8 均未含 `SH_SESSION_FULL`、`SH_SUB_AGENTS_V1`。下一步提交本交接记录，报告测试源锚、日志和远端坐标；N-4 仍排在 N-6 后。
- 2026-11-20 · togpt60lunazzc.zzc · Z-3 中断复核登记：按组长校正使用 N-6 与 main 的 merge-base `444643076f5933c4657535f8b5f0e2511c16b4e4`，不再把含 N-6 前序提交的 `2937a500` 当基线。指定用例 30 次在 c60 为 30 PASS/0 FAIL、在 merge-base 为 28 PASS/2 FAIL；两次基线红均是 `hub_test.go:3741 interrupted (9)`。原五轮第 5 轮 c60 亦仅此同一中断；全包第 6、7 轮 c60 分别 rc=0。错误是 SQLite interruption，不是等待超时或 got/want 断言。`hub_test.go` 测试与 `HandleSessionWS`、`SQLite.ListSessionEndpoints` 函数体在两锚一致；原始输出摘录已经 send.py 回传组长。保留此前 2937a500 对照为过期基线读数，不与新对照混算；最终冻结由组长裁定。


## r63清账交接（2026-11-23）

- 执行者coder56solzzc.zzc，发布源 eb1d47a6b79e6ab2f8775e26a18855d411e68fc3；当前清账commit以本分支Git为准，不自引用。
- 完成：逐项核对本文件勾选与源对象，原已勾项保持原完成层次；本次补勾 T-08。证据：docs/reviews/r62-n6-design-coder56/REPORT-3-9cae701d.md @ 132e723fc53a0a0b2d5037d07552614fe6c142f1；docs/reviews/r63-n6-impl/B6/REPORT.md @ eb1d47a6b79e6ab2f8775e26a18855d411e68fc3；docs/reviews/r63-integration-20261120/REPORT.md @ 765a18bcc79caa8ee26081a86257796ccc310f3d。
- 阻塞／未完成：本变更原任务已全勾；不把归档当作新功能独立验收。
- 后续发现：reply_to_origin漏带稳定源身份应入r64缺陷，见本轮报告N6评估；T-08为设计独立复核本身，132e723f已完成，不把后续缺陷倒写为该复核从未发生。设计中的广义bridge/安全consumer等条目保留原完成层次，归档不声称每一设计能力全已部署。
- 下一步：按runbook归档并同步主规格Purpose/context；组长做main/镜像后续步骤。
