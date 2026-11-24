## ADDED Requirements

### Requirement: SL-009 显式飞书外部单次兼容发送
helper MUST 在Agent-only恢复队列之前，仅按明确的ou_/oc_ ID#owner_key[#BotName]地址分流一次外部send；不得因Agent身份、目录或权限失败通用降级。外部MUST先持久提交无正文的request/source/sender/摘要fence，最多写当前认证WS一次，返回unknown/accepted_by=unknown/retryable=false；同ID重试、重启或后台worker不得重发。fence不自动清理、与Agent共享冲突域及65536记录硬界。enrolled配置MUST从当前WS与nonce已验证Hub能力取真实owner；外部静态不支持MUST不可重试。reply工具与平台确认不属于本需求。

#### Scenario: SL-S026 合法外部地址与结果分层
- **WHEN** 当前WS可用、个人或群组ou_/oc_三段／旧两段目标合法且owner匹配
- **THEN** 原目标/正文/业务meta只写一帧，不进入Agent outbox，不添加Agent-only确认标记，返回unknown而非已确认

#### Scenario: SL-S027 写出结果未知与重启
- **WHEN** 同意图并发提交、WS写失败/取消、IPC回执丢失或helper重启后重复同ID
- **THEN** 相同摘要返回原source ID与unknown，外部正文累计最多写一次；改目标/正文或跨Agent/external换路同ID拒绝idempotency_conflict

#### Scenario: SL-S028 Agent身份不得降级
- **WHEN** Agent名称缺失、撤权、目录失败，或目标为不支持形状/不同owner key
- **THEN** 不触发外部WS发送；合法Agent继续稳定身份队列，不支持形状或权限拒绝retryable=false

#### Scenario: SL-S029 当前代际与enrolled owner
- **WHEN** enrolled配置以有效Hub capability取得真实owner，或fence提交后WS/有效sender变化
- **THEN** 不以enrolled占位拒合法owner；伪Hub来源/错nonce不得供给owner，代际变化不得写旧WS

#### Scenario: SL-S030 初次离线与先前未知
- **WHEN** 外部新意图无连接/无法确认enrolled身份，或先前已有fence而当前离线
- **THEN** 新意图明确未接管、external_transport_unavailable可重试且无fence；既有意图不重发，身份可确认时返回原unknown，不能确认时仅返回external_identity_unavailable/unknown

#### Scenario: SL-S031 fence容量与信息边界
- **WHEN** 外部未知fence达到共享记录上限、已很旧或调用方改sender查询
- **THEN** 不淘汰未知fence换取重发，满额local_queue_full且不写WS；只存摘要不存正文，错误sender不能取原意图身份

#### Scenario: SL-S032 原业务路由标记保持
- **WHEN** 外部兼容分支收到既有业务meta
- **THEN** 保留含ipc_body_amr_v1的原meta，外部正文含提及时Hub按既有AMR另行投递（与.39相同，非本单新增）；helper不新增fanout、不静态拒绝正文，外部始终unknown/不自动重发，AMR取舍变化另立单
