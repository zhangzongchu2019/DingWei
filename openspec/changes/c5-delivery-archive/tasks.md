# 任务

- [x] T-01 短设计：proposal／design／specs（c5-delivery-archive 能力最小基线＋context）／tasks；基线 5248e813 实读状态机、消费方审计、状态栏机制、迁移号；openspec strict rc0。
- [x] T-02 与组长对口径：PM01 认可＋N1、PM02 接受、PM03 应用库 0078 确认（辨库）、PM04 改裁 CLI 为主（15:08:40Z）；PM05 已裁甲（15:27:06Z：本轮 Hub 驱动取源一 confirmed ts 服务端复核、少数手工席源二偏差认可、观测表不做）；PM01～05 全部已裁，待组长单独冻结本片定实现期限（与 DEDUP-A 不互阻）。
- [x] T-03 应用库 0082_c5_delivery_archive.sql 迁移＋schema_migrations 账本断言（辨库：history 库 0078_history_provenance 不动）＋model 字段＋store 归档工具（dry-run／apply／归档集查询）（C5A-001／002／007）。
- [ ] T-04 workpulse delivery-archive CLI 子命令（--operator／--seat／--cutoff／--source／--expected-total／--apply；分发照 main.go:87 helper-update-register 先例；config.LoadBootstrap→OpenSQLite WAL＋busy_timeout→Migrate；≤500 行分批短事务；审计 WriteAudit action=delivery_archive_applied）；Console 面板留后续片（C5A-002）。
- [ ] T-04a N1：N-6 不通知类对接说明（design §2，组长转 togpt60 落分类表）＋G15／K10 钉值格（DeliveryFailureReasonAllowed 不含 archived_pre_upgrade；N-6 合入后扩其分类表／outbox，r63 集成门项）（C5A-003／S017）。
- [ ] T-05 inbox_lag 转发扣减＋map 过滤＋deliveryStatusForSender archived phase（C5A-003）。
- [ ] T-06 回放出口改写＋渲染器 archived 标签／unknown 排除／看门狗 untrack＋新浏览器套件与 runner 登记（C5A-004／005）；md-render-core 若改照 sha 回写流程。
- [ ] T-07 格 G1～G15（含旧 SQL 兼容格、浏览器刷新重连格、升级资格门与来源复核格、G15 N-6 不通知类钉值；G14／K9 本片不执行（PM05 裁甲、观测表不做））。
- [ ] T-08 刀 K1～K12（K9 不执行）：编译 0／业务红／还原绿，逐把原日志（K1 删范围条件必红为派单必核；K7 删 operator 必填、K8 删资格门、K10 allowlist 误含 archived_pre_upgrade 必红；K11／K12 钉迁移器 legacy 标志根因修复；丙若并入加 K9）。
- [ ] T-09 门：m8 全包 -count=1 落文件、全量浏览器 runner、run-build-tests、openspec strict、focused race、迁移账本；负载限额按组长令。
- [ ] T-10 REPORT＋SHA256SUMS＋VERIFY＋回退手册（含披露：helper 自报事实、256 截断下界、回退显示降级〔PM02 接受，写进手册〕、回放触点、N-6 不通知类对接、cutoff 读法与 PM05 裁定〔甲〕）；交件报分支＋tip＋门读数，组长终审。

## 交接记录

- 2026-11-19T15:01:50Z，qwen38mvb4.zzc，commit（本提交）：完成 T-01 短设计（openspec change c5-delivery-archive，strict 见 docs/reviews/c5-delivery-archive/evidence/）。阻塞：无；待组长对口径裁定 PM01～PM04 与 0078 对号、确认分支名 qwen38mvb4/c5-archive。下一步：T-02 冻结后按裁定期限实现；与 DEDUP-A（PM02 会审、R1 裁定）并行待命。
- 2026-11-19T15:22:23Z，qwen38mvb4.zzc，commit（本提交）：按组长 14:44:07Z 确认信修订 cutoff 口径——分支／基线已确认；新增 design §4.1 读法（资格门 session_endpoint.version 逐字＝0.2.3.41；源一 Hub 驱动升级审计 confirmed ts 服务端复核；源二手工升级宿主 launcher 连接日志首条 .41，Hub 不持久版本切换时刻如实披露）；proposal A1 改写＋PM05 新增；spec C5A-001／002 修订＋S011／S012；G13／K8（丙若并入加 G14／K9）；context 补读法基线。只读勘察坐标均按基线 5248e813 实读（helper 自报坐标以现网 0.2.3.39 包为锚）。阻塞：无；待组长裁 PM01～PM05。下一步：T-02 冻结后实现。
- 2026-11-19T15:45:09Z，qwen38mvb4.zzc，commit（本提交）：按组长 15:08:40Z 初审裁定改写——PM01 认可＋N1 必补（design §2 archived_pre_upgrade 属不通知类、DeliveryFailureReasonAllowed model/failure_notice.go:16-22 不含、N-6 〔9cae701d＝togpt60lunazzc/r62-n6-design，只读 fetch 核其分类表「新增 dead reason 默认不通知」〕对接说明组长转 togpt60、G15／K10 误含红格、spec S017）；PM02 接受回退显示降级写进回退手册＋256 下界披露；PM03 应用库 0078 确认＋辨库（history 库 session_history_migrations 另有 0078_history_provenance，迁移头／设计／账本写清所属库）；PM04 改裁 CLI 为主（design §4 重写 workpulse delivery-archive 照 helper_update_cli.go 先例、--operator 必填、WAL＋busy_timeout、≤500 行分批短事务、审计同路径；spec C5A-002 改 CLI、S003 改 operator 缺失、G9／K7 改 operator 门；Console 面板留后续片）。§4.1 读法适配 CLI 按席。proposal PM01～04 记裁定、PM05 仍待；tasks T-02/03/04/04a/07/08/10 同步。阻塞：无；待组长裁 PM05＋单独冻结本片定实现期限。下一步：冻结后实现。
- 2026-11-19T15:55:21Z，qwen38mvb4.zzc，commit（本提交）：按组长 15:27:06Z PM05 裁定（甲）改写——本轮各席经业主在 Console 点升级属 Hub 驱动，cutoff 取源一 helper_update_confirmed 审计时刻（服务端复核）为主轨；源二仅少数手工升级席（宿主 launcher 日志首条 .41 行，运维背书＋审计留痕，偏差组长认可）；乙（版本切换观测表）本片不做，G14／K9 标本片不执行。design §4.1／§8／§9、proposal A1／初审记录／PM05 块（选项留档）、context 读法基线同步；spec 不改（S011／S012 已覆盖两源，裁定不改行为）。交叉核：PM01～04 已按 15:08:40Z 初审裁定（b5e1fb13e5e1）落地于 3b47d8e0，tip 信 e61971673d70 已发、与 15:27 信交叉。阻塞：无；PM01～05 全部已裁，待组长单独冻结本片定实现期限。下一步：冻结后实现。
- 2026-11-20T06:1xZ，qwen38mvb4.zzc：实现门 attempt1 三处夹具缺陷修复＋迁移器根因修复（runMigrations 0066/0068-0077 分支补账误清 legacy，0082 首次暴露；migrateOpenSpecConfirmation 返回 applied、0066 签名核验补账）。超原设计文件清单（sqlite.go／openspec_confirmation_migration.go／migration_ledger_test.go），REPORT 披露提请复核；新增两格＋K11／K12。聚焦格单跑绿后重启门序 attempt2。
