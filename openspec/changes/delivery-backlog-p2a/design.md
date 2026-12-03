# P2a 实施设计

## 范围与来源

落实 6f9ae7dd 的 DESIGN 第8节 P2a，依据 rulings 986fbf9e 的㊿-补248。仅新增积压可见性，不改变 ACK、重试、租约、终止、撤回或飞书外发策略。无迁移、无 VERSION 改动。P2b～P2f 另单；30分钟提示与4小时告警为可配置的显示等级，不是停止投递的期限。

## DBL-001 helper 观测

复用 DeliveryInbox 和 InboxProgress 的既有落账与准入证据。received/processing/admission_unknown 中尚未 model_admitted 的本席行计数；兼容 ACK1 已 processed 但明确仍 adapter_queued/dispatching 或本实例 unknown 的记录。已确认模型准入、终态及其他席位均不计入。查询使用只读 SQLite 连接、50ms busy/VM预算，不持有业务 inbox 锁；库不存在不创建。异常以 unavailable/空值报告，不阻塞 ACK。

driver_adapter 的现有串行命令状态提供忙态；只有同一个已准入回合持续观察到1800秒，才标长回合。重启/换回合重新观察，未知不猜。桌面路径没有真实模型准入边界，显式不可用。

同一认证 WS 经响应头 X-DW-Receiver-Backlog: receiver-backlog/v1 协商后，每5秒发送空正文 receiver_backlog_v1 保留控制心跳，并把同源缓存快照附在现有 delivery_ack.meta.receiver_backlog。未协商旧Hub不发送新控制类型。未改手工 task heartbeat 或资源指标：前者具有人工活跃任务语义，后者限制 selfhost 的 OS 命名空间，均不适合冒充队列心跳。没有新连接或第二份持久日志。

私有快照字段为 schema/instance/seq/available/local_pending/busy/long_turn/oldest_age_seconds/as_of/age_ms，最多10个标量键、2048字节。instance/seq仅作连接内防重，绝不对发送方公开。sample 线程加锁，重连后迟到的旧采样不得覆盖新连接；ACK 仅复制缓存并计算单调时钟 age_ms，不读库、不探测 CLI。

## DBL-002 Hub 合并与权限

固定公开对象仅有 hub_queued、receiver_local_pending、receiver_busy、receiver_long_turn、oldest_pending_age_seconds、as_of、stale 七字段。未知为 null/stale，不伪造0；Hub 与本地数分别显示，禁止相加冒充去重后的总量。

hub_queued 从现有 session_delivery 按 key/session/不可变 target_agent_id 读 queued/leased/sent 且未 delivered/injected/processed/archived 的条数。只读50ms预算，复用repo.OpenSQLite的独立mode=ro/query_only连接池（NewAccessCtx以接收方keyID/AgentID绑定双轴；实际隔离仍由显式SQL过滤保证，不宣称repo自动RLS），不占用单条业务SQLite连接；连接器由启动时SQLite实际规范路径生成，继承zero-write调用者的readonly_shm边界，内存/不可用文件库取不到则未知，不新建；历史无 target ID 或子会话路由不能映射到根 helper 的本地状态，保守未知。旧目标身份的行不冒充当前 Agent。时间串归一为9位小数后求 MIN，避免整秒/纳秒字典序倒置。不施加 SQL 迁移。

快照绑定当前认证连接及 active Agent/owner，不信 From；100ms观测限速、拒绝同连接实例变化和非递增序号，写缓存前再核连接。真实连接的Agent ID/key/session已在凭据准入时固定，ACK观测不再查身份库；独立聚合读取与原查单鉴权继续核active身份。有效期15秒（5秒×3），基准为 Hub Reader 收帧时间减 helper 单调时钟 age_ms；不得用处理完成时间、客户端墙钟或重复ACK续鲜。读取时过期则本地、忙态、长回合为空。最老已知龄取两侧最大值，本地未知时仅为下界；全部已知为空才为0。

