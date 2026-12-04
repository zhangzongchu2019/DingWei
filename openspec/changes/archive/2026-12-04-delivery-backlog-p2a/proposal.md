# Proposal: P2a 积压可见性

## Why

本变更依据组长 S-DELIVERY-BACKLOG-P2A 派单与业主㊿-补248第⑤条，把发送方缺少接收端等待情况的问题先以加性观测收口：helper 附报本席本地待注入与忙态，Hub 结合权威队列聚合，让 send.py 和 Console 能看见积压、新鲜度和长期等待。只实施设计第8节 P2a，不改投递终止、续投、撤回或飞书重试行为，避免把观测功能与后续状态机改造混在一起。

来源：docs/design/delivery-backlog/DESIGN.md @ 6f9ae7ddda7eb57d5c5443da29f52ca74833ff50；docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md @ 986fbf9e804356c13db05f734c482cb7e13e4eee。

## What Changes

- 复用已认证连接与既有遥测、ACK/心跳路径；快照只含闭集聚合数据，不含正文、投递ID或他席身份。
- 权威队列与helper自报按当前连接/身份合并，统一 receiver_backlog 七字段；无支持/失效明确未知。
- send.py 保持 outcome/rc，Console 使用同一合并视图，配置30分钟提示/4小时告警。

## Non-Goals

P2b～P2f：不取消现有超时/重试终态，不新增撤回、不复活存量、不修改fanout重试、不实施lite。保持数据模型加性，不占用这些后续状态和权限。

## 待确认假设

无新增业主裁定假设；具体快照频率、长期回合判定与观测失效预算在实现design写明并由独立复核检查。

## 待 PM 决策

无；五项裁定已定，P2a仅承接可见部分。联系人实施令到达时优先暂停并留存本单。
