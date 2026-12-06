# inbox-progress-closure Specification

## Purpose
本能力约束 helper 收件生命周期观察的收口与显示投影：未知写入与提前返回必须收口、同源只读阶段投影、完成证据仅改变有界显示投影、分开展示且不延长新鲜度。由 helper-progress-close 变更归档形成；不改持久 ACK、不自动重发、不动冻结件。

## Requirements

### Requirement: HPC-001 生命周期观察必须收口
helper MUST 在所有持久admission_unknown写入后尽力收口progress为unknown；原生processed提前返回MUST收口观察terminal。观察失败不得修改或阻止原ACK结果，不得把仅processed旧收件回执伪装为模型入场。

#### Scenario: HPC-S001 两条提前返回
- **WHEN** 实际adapter收到unknown回执，或发现完整原生processed证据而提前返回
- **THEN** progress分别为unknown/terminal、真实待交付数为0；两分支分别删保护业务红，原ACK/回放规则不变

### Requirement: HPC-002 同源只读阶段投影
状态栏与P2a local_pending MUST 使用同一生命周期/观察阶段定义。admission_unknown与已观察原生完成不得算待交付；旧库存量dispatching SHALL只读重投影，不重放或重发。模型原生时间与终态事实不得由墙钟或usage补造。

#### Scenario: HPC-S002 升级旧库
- **WHEN** 旧库progress停dispatching而inbox为unknown，另含完整原生processed及其它席位
- **THEN** 本席待交付/结果不明各自准确、完成件排除；inbox与ACK原行不变且claim不增加

### Requirement: HPC-003 完成证据仅改变有界显示投影
Hub MUST 仅对认证本席及授权历史页中观察到的同ID turn_completed做显示排除，不写持久ACK或投递状态，不向查单/租约路径加I/O。保留旧inbox-progress/v1头，新增可选观测能力头选择v2；v2未知明细只含计入本次计数的闭集。未知明细超256而不能完整判定时MUST保守返回未知，不伪报精确数；每连接完成证据缓存不超过4096。

#### Scenario: HPC-S003 同ID而非另一席位
- **WHEN** 本席unknown闭集中一ID出现完成事件，或另一席位/旧连接发送同ID
- **THEN** 只排除当前认证本席的匹配ID，重复事件不重复扣；旧helper/v1继续原行为，旧Hub不收到未协商v2

### Requirement: HPC-004 分开展示且不延长新鲜度
View SHALL 以“已到盘未注入”展示真实待交付，以“结果不明N条”展示未观察完成的未知。加性projection_seq允许同一helper采样的只读细化，MUST保持连接/实例/采样单调校验且不得延长原新鲜期限。

#### Scenario: HPC-S004 同采样观察完成
- **WHEN** helper采样不变、Hub已观察同ID完成并推进投影序号
- **THEN** View减少结果不明数，重复/倒序投影不回增或续期，发送/重发/ACK行为不变
