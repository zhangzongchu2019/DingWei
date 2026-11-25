# S-FEISHU-ADDR-B：设计核对点（待组长核定）

本件只交第一阶段设计，尚未实现 B、没有飞书 API 实发或现网访问。基 r64c 已交件 `5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7`（产品源 `21952da1ea9401c0ff8697dda4a2870953170fe9`），不改 r64c 冻结分支。需求来自方案稿 fd6a09c8 与㊿-补173（精确坐标见 TABLE.md），不是依据提交作者推定。实现分支 `coder56solzzc/feishu-addr-b-20261125` 留到组长核过本件后建立；本检查点用 review 分支。

## 1. 范围与已确认裁定

支持显式飞书外发的持久结果查询：沿用 source_message_id；Hub 先上、旧 helper 共存；三席等正式件稳定后一次升级。API 接受不等于真人已读；API 成功但结果尚未落盘即崩溃时保留 unknown，不自动重发。该类 unknown 上限 1‰，测量定义及不可证明的边界见 SLO-FAULT-PLAN.md。

只扩普通 send，不扩 reply 工具、裸 open_id 补全、账号绑定、未知条目批量重投或 Hub 队列重构。保持原业务 meta（含 ipc_body_amr_v1）、A 的可信地址头与窄 AMR；helper 不新增 fanout。现有显式 ou_/oc_ 两段、三段 send 均保留；oc_ 是既有外发能力，不代表本单新增群聊回复路由。真实飞书实发需另获窗口授权。

## 2. 勘验得出的必改面

证据逐处见 HOOKS.md；不是已经写好的实现。

1. helper 已在 WS 前保存五列 fence、固定 source ID，但 send_external 只等 ws.send，不等 Hub 回执；--status 只读本地。因此仅改 Hub 无法让旧 helper 显示 external_sent。
2. checked_outcome 会把新的成功形状降成 unknown；不能只改 broker。须同步受限白名单、CLI rc 与 MCP/desktop 共用 IPC 的透传测试。
3. Hub 原普通出口 Send 失败调用 FailMessage，最多三次；processing 超时及启动 RecoverProcessing 都会重新排队。必须给 B 物理发送加持久尝试栅栏，否则可能重复外发。
4. FR1 已有 PG prepared→sending→sent/unknown 栅栏。B 是 SQLite 结果域，不得替代其 HMAC、权限、PG fail-closed 或制造第二次 Gateway.Send。PG 不可达暂停出口的既有口径保持。
5. message 主键全局为 env.ID；不同认证 sender 可报同一 source ID。B 应独立生成内部 job_id，不能把三元查询键压回裸 source ID。
6. ProxyGateway 的 RequestID 路返回托管 outbound_id，不能当飞书 msg_id。本阶段只为经核验的原生 Gateway 开 external_send_receipt_v1；代理/FCS 不宣告此能力，保持旧 one-shot unknown。原生 SDK 3.9.7 的内部两轮只处理 dial/token-invalid，不把所有网络错误都当安全拒绝；实现须 fake HTTP 逐项核实际请求次数。

## 3. 协议 v1（FRB-001／002／006／007）

建议Hub配置 `DW_EXTERNAL_SEND_RECEIPT_V1_ENABLED=0|1`，缺省0，非法值启动失败；启用也只向满足下面条件的新客户端宣告，旧客户端路径不变。该配置归FRB-001。协议是可选加性能力，Agent 的 outbound_receipt_v1／outbound_recovery_v1 与 delivery_status_query_v1 原字节语义不变。新能力独立于 durable_agent_queue，不能因 Agent 目录短时不可用误判旧 Hub。

