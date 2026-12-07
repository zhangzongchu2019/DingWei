# DingWei 企业研发知识库

## Purpose

本变更把 DingWei 知识库从隔离 PoC 与无类型元数据、无授权过滤的旧 FSGrep 面改为按裁定 ref 采集、先授权后检索且引用可锚定的正式企业内部只读能力，目的是让 PM 经 Console 与只读 HTTP 面可追溯地读取知识（Agent 工具分面 KB-005 另单交付）。涉及既有 datad KBProvider、Console 与审计，不影响席内 helper、外部 MCP 网关、向量检索、连接器开放接口、企业项目知识库和独立 D-10 文件服务小修。

## ADDED Requirements

### Requirement: KB-001 获准 ref、路径与完整重建

系统 MUST 只索引 `main`、`preprod`、`review/opus50tc2k/rulings` 和 `tasks/v0.1-B` 的 `runbooks/`，其余 review 分支 MUST NOT 入索引。每条索引 MUST 绑定 ref 与完整 commit；观察到获准分支前进 MUST 重建该 ref 的完整新代，不得混合不同 commit。评审件只收 `REPORT.md`、`README.md`、`MANIFEST.json`，所有 `raw/` MUST 排除。

#### Scenario: 四 ref 与其它 review 分支

- **WHEN** 采集器遍历四个获准 ref 及另一 review 分支
- **THEN** 只有获准路径进入索引，板件 ref 仅有 `runbooks/`，另一 review 分支没有任何条目

#### Scenario: 分支前进与重建失败

- **WHEN** 某获准 ref tip 变化且新代尚未完整校验，或重建中途失败
- **THEN** 新代不得与旧代混合或提前可见，失败不得用空索引覆盖旧代，旧代以原 commit 和 `suspect` 状态呈现

#### Scenario: 证据降档

- **WHEN** 评审目录同时含三件降档文件、其它正文和任意深度 `raw/`
- **THEN** 只有三件降档文件可通过路径准入，raw 与其它证据日志均不读取入索引

### Requirement: KB-002 强类型 Meta 与两态生命周期

`KBDoc.Meta` MUST 以强类型结构保存 `domain_level`、`owner_key`、`visibility`、`type`、`anchors[]`、版本时刻和 `state`，替换 `json.RawMessage`。缺字段、错枚举、空 owner 或未知锚类型 MUST fail-closed；一期状态 MUST 仅为 `active`／`suspect`。

#### Scenario: 合法与缺失元数据

- **WHEN** 条目分别带完整合法 Meta、缺 owner、错 visibility 或空 anchors
- **THEN** 完整条目可入站，其余均拒绝且不得默认成 public 或 active

#### Scenario: 旧代与内部锚漂移

- **WHEN** 已入条目所属 ref 已前进，或后续校验发现内部锚不再一致
- **THEN** 条目标为 suspect 并保留原 commit，不得冒称当前 active 或直接转入未实现的 archived 状态

### Requirement: KB-003 Git 分块采集与三类锚

采集器 MUST 在既有 KBProvider 面内以只读 Git 遍历、路径准入和有界分块生成条目，并打 `code`／`artifact`／`external` 三类锚；一期 MUST NOT 打 `deploy` 锚或引入独立知识库服务、外部检索依赖。symlink、gitlink、超限及不可解析坐标 MUST 安全拒绝。

#### Scenario: 三类锚与稳定引用

- **WHEN** 获准 Markdown 含同仓代码引用、证据清单坐标和外部链接
- **THEN** 生成对应三类锚，内部锚固定完整 commit，chunk 引用含 ref、path 与块定位，外部链接不被抓取成一期正文

#### Scenario: deploy 与不安全 Git 项

- **WHEN** 输入请求生成 deploy 锚，或 tree 含 symlink、gitlink、超限文件
- **THEN** 不生成 deploy 锚，不安全或超限项不得绕过边界进入可见索引，错误只带安全坐标

### Requirement: KB-004 先过滤后检索与统一拒绝

系统 MUST 按单企业部署的 enterprise 边界键、principal、visibility 先形成授权候选集再检索排序，不额外设计多企业、多租户控制面。搜索、fetch、分页对不存在或无权对象 MUST 统一返回 `NOT_FOUND_OR_HIDDEN`，不得以空集、计数、摘要、时序差异或旧缓存泄露存在性；cursor MUST 绑定主体、策略版本与索引代际。

