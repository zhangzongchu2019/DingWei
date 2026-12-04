# B6 返工：F1 处置 (a) 既有约定证据 ＋ F2 证据包补齐

- 来源：togpt60 整片复核 review/togpt60lunazzc/feishu-image-slice1-review-20261204 tip b8ea94b3（FAIL 仅 F1＋F2）；组长处置信 dw-dlv_b1ec4fa2（B6 返工，期限 2026-12-05T12:00Z）。
- 分支：qwen38mvb4/feishu-image-slice1-20261203，自 B5 tip cb47b0d5 追加。
- 本批先按组长 12-04T14:09Z 全组信并入 main c3423c47（r71 结项）：merge commit e775bcb5，零冲突；三个重叠文件（internal/m8/hub.go、tools/sessionhelper/sessionhelper/app.py、driver_adapter.py）经 git merge-file 三方重算逐字节等于自动合并结果（无手工编辑）。下文行号均为并入后工作树实核。

## 一、F1 处置 (a)：原始 MessageID 是平台既有文本入站约定，图片沿用，本片产品零改动

### 1.1 基线原文（main c3423c47 与并入后工作树同值）

文本入站自源头即以原始飞书 MessageID 作消息 ID：

```go
// internal/feishu/feishu.go:469  func (g *LarkGateway) messageFromEvent(...)
// :474
msgID := value(m.MessageId)
// :498-503（return model.Message{...}）
ID:                msgID,
...
FeishuMsgID:       msgID,
```

文本与图片共用同一信封构造与路由（dispatchDefaultPersonalSession → routeToSession）：

```go
// internal/m8/hub.go:4369  func (h *Hub) dispatchDefaultPersonalSession(...)
// :4414-4415（case 1）
env := model.Envelope{
    ID:   firstNonEmpty(msg.ID, msg.FeishuMsgID, randomHex(16)),
// internal/m8/hub.go:4532  func (h *Hub) routeToSession(...)
// :4708
env.Meta["source_message_id"] = env.ID
// :4731
delivery := model.SessionDelivery{... SourceMessageID: env.ID, ...}
// :4771-4772（成功路由日志）
log.Printf("session route decision=%s ... source_message_id=%s", ..., env.ID)
```

图片路径只是把绑定里保存的原始 MessageID 交回同一入口：

```go
// internal/m8/feishu_inbound_image.go:494  func feishuImageDispatchMessage(cur identity.MediaBinding, placeholder string)
// :497
ID: cur.MessageID, FeishuMsgID: cur.MessageID,
// :440
result, err := h.Dispatch(ctx, msg, placeholder)
```

同环境实跑证据：既有 TestFeishuImageSlice1TextUnchanged 与本批新负测在同一夹具（imgFixture，PG strict）下分别投递纯文本 om_txt 与图片 om_img1，文本信封 ID／SourceMessageID／Meta.source_message_id 三者均等于原始 om_txt（负测第一组断言，focus.log 全绿）。通知路径 feishuImageNotice 不经 routeToSession，无 MessageID（与复核观察一致）。

结论：F1 现象为平台既有约定（处置 a），非图片路径新引入；本片不改产品。

### 1.2 逐字段对照表（持久信封／delivery／成功路由日志）

