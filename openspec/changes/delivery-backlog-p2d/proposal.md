# delivery-backlog-p2d

## Why
P2a 已提供接收方积压快照，P2b／P2c 已提供持久排队与终止收敛，但发送方仍缺少 Hub 权威单件状态和可恢复的撤回语义。本变更按业主决定提供单件状态、队列位置、30 分钟提示／4 小时告警的同源展示，以及未注入前的发送方撤回；长期离线不自动终止，旧 helper 不可保证时拒绝撤回并提示升级。

## What Changes
- 加性公开 `delivery_state`、`queue_position`、`terminal_reason`、`withdrawn`；保留 helper `phase` 的观测语义和原受理 outcome／rc。
- `--status` 只收 caller request_id 并只读本地受理投影，不做 Hub 实时补查；`--backlog` 与 `--withdraw` 只收 delivery_id，其中 `--backlog` 保留有界实时 Hub 查询，不做双义解析。
- 新增持久 `withdrawing` 与 `withdrawn`、版本化 helper 撤回协议及断线／重启恢复；旧 View cancel 保持原样。
- 复用 P2a 的 1800／14400 秒阈值，不新增告警服务。
- 只交 lite L04／P2f 合同草案；不实现外部 `dw-ext_` 状态／撤回，不改 token／OAuth。

## Out of Scope
P2e fanout、P2f 实现、自动重发、历史 dead 自动复活、Console 第二套撤回写入口、部署、版本位提升均不在本变更。
