# 证据口径

- START／RUN／raw／INPUT.diff均按当次结果原样保留；历史中止与业务失败不折算PASS。最终完整门与23刀只取COUNTS.json钉住的51ef源及对应final5/receipt标签。
- 早期runner只有source_before；19:55Z之后额外写source_after。未向旧日志补造缺失字段。所附当前runner包含后加的source_after字段，实际测试命令、隔离env与原始INPUT可逐次核。
- WRAPPER-ASSESSMENT.json、GATES-INDEX.json、各MUTATIONS结果汇总是由原始输出或工具已返回退出码推导的元数据，不冒充进程原始日志。首批浏览器进程rc0但外层clean-tree断言rc1，随后五份receipt在canonical完成后真实重跑并通过；两层结果不混淆。
- synthetic PACKAGED／假Hub／假CLI行均为隔离测试夹具，不是本候选制包、生产交互或部署记录。证据不包含实际席位凭据、环境值或运行库。
- 额外审计扩展引用组长d90a8c36，只加指定三路径；不是独立复核PASS。独立复核通过后由集成席补真实坐标。
