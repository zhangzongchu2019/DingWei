# 修正 guide staging 真实驱动边界夹具

## Why
codex 构建 profile 中的 Claude 边界夹具注入 Claude 驱动，却继承 codex 协议选择。写帧跨过适配器 20ms 轮询时，错误协议分支查询不存在的 Codex 账本接口，guide 未消费；表面为 2s 等待超时。此为测试夹具协议绑定缺陷，不是已证明的产品超时或 OpenCode 账本缺陷。

## What Changes
- 真实 Claude/Codex 边界夹具显式绑定所测协议，不改变外层双 profile、测试清单与业务断言。
- 用首帧终结屏障及 80ms 本地写帧延迟固定原偶发先后顺序，保持 2s 等待期限。
- 保存修前红、相同条件连续 20 轮绿、撤修业务红，以及双 profile 完整门三轮。

## Impact
仅测试与文档；不改 helper 产品、协议、版本位、迁移、部署；后续独立复核与下一版集成。
