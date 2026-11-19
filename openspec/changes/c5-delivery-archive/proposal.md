## Why

现网约 978 件升级前旧信停在 admission_unknown／injected 未 processed／delivered 未 injected 三态（prodops C-5 归类 5d562a9e；本席定因 9f626605 已核收：0.2.3.39 忙等 1800 秒硬到期落 unknown 且永不重投，r61 N-1a 已根治新发生，但存量不自动排空）。业主 rulings ㊿-补139② 选甲：升级前旧「状态不明」信统一归档。本变更给 Hub session_delivery 增加终态标记「历史·未送达（已归档）」，截止时刻按席取该席 helper 升级 0.2.3.41 后首次连接时刻（运维从 Hub 核升级资格、按 design §4.1 读法取时刻，未升级席不执行）、一次性幂等执行，归档件不计状态栏、不发通知、不重投、行保留可查，且旧二进制回退不崩、不当待投递。

来源：组长派单 S-C5-ARCHIVE（2026-11-19T14:20:16Z，与 S-EXTSEAT-DEDUP-A 同封）；业主 rulings ㊿-补139②（review/opus50tc2k/rulings tip cc2179ae677c2724c74ee9b5191489e9d931db62）；本席 S-C5-ROOTCAUSE 交件 review/qwen38mvb4/c5-rootcause-20261119 tip 9f62660504072570ab1c93d4553e18969e0c9b26（组长 13:56:47Z 核收）。基线 r62 集成第一段冻结 5248e813a11443f1f0a2948508337fd1e6ee5eec；分支 qwen38mvb4/c5-archive。分支、基线与 cutoff 口径经组长 2026-11-19T14:44:07Z 信确认：cutoff＝该席 helper 升级 0.2.3.41 后首次连接时刻，由运维从 Hub 读（读法须写清），未升级席不执行；SQLite 迁移号按基线实读顺延、交件前对号。

## What Changes

- session_delivery 新增五个可空归档标记列（archived_at／archived_from／archive_cutoff／archive_batch／archive_operator）＋部分索引；SQLite 迁移 0078（基线实读止 0077，与 DEDUP-A 的 PG 0116 不同系列）。
- 归档载体用既有终态 dead＋last_error='archived_pre_upgrade'＋标记列，不用新 state 值（回退审计见 design §2：新 state 值会被旧二进制负向终态表清扫覆盖并发通知）。
- 运维执行面：Console platform-admin 面板＋API（dry-run 清单计数／apply 幂等归档／batches 查询），新动作 archive 仅 management 角色；apply 带 expected_total 乐观护栏；审计留痕。
- 状态栏 unknown 口径：Hub 转发 helper 自报 inbox_lag 时按「归档∩上报」扣减 dispatch_unknown_count 并过滤 deliveries map；逐件查询返回 archived 阶段。
- 回放出口对归档件改写为终态 archived 投影（清 unknown reason）；渲染器加「历史·未送达（已归档）」标签、unknown 判定排除归档、看门狗收 archived 即 untrack。
- 归档件不 claim、不重投、不续租、不触发失败通知（含追溯扫描）；行永不删除，原 state 存 archived_from 可查。
- 旧二进制回退：显式列扫描忽略新列、dead 在全部终态排除表内、last_error 不在通知 allowlist⇒不崩、不当待投递。
- 升级资格门＋cutoff 读法（design §4.1）：session_endpoint.version 逐字＝0.2.3.41 才执行（未升级／空版本整批拒绝）；时刻源一＝Hub 驱动升级的 helper_update_confirmed 审计 ts（服务端重读审计＋catalog 复核），源二＝手工升级的宿主 launcher 连接日志首条 .41 行（Hub 不持久版本切换时刻，如实披露，PM05 待裁）；逐席 provenance 入批次审计。

## 待确认假设

- A1：cutoff＝该席 helper 升级 0.2.3.41 后首次连接时刻（组长 14:44:07Z 口径）。资格门从 Hub 持久读（session_endpoint.version 逐字＝0.2.3.41，未升级不执行）；时刻来源分两轨：Hub 驱动升级读 audit confirmed ts（服务端复核），手工升级取宿主 launcher 连接日志首条 .41 行（Hub 库不持久版本切换时刻，design §4.1 列证据；PM05 待裁）。输入校验拒绝未来时刻、未知席、重复席、未升级席、来源缺失或不符，整批 fail-closed。
- A2：helper 本地 delivery_inbox 的 unknown 行不在本片修改（无 helper 改动）；状态栏扣减是 Hub 侧投影调整，helper 自报原值不变。
- A3：回放出口改写的精确触点（event_ring.go retainEventLocked／subscribeSessionEvents／断线 from-seq 重放）实现期定位，判据为浏览器格「刷新／重连后归档件不再 unknown」。

## 待 PM 决策

- PM01（载体）：甲＝dead＋标记列（建议；旧二进制全部消费方对 dead 终态排除，回退零风险，审计表见 design §1／§2）；乙＝新 state 值 'archived'（语义直观，但旧二进制 ExpireSessionDeliveries（sqlite.go:2207）与 SweepSessionDeliveryFailures（failure_notice.go:210）用负向终态表，会把 archived 覆盖为 dead 并发失败通知，回退违约；须改全部负向查询且旧二进制不可改⇒不建议）。
- PM02（状态栏口径与回退显示降级）：Hub 交集扣减（helper map 上限 256，截断时扣减为下界、可能有残余显示，如实披露）；回退旧二进制时状态栏恢复未扣减自报（归档件可能再现 unknown 显示），但不重投、不通知、不崩。请确认接受此回退显示降级；若要求回退显示也一致，须 helper 侧归档（另片，不在本单）。
- PM03（迁移对号）：SQLite 系列基线实读止 0077_outbound_intent.sql，本片拟占 0078；请组长交件复核时对号（若他片占号以集成令为准）。
- PM04（运维面）：Console platform-admin 面板＋API（建议）；是否另给离线 CLI 入口请定（Hub 为 SQLite 单写者，离线直写有并发风险，建议非必需）。
- PM05（手工升级席 cutoff 时刻来源）：Hub 库不持久「首次 .41 连接时刻」（session_endpoint 单行覆盖、无连接历史表；证据 design §4.1）。甲＝资格门从 Hub 读＋时刻取宿主 launcher 日志（helper 每连接打一行 version）首条 .41，运维背书、审计留痕（建议：本轮唯一可精确重建法，但时刻部分非纯 Hub 读，须组长认可此偏差）；乙＝本片 0078 加版本切换观测表（注册时上报版本≠库内版本即写一行 observed_at），后续轮次可纯 Hub 读；本轮 .41 升级（r61）早于本片部署（r62）⇒观测不到本轮切换、仍须甲回填（可选加固，若并入加 G14／K9）；丙＝升级时轮询 Hub 席位投影近似（touch 粒度、事后不可重建，不建议）。请裁甲／甲＋乙；若要求时刻也必须纯 Hub 读，本轮无解，须另令提前片。
