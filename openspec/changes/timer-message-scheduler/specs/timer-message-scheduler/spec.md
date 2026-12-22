## ADDED Requirements

### Requirement: TM-001 分任务调度
调度器 MUST 支持独立收件Agent、正文、间隔/每日/一次性计划、时区和启用状态。
#### Scenario: TM-S001 不同席位同时到期
- **WHEN** 两个任务分别指定不同席位且到期
- **THEN** 各自生成独立请求，并保持目标和正文一致。
#### Scenario: TM-S002 夏令时切换
- **WHEN** 每日当地时刻不存在或重复
- **THEN** 不存在的时刻跳过，重复时刻只执行第一次。

### Requirement: TM-002 崩溃恢复不重发
调度器 MUST 持久化发送意图和稳定request_id；发送中崩溃或结果未知后只查原请求。
#### Scenario: TM-S003 提交中重启
- **WHEN** 已写submitting但没有保存回执时重启
- **THEN** 仅执行原request_id状态查询，不再次发送正文。

### Requirement: TM-003 正式受理证据
调度器 MUST 验证原request_id及正式受理阶段，不把返回码零或普通sent文本当成送达证据。
#### Scenario: TM-S004 错误请求回执
- **WHEN** 回执request_id不匹配
- **THEN** 保留unknown，不报告accepted。

### Requirement: TM-004 安全启停与误期
调度器 MUST 独占数据库；空配置不发送，配置无效暂停，超过宽限的误期不补发。
#### Scenario: TM-S005 长时间停机
- **WHEN** 恢复时已错过宽限
- **THEN** 记录skipped并安排未来时刻，不集中补发历史提醒。
