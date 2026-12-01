# 默认规则分发

## Purpose

本变更把平台默认规则从分散的本地资料和首业务附带指南改为获批版本发布、helper启动前校验加载及MCP认证后同源介绍，目的是明确规则来源、失败处理与实际加载证据。涉及Hub、helper、MCP和Console模块，不影响既有业务投递权限、私有指令正文及发行版本含义。

## ADDED Requirements

### Requirement: DRD-001 获批不可变发布与原子激活
平台 MUST 只由明确授权的规则发布者登记获批Git完整commit的固定两文档，保存version、文件长度/SHA256、manifest摘要与批准引用。草稿编辑不自动发布，同version不得对应不同内容；激活指针MUST通过预期seq的事务CAS切换，回退用新seq并保留审计，已撤销版本不得提供为有效版本。

#### Scenario: DRD-S001 正常登记与回退
- WHEN 发布者登记获批commit并随后按新批准回退到旧有效release
- THEN 两次激活seq递增，原release字节不变，审批和来源均可追溯

#### Scenario: DRD-S002 未授权或竞争发布
- WHEN 草稿作者无发布权、跨scope登记、同version内容改变或CAS旧seq过期
- THEN 拒绝激活，CAS冲突为publish_conflict，旧正式指针与原文不变

### Requirement: DRD-002 认证控制面与同一快照读取
规则解析器 SHALL 从认证连接决定作用域，提供rules_get_v1/result与MCP共用的版本快照读取。请求可选项目须授权；成功的两文件、manifest和seq必须同一快照。helper仅在X-DW-Default-Rules能力位存在时发新控制帧，并校验系统源、nonce及连接代际；控制帧包括拒绝结果MUST不进入业务/历史/AMR，不伪造processed。

#### Scenario: DRD-S003 正确拉取与未修改命中
- WHEN 已认证helper请求当前版本，或已有完整校验缓存请求not_modified
- THEN 返回同一descriptor；缺完整缓存时重取两文件，之后才能放行启动

#### Scenario: DRD-S004 未授权或伪造响应
- WHEN 无认证、项目越权、伪From/旧nonce/旧连接响应，或旧Hub缺能力位
- THEN auth_failed/scope_changed或拒收响应；缺能力位不发送未知帧，不能标已加载

### Requirement: DRD-003 启动屏障、原子写入与失败语义
helper MUST 在所有新CLI进程启动及业务注入前取得完整、校验后的本地快照；双文件与last-good原子激活，损坏或写失败不覆盖旧快照。按已批D1，纯unavailable可使用同scope且最后平台校验≤24h的有效缓存并标degraded_cache；integrity_failed、no_cache、auth_failed、scope_changed、revoked、过期/时钟不可判或local_write_failed均blocked，不能空规则启动。已知拒绝MUST持久阻止离线复用，新的完整在线校验才清除；较旧的并发安装不得清掉后来拒绝。首个连接判定前不得抢先缓存启动，blocked不得触发重连风暴。

#### Scenario: DRD-S005 正常启动与断网降级
- WHEN 两文档校验写入完成，或纯网络不可达但存在符合D1的同scope完整缓存
- THEN 先固定不可变快照再启动；后者明确标降级与旧version，不声称最新版

#### Scenario: DRD-S006 完整性或原子写失败
- WHEN SHA不符但有旧缓存，或写第二文件时崩溃、磁盘满、并发提交失败
- THEN 新启动不放行且不伪造已加载；旧last-good保持完整，无半新半旧文件组合；先知道拒绝再重启断网仍拒，校验后落盘途中出现新拒绝也不放行

#### Scenario: DRD-S019 握手限流不降级
- WHEN WS握手收到HTTP 429且存在24小时内的有效缓存
- THEN MUST 报rate_limited并阻止缓存启动，按既有指数退避重连；后续认证成功并在线校验完成后方可启动，不把限流当规则撤销或修改运行pin

### Requirement: DRD-004 增量CLI适配与私有指令保留
各CLI适配器 MUST 通过精确版本验证的增量加载入口把本地快照加入新上下文，保留原argv/provider、内置指令及私有CLAUDE.md/AGENTS.md/GEMINI.md；不能以覆盖文件、替换内置prompt或独立业务回合兜底。fresh、resume、自动respawn、tmux/绑定旧thread分别验证；配置成功不等于加载器确认，不支持或无法证明隔离时adapter_unsupported，不自动替换旧会话。

#### Scenario: DRD-S007 支持的CLI加载
- WHEN Claude append、Codex组合上下文或Gemini纯context扩展通过版本矩阵验证
- THEN 使用同一快照pin，私有文件字节与原有效指令保留，证据区分configured和loader_confirmed

#### Scenario: DRD-S008 旧thread与共享配置目录
- WHEN resume仍沿用旧规则、provider无法组合、同名扩展非自有或共享HOME影响别席
- THEN 不报新version已加载，阻止新业务接入并保留旧现场，报告待更新/不支持

