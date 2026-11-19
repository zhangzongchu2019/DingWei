# 任务

- [x] T-01 短设计：proposal／design／specs（extseat-dedup 能力最小基线＋context）／tasks，openspec strict rc0；基线 5248e813 实读迁移号与代码坐标。
- [ ] T-02 组长＋coder56 复核设计，裁定 PM01～PM04（含 0116 对号）；冻结后定实现期限。
- [ ] T-03 实现配对自动去重：issueToken 候选查询＋Reusable 判定＋复用行 effects＋审计 extseat.dedup_reused（ESD-001／002／007）。
- [ ] T-04 按 PM02／PM03 裁定实现无配对键与三路代际统一（ESD-003／004）。
- [ ] T-05 0116 索引迁移＋账本断言同步（domains_test／migrate_test／consent_test）（ESD-006）。
- [ ] T-06 回归格 G1～G14（真 PG）＋GROUPS／COPY 冻结格复核（ESD 各 Scenario）。
- [ ] T-07 刀 K1～K7：编译 0／业务红／还原绿，逐把原日志。
- [ ] T-08 门：canonical 双 profile、聚焦四包真 PG strict 三遍、迁移三遍、focused race、openspec strict、m8 五轮（Z-3 三格白名单）、浏览器全量 runner；负载限额按组长令。
- [ ] T-09 REPORT＋SHA256SUMS＋VERIFY（含披露：自动短名事实、DCR 假设 A1、存量残余、回退行为）。
- [ ] T-10 交件报分支＋tip＋门读数，组长终审；S-C5-ARCHIVE 短设计按派单排在本片设计冻结、实现开工后或其后。

## 交接记录

- 2026-11-19T14:37:49Z，qwen38mvb4.zzc，commit（本提交）：完成 T-01 短设计（openspec change extseat-dedup-a，strict rc0（change 单验 valid；--all --strict 51 passed 0 failed），日志见 docs/reviews/extseat-dedup-a/evidence/）。阻塞：无；待组长复核裁定 PM01～PM04 与 0116 对号。下一步：T-02 冻结后按裁定期限实现；C5-ARCHIVE 排其后。
