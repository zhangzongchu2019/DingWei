# S-NOTICE-TOAST 项5 B／D 复现夹具（实现阶段准备件）

- 任务：S-NOTICE-TOAST（㊿-补260 a95595dd ＋ 补261 e9e3528c）。本件按组长 2026-12-06T05:4xZ 裁定⑦「实现阶段先按 B／D 两路各备复现夹具；若修在 Hub，先报方案」准备。
- 基线：r72 产品 SOURCE `a73d2715c010f4ae8b0df18314b7e9773056bfa1`（裁定⑤）。分支 `qwen38mvb4/notice-toast-impl-20261206`，工作树 `/home/is3/dw-notice-toast-impl`。
- 设计文档（候选定义／分段图／裁定记录）在 `qwen38mvb4/notice-toast-20261206` 分支 `docs/design/notice-toast-20261206/LOCALIZATION-AND-PLAN.md` §12.2／§12.7／§12.10。
- 例1 候选收窄（组长⑦数据：本地 processed／completed、ACK confirmed_sequence=3 全确认）⇒ A／C 排除，断点在 Hub 状态→投影→View，即 B（B1 投影静默丢弃／B2 环转＋SSE 断线丢失）或 D（前端键不匹配）。Hub `session_delivery` 行与投影行由 prodops 只读取（组长另派），到后钉死 B1／B2。

## 文件清单

| 文件 | 性质 | 用途 |
| --- | --- | --- |
| `internal/m8/delivery_ack_v2_late_chain_test.go` | 常规绿测试 | 晚到链对照：admission_unknown→injected→processed 正常发布 turn_processed（§12.7 复现并入回归）。 |
| `internal/m8/testdata/notice_toast/b1_subview_empty_repro.go.txt` | 刀（.go.txt） | B1：ACK 门解析成功、投影时 subViewObservation 瞬态失败 ⇒ 确认 processed 但零 turn_processed 投影。 |
| `internal/m8/testdata/notice_toast/b2_ring_rotation_repro.go.txt` | 刀（.go.txt） | B2：turn_processed 仅入 eventRing（不落 SessionHistory），环转掉后 SSE 重连 overflow 无法补缺。 |
| `internal/m8/testdata/notice_toast/run-repro.sh` | 运行器 | 把两刀拷入包内跑 `go test -run TestNoticeToastB1…|B2…`，跑完还原；rc1（双具名断言红）。方向甲修在 View 侧，Hub 环面缺口按裁定保留 ⇒ 两刀**修后仍红属预期**（见下「修法层位」节）；Hub 侧硬化归后续 S-HUB-TERMINAL-EVENT-DURABILITY。 |
| `view-service/notice-toast-d-key-mechanism-probe.js` | 独立探针（不入 SUITES） | D：对称键收尾／不对称键卡死机制探针，排除新 dw- 投递的 D。 |

刀源码按仓内惯例置 `testdata` 下 `.go.txt`（go 工具忽略 testdata），默认 build／门保持绿；修法定谳后与修复同提交提升为常规回归并配撤修刀。D 探针命名 `*-probe.js`，不在 `tools/run-browser-regressions.py` 的显式 SUITES 元组内，不改库存计数。

## 机制钉死（a73d2715c 树 file:line）

- B1：`handleSessionDeliveryAck`（hub.go:5044）先经 `subAgentACKAllowed`（sub_agent.go:530）解析 sub-route（门）；`handleDeliveryACKV2`（delivery_ack_v2.go:22）apply＋confirm（:74）后 `publishDeliveryUpdateForDelivery`（hub.go:5189）再经 `subViewObservation`（sub_agent_view.go:283）逐投影目标解析。解析失败返回空键串 ⇒ `publishDeliveryUpdateWithMetadata`（terminal.go:1015）首行空值检查静默 return ⇒ 事件未进环。confirm 已发 ⇒ helper 见全确认，View 永无 turn_processed。
- B2：`publishSessionEvent`（terminal.go:757）只 `retainEventLocked` 进 eventRing（cap `terminalEventRingCap=1000`／16MB，terminal.go:44／event_ring.go），不写 SessionHistory。SSE 重连 `selectLegacySnapshotReplay`（event_ring.go:88）／`selectSSEReplay`（terminal.go:1166）：after 早于环最旧 ⇒ gap="overflow"，无持久副本可补。
- D：View `waitingDeliveries.get(norm.deliveryId)` 摘除（renderer §12.2 段8）；键不对称则落空。T-074 后 Hub／helper 两侧统一 dw-dlv_ ⇒ 新投递对称。

## 读数（本环境，GOMAXPROCS=2，官方 Go 1.22.2 /usr/bin/go）

