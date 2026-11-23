# feishu-reply-route Specification

## Purpose
本变更把飞书私聊父消息的处理从无独立归属路由改为可信持久账本支持的回复路由，目的是避免按旧粘滞误投以及恢复后重复外发。涉及 Hub、飞书适配器和双库存储模块，不影响群聊和账号采集。

## Requirements
### Requirement: FR1-BASE 旧路径基线
未启用回复路由时 Hub SHALL 保留现有显式选择符和无父消息私聊行为。

#### Scenario: FR1-BASE-01 默认关闭
- **WHEN** 没有回复路由配置且消息没有内部守卫引用
- **THEN** 原有普通路由行为保持不变
