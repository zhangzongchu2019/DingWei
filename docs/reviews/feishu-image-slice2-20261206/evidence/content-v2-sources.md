# content_v2 形状与优先级 —— 官方出处（B1 解析依据）

核证日期：2026-12-06T21:0xZ（UTC，web 检索＋原文抽取）。

1. 接收消息内容结构（官方）：https://open.feishu.cn/document/server-docs/im-v1/message-content-description/message_content
   原文要点："The md tag only appears in content_v2, which preserves the original Markdown content and format to the greatest extent — using content_v2 is [recommended]"。
   ⇒ md 标签只在 content_v2；content 是降级形态（md 被拆成 text、列表压平）。
2. 发送消息内容结构（官方）：https://open.feishu.cn/document/server-docs/im-v1/message-content-description/create_json?lang=zh-CN
   原文要点："md 标签在 content_v2 字段中会被完整保留，可获取原始 markdown 内容，推荐优先读取 content_v2 字段"。
3. 接收消息内容（官方文档镜像）：https://feishu.apifox.cn/doc-1945309
   post 形状：{"title":…, "content":[[{"tag":"text",…},{"tag":"a",…},{"tag":"at",…}],[{"tag":"img","image_key":…}],…]}；
   content 为段落数组（每段是对象数组）；img 标签带 image_key；title 仅富文本支持。
   content_v2 与 content 同为顶层二维段落数组（兄弟字段），标签集 text/a/at/img/media/emotion/code_block/hr/md。

实现口径（internal/inboundpost/post.go）：content_v2 存在则优先（顶层兄弟段落数组），否则回落 content；
locale 包装（zh_cn/en_us/…）按 FeishuPostPreferredLocale 选择；标签白名单渲染、原顺序保持；
md 标签按原文文本渲染（不执行任何标记语义）；未知标签有界拒绝不截断。单测见 internal/inboundpost/post_test.go。
