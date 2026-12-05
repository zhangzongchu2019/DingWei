# 设计引用与首片收窄

完整设计冻结于 coder56solzzc/feishu-inbound-image-design-20261202 a8db63c8（docs/design/feishu-inbound-image/DESIGN.md），经 togpt60 复核 PASS b3194642。本变更不重复设计正文，只记录首片收窄与实现决策。

## 首片收窄（按复核建议）

- 只做业主飞书私聊（ChatPersonal、IngressFeishuWSAuthenticated）单张 image 入站；群聊/post/多图/视频/sticker/合并转发/出站一律安全拒绝并提示。
- 四个 text 硬门（r9_pm_reply.go:63、feishu_return_address.go:37、feishu_reply_route.go:102、store/spec_clarification_inbound.go:38）原样不动。
- 功能开关默认关，仅批准测试席位名单可启用；首片不部署、不开现网。

## 实现决策

- 绑定表状态机 pending→stored→dispatched，failed/expired 墓碑；按 (bot_channel_id,message_id,image_key) 唯一索引幂等。pending 为受理持久记录，崩溃后由 RecoverableMediaBindings 续投；已 dispatched/terminal 不重投。
- 私有存储复用 clarification_image 的服务认证窄 handler 模式，独立表 feishu_private_media，不复用通用文件 get/head（仍冻结）。
- 取图器在 SDK ReadAll 前流式硬上限（v3.9.7 MessageResource.Get 先缓冲 RawBody），专用有界读取，不改全局文字客户端。
- 迁移号 0125（组长 2026-12-03T15:15Z 登记，下一可用）；schema 与 internal/identity/feishu_inbound_media.sql 逐字节相同。注释内不得含分号（identitytest 按分号切分后再剥注释）。

## 接线批实现决策（B1 wiring）

- 0125 同批加性补列 app_id/content_sha/manifest_json（均 NOT NULL DEFAULT ''，未发布、无存量行）；Accept 要求 app_id 非空＋content_sha 64 hex，Complete 要求 manifest_json 非空 ≤8192 并逐字持久化。0125 已在绑定表批计入账本（总 27 条／Hub 域 26 行／67 表）；本补列不新增迁移号，账本计数不变。
- MediaManifestSHA 对 CanonicalJSON() 的精确字节取 SHA256（json.Encoder SetEscapeHTML(false)、结构体声明序、去尾换行），对齐冻结设计 §4.1「helper 按随包精确字节复算、不二次格式化」。helper 侧（B2）按同一 canonical 字节复算。
- 非回复原生私聊消息在基线 model 中无持久 event ID；Manifest.EventID 留空、不伪造。消息级重放去重靠入站唯一键＋绑定唯一键 (bot_channel_id,message_id,image_key)。
- 派发复用现有路由链（占位文本走 no-prefix 粘滞/默认单席），不新建路由。绑定 dispatched 必须落到持久 session_delivery（delivery_id 非空）；因此目标席位须为可靠 helper（deliveryACKV1）。测试夹具按既有 r14Env.online 范式置 deliveryACKV1/helperReady，否则 Hub 走 legacy 直写、无持久行、绑定无法 dispatched。
- 崩溃窗口：stored 绑定先只读查已存在 delivery（FindFeishuStickyDeliveryBySource，绝不新建粘滞操作），命中即绑；未命中才派发一次。控制任务＋粘滞＋信封 claim 三层去重保证不产生第二投递。
- 功能开关 DW_FEISHU_INBOUND_IMAGE_ENABLED=1 才启用；Fake/Stub/nil 网关排除；服务缺失 fail-closed 拒绝。通知发送者用确定性 request identity（feishu-image:bindingID:text），重试不重复通知。

## 待外部

飞书 scope im:message:readonly 现网只读取证（prodops）；Claude 测试席（组长）；版本位（组长）；真飞书端到端（另单授权）。
