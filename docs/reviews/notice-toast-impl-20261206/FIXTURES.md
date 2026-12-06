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
| `internal/m8/testdata/notice_toast/run-repro.sh` | 运行器 | 把两刀拷入包内跑 `go test -run TestNoticeToastB1…|B2…`，跑完还原；修前 rc1（双具名断言红）、修后 rc0。 |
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

## 修法层位与刀断言层说明（候 prodops 数据＋组长核准）

- B1 修在 Hub（投影解析失败的韧性／持久投影），属「若修在 Hub 先报方案」范围。
- B2 修法两支：Hub 侧持久 gap-fill（delivery_update 落历史／重连补回），或 View 侧 replay_gap overflow 时重取投递终态收尾。**若裁 View 侧**，B2 刀的断言层须与修复同提交改钉到该恢复面（当前钉在 Hub SSE 重连回放面）；B1 刀断言层不变。
- D 对new dw- 投递排除；探针保留作机制对照。
- 无论哪支均不改「失败如何判定／投递是否成功」语义，只修「状态如何收尾／呈现」。
- §12.8 所证 ack_protocol=None 永不 ACK 缺陷与例1 解耦（组长⑦数据排除），为独立缺陷，修法甲／乙／丙仍候组长另裁，不在本夹具范围。

## 下一步

1. 候组长转 prodops 的 Hub `session_delivery` 行＋投影行读数 ⇒ 钉死 B1／B2。
2. 若修在 Hub：先报方案（文件＋影响面）候核准再改；若 View 侧：按裁定实现并同提交改钉 B2 刀断言层。
3. 实现期限 2026-12-08T18:00Z 不变。
