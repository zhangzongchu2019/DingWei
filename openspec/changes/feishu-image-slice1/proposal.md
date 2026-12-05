# 飞书图片入站首片（业主私聊单图 → 已验证可看图席位）

## Why

当前飞书图片消息只携带 image_key 字符串，Agent 看到字符串不等于拿到图；多个可信回复通道还限定 text。业主㊿-补245 把图片收发定为 P1、目标三个工作日；㊿-补255 按建议 A 定 D2～D4（PNG/JPEG、单张 5MiB、每条 4 位置/总 10MiB、平台 7 天/缓存终态 24h、部分失败照常派发并明确缺图）。完整设计已由 coder56 冻结（a8db63c8）并经 togpt60 复核 PASS（b3194642，含首片收窄建议）。本变更按复核建议把范围收窄为首片：只做业主飞书私聊发来的单张图片入站，交给已验证可看图的席位；其余通道、多图与出站一律安全拒绝并明确提示，留后续片。原身份、ContentSHA、各通道鉴权与四个 text 硬门全部保留，不扩大可达范围。

来源：[业主裁定 ㊿-补245/㊿-补255](https://git.code.tencent.com/wego-ai/dingwei/blob/main/docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md)；派单 dw-dlv_f41bdf65c0c7ff493f1776df58230200；冻结设计 coder56solzzc/feishu-inbound-image-design-20261202 a8db63c8（docs/design/feishu-inbound-image/DESIGN.md）；复核 review/togpt60lunazzc/feishu-image-design-review-20261202 b3194642。

## What Changes

- 新增入站图片校验核心（typed image_key 解析、PNG/JPEG magic/MIME/完整解码、宽高均 ≥10px、单张 ≤5MiB、总像素 ≤16Mi、清单绑定）。
- 新增私有媒体资源类别 feishu_private_media（服务认证窄 handler、私有 DB 字节、7 天 TTL、tenant 256MiB/总 1GiB 配额、无公共 URL）。
- 新增原消息有界取图器（固定官方 GET resources、原 bot tenant token、禁跳转、SDK 缓冲前流式硬上限）。
- 新增 Hub 绑定表 np_feishu_media_binding（PG 迁移 0125，加性）：pending→stored→dispatched 状态机，按 (bot_channel_id,message_id,image_key) 幂等，墓碑覆盖去重窗口，崩溃可恢复。
- 入站派发接线（功能开关默认关、仅批准测试席位）：先存后绑再派发一次，安全拒绝矩阵＋发送者提示；四个 text 硬门原样不动。
- helper 协商 feishu_image_input_v1、私有缓存与 Claude/Codex 原生图片输入（B2/B3，后续批）。

## Impact / 非目标

基线 main 1d5941bc690182d7c54250833e665229f9614cb5。本变更不并 main、不部署、不读现网数据、不新开通凭据/scope（需要则先列请示）、不改 VERSION（发布版本位由组长分配）。群聊图片、post、多图、视频/sticker/合并转发、出站 send.py/回合出图、外部 MCP 图片客户端均不在首片，安全拒绝并提示。真飞书端到端不在首片交件内（需批准测试租户/应用与操作者）。

## 待确认假设

- A1：飞书下载 scope im:message:readonly 现网实际授权 UNKNOWN，由 prodops 按设计 §2.2 只读取证；首片代码与 fake-API 测试不依赖现网 scope。
- A2：Claude 真 CLI 看图本席登录态不可用（Not logged in），已请组长指定 Claude 测试席；Codex 0.173.0 app-server 已实测 3/3 真看图 PASS。未验证席位类型走安全拒绝。
- A3：迁移号 0125 按组长 2026-12-03T15:15Z 登记口径取下一可用（0123 归文件树 B、0124 归联系人 B）。

## 待 PM 决策

D2～D4 已按㊿-补255 建议 A 批准，不再重复请求。首片范围收窄、功能开关默认关、版本位分配与真飞书端到端排期由组长定。
