# external-mcp-target-reply Specification

## Purpose
本变更把内部席位主动发送外部MCP Agent从目录缺失与路由失败改为授权范围内的稳定身份投递，目的是恢复可回复性与准确持久确认。涉及Hub恢复入口、既有PG外部inbox及helper回执校验，不影响自动回程禁用策略与飞书B结果协议。

## ADDED Requirements

### Requirement: ETF-001 授权目录
Hub SHALL 保留MentionCandidates已筛选的external候选；MUST 不扩展当前consent，不向无权内部席列出外部目标。

#### Scenario: ETF-S001 外部目标可见
- **WHEN** 内部席与外部MCP Agent有当前授权关系
- **THEN** targets包含其稳定agent_id和全名；撤权后目录不含该目标

### Requirement: ETF-002 稳定跨owner投递
恢复入口 MUST 保留active、全名、sender认证、当前consent及PG现核，通过后以稳定target.ID投递；不得按短名改投同名或其它owner。PG摘要幂等与冲突拒绝 MUST 保留。

#### Scenario: ETF-S002 旧helper可达
- **WHEN** 冻结.41 helper从新Hub目录取得跨owner外部目标并同source恢复三次
- **THEN** 外部check仅有一个正文项，发送方诚实unknown；同source异正文拒绝且无第二项

#### Scenario: ETF-S003 当前撤权
- **WHEN** 本地仍有旧目录但当前授权被撤回
- **THEN** Hub拒绝新发送，PG inbox零新项

### Requirement: ETF-003 精确回执格式
helper SHALL 同时在receive、query_status与共享CLI/MCP checked_outcome接受dw-ext_后64位小写hex；MUST 保留旧dw-dlv_格式、WS/nonce/来源/durable守卫、取消与pending清理。

#### Scenario: ETF-S004 新helper确认
- **WHEN** 当前连接收到匹配source/nonce且durable=true的外部queued回执
- **THEN** 本地转hub_durable_queued且不再恢复正文；错误连接/nonce/短ID不得成功

### Requirement: ETF-004 既有保护不回退
自动回程禁用名单与replyToOrigin门 MUST 保留；B路径、lock与生命周期保护不变。版本 MUST 不在实现期抬升；真实MCP/飞书验证与helper升级须另授权。

#### Scenario: ETF-S005 手动与自动边界
- **WHEN** 禁用自动回程的席位主动send外部全名
- **THEN** 主动发送按授权处理；自动回程仍被原门阻止，不能把主动发送修复变为自动回程放开

### Requirement: ETF-005 名称域与协议归属
helper MUST 仅把完整合法飞书三段分为external_target；合法Agent全名不按ou_/oc_前缀误分，MUST 查原稳定目录且查无仍拒。Hub MUST 把明确Agent恢复帧交回现核身份/consent，不以失败通用降级。原两段未知fence SHALL 保留可查询、不得自动重发；未升级旧helper行为不变。

#### Scenario: ETF-S006 B与前缀Agent同WS
- **WHEN** 新helper已协商B并向授权的ou_AG17.owner类Agent全名普通发送
- **THEN** 走稳定Agent恢复协议，PG inbox一项且发送方持久确认，不误走飞书或被B吞掉

#### Scenario: ETF-S007 三段与拒绝交叉
- **WHEN** 完整飞书三段、畸形三段、未知前缀Agent或旧两段新意图提交
- **THEN** 只有合法三段走飞书；其它按静态形状或稳定目录拒绝，零通用降级；旧两段fence仍按原source查询unknown且零重发