| 字段 | 文本路径 | 图片路径 | 判定 |
| --- | --- | --- | --- |
| Envelope.ID | 原始 MessageID（hub.go:4415） | 同左，同一代码 | 共用既有约定 |
| Meta.source_message_id | env.ID（hub.go:4708） | 同左 | 共用 |
| delivery.SourceMessageID | env.ID（hub.go:4731） | 同左 | 共用 |
| 路由日志 source_message_id | env.ID（hub.go:4771） | 同左 | 共用 |
| Meta.type／delivery_id／delivery_version／ack_required | routeToSession 统一加（hub.go:4704-4707） | 同左 | 共用 |
| Meta.chat_type／bot_channel_id／reply_prefix | 同构造（hub.go:4420-4424） | 同左 | 共用 |
| Meta.raw | msg.Content＝原生文本 JSON | msg.Content＝{"text":占位符}（feishu_inbound_image.go:495），不含 image_key | 图片 raw 不含资源键 |
| annotateSourceContext（hub.go:5608）：source_bot_channel_id／source_chat_type／source_kind／source_display_name／source_chat_id | 有 | 有 | 共用 |
| Meta.source_open_id | 有（FeishuAccount proof） | 无（图片 msg 不带 proof，字段更少） | 图片 ⊆ 文本 |
| wire 剥离（sessionClientEnvelope，terminal.go:993） | 去 ingress／failure-notice 键 | 同左 | 共用 |
| Meta.feishu_media | 无 | 唯一新增键；闭集 8 字段 manifest_sha／asset_id／asset_sha／media_type／width／height／size／expires_at（feishu_media_transport.go:117-126），全为不透明摘要与有界元数据；asset_id＝AssetSHA 内容摘要，非 FileID／绑定 ID | 图片唯一附加，闭集不透明 |
| image_key／tenant／FileID／绑定 ID／原生 ContentSHA／manifest JSON 原文 | 信封／日志不含 | 信封／日志不含（负测逐项扫描） | 两路均不暴露 |

判定：图片相对文本在信封上唯一多出的键是闭集不透明的 feishu_media；未比文本多暴露任何敏感字段。私有绑定表（MessageID／ImageKey／Tenant／FileID／ContentSHA／ManifestJSON）仅存 identity PG，不上 wire（B1 既有设计，复核已 PASS）。

### 1.3 新增负测（test-only，产品零改动）

TestFeishuImageSlice1EnvelopeIDMatchesTextConvention（internal/m8/feishu_inbound_image_test.go，+85 行）：
- 同夹具投递文本 om_txt＋图片 om_img1；钉住两路 env.ID＝SourceMessageID＝Meta.source_message_id＝原始 MessageID；
- 图片信封不含 img_v2_x／FileID／tenant／绑定 ID／ContentSHA／ManifestJSON／原生内容摘要（逐项扫描）；
- 图片 Meta 键集 − 文本 Meta 键集 恰为 {feishu_media}；文本无 feishu_media；
- feishu_media 闭集 8 字段；manifest_sha／asset_id／asset_sha 等于绑定不透明摘要。

具名业务断言：TEXT_ENVELOPE_ID_NOT_RAW_MESSAGE_ID／IMAGE_ENVELOPE_ID_CONVENTION_DIFFERS_FROM_TEXT／IMAGE_ENVELOPE_EXPOSES_SENSITIVE_FIELD／IMAGE_META_KEYS_BEYOND_TEXT_PLUS_MEDIA／IMAGE_MEDIA_DESCRIPTOR_FIELD_SET_NOT_CLOSED／IMAGE_DESCRIPTOR_NOT_OPAQUE_DIGESTS。

### 1.4 撤修刀（自加两把）

- K-B6-LEAK（红在具名业务断言）：feishu_inbound_image.go:435 描述符 AssetID: cur.AssetSHA → cur.FileID ⇒ 新负测红在 IMAGE_ENVELOPE_EXPOSES_SENSITIVE_FIELD（FileID 摘要入信封）；字节级恢复即绿。读数 knifeE.log（RED rc1 → RESTORE rc0）。
- K-B6-ID（结构性依赖证据，如实记录）：feishu_inbound_image.go:497 ID: cur.MessageID → "opaque_"+cur.MessageID ⇒ 绑定无法到达 dispatched（feishuImageExistingDelivery 按 cur.MessageID==SourceMessageID 回查，feishu_inbound_image.go:468-480），新负测红在 waitState 超时（knife.log）。此刀说明原始 MessageID 约定被图片绑定回查结构性依赖：不透明化必须平台级另单（见 1.5），不是本片可局部改的口径。字节级恢复后 focused 全套绿（focus.log）。

### 1.5 登记 O-FEISHU-MSGID-IN-ENVELOPE（平台级后续项，本片不改）

