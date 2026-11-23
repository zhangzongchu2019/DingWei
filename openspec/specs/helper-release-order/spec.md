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
