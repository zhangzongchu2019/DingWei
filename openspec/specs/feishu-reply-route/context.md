# 基线与实现上下文
基线 2c16b482（r63）。routeToFeishu 在 hub.go:5243 只写 SQLite 出站队列；main.go:1097 writer 调 Send 再 Ack。飞书 SDK 带身份元数据，standard webhook Authenticated=false，不能全局改真。dispatchDefaultPersonalSession 在 hub.go:4205，粘滞 physical guard 关闭时放行，不能代替本单独立守卫。PG 身份迁移 0117、SQLite 0082 为原最大号；2026-11-23 已重核 main 与 r64a 均未占 0118／0083。实施变更 feishu-reply-route-a，B 不在范围。

## 当前实现与环境
产品／测试锚 0aedbd05d5caed4c55cf7d19e8316ab5e1b9dfdf。装配 cmd/workpulse/feishu_reply_route.go；Hub 入站／物理准入／补账 internal/m8/feishu_reply_route.go；PG 状态机与 HMAC internal/feishureply/；SQLite 引用／latch internal/store/feishu_reply.go。PG0118、SQLite0083（账本22／82条）是加性迁移。原生飞书通道且 FCS 关闭；配置默认关闭，所需域见 docs/runbooks/FEISHU-REPLY-ROUTE-A.md，密钥仅引用 WP_SECRET_KEY 管理位置，不在规格保存值。
自测 UID1001、Go1.22.2、Python3.12.3、Playwright1.56.1／Chromium141；报告 docs/reviews/feishu-reply-route-impl-a-20261123/REPORT.md。既有版本测试红项、逐名SKIP与三格真实飞书待授权均明列；等待独立复核，不视为发布验收。

REWORK-1 源锚 7f4b7966bae639f8803b12e5193242af5fd9128b：sameIntent 使用 hmac.Equal；正式负测 TestFR1PrepareFailureNoOutboundEnqueue 覆盖出站 Prepare 明确失败与提交不明，均零 Enqueue。增量证据入口 docs/reviews/feishu-reply-route-impl-a-20261123/rework1/REPORT.md；PG 故障暂停全飞书出口的代价见 runbook。空正文规范化不一致仅登记后续，不在本轮修。
