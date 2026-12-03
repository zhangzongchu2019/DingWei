# helper-control-commands Specification

## Purpose
本变更把原生斜杠命令作为普通信封等待 replay从原有处理改为owner 认证的串行控制帧与原生 result 回执，目的是正确执行会话控制并按驱动实例累计普通及控制用量。涉及Hub 来源绑定、helper 控制队列和各 CLI 驱动模块，不影响普通消息投递、Agent 授权边界与未知结果不重放。

## Requirements

### Requirement: HCC-001 精确命令与认证来源
Hub 和 helper MUST 仅对 trim 后恰等于四条白名单的正文执行控制，且必须核验目标 owner 从 Console 或可信飞书入口发出；所有 Agent 来源拒绝并回报原因，不信 From 或可伪造元数据。

#### Scenario: 精确白名单的 owner 命令
- **WHEN** 活跃 owner 从认证入口发送四条中的一条
- **THEN** Hub 为当前目标生成绑定证明且 helper 受理。

#### Scenario: Agent 伪造或正文含上下文
- **WHEN** Agent 发送精确命令或伪造来源证明
- **THEN** 控制不执行且明确拒绝。
- **WHEN** 正文包含额外文字或参数
- **THEN** 仍按普通消息投递。

### Requirement: HCC-002 串行原生命令与能力边界
Claude MUST 发送无包装的原始命令帧并依据原生 result 完成，不等待 isReplay；控制 MUST 与已有 turn FIFO 串行；Codex 仅接 compact，其他能力不支持时明确回复。

#### Scenario: 轮次进行中
- **WHEN** 当前模型 turn 尚未结束时收到控制
- **THEN** 命令排队且不向 CLI 插话，前一 turn 结束后才写命令。

#### Scenario: 无 isReplay 的原生完成
- **WHEN** Claude 命令只返回原生 result
- **THEN** helper 按该结果结束控制，不误等 ACK；消息不足不声明压缩完成。

### Requirement: HCC-003 用量兜底与回执
helper MUST 将成功、失败或未知加原因回报原渠道；Claude usage 不可用时仅汇总当前 helper 管道驱动实例创建以来已处理的普通回合及控制命令原生 result 的用量（含错误完成），并说明统计起点及非账户额度口径。

#### Scenario: 用量不可用
- **WHEN** 原生命令报告 usage 不支持
- **THEN** 返回实际 result 用量汇总与统计起点，不推测账户额度。

#### Scenario: 原渠道
- **WHEN** 控制执行结束或能力不支持
- **THEN** Console 显示结果，飞书回复原发送渠道，且不创建额外模型轮次。

#### Scenario: 旧 helper 与专用凭据
- **WHEN** helper 未协商控制能力，或专用凭据连接目标 Agent ID 不匹配
- **THEN** Hub 或 helper 明确拒绝，不回落普通消息执行。

#### Scenario: 未执行的能力拒绝与结果时间
- **WHEN** 旧 helper 未协商能力而拒绝请求，随后完成能力协商
- **THEN** 未执行请求不占用去重提交点，同请求可以送达一次；执行结果携带有效当前时间，已观察的原生失败回报其原因。

#### Scenario: 控制命令原生结果参与实例统计
- **WHEN** 同一驱动实例先完成含用量的 `/clear`，再完成普通回合与 `/cost`，随后 `/usage` 返回不含用量的错误结果
- **THEN** 四个原生 result 帧全部计数，前三帧实际用量累加，缺省用量不推测；`/clear` 不重置驱动实例统计，驱动重建才重新计数。
