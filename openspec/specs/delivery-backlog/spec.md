# delivery-backlog Specification

## Purpose
本变更把接收端投递积压从发送方不可见改为经 helper 快照、Hub 权威队列合并后在 send.py 与 Console 统一呈现，目的是显示等待、新鲜度与长期积压且不改变投递结果。涉及只读聚合、身份绑定和兼容展示，不实施撤回、自动重发或后续状态机改造。

## Requirements

### Requirement: DBL-001 本席快照与加性附挂
helper MUST 只报告本席未确认注入的持久待处理数、忙态/长回合与最老等待龄，附挂既有ACK/心跳；观测异常不得阻断ACK、改变受理或触发重放。旧Hub SHALL 保持原行为。

#### Scenario: 未注入与已注入区分
- **WHEN** 本席和另一席共用库且含待处理、未知、已注入和终态行
- **THEN** 只计本席未注入行，异常样本为未知；原ACK和投递行为不改变

### Requirement: DBL-002 受权合并与新鲜度
Hub MUST 以真实连接/Agent绑定归属快照、拒绝旧连接和乱序重放，用自身权威队列合并七字段receiver_backlog；旧helper、缺失、过期或读取失败不得伪造新鲜零，不得泄露正文、私有代际或投递ID。

#### Scenario: 重连与失效
- **WHEN** 快照乱序、连接替换、过期或身份撤权后读取
- **THEN** 旧快照不能刷新新连接或向无权发送方泄露，独立视图的未知值为空且stale为true，既有回执/查单在快照未就绪时省略附加对象且不等待

### Requirement: DBL-003 统一呈现与兼容
send.py 与 Console SHALL 呈现同一合并对象，超30分钟提示、超4小时告警并可配置。仅观测，MUST 保持accepted/unknown/definitive_failure原rc与行为，不实施后续撤回或无限重试。

#### Scenario: 混合版本与超阈
- **WHEN** 新旧helper/send.py混用且排队年龄越阈或快照失效
- **THEN** rc与原基线相同，唯一权威字段可复核，未知不显示零，告警不终止投递或自动重发

#### Scenario: 积压读取挂起不拖慢原查单
- **WHEN** 新增积压查询延迟2秒或挂起，原双CLI幂等及托管WS查单继续执行
- **THEN** 原业务结果先返回且物理投递恰一次，缺失快照省略；显式--backlog只读复用原IPC，撤去无等待守卫必须业务红
