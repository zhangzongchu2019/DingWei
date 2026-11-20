# r63 集成任务

- [x] T-01 七冻结锚与main坐标经Git独立获取核对。
- [x] T-02 按N4/C6/HELPER/LT/DD/N6/C5七独立merge，冲突留在对应merge。
- [x] T-03 合后PG/SQLite迁移清单核对，钉值独立提交。
- [x] T-04 LT真实复用事务探针替换失效CreateTempGroup探针，独立提交。
- [x] T-05 C5实际归档不进入N6通知队列，增加正向控制格。
- [x] T-06 交叠定向回归与窄刀，修前红/修后绿原件保留。
- [ ] T-07 全部PG包不选格、canonical双profile、浏览器全量、strict。
- [ ] T-08 m8整包严格串行5轮与ViewMentionRoute count20，Z3按真实读数处理。
- [ ] T-09 固定SOURCE_COMMIT、Go1.22.2官方脚本双构建，四产物cmp相同。
- [ ] T-10 证据提交、tip/tree/ls-remote交组长独立复核。

## 交接记录

2026-11-20 coder56solzzc.zzc：完成七片合并、独立钉值与探针提交；当前预检中。阻塞：待全部回归读数，尚不自签验收。下一步收预检、补窄刀并固定候选锚开完整门。引用坐标见MERGES.json及Git历史。

2026-11-20 coder56solzzc.zzc，6d94038ba：完成四把交叠窄刀与事务收尾修正；原c834部分运行留证为superseded。阻塞：尚待同一新候选完整门。下一步固定新锚，全部门重新跑，旧运行不拼接。
