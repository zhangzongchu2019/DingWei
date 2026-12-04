# O-EXT-CAP-OUTAGE-FIXTURE-RACE 裁定与原文

2026-12-04组长“L03 race归属裁定”：TestExternalCapabilitySurvivesDirectoryOutageWithoutLegacyFallback的DATA RACE在main c3423c47同环境同现，归基线夹具；L03内不修、原红保留。仅将这一项单列既有观察，不删除原aggregate1或其它逐项事实。

原文均固定在本分支8afe20e29bc84d5b4909410e9b1005900a770a9a，candidate SOURCE6a28dbda97cf34c3a2333f0e03be37775c4452d9/main SOURCEc3423c47eb96ea5a8cce83d4105c3cddf7793b6c；两边原-race-count3均native1/DATA RACE。命令/UTC在evidence/race-existing-fixture-candidate.RUN.json、race-existing-fixture-main.RUN.json及race-existing-fixture-comparison.json。

| 原文路径 | Git blob | 解压原文SHA256 |
| --- | --- | --- |
| docs/reviews/lite-helper-l03-20261204/evidence/race-existing-fixture-candidate.log.gz | 64fd9d73baca5ad4ec685be3df96fad779c0a974 | 4852218f36467a5ab2a6da1de6f7c1654a230f7a805ceb63dfa2a958376d23c9 |
| docs/reviews/lite-helper-l03-20261204/evidence/race-existing-fixture-main.log.gz | 885f64266289a15832a60d21c1f6ec4bd5cfbdfb | efb1cf760ffe1dae1592de9bf5479531c53cdc2d24e0712e0386117c786c1dd2 |

独立小单S-FIX-EXT-CAP-OUTAGE-RACE基main另分支coder56solzzc/fix-ext-cap-outage-race-20261204，SOURCE8c6133067d7070e64cae02eaf555a2fcba1d664b，证据tip1a57e59391c0123a688aa1bfd258b00532eb9f63已push/ls-remote一致。只改测试夹具：起WS前安装故障代理，后续只原子开关启故障，不在活跃WS/退出时换Store指针。修前三轮1（1fail/2pass、DATA RACE）、修后三轮0、整件撤修三轮1、两独立业务刀三轮红、恢复相关组57 PASS；完整canonical/m8/strict0。原业务段逐字不变。本小单尚待独立复核，未合回本L03或main，不作产品修复/上线许可。

L03完整race原文仍为aggregate1。原OBSERVATIONS.md所列其它失败与O-LITE-L03-SELFUPDATE-HEALTH-10S归属未定均保留；不能因这一项单列而抹掉它们。组长“除该既有项外全绿”的整门口径与现有其它原红之间，已通过3ea0047e2eb9补原文坐标并请核对（仅local_queued，不冒称对方已处理）；待明确余项裁定后追加，本次不伪造新整门rc0。

本次只追加文档与旧两端原文坐标，SOURCE6a28dbda、0126 DDL、产品/测试和全部旧native门读数均不变；不重跑未变大门，不开启L04。
