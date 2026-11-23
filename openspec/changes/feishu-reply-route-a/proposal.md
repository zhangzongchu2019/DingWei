## Why
飞书私聊中回复某席消息目前没有可信的父消息归属路由，正文可能继续按粘滞发往另一席。需要以持久发送账本和真实渠道身份绑定父消息，保持权限重核、跨库幂等和未知结果不重发，避免私聊内容误投及恢复后重复外发。

## What Changes
Phase 1 A：PG 身份域 0118、SQLite 0083、私聊父消息路由、M0 缺映射提示、独立物理投递守卫和有界清理。账号采集 B、群聊、M1、helper reply 和真实渠道发送不在本单。

## Impact
涉及 internal/feishureply、store、m8、feishu、cmd/workpulse；默认开关关闭。

## 需求来源
组长 S-FEISHU-REPLY-ROUTE-IMPL-A（2026-11-23）；冻结设计 review/coder56solzzc/feishu-reply-route-design-v2-20261123@6b233430e2c00de1e8309b27f38008dd01e9f312，复核 fe617660e644882c65bb4910d8692318aabff3e1。

## 待确认假设
无；B 的 FR1-009／010 本单仅验证不引入相关入口。

## 待 PM 决策
D-01：目前实施 M0，不以正文或粘滞自动回落；M1 另单。
