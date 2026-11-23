## Why
r63 现场发现 reply_to_origin 的席位回程没有稳定发送身份，导致通知无法安全定位。归档 CLI 的缺省预览还会迁移数据库，与运维零写预期冲突。本次按组长 S-R64A-FIX 修复这两个边界，保留既有归档资格、回程目标与失败通知授权规则。

需求来源：rulings ㊿-补155，f4f9e44b4095270b1d5a5b0924b0a87bbce6faaf；2026-11-23 S-R64A-FIX 派单。基 main 2c16b482f210a4a454032aff9353a113cf5510fc。

## What Changes
- 回程工作上下文传递入口冻结的当前发送席身份。
- 归档缺省预览不开写连接、不迁移，并保护 WAL/SHM 文件不变。

## Capabilities
### Modified Capabilities
- r62-n6-failure-notice
- c5-delivery-archive

## Impact
internal/m8、internal/store 与 cmd/workpulse；无迁移、无前端或生产操作。

## 待确认假设
无新增业务假设。严格零写预览缺少可读 WAL 元数据时拒绝，不能为了预览创建元数据。

## 待 PM 决策
无。