| 帧 | 固定字段与约束 | 处理 |
|---|---|---|
| session_capabilities 请求 | `external_send_receipt_v1:true`、`external_send_cap_nonce`=32位 hex | 仍走现有 session_capabilities；每代 WS 新 nonce |
| outbound_capabilities 响应（加性） | `external_send_receipt_v1:true`、`external_send_cap_nonce` 原值、`external_sender_agent_id` 稳定认证 ID、version=1 | 只在专属凭据已认证、native Gateway 可验证、仓储与权限就绪时宣告；From/To owner、WS、nonce 全核 |
| 普通业务 envelope（仅协商成功） | `id=source_message_id`（32位小写 hex）；原 to/body/业务 meta；加 `external_send_receipt_v1:true`、`external_send_nonce`=32位 hex、`external_request_digest`=本地fence摘要64位hex | source ID 不重建；本地 request_id 不必上网；Hub 在 From 重写与当前凭据核验后分派 |
| `external_send_receipt_v1` 控制响应 | version=1、source_message_id、request_digest、nonce、`state`、`durable`、可选 `external_message_id`、`reason` | 只送原认证连接；无正文、token、完整目标或 owner 字段；不得进入 inbox/模型 |
| `external_send_status_query_v1` | version=1、source_message_id、request_digest、nonce、no_mirror=true、空 Body | 当前重新认证后按自己的稳定 ID/owner 查；不接受客户端 sender、owner 或 job_id 作为授权 |
| `external_send_status_result_v1` | 同查询 nonce/source/request_digest，state、durable、可选 external_message_id/reason | 查询严格无 Enqueue／Route／Gateway 副作用；回旧连接不交给新代 |

durable只表示本次返回对应的Hub journal/结果已提交：queued/sending可为true但不是API成功；external_sent必须durable=true且msg_id非空；unknown缺失/提交不明为false，持久unknown可为true但仍不是确认。rejected也须明确reason与是否已有持久记录。所有caller成功判断必须同时核external_sent、durable、msg_id三项。

请求 source ID 长32，nonce长32 hex；帧字段类型严格（bool 不冒充 int）；未知版本不启用。msg_id UTF-8 ≤256 B、非空且无控制字符；不是 dw-dlv_，不与 Agent delivery_id 混用。capability 缺席才走原有一次性外发；能力已宣告但权限/存储/目录失败不得降级为无栅栏发送。未完成握手不盲发来探测；旧 Hub 超时后按旧语义发一次，fence 仍先提交；仅移除B传输层控制字段，保留原业务meta，不给旧Hub发B查询帧。

客户端每代 pending≤32，每个发送/查询先注册 (WS对象, generation, nonce, source ID, stable sender)，再写 WS。每个B查询/回执均回送request_digest，helper与旧fence摘要常量时间核对，失配拒收；查询不传正文。receipt 等待建议2秒、查询2秒，超时返回 unknown、不重发；结果完成以后台查询恢复，不把轮询变成无限资源。一个 source 同时最多一个查询，单连接≤2 query/s；Hub 超限回可判定控制拒绝，无正文。断线 abort 清理 pending；迟到帧不能写新代，控制帧即使畸形也不进模型。

## 4. 身份、摘要与原子准入（FRB-002／003）

结果主键 K=(认证稳定 sender_agent_id, 认证 owner 域, source_message_id)。owner 来自专属凭据认证，不信任 To 中 owner、enrolled 占位、env.From 或自报 sender。每次查询核同一稳定身份与当前 owner/凭据状态；同名重建 Agent、换 owner、撤权均不得取旧结果。已有本地成功事实可以保留，但当前权限失败不能被解释为新的 Hub 确认。旧 shared-secret 会话无稳定 ID，不开放 B 查询。

摘要分两层，避免跨语言JSON细节损坏旧fence：`request_digest`是helper已有SHA256(JSON([原始目标,原Body,原业务meta]))，沿用其UTF-8/sort_keys/ensure_ascii=false/separators，作为回执关联标签；Hub**不把客户端报的标签当真实语义或授权证据**。Hub另算`semantic_digest`：固定版本1，以原目标、原Body、白名单业务meta的服务端确定编码作长度前缀拼接再SHA256（JSON数字UseNumber不经float64，键排序，固定Go编码规则），并把K、semantic_digest及最终scope/payload纳入HMAC。重复K须同时同标签且同服务端semantic_digest，否则冲突；不能谎报同标签绕过正文绑定。两种摘要作用分开，helper无须重实现Go数值/HTML转义规则；不同JSON数字词法按版本1保守视为不同，不作宽松重写。正式向量覆盖`<>&`、U+2028、emoji、空对象、嵌套meta、负零、指数和>2^53整数，协议层非法值明确拒绝，不能吞掉AMR元数据。nonce/cap/查询与连接字段不入业务摘要；不改正文空白或A地址头。域来源只用既有 `DW_FEISHU_REPLY_CHANNEL_DOMAINS_JSON` 经ParseDomains核验的bot/app/tenant/epoch配置，并核当前bot registry与native ReplyApplication；此解析/校验独立于FR1捕获开关与粘滞开关，不能从客户端meta取tenant或空串默认。目标域缺失/变更时不启用该目标B发送或拒绝已协商请求，不降级；配置只描述可信管理域，不证明真人已读。准入保存当时credential hash/generation；worker再次核当前Agent活跃、owner及当时凭据仍有效。换新凭据仍可经当前认证查询同一稳定Agent的历史结果，但不能给旧代worker续发许可。另保存真正物理 payload（经原有 render/redact）的摘要和绑定 botChannel/app/tenant/recipient/chatType；不允许查询时重解析到另一个 app。HMAC 派生用途 `external-send-result-v1`，仅引用现有密钥管理位置；保存 key_version，不存密钥，常量时间比较。无法核旧 key/version 时停止相关新物理发送，不重新签名后重发旧意图。

