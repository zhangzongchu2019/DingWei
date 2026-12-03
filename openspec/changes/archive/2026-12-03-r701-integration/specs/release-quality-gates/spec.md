## ADDED Requirements

### Requirement: R701-INT-001 两批准源与硬转绿
r70.1 MUST 仅合入f6138427与7b9bc84a，锁定Python下TestGroupReplyMCP必须实际通过；不得按既有失败豁免，不得以跳过冒充通过，既有持久回执、目标诊断和一次性确认码保护保持。

#### Scenario: R701-INT-001-S01 修复后实际运行
- **WHEN** 在集成SOURCE设置DW_SPEC_E2E_PYTHON执行TestGroupReplyMCP及m8整包
- **THEN** 用例通过且无SKIP，撤去遗留回执修复时红在业务断言

### Requirement: R701-INT-002 审计与版本隔离
集成 MUST 先独立提交精确允许test_delivery_status.py且注明PASSa7b4323e，再独立提交八文件版本位.55及lastReleased.54，不改锁hash和其它范围。

#### Scenario: R701-INT-002-S01 提交范围可核
- **WHEN** 比较审计与版本提交各自父提交
- **THEN** 审计只有允许清单单文件，版本只有既有八钉值文件，两提交互不夹带

### Requirement: R701-INT-003 同源整门与交件
候选 MUST 用同一干净SOURCE跑build.sh、helper双profile、m8与cmd/workpulse整包PG strict、全量双引擎浏览器并制四件/helper包；记录计数、具名SKIP、SHA和原始日志。若收回退停令则停止且不推送。

#### Scenario: R701-INT-003-S01 发布前候选证据
- **WHEN** 整门与制件完成准备交件
- **THEN** SOURCE/tree一致、版本同.55、日志无dirty制件标记，远端tip一致；正式令排除两件不混入
