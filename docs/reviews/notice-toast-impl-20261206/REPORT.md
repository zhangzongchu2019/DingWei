# S-NOTICE-TOAST 全单实现交件报告（项5 方向甲＋项1～3／4／6）

> 🔴 **更正（2026-12-06T11:0xZ，组长澄清信 dw-dlv_94d832b5cd9043664812b2d51b17c735）**：本报告原题与授权锚中「07:0xZ 范围收窄令（仅项5；项1～3 与项4／6 另单）」**无收件出处**——只读核本地 delivery_inbox，12-06 自 06:13:20Z 修法裁定甲信（dw-dlv_00e57ef18399adc40b7de6a97a6d3d8c）至 10:53Z 澄清信之间零收件；该「收窄令」系本席上一班交接笔记与设计件 §12.15 的自写错误记录（疑似误读 05:32Z 定谳信「NULL 缺陷单独立项」），组长确认从未发过。已回信报明（request_id 336a05b1f35142e8b83e17191ab01202）。**现行口径＝全单**：项1～3（N-6 横幅改 15 秒气泡、同轮合并、看板留 B 类记录）＋项4（未确认条目移右侧边栏）＋项5（本报告已交部分）＋项6（消失规则写明），同一实现分支续做，期限 2026-12-08T18:00Z 不变。下文「仅项5」「另单」字样一律按本更正读；项5 实现与门读数本身不受影响。另：修法裁定甲信实际收件时刻为 06:13:20Z（原记「06:5xZ」亦误）。

- 席位：qwen38mvb4.zzc；组长：opus50tc2k.zzc。
- 分支：`qwen38mvb4/notice-toast-impl-20261206`；基线＝r72 产品 SOURCE `a73d2715c010f4ae8b0df18314b7e9773056bfa1`。
- 授权锚：组长 2026-12-06T06:13:20Z 修法裁定甲（dw-dlv_00e57ef18399adc40b7de6a97a6d3d8c；Hub 加性三字段核准、四刀、门同原令；无需回执）。原记「07:0xZ 范围收窄」无出处，见顶部更正；全单口径按组长 10:53Z 澄清信。
- 期限：2026-12-08T18:00Z。设计件：`qwen38mvb4/notice-toast-20261206` `docs/design/notice-toast-20261206/LOCALIZATION-AND-PLAN.md` §12.15（docs tip d8bfb68a1）。
- OpenSpec 变更：`openspec/changes/view-delivery-terminal-reconciliation/`（INB-002 MODIFIED＋VUX-010 ADDED）。

## 1. 根因（定谳，详见 ROOTCAUSE-AND-FIX-PLAN.md）

delivery_update 终态事件只走事件环（eventRing，不入 SessionHistory）。View 等待条仅由实时／重放的 SSE 终态事件摘除；发布丢弃（B1）或环旋转＋重连溢出（B2）后，overflow 只补消息历史（turn_processed 不在历史），等待条永久显示「可能已送达，但尚未确认目标是否接收」＋转圈。既有 admitted-reconciliation 为手动只读诊断，不收尾。例1 dw-dlv_3d872a1b66017b7dffd2043da309568d：Hub processed／completed、ACK 全确认（组长只读实证），页面仍转圈。D（前端键不对称）已排除（新投递键对称、探针绿）。按共同根因修，不追溯 B1／B2 触发支（组长核准）。

## 2. 实现（产品三文件）

### 2.1 Hub 加性（commit 12aca9778）
- `internal/store/session_delivery_reconciliation.go`：行模型补 `AckProtocol int`／`ProcessingMode string`，Scan 赋值（SQL 已选这两列，turn_outcome 既有）。无 schema／迁移改动。
- `internal/m8/session_delivery_reconciliation.go`：item JSON 加性三字段 `turn_outcome`／`ack_protocol`／`processing_mode`（omitempty）；可选 `ids` 查询限定（重复或逗号分隔、去重上限 200；带 ids 只回本席这些 ID，不带 ids 全量＝旧行为逐字一致）。授权边界不变：仍 RequireConsoleAgent view＋逐席 keyID/sessionName 解析，只读、无正文。
- 旧客户端对照：契约测试内只解旧字段（delivery_id/state/turn_id）的解码格，忽略新字段不报错、旧字段不变（组长条件②）。

