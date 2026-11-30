## 第二段作者验证收尾

固定dcce源采用256条/256KiB/2ms整组（普通Append仍32），8000/s×4096在并发整门期间20/20绿，组长规定的首格口径已落实；其余门/四刀/原失败见phase2报告。重连1000/2000均补完；4000稳定ID模型可形成三次循环，第三段建议只作待核方向：先核真实helper的重放/确认与ID策略，再评估补发限速/抖动退避、稳定ID的幂等持久化/回调，或另设计Hub按lane背压。不实现背压/丢弃/扩2048，不改helper/协议/VERSION，不部署、不自验收。旧段落按其时间标题保留追溯。

## 2026-11-28T07:19:24Z 组长补充口径（当前覆盖）

经DingWei原信dw-dlv_2417cebaa1750ba03fb372fd5cf7dac3核实：8000事件/秒×4096，夹业务和至少一个真实ACK，在并发整门负载下20/20全绿，同档3ee基线须红，逐轮落文件；无节流5轮只测量，不要求绿；新增重连离线积压N=1000/2000/4000全速补发夹业务，记录是否反复溢出断线。模拟选择同稳定事件ID、断线未确认则重放整个离线积压，最多3次；这是假helper测试模型，不宣称现网helper确如此实现。若出现循环，只提第三段方向供组长核定。本段仍不做Reader背压、不丢canonical、不调2048、不改helper/协议/VERSION，不部署。下方待确认速率文字为更早历史，已由本条解决。

## 2026-11-28T07:22Z 进行中读数与边界

4096夹3业务/ACK的无节流回归已有绿轮，但重复轮和整包整跑仍出现2048项过载断线，不能判定T-07完成；此前“有效组”仅指当时单轮读数。保留不节流用例原样，不以改小突发或抬高2048掩盖。已向组长询问是否需要固定突发速率，未获答复前不更改验收口径。

完成前缀通知使用关闭channel广播，保证业务ACK与事件回退两个等待者均被唤醒；不以单个令牌代替广播。控制帧需要的最后不足整组前缀提前flush，不等待依赖该控制帧的未来事件凑满批次。Reader每32帧让出一次CPU，仅给其它可运行worker调度机会，不等待DB/业务、不sleep，不扩大预算。批量SQLite INSERT按16行分块但同属一个事务，避免已锁定modernc驱动对大参数表逐参数反复扫描；JSON/JSONB单参数实验未解决突发且增加字节语义风险，放弃，日志保留。普通Append原32窗口不改；事件整组上限目前256条/256KiB/2ms，最终须按真实读数冻结。

# 第二段已定实现（覆盖下方候选值）

组长已核eeaffb41并定A＋诊断。实际拓扑、256条/256KiB/2ms整组界与双向前缀屏障见context。store.AppendBatch、SessionHistoryAppend/Result对应HIO-003/007；不增加对外协议。大行/子scope回退原路径；不做B合并或丢最旧。

第一段A候选32条经过实测仍会在夹ACK突发中断线；当前实验组256条（尚未最终验收），存储queue原32槽及入站2048不变。存储writer原普通Append批仍32条；显式组一次入队，不等待逐行进队凑批。事务内按16行多VALUES参数化INSERT分块，减少驱动大参数表的二次扫描，同key待闭合gap只在该批首个新序号闭合，尾部配额/retained accounting与provenance仍在同事务。坏组沿原逐条隔离且尊重总取消预算。

事件鉴权dispatcher独立于业务handler，保留From改写/子scope/握手及reserved元数据界。未知元数据保守原业务屏障；普通纯业务允许越过不依赖的显示等待。ACK等所有前置事件提交和回调，未来事件等该控制业务完成，防止前后穿透。回调次序仍publish→unknown→AMR→mention，共享解析对象仅只读传入；不改路由/去重语义。

撤权/换代取消事件子ctx，保留原WS关闭流程；事务附加参与者取消，回调前查原连接，旧owner/agent/credential不从同名新席重查。队列责任到回调结束才归还，join等待Reader/dispatcher/存储/回调并归还全部预算。

诊断不存payload/From/ID，snapshot在固定枚举桶上计算；首次overflow快照不可变，session_end另取结束时刻快照，cleanup归零不回写旧快照。字段极端饱和时逐级舍细项并明确标记，保留总数/原日志字段，非阻塞/限速沿原实现。来源单连接top1已覆盖真实入站，出站源Hub单列。

