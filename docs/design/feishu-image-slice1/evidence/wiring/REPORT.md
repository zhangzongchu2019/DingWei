# B1 入站派发接线批（wiring）

状态：候选，待独立复核。基线 main 1d5941bc。本批把已交的校验核心／私有存储／取图器／绑定表接成「受理→有界取图→私有保存→绑定→派发一次」的入站闭环，并加功能开关、安全拒绝矩阵、发送者提示与崩溃恢复。不并 main、不部署、不改 VERSION、不新开通凭据/scope。

## 交付物

- internal/m8/feishu_inbound_image.go：入站 orchestrator。hook 挂在 dispatchClarificationReply 之后、`if h.Repo == nil` 之前；开关 ON＋IngressFeishuWSAuthenticated＋DirectionIn 才进入；FeishuReply≠nil 交回原回复通道；文本消息交回原路由。图片证明门 feishuImageProof 镜像 contactPrincipal（持久 FeishuContact 权威、digest 核、bot/app/tenant/sender/message/user）。受理持久 pending 绑定→ack「已受理图片，正在处理，结果将另行反馈。」；重放按状态收口（dispatched 静默、failed/expired 稳定提示、pending/stored 续投）。有界 worker（全局 2 信号量、每发送者 1 互斥、inflight 去重、backgroundWork owned）。取图 ≤3 次/30s 预算，永久 400/403/404＋策略错不重试，Retry-After 尊重。Put ≤3 次/15s→回执完整性交叉核→Manifest{V:1}→Complete→派发。派发前只读查已存在 delivery（崩溃窗口），命中即绑；未命中才 h.Dispatch 一次（占位文本走原路由链）；非 ack 回复→终态 failed＋转告发送者；轮询 5×200ms 绑 delivery→MarkMediaDispatched；否则留 stored 由 reconcile 续绑（控制任务＋粘滞＋信封 claim 三层去重保证不产生第二投递）。StartFeishuInboundImageRecovery 启动＋30s ticker 恢复 pending/stored。
- internal/m8/feishu_media_client.go：HTTPFileTicketIssuer.PutFeishuMedia/ReadFeishuMedia（Bearer、禁跳转、回执与本地 Validate 交叉核、tenant 正则、id 64hex）。
- internal/m8/hub.go：feishu import；Hub 字段 FeishuInboundImageEnabled/FeishuImageNoticeSender/FeishuImageTokens/FeishuImageDownloader（测试缝）/feishuImageMu/Inflight/SenderLocks/Sem/RecoverOnce；hook 插入。
- internal/store/feishu_sticky.go：FindFeishuStickyDeliveryBySource（只读 session_delivery by source_message_id，绝不新建粘滞操作）。
- internal/feishu/feishu.go：LarkGateway.ResourceToken（SDK GetTenantAccessTokenBySelfBuiltApp 官方端点）；MultiGateway.ResourceToken(ctx, botChannelID)。resourcedownload.go：ResourceStatusError{Code,RetryAfter}（Unwrap→ErrResourceStatus）、retryAfter 解析钳 [0,30s]。
- internal/fileservice/service.go：挂载 /internal/files/feishu-media（FeishuMediaHandler，服务认证）；RunSweeper 启动＋tick reclaimFeishuMedia（DeleteExpiredFeishuMedia，Manager.Clock）。
- internal/identity：0125 同批加性补列 app_id/content_sha/manifest_json（见下）；MediaBinding/MediaAsset 增字段；Accept/Complete 校验。
- internal/inboundimage/image.go：Manifest 增 V（首字段，ManifestVersion=1）；CanonicalJSON()（json.Encoder SetEscapeHTML(false)、结构体声明序、去尾换行）；SHA()=sha256(CanonicalJSON())（对齐设计 §4.1）。
- cmd/workpulse/feishu_inbound_image.go：configureFeishuInboundImage（DW_FEISHU_INBOUND_IMAGE_ENABLED=1 才启用；Fake/Stub/nil 排除；token source 断言；notice sender 经 SendPilotQuestion＋DeriveRequestID）。main.go 接线＋StartFeishuInboundImageRecovery。
- openspec/changes/feishu-image-slice1：tasks T-06/T-07 勾选、design 接线决策、spec FIS-005 补 SHALL/MUST（strict rc0）。

## 0125 同批加性补列（未发布）

绑定表批已交 0125（pending→stored→dispatched）。本批为把 manifest 精确字节与身份随绑定持久化，同批加性补三列 app_id/content_sha/manifest_json（均 NOT NULL DEFAULT ''）。0125 未发布、无存量行，补列不改迁移号、账本计数不变（总 27 条／Hub 域 26 行／67 表）。schema 与 internal/identity/feishu_inbound_media.sql 逐字节相同（cmp 核过）；注释内无分号（pgschema 按分号切分）。Accept 要求 app_id 非空＋content_sha 64 hex；Complete 要求 manifest_json 非空 ≤8192 并逐字持久化。

## ManifestSHA 对齐设计 §4.1

原 SHA() 为 NUL-join；本批改为对 CanonicalJSON() 精确字节取 SHA256，使 helper（B2）可按随包精确字节复算、不二次格式化 JSON。Manifest.EventID 对非回复原生私聊消息留空（基线 model 无持久 event ID），不伪造；消息级重放去重靠入站唯一键＋绑定唯一键。

## 关键修复：测试夹具须建模可靠 helper

