| 门 | 原始结果/源码 |
| --- | --- |
| 完整run-build-tests | rc0；SOURCE `1e1bd7ada33db3d0dc1ad6ef4f419bf4173dceda`；2026-11-30T14:44:02.490999+00:00～2026-11-30T14:54:21.564725+00:00；helper两profile各1405，Python27文件316例，shell2（分项，不混Go/package） |
| OpenSpec strict | rc0；SOURCE `1e1bd7ada33db3d0dc1ad6ef4f419bf4173dceda`；2026-11-30T14:35:26.807759+00:00～2026-11-30T14:35:27.428941+00:00；71 passed/0 failed |
| 全量浏览器runner | rc0；SOURCE `a012882f0d26e3be9f00bb19fd91549eceed83dc`；2026-11-30T14:00:49.788078+00:00～2026-11-30T14:39:52.863925+00:00；全76套，无选格，新增规则UI两引擎各6格；洪流5322/s、晚到5988/s |
| 原生Codex隔离装配 | rc0；SOURCE `bbf6a36f60aea0c62cb31503d9a1573fa3bedfdc`；2026-11-30T14:15:21.937381+00:00～2026-11-30T14:15:23.434412+00:00 |
| 原生Claude隔离装配 | rc0；SOURCE `bbf6a36f60aea0c62cb31503d9a1573fa3bedfdc`；2026-11-30T14:15:23.093777+00:00～2026-11-30T14:15:25.106729+00:00 |
| cmd/workpulse整包PG strict重查 | rc0；SOURCE `1e1bd7ada33db3d0dc1ad6ef4f419bf4173dceda`；2026-11-30T14:26:48.630498+00:00～2026-11-30T14:31:55.915312+00:00 |
| Go六包PG strict | 第一轮6包命令rc1（5包通过，cmd一例临时PG连接拒绝），cmd整包重查rc0；六包有效结果2655 PASS/43 SKIP/0 FAIL（包含子用例），SKIP名单原样保存。非单次六包全绿声明。 |
| 撤修矩阵 | 25有效格/75条：Go11，Python12，UI双引擎2；均0/1/0，独立业务标记。固定SOURCE1da，相关输入与1e相同。 |
