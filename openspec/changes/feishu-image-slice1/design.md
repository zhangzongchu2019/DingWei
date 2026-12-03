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

## 待外部

飞书 scope im:message:readonly 现网只读取证（prodops）；Claude 测试席（组长）；版本位（组长）；真飞书端到端（另单授权）。
