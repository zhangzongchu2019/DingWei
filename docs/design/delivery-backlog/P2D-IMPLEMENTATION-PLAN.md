# S-DELIVERY-BACKLOG-P2D 实施计划（状态／撤回）

- 计划 request_id：`k31t2075-delivery-backlog-p2d-plan-20261204-01`
- 实施分支：`k31t2075/delivery-backlog-p2d-20261204`
- 基线证据 tip：`efc9bf9c8e8ecf3804b2882c6082af4832142dd5`
- 基线产品 SOURCE：`36ec8c3a6dd2fddcb7becc3a53b1b6491259f2db`（main `c3423c47` 与 P2a `70a8baf4` 均为祖先）
- 权威输入：冻结设计 `6f9ae7dd:docs/design/delivery-backlog/DESIGN.md` §3.3、§4～§6、§8～§9；P2a 主规格 `openspec/specs/delivery-backlog/spec.md`；P2bc `openspec/changes/delivery-backlog-p2bc/`。
- 本提交只写计划。不并 main、不部署、不升版本位，不实现 P2e／P2f，不申请新凭据、外部服务或系统包。

## 1. 实核结论与实施边界

### 1.1 复用现有入口，不另造一套状态或告警机制

1. `send.py --status ID` 当前查的是发送方本地 caller `request_id` 的受理结果；`--backlog DELIVERY_ID` 当前经 `delivery_status_v1` 查 Hub 单条 delivery。二者标识和退出码不同，P2d 不把两种 ID 隐式混用，也不改变原发送、`--status`、`--backlog` 的兼容行为。
2. Hub 单条查询落在 `internal/m8/inbox_lag.go:deliveryStatusForSender`。现有 `phase` 是 helper 的观测投影，不是 Hub 权威持久状态。本单加性返回 `delivery_state`、`queue_position`、`terminal_reason`、`withdrawn`；既有 `phase`、`inbox_lag` 继续保留，不能把 unknown 投影改写为已注入或未注入。
3. 30 分钟／4 小时阈值已在 P2a 落地：`DW_DELIVERY_BACKLOG_NOTICE_SECONDS=1800`、`DW_DELIVERY_BACKLOG_ALERT_SECONDS=14400`，`internal/m8/receiver_backlog.go:backlogThresholds` 使用严格 `>`，非法值或 alert≤notice 回退默认值。P2d 复用 `receiver_backlog_level` 与现有 send.py stderr／Console 呈现，不新建告警守护、不另设第二组阈值，不因提示或告警终止投递。
4. `session_delivery` 是应用 SQLite 账（`internal/store/migrations/0027...` 起），不是 PG `internal/store/migrate/migrations` 账。当前 SQLite 最大常规号 `0085`；本计划不占号。若 P2d-b 实核确认需要持久列，开写迁移前另向组长登记 SQLite 新号；PG 0127 不申请、不使用。
5. 现有 `terminal.go:cancelSessionDeliveryCore`、`SQLite.CancelPendingSessionDelivery`、`inbox.py:cancel` 是旧 View 预注入取消链。现有注释已明确持久取消意图另属后续 hardening；尤其 helper `state=received` 不能单独证明尚无 model dispatch intent。本单不把它直接改名冒充可保证撤回，也不改变旧 View `cancelled` 合同。

### 1.2 本批合同草案

**状态查询**

- `--status REQUEST_ID` 保持本地受理语义；本地 journal 有 Hub `delivery_id` 时才做加性 Hub 状态查询，查询失败不覆盖原 accepted／unknown／definitive_failure，也不改原 rc。`--backlog DELIVERY_ID` 保留为显式 delivery 查询，并附挂同一组新字段。
- `delivery_state` 来自 Hub 持久账；`terminal_reason` 只输出白名单公共原因，不能直出原始 SQL／ envelope／内部错误。`withdrawn` 仅由 Hub 已提交 `state=withdrawn` 得出，不能由“已发送撤回请求”或 helper 单方可知推断。
- `queue_position` 只表示 Hub 等待派发队列中的位置：按实际 Claim 的同级目标、`attempts=0` 优先及 `created_at,id` 顺序计算，从 1 开始；非排队、结果未知或无法有界取得时为 `null`，不伪造 0。读取必须复用发送方归属与当前通信授权检查，有界且不读取正文；发送受理与原查单关键路径零新增等待。
- 每次状态查询重新核原 sender provenance、目标不可变身份及当前编组授权。查无此单与越权继续按既有防枚举口径处理，不能借新字段泄露目标私有代际、连接 instance、正文或其它 delivery ID。

**发送方撤回**

