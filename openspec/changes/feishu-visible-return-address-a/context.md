## 读取与范围
基434e151837100ff262ccfa994677940f6bafb2da。已读取 feishu-reply-route context/spec、活动 feishu-reply-route-a 设计与源码、AMR解析器。来源方案 fd6a09c83 的 HUB-ONLY/B-FIELD证据；实现经 S-FEISHU-ADDR-A 单独授权。
挂点 hub.go 普通私聊/选择符/成员/前缀路由已完成权限后入信封；feishu_sticky.go 选席复核后；feishu_reply_route.go 在HMAC/持久化前。实际渲染拒绝群聊、未认证入口、缺失sender/owner/bot与非文本消息。AMR共享原解析器被回合收集/工具正文调用。