新准入先用 SQLite `BEGIN IMMEDIATE` 对 K 建 preparing 行，分配不可由客户端指定的全局唯一 job_id；短事务不跨网络/PG/WS。仅获得首次准入者可调用原 RouteEnvelope 一次，内部 copy.ID=job_id；K/source 不变并通过受信上下文传递，绝不信任 JSON 同名字段。重复 K 同摘要只读旧结果，异摘要 idempotency_conflict，不能重复执行 AMR/镜像等业务路由。不同 actor 相同 source ID 得不同 job_id，不相互覆盖 message 或 FR1 intent。

routeToFeishu 保留全部现有鉴权、目标解析与 FR1 Prepare。Prepare 失败/提交不明不入新队列。完成 Prepare 后，用同一 SQLite 事务把 preparing→queued 与 message(job_id) 真入库；不能靠 AsyncDBQueue 的内存 Enqueue 返回值声称 durable。需新增窄仓储接口，由异步队列外的 B 专用原子提交调用（旧队列不改语义）。PG 与 SQLite 无分布式原子性；先 PG Prepare、后 SQLite 入队，SQLite失败遗留 PG prepared 只能按 FR1 原清理/隔离规则处置，不自动补物理发送。preparing 状态进程崩溃或阶段不明转 unknown，仅查询，不能重跑 Route。

AMR 的其它 Agent 投递仍按现有规则；external_failed 只描述这一次飞书出口，不能宣称同正文中已发生的提及投递全部撤销。该区分要写进提示与测试，不新增正文静态阻断。

## 5. 发送状态机、FR1组合（FRB-003／004／005）

| 持久态 | 进入条件 | 查询/恢复与物理发送 |
|---|---|---|
| preparing | K/摘要/job_id 已提交，尚未确认出站行原子入库 | 活进程只由准入者继续；重启遗留转 unknown；不由 query 补送 |
| queued | B journal 与 message 同事务提交 | 可由 writer 首次尝试；Hub接管不等于external_sent |
| sending | writer CAS queued→sending，attempt token 已持久；现核权限、scope及原FR1门 | 仅成功获得 token 的调用可进入一次 Gateway；CAS提交不明零 Send |
| external_sent | 原生 API 返回非空 msg_id，B 结果已 FULL 同步提交 | 仅查询/发控制回执；Ack/回执失败不重发 |
| rejected | 可证明 API 调用前被拒、无外部提交可能 | 原 source 不自动重发；人工新意图另算 |
| unknown | Gateway可能提交、超时、API响应无msg_id、sending遗留或持久结果无法确认 | 仅查询和隔离，绝不调用Gateway；不伪造失败/确认 |

旧 message 表状态不作为 B 真实性来源。每次 Dequeue 返回 B job 时必须先查 journal；unknown/sending/terminal 均不得因 FailMessage、租约回收、RecoverProcessing 或 Ack 失败再次 Send。新 worker 与退出路径均有持久栅栏；不是依靠内存 map。没有 B journal 的行不能仅靠正文 meta 伪造成 B；标记/关联不一致隔离。

