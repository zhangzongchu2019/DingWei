## ADDED Requirements

### Requirement: R70-INT-001 融合回归保留所有保护
r70 集成 MUST 同时保留逐帧异常隔离、内容归一、控制命令原生完成与统一usage；完整测试清单 SHALL 取并集，不以删除测试凑数。

#### Scenario: R70-INT-001-S01 异常控制输出之后继续普通投递
- **WHEN** 控制命令前有异常帧，随后收到原生result并再投普通消息
- **THEN** 两次投递完成、reader存活、两次usage累计；replay不能提前确认控制命令

### Requirement: R70-INT-002 晚到迁移保护现网账本
集成 MUST 验证已有0122的PG24账本晚到0120时只新增该条，旧摘要与applied_at不得改变；再次启动 SHALL 25条全跳过。

#### Scenario: R70-INT-002-S01 已施加高编号后补低编号
- **WHEN** 隔离PG先施加除0120外的现网24条，再运行r70完整迁移
- **THEN** Applied只有0120、旧24行不变，重跑Applied为空且Skipped为25
