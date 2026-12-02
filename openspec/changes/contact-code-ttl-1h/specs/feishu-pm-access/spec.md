## ADDED Requirements

### Requirement: FPM-009 确认码统一一小时策略
确认码生成与持久校验 MUST 共用identity包的六十分钟常量，文案一致；不延长存量码Expires。原每owner未到期码上限二十保持，包含已使用但尚未到期的码。

#### Scenario: FPM-009-S1 一小时与一次性
- **WHEN** 新码生成并在六十分钟到期前一微秒认领
- **THEN** 允许一次，第二次认领及到期时认领拒绝

#### Scenario: FPM-009-S2 校验上限
- **WHEN** 创建到期时间分别为now加六十分钟及六十一分钟的码
- **THEN** 前者允许、后者拒绝，生成端与校验端不可各自硬编码

#### Scenario: FPM-009-S3 并存计数不变
- **WHEN** 同owner跨Agent已有二十个未到期码且其中一个已使用
- **THEN** 第二十一个仍拒绝，其他owner不受影响；到期后释放槽位

#### Scenario: FPM-009-S4 文案和存量
- **WHEN** 页面生成新码或机器人返回绑定格式提示，已有十五分钟码到达原到期时刻
- **THEN** 新码说明六十分钟且一次性，旧码仍按原Expires拒绝，不迁移数据
