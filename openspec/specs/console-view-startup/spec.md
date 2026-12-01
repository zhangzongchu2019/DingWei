# console-view-startup Specification

## Purpose
本变更把 Console 子页未就绪时的无限静默等待改为三十秒期限后的可见提示与显式重新导航，目的是保护用户对加载状态的判断和草稿现场。涉及 Console 页签与启动守卫，不影响业务投递、来源校验和其他页签。

## Requirements

### Requirement: CSG-001 就绪期限

Console MUST 为每个View页签设置30秒就绪期限，只接受同origin、当前iframe source和当前instance的既有ready；期限内未收到就绪 SHALL 显示明暗主题均不透明、文字对比度至少4.5的可见失败及重新加载，不依赖网络或load事件。

#### Scenario: CSG-S001 验收

- **WHEN** 在HTML未收齐、CSP阻止inline或iframe未发导航时未收到ready
- **THEN** 期限后在目标页显示提示/按钮；其他页状态不变

### Requirement: CSG-002 显式安全恢复

重新加载 MUST 由用户显式触发并真正重建目标iframe和instance；SHALL NOT 自动重发input/control。目标有未保存内容、附件或已监测未确认操作时 MUST 保留现场并提示；其他页签文档和草稿不变。

#### Scenario: CSG-S002 验收

- **WHEN** 故障解除且用户点重新加载
- **THEN** 无草稿时目标新导航后恢复；有草稿时不导航且值不变

### Requirement: CSG-003 代际及生命周期

旧instance、其他窗口或不同origin的ready MUST NOT 清当前失败；关闭/离页 MUST 清timer，恢复只重启仍等待的守卫。切换 SHALL NOT 反复重启期限；有效迟到ready可撤下提示而不导航。

#### Scenario: CSG-S003 验收

- **WHEN** 旧ready在目标重新加载或关闭重开后到达
- **THEN** 旧回报被忽略，当前期限/可见状态不受影响

### Requirement: CSG-004 探针真实就绪

原iframe回归 MUST 等真实导航和DOM就绪，SHALL 保留原截图、配色与授权断言。

#### Scenario: CSG-S004 验收

- **WHEN** iframe文档延迟1.2秒但正常返回
- **THEN** 原业务断言仍通过，不因元素已attached而过早检查Frame URL

### Requirement: CSG-005 验证与交件

交件 MUST 有四档双引擎、撤修业务红、完整规范门、m8/cmd PG strict及相对3ee的SKIP双向差集、无选格全量浏览器及strict读数，SHALL 保留失败日志与来源摘要。

#### Scenario: CSG-S005 验收

- **WHEN** 按固定Git源码执行所有验收
- **THEN** 原始结果可复核，缺依赖/未覆盖如实记载，未部署也不自验收
