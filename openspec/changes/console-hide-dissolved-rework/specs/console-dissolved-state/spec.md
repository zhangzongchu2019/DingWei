# Console已解散页签状态

## Purpose
本变更把临时编组页签的可用状态从仅由Agent在线快照决定改为已解散优先，目的是让先更新编组、后更新Agent列表的真实解散流程立即显示原因并禁止交互。涉及Console页面与浏览器回归，不影响服务端权限与会话历史。

## ADDED Requirements

### Requirement: CDR-001 已解散优先
Console MUST 在临时组快照表明已解散或过期时，立即显示已解散状态与当前页签banner、标记不可交互并禁用iframe指针输入，即使Agent列表仍在线。

#### Scenario: CDR-S001 仅编组快照刷新
- **WHEN** 在线Agent页签已打开，仅将临时组变为dissolved并调用refreshTempGroups，Agent列表保持online
- **THEN** 已解散文字和banner可见，aria-disabled为true、offline样式生效，iframe pointer-events为none

### Requirement: CDR-002 保持已有生命周期与回归覆盖
Console MUST 保留页签/iframe身份与src、原HD1～HD6及普通离线措辞；浏览器回归与撤修刀必须覆盖旧在线快照路径。

#### Scenario: CDR-S002 旧状态与撤修
- **WHEN** 运行原HD1～HD6和新增HD7，并撤掉解散优先条件
- **THEN** 正常双引擎全绿；撤修在HD7业务断言转红，iframe不因快照刷新而重建