### Requirement: DRD-005 MCP认证后同源介绍与精确版本工具
MCP MUST 每请求鉴权，2025 initialize.instructions提供摘要与descriptor，2026 discover命名空间meta及规则工具description提供摘要；两个codec提供get_default_rules和幂等report_rules_loaded。介绍与全文使用同一解析器和精确version/hash，未指定时取当前有效发布；serverInfo发行版本/旧codec边界保持。未知、撤销或不可用返回明确错误。按已批D4不额外阻断既有业务工具；提供规则不等于证明客户端服从。

#### Scenario: DRD-S009 介绍后并发发布
- WHEN 客户端先得到A介绍，发布者激活B，客户端按A的version/hash取全文
- THEN 有权限且A未撤销时仍返回A原文及摘要；当前available可另标B，不拼混版本

#### Scenario: DRD-S010 认证撤销或客户端不加载
- WHEN 后续工具请求认证失效，或客户端从未报告加载
- THEN 前者认证拒绝且不泄露规则；后者仅offered/unknown，不记已加载或自动通过

### Requirement: DRD-006 已加载规则的分级观测
helper SHALL 经协商的rules_report_v1/result周期报告version/hash/seq、CLI代际、阶段、confidence、pending及固定reason，MCP通过同语义工具自报。Console在现有席位可见权限内展示available/downloaded/configured/loader_confirmed/client_reported、降级/blocked/unknown/stale与接收时刻；下载、ACK、进程存活不得推断loaded。状态按认证来源和代际绑定，断开/过期失效，不改旧心跳v1字段。观测/限速均受4096上限约束，异步校验后写入须重核，解绑释放对应限速键；blocked报告不得把失效pin重标有效。

#### Scenario: DRD-S011 实际证据等级可见
- WHEN helper只写好缓存，之后适配器配置，再获得加载器证据；MCP另有客户端自报
- THEN Console分别显示相应阶段/来源，不把客户端自报当服务端验证模型服从

#### Scenario: DRD-S012 未知版本或观测失联
- WHEN 报告未知/已撤销版本，跨席位读取、旧连接迟到或超过TTL
- THEN 不展示有效loaded；越权拒绝、旧代际丢弃、过期标stale，写失败不确认已记录

### Requirement: DRD-007 作用域及三层冲突边界
系统 MUST 隔离origin/principal/组项目/policy revision的缓存和权限。可覆盖偏好按私有＞授权项目/组＞平台；授权、强制项目契约和CLI更高层指令不得被默认文本或私有偏好解除。项目同层矛盾或语义不可判时停争议动作并报来源；私有正文/摘要不上传，不覆盖其文件，不从发布文本推导新业务/部署权限。

#### Scenario: DRD-S013 偏好细化与强制约束
- WHEN 私有偏好细化平台默认，同时项目有强制验收或用户已有明确有效授权
- THEN 偏好可细化，强制验收与当前授权不被放宽；CLI原生层级限制如实记录

#### Scenario: DRD-S014 身份切换或多项目冲突
- WHEN 切换账号/项目或同层规则互相矛盾
- THEN 不复用旧scope缓存、不随机选组获胜，不上传私有规则，先停争议动作报告

### Requirement: DRD-008 运行期固定、兼容推行与可追溯回退
系统 MUST 在CLI存活期间固定loaded pin，新发布仅更新available/update_pending并经控制面合并提醒，不热换上下文、触发模型回合或重发业务。新受控启动重取规则，旧resume不能证明刷新时不得报新loaded。Hub先具备能力与获批release，再按CLI矩阵逐席启用；旧客户端明确unknown，回退只切新seq或停用新能力，不抹版本/审计。

#### Scenario: DRD-S015 长回合中发布与下次启动
- WHEN CLI处理长回合时规则更新，随后该CLI退出并启动支持的新上下文
- THEN 旧回合pin不变且无自动业务请求；下次校验加载新pin后再接业务

#### Scenario: DRD-S016 混合版本或回退
- WHEN 网络中同时存在旧helper、新helper和MCP，或批准回退
- THEN 各自版本/证据等级可区分，旧客户端无新未知帧，回退seq递增且不伪造全网同步

### Requirement: DRD-009 格式限额与最小记录
所有新接口 MUST 固定schema、键/值闭集与大小限制：原文单份≤64KiB、合计≤128KiB、base64响应≤256KiB、报告≤4096字节；拒绝非法UTF-8、重复键、未知schema、路径/外链和长度/摘要不符，不静默截断。日志及观测只记固定状态/原因、规则版本摘要/计数/UTC，不含规则正文、私有指令、路径、headers、URL、凭据或业务消息标识；不执行规则文件。

#### Scenario: DRD-S017 超限与恶意文件引用
- WHEN 超大响应、路径穿越、重复manifest键或未经批准文件出现
- THEN 返回integrity_failed或参数拒绝且不激活、不启动、不访问外部URL或执行内容

#### Scenario: DRD-S018 最小化诊断
- WHEN 注入含正文/凭据/路径的异常样本或周期报告失败
- THEN 输出只有固定reason及允许元数据，私有值不入日志，不影响已有业务投递状态