# 第一段设计与定位

## 问题边界

协议 Ping/Pong 已与 worker 解耦，问题转为同一应用 FIFO 的头阻塞。Reader 不能等 DB，但事件消费速度低于入站速度时仍会触发2048项硬界；扩大界只增加可承受突发时长和内存，不能提高稳态吞吐。queue_items=2047 并不等于上限2047：reserve 达2048后可能有并发 release；overflow/session_end 是不同时刻的快照，高水位和阈值更适合定位。

定位方法和原读数在 `docs/reviews/hub-ingress-overflow-20261128/REPORT.md`。正常历史开/关和独立 Append/发布各测256次；禁止把分阶段独立采样当同一请求的精确百分比分解。SQLite外部写锁与 Hub.mu 是受控注入，证明相应阻塞/失败面，不声称生产锁持有者已确定。

## A：无损分 lane 与有界组提交（推荐先做）

对应 HIO-002/003/005。保留唯一 WS Reader，在解码验证后按闭集类型将应用帧分为业务 lane 与 canonical-event lane；ACK、发送/查询/能力/心跳/未知类型默认可靠 lane，未知事件保守归可靠。按可信连接冻结 owner/agent/generation，不能信任 envelope.From 决定来源或权限。每个 lane FIFO，固定数量的连接级 worker；禁止每帧起 goroutine。Reader 不做 SQL/发布/AMR，不等待满 lane。新 lane 仍共享现行项/字节总界与全局界，不把两份2048相加偷偷翻倍。

历史 worker 从已收事件取最多32条/256KiB/2ms一批，经有界批提交拿到全部稳定 cursor 后，按原事件顺序完成发布与 AMR/unknown/mention。不能仅异步调用现行 handleSessionEventEnvelopeContext：其“一条提交后等待”的调用方式仍会把2ms窗口付在每条上；需要真正受限的异步收集/批量 API、失败逐条 gap、取消/代际屏障与 join。本段不实现该 API。

业务 lane 有优先处理机会，但不能让 ACK 越过自己依赖的提交点或交叉帧因果屏障。第二段须用真实 ledger 验证 ACK 代际/提交后确认、发信去重以及依赖事件的收口时序；无法证明可重排的控制帧留在原顺序屏障。公平调度候选为业务最多8条后检查事件就绪；耗时 handler 不在调度锁内等待，现有写锁/生命周期界保留。

View 影响：容量内事件不丢，历史按原ID/cursor回放；实时可延迟一个批窗口。DB失败仍显示既有 history gap，不伪造完整历史。如果 canonical lane 长期超过受理能力，不能静默丢：应明确 event-lane overload/待恢复，只有“明确证明可回放/已持久”的显示通知可合并；既有无法接管的可靠责任仍可能按明确过载关闭。这是 A 的有限保证，不能承诺“只有业务积压才断线”。不能通过先给内存接收发 durable ACK 隐藏问题。

优点：维持 canonical 语义、直接消除已测单 worker 无法凑批的吞吐损耗，测试边界小于 B。代价：批量错误和跨 lane 因果证明复杂；长期磁盘停摆时仍可能断连，不能解决任意事件洪泛。若组长要求事件过载永不断业务连接，则须选 B 或可靠的独立事件通道/持久 spool，并明确它们自己的硬界与恢复协议。

## B：关键语义先保全，显示分支有界降采样

对应 HIO-002/004/005。将同一 session_event 的业务消费与显示副本分离：先按认证代际保全 AMR 文本/终态、mention 回复与 admission_unknown 必需事件，进入受限可靠 lane；显示副本才进入独立有界 View lane。关键语义消费者幂等、顺序和恢复须完整测试，不能先丢 assistant_text 后指望 turn_end 复原发信内容。仅证明是可替代 snapshot 的显示副本可 last-value 合并；普通增量不具备快照语义，满时丢最旧必须累计显式缺口。未知 schema/大字段/伪造来源保守可靠或明确拒绝，不把客户端 type 声明当安全白名单。

显示 lane 满不关闭整条 helper WS；受限业务 lane 或无法保全的关键事件责任过载才触发可靠过载结束。显示预算必须与业务保留预算隔离，同时仍受现行全局硬界。还需处理读入单帧未分类期间的资源保留，不能先 reserve 满2048再决定丢显示，否则仍在分类前断线。对大消息仍保留 websocket 控制帧服务机会，不以第二Reader解决。