#### Scenario: 服务账号有权但用户无权

- **WHEN** 后端服务身份可读取索引而当前 principal 无权读取某命中
- **THEN** 该文档在检索前即被排除，响应为 NOT_FOUND_OR_HIDDEN，且不泄露其标题、路径、分数或过滤前数量

#### Scenario: 撤权与 cursor 变更

- **WHEN** 用户被撤权、策略版本变化，或 cursor 被用于另一 principal、企业、查询或 generation
- **THEN** 后续分页与 fetch 均拒绝，旧 cursor 和缓存不得恢复访问

#### Scenario: NP 会话主体唯一来源

- **WHEN** 解析 KB 访问主体
- **THEN** principal 只来自服务端已认证 NP 会话缝（RequireConsolePrincipal 注入的上下文值），请求参数、头部或浏览器自报身份一律拒绝；服务账号身份不得代用户取得授权，服务账号有权而用户无权时该用户仍被拒

#### Scenario: 逐次现解析与默认零授权

- **WHEN** 每次 query、fetch 或分页解析授权
- **THEN** 身份与 owner 授权逐次现读、不跨请求缓存，解析中途身份失效即拒；未知 principal 默认零授权；owner 映射文件非 0600、超界、坏 JSON、未知字段或无效授权项一律 fail-closed

### Requirement: KB-006 Console 只读检索页

Console MUST 提供一个复用 R5 授权、只读渲染与错误映射的检索页，展示命中及 ref、完整 commit、path、锚、状态和索引时刻。一期 MUST NOT 提供编辑、ingest、导出或推送；后期导出／推送也只能另审归属域内 public 子集。

#### Scenario: PM 查询与查看引用

- **WHEN** 获权 PM 在 Console 查询并打开命中
- **THEN** 页面与只读 HTTP 面使用同一授权策略，显示完整结构化锚和 active／suspect，不提供写回操作

#### Scenario: 无权对象与导出入口

- **WHEN** PM 查询无权对象或检查一期页面及 API 的导出／推送能力
- **THEN** 无权对象统一返回 NOT_FOUND_OR_HIDDEN，一期不存在导出／推送入口，public 不被解释为互联网公开

### Requirement: KB-007 索引入站安全与外部边界

系统 MUST 在读取前排除 raw、日志、二进制、凭据、登录态与禁读路径，并按 §22.5 对获准正文做内容级 fail-closed 判定。拒收反馈 MUST 只含 `rule_id`／`category`／`policy_version`，MUST NOT 回显原值、给出命中串 digest 或位置偏移与长度。KB 采集与读取 MUST NOT 绕经文件服务，源码只经 Git；文件服务非源码收口是独立 D-10 外部依赖，本变更 MUST NOT 重复其实现。一期 MUST NOT 新增许可证否决闸，后续引入组件 MUST 记录许可证与出处。

#### Scenario: raw 与凭据形状

- **WHEN** 获准三件降档文件含秘密形状，或路径命中 raw、私钥、令牌、登录态及禁读规则
- **THEN** 路径项不读取，内容项拒收且反馈只给 rule_id／category／policy_version；禁回显原值，禁给命中串 digest，禁给位置偏移与长度，判不准时按更高密级处理

#### Scenario: 文件服务依赖边界

- **WHEN** KB 输入被要求经文件服务中转，或独立 D-10 尚未交付
- **THEN** KB 不建立该绕路，也不代替 D-10 修改白名单；只引用 D-10 的交付坐标与状态，源码仍只经 Git

#### Scenario: 许可证记录不作否决线

- **WHEN** 后续选型记录 BSL、AGPL 或其它许可证及出处
- **THEN** 平台按企业内部研发使用边界由人判断，不自动触发一期许可证否决闸；本变更自身仍不得新增依赖

### Requirement: KB-008 检索审计且不记无权正文

系统 MUST 对 search、fetch、分页和拒绝记录 `query_id`、principal、scope、候选数、命中数、结果及拒绝理由，审计计数 MUST 取自授权后的对应阶段。审计 MUST NOT 记录无权正文、标题、路径、摘要或秘密匹配值；审计写入失败 MUST fail-closed。

#### Scenario: 允许与拒绝的审计

