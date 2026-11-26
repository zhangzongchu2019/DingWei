## ADDED Requirements

### Requirement: VSL-001 可监听传输心跳
Hub MUST 每30秒发送不含业务id的命名heartbeat并flush，View MUST 原样透传heartbeat及replay_gap，控制帧不参与成本投影，并按SSE最后一个event字段分类，业务帧不得因较早控制名跳过投影。
#### Scenario: 空闲连接
- **WHEN** 连接空闲且授权仍有效
- **THEN** 浏览器能收到heartbeat，业务序号和正文不改变。

### Requirement: VSL-002 半开恢复
renderer MUST 在90秒无任何可监听帧后主动关闭旧连接，以既有退避及after游标补收，保留去重和replay_gap边界。
#### Scenario: 代理丢帧但不断TCP
- **WHEN** 后续业务已到Hub且仍在可补收范围内，但旧流不再转发任何帧
- **THEN** 无需onerror即可建立新流并显示遗漏正文一次，已有正文保留。

#### Scenario: 超出保留范围
- **WHEN** 服务端回报overflow或epoch_changed
- **THEN** 保留既有完整性提示，不宣称ring外历史全部恢复，不重投输入。

### Requirement: VSL-003 触发点与生命周期
renderer MUST 在可见、focus及发送前后复核活性，关闭清理定时器并隔离旧代回调；managed mux不得建立旁路EventSource。
#### Scenario: 背景定时器暂停
- **WHEN** 页面恢复焦点时最后收帧已超时
- **THEN** 立即按现有重连机制恢复，而发送不被自动重发。

### Requirement: VSL-004 传输与业务证据分离
heartbeat MUST 仅刷新传输时间，不得推进游标、清除完整性告警或冒充已应用业务事件。
#### Scenario: 缺史告警期间收心跳
- **WHEN** 页面存在未闭合完整性告警并收到heartbeat
- **THEN** 告警、业务游标与重试计数保持，传输最后收帧时间更新。


### Requirement: HTTP2 前端的静默流恢复证据

浏览器回归 MUST 覆盖 TLS HTTP/2 前端与 HTTP/1.1 View 上游，验证状态请求仍成功而 SSE 停滞时恢复输出，并记录实际协议版本；不得把其他请求正常视作 SSE 存活证明。

#### Scenario: H2 状态轮询持续成功但 SSE 半开

- **GIVEN** 原生浏览器以 HTTP/2 连接回归前端，状态轮询继续200，第一条SSE的下游帧被丢弃但未断连接
- **WHEN** 无可监听帧超过既定活性阈值
- **THEN** 客户端主动恢复SSE且携带after、补出缺口一次，不重投输入；状态请求与SSE可按浏览器连接池策略使用不同H2连接
