# delivery-persistence Specification

## Purpose
本能力约束 helper 出站投递的持久化语义：传输时间与重试次数不终止原件、ACK 证据不回退、确定不可达与当前授权按事实判定、离线目标做有界事实复核。由 delivery-backlog-p2bc 变更（P2b 持久排队／封顶退避＋P2c 终止事实映射与队列满背压）归档形成；不改 ACK 协议本身、收件侧生命周期或已入场不回退语义。

## Requirements

### Requirement: DBP-001 传输时间与次数不终止
Hub MUST 对尚未确认helper持久收件的已受理投递保留原delivery_id/source_message_id，长期离线、transport年龄或重试次数到点不得自动dead；故障重启后SHALL按持久退避续投。原dead等终态不得自动复活。

#### Scenario: DBP-S001 长期离线与重启
- **WHEN** 原投递等待超过30分钟或尝试超过12次，Hub关闭再启动
- **THEN** 仍能按原ID传输，未产生时间到期失败通知，原dead行不变

### Requirement: DBP-002 ACK证据不能倒退
Hub/helper MUST 保留原ACK协议、代际与turn证据；已持久received、injected或model-admission-unknown不得因持久排队而自动回到模型提交。旧协议不可重试且无法证明未提交的失败SHALL原ID保留未知、不自动重投；晚到busy不得解除未知。未保存前queue_full可背压重排，但迟到拒收不得覆盖收件或入场证据。

#### Scenario: DBP-S002 迟到队列满
- **WHEN** 目标已持久收件或入场后到达旧queue_full ACK
- **THEN** 旧拒收无效，不重开原模型投递，不伪造失败通知

### Requirement: DBP-003 确定不可达与当前授权
Hub MUST 只凭可信身份/世代/删除/授权或已确认不支持事实终止传输并通知；暂时读取或网络错误不得解释为撤权。每次实际发送SHALL保持原目标身份与当前授权守卫。

#### Scenario: DBP-S003 同名重建与暂时失败
- **WHEN** 旧目标删除后同名新建，或仅查询临时失败
- **THEN** 不向新身份发送旧件；临时失败保留未知等待，不伪造目标删除

### Requirement: DBP-004 离线目标有界事实复核
Hub SHALL 通过独立维护路径按不可变目标身份分页复核未收件投递，每页最多100条、每轮带5秒查询context超时；查询错误保留等待。确认永久事实后 MUST 在同一事务内校验原身份、未收件阶段并写入终态及适用的原子通知，保持原通知来源与授权限制，不能覆盖并发到达的收件证据。

#### Scenario: DBP-S004 复核期间收到持久收件
- **WHEN** 维护扫描已取得候选，但终态事务前原件收到真实 queued ACK
- **THEN** 事务不改变收件状态、不新增失败通知；临时查询失败同样不作永久判断
