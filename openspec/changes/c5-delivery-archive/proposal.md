## Why

现网约 978 件升级前旧信停在 admission_unknown／injected 未 processed／delivered 未 injected 三态（prodops C-5 归类 5d562a9e；本席定因 9f626605 已核收：0.2.3.39 忙等 1800 秒硬到期落 unknown 且永不重投，r61 N-1a 已根治新发生，但存量不自动排空）。业主 rulings ㊿-补139② 选甲：升级前旧「状态不明」信统一归档。本变更给 Hub session_delivery 增加终态标记「历史·未送达（已归档）」，由运维按席提供升级截止时刻、一次性幂等执行，归档件不计状态栏、不发通知、不重投、行保留可查，且旧二进制回退不崩、不当待投递。

来源：组长派单 S-C5-ARCHIVE（2026-11-19T14:20:16Z，与 S-EXTSEAT-DEDUP-A 同封）；业主 rulings ㊿-补139②（review/opus50tc2k/rulings tip cc2179ae677c2724c74ee9b5191489e9d931db62）；本席 S-C5-ROOTCAUSE 交件 review/qwen38mvb4/c5-rootcause-20261119 tip 9f62660504072570ab1c93d4553e18969e0c9b26（组长 13:56:47Z 核收）。基线 r62 集成第一段冻结 5248e813a11443f1f0a2948508337fd1e6ee5eec；分支 qwen38mvb4/c5-archive（回执所拟，待组长确认）。

## What Changes

- session_delivery 新增五个可空归档标记列（archived_at／archived_from／archive_cutoff／archive_batch／archive_operator）＋部分索引；SQLite 迁移 0078（基线实读止 0077，与 DEDUP-A 的 PG 0116 不同系列）。
- 归档载体用既有终态 dead＋last_error='archived_pre_upgrade'＋标记列，不用新 state 值（回退审计见 design §2：新 state 值会被旧二进制负向终态表清扫覆盖并发通知）。
- 运维执行面：Console platform-admin 面板＋API（dry-run 清单计数／apply 幂等归档／batches 查询），新动作 archive 仅 management 角色；apply 带 expected_total 乐观护栏；审计留痕。
- 状态栏 unknown 口径：Hub 转发 helper 自报 inbox_lag 时按「归档∩上报」扣减 dispatch_unknown_count 并过滤 deliveries map；逐件查询返回 archived 阶段。
- 回放出口对归档件改写为终态 archived 投影（清 unknown reason）；渲染器加「历史·未送达（已归档）」标签、unknown 判定排除归档、看门狗收 archived 即 untrack。
- 归档件不 claim、不重投、不续租、不触发失败通知（含追溯扫描）；行永不删除，原 state 存 archived_from 可查。
- 旧二进制回退：显式列扫描忽略新列、dead 在全部终态排除表内、last_error 不在通知 allowlist⇒不崩、不当待投递。

## 待确认假设

- A1：各席升级 0.2.3.41 的时刻由运维按席提供（本设计不自动探测）；输入校验拒绝未来时刻、未知席、重复席，整批 fail-closed。
- A2：helper 本地 delivery_inbox 的 unknown 行不在本片修改（无 helper 改动）；状态栏扣减是 Hub 侧投影调整，helper 自报原值不变。
- A3：回放出口改写的精确触点（event_ring.go retainEventLocked／subscribeSessionEvents／断线 from-seq 重放）实现期定位，判据为浏览器格「刷新／重连后归档件不再 unknown」。

## 待 PM 决策

- PM01（载体）：甲＝dead＋标记列（建议；旧二进制全部消费方对 dead 终态排除，回退零风险，审计表见 design §1／§2）；乙＝新 state 值 'archived'（语义直观，但旧二进制 ExpireSessionDeliveries（sqlite.go:2207）与 SweepSessionDeliveryFailures（failure_notice.go:210）用负向终态表，会把 archived 覆盖为 dead 并发失败通知，回退违约；须改全部负向查询且旧二进制不可改⇒不建议）。
- PM02（状态栏口径与回退显示降级）：Hub 交集扣减（helper map 上限 256，截断时扣减为下界、可能有残余显示，如实披露）；回退旧二进制时状态栏恢复未扣减自报（归档件可能再现 unknown 显示），但不重投、不通知、不崩。请确认接受此回退显示降级；若要求回退显示也一致，须 helper 侧归档（另片，不在本单）。
- PM03（迁移对号）：SQLite 系列基线实读止 0077_outbound_intent.sql，本片拟占 0078；请组长交件复核时对号（若他片占号以集成令为准）。
- PM04（运维面）：Console platform-admin 面板＋API（建议）；是否另给离线 CLI 入口请定（Hub 为 SQLite 单写者，离线直写有并发风险，建议非必需）。
