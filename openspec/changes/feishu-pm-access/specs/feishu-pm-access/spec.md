## ADDED Requirements

### Requirement: FPM-001 短期确认码
owner MUST 只能为本人active Agent生成绑定机器人域的60分钟一次性确认码，数据库仅存哈希。

#### Scenario: FPM-001-S1
- **WHEN** 码过期、已用、错租户或目标停用时认领
- **THEN** 拒绝且不产生授权

### Requirement: FPM-002 可信认领
Hub MUST 只接受原生认证私聊身份及内容绑定证明；确认码成功建立指定Agent与PM双向授权，不产生平台账号。

#### Scenario: FPM-002-S1
- **WHEN** 未绑定PM发送有效码
- **THEN** 回复可联系的Agent全名；重放不得激活

### Requirement: FPM-003 目标路由
Hub SHALL 只从有效许可候选选择显式全名、持久粘滞或唯一默认；失效选择及不支持引用不得回落猜测。

#### Scenario: FPM-003-S1
- **WHEN** 存在两个许可且无选择
- **THEN** 仅提示有权候选，不投递

### Requirement: FPM-004 双向守卫
Agent MUST 只能向owner、原合法组内对象或有效联系人发送；最终地址解析后核对；撤销后新入站和出站准入均拒绝。

#### Scenario: FPM-004-S1
- **WHEN** 消息排队后撤销许可
- **THEN** 未准入消息拒绝，不借重新授权复活

#### Scenario: FPM-004-S2
- **WHEN** 已撤销联系人的旧回程尚未发送，但PM后来取得独立的组内许可
- **THEN** 旧回程仍因原grant失效被拒绝，新发起的合法组内操作不受影响

### Requirement: FPM-005 持久一次发送
联系人出站 MUST 使用独立持久队列，物理调用前提交单次准入并核grant/凭据/域；超时或结果未知不重试物理调用。

#### Scenario: FPM-005-S1
- **WHEN** 物理发送超时或进程在准入后退出
- **THEN** 保持unknown或准入栅栏，旧普通writer不能发送

### Requirement: FPM-006 审计与保密
码生成、使用、撤销及跨owner投递 MUST 与变更或准入同事务审计，失败关闭；日志不含码、授权凭据或正文。

#### Scenario: FPM-006-S1
- **WHEN** 审计写入失败
- **THEN** 不激活许可或发起投递

#### Scenario: FPM-006-S2
- **WHEN** 绑定命令以JSON Unicode转义或全角井号表达，或普通文本引用了确认码
- **THEN** 持久内容中的码仍被脱敏，仅完整绑定命令可恢复一次临时消费副本，普通引用不恢复原码

#### Scenario: FPM-006-S3
- **WHEN** 有权审计者读取绑定使用审计行，按 target_id 关联授权记录
- **THEN** 能查回原已验证主体的 Principal.OpenID 且可重算 actor_hash，两个 PM 不串号，审计列不存 open_id 明文

### Requirement: FPM-007 开放和兼容
功能 SHALL 默认开启并提供全局应急开关；旧owner与合法组内规则不变；关闭后受管主体不落回宽路径。

#### Scenario: FPM-007-S1
- **WHEN** 功能关闭且已有联系人发消息
- **THEN** 拒绝联系人路径；旧owner正常

### Requirement: FPM-008 Console管理
Console MUST 在本人Agent入口显示确认码说明、已授权联系人与撤销操作；写操作验证登录owner及来源。

#### Scenario: FPM-008-S1
- **WHEN** 其他owner或跨源请求生成/撤销
- **THEN** 拒绝且原授权不变
