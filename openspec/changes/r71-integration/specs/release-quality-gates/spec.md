# r71 发布组合验证

## ADDED Requirements

### Requirement: R71-INT-001 冻结输入与独立版本位

r71 MUST 从1d5941bc按序no-ff合入0eaf8460、dbe172e2、70a8baf4，不并其它候选；冲突 MUST 停报。版本0.2.3.56 SHALL 独立提交且页面源码不含版本钉值。

#### Scenario: 本地试合与实际树一致

- **WHEN** 冻结集合试合均干净并执行实际合并
- **THEN** 各步树与试合一致，父关系保留原tip，版本提交仅版本文件

### Requirement: R71-INT-002 同源完整门与真实失败

交件 MUST 在同一干净SOURCE使用官方Go1.22.2执行build.sh内置整门、相关整包PG strict、OpenSpec strict及不选格全量双引擎浏览器；SH_/DINGWEI_继承环境 MUST 剥离。SHA、TOOLCHAIN、SKIP具名及真实红 SHALL 入Git；具名既有红须同环境基线对照，其它红停报，不自验收。

#### Scenario: 产物与门可复算

- **WHEN** 构建/helper制包与所有门结束
- **THEN** 提供SOURCE/tree、四件与helper包SHA、原日志与清单；未跑/失败/缺环境不得换算PASS
