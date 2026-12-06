## MODIFIED Requirements

### Requirement: N6-001 确定作废终态产生固定失败通知
Hub MUST 仅在可信目标/授权/代际或明确原生预提交拒绝证明不可达、且原投递事务落确定终态后建立固定通知。MUST 不带原正文、凭据或任意helper错误文本。时间/次数/队列压力不再是新终止或新失败通知的依据；历史原件不复活，已提交notice保持逻辑唯一。

#### Scenario: Helper 明确拒绝且 Hub 原投递尚未被注入
- **WHEN** 当前ACKv2对DeliveredAt存在、InjectedAt为空的原件报告经过预提交检查的session_unavailable且代际相符
- **THEN** 原确认拒绝与notice原子提交，再确认ACK，不把明确绑定不可用改为自动模型重放

#### Scenario: queue_full 已由 N-1b 建立失败通知
- **WHEN** 历史版本已提交原queue_full终态及notice
- **THEN** 原事实不改写，不复制notice；新queue_full走持久背压且不新建终态通知

#### Scenario: C5 升级前归档信不产生 N-6 通知
- **WHEN** dead原因是archived_pre_upgrade
- **THEN** 不进入失败通知allowlist或outbox
