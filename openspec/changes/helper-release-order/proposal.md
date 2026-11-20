## Why

现有升级目录按包摘要排序，Console 首项可能是旧版，席位已安装新版仍可下发同版或降级作业，最后才由 helper 拒绝，造成误导与无效持久状态。本变更依据组长 S-R63-HELPER-RELEASE-ORDER（a4fd996ce390）及业主㊿-补142 21e4b70f，收敛排序、选择、行级提示与服务端拒绝，避免重复点击产生无效作业。

## What Changes

- 按四段非负十进制版本降序，同版本按SHA升序。
- 默认最新，保留显式选择，按所选版本重新计算行可操作状态。
- 已知当前版本不低于目标时返回 version_not_new，不写升级job或offered审计。

## Capabilities

### New Capabilities
- helper-release-order: 版本目录排序与同版更新防护。

### Modified Capabilities
无。

## Impact

仅Hub升级目录／下发与已有Console及其测试，无迁移、版本位、升级协议或发布操作。

## 待确认假设

无新增业务假设；非法／未知当前版本不新增拒绝，沿用旧下发行为。非法目录版本不放大为新有效版本，排序置于合法版本后。

## 待 PM 决策

无。

## 原因文案追加来源

组长 S-R63-HELPER-REASON-TEXT（2026-11-20T02:5xZ，delivery dw-dlv_4bbb5c637f75910c5aae5270f0770e68）要求覆盖持久闭词表全部中文原因，未知保持安全回退；新增HRO-004及下载失败格、集合防漏门和必红刀，并确保浏览器总runner实际包含该套。
