# helper-release-order Specification

## Purpose
本变更把helper升级目录从按提交号排序改为数字版本降序，并在页面和服务端拒绝已知同版或旧版的新升级请求，目的是减少误选与无效下发。涉及Console目录、作业准入和失败原因文案，不影响已持久作业或helper身份协议。

## Requirements

### Requirement: HRO-001 数字目录排序
Hub SHALL 按四段非负整数版本降序返回release目录；数值相同按SHA升序，JSON形状保持不变。

#### Scenario: HRO-S001 数字与重复版本
- **WHEN** 目录含末段9与41以及两个相同版本的不同SHA
- **THEN** 41在9前，同版SHA升序，所有包都保留

### Requirement: HRO-002 页面选择与状态
Console MUST 默认选择最新目录项，刷新保留仍存在的所选项；所选版本不高于已知当前版本时禁用该行按钮与复选框并显示「已是该版本或更新」，选择变化立即重算。

#### Scenario: HRO-S002 选择切换
- **WHEN** 用户选择同版／旧版后再切到更新版并刷新
- **THEN** 前者不能单选或批量下发，后者可操作，刷新保留选择

### Requirement: HRO-003 服务端重复更新拒绝
IssueHelperUpdate MUST 对已知当前版本不低于目标版本返回version_not_new，且不创建job或offered写入；未知当前版本保留旧行为。

#### Scenario: HRO-S003 直接绕过页面
- **WHEN** 已授权属主直接请求同版或旧版升级
- **THEN** 明确拒绝且无新job、offered审计或升级控制帧

#### Scenario: HRO-S004 未知版本
- **WHEN** 当前席位版本为空或无法比较
- **THEN** 沿用旧准入条件，不仅因未知版本新增拒绝

### Requirement: HRO-004 升级失败原因完整展示
Console MUST 为 helperUpdateReasonKnown 闭词表内每个非空原因码显示中文失败步骤与可行检查或重试建议。未识别原因继续显示「升级失败，原因未知」，不得显示原始内部字符串。页面不写版本号字面量。

#### Scenario: HRO-S005 下载失败可见
- **WHEN** 已持久作业的阶段为 failed 且原因为 download_failed
- **THEN** 页面显示升级包下载失败及代理／DNS／文件服务检查建议，不显示原因未知或升级成功

#### Scenario: HRO-S006 闭词表新增或漏配
- **WHEN** Go 闭词表存在非空原因码而 JS reasons 无对应中文映射
- **THEN** Go 集合覆盖测试失败，不能交件

#### Scenario: HRO-S007 未知原因安全回退
- **WHEN** 作业原因不在已知映射或等于对象原型属性名
- **THEN** 页面仍显示原因未知，不显示任意内部字符串或原型属性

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
