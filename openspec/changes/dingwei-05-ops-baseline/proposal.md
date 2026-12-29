# Proposal

## Why

一台能跑的服务还需要三样东西：能还原的备份、不只有红绿两态的指标、一处能读到「现在跑的是哪一版」的台账。

## What Changes

- Hub 只用 SQLite(WAL)，缺 PostgreSQL 连接串也能启动。
- 每日在线备份、异地副本、每月一次真的还原。
- 最小指标面，告警分级，告警链路不依赖 Hub。
- 频道里只做告警与审批，批准只认已验证的自然人。
- 一处只读的部署台账。

## Capabilities

### New Capabilities

- `dw05-ops-baseline`：存储与备份约束、指标与告警、审批边界、台账

## Impact

- 本变更只定条文，实现另行交付。
