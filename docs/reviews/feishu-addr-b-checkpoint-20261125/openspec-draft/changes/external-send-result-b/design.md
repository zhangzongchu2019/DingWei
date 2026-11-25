# 技术决策

完整协议与数据面见../../../DESIGN.md；迁移见SCHEMA-DRAFT.md；测量见SLO-FAULT-PLAN.md。

所有新接口/状态/错误对应FRB-001～010：cap、DW_EXTERNAL_SEND_RECEIPT_V1_ENABLED及协商001；认证K/HMAC/可信domain配置及epoch、idempotency_conflict与permission_denied 002；preparing/queued与external_admission_unavailable 003；sending/unknown、external_result_unknown 004；external_sent、external_api_accepted 005；代际与external_confirmation_invalid 006；查询控制帧、external_result_unavailable/expired及CLI形状007；旁表与external_result_capacity 008；unsupported transport/回退隔离009；unknown比例与窗口010。所有reason仅固定枚举，不拼异常正文。准入前可证明未接管的仓储失败retryable=true；已有fence或可能提交的所有unknown retryable=false；权限/冲突/静态不支持拒绝retryable=false。caller重试不得换source掩盖原unknown。

不先改C冻结断言，不提前抬版本或真正占迁移号；D-B01～03先由组长核。旧5列表不ALTER；结果旁表兼容回退。SQL仅设计草案，无执行记录。
