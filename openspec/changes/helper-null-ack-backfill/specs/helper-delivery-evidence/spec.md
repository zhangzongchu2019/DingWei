# 收件 NULL 来源回填增量

## ADDED Requirements

### Requirement: HNB-001 NULL 来源只凭自身完整原始 meta 回填
Helper MUST 仅在行自身持久 envelope 的 meta 同时含 delivery_ack_protocol、processing_mode、ack_generation 三字段、meta.delivery_id 与行键 delivery_id 一致、且三值经既有 delivery_protocol 校验合法时，把行内 NULL 的 ack_protocol／processing_mode／ack_generation 回填；回填 MUST 发生在启动恢复的状态映射与补 ACK 循环之前，以及 claim_next／claim_recovered 两条 dispatch 认领之前。已 processed 的 NULL 行回填后 MUST 经既有幂等 outbox 路径补发 queued／injected／processed，保留原始时间戳。meta 缺任一字段、delivery_id 不一致、取值非法、envelope 不可解析或 envelope／meta 非对象的行 MUST 维持 NULL 来源、不获任何 ACK，且其既有 dispatch 行为不变；回填不得使任何历史行形状导致启动失败。非 NULL 行来源 MUST 不被覆盖；cancelled 行 MUST 不参与回填；不得新增 schema 或迁移；不得从新到线路重复投递的 meta 重标历史行。Hub 对同一 processed ACK 的重复接收 MUST 不改变持久投递状态（真实 Hub 回环实证）。

#### Scenario: HNB-S001 完整 meta 的 NULL processed 行
- **WHEN** 迁移遗留行 state=processed、turn_outcome=completed、生命周期证据齐全而三字段 NULL，envelope meta 三字段齐全且 delivery_id 与行键一致
- **THEN** 启动即回填并经真实 Hub 回环补发 queued／injected／processed 全链，Hub 到达 processed／completed 且保留 helper 原始时刻；撤掉回填即红在该业务断言

#### Scenario: HNB-S002 meta 不全或不一致
- **WHEN** NULL 行 meta 缺三字段之一、或缺 delivery_id、或 delivery_id 与行键不一致、或取值非法（协议非 1/2、v2 非 driver、代次小于 1）、或 envelope 不可解析／envelope／meta 非对象
- **THEN** 行保持 NULL、outbox 零新增、重启不补 ACK；放宽任一条件即红在该具名断言

#### Scenario: HNB-S003 dispatch 前回填
- **WHEN** NULL received 行 meta 完整一致，被 claim_next 或 claim_recovered 认领
- **THEN** 认领事务内先回填再转 processing，其后 admitted／processed 生命周期正常产生 injected／processed ACK；meta 不全者照常认领但保持 NULL、零 ACK

#### Scenario: HNB-S004 重复 ACK 无副作用
- **WHEN** 全链已确认后，helper 在真实回环连接上逐字节重放同一 processed ACK
- **THEN** Hub 持久状态（state／processed_at／turn_id／turn_outcome）不变、仍回 confirm，helper cursor 不变；事件按既有设计重发当前最大阶段不构成状态副作用

#### Scenario: HNB-S005 二次重启幂等
- **WHEN** 回填并确认全链后再次重启 helper
- **THEN** enqueue 经 outbox 主键与 cursor 去重，零重复入队、零重复出站