- v1 只新增 `send.py --withdraw DELIVERY_ID` 一个变更入口；Console 只读展示同一状态，不再增加第二套撤回写接口。只接受严格 `dw-dlv_...` ID，避免把 caller request ID 误当 delivery ID。
- 新终态 `withdrawn` 与既有 `cancelled`、`dead`、`processed`、`archived` 分开；历史 dead／cancelled／processed 不自动复活、不改写、不补造失败通知。重复撤回已 `withdrawn` 的同一单返回幂等成功。
- Hub 尚未发出的可撤状态以事务 CAS 拦截 worker；worker 的 Claim／重投／恢复查询必须同时排除 `withdrawing` 和 `withdrawn`。若 CAS 与 Claim 竞争失败，按重读后的真实状态继续，不得先向发送方报成功。
- 已发给 helper 但未证明注入的 `sent/delivered` 采用持久 `withdrawing`＋撤回前态，而不是立即伪置 `withdrawn`。新版本协议使用 `delivery-withdraw/v1` 能力、随机 nonce、delivery_id、目标不可变身份及当前连接代际绑定；helper 在同一 SQLite 锁／事务内再次核对“尚无 dispatch intent、未 admitted、未 injected、未 processed”，先持久取消再 ACK，Hub 收到匹配 ACK 后才 CAS 为 `withdrawn`。
- helper 已 claim、已有 dispatch intent、`admission_unknown`、已 admitted／injected／processed／failed 终态时，不能按普通 `received` 行撤掉。返回 `not_withdrawable` 与可公开状态；其中 admission unknown 只能显示“结果不明，不能保证撤回”，不能谎称“已注入”。
- 断线、helper／Hub 重启、ACK 丢失后，`withdrawing` 不重新进入发送 worker；新 helper 重连后以同 nonce 幂等续办。旧连接／旧 nonce／错误目标／迟到 ACK 均无效。helper 已持久取消而 ACK 丢失时，重试仍可从 helper `cancelled` 状态得到幂等确认。
- 需要 helper 参与的初次请求遇到旧 helper 或无该能力：Hub 状态不变，返回 `upgrade_required` 和“请升级接收方 helper 后重试”。已进入 `withdrawing` 后遇到旧版本／离线／存储或传输失败：保持 `withdrawing`，状态查询显示未撤回及所需动作；绝不仅改 Hub 标记后宣称成功。新版本 helper 恢复前不自动终止原投递。
- CLI 结果码：`withdrawn`／`already_withdrawn` 为 rc0；确定的越权、不可撤、旧版本拒撤为 rc1；传输中断、离线续办或结果不明为 rc2。任何 rc 都不自动重发正文、不换 delivery ID。

**lite L04／P2f 只写合同，不实现**

合同采用版本化、语言中立的加性 JSON 形状：

```json
{
  "schema": "delivery-status/v1",
  "delivery_id": "dw-dlv_...",
  "delivery_state": "queued|sent|delivered|withdrawing|withdrawn|processed|dead|...",
  "queue_position": 1,
  "terminal_reason": null,
  "withdrawn": false,
  "phase": "unknown",
  "receiver_backlog": {},
  "receiver_backlog_level": "none|notice|alert|unknown"
}
```

撤回响应使用 `schema=delivery-withdraw-result/v1`，`result` 闭集为 `withdrawn/already_withdrawn/withdrawing/not_withdrawable/upgrade_required/denied/unknown`，附同一公共 `delivery_state` 与 `terminal_reason`，不带正文、内部 SQL 错误、连接 instance 或私有代际。lite 只透传上述公共字段，保持既有 OAuth／token 边界；外部 `dw-ext_...` 状态与撤回不借本单暗开，P2f 另单实现、另测授权和 rc 映射。

## 2. 切片、文件、测试与交付时刻

每片开工先在安全点 merge 当时 main（只追加，冲突即停报）；交件含精确 SOURCE、原始日志、SHA256SUMS、具名 SKIP、撤修刀业务红。切片时点以 2026-12-04 本计划核收且无返工插队为前提；发生冲突或权限阻塞立即报新时点，不顺延冒称原门仍有效。

### P2d-a：权威状态查询与阈值复用（预计 2026-12-07T12:00Z）

**涉及文件**

- `internal/model/model.go`／必要的只读 DTO，`internal/store/sqlite.go` 或新 `session_delivery_status.go` 与测试。
- `internal/m8/inbox_lag.go`、`receiver_backlog.go`（仅复用阈值）、`console_auth.go` 的只读详情投影及对应测试。
- `tools/sessionhelper/sessionhelper/outbound_receipt.py`、`outbound_recovery.py`、`send_dingwei.py`、`tools/sessionhelper/tests/test_delivery_status.py`。
- `view-service/console-receiver-backlog-regression.js`、`renderer-delivery-status-regression.js` 与 runner 登记（仅当新增 WebKit 格）。
- 新增未归档 `openspec/changes/delivery-backlog-p2d/`，以 delta 演进而非直接篡改 P2a 已归档规格。

