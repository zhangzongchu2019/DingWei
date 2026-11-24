## ADDED Requirements
### Requirement: N6-006 回程持久化当前发送席身份
Hub MUST 将 reply_to_origin 当前工作项入口冻结的 sourceAgentID 传给 durable 投递；MUST NOT 使用原请求发送席身份或事后同名查询补齐。

#### Scenario: N6-S006 A 请求 B 后 B 回程
- **WHEN** 已认证 A 向 B 发 expect_reply，B 的普通 assistant 输出走自动回程
- **THEN** A 收到的 durable reply.source_agent_id 非空且等于 B 的入口身份，不等于 A

#### Scenario: N6-S007 冻结身份缺失
- **WHEN** 工作项没有冻结发送身份
- **THEN** 不从同名新身份恢复来源，沿既有缺身份安全处理
