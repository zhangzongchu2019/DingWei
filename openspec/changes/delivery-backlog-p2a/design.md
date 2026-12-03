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

hub_queued 从现有 session_delivery 按 key/session/不可变 target_agent_id 读 queued/leased/sent 且未 delivered/injected/processed/archived 的条数。只读50ms预算；历史无 target ID 或子会话路由不能映射到根 helper 的本地状态，保守未知。旧目标身份的行不冒充当前 Agent。时间串归一为9位小数后求 MIN，避免整秒/纳秒字典序倒置。不施加 SQL 迁移。

快照绑定当前认证连接及 active Agent/owner，不信 From；100ms观测限速、拒绝同连接实例变化和非递增序号，写缓存前再核连接。有效期15秒（5秒×3），基准为 Hub Reader 收帧时间减 helper 单调时钟 age_ms；不得用处理完成时间、客户端墙钟或重复ACK续鲜。读取时过期则本地、忙态、长回合为空。最老已知龄取两侧最大值，本地未知时仅为下界；全部已知为空才为0。

逐件查询复用 delivery_status_query_v1 的原发送方/当前编组权限校验，并额外要求入队时不可变 source/target Agent ID 匹配、根会话路由。撤权后重新查询拒绝。旧查询未带 receiver_backlog_v1 时返回原形状。新 Console GET /api/console/agents/{sessionName}/delivery-backlog 复用原 Console 认证，且 handler 自行核只能读本人 Agent；no-store、只读GET。无正文/投递ID/私有代际输出。

## DBL-003 发送与显示

新 helper 用现有 nonce/current-WS 的 outbound_capabilities 协商 receiver_backlog_v1。Hub 受理回执只向主动协商者附同一合并对象；旧发送方不新增查询成本。持久本地 outbox 立即受理时只能返回未知快照，绝不为等远端而阻塞本地受理。附加查询的等待硬限50ms，旧限速静默丢查询时也不拖慢查单或触发租约重投；实际 Hub 回执/原有 --status 只读查询可取当前对象；仅对 dw-dlv_ 的 session_delivery 附加读取，dw-ext_ 的外部MCP队列保留原路径（P2f另单），不新增远端查询或状态提示；失去权限或连接时保留原业务 outcome，观测回到未知，不重发正文。

send.py 保持 stdout JSON 与 outcome→rc（accepted=0、unknown=2、definitive_failure=1），stderr 追加可读说明。Console 在当前会话页签上方显示同一七字段对象；subject/请求序号/当前页签同时校验。服务器另给剩余有效毫秒数，浏览器从请求发起的 performance.now 起保守计时，15秒上界；不靠浏览器墙钟，不缓存到 local/sessionStorage，不重建 iframe 或动草稿，不发业务POST。

DW_DELIVERY_BACKLOG_NOTICE_SECONDS 默认1800，DW_DELIVERY_BACKLOG_ALERT_SECONDS 默认14400，正整数且 alert>notice；坏配置恢复两个默认值。严格超过阈值才升级。环境变量在读视图时读取；P2a 不触发终止/撤回/重发。未知或过期时文案明确说明接收方状态未知。

## 验证与后续

覆盖真实持久行、两席身份隔离、撤权、旧/新连接、读库失败、缓存ACK延迟和入站排队延迟；真实认证WS贯通cap/受理/ACK/查询；真实独立 send.py 子进程+隔离UNIX IPC跑旧基线与候选24格退出码矩阵。两引擎使用实际Console模板与六页签，另对真实基线及撤修给出业务断言红。整门与原始日志以冻结SOURCE为准，开发态门单列，独立复核由组长另派。
