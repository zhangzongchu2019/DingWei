## Why

现网约 978 件升级前旧信停在 admission_unknown／injected 未 processed／delivered 未 injected 三态（prodops C-5 归类 5d562a9e；本席定因 9f626605 已核收：0.2.3.39 忙等 1800 秒硬到期落 unknown 且永不重投，r61 N-1a 已根治新发生，但存量不自动排空）。业主 rulings ㊿-补139② 选甲：升级前旧「状态不明」信统一归档。本变更给 Hub session_delivery 增加终态标记「历史·未送达（已归档）」，截止时刻按席取该席 helper 升级 0.2.3.41 后首次连接时刻（运维从 Hub 核升级资格、按 design §4.1 读法取时刻，未升级席不执行）、一次性幂等执行，归档件不计状态栏、不发通知、不重投、行保留可查，且旧二进制回退不崩、不当待投递。

来源：组长派单 S-C5-ARCHIVE（2026-11-19T14:20:16Z，与 S-EXTSEAT-DEDUP-A 同封）；业主 rulings ㊿-补139②（review/opus50tc2k/rulings tip cc2179ae677c2724c74ee9b5191489e9d931db62）；本席 S-C5-ROOTCAUSE 交件 review/qwen38mvb4/c5-rootcause-20261119 tip 9f62660504072570ab1c93d4553e18969e0c9b26（组长 13:56:47Z 核收）。基线 r62 集成第一段冻结 5248e813a11443f1f0a2948508337fd1e6ee5eec；分支 qwen38mvb4/c5-archive。分支、基线与 cutoff 口径经组长 2026-11-19T14:44:07Z 信确认：cutoff＝该席 helper 升级 0.2.3.41 后首次连接时刻，由运维从 Hub 读（读法须写清），未升级席不执行；SQLite 迁移号按基线实读顺延、交件前对号。

## What Changes

- session_delivery 新增五个可空归档标记列（archived_at／archived_from／archive_cutoff／archive_batch／archive_operator）＋部分索引；**应用库** SQLite 迁移 0082_c5_delivery_archive.sql（internal/store/migrations/，schema_migrations 账本；基线实读止 0077；history 库 session_history_migrations 系列另有 0078_history_provenance，不同库不同账本；与 DEDUP-A 的 PG 0116 又不同系列）。
- 归档载体用既有终态 dead＋last_error='archived_pre_upgrade'＋标记列，不用新 state 值（回退审计见 design §2：新 state 值会被旧二进制负向终态表清扫覆盖并发通知）。
- 运维执行面（PM04 组长 15:08:40Z 改裁 CLI 为主）：新增 workpulse delivery-archive 子命令（--operator 必填、按席 --seat／--cutoff／--source、缺省 dry-run／--apply 执行、--expected-total 护栏、≤500 行分批短事务＋busy 等待、幂等重跑 0 行、审计同 Console 路径），照 helper-update-register 先例（cmd/workpulse/helper_update_cli.go）直接开应用库、与运行中 Hub 经 WAL＋busy_timeout 共存；Console 面板留后续片。
- 状态栏 unknown 口径：Hub 转发 helper 自报 inbox_lag 时按「归档∩上报」扣减 dispatch_unknown_count 并过滤 deliveries map；逐件查询返回 archived 阶段。
- 回放出口对归档件改写为终态 archived 投影（清 unknown reason）；渲染器加「历史·未送达（已归档）」标签、unknown 判定排除归档、看门狗收 archived 即 untrack。
- 归档件不 claim、不重投、不续租、不触发失败通知（含追溯扫描与 r63 N-6 投递作废通知；archived_pre_upgrade 属不通知类，N1 对接说明见 design §2，组长转 togpt60）；行永不删除，原 state 存 archived_from 可查。
- 旧二进制回退：显式列扫描忽略新列、dead 在全部终态排除表内、last_error 不在通知 allowlist⇒不崩、不当待投递。
- 升级资格门＋cutoff 读法（design §4.1）：session_endpoint.version 逐字＝0.2.3.41 才执行（未升级／空版本该席拒绝）；时刻源一＝Hub 驱动升级的 helper_update_confirmed 审计 ts（CLI 重读审计＋catalog 复核），源二＝手工升级的宿主 launcher 连接日志首条 .41 行（Hub 不持久版本切换时刻，如实披露，PM05 已裁甲〔组长 15:27:06Z〕：本轮业主 Console 点升级＝Hub 驱动、源一为主轨，源二仅少数手工席、偏差认可，观测表不做）；逐席 provenance 入批次审计。

## 待确认假设

- A1：cutoff＝该席 helper 升级 0.2.3.41 后首次连接时刻（组长 14:44:07Z 口径）。资格门从 Hub 持久读（session_endpoint.version 逐字＝0.2.3.41，未升级不执行）；时刻来源分两轨：Hub 驱动升级读 audit confirmed ts（CLI 复核），手工升级取宿主 launcher 连接日志首条 .41 行（Hub 库不持久版本切换时刻，design §4.1 列证据；PM05 组长 15:27:06Z 裁甲：本轮 Hub 驱动为主取源一 confirmed ts 服务端复核、少数手工席源二偏差认可、观测表不做）。输入校验拒绝未来时刻、未知席、未升级席、来源缺失或不符，该席 fail-closed（CLI 按席执行）。
- A2：helper 本地 delivery_inbox 的 unknown 行不在本片修改（无 helper 改动）；状态栏扣减是 Hub 侧投影调整，helper 自报原值不变。
- A3：回放出口改写的精确触点（event_ring.go retainEventLocked／subscribeSessionEvents／断线 from-seq 重放）实现期定位，判据为浏览器格「刷新／重连后归档件不再 unknown」。