### 2.2 View 愈合（commit 644e4cbe4＋007b1ac22）
`view-service/renderer-canary-sse.html`：
- `maybeReconcileWaitingDeliveries()`：自动对账。节流 `NOTICE_RECONCILE_MIN_INTERVAL_MS=60000`，三触发源（1s 周期、eventSource.onopen 重连、handleReplayGap）共用同一节流；in-flight 防重入；无等待条或无会话身份不 fetch。单次只取等待条 ID：`NOTICE_RECONCILE_MAX_IDS=100`，≤100 全取、>100 轮转分页（offset 前进防饿死）。fetch 既有受权只读端点（same-origin、no-store）。
- `healWaitingDeliveriesFromReconciliation(payload)`：history＋current 行中，等待条对应 ID 且 Hub 终态（processed→turn_processed；dead/cancelled/failed/dropped/expired/archived 原样）者，合成 delivery_update 走 `handleIncomingEvent` 既有摘除／建卡路径。字段原样透传（ack_protocol/processing_mode/turn_outcome/turn_id/occurred_at）；缺 v2 证据由既有降级门（turn_processed 且 ackProtocol≠2 或 mode≠driver ⇒ legacy_injection_unknown）判未知，不伪造完成。非终态行保留等待条。message_id 取等待条原事件键（T-074 键口径）。
- 手动对账面板 `loadAdmittedReconciliation()` 读取同一 payload 时同样愈合（无额外 fetch）。
- 不改失败判定、投递、ACK、去重、版本门、provenance、迁移；无写请求、不自动重发。

### 2.3 契约测试与回归
- Go：`internal/m8/session_delivery_reconciliation_notice_toast_test.go` `TestSessionDeliveryReconciliationNoticeToastTerminalFieldsAndIDsFilter`——断言序：ids 限定（撤 ids 限定红在此）→ 跨席取不到（他席行同为完整 admitted/processed，席别限定是唯一排除因素；撤席别限定红在此）→ 全量三字段 → 旧客户端对照。
- 浏览器：`view-service/notice-toast-reconcile-regression.js` 7 格，双引擎注册 `notice_toast_reconcile_chromium`／`notice_toast_reconcile_webkit`（tools/run-browser-regressions.py，108→110 套）：
  1. NOTICE_TOAST_AUTO_HEAL_EXAMPLE1_CLASS（例1 类：自动对账收尾、完成卡、无转圈文案）
  2. NOTICE_TOAST_MANUAL_PANEL_HEAL（节流下手动面板愈合）
  3. NOTICE_TOAST_RECONCILE_FREQUENCY_GUARD（密集触发 60 秒窗口恰一次；过窗放行）
  4. NOTICE_TOAST_NON_TERMINAL_KEPT（injected 行保留等待条）
  5. NOTICE_TOAST_IDS_SCOPE（ids 恰为等待条 ID；payload 他 ID 不建条目/卡）
  6. NOTICE_TOAST_LEGACY_ROW_DOWNGRADE（缺 v2 证据不伪造完成）
  7. NOTICE_TOAST_IDS_CAP_ROTATION（150 条→单次恰 100、轮转覆盖其余）
- 愈合缺口探针 `notice-toast-healing-gap-probe.js`：修前 rc2 红 NOTICE_TOAST_HEALING_GAP（12c0d3fb0 证据）；修后 4 格绿（抑制自动路径＋等初始面板 fetch 落定，保证确定性）。

## 3. 撤修刀（四把，evidence/run-item5-knives.sh，读数 evidence/knife-*.log＋item5-knives-summary.txt）

