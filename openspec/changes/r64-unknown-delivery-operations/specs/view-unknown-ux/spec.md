## MODIFIED Requirements

### Requirement: VUX-001 未知状态使用明确措辞

View MUST classify unknown delivery copy from explicit lifecycle evidence: queued waiting for target idle, possibly delivered but target receipt unconfirmed, or admitted with missing turn terminal. Generic unknown MUST NOT be described as Agent busy. This wording change MUST NOT alter delivery status or retry eligibility.

#### Scenario: Model admission remains uncertain
- **WHEN** an event carries `model_admission_unknown`
- **THEN** View says that delivery may have arrived but target receipt is unconfirmed and does not assert Agent busy

### Requirement: VUX-007 retryable unknown 不显示排队时长

View MUST NOT use generic Agent busy wording for retryable or retried unknown entries. It MUST describe receipt as uncertain and MUST NOT show a queued duration as evidence of model receipt.

#### Scenario: Retryable state has no busy proof
- **WHEN** a delivery is `unconfirmed_retryable` or `retried` without explicit busy lifecycle evidence
- **THEN** View says receipt is unconfirmed, shows no queued timer, and preserves the pre-existing retry action gate