View 影响：有持久 cursor 的显示通知缺口先按原 cursor 补回；在持久化前丢弃的事件无 seq，必须有独立真实 gap 记录，不能只增加实时 seq 伪装可补回。显示“部分实时记录因过载未保存，回合内容可能不完整（N条）”，N未知明确未知；保留受权范围、接收时间段/代际、计数，不在 gap 中复制正文。落库也失败时 gap 元数据需受限内存/恢复责任，无法持久化不得承诺重启仍可见。旧 View 不认识新 gap 时必须先升级或保持 A，不能无声启用丢弃。

优点：业务连接对纯显示洪泛隔离更强。代价：改动跨 AMR/历史/View，需调整现行“不丢 canonical”契约、验证回合发信无缺失/重复；不是仅改 overflow 的几行代码。第一段推荐 A，保留 B 为明确授权的后续方案。

## 不推荐只把2048调大

只延后断线，历史单事件同步吞吐不变；占更多内存且拖长业务等待，无法满足保护判据，不作为有效独立方案。

## S-HUB-OVERFLOW-DIAG：session_end 诊断设计

对应 HIO-006。固定帧类别：session_event、terminal_output、delivery_ack、delivery_ack_v2、outbound、status_query、session_heartbeat、capabilities、invalid、other；额外记录 wire text/binary/control 口径，协议控制帧不计为应用队列项目。Reader 接收元数据浅解析必须在现有大小界内且有复杂度预算，不读/输出 body 来分类；无法安全分类记 unknown。分类不能拖慢读取；解码尽量复用后续 worker 结果，避免二次遍历完整大正文。

分别计累计 accepted/completed/dropped/rejected、断线快照 queued/active/reading 与对应 bytes；queued不含active，total=queued+active+reading，received-completed-dropped 与未结责任口径逐项校验。首次overflow保存不可变快照，session_end在本连接关闭前附最终快照，不把清理后的0冒充断线瞬间。失败发生在 reserve/读中时记录触发帧分类unknown及未完成读取，绝不编造已接完整业务帧。

来源只用已认证 owner/agent/conn_seq/node_generation，绝不使用 envelope.From。这个入站队列本来就属于单个认证 helper：通常 top 来源只有本席，不能宣称可从该队列数出“谁发信给它”；Hub→helper 出站派单是另一方向。若要辅助追发起席，只能另计服务器路由账本可信来源，另字段明确方向/阶段，不与入站数合并；原始客户端自报 from 不能上榜。sub-agent来源须通过已核树/代际绑定，否则unknown。

类型桶固定，来源最多top4＋other，连接级先聚合；全Hub最多64个来源槽（超限other），不可建立任意长名字/消息ID维度。建议精确受限槽计数：只在已注册可信主体槽上计，余者other；只称“已跟踪来源top”，不冒充任意多主体的精确全量top。计数饱和uint64并置saturated，不溢出；固定桶、短临界区，不碰DB、不扫描队列、不排body。disconnect只拷贝聚合值，JSON在既有异步journal责任中编码；4096字节预算优先保留原字段和总数，细项截断设detail_truncated及other，不能截断JSON。

沿用每连接一次session_end、overflow一次、全Hub200条/秒、非阻塞sink与diagnostic_drop。字段不含正文、headers、URL、凭据、原始error、message/delivery/turn ID。origin身份只用受限已认证标识（必要时固定摘要），隐私红线与现行journal一致。阶段计时建议固定桶计数/总耗时/最大值，存储/发布锁等待/发布执行/AMR各有限枚举；不逐事件写日志、不记正文，无法观测处写unknown。

## 第二段验证与发布边界

HIO-S001现状红必须真绿，4096突发夹带业务及ACK；按规定负载与持续过载两档验证，不承诺无限吞吐。HIO-003验证每 lane FIFO、跨 lane 屏障/取消/预算归还、批次失败逐条gap、断线重连/代际切换、ACK提交保护与AMR完整性；分别撤调度隔离、批提交、gap/诊断保护在业务断言红。慢DB/Hub.mu/慢View/全局预算压力分别对照。任何变更不禁Ping、不伪造Pong/ACK、不重放已入场模型请求；普通uid、隔离env、完整canonical、strict、focused race与独立复核后再申请部署。