| 刀 | 撤法 | 红（具名断言） | 恢复 |
| --- | --- | --- | --- |
| heal-off | 撤自动＋手动两处愈合调用 | 回归 NOTICE_TOAST_AUTO_HEAL_EXAMPLE1_CLASS＋NOTICE_TOAST_MANUAL_PANEL_HEAL（chromium rc2／webkit rc2）；探针 NOTICE_TOAST_HEALING_GAP rc2 | chromium rc0／探针 rc0 |
| freq-off | 撤 60 秒节流 | NOTICE_TOAST_RECONCILE_FREQUENCY_GUARD（chromium rc2／webkit rc2） | chromium rc0 |
| crossseat-off | store 查询撤 session_name 席别限定 | Go「cross-seat ID must not be fetchable」rc1 | rc0 |
| idsfilter-off | m8 撤 ids 限定跳过 | Go「ids filter wrong」rc1 | rc0 |

终轮 failures=0（2026-12-06T07:17:02Z，commit 007b1ac22 工作树；刀后恢复逐字核）。例1 类「收尾后仍转圈」由 heal-off 下 AUTO_HEAL 格覆盖（等待条永在＝转圈文案断言红）。

## 4. 门（evidence/run-item5-gates.sh，串行单 PG 链、每步前后 loadavg；读数 item5-gates.meta）

SOURCE=007b1ac22a9d9d7a93b8aa813ffa9dd2c6495d46；起跑 2026-12-06T07:19:43Z，loadavg 11.45（<16 安静）；df / 626G 可用（>100GB 下限）。

| 门 | 结果 | 读数 |
| --- | --- | --- |
| go build ./... | **rc0**（12s） | item5-build.log（空＝零输出） |
| go vet m8＋store | m8 rc1＝**O-VET-FEISHU-STICKY 既有观察**（红全在 feishu_sticky_modes_test.go／feishu_sticky_test.go unkeyed fields；本件对该两文件零差量 git diff a73d2715c..HEAD 空；r72 已登记 main 同现）；**store 单独 rc0** | item5-vet.log／item5-vet-store.log |
| internal/m8 整包 PG strict（GOMAXPROCS=2、-p 1、env -i、隔离 HOME/TMPDIR、HUB_TEST_PG_SKIP_OK=0） | **rc0**（1782.234s，07:20:00Z→07:49:48Z，起 11.38／收 11.84） | item5-pg-m8.log |
| internal/store 整包 PG strict（改动包加跑，同环境） | **rc0**（284.681s，07:49:48Z→07:54:41Z，起 11.84／收 12.94） | item5-pg-store.log |
| 浏览器双引擎全量 110 套（NODE_PATH pwrun、PW_WEBKIT_EXECUTABLE 审核包装器、GIO_EXTRA_MODULES、隔离 HOME 内嵌 PG 缓存链接） | 三轮全量：首跑 108/110（两红见 §4.1）；复跑1 109/110（唯一红 renderer_timeline_order，负载敏感，安静隔离 rc0，见 §4.2）；复跑2 109/110（唯一红 history_capacity_webkit＝r72 已登记负载敏感套，安静隔离 rc0，见 §4.2）。本件两套 notice_toast_reconcile 双引擎在复跑1／2 均 rc0 | item5-browser.log／.receipt（首跑）；item5-browser-rerun.log／.receipt（复跑1）；item5-browser-rerun2.log／.receipt（复跑2） |
| run-build-tests（隔离 venv、env -i、双 profile） | **rc0**（08:42:48Z→09:00:09Z，起 14.66／收 14.46）：BUILD_TESTS_OK helper_profiles=2 python=27 shell=2；helper claude **1618/1618 rc0**、codex **1618/1618 rc0**（库存 118，expected=actual）；Go canonical 段 m8 ok 124.619s | item5-canonical.log |
| OpenSpec 1.16.0 validate --all --strict | **rc0，106 passed／0 failed**（r72 105＋本变更 1；链内终跑 09:00:09Z） | item5-openspec.log |

