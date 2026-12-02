# Why

r70已切换现网，PM确认码需要更长的认领窗口，既有GroupReplyMCP失败也已有独立复核通过的helper回执修复。本次只集成两件批准的SOURCE，保留原授权与持久投递保护，独立记录允许清单审计和版本位，使用同一干净SOURCE重跑整门，避免把旧红例外带到修复后的发布中。

# What Changes

- 从74bd0fbf依序no-ff合入f6138427（PASS47478b0c）与7b9bc84a（PASSa7b4323e）。
- 只加test_delivery_status.py的精确允许清单审计，随后独立抬Hub/helper为0.2.3.55，lastReleased为0.2.3.54。
- 锁定Python的TestGroupReplyMCP必须绿；完整双profile、PG strict及全量浏览器在同一SOURCE验证。

## 需求来源

opus50tc2k.zzc正式令a833e3145c1f414bbfa4a9a7041d5d07，R70.1-INTEGRATION，基74bd0fbf，期限2026-12-02T10:30Z；裁定㊿-补242/243。被审输入及独立PASS坐标均在工蜂wego-ai/dingwei可读取；预派b6b4cb77只作历史本地试合，不直接当正式候选。

## 待确认假设

无新增产品假设。观察期若收到回退停令，立即停在本地不推；本单不替prodops确认观察通过或修改预发脚本。

## 待 PM 决策

无。本单不并显示名c8046371或注销0dd4b352，即使后续到PASS也需另令。
