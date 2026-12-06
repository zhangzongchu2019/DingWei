# 飞书图片入站第二片（post 富文本：文字＋多图 → 已验证席位）

## Why

业主实测（rulings ㊿-补266）：纯文字带井号 Agent 选择器可达；文字＋图片（post）时选择器失效、只能靠既有默认会话送达，且送达的是 post 原始 JSON（image_key 字符串），未走首片图片链路。业主㊿-补267 定「做第二片」。首片冻结设计 §7 已预写 post 处理规则（content_v2 优先、locale 选择进摘要、标签白名单、4 位置/10MiB、一次不可变派发），本片按该口径细化实现。设计件 qwen38mvb4/feishu-image-slice2-design-20261206 tip 1a5cff770 经组长核收，D-1～D-13 全部按推荐裁定；k31 独立复核另派（期限 2026-12-10T12:00Z），意见到后按意见调整。

## What Changes

- 新增 post 解析核心（扁平/locale 包装形状、content_v2 优先、标签白名单按原顺序渲染、有界拒绝不截断）。
- 选择器全角井号（U+FF03）在 parseSelector 单点归一，纯文字与 post 同规。**行为增量（D-1 已批）**：纯文字以全角井号开头者由默认会话改为显式选择；发布说明须写明。
- 绑定表加性扩展（PG 0127，已登记）：kind/text_content/parts_json 三列；post 每消息一行（image_key 空串复用既有唯一索引）；manifest v2；单图路径字节不变。
- Hub post 编排：受理→异步逐 part（位置≤4、累计≤10MiB、同 key 共用下载）→一次不可变发布→一次派发；部分失败＝文字＋成功图＋失败占位仍投；重放 first-wins。
- 能力 feishu_image_input_v2（post 统一要求）；v1 席位收 post 时文字保留＋不支持占位；helper resolver 多图、驱动原生多图输入。
- 独立开关 DW_FEISHU_INBOUND_POST_ENABLED 默认关（须首片开关同开）；关时零新路由零行为变化。
- 控制命令 post 整条安全拒绝（D-13，零下载零执行）；群聊 post 明确拒绝（D-11）；回复通道 post 透传（四 text 硬门不动）。

## Impact / 非目标

基线 main 84e9181168d7db92a21eca2fdf4b994210ba312d。不并 main、不部署、不改 VERSION（归 r74，版本位组长分配）。群聊、出站、回复通道 post、视频/media 下载均不在本片。真飞书端到端由组长安排业主验收（开关默认关，验收只对指定席位开），不在实现交件内。fileservice 零改动、无新 SQLite 迁移。

## 待确认假设

- A1：content_v2 接收确切形状以官方文档为据，开工时用授权只读采样复核；本席不自行取现网正文。
- A2：各 Claude 席 CLI 版本不低于首片已验（2.1.215；组长席 2.1.234 代测 PASS）。
- A3：迁移号 0127 已按组长裁定登记（0124 联系人 B、0125 首片、0126 lite 已占）。
