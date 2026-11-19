# 任务

- [x] T-01 短设计：proposal／design／specs（extseat-dedup 能力最小基线＋context）／tasks，openspec strict rc0；基线 5248e813 实读迁移号与代码坐标。
- [x] T-01a R1 补充（初审必补）：design.md §11 多客户端场景甲／乙行为对照、丙案（多活令牌＋cap＋最旧淘汰＋审计）改动量与安全面、建议与授权页提示文案；proposal PM01／PM04 记裁定、PM03 待 R1、新增 PM05。期限 2026-11-19T20:00:00Z。
- [ ] T-02 组长＋coder56 复核设计：PM01 甲／PM04 0116 已裁；PM03 关闭、PM05 暂裁丙（14:49:11Z）；余 PM02 coder56 会审（2026-11-20T02:00Z）；合后组长冻结定实现期限（业主若改甲按 design §4 单一决策点小改切换）。
- [ ] T-03 实现配对自动去重：issueToken 候选查询＋Reusable 判定＋复用行 effects＋审计 extseat.dedup_reused（ESD-001／002／007）。
- [ ] T-04 按 PM02 会审实现无配对键；按暂裁丙实现三路共用复用令牌策略 helper（不抬代际＋cap N＝4 常量钉值不进 env＋最旧淘汰＋签发／淘汰审计＋client_id 传参；与代际抬升同一决策点可切甲）＋授权页丙版文案含单收件箱附注（ESD-003／004）。
- [ ] T-05 0116 索引迁移＋账本断言同步（domains_test／migrate_test／consent_test）（ESD-006）。
- [ ] T-06 回归格 G1～G18（真 PG，G1／G12 多活＋cap 断言、G16 常量钉值）＋GROUPS／COPY 冻结格复核（ESD 各 Scenario 含 S015／S016）。
- [ ] T-07 刀 K1～K10：编译 0／业务红／还原绿，逐把原日志（K2 丙语义「删 cap 计数」）。
- [ ] T-08 门：canonical 双 profile、聚焦四包真 PG strict 三遍、迁移三遍、focused race、openspec strict、m8 五轮（Z-3 三格白名单）、浏览器全量 runner；负载限额按组长令。
- [ ] T-09 REPORT＋SHA256SUMS＋VERIFY（含披露：自动短名事实、DCR 假设 A1、存量残余、回退行为）。
- [ ] T-10 交件报分支＋tip＋门读数，组长终审（S-C5-ARCHIVE 短设计已交，见 T-11）。
- [x] T-11 S-C5-ARCHIVE 短设计已交：分支 qwen38mvb4/c5-archive（组长 80710466f608／14:44:07Z 确认）基 5248e813，设计 ca5a37fa＋cutoff 读法补充 5c1ee40e（design §4.1：资格门 session_endpoint.version＝0.2.3.41、源一审计 confirmed ts／源二宿主连接日志，PM05 待裁），在 2026-11-20T04:00Z 期限前；其 PM01～PM05 待组长裁。

## 交接记录

- 2026-11-19T14:37:49Z，qwen38mvb4.zzc，commit（本提交）：完成 T-01 短设计（openspec change extseat-dedup-a，strict rc0（change 单验 valid；--all --strict 51 passed 0 failed），日志见 docs/reviews/extseat-dedup-a/evidence/）。阻塞：无；待组长复核裁定 PM01～PM04 与 0116 对号。下一步：T-02 冻结后按裁定期限实现；C5-ARCHIVE 排其后。
- 2026-11-19T14:46:43Z，qwen38mvb4.zzc，commit（R1 补充提交）：完成 T-01a R1（design §11、proposal PM 状态与 PM05、tasks T-11）。初审裁定已记：PM01 甲、PM04 0116 确认（LIVE-TARGETS 改 0117）、PM02 转 coder56 会审、PM03 待 R1。阻塞：无；待组长对 R1 定或上提业主、coder56 会审 PM02。下一步：两者合后冻结（ESD-003 与 §4 按 PM03／PM05 裁定同步改写）；期间先做 T-11 C5-ARCHIVE 短设计。
- 2026-11-19T15:31:51Z，qwen38mvb4.zzc，commit（本提交）：按组长 14:49:11Z R1 核收＋PM05 暂裁丙改写——ESD-003（多活＋N＝4 常量钉值＋最旧淘汰＋签发／淘汰审计，S006 改多活、新增 S015／S016）；design §4 重写（三路共用 applyReuseTokenPolicy 单一决策点，cap 与代际抬升同处判断、业主改甲小改切换；授权页丙版文案并入单收件箱附注；Revoke／load()／GROUPS 冻结格零触碰）；§9 G1／G12 改多活＋cap、G15～G18／K8～K10 并入、K2 改删 cap 计数；§10／§11 状态同步；proposal PM03 关闭／PM05 暂裁丙记裁定理由与切换预案；context 补丙代码事实；T-11 C5-ARCHIVE 已交（5c1ee40e）。阻塞：无；待 coder56 PM02 会审（2026-11-20T02:00Z）与组长冻结（业主告知中）。下一步：冻结后按裁定期限实现。
