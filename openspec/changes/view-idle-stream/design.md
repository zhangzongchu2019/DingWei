## Design

心跳间隔30秒、客户端无帧阈值90秒。保留原注释兼容旧客户端；新增 event: heartbeat 与 data: {}，不设id。View在成本投影之前按SSE最后一个event字段识别heartbeat／replay_gap控制帧，直接透传flush；不能因较早字段写过heartbeat而豁免后续实际message业务帧。renderer记录open和收到的消息/控制帧时刻，单个延时器到期复核剩余寿命，不为每个高频业务事件重建定时器。所有回调受连接generation约束；关闭取消定时器，离页停止，BFCache恢复重建，managed mux不建立旁路流。

超时沿用closeEventStream/scheduleReconnect；状态先显示断线，after沿用最后连续序号，原replay_gap与admitEventId不变。心跳只证明传输活性，不能清业务错误、完整性告警、重试次数或推进游标。旧Hub无命名心跳时健康空闲也可能每90秒刷新一次连接，以游标/旧协议保留原兼容语义，不宣称评论心跳可被JS监听。

visibilitychange、focus与submitInput前后做一次同口径检查；发送不因重连而自动重试、不改变input请求幂等键，不等待流恢复阻塞输入。网络全断时仍按原退避重试，不把POST成功当成SSE健康。


## HTTP2 回归补证边界

2026-11-26：本地TLS H2前端模拟生产nginx H2→H1协议边界，使用实际View转发与原生EventSource。必须记录每请求协议、stream/session与status，不接受H1降级；fetch与EventSource连接池可不同，不以共TCP作为跨浏览器硬约束。静默SSE期间的成功轮询不能刷新流活性；产品逻辑不变。原机Safari与实际nginx仍待独立验证，不能从合成代理反推现场网络根因。
