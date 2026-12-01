# 集成任务

- [x] T-01 钉输入与独立复核坐标，逐件合并并记录冲突
- [x] T-02 CTRL/STRFRAME融合与寻址兼容、晚到0120真实回归
- [x] T-03 单独版本位与允许清单审计提交
- [ ] T-04 最终SOURCE完整构建、PG strict、全量浏览器和OpenSpec strict
- [ ] T-05 四件与helper包摘要，报告/远端坐标交件
- [ ] T-06 独立复核、发布与现网验收（外部依赖，本席不勾）

## 交接记录
2026-12-01 coder56solzzc：输入合并至cc04d532d，融合定向门已运行并保留初始红；完成晚到0120临时PG验证，下一步冻结SOURCE并跑整门。不部署、不快进main。

2026-12-01 coder56solzzc：SOURCE6b7493558完整门两profile各1485例，均只在default_rules_native重生夹具缺win_rows时报错；补真实适配器尺寸24×80，不减屏障三次调用与零spawn断言，随后在新SOURCE重跑整门。旧rc1保留。

2026-12-01 coder56solzzc：SOURCE106e完整build0、helper双profile各1485绿、strict90/0、浏览器92/92 rc0；PG10包rc1，除已在acc复现的DEF外还发现本人冲突修正漏合rules六表/累计。Go overlay整migrate已0，现追加精确修正后在新SOURCE重跑完整门；旧红及92套原receipt保留，不豁免新红。