**迁移**：预计无。只做索引内只读 COUNT／位置查询；若解释计划证明需要新索引，先停报并登记，不在代码中偷带迁移。

**测试与撤修刀**

1. Hub 持久态与 helper phase 不一致时，各字段各归其权威来源；dead 公共原因白名单、withdrawn 布尔、queue null／1／后续位置、同 created_at 的 id 决胜。
2. 非发送方、同 key 不同 session、撤权、目标重建、未知 ID 均防枚举；新查询故障不改变原受理结果或 rc。
3. 29m59s／30m、30m+1s、3h59m59s／4h、4h+1s，非法、零、负数和倒挂配置；age 缺失显示 unknown，不显示新鲜零。
4. 有界慢查询／context 截止；原发送与查单不多一次同步 backlog I/O。删除授权复核、队列次序或阈值守卫，分别红在具名业务断言。

**浏览器格**：Console backlog 与 renderer delivery status Chromium／WebKit；旧 helper／无新字段不崩、未知不显示零、30 分钟提示与 4 小时告警同级同文案。撤去状态映射与 stale 分支各红。

### P2d-b：持久撤回状态机、Hub/helper 协议与兼容（预计 2026-12-10T12:00Z）

**涉及文件**

- `internal/model/model.go`、`internal/store/store.go`、`sqlite.go`、`session_delivery_ack*.go` 与真实 SQLite 测试。
- `internal/m8/terminal.go` 仅梳理旧入口兼容；新逻辑优先落独立 `delivery_withdraw.go`，并接 `hub.go`、`delivery_ack_v2.go`／现有控制帧分发。
- helper `app.py`、`routing.py`、`inbox.py`、`inbox_lifecycle.py`、`inbox_progress.py`、`outbound_receipt.py` 与真实 inbox／真实 WS 测试。
- `send.py --withdraw` 和 CLI 兼容测试；OpenSpec delta 同期更新。

**迁移**：持久 `withdrawing` 前态与 nonce 若无法由现有字段无歧义表达，则新增最小 SQLite 列；**开写前先报号登记**，预期从当时最大号顺延而不是预占 `0086`。不改 PG，不用 0127。迁移须含旧行零值语义、升级／回滚兼容与不可变终态测试。

**测试与撤修刀**

1. 全状态矩阵：queued／capability_pending／sent／delivered／withdrawing／withdrawn／admission_unknown／legacy unknown／processed／dead／cancelled／archived；明确每态结果和是否可再次请求。
2. 两事务真实竞态：Claim 先提交、withdraw 先提交、helper claim 先提交、helper 取消先提交；用锁等待／测试 hook 控制交错，不靠 sleep 猜时序。成功撤回后模型提交恰 0，已注入边界不得假成功。
3. ACK 在 helper commit 后丢失、Hub 在 ACK 后崩溃、helper 取消后重启、Hub 重启后续办；旧连接、旧 nonce、重复 nonce、错目标和跨 session ACK 均拒。
4. 新 Hub＋旧 helper、旧 Hub＋新 helper、旧 send.py＋新回执；旧版本拒撤不进入 withdrawing，原 `delivery_cancel` View 流和 ACK rc 不回归。
5. 离线期间持续 `withdrawing`，不因 30 分钟／4 小时告警自动 dead；目标确证删除等 P2bc 永久终止仍按原事务处理，不复活历史终态。
6. 至少六把独立刀：Claim 未排除 withdrawing、先 Hub withdrawn 后等 helper、inbox 仅查 state=received、nonce／连接代际未核、旧 helper 未拒、重启后重入发送 worker；各红在“恰零模型提交／不得伪成功／原 ID 幂等”等业务断言，而非只红内部日志。

**浏览器格**：本片无新增 UI；跑现有 delivery ACK／Console backlog 双引擎回归，证明控制帧与新增状态不破坏现有显示。完整双引擎在全片总门再跑。

### P2d-c：统一呈现、L04/P2f 合同定稿与完整门（预计 2026-12-14T12:00Z）

**涉及文件**

- 完成 send.py 文案／JSON 闭集、Console 只读状态和撤回结果呈现；不新增 Console 写按钮。
- `docs/design/delivery-backlog/P2D-L04-P2F-CONTRACT.md`：只写版本化合同、错误码、兼容与授权边界，不实现 lite／外部接口。
- OpenSpec tasks、证据 `docs/reviews/delivery-backlog-p2d-20261204/`、SOURCE 与 SHA256SUMS。

**测试与撤修刀**

