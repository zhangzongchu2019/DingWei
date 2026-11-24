# 上下文
冻结设计6b233430 §7。基dad976f7，之前没有独立近期观察表／本人查看接口。N3 Onboarding.HandleRegister／HandleLogin；OAuth extwire.Issuer完整结果；mcpgw ex-owner不具备新增N3登录。PG0118与SQLite0083属于A；本变更新增PG0119，SQLite不变。

## 当前实现与环境
产品1bf890237，产品／测试源6ff8ce6767839b533af68562b2b7ee2e52857d57。internal/feishuaccount是PG观察／服务端掩码／清理；internal/m8/feishu_account.go是可信上下文与N3只读页；identity.Onboarding成功回调和extwire完整签发Observer装配于cmd/workpulse。model.Message.FeishuAccount仅瞬态，bus.DBQueue容量256／有效2分钟，不进入SQLite或JSON。PG0119加两表，不改原认证和A迁移，SQLite无新增号。
配置DW_FEISHU_ACCOUNT_OBSERVATION_ENABLED默认0；bot证明复用A受控域与原生渠道校验，不要求A捕获开启。令牌不传入观察接口；密钥管理位置沿原认证，不新增secret。独立清理不依赖捕获开关。
测试UID1001、隔离HOME、PG strict，Go最终TMPDIR /tmp/b4g；Python3.12.3，Playwright1.56.1／Chromium141及用户目录WebKit2359 wrapper（API reported26.0），未装系统库、未获真实飞书窗口。证据入口docs/reviews/feishu-account-impl-b-20261124/REPORT.md。A历史FR1-009/010排除条款描述A增量，本能力实现冻结总设计中B的FR1-009/010，不把A旧排除验证器冒称在B树仍通过。
