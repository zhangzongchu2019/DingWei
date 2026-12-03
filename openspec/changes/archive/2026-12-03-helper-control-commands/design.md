## 设计说明
仅 trim 后恰好等于 /compact、/clear、/usage、/cost 才进入控制路径，其余保持普通正文。来源必须由 Hub 的认证入口判定为目标席位 owner：Console principal 或飞书机器人应用＋open_id 映射到活跃 owner；普通 Agent／外部 MCP 不受理。Hub 在最终路由处删除并重建保留的 helper_control_v1，绑定 key、session、owner、channel；helper 不信 From/source_kind，拒绝缺失或不匹配的证明。非 owner PM 授权不等于控制授权。

控制仍进入 UnifiedCommandQueue，与在途普通 turn 串行；Claude 发送原始 user/text 命令帧，不附指南或消息信封。专用投递不等待 isReplay，最终 result 观察才证明完成；compact_boundary／conversation_reset 辅助说明实际副作用，消息不足不冒充压缩。普通消息 admission 规则不改。每轮 result 的 usage 数字累加为当前 helper 管道驱动实例创建起点的兜底口径，不能充当账户额度；累计费用不逐轮重复相加。

Codex 只允许 compact，调用现有 thread/compact/start，回报“已受理压缩”，不把 RPC 受理冒充已完成；其余明确不支持。OpenCode 本轮不接。结果通过独立出站队列回报：Console session_event 展示，飞书复用 reply_target 原渠道，回信不触发新模型轮次。失败与未知都给原因，不自动重试未知的控制副作用。

原始实测使用真实 Claude 2.1.215、真实 SessionHelper/DriverAdapter，临时 HOME/IPC/数据库和 loopback 合成 provider；不消耗真实账户，统计与 provider 内容仅证明本地协议形状。现网证据缺失时保留 UNKNOWN。

专用凭据连接以认证握手 X-DW-Agent-ID 绑定目标，而不是本地 enrolled 占位 key。helper_control_v1 能力协商缺失时 Hub 明确拒绝，不向旧 helper 发送控制。控制信封使用 helper_control 类型，不复用普通模型 admission ACK；结果独立回报，helper SQLite 意图日志保证进程重启后未知控制不自动重放。

真实压缩暴露原解析器故障：原生 user.message.content 为字符串的压缩摘要触发 AttributeError；现跳过非列表的工具结果扫描，不影响普通帧。compact 的 isReplay 帧是 local-command-stdout Compacted，不是 /compact 输入原文回显，不作为必需 ACK。

控制结果带 UTC 毫秒时间戳，避免落到 Console 时间线起点；原生失败保留 result subtype 作为原因，不伪称未收到帧。能力不足或离线且未执行时释放 Hub 去重占用，协商成功后同一请求可以实际送达，未知已提交控制仍不重放。
