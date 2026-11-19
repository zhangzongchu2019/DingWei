# 任务

- [x] T-01 短设计：proposal／design／specs（extseat-dedup 能力最小基线＋context）／tasks，openspec strict rc0；基线 5248e813 实读迁移号与代码坐标。
- [x] T-01a R1 补充（初审必补）：design.md §11 多客户端场景甲／乙行为对照、丙案（多活令牌＋cap＋最旧淘汰＋审计）改动量与安全面、建议与授权页提示文案；proposal PM01／PM04 记裁定、PM03 待 R1、新增 PM05。期限 2026-11-19T20:00:00Z。
- [ ] T-02 组长＋coder56 复核设计，裁定 PM01～PM04（含 0116 对号）；冻结后定实现期限。
- [ ] T-03 实现配对自动去重：issueToken 候选查询＋Reusable 判定＋复用行 effects＋审计 extseat.dedup_reused（ESD-001／002／007）。
- [ ] T-04 按 PM02／PM03 裁定实现无配对键与三路代际统一（ESD-003／004）。
- [ ] T-05 0116 索引迁移＋账本断言同步（domains_test／migrate_test／consent_test）（ESD-006）。
- [ ] T-06 回归格 G1～G14（真 PG）＋GROUPS／COPY 冻结格复核（ESD 各 Scenario）。
- [ ] T-07 刀 K1～K7：编译 0／业务红／还原绿，逐把原日志。
- [ ] T-08 门：canonical 双 profile、聚焦四包真 PG strict 三遍、迁移三遍、focused race、openspec strict、m8 五轮（Z-3 三格白名单）、浏览器全量 runner；负载限额按组长令。
- [ ] T-09 REPORT＋SHA256SUMS＋VERIFY（含披露：自动短名事实、DCR 假设 A1、存量残余、回退行为）。
- [ ] T-10 交件报分支＋tip＋门读数，组长终审；S-C5-ARCHIVE 短设计按派单排在本片设计冻结、实现开工后或其后。
- [ ] T-11 S-C5-ARCHIVE 短设计（等 PM02 会审期间先做，期限 2026-11-20T04:00:00Z；拟分支 qwen38mvb4/c5-archive 基 5248e813，待组长确认）：新终态「历史·未送达（已归档）」、按席升级截止时刻范围条件、运维幂等执行与前置清单、旧二进制回退、删范围条件刀。

## 交接记录

- 2026-11-19T14:37:49Z，qwen38mvb4.zzc，commit（本提交）：完成 T-01 短设计（openspec change extseat-dedup-a，strict rc0（change 单验 valid；--all --strict 51 passed 0 failed），日志见 docs/reviews/extseat-dedup-a/evidence/）。阻塞：无；待组长复核裁定 PM01～PM04 与 0116 对号。下一步：T-02 冻结后按裁定期限实现；C5-ARCHIVE 排其后。
- 2026-11-19T14:46:43Z，qwen38mvb4.zzc，commit（R1 补充提交）：完成 T-01a R1（design §11、proposal PM 状态与 PM05、tasks T-11）。初审裁定已记：PM01 甲、PM04 0116 确认（LIVE-TARGETS 改 0117）、PM02 转 coder56 会审、PM03 待 R1。阻塞：无；待组长对 R1 定或上提业主、coder56 会审 PM02。下一步：两者合后冻结（ESD-003 与 §4 按 PM03／PM05 裁定同步改写）；期间先做 T-11 C5-ARCHIVE 短设计。