逐件查询复用 delivery_status_query_v1 的原发送方/当前编组权限校验，并要求入队时不可变 source/target Agent ID 匹配；持久source_type中的/subagent/标记保守排除，不为积压再查子路由表。撤权后重新查询拒绝。旧查询未带 receiver_backlog_v1 时返回原形状。新 Console GET /api/console/agents/{sessionName}/delivery-backlog 复用原 Console 认证，handler自行核只能读本人Agent；no-store、只读GET。无正文/投递ID/私有代际输出。

**组长07:54Z补充的零等待要求优先于早期50ms同步方案。** 既有受理、查单和投递租约关键路径只读取已经就绪的内存快照，缺失/过期直接省略receiver_backlog，不等待、不再查询SQLite或身份库。原查单本身已有的身份、权限和单件状态读取不变。Console独立只读HTTP接口可直接读聚合库，不在投递worker上。

异步聚合由同一Hub生命周期的owned后台任务承接：单Agent最多一项在途，最多8并发，最多4096缓存项；尝试间隔1秒，缓存聚合最大5秒，helper样本仍限15秒且绑定连接。工作用Hub后台context加50ms预算；任务未就绪/失败/饱和只缺少观测字段，不影响业务。Helper心跳和有权查询/受理仅作无等待预取触发。快照本身代表capture时刻，最老龄只对确有待处理的快照随时间增加；local样本过期的原fresh缓存直接失效，不能拿旧本地年龄冒充新数据。连接替换立即使旧cache不可用。缓存不落库/磁盘，不复活投递。

## DBL-003 发送与显示

新helper用现有nonce/current-WS的outbound_capabilities协商receiver_backlog_v1。Hub受理回执只向主动协商者附就绪合并对象，且仅用已通过原路由授权的精确目标ID，不新增I/O；冷缓存省略。旧发送方既不附字段也不触发额外预取。dw-ext_外部MCP队列保持原路径（P2f另单）。

**持久本地outbox的普通submit与--status恢复原逻辑，零额外查询、零等待；未就绪观测不构造假的空对象。** send.py保持普通stdout业务JSON和outcome→rc（accepted=0、unknown=2、definitive_failure=1），仅当已有回执带receiver_backlog时呈现stderr说明。新增显式`send.py --backlog DELIVERY_ID`只读入口，复用已有delivery_status_v1 IPC→delivery_status_query_v1 Hub鉴权，绝不发送正文、写caller journal、创建request_id或重投；返回原逐件状态，加就绪快照，冷缓存则说明尚未就绪。该只读查询自己的rc为ok=0、denied/unsupported/invalid=1、unknown=2，不冒称业务受理。原普通查单在观测故障/挂起时仍原样先返回。

Console在当前会话页签上方显示同一七字段对象；subject/请求序号/当前页签同时校验。服务器另给剩余有效毫秒数，浏览器从请求发起的performance.now起保守计时，15秒上界；不靠浏览器墙钟，不缓存到local/sessionStorage，不重建iframe或动草稿，不发业务POST。

DW_DELIVERY_BACKLOG_NOTICE_SECONDS 默认1800，DW_DELIVERY_BACKLOG_ALERT_SECONDS 默认14400，正整数且 alert>notice；坏配置恢复两个默认值。严格超过阈值才升级。环境变量在读视图时读取；P2a 不触发终止/撤回/重发。未知或过期时文案明确说明接收方状态未知。

## 验证与后续

覆盖真实持久行、两席身份隔离、撤权、旧/新连接、读库失败、缓存ACK延迟和入站排队延迟；真实认证WS贯通cap/受理/ACK/查询；真实独立 send.py 子进程+隔离UNIX IPC跑旧基线与候选24格退出码矩阵。两引擎使用实际Console模板与六页签，另对真实基线及撤修给出业务断言红。整门与原始日志以冻结SOURCE为准，开发态门单列，独立复核由组长另派。
