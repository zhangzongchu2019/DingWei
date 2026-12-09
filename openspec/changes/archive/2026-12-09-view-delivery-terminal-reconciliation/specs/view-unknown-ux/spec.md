## ADDED Requirements

### Requirement: VUX-010 View 持久终态对账愈合

View MUST 在 SSE 重连、replay_gap、以及存在等待条时的低频周期触发持久终态对账：经既有受权只读 admitted-reconciliation 取终态，自动触发频率 MUST 不快于 60 秒一次（所有触发源共用同一节流），单次 MUST 只取本席等待条涉及的 ID（上限 100，超出轮转分页）。Hub 已终态（processed/dead/cancelled/failed/dropped/expired/archived）的等待条 MUST 走既有摘除／建卡路径收尾；字段 MUST 原样透传，缺 v2 证据（ack_protocol≠2 或 processing_mode≠driver）时 MUST 由既有降级门判 legacy unknown，MUST NOT 伪造完成。非终态行 MUST 保留等待条。手动对账面板读取的同一 payload MUST 同样愈合。愈合 MUST NOT 发送任何写请求、MUST NOT 自动重发、MUST NOT 修改 Hub 投递状态。

#### Scenario: 例1 类持久终态收尾
- **WHEN** 等待条对应投递在 Hub 已 processed/completed（v2/driver 证据齐全），终态 SSE 事件已错过，自动对账取回该行
- **THEN** 等待条摘除、时间线出现「回合已结束（完成）」卡，不再显示「可能已送达，但尚未确认目标是否接收」与转圈

#### Scenario: 对账频率超限
- **WHEN** 撤掉 60 秒节流后密集触发重连/replay_gap/周期
- **THEN** 浏览器回归在 NOTICE_TOAST_RECONCILE_FREQUENCY_GUARD 具名断言红（60 秒窗口内自动 fetch 超过一次）；恢复即绿

#### Scenario: 撤掉愈合
- **WHEN** 撤掉自动与手动面板的愈合调用
- **THEN** NOTICE_TOAST_AUTO_HEAL_EXAMPLE1_CLASS、NOTICE_TOAST_MANUAL_PANEL_HEAL 与愈合缺口探针 NOTICE_TOAST_HEALING_GAP 具名断言红；恢复即绿

#### Scenario: 缺 v2 证据不伪造完成
- **WHEN** Hub 行 state=processed 但缺 ack_protocol/processing_mode
- **THEN** 等待条经既有 legacy_injection_unknown 降级原因摘除，时间线不出现「回合已结束（完成）」

#### Scenario: 限 ID 与轮转
- **WHEN** 等待条 150 条
- **THEN** 单次 fetch ids 恰 100 个且均为等待条 ID；下一窗口轮转覆盖其余 ID；payload 中非等待条 ID 不建任何条目或卡片
