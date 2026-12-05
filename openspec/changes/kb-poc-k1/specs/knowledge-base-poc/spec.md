## Purpose

本变更把知识库隔离原型从旧主线的设计假设改为已对齐的新主线里程碑与完整K1沙箱采集，目的是在不改既有包、不接生产和不引新依赖的前提下固定采集候选边界。涉及新的 kbpoc 包、测试与设计记录，不影响 datad、Console、helper、外部网关和文件服务。

## ADDED Requirements

### Requirement: KBK-001 四 ref 与三件证据的读前候选

路径 gate MUST 精确限制 main、preprod、review/opus50tc2k/rulings、tasks/v0.1-B；tasks MUST 仅根runbooks Markdown，评审件 MUST 仅 REPORT.md/README.md/MANIFEST.json。其它路径按冻结设计与明确常量，不可用环境扩权。CheckPath通过 MUST NOT 被当成可发布或用户授权。

#### Scenario: 白名单与窄任务域

- **WHEN** 传入获准正文、其它review分支、tasks非runbooks、或非三件证据
- **THEN** 获准正文为候选，其余拒；撤ref/tasks/证据任一守卫的对应负测业务红

### Requirement: KBK-002 排除、普通Git项与安全拒收

gate MUST 在正文读取前拒任意深度raw、凭据/登录态/禁读恢复文件、缓存、非获准格式、不规范路径、symlink/gitlink/目录。拒收 MUST 只含闭集rule_id/category/policy_version，不回显值、路径、摘要或偏移。三件证据仍 MUST 经后续内容gate。

#### Scenario: raw和敏感路径不能借REPORT穿过

- **WHEN** REPORT位于raw/secrets/登录态目录，或mode为symlink/gitlink，或路径穿越/非规范
- **THEN** 路径在无I/O的gate即拒；分别撤raw/敏感路径/mode/规范化守卫，对应正式负测红，恢复绿

### Requirement: KBK-003 新包与隔离读取实现

本次骨架 MUST 仅新增，不改既有包、依赖或版本。通过Snapshot/TreeEntry、LocalGitReader/ContentGate/GenerationBuilder实现隔离读取与发布；MUST NOT 注册HTTP、helper、Console或datad采集。后续reader MUST 只读显式隔离克隆、固定完整commit与有界blob，禁止网络/checkout/hooks/真实HOME/在线IPC。

#### Scenario: 检查接线与已有文件

- **WHEN** 对基线检查diff和新包依赖
- **THEN** 既有文件修改删除为0，只有新包和文档/测试/工具，没有服务注册或外部组件，索引只在私有沙箱

### Requirement: KBK-004 对齐里程碑与r67优先

对齐稿 MUST 对照冻结设计与指定主线逐项列影响，K1～Kn各列交付、可判定验收/撤修刀、人日与依赖；K1 MUST 估3～5人日且只在沙箱运行。r67令到 MUST 暂停本单并记录真实现场，不把中断门标绿。

#### Scenario: 审阅任务状态

- **WHEN** 审阅开工交付或发生r67抢占
- **THEN** 骨架已做与完整K1未做清晰分列，r67先行，未部署未触现网，不冒称整期完成

### Requirement: KBK-005 完整K1的原子代际与内容门

完整K1 MUST 对每ref在tip或policy变化后重建完整新代；Meta/锚/内容/限额缺失或失败 MUST 阻止发布，旧代保留suspect，不混commit或空覆盖。内存/时间/文件/块与总量 MUST 有界，超限不静默截断。独立复核MUST单列，不得用自测代替。发布后目录fsync报错MUST对账CURRENT，不冒称一定未提交；进程kill不等于断电证明。

#### Scenario: 新代失败或准入被撤

- **WHEN** K1注入内容秘密、缺Meta、deploy锚、重建失败或超限
- **THEN** 新代不可见、原代和引用可复算；分别撤内容/Meta/deploy/原子发布保护必红，恢复绿后方可判完整K1


#### Scenario: 批准的runbooks别名与可信Meta

- **WHEN** main/preprod读取docs/runbooks，或tasks/rulings试图沿用该别名，或真实文档缺可信owner/Meta
- **THEN** 仅前两获准ref为路径候选；其它ref拒别名，缺Meta在正文读取前拒且不伪造public/owner

#### Scenario: 资源限额与真实崩溃

- **WHEN** 分块/序列化达到预算，或子进程在发布前被SIGKILL
- **THEN** 有界终止、不静默截断、不暴露半代；原代suspect且重启可恢复；保存实际子进程PID与终止读数
