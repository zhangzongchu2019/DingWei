# r61-n1b-queue-full Specification

## Purpose
收件方本地队列满时经协商的 ACK v2 以明确终态回报 queue_full，并按规则通知发件方；旧 helper 保持可重试 busy 语义。

## Requirements

### Requirement: Queue capacity rejection is a negotiated terminal ACK
Hub/helper MUST 保持原queue_full/v1协商与failed/reason=queue_full/retryable=false/精确ACK代际帧格式；此格式只证明目标尚未保存，Hub SHALL 将新拒收解释为持久背压，不再作为Hub投递终态。旧Hub行为不由本变更改写。

#### Scenario: Negotiated helper cannot persist delivery because inbox is full
- **WHEN** 当前连接协商有效，目标确证未保存且队列已满
- **THEN** helper照原格式拒收；Hub事务保留原ID与代际、写queued和封顶重试期限后确认ACK

#### Scenario: Capability is absent or Hub is old
- **WHEN** 未协商queue_full能力或接入旧Hub
- **THEN** helper保持旧busy路径；新Hub不把缺少协商或字段的帧当有效ACK v2拒收

### Requirement: Queue-full terminal is durable and visible to sender
Hub MUST 将新queue_full保留为非终态queued，以现有积压/投递视图呈现；MUST NOT 新建“本条已失败、请重发”的通知。已落账的历史dead和原通知不复活或复制。

#### Scenario: Duplicate ACK or ACK confirmation loss
- **WHEN** 相同代际的queue_full重复上报且原件仍在背压等待
- **THEN** 只确认原拒收，不延长原retry期限、不新建投递或失败通知

### Requirement: Queue-full is limited to proven pre-persistence overflow
Hub/helper MUST 保留未持久保存的先决条件；已有queued收件/模型入场/unknown不得被迟到queue_full回退。取消时间终止不授予模型重放资格。

#### Scenario: Delivery may already have been submitted
- **WHEN** 已存在持久收件或可能提交证据
- **THEN** queue_full不得使其回queued，继续原lifecycle/unknown规则

#### Scenario: Durable Hub receipt cannot be replaced by queue-full
- **WHEN** Hub已提交queued/delivered收件事实后才到拒收
- **THEN** 拒绝迟到ACK，不变更原阶段，不建未提交失败通知

### Requirement: Legacy ACKs do not gain negotiated queue-full notice semantics
新Hub MUST 将未类型化legacy的queue_full与不明失败保留为封顶退避等待，不因helper声明retryable=false就终止。MUST NOT 给其补造ACK v2或失败通知。

#### Scenario: Legacy queue-full failure ACK
- **WHEN** legacy/v1 helper报failed/reason=queue_full
- **THEN** 未持久收件的原件保留原ID等待，已持久收件阶段不回退，无新queue_full终态通知