组合顺序：B 的 queued→sending CAS → 现有 FR1.Controller.Send（含 PG Begin/HMAC/domain；未管理才走普通 native Send）→ 唯一 Gateway 回调。回调原生API返回后立即提交 B 的 msg_id/完成时间/attempt，再把 msg_id 交还 FR1 去 Complete；API返回到B commit之间不得做日志、WS或额外PG访问。FR1结果回填失败时不回滚已证实的 API 接受事实，但记录 reply-route settlement pending；其 PG guard 仍不放行第二次 Send，禁止据 B成功宣称 FR1映射已可用。若 B commit 失败，只在同一存活调用里用同一 msg_id 做有界落盘重试（建议≤2秒、10/20/40/80/160ms后至界限），不重调API；用独立短 context，不被原WS断开取消。失败则 unknown并告警（不打印ID/正文），FR1如已持久保存msg_id时只允许按同job/intent/scope验证后补B结果，无API；不能从日志/时间相近猜配。FR1已sent返回缓存msg_id的路径也须把B结果持久后才能给新helper确认。

B为sent后再 Ack，然后发控制回执（Ack失败不撤销事实；后台收敛只做Ack/回执）。Sending未真正到API就崩溃也保守unknown。所有外部错误默认未知；只有证明未到API的本地鉴权/格式/配置拒绝才rejected。不以字符串匹配网络错误判安全重试。

## 6. 本地 fence 迁移与查询（FRB-006／007／008）

不 ALTER 旧五列表；旧 helper `INSERT ... VALUES(?,?,?,?,?)` 回退会坏。建立 companion 结果表，request_id/source_id 对照旧 fence，存稳定 sender/owner、确认态、msg_id、时间、schema版本；不留外发正文/令牌。旧 fence 原地保留、共享容量65536失败关闭规则不放松，不按期限删除未知 fence。迁移是幂等建表＋版本元数据，事务失败停止 B；不能删除DB或重建 fence。

旧 fence 无稳定 sender ID：不按同名查找批量绑定。只有当次身份已核、Hub按K确有旧结果且source匹配时，才建立 companion；旧Hub未持久记录的unknown仍unknown，无补发。旧 helper 返回后继续只见 unknown（现有表原字节），升级回来可再读旁表；新增发送的 fence 对旧 helper 仍能防重。

--status request_id → 读 fence/旁表 → 非终态且当前协商B时仅发查询 → 收有效结果后事务落旁表 → 返回。进程崩溃在回执前可重查；IPC回执丢失仍原request ID。旧nonce/WS/身份的回执不能改表。sent终态不得退成unknown/失败；late非匹配摘要不能覆盖。权限撤销时对外报告当前查询被拒，但不销毁已落事实。

CLI成功拟定 `phase=external_sent,accepted_by=feishu_api,outcome=accepted,reason=external_api_accepted,external_message_id=...,confirmation=api_accepted`，rc0；这是新增白名单形状，既有Agent形状不变。hub_queued/sending在wire表示进度，对caller仍 `unknown/unknown/unknown, retryable=false`，不伪造dw-dlv_。确定未提交为 `rejected/none/definitive_failure` rc1；unknown rc2。send.py、IPC、MCP相同，提示明确“平台API已接受，非真人已读”。无能力旧行为仍external_delivery_unconfirmed；新请求超时提示“已尝试交Hub，结果待查询”，不能断言已经交Hub。

## 7. 保留、容量与回退（FRB-008／009）

初版 SQLite 单 Hub 所有权，不承诺多Hub跨本地库幂等。关闭写入/轮询都不能删除sending/unknown/反重放证据。建议新B硬界全库65536、单sender4096，pending单sender256；满额只拒新K，同K查询/已收结果提交继续可用。msg_id结果建议保留30天；过期压成带K/摘要/终态的tombstone，不删除K再允许同ID入队；查询可报external_result_expired/unknown且never-resend，不能静默把曾经sent变成新的可发意图。tombstone计容量，清理/扩容另获授权；不能牺牲幂等证据换容量。轮询限额在§3；DB错误停止新物理发送，回执存储优先于统计/清理。

升级：先备份同一代应用库/WAL+本地fence，再Hub加性迁移，保持旧helper；验证旧.44/.45不回归；正式件稳定后仅安排获批三席一次升新helper（本单不执行）。.41的Agent-only本地拒绝不可能由Hub补救，须那一次升级。

