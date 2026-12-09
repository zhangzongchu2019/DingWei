## MODIFIED Requirements

### Requirement: INB-002 admitted 长尾只读对账

系统 MUST 对 admitted 长尾提供可见告警与只读对账入口，显示原 delivery/turn、入场年龄、最后进展和缺失证据；历史与当前运行 MUST 分栏。该入口 MUST NOT 重发或修改 processed。对账 item MUST 纯加性序列化持久终态证据 turn_outcome、ack_protocol、processing_mode（无 schema／迁移改动），并 MUST 支持可选 ids 查询限定（重复或逗号分隔，去重后上限 200）；带 ids 时只回本席这些 ID 的行，不带 ids 时回全量且行为与旧版一致。授权边界 MUST 保持逐席只读（仍只能取本席），旧客户端 MUST 能忽略新字段正常解码。

#### Scenario: 长尾缺少终态证据
- **WHEN** admitted 记录超过可见告警阈值且无终态证据
- **THEN** owner 可读取诊断信息，入口无重投动作，delivery 状态不变

#### Scenario: 加性终态字段与 ids 限定
- **WHEN** 本席存在已 processed 的 v2/driver 投递，owner 分别以无 ids、ids=本席ID、ids=他席ID 请求对账
- **THEN** 无 ids 回全量且每条 processed 行带 turn_outcome/ack_protocol/processing_mode；ids=本席ID 只回该行；ids=他席ID 回空集，他席行任何情况下不可取；只解旧字段的旧客户端解码不报错且旧字段不变

#### Scenario: 撤掉席别限定
- **WHEN** 从对账存储查询撤掉 session_name 席别限定
- **THEN** 契约测试在「cross-seat ID must not be fetchable」具名断言红；恢复即绿
