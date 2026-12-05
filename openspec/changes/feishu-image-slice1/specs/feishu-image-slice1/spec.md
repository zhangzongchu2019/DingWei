# 飞书图片入站首片

## Purpose

本变更把业主飞书私聊发来的单张图片按原身份与路由鉴权取图、校验、私有保存并绑定一次投递，交给已验证可看图的席位；其余通道、多图与出站安全拒绝并明确提示。目的是让 Agent 真正拿到图而非 image_key 字符串，同时不减弱任何原鉴权、内容摘要与通道边界。涉及 Hub 入站、私有文件服务与 helper/驱动；不改变既有 text 通道授权与发行版本含义。

## ADDED Requirements

### Requirement: FIS-001 原生来源与内容绑定
首片 MUST 只从已验证的原生 image 消息（ChatPersonal、IngressFeishuWSAuthenticated、content 仅一个合法 image_key）解析图片，保留原 ContentSHA，另以 MediaManifestSHA 绑定 bot/app/tenant/sender、message/event ID、原摘要与校验后字节摘要；不得将 image 改成 text 绕过校验，不得跨消息/跨应用拼接 image_key。

#### Scenario: FIS-S001 原生单图
- WHEN 匹配 bot/app/tenant 的私聊单图事件到达
- THEN 保留原摘要并从同消息提取资源；客户端自报可信字段不能授权

#### Scenario: FIS-S002 跨消息资源键
- WHEN image_key 属于另一消息或应用
- THEN 拒绝且不跨应用重试，不把资源 key 当凭证

### Requirement: FIS-002 原消息有界取图
Hub MUST 用原接入应用按 message_id 与匹配 image_key 取 type=image，下载前核授权，读取在 SDK 缓冲前受字节与并发上限约束，禁止任意 URL/跳转传授权；不得向 helper 交应用凭据。

#### Scenario: FIS-S003 超限 body
- WHEN 响应超过单张硬上限或无 Content-Length
- THEN 在 SDK ReadAll 前截断并关闭连接，不无限 drain

### Requirement: FIS-003 图片校验与最小尺寸
新入站图片 MUST 按 PNG/JPEG 白名单完整校验（magic、MIME、容器结束、DecodeConfig 与完整解码一致），宽高均至少 10 像素、至多 8192，总像素 ≤16Mi，单张 ≤5MiB；拒绝微图而非自动放大，不信扩展名。

#### Scenario: FIS-S004 微图拒绝
- WHEN 9×10、10×9 或 9×9 图片进入新链路
- THEN 不向模型提交图片字节并向发送者显示明确失败

#### Scenario: FIS-S005 边界图片
- WHEN 合规 10×10 PNG/JPEG 且未超限
- THEN 允许进入后续受权输入流程

### Requirement: FIS-004 私有资源与投递绑定
图片 SHALL 存在独立私有资源类别 feishu_private_media（服务认证、私有 DB 字节、7 天 TTL、tenant 256MiB/总 1GiB 配额、无公共 URL）；Hub 绑定表以 pending→stored→dispatched 收口，按 (bot_channel_id,message_id,image_key) 幂等，failed/expired 墓碑覆盖原 delivery 去重窗口；通用文件 get/head 仍冻结。

#### Scenario: FIS-S006 事件重放只一次
- WHEN 同一原事件重放
- THEN 不重复下载、不重复派发；已 dispatched 返回同一结果，墓碑不复活

#### Scenario: FIS-S007 其他席位读取
- WHEN 另一席位或代际请求该 asset
- THEN 拒读；不回公共 URL 或其他缓存路径

#### Scenario: FIS-S008 崩溃恢复
- WHEN Hub 在受理后、派发前崩溃重启
- THEN pending/stored 绑定被恢复续投，已 dispatched/terminal 不重投

### Requirement: FIS-005 安全拒绝矩阵与发送者提示
首片 SHALL 对群聊图片、post（含单图 post）、多图、视频/sticker/合并转发、非 PNG/JPEG、超限/微图、未协商 helper/未验证席位一律安全拒绝并给明确提示，MUST NOT 静默丢失或下载未授权资源；联系人/R9/FR1/规格澄清/回发地址通道的原 text 硬门原样不动。

#### Scenario: FIS-S009 群聊或多图
- WHEN 群聊图片或多图/post 到达
- THEN 拒绝并提示「请私聊发送单张 PNG/JPEG 图片」，不下载

#### Scenario: FIS-S010 未验证席位
- WHEN 目标席位未验证可看图或未协商 feishu_image_input_v1
- THEN 给占位「该席位尚不支持图片，请升级或发送文字说明」并告知发送者，不送二进制

### Requirement: FIS-006 功能开关与原行为保留
新功能 SHALL 由默认关闭的开关控制，仅经批准的测试席位名单可启用；开关关闭时全路径维持基线行为，不提交新资源。图片永不触发控制命令或 PM 决定；原身份/目标冻结/编组可达/显式目标/粘滞规则保留。

#### Scenario: FIS-S011 开关关闭
- WHEN 功能开关未开
- THEN image 消息按现状处理，不取图、不提交新资源、不改既有 text 行为
