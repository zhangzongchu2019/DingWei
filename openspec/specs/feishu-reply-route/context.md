# 基线与实现上下文
基线 2c16b482（r63）。routeToFeishu 在 hub.go:5243 只写 SQLite 出站队列；main.go:1097 writer 调 Send 再 Ack。飞书 SDK 带身份元数据，standard webhook Authenticated=false，不能全局改真。dispatchDefaultPersonalSession 在 hub.go:4205，粘滞 physical guard 关闭时放行，不能代替本单独立守卫。PG 身份迁移 0117、SQLite 0082 为原最大号；2026-11-23 已重核 main 与 r64a 均未占 0118／0083。实施变更 feishu-reply-route-a，B 不在范围。