既有具名观察（出红须具名＋main 对照，不作新红放行）：O-VET-FEISHU-STICKY、O-ADMISSION-WINDOW、O-DRC-BUDGET、O-USAGE-FALLBACK、O-M8-SESSIONDIAG-1S-LOAD、O-SELFUPDATE-HUNG-02S、O-INBOX-LAG-EXPIRY-CLOCK、O-IDENTITY-R31-LOAD-FLAKE、O-EXTSEAT-PG-DEADLOCK-LOAD、O-LITE-OAUTH-LOOPBACK-LOAD。

PG 整包读数为非 verbose 包级 ok 行（r72 fin3 先例同形）；HUB_TEST_PG_SKIP_OK=0 ⇒ 不容忍任何 PG 静默跳过，rc0 即零跳过。新增契约测试在整包内随包绿，另以 -run 精确名单独 -v 读数 rc0（knife-*-restore.log）。vet m8 既有红与本件无关（feishu_sticky 两文件对基线零差量）。

Go 门链（build／vet／PG 整包／canonical／openspec）跑于 SOURCE=007b1ac22；其后至最终 tip 1df4d1f70 的差异面仅 docs／evidence、internal/m8/testdata/notice_toast（.go.txt 刀注释＋run-repro.sh，不参与 go build／go test）与 view-service/notice-toast-reconcile-regression.js（浏览器 JS，由复跑1／2 在 1df4d1f70 覆盖）——Go 产品与测试文件零差量（git diff --name-only 007b1ac22..1df4d1f70 实核），故 Go 门读数对最终 tip 仍有效。

### 4.1 浏览器首跑两红处置

1. **notice_toast_reconcile_chromium rc2**＝本件新套 IDS_CAP_ROTATION 格夹具竞态（非产品红）：全量 runner 负载下 150 条发射耗时超 1 秒，1s 自动对账 tick 在恰 100 条时先发（≤100 全取分支把轮转 offset 归零），第二窗 slice(0,100) 不含 cap_149。修法（commit 1df4d1f70，只改测试）：发射期间抑制自动 tick，150 条齐后手动开节流窗触发首取，轮转断言确定性成立。修后隔离 chromium×3＋webkit 全 7 格绿。产品愈合逻辑零改动。
2. **history_capacity_webkit rc1**＝r72 已登记负载敏感套（r72 REPORT §4.3：waitForFunction 超时、单跑 rc0）。本次首跑红在 HCG_REAL_FAILURE_CARDS_DO_NOT_BLOCK_MANUAL_PAGING（4 秒手动翻页窗，canonical 门并行负载下超时）；本件对该套被测面（history-gap 卡／手动翻页）零改动，套内无等待条⇒自动对账不触发。**canonical 完成后安静隔离复跑 rc0（9 checks，loadavg 9.68 起）**＝hist-webkit-quiet-rerun.log，与 r72 先例同形（负载敏感、非新红）。

### 4.2 终轮刀与复跑