- **WHEN** 用户产生一次正常检索和一次无权 fetch
- **THEN** 两条审计可按 query_id 区分并记录规定字段，拒绝理由仅向获授权审计面开放，不含无权内容或过滤前全局计数

#### Scenario: 审计不可用

- **WHEN** 检索请求无法写入既有审计面
- **THEN** 本次读取不返回知识正文并报告可用错误，不产生无审计的成功读取

### Requirement: KB-009 准入拒收按文档跳过与防毒化护栏

系统 MUST 把准入拒收（闭标签 `KBK_META`／`KBK_CONTENT`）按文档跳过并计入闭标签计数；系统／完整性失败（读取错误、尺寸不符、坐标漂移、上下文取消、限额）MUST 整代中止，不得被当作拒收跳过。整代原子发布 MUST 不变：新代未完整校验不得提前可见或与旧代混合。跳过的文档 MUST NOT 回显路径或命中值。防毒化护栏：与上一成功代相比，任一 ref 的准入通过数下降超过 50%，或拒收占比超过 80%，该代 MUST 判 suspect、不发布、保旧代并告警；阈值 MUST 写成常量（B5 按真实读数调整须再报）；首代无上一代时只用占比护栏。`Stats` MUST 新增拒收计数字段（总数与闭标签分布），不得含路径或命中值。

周期采集路径（D-6 `Sync`／`Run`）的护栏判定、Refresh／重建失败与缺 ref suspect MUST 以闭标签聚合错误到达告警缝，语义见「周期采集路径告警」「告警闭标签化」两场景。

#### Scenario: 拒收跳过与闭标签计数

- **WHEN** 一代内部分文档被 Meta 或内容准入拒收、其余文档通过
- **THEN** 该代正常发布且只含通过文档，拒收按闭标签计数，输出与日志不含被跳过文档的路径或命中值

#### Scenario: 系统失败整代中止

- **WHEN** 重建中途发生读取失败、尺寸不符或坐标漂移
- **THEN** 整代中止、旧代不被覆盖，该失败不计入拒收跳过

#### Scenario: 整代原子发布不变

- **WHEN** 新代尚未完整校验
- **THEN** 新代不得提前可见或与旧代混合，发布仍是一次指针切换

#### Scenario: 通过数骤降护栏

- **WHEN** 存在上一成功代且新代准入通过数下降超过 50%
- **THEN** 新代判 suspect、不发布、保旧代并告警

#### Scenario: 拒收占比护栏（含首代）

- **WHEN** 拒收占比超过 80%（首代无上一代时同样适用）
- **THEN** 新代判 suspect、不发布、保旧代并告警

#### Scenario: 阈值常量

- **WHEN** 需要调整护栏阈值
- **THEN** 只能修改常量并重新报批，不得成为运行时查询参数或调用方传入值

#### Scenario: 周期采集路径告警

- **WHEN** D-6 周期 Sync 中任一 ref 的 Refresh／重建失败（含护栏 ErrGuard），或已见 ref 缺失而判 suspect
- **THEN** 该失败 MUST 以闭标签错误并入 Sync 返回值，Run 每周期至多经 OnError 告警一次；逐 ref 继续处理、保旧代、新代不发布的语义 MUST 不变；告警内容只含闭标签哨兵（KBK_SOURCE／KBK_LIMIT／KBK_ADMISSION／KBK_GUARD 及其闭子标签）与获准 ref 名

#### Scenario: 告警闭标签化

- **WHEN** 失败的原始错误是含路径的系统错误（如文件权限错误）
- **THEN** 并入 Sync 返回值与告警的错误 MUST 归约为闭标签哨兵，不得含原始系统错误文本、路径或命中值

### Requirement: KB-010 受信根白名单（TrustedRoot）

沙箱受信根 MUST 来自配置白名单，默认 `/tmp` 且默认行为不变。受信根外路径 MUST 拒；沙箱或路径任一分量为 symlink MUST 拒；bare 仓含 `objects/info/alternates`、`info/grafts`、`commondir`、`worktrees` MUST 拒；沙箱权限非 `0700` MUST 拒；配置白名单外的根 MUST 拒。其余全部既有 guard（路径白名单、raw 排除、只读 git、环境剥离、指纹封条等）MUST 保留。

#### Scenario: 受信根外路径拒

