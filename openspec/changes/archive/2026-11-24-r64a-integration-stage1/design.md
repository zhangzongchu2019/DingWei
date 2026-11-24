## 集成决策
保留精确输入原提交与全部祖先。先80ce1356（merge 643fd6b84e808610c790ce49bb2ce10839f024e4），后74311126（merge 4e67bae4f6733c08d4483db20c1b1ec58f23535e）。文本冲突0，两个输入的改动文件交集为空，产品语义核查见docs/reviews/r64a-integration-20261123/REPORT.md。无冲突修复提交，也不引入新接口、状态或错误码。

Go与canonical用UID1001、隔离HOME、PG strict；浏览器runner不选格，另外按既有S-MOBILE-2口径跑WebKit正向/变异。正式runner与选格诊断明确分列；任一红先对照r63锚，不能因输入各自PASS跳过组合验证。

版本仍0.2.3.43。helper返工件不合，本段不调用build.sh产出发布件。浏览器/Go用例自身临时编译的测试Hub不作发布制品。