- 四刀终轮（最终套版本 1df4d1f70）：**failures=0**（09:06:23Z），各红在具名断言、恢复即绿；item5-knives-summary.txt 为终轮读数。
- 浏览器全量复跑1（110 套、修后格、安静 loadavg 11.56 起，SOURCE=1df4d1f70）：09:06:40Z→09:53:45Z，**109/110 套 rc0**（本件两套 notice_toast_reconcile 双引擎绿、history_capacity_webkit 绿）；唯一红 renderer_timeline_order rc1（checkCrossEpochTurnPairing「paired group must stay before the later queued card」，收时 loadavg 15.79）。该套首跑（07:54Z 轮）rc0 绿；本件对其被测面零改动（timeline 排序不涉等待条对账）。安静隔离复跑 rc0（loadavg 13.71）＝timeline-order-quiet-rerun.log。读数 item5-browser-rerun.log／.receipt。
- 浏览器全量复跑2（同 SOURCE=1df4d1f70、10:01:44Z→10:49:03Z、起 loadavg 11.59／收 8.72）：**109/110 套 rc0**；renderer_timeline_order 本轮 rc0（首跑亦绿）；本件两套双引擎 rc0。唯一红 **history_capacity_webkit rc1**，红格与首跑同形＝HCG_REAL_FAILURE_CARDS_DO_NOT_BLOCK_MANUAL_PAGING（4 秒手动翻页窗 AssertionError）。该套为 **r72 已登记负载敏感套**（r72 REPORT §4.3：全量负载下 waitForFunction／翻页窗超时、单跑 rc0，组长核收放行）；本件对其被测面零改动（history-gap 卡／手动翻页不涉等待条对账，套内无等待条⇒自动对账不触发）。复跑2 收齐后安静隔离复跑（10:50:23Z 收、起 loadavg 8.72）**rc0，9 checks**＝hist-webkit-quiet-rerun2.log（另有 canonical 期间安静隔离 rc0＝hist-webkit-quiet-rerun.log）。按 r72 先例作负载敏感处置，不作新红放行。
- 三轮全量综合：本件新增两套与全部产品相关套在修后两轮均绿；两轮各一红均为与本件零改动面的负载敏感套（renderer_timeline_order：首跑绿＋复跑2绿＋安静隔离绿；history_capacity_webkit：r72 登记＋两次安静隔离绿），逐名读数与原件俱在。

## 5. 范围与不做（按顶部更正读）

- 本报告覆盖**全单**：项5（§1～6，首次交件已收）＋项1～3／4／6（§7～10，本次续做，同一实现分支；组长 10:53Z 澄清信 dw-dlv_94d832b5）。方案见设计件 §8／§12.1／§12.3。
- 乙（Hub 持久终态补缺）／丙（发布韧性）＝后续硬化项 S-HUB-TERMINAL-EVENT-DURABILITY，本单不做。
- S-HELPER-NULL-ACK-BACKFILL 已登记（12-10T18:00Z），排在本单之后，未开工。
- 不并 main、不部署；版本位发布时统一分配。

## 6. 项5 交件坐标（首次交件，已核收）

- impl tip：证据尾提交即本件最终 tip（其后只 docs/evidence 追加）；产品 SOURCE＝644e4cbe46d2c767e982537445841fc2ee9b4ecb。推送核 ls-remote 后 send.py 报组长，tip 以交件信为准。
- docs tip：d8bfb68a10f4b0d68c4664991f954bf03ada2f24（ls-remote 已核）。
- 证据目录：docs/reviews/notice-toast-impl-20261206/evidence/（.log 以 git add -f 入库）；SHA256SUMS 随终提交。

## 7. 项1～3 实现：N-6 失败通知改非阻塞合并气泡（产品 commit 98d3c2246）

位置：`view-service/renderer-canary-sse.html` N-6 段（`showN6FailureNotice`／`closeN6FailureBubble`／`armN6FailureBubbleTimer`／`dismissN6FailureNotice`，约 3702～3812 行）＋`renderError`（约 5754 行）。只改呈现，不改失败判定、投递、ACK、去重、版本门语义。

- **非模态**（裁定③ polite）：气泡为 `section role=status`（非 alertdialog／dialog），挂既有 `n6FailureNoticeRegion`（aria-live=polite）；无遮罩、不抢焦点、不挡输入；手动「关闭」按钮＋Escape 关最新一条。
- **同轮合并**（业主原话「同一个交互轮次里的失败放在同一个气泡里」）：轮次键＝既有 `ev.data.source_id`，**不新造协议字段**；缺失时按 notice ID 自成一组（`'notice:'+id`）。同轮多条失败逐条追加为同一气泡内 `p[data-notice-id]` 行，原投递 ID 只展示一次。
- **计时**（裁定②）：`N6_TOAST_LINGER_MS=15000` 从**最后一条**起重臂；`N6_TOAST_TOTAL_CAP_MS=60000` 自气泡首条 `firstAt` 总上限；`delay=min(15s, firstAt+60s−now)`，到期即关。
- **并发**（裁定④）：`N6_TOAST_MAX_BUBBLES=3`，超出按 Map 插入序移除最旧；看板全量不受并发限。
- **持久化**：自动消失／被挤出／手动关闭一律 `markN6NoticeShown`＝与旧横幅 dismiss **同一 localStorage 键**（`dw:n6-failure-dismissed:v1:owner:session:id`）；回放／刷新不重复弹；跨标签 storage 事件同步关闭。
- **B 类记录**（裁定①）：`renderError` 的 `appendDockCard('activity', card)` 支**原样保留**——A／B 两类失败通知均在看板留卡，气泡 15 秒消失后记录仍可回看；**不加任何后端字段**。
- 非 hub_failure_notice 的其它错误 toast 路径不变。

