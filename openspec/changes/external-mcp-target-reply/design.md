# 最小修复

目录仅删掉external的二次过滤，授权仍唯一取MentionCandidates→AgentsCanCommunicate→ExternalAgentsCanCommunicate。源external不能取内部helper恢复目录的保护不动，目标/owner active、稳定ID/全名匹配、当前consent、AMR限制、source认证都保留。

恢复入口允许external但不再让已认证稳定target退回name解析。routeExternalSeat抽出共享target入口，调用EnqueueFromHelper(source.ID,target.ID)并复用原PG事务内身份、租户、AG/普通组及consent检查；由原np_extseat_inbox摘要键作幂等与正文冲突拒绝。零迁移，原内部CommitOutboundIntent路径不变。

helper receive/query_status及共享CLI/MCP checked_outcome三个正则同时接受dw-dlv_32位和dw-ext_64位小写hex；不接受任意前缀、短串/大写/尾随字符。连接、nonce、来源、durable及取消清理不变。新的确认仍仅Hub持久接管，不是Agent已读/执行完成。

## 查询边界

本单只放行helper查询ID格式。现行Hub的delivery_status_query_v1仅查询内部session_delivery，不能声称提供外部MCP阅读/模型状态；对dw-ext_可能超时unknown。既有queued收据与本地持久status可干净终结恢复，不因查询未知重新发送。扩展外部状态查询需另立单，不猜测结果。

## 兼容与回退

旧.41/.44/.45可从新Hub取得外部候选并投达；它们不认dw-ext_，仍unknown且按原有界策略同source恢复，PG幂等不产生重复。新helper得hub_durable_queued。Hub先上、helper随B一次升级。回退旧Hub时新helper仍受旧目录/恢复门，外部目标失败关闭，不改旧未知项。B分支冻结不改，本件只在其交件上新提交，不抬版本、不打helper包。

## 非目标

飞书B结果协议、自动回程禁用名单、replyToOrigin出口门、helper队列生命周期/lock/版本与真实现场升级均不改。静默提示另登记，避免本单新增重复提示流量。

## 已批准的名称域补修

external_send.go在旧回退守卫内，只对没有B字段而明确带Agent恢复协议key的帧返回false，交给紧随其后的handleRecoverableOutbound（hub.go 1519/1522）；即使key值为false/畸形也由恢复入口拒绝，不会落legacy Feishu。显式B帧、false fallback标记、普通飞书三段仍保留B原降级保护。

outbound_queue.external_target先按合法两段点分Agent全名识别，合法全名不因ou_/oc_前缀改走飞书；仍只按已授权目录绑定稳定ID。飞书只允许两个半角井号且三段均合法；畸形三段不尝试Agent回落。旧两段Feishu新提交静态拒绝，原两段未知fence不删除，--status仍可查询原unknown；重提同目标不出新帧、不改变旧source。未升级.41/.44/.45二进制不改，其既有行为保留。

正式PG/WS用例改为真实IssueToken生成的ou_AG形式跨owner目标；同WS开启真实B能力协商，普通工具元数据含ipc_body_amr_v1，防止用缺标记fixture绕过冲突。增加未授权前缀目标、三段正向/畸形拒绝、旧两段静态拒绝与旧fence查询；原两段正向覆盖按最新裁定移为明确负测，不删覆盖。