- 观察：飞书入站（文本与图片共用）的持久信封 ID、Meta.source_message_id、delivery.SourceMessageID 与成功路由日志含原始飞书 MessageID。
- 影响面（若将来不透明化）：图片绑定回查（feishu_inbound_image.go:468-480）、取消／ACK 按 SourceMessageID 回查（hub.go:5052-5101）、去重键。须另开平台级变更，本片不动。
- 登记位置：本报告＋SLICE-PLAN.md 第 10 节。

## 二、F2：证据包 SHA256SUMS 补齐（0 缺）

- 根因：47 个 .log 证据命中 .gitignore（*.log），交件时在工作树但未 git add -f ⇒ togpt60 干净检出缺 46 项（b5 包 52 项中缺 46）＋顶层清单另含 b1-validation/binding-knives.log 1 项。哈希本身全部正确（本地 sha256sum -c 全 OK），缺的是 Git 副本。
- 修复：47 个 .log 全部 git add -f；SHA256SUMS 内容零改动。
- 全量复核（模拟干净检出：git ls-files 集合 == SHA256SUMS 清单，且 sha256sum -c 0 坏）：
  - 顶层 docs/design/feishu-image-slice1/SHA256SUMS：135/135 tracked，0 坏；
  - evidence/b3-input：25/25；evidence/b4-integration：17/17；evidence/b5-tenant-isolation：52/52（即复核所指 52 项包），均 0 缺 0 坏。
- 本批新证据 b6-review-fix 自带包内 SHA256SUMS 并入顶层清单。

## 三、并入 main 后的门（Go 有变 ⇒ 相关整包重跑）

main 侧 Go 变更包：internal/m8、internal/store、internal/model、internal/version、cmd/workpulse（identity／fileservice／repo 对 B5 tip 零差，无需重跑）。重跑读数见 gates.log：

- focused 图片套件（TestFeishuImageSlice1*，含新负测）PG strict：rc0（focus.log，175.384s）。
- m8 整包 PG strict（gates.log）：首跑脚本漏 -timeout 被默认 10m 门超时（B5 实测 1434s，非业务红）；补 -timeout 40m 重跑 1607.758s，两红：
  - TestFPMQueueRevocationTimeoutAndProjectionPG：内嵌 PG 6m 未就绪（stdout 在 READY=1 前关闭）——当时本席并发跑 KB 整包／刀／build，资源争用所致环境红；
  - TestOnlineDirectoryDebouncesFlapping：debounce 时序格，同并发负载窗口。
  两格隔离复跑（无并发负载）：rc0（19.846s，rerun.log）⇒ 判定负载敏感环境红，非产品回归。其余 m8 用例全绿。
- store 整包 PG strict：rc0（235.646s，gates.log）。
- version／model／workpulse（gates.log）：首跑红 TestExternalHelperPathsAndLockRemainBounded——r71 范围钉值测试（baseline 5c64fdb5）未含本片合法 helper 改动。处置（test-only 配套，单列供复核）：按既有逐切片 allowlist 范式在 internal/version/helper_0233_test.go 增补本片 8 条精确路径（package_release.py FORBIDDEN 增 feishu-media-private、feishu_media.py、hub_meta.py、unified_queue.py、test_driver_failure_faces.py B5 夹具根修一行、三新测试套），注释引 S-FEISHU-IMAGE-SLICE1 派单与 togpt60 b8ea94b3 复核坐标；requirements-runtime.lock 对 main 零差、未放宽任何断言。复跑：version ok 3.186s、model 无测试（rerun.log）；workpulse 单独 -timeout 40m 整包 PG strict ok 736.139s（WORKPULSE_RC=0，workpulse.log；首两轮 10m 超时为脚本时限不足，非业务红）。
- helper 定向三套（test_feishu_media／test_feishu_media_input／test_feishu_image_fullchain，并入后树）：55 tests OK（22.076s，HELPER_RC=0，gates.log）。
- helper 全门与浏览器双引擎已在 B5 于本片侧全绿（run-build-tests-final.log）；r71 侧全门在结项锚全绿（main c3423c47）；本批合并为纯自动三方合并（§首），未引入手工产品编辑。