## 待 PM 决策

初审裁定（组长 2026-11-19T15:08:40Z，对象 ca5a37fa）：PM01 认可 dead＋last_error='archived_pre_upgrade'＋五标记列，必补 N1（archived_pre_upgrade 属不通知类＋N-6 终态分类表对接说明＋allowlist 误含红格，已落 design §2／G15／K10，组长转 togpt60）；PM02 接受回退显示降级（不重投／不通知／不崩，如实写进回退手册；helper 侧归档不做）与 256 截断下界披露；PM03 应用库 0078 确认（history 库 0078_history_provenance 另系列，设计／迁移名／账本写清所属库）；PM04 改裁 CLI 为主（workpulse delivery-archive，照 helper-update-register 先例；Console 面板留后续片）。本片与 DEDUP-A 不互相阻塞，组长可单独冻结本片后定实现期限。PM05（cutoff 时刻来源，§4.1 补充 5c1ee40e）初审未及裁，组长 15:27:06Z 补裁甲：本轮各席经业主在 Console 点升级属 Hub 驱动，cutoff 取 helper_update_confirmed 审计时刻（服务端复核）；少数手工升级席取宿主 launcher 日志首条 0.2.3.41 行，运维背书＋审计留痕，此偏差组长认可；乙（版本切换观测表）本片不做。PM01～PM05 全部已裁，待组长单独冻结本片定实现期限。

- PM01（载体，已认可＋N1 必补已落）：dead＋last_error='archived_pre_upgrade'＋五标记列（旧二进制全部消费方对 dead 终态排除，回退零风险，审计表见 design §1／§2）。N1：archived_pre_upgrade 属不通知类（DeliveryFailureReasonAllowed 不含，model/failure_notice.go:16-22）；r63 N-6（设计冻结 9cae701d）以 dead 为通知触发面、其分类表「新增 dead reason 默认不通知」⇒ 对接说明要求 N-6 表显式列 archived_pre_upgrade 为不通知（design §2，组长转 togpt60）；G15／K10 allowlist 误含即红。乙（新 state 值）不取（负向终态表覆盖＋发通知，回退违约）。
- PM02（状态栏口径与回退显示降级，已接受）：Hub 交集扣减（helper map 上限 256，截断时扣减为下界、可能残余显示，接受并披露）；回退旧二进制状态栏恢复未扣减自报（归档件可能再现 unknown 显示），但不重投、不通知、不崩——如实写进回退手册；helper 侧归档不做。
- PM03（迁移对号，应用库 0078 已确认；🔴 实现期按组长 45873c54 令改占 0082，0078～0081 归 r63 N-6 等片）：应用库 internal/store/migrations/ 基线实读止 0077_outbound_intent.sql，本片占 0082_c5_delivery_archive.sql（schema_migrations 账本）；history 库 internal/store/history_migrations/ 已有 0078_history_provenance（session_history_migrations 账本）——不同库不同账本同号不冲突，迁移文件头／设计／账本测试写清所属库避免运维混淆。
- PM04（运维面，已改裁 CLI 为主）：新增 workpulse delivery-archive 子命令（--operator／--seat／--cutoff／--source／--expected-total／--apply，按席执行、≤500 行分批短事务＋busy 等待、幂等、审计同 Console 路径），照现网先例 workpulse helper-update-register（cmd/workpulse/helper_update_cli.go，--operator、直接开应用库、与运行中 Hub 共存，今天已由运维身份执行过）；Console platform-admin 需业主登录态运维拿不到⇒面板留后续片，本片不强求。
- PM05（手工升级席 cutoff 时刻来源，已裁甲〔组长 15:27:06Z〕：本轮各席经业主在 Console 点升级属 Hub 驱动，cutoff 取源一 helper_update_confirmed 审计时刻、服务端复核；少数手工升级席取源二宿主 launcher 日志首条 .41 行，运维背书＋审计留痕，偏差认可；乙观测表本片不做。下列选项留档）：Hub 库不持久「首次 .41 连接时刻」（session_endpoint 单行覆盖、无连接历史表；证据 design §4.1）。甲＝资格门从 Hub 读＋时刻取宿主 launcher 日志（helper 每连接打一行 version）首条 .41，运维背书、审计留痕（建议：本轮唯一可精确重建法，但时刻部分非纯 Hub 读，须组长认可此偏差）；乙＝本片 0078 加版本切换观测表（注册时上报版本≠库内版本即写一行 observed_at），后续轮次可纯 Hub 读；本轮 .41 升级（r61）早于本片部署（r62）⇒观测不到本轮切换、仍须甲回填（可选加固，若并入加 G14／K9）；丙＝升级时轮询 Hub 席位投影近似（touch 粒度、事后不可重建，不建议）。（历史选项留档；已裁甲、乙不做。）
