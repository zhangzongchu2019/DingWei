## MODIFIED Requirements

### Requirement: VUX-001 未知状态使用明确措辞

View MUST classify unknown delivery copy from explicit lifecycle evidence: queued waiting for target idle, possibly delivered but target receipt unconfirmed, or admitted with missing turn terminal. Generic unknown MUST NOT be described as Agent busy. This wording change MUST NOT alter delivery status or retry eligibility.

#### Scenario: 忙时未知条目不显示排队时长
- **WHEN** 页面收到 `model_admission_unknown` 条目并经过排队计时刷新
- **THEN** 等待区和未知条目列表显示对应证据文案且不出现排队时长

#### Scenario: Model admission remains uncertain
- **WHEN** an event carries `model_admission_unknown`
- **THEN** View says that delivery may have arrived but target receipt is unconfirmed and does not assert Agent busy

### Requirement: VUX-007 retryable unknown 不显示排队时长

View MUST NOT use generic Agent busy wording for retryable or retried unknown entries. It MUST describe receipt as uncertain and MUST NOT show a queued duration as evidence of model receipt.

#### Scenario: retryable 与 retried 积压
- **WHEN** 等待区收到状态为 `unconfirmed_retryable` 或 `retried` 的 helper_queued v2 driver 条目，并推进计时超过 30 秒
- **THEN** 显示对应未知文案且不创建排队计时标签

#### Scenario: 只有 reason 标明 retryable unknown
- **WHEN** 条目缺少 `delivery_status` 但 `reason` 为 `unconfirmed_retryable`
- **THEN** 等待区和未知列表仍显示对应未知文案且不出现排队计时

#### Scenario: Retryable state has no busy proof
- **WHEN** a delivery is `unconfirmed_retryable` or `retried` without explicit busy lifecycle evidence
- **THEN** View says receipt is unconfirmed, shows no queued timer, and preserves the pre-existing retry action gate
