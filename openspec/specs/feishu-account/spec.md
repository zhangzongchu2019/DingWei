# feishu-account Specification
## Purpose
本变更把成功飞书认证后的账号资料从没有独立观察与本人查看改为有限期限的被动观察和脱敏只读展示，目的是方便本人核对已验证来源且保护账号隐私。涉及身份PG、认证适配与Console，不影响原登录、绑定和提醒权限。
## Requirements
### Requirement: FB-BASE 认证基线
系统 SHALL 保留原身份认证的归属与成功失败语义。
#### Scenario: FB-BASE-01 无观察
- **WHEN** 没有可用观察或观察写失败
- **THEN** 原成功认证仍成功，不增加身份绑定或提醒许可