## 8. 项4＋项6 实现：未确认投递移右侧边栏（同产品 commit 98d3c2246）

- **边栏分节**：workspace-dock（右侧栏）新增 `data-dock-section="unconfirmed"`（题「未确认投递」），`registerDockSection('unconfirmed')`；分节说明 `#unconfirmedSectionNote` 即**项6 文案**（以代码实际为准）：未知／未确认条目已从消息流移入本栏，保留至标记已阅或收到终态更新；超过 24 小时标注「已超 24 小时」但**不自动删除**；「标记已阅」立即隐藏（本浏览器保存 30 天、上限 500 条）；不自动重发，如需重发请发送方重发。
- **移渲判据**（裁定⑥）：`placeWaitingEntryNode`——`isUnknownDelivery(entry)` 且未 untrack ⇒ 节点移入边栏 unconfirmed 列表；**正常在途（queued／injected 非未知）留消息流**等待区。移入时展开看板可见性（`workspaceDock.hidden=false`），折叠态计未读角标（回放中不计）。
- **条目装饰**：`decorateUnconfirmedEntry` 边栏态补 `.unknown-side-meta`＝证据文案＋「可能未被处理，需要时请发送方重发。投递号 …；已等待 …；已超 24 小时（过期时）」；按钮文案边栏「标记已阅」／消息流「不再跟踪」。
- **标记已阅**（裁定⑧）：复用既有 `untrackUnknownDelivery`（本地 30 天／500 条上限），不新造存储；重载持久（NT_SIDEBAR_MARK_READ_PERSISTED 格）。
- **终态摘除／愈合不变**：项5 的 `healWaitingDeliveriesFromReconciliation` 与 delivery_update 摘除按 `waitingDeliveries` 键操作，与节点父容器无关 ⇒ 边栏条目收到终态同样摘除（NT_SIDEBAR_TERMINAL_REMOVAL 格）；例1 类收尾后不再转圈。
- **可见性收敛**：`refreshWaitingAreaVisibility` 消息流等待区仅当仍有流内条目时显示；看板两分节皆空时隐藏。
- **边栏布局修正**（真实 UX 缺陷，随本片修）：基类 `.waiting-item` nowrap／overflow:hidden 在窄边栏裁切按钮与文案；新增 `[data-dock-section="unconfirmed"] .waiting-item { flex-wrap:wrap; white-space:normal; overflow:visible }` 覆盖，仅作用边栏分节，消息流形状不变。

## 9. 契约测试与回归（commit c4aa2b2f3）

