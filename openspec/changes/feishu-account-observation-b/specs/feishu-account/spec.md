## ADDED Requirements
### Requirement: FR1-009 已验证账号观察与认证分离
系统 SHALL 只在成功认证且权威owner与完整域证明成立后观察账号，保留source_issuer原域；MUST NOT改变登录结果、认证归属、跨域合并或持久化上游token。观察30天、最小审计7天独立清理。结果 SHALL 限为observed／conflict／denied／unavailable／cleanup_unavailable，不回显异常正文。
#### Scenario: FR1-009-S01 来源与失败
- **WHEN** 认证失败、不同app／tenant／owner、缺union／冲突union、观察写失败或过期
- **THEN** 不伪造本人观察，不覆盖冲突union；观察失败不影响成功认证，token／profile／完整标识不进入新增日志与普通持久队列
### Requirement: FR1-010 本人脱敏只读与无提醒解绑
Console SHALL 逐请求只给N3 active本人返回服务端脱敏观察，no-store；MUST NOT新增登录、绑定、提醒、退订或解绑能力，GET不得续观察时间。API仅返回掩码字段，错误 SHALL 为unauthenticated／new_platform_required／must_change_password／inactive／method_not_allowed／account_observation_unavailable等固定码，不返回原始错误。
#### Scenario: FR1-010-S01 越权与隐私
- **WHEN** 无会话、停用、必须改密、Agent／管理员指定他人、legacy鉴权关闭、POST／DELETE、短标识、30天过期
- **THEN** 401／403／405或本人空列表；无他人记录、完整标识、令牌及正文，393px与两引擎展示可读
