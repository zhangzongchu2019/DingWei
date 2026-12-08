## ADDED Requirements

### Requirement: HRO-005 跨 minor 数字升级
Hub 与 helper SHALL 按四段数值识别 0.3.0.0 高于 0.2.3.57，Console MUST 默认选择该较新 release 并允许符合条件的旧版行升级；helper MUST 拒绝反向降级。

#### Scenario: HRO-S008 跨 minor 排序与下发
- **WHEN** 目录含 0.2.3.57 与 0.3.0.0，已知 helper 当前为 0.2.3.57
- **THEN** 0.3.0.0 排在前且可生成 offered 作业，Console 旧版行可操作

#### Scenario: HRO-S009 helper 跨 minor 自升级与降级拒绝
- **WHEN** 0.2.3.57 helper 收到合法 0.3.0.0 包，或 0.3.0.0 helper 收到 0.2.3.57 offer
- **THEN** 前者完成安装前准备，后者在下载前返回 version_not_new

### Requirement: HRO-006 滚动升级 WS 显式兼容表
Hub SHALL 使用显式兼容表接受 0.3 Hub 与 0.2.3.x／0.3.x helper，以及 0.2.3 Hub 与 0.3.x helper 的连接；其他组合 MUST 沿用原 A/B 相同、C/D 可漂移规则，不得改为数值大小门。

#### Scenario: HRO-S010 新 Hub 接旧 helper
- **WHEN** 0.3.0.0 Hub 在 enforce 下收到 0.2.3.57 或 0.3.0.0 helper 握手
- **THEN** 两者均连接成功并保存实际上报版本

#### Scenario: HRO-S011 非特例与回退
- **WHEN** 兼容表处理 0.3 Hub＋0.2.1.x helper 或 0.2.3.57 Hub＋0.3.0.0 helper
- **THEN** 前者按原规则拒绝，后者为滚动回退接受

### Requirement: HRO-007 自动升级资格不锁 minor
Console 自动升级资格 SHALL 接受严格四段且数值不低于 0.2.3.1 的 helper，不得再要求 minor 等于 2；非法或更低版本仍显示 manual_required。

#### Scenario: HRO-S012 新版资格与旧版边界
- **WHEN** 在线 selfhost Linux helper 分别上报 0.3.0.0、0.2.3.1、0.2.3.0 或非法版本
- **THEN** 前两者具备自动升级资格，后两者保持 manual_required