现象：HappyPath/Recovery 两用例绑定卡 stored、delivery_id 空、session_delivery 0 行，但粘滞 op accepted、信封 claim 存在。
定因：imgFixture 的 agent WS 客户端未置 deliveryACKV1/helperReady，Hub routeToSession 判 reliable&&!deliveryACK 且端点无持久 deliveryACK 能力→走 legacy 直写（c.write），不产生持久 session_delivery、不设 delivery_id。绑定 dispatched 必须落持久 delivery（设计 §4.1 delivery ID 入绑定），故目标席位须为可靠 helper。产品逻辑对受支持目标类正确；缺口在夹具。
修法：按既有 r14Env.online 范式，dial＋waitSessionOnline 后等稳定连接 ID（metricsAgentID==agID），再置 client.deliveryACKV1=true、helperReady=true。修后 durable_queued、绑定 dispatched、恰一投递，8/8 绿。

## 关键修复：New() 须初始化新增 Hub map

现象：m8 整门 TestNewInitializesEveryHubMap 红——feishuImageInflight、feishuImageSenderLocks 两个 map 字段 New() 后为 nil。
定因：orchestrator 原只在 feishuImageMu 下惰性建 map，但 hub_init_test.go 用反射要求 New() 后所有 map 字段非 nil。
修法：New() 结构体字面量加 feishuImageInflight: map[string]bool{}、feishuImageSenderLocks: map[string]*sync.Mutex{}（惰性判空保留作防御）。修后该用例绿。

## 撤修刀（红在业务断言，恢复绿）

环境：官方 Go 1.22.2，PG strict，隔离 HOME、短 TMPDIR（15 字节），-p 1。刀在主工作树以字节保存/还原（接线文件未跟踪，不用 git checkout）。原始日志 knives-K1-K7.log、knife-K8.log。

| 刀 | 撤掉的守卫 | 必红业务断言 | 恢复 |
|---|---|---|---|
| K1 | 取图 message/key 绑定（DownloadImage 用 cur.ImageKey 冒充 message_id） | feishu_inbound_image_test.go:276 IMAGE_DOWNLOAD_NOT_MESSAGE_KEY_BOUND | ok rc0 |
| K7 | 崩溃窗口已存在 delivery 只读预检（删 feishuImageDispatch 预检块） | feishu_inbound_image_test.go:494 RECOVERY_CREATED_SECOND_DELIVERY | ok rc0 |
| K8 | 占位文本私有性（image_key 追加进占位） | feishu_inbound_image_test.go:291 IMAGE_RESOURCE_KEY_OR_FILE_ID_LEAKED_TO_ENVELOPE | ok rc0 |

说明：K8 首次尝试把 image_key 插进占位中部，红在 IMAGE_PLACEHOLDER_NOT_ROUTED（占位形状断言，line 288）而非私有性断言；为精确命中私有性守卫，改为把 image_key 追加在完整占位之后（占位子串仍匹配），红在 line 291 泄漏断言。两段日志均保留。K2/K3（尺寸下限/流式硬上限）已在校验核心批与取图器批覆盖（b1-validation/KNIVES.md、DOWNLOADER-KNIVES.md）。

## 门（官方 Go 1.22.2，PG strict，剥继承变量、隔离 HOME、短 TMPDIR、-p 1 串行）

剥继承 SH_/DINGWEI_ 变量、隔离 HOME、短 TMPDIR（15 字节）、官方 Go 1.22.2、PG strict（HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0）、-p 1 串行。

| 包 | 结果 | 用时 |
|---|---|---|
| internal/inboundimage | ok rc0 | 0.048s |
| internal/feishu | ok rc0 | 0.451s |
| internal/fileservice | ok rc0 | 11.250s |
| internal/store/migrate | ok rc0 | 360s |
| cmd/workpulse | ok rc0 | 1180.768s |
| internal/m8 | 首轮 rc1（仅 TestNewInitializesEveryHubMap，已修，见上）；复跑 ok rc0（m8-rerun.log） | 复跑 1247.261s |
| internal/identity | 三跑整包各间歇红一个不同的 R31 admin PG 并发用例（context deadline，与本改无关，隔离单跑均绿；见 IDENTITY-FLAKE-NOTE.md）；本批 feishu 绑定用例三跑全绿 | 922／903／637s |

质量闸：repo-boundary-gate rc0、dependency-ratchet rc0、tenant-isolation-gate rc1（切片级阻断，见 TENANT-ISOLATION-GATE-FINDING.md，需组长/乙域裁定）。openspec validate feishu-image-slice1 --strict rc0。

说明：identity 三跑整包各红一个不同的 R31 admin PG 并发/事务用例（NodeProjectionFailureRollsBackAudit／ConcurrentRevokeFirst／ConcurrentRevokeListFirst），均 admin_agents_tx_test.go、context deadline exceeded、隔离单跑绿（15.130／4.216／14.302s），为慢宿主负载敏感flake簇，与本批 feishu 绑定改动无关（本批未改 admin agent 代码）；绑定表批 identity 整包曾 939s 绿。m8 首轮唯一红 TestNewInitializesEveryHubMap 已修、复跑整包 rc0。run-build-tests 整门当前被 tenant-isolation-gate 阻断（切片级待裁，见 finding），非本接线批功能问题。

## 非目标/待外部

四 text 硬门原样不动；群聊/post/多图/视频/sticker/合并转发/出站安全拒绝。飞书 scope im:message:readonly 现网只读取证（prodops）；Claude 测试席（组长）；版本位（组长）；真飞书端到端（另单授权）。B2 helper 传输/缓存、B3 驱动 typed 输入、B4 全链路＋浏览器双引擎为后续批。