回退helper到.44/.45：旁表保留，旧表结构不变，仍一次写/unknown。**回退Hub不是直接换旧二进制就完**：旧writer不认识B栅栏，会把残留queued/processing再次发送。必须停出口/排空或隔离所有B job，在原生已审控制器支持的离线副本/维护窗口中把未决B工作项转不可重发隔离态，验证旧RecoverProcessing/Claim不会取到它们；保留新表与快照，禁止DROP迁移。oldhelper仍可走旧出口，但不能复活B job。双库/本地fence回到启用前快照可能丢反重放证据，须先冻结出口、保留各代快照、按source人工对账；不是安全无损自动回滚。迁移回退测试验证的是数据兼容与出口冻结，不执行未经授权的现网回退。

## 8. 兼容矩阵（FRB-001／009）

| Helper | Hub | 发送与查询 |
|---|---|---|
| .41 | 新B Hub | 旧本地Agent-only拒绝外部；不宣称Hub可修 |
| .44/.45 | 新B Hub | 原一次WS/unknown；不改旧帧，不注入模型控制帧；没有新查询消费能力 |
| 新B | r64a/r64b/r64c旧Hub | 无B协商→保留旧一次WS/unknown，原fence防重；查询无结果不重发 |
| 新B | 新B Hub，专属稳定身份native通道 | 持久关联、单次API、持久结果、断线重认证后查询 |
| 新B | 新B Hub，但撤权/DB失败/摘要冲突 | 明确拒绝或保留unknown，不按功能缺席降级 |
| 新B | shared-key/Proxy/FCS | 不协商B；兼容旧一次发送unknown，不把custody outbound_id当msg_id |
| 新B降级旧helper再升级 | 新B Hub | 旁表保留；同request/source无重复WS/API |
| 新B | 回退旧Hub | 先隔离全部B job，保留fence；仅查询不可得，unknown不重发 |

## 9. 待组长核定与估时

D-B01（必须先核）：r64c TestHubOnlyHelperProductBlobsUnchanged 钉434全helper原字节，与本单改helper直接冲突。建议在B产品阶段单独提交，把该**r64c专属冻结审计**转为基于不可变r64c锚的审计，并新增B明确允许路径/lock不变与生命周期保护；不得环境开关跳过或删除全部审计。当前设计不改该测试、不改版本。最终正式helper发行按组长统一占号、恢复Go/root/helper同号，解除C-O1禁止从Hub-only树打helper包；不自行占下一号。

D-B02：上限1‰沿用裁定；建议以“API实际成功但B结果未持久可恢复”的条数/全部API实际成功条数定义该类U/N，另列响应丢失与准入未到API的unknown，采用SLO-FAULT-PLAN的独立故障分母。正常样本与故障样本不混；未达可信样本量或窗口实测前不宣称SLO已达标。

D-B03：30天结果保留/永久防重tombstone、65536/4096容量、原生且稳定凭据才启能力、旁表迁移建议请核。它们是设计建议，不冒称业主已逐项批准。

按现有重试、FR1双库、Hub回退三项新增勘验，B产品/测试预计4～6人日：Hub与FR1组合1.5～2、本地/协议1～1.5、故障/迁移/兼容1～1.5、全部门与证据0.5～1；独立复核返工另1～1.5。不同于先前最小回执2.5～4日估计，本版含持久查询与不重发闭环。实现期限由组长核本件后重估确定，未开始产品码。门与逐条验收见 ACCEPTANCE.md。

## 10. 固定原因与状态接口索引

协议状态仅§5六态；未知或版本不识别一律不确认。固定原因提案：external_api_accepted（FRB-005成功）、external_result_unknown（004结果不明）、external_admission_unavailable（003未接管/仓储不可用）、external_result_unavailable/expired（007缺失/过期）、external_confirmation_invalid（006格式/代际）、external_result_capacity（008容量）、idempotency_conflict/permission_denied（002）、external_transport_unavailable及external_delivery_unconfirmed（保留旧码，001）。拒绝码不含异常消息，reason不授予重发许可；静态/权限/冲突retryable=false，未建fence且明确未接管的暂时失败可true，所有可能提交unknown均false。响应带自身K的source/digest，不能把other actor的记录存在性当错误细节返回。