- **WHEN** 沙箱或其子路径位于受信根之外
- **THEN** 拒绝，不进入读取或发布

#### Scenario: symlink 拒

- **WHEN** 沙箱本身或路径任一分量为符号链接
- **THEN** 拒绝

#### Scenario: alternates 拒

- **WHEN** bare 仓存在 objects/info/alternates、info/grafts、commondir 或 worktrees
- **THEN** 拒绝

#### Scenario: 权限非 0700 拒

- **WHEN** 沙箱目录权限不是 0700
- **THEN** 拒绝

#### Scenario: config 白名单外拒

- **WHEN** 某根不在配置白名单内，即使路径合法且权限 0700
- **THEN** 拒绝

#### Scenario: 默认行为不变

- **WHEN** 未显式配置白名单
- **THEN** 受信根为 /tmp，行为与既有默认一致

### Requirement: KB-011 Hub→datad 受权主体传递与最小权限服务凭据

Console MUST NOT 装配受权 Provider 或直接读镜像/索引目录，MUST 只经 loopback 调 datad 受权读者面。datad MUST 只在调用方持有效 Hub 专用服务凭据（角色 hub-kb-reader，MUST NOT 复用 coordinator）时才接受主体断言；无凭据/非 Hub 凭据自带主体、ServiceAccount 主体 MUST 拒；任何解析失败 MUST fail-closed 统一 NOT_FOUND_OR_HIDDEN。主体断言 MUST 只作「查谁」输入；datad 每请求 MUST 经 NPPrincipalSource 现解析授权（KB-004），MUST NOT 采信断言角色/权限。datad KB 面 MUST 只听 127.0.0.1；凭据 MUST NOT 进日志/页面/SW。KB 开关 MUST 用独立 DW_KB_* 命名空间（默认关），MUST NOT 与 DW_OPENSPEC_* 混用；KB-scoped 下非 KB 面 MUST NOT 暴露。

#### Scenario: 无凭据带主体被拒

- **WHEN** 请求不带有效 Hub 服务凭据却携带主体断言
- **THEN** 拒绝，不进入检索，统一 NOT_FOUND_OR_HIDDEN／401，不泄露存在性

#### Scenario: 非 Hub 凭据带主体被拒

- **WHEN** 持 coordinator 或 member 等非 hub-kb-reader 凭据的调用方携带主体断言；Hub 专用凭据为 `DATAD_TOKENS_FILE` 内独立条目（角色 `hub-kb-reader`，最小权限只读 KB 面，不复用 coordinator token）
- **THEN** 拒绝（403），不进入检索；只有该独立 Hub 凭据可传递主体

#### Scenario: ServiceAccount 主体被拒

- **WHEN** 主体断言标记 ServiceAccount
- **THEN** 拒绝，统一 NOT_FOUND_OR_HIDDEN，服务账号不得代用户

#### Scenario: 断言携带角色不被采信

- **WHEN** 主体断言携带角色或授权字段，而该主体在可信 owner 映射中零授权
- **THEN** 有效授权仍取自逐次现读的可信 owner 映射，断言角色/授权不被采信，该主体仍统一拒绝

#### Scenario: 只听 loopback 与非 KB 面不暴露

- **WHEN** KB-scoped 模式启动（开关命名空间 `DW_KB_READ_ENABLED`／`DW_KB_MIRROR_ROOT`／`DW_KB_OWNER_GRANTS_FILE`／`DW_KB_ENTERPRISE`，默认关，不与 `DW_OPENSPEC_*` 混用）
- **THEN** 只监听 127.0.0.1，非 KB 面（assignment/dispatch/config/skill 等）不注册不暴露

#### Scenario: 凭据不进日志页面 SW

- **WHEN** 处理 KB 读请求或渲染 Console 页
- **THEN** 服务凭据不出现在日志、页面正文或 SW/CacheStorage；API/详情/个人结果 no-store

#### Scenario: 默认关零 Console KB 路由

- **WHEN** `DW_KB_READ_ENABLED` 非 1（默认关）或 KB 读 client 装配未成功
- **THEN** Console MUST NOT 注册任何 KB 路由（`/console/kb`、`/api/console/kb-read`、`/api/console/kb-fetch`），请求走既有 404 兜底而非 503；开启且装配成功时三条路由 MUST 全部注册且全部挂认人中间件（RequireConsolePrincipal）