- 晚到链对照：`go test ./internal/m8 -run TestDeliveryACKV2LateAdmissionUnknownChainPublishesTurnProcessed -count=1` ⇒ **rc0 PASS**（0.40s）。日志 `evidence/late-chain.log`。
- B1／B2 刀：`bash internal/m8/testdata/notice_toast/run-repro.sh` ⇒ **rc1**，双红在具名业务断言：
  - `NOTICE_TOAST_B1_PROJECTION_LOST: processed ACK confirmed and durable state=processed, but turn_processed never reached the terminal ring; the View waiting entry can never finalize`
  - `NOTICE_TOAST_B2_RECONNECT_GAP: turn_processed seq=4 rotated out (lostThrough=54, gap="overflow"); SSE reconnect replay cannot recover the finalization event; the View waiting entry is stuck forever`
  - 日志 `evidence/b1b2-repro.log`。
- D 探针：`NODE_PATH=/home/is3/pwrun/node_modules node view-service/notice-toast-d-key-mechanism-probe.js` ⇒ **rc0**，3 格 PASS（D_CONTROL_SYMMETRIC_KEY_FINALIZES／D_MECHANISM_ASYMMETRIC_KEY_STUCK／NO_PAGE_ERRORS）。日志 `evidence/d-probe.log`。playwright 1.63.0，chromium-1194。
- build／vet：`go build ./...` **rc0**（`evidence/go-build.log`）；`go vet ./internal/m8` rc1，红全在 `feishu_sticky_modes_test.go`／`feishu_sticky_test.go` 的 FeishuStickyKey unkeyed fields ＝ 既有观察 **O-VET-FEISHU-STICKY**（main 同现，组长已登记），非本件引入；本件新增文件零 vet 问题（`evidence/go-vet-m8.log`）。
- df ／：跑前 `evidence/df-before.txt`、跑后 `evidence/df-after.txt`（均高于 100GB 下限）。

## 修法层位与刀断言层说明（组长 2026-12-06T06:5xZ 裁定甲后更新）

- **裁定**：方向甲＝View 驱动持久终态对账收尾（重连／replay_gap／低频周期，经 admitted-reconciliation 取终态走既有摘除路径）＋Hub reconciliation item 加性三字段。接受按共同根因修，**不追溯 B1／B2 触发支**；乙（Hub 持久终态补缺）／丙（发布韧性）登记后续硬化项 **S-HUB-TERMINAL-EVENT-DURABILITY**，本单不做。
- **刀断言层**：View 恢复面已由 `view-service/notice-toast-reconcile-regression.js`（7 格双引擎，入 SUITES）与愈合缺口探针钉住（B2 注释所要求的「改钉到恢复面」以该回归落实：重连／gap／周期触发、60 秒节流、ids 限定、终态收尾、缺证据不伪造完成）。B1／B2 Go 刀继续钉 Hub 环面缺口，**修后仍红属预期**（该面本单不改）；读数 `evidence/b1b2-repro-postfix.log` rc1 双具名断言，与修前 `evidence/b1b2-repro.log` 同形。
- D 对新 dw- 投递排除；探针保留作机制对照。
- 不改「失败如何判定／投递是否成功」语义，只修「状态如何收尾／呈现」。
- §12.8 所证 ack_protocol=None 永不 ACK 缺陷与例1 解耦（组长定谳），独立立项 **S-HELPER-NULL-ACK-BACKFILL**（批甲限定，12-10T18:00Z，排本单之后），不在本夹具范围。

## 修后读数（方向甲实现，commit 007b1ac22 工作树）

- 愈合缺口探针：修前 rc2 红 `NOTICE_TOAST_HEALING_GAP`（`evidence/healing-gap-probe.log`）；修后 **4 格 PASS rc0**（`evidence/knife-heal-restore-probe.log`）。
- 双引擎回归：chromium／webkit 各 **7 格 PASS**（`evidence/knife-heal-restore-chromium.log`、`evidence/knife-freq-restore-chromium.log`；webkit 读数在刀日志与门链 browser receipt）。
- 四把撤修刀全清洁（`evidence/item5-knives-summary.txt`，终轮 failures=0）：撤愈合／撤节流／撤席别限定／撤 ids 限定各红在具名业务断言、恢复即绿。
- B1／B2 Go 刀：修后 rc1 双具名断言（预期，Hub 环面未改）；晚到链对照仍 rc0。
- 门链（m8／store 整包 PG strict、浏览器双引擎全量 110 套、run-build-tests、OpenSpec strict）读数见 REPORT.md §4 与 `evidence/item5-gates.meta`。
