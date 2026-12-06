# 知识库隔离 PoC 基线

## Purpose

本基线把既有知识库接口与尚未接线的隔离 PoC 明确区分，目的是防止路径候选过滤器或文件子串检索被误当成具备授权、强类型元数据和检索审计的生产知识库。涉及 datad 接口事实与本机 PoC 文档，不影响既有服务运行或任何部署配置。

## Requirements

### Requirement: KBK-BASE-001 未接线的 PoC 不宣称生产能力

仓库 MUST 区分既有 datad KBProvider 与隔离 PoC；本机接口草案或纯路径测试通过 MUST NOT 被解释为内容安全、用户授权、完整索引代际或生产接入已经完成。

#### Scenario: 检查 PoC 入口

- **WHEN** 检查开工骨架及服务注册
- **THEN** 不存在本 PoC HTTP 服务、采集后台或 helper 工具接线，现网与既有包不受影响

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

### Requirement: KBK2-001 明确主体及企业权限
适配器 MUST 每次从可信绑定解析稳定主体、企业、策略与revision，只接受显式owner-domain-visibility三元组；不从请求字符串、服务账户或public默认推导权限。

#### Scenario: KBK2-001-S01 未绑定与换企业
- **WHEN** 没有可信context或使用另一部署的同名主体
- **THEN** 拒绝且不返回正文、私有锚或全局数量

### Requirement: KBK2-002 先受权候选再读体计分
Query MUST 在engine枚举/读体/计分之前构建受权CandidateSet，且不在冷Query中读取整代正文；当前generation与内部已验证catalog不符时失败关闭。

#### Scenario: KBK2-002-S01 高分私有条目
- **WHEN** 私有条目具有最高分但当前主体无权
- **THEN** engine IDs和body spy均不见该项，其分数不影响受权topK

### Requirement: KBK2-003 同代强Meta与服务端锚
命中 SHALL 按当前Source ID关联已验证Meta/commit/块摘要及服务端锚；缺owner、错版本、未知/重复ID或非法score不得返回。

#### Scenario: KBK2-003-S01 错代清单
- **WHEN** 清单Meta缺失或块/版本与本代不符
- **THEN** 内部刷新拒绝且请求不读取新非法代正文

### Requirement: KBK2-004 分页和fetch逐次绑定
cursor与不透明引用 MUST 绑定主体、企业、查询或Source ID、scope、policy/revision及generation；每页及fetch重新授权。

#### Scenario: KBK2-004-S01 撤权和换代
- **WHEN** 主体撤权、换主体、改查询/策略或代际前进
- **THEN** 旧引用/页cursor拒绝，不借旧缓存返回内容

### Requirement: KBK2-005 可靠审计失败关闭
每次检索、分页、fetch及拒绝 MUST 记录闭集审计；成功读取须先可靠写入，审计失败不返正文。审计只记录受权阶段数量、query_id与稳定ID，不记原正文/查询或全局候选规模。

#### Scenario: KBK2-005-S01 写入故障
- **WHEN** 审计sink或实际PG写入失败
- **THEN** Query/fetch返回统一错误和空结果，不能成功返回正文

### Requirement: KBK2-006 统一拒绝语义
无权、不存在、无匹配、坏引用及底层错误 SHALL 返回NOT_FOUND_OR_HIDDEN，不在错误/结果携带无权内容或全库计数。

#### Scenario: KBK2-006-S01 hidden与notfound
- **WHEN** 请求隐藏项或不存在项
- **THEN** 错误值/字符串一致且失败结果为空，拒绝审计无私有内容

### Requirement: KBK2-007 构建通路和旧入口隔离
适配器 MUST 拒绝Ingest(KBDoc)，仅保留K1验证过的内部具体构建通路；不得挂载全索引给FSGrep或以旧coordinator角色绕过绑定。

#### Scenario: KBK2-007-S01 旧HTTP调用
- **WHEN** 旧query或coordinator ingest指向本provider而没有可信绑定
- **THEN** 均失败，不写索引、不返回正文

### Requirement: KBK2-008 沙箱边界与可复核证据
本变更 MUST 只新增隔离PoC文件，运行正式负测、撤修、专用临时PG和完整仓库门；不改Console/helper或连接生产。

#### Scenario: KBK2-008-S01 缺PG环境
- **WHEN** 未提供专用测试库或地址不匹配K2沙箱
- **THEN** 具名SKIP或拒绝，不能声称PG实跑；正式交件另附专用PG与进程清理读数