- **新套** `view-service/notice-toast-ui-regression.js`：**11 格双引擎**——NT_TOAST_NON_MODAL／AUTO_DISMISS_15S／MERGE_SAME_SOURCE／TOTAL_CAP_60S／MAX3_EVICT／B_DOCK_RECORD／NT_SIDEBAR_UNKNOWN_MOVED／MARK_READ／MARK_READ_PERSISTED／TERMINAL_REMOVAL／COPY。计时格用 `page.clock.install＋pauseAt＋fastForward` 确定性推进；TOTAL_CAP 格每 10 秒连续发射（单次大跳会先触发 15 秒重臂、气泡重建，测不到 60 秒上限——夹具按真实语义写）。边栏点击格先点 `#workspaceDockToggle` 展开。
- **failure-dock 契约改写**：leg2 按新形状断言（role=status、无 aria-modal、region polite、焦点探针不抢焦点），三腿保留、5 checks。
- **delivery-status 契约改写**：EXPIRED 格改为 `EXPIRED_TAGGED_RETAINED_IN_SIDEBAR_AND_UNKNOWN_LIST`（过期标注保留于边栏＋未知列表，不删除）；untrack／persist 格点击前**定点** `setDockExpanded(true)`、expired 格点 footer 前 `setDockExpanded(false)`（展开看板覆盖 footer 面板会截点击——首跑红即此夹具问题，非产品红；不做全局展开）。改写后 31 checks 全绿（nt-ui-affected-delivery-status-rerun2.log）。
- **runner**：`tools/run-browser-regressions.py` 增 notice_toast_ui_chromium／webkit ⇒ **110→112 套**。
- **retry-role 契约改写**（全量首跑发现，产品零改动）：`renderer-retry-role-regression.js` 的 new-hub-new-renderer 场景中 `unconfirmed_retryable` 条目按裁定⑥移渲边栏，折叠态点击不可见（首跑 rc2 红在 locator.click 超时，非业务断言红、非产品缺陷）。修法＝点击前 `setDockExpanded(true)`（与 delivery-status 同口径），并在 PRIMARY_EXACT_ID_ENABLES_RETRY 增 `BUSINESS_ASSERTION_RETRYABLE_UNKNOWN_IN_SIDEBAR`  placement 断言；重试传输契约与全部 17 断言、2  mutant 红不变。旧渲染器矩阵场景（a0e28049 固定基）不受影响。
- **受影响套隔离预跑**（全量门前，读数 nt-ui-affected-*.log＋summary）：ui-webkit 11/11、failure-dock rc0、reconcile 双引擎 rc0、model-admission／delivery-archive／c2／main-renderer rc0。delivery-status 两次夹具红均非产品红：首跑 rc2＝边栏折叠态点击不可见（line 177）；rerun1 rc2＝全局展开后看板截断 footer 点击（line 75）；改为**定点**展开／收起后 rerun2 rc0（31 checks）。chromium ui 11/11 见刀恢复轮读数（knife-nt-*-restore.log 五轮均 11/11）与全量门。

## 10. 撤修刀（phase2 五把＋项5 沿用，evidence/run-nt-ui-knives.sh，commit fd059ad4b）

电池 2026-12-06T11:31:11Z→11:35:00Z，**failures=0**；每把撤修→双引擎各红在**具名业务断言**→恢复即绿（nt-ui-knives-summary.txt＋knife-nt-*.log）：

| 刀 | 撤修内容 | 红断言（chromium＋webkit 同） |
| --- | --- | --- |
| K1 modal-restore | role 回 alertdialog＋close.focus 抢焦点 | FAIL NT_TOAST_NON_MODAL |
| K2 merge-off | groupKey 退回 per-notice id（不合并） | FAIL NT_TOAST_MERGE_SAME_SOURCE |
| K3 timer-off | armN6FailureBubbleTimer 早退（不自动消失） | FAIL NT_TOAST_AUTO_DISMISS_15S |
| K4 dock-off | renderError 不再 appendDockCard（B 类无记录） | FAIL NT_TOAST_B_DOCK_RECORD＋failure-dock rc2 |
| K5 sidebar-off | 未知条目留消息流（不移边栏） | FAIL NT_SIDEBAR_UNKNOWN_MOVED |

- 派单要求的第六刀「例1 类收尾后仍转圈即红」＝项5 heal-off 刀（§3，knife-heal-off-* 读数），愈合产品路径本片零改动，reconcile 双引擎套复跑绿再证。
- 「对账频率超限红／跨席 ID 取不到红」＝项5 freq-off／crossseat-off／idsfilter 刀（§3），本片不改对账实现。
- 刀后核验：renderer 与预定状态逐字一致（四个撤修标记 grep 均 0 命中、两个原式各 1 命中）。
