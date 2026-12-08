## Why

r73 将内部版本从 0.2.3.x 升为 0.3.0.0，但现有 Console 自动升级资格写死 minor=2，WS 在 enforce 下又要求 A/B 相同，会把滚动升级误判为手工升级或断连。本变更依据组长 S-VERSION-030 裁定，在保留严格四段解析与原兼容回退的同时，打通 0.2.3 与 0.3 的双向滚动连接、升级排序和自升级。

## What Changes

- 当前版本钉值升为 0.3.0.0，上一发布版固定为 0.2.3.57，历史夹具不改。
- Console 自动升级资格改为严格四段且数值不低于 0.2.3.1，不再限定 minor=2。
- WS 使用显式兼容表：0.3 Hub 接受 0.2.3.x 与 0.3.x helper；0.2.3 Hub 接受 0.3.x helper；其他组合沿用原 A/B 规则。
- 补齐 Hub 排序／offer、helper 自升级、Console JS 与 WS 边界的精确回归及撤修刀。

## Capabilities

### New Capabilities
无。

### Modified Capabilities
- helper-release-order: 增加跨 minor 排序、自升级资格与滚动 WS 兼容要求。

## Impact

涉及版本常量、Hub WS 与升级目录、Console 升级资格、helper 自升级测试；无数据库迁移、页面版本字面量、部署或现网配置变更。

## 待确认假设

无。原 WS 门没有 C/D 下限，因此 0.2.3.x 特例不新增 D 位下限；这不同于 Console 自动升级资格的 0.2.3.1 下限。

## 待 PM 决策

无。兼容组合与版本钉值均已由组长裁定。
