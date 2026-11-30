# r68-integration-v2 Specification

## Purpose
本变更把原r68中尚未覆盖旧在线快照的Console实现替换成经过返工与双引擎回归的新组合，目的是在固定来源和同一版本下重新建立完整测试证据。涉及集成分支、版本与质量门记录，不影响独立发布授权及现网配置。

## Requirements

### Requirement: R68V2-001 顺序与范围保持
集成 MUST 从3ee430cf依次no-ff合752feec8和返工2600569b6，保留两个来源及第一父顺序，合并blob与来源一致；与旧daf8a6d1除文档/规格外只允许返工Console与既有回归差异。

#### Scenario: R68V2-S001 无冲突顺序合并
- **WHEN** 两指定输入远端已核且返工完整门完成
- **THEN** 两个merge父关系准确、来源文件并集一致，旧集成对照无额外运行改动

### Requirement: R68V2-002 独立版本提交
集成 SHALL 独立提交八件版本同步为0.2.3.50，其blob与旧r68批准版本位一致；MUST 不在页面写死版本、不改SQL迁移或helper逻辑。

#### Scenario: R68V2-S002 同步版本与可复现源
- **WHEN** 两次merge后抬版本
- **THEN** 仅八版本文件改变，官方SOURCE_COMMIT构建与helper包准确绑定source/tree

### Requirement: R68V2-003 完整门与诚实证据
候选 MUST 运行完整run-build-tests、identity/extseat/m8/cmd/workpulse整包PG strict、无选格全量浏览器、strict与坐标检查，SHALL 保留Go逐名SKIP及与main和旧集成的双向差集、失败尝试与原日志hash；推送后核远端，不自发布。

#### Scenario: R68V2-S003 新组合整跑
- **WHEN** 固定SOURCE通过所有指定门
- **THEN** 交件包括精确tip/tree/ls-remote、每门读数和原日志；未跑不得计绿、环境失败不得当业务撤修红、不得以旧集成绿代替
