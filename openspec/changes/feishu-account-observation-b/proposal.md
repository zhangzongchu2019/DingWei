## Why
成功认证已经证明飞书账号与平台当前属主的关系，但本平台没有独立的近期账号观察和本人脱敏查看能力。本变更依据业主㊿-补157／159及组长 S-FEISHU-ACCOUNT-IMPL-B 派单，按冻结设计6b233430的B部分补齐被动采集与N3本人查看，避免将身份观察误当成提醒许可或跨应用身份合并。
## What Changes
- 成功认证后有界、可失败的PG观察；本人只读脱敏页面与API。
- 30天观察／7天最小审计清理，不改变原身份与登录结果。
## Capabilities
### New Capabilities
- feishu-account: FR1-009／010
## Impact
身份PG0119，SQLite不变。Hub／认证／OAuth适配与Console；不做新登录、绑定、解绑、提醒或跨app换算。
## 待确认假设
无新增认证入口；纯MCP ex-owner没有N3会话时仅采集。
## 待 PM 决策
无；真实飞书窗口仍须另批。