1. 状态／撤回结果矩阵逐项核 rc0／1／2；重复撤回、旧版本升级提示、离线 withdrawing、admission unknown、not_withdrawable、denied、unknown。
2. 新旧 send.py／helper／Hub 混合矩阵；任何查询或撤回失败不得产生一条新正文、新 request_id 或新 delivery_id。
3. Console 与 CLI 同源字段、unknown／stale／alert 一致；撤去公共原因白名单、rc 映射或“不自动重发”守卫须业务红。
4. 合同消费者反例：缺新字段、未知枚举、额外字段、错误 ID、外部 `dw-ext_` 不得被本批内部 handler 接受。

**完整门**

- 跑门前 `df -h / /tmp /data`；短真实 TMPDIR、剥继承 env、`-p 1` 跑受影响 Go 整包 PG strict，至少 `internal/m8`、`internal/store`、`internal/datad`、`cmd/workpulse`；用例数与具名 SKIP 全列。
- `run-build-tests` canonical 全门、helper 两 profile、build／vet／fmt；`openspec validate --all --strict` 0 失败。
- 全量浏览器 runner Chromium／WebKit，重点附 backlog、delivery status、可靠 ACK 与 Console PWA 相关格；环境缺库只能具名 NOT_RUN，不能换算 PASS。
- 最终复核冻结后产品路径不再变；SOURCE 后仅证据／OpenSpec tasks 追加须另列树差证明。

## 3. 发现的不清处／与现码冲突及处理

1. **P2a 主规格写“不实施撤回”，本派单要求撤回。** 这是后续分期的明确演进，不是直接改历史归档的理由。新建 `delivery-backlog-p2d` delta，修改当前 Purpose／DBL-003 的适用范围并新增状态、撤回需求；保留 P2a 归档原文与 P2bc 在办变更，不归档其中任何一件。
2. **旧 View cancel 已会写 `cancelled`，但不是本单可保证撤回。** 若复用其控制帧而不加能力、持久意图和 admission 边界，会把旧 helper 或 `dispatch_intent_at` 已存在的行误撤。本计划新增版本化语义并保留旧入口；若组长要求旧 View 同步迁移到新语义，需另裁范围与兼容矩阵，本实施不自行扩大。
3. **离线 sent/delivered 不能只靠瞬时 RPC。** 业主要求长期离线仍可撤回，因此需要持久 `withdrawing` 与恢复；否则“离线稍后再试”不满足设计。相应 SQLite 迁移在实核后先报号，绝不拿 `last_error` 拼接字符串偷存前态。
4. **状态 ID 口径有歧义。** 设计写 `--status ID`，现码严格区分 request_id 与 delivery_id。本计划采用兼容补全：`--status` 仍收 request_id，显式 delivery 查询沿用 `--backlog`，`--withdraw` 只收 delivery_id。若需 `--status` 直接接受 delivery_id 或 `--withdraw` 收 request_id，先由组长裁定解析与防歧义规则。
5. **queue_position 不能从 helper 快照推断。** 本计划定义为 Hub 等待派发队列位置，非排队／未知为 null；若产品需要“含 sent 未 ACK 的总积压序号”，那是另一口径，须先裁定，不能混用 `hub_queued`。
6. **lite L04 当前基线没有可核的实现坐标。** 本批仅交付上述草案，不宣称已与 lite 联调，不实现外部 `dw-ext_` 状态或撤回，也不改 token／OAuth 边界。

除上述待裁定项外，目前未发现必须修改冻结设计 §3.3 的冲突；各项均按更窄授权、明确 unknown、旧版本拒绝保证的口径实施。

## 4. 本计划门与回报

- 本文档为 docs-only；不借计划提交跑产品门或宣称产品测试通过。
- 提交前核 `git diff --check`、树内只新增本计划，推送后 `git ls-remote` 核 tip。
- 当前磁盘：2026-12-04T21:59Z，`/`、`/tmp`、`/data` 同 overlay，可用 713G，高于 100G 下限。
- 回报包含本 request_id、计划 tip 与 ls-remote 读数；后续每 24 小时一两行进度，迁移、凭据、外部服务、系统包或 main 冲突先停报。

## 5. r72 去重回归后的合同修正（2026-12-05）

按组长 S-R72-P2-DEDUP-FIX 补充裁定，本节取代 §1.2「状态查询」第一行中“`--status` 在已有 delivery_id 时做加性 Hub 查询”的原计划，也构成对 §1.1 第 1 项“不改变原 `--status` 行为”的显式例外：

- `send.py --status REQUEST_ID` 回到本地受理投影，不再实时补查 Hub；自动恢复轮询同样只读本地，零新增 RPC 等待。
- 实时 Hub 状态只通过 `send.py --backlog DELIVERY_ID`／`delivery_status_v1` 查询，仍有界、只读、不重发。
- 用户可见帮助与 IPC 错误提示必须说明上述分路；两路各有独立测试与撤修刀。
- 原因是 P2d-a 的补查进入自动恢复 IPC，撞 Hub 静默节流后越过 1 秒重试点。正确性优先于 request_id 查询实时性。
