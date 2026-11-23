# FR1 私聊回复路由 A：启用、故障与降级

范围仅 Phase 1 A／M0。B 账号采集、提醒、解绑、群聊、helper reply 不在本单。默认 DW_FEISHU_REPLY_ROUTE_ENABLED=0。真实飞书 hit／miss／显式选择符三格必须由组长另批窗口；本单不做现网调用。

## 启用前

普通发布流程先备份身份 PG 与 SQLite（含 WAL 一致性）、核 PG0118 与 SQLite0083 已施加。配置必须使用原生在进程网关，NEWPLAT 生效、FCS_RPC_URL 为空，渠道 active 且收发均开启，原生 ReplyApplication 与渠道 app_id 一致。

DW_FEISHU_REPLY_CHANNEL_DOMAINS_JSON 是渠道 ID 到 app_id／tenant_key／epoch 的 JSON 对象；禁止空值、未知字段和重复键，epoch 由管理员受控管理，禁止回滚到历史值。密钥沿用服务器 WP_SECRET_KEY 派生专用用途键，不记录值；旧键丢失时旧条目失败关闭。M0 配置只接受 reject，不提供隐式 M1。

## 语义与排障

发送须先持久 sending 准入，再至多调用一次 Feishu Send。外发失败、超时、取消或响应丢失都记 unknown，不能用普通失败队列自动重发。成功取得 msgID 后只重试同 attempt 回填；回填原子写映射与 sent，之后才 Ack SQLite。Ack 丢失只重做 Ack。人工发现 prepared 孤儿可保留等待清理，不以新 source ID 强制补发 unknown。

入站按完整渠道域与真实 parent_id 查表，只投给当前仍拥有权限的稳定 Agent ID；命中不刷新粘滞。M0 缺映射只提示并列本人在线候选，不投正文。PG 故障、证明不完整、跨域、撤权不按缺映射回落。PG pending 而 SQLite 明确失败时，重复原入站只恢复原 operation 决定；PG accepted 而 SQLite 记录丢失视为不一致，拒绝自动补投。

原生 SDK 的 oc_ chatID 仅作真实事件证明；个人实体按当前真实 SenderOpenID 规范化为 bot:personal:open_id。standard webhook 使用独立 FR1Verified 证明，不把 PM／澄清的 Authenticated 全局改真。

## PG 不可达时的可用性代价

newplat 下每条飞书出口发送都须先读取 PG 的 ever_enabled／fence 权威状态；PG 不可达即暂停飞书出口，**包括 FR1 未启用、甚至从未启用的普通无 marker 消息**。这是失败关闭的有意取舍：不能因无法确认既有 fence 就绕过守卫发送。默认关闭不等于 PG 故障时仍与旧版保持同等可用性。

worker 记录 `fr1 outbound paused`，暂停期间不调用网关、不把暂停冒称外部已送达；关闭 FR1 开关也不能绕过此门。应先恢复 PG 连通与权威账本，再观察原队列恢复结算；不得通过删 fence／latch 或把旧 unknown 改成普通新消息来恢复吞吐。

## 保留与容量

映射及 sent intent 保留七天，未结算诊断保留一天；入站 operation 至少七天且过期原始事件不能重放。维护独立于开关与粘滞，每分钟最多十批、每批二百，单批上下文二秒。技术 fence 永不自动清理，生产上限一百万；满额失败关闭，禁止为恢复吞吐直接删 fence。明细清理不移除 SQLite guard_required 与 PG ever_enabled。缺权威的旧引用继续拒绝。

## 降级

首选保留支持守卫的新二进制并关闭捕获开关；已有 marker、fence、pending/sending/sent/unknown 仍执行结算与守卫，不能因关闭开关退到普通发送。

旧二进制不识别引用，不能直接滚回。须另获组长授权，冻结新准入、等待有界在途、保留收据；盘点出站与 session_delivery 的 queued/processing、sent 等待 Ack 与所有 FR1 引用，转为旧版不会消费的保留终态，并保持外部写入封锁／守卫代理。队列为零不证明未来旧 source ID 重放安全。

残余风险：PG 与 SQLite 同时回滚到启用前快照，会同时丢失 ever_enabled／guard_required，程序无法区分“从未启用”。任何启用后的双库恢复必须先外部冻结，并恢复 fence 及启用证据；不得把双库同时回滚当作自动安全降级。旧 STOP、收据与审计现场不得自动删改。
