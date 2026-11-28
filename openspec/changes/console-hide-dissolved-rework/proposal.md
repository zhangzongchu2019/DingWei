# 已解散页签状态返工

## Why
临时编组解散成功后先刷新编组快照，而Agent列表可能保留旧在线状态。现有页面虽然识别已解散，却仍按在线状态隐藏提示并开放iframe交互，导致用户在已解散会话继续操作。本返工统一解散优先级并覆盖这个真实刷新顺序，保留原有列表过滤与普通离线行为。

## What Changes
- 页签状态、banner、禁用语义及iframe pointer-events均以已解散优先。
- 原HD1～HD6保留，新增HD7旧在线快照回归和撤修刀；跑双引擎与原9刀。

## Impact
仅Console页面派生可用状态及回归，不改变Hub权限、协议、helper或版本。

## 来源
组长S-CONSOLE-HIDE-DISSOLVED-REWORK-20261128；工蜂review/togpt60lunazzc/console-hide-dissolved-review-20261127@5e235c19 的REVIEW.md阻断节；原产品7a9293d84d4cf329ecabdbb2a1f218872a7dffa5。

## 待确认假设
无新增产品假设；生产部署不在本单授权范围。

## 待 PM 决策
无，本件执行组长明确裁定；INGRESS-P3仍不实施。
