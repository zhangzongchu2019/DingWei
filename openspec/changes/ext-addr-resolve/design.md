# Design

## Authority and matching（SAR-001/002）

复用identity权威组并集及当前通信检查，先圈候选再按别名匹配。精确full只点查并现核该身份，不在未授权全库模糊匹配；不合法full不回落。候选包含full/name、真实有效AG关联、已存可信显示名，按稳定ID合并，0/1/N返回不可达/唯一/歧义。外部不增加前缀；原内部前缀只在精确0时保留同owner在线唯一兜底。

## Negotiation（SAR-003/006/007）

新helper按席位开关缺省关，协商只读目标解析能力后才发控制请求。请求/结果绑定认证source、当前连接、cap nonce与请求nonce；正文为空，限体积/频率/候选数，未知控制类型不落业务。旧Hub/旧helper精确full路径不变，未协商不发新帧。错误给固定reason和有权full候选，不含正文/凭据。

## Stable binding（SAR-004/005）

新请求先解析，helper持久接管时绑定stable ID和canonical full，同时原输入进入幂等digest。已接管/unknown同ID只查原记录，不重新解歧；改名、退组或重连不替换目标。别名索引采用多候选，旧表只保留唯一项，业务outbox/fence不清空。提交PG时仍走既有事务授权、路由代际和幂等；不伪造OAuth Binding或放宽LIVE-TARGETS。

## Rollout and evidence（SAR-006/008）

Hub先行，helper协商后按席位启用；完整full兼容旧.47。EXT-OUT-1按补223收口为地址缺失并入本单，不新做Hub缓存。矩阵/撤修/完整门读数在报告列实际SOURCE，独立复核后另定上线。

## 实现补充（2026-11-30）

共享服务在 identity/send_target.go，Hub selector、普通路由和协商 RPC 共用；helper IPC 通过同一 RPC。MCP 外部席发信原有精确全名 API不扩大输入范围，本单修复内部席→内/外目标。实际 AG 编号取真实有效配对的外部成员；内部 Agent 本身若名为 AG13，与 AG 别名一起按 ID 判唯一。内部没有人为新增“任意编组号＝某个人”的规则。

能力 target_resolve_v1 缺省不启用；helper 仅 SH_TARGET_RESOLVE_V1=1 时请求。控制帧 target_resolve_request_v1/result_v1，当前 WS、cap nonce、请求 nonce、认证 sender ID 四重绑定，512 UTF-8 字节输入、每连接每秒16次、单次查询2秒超时、32个在途/歧义候选、权限候选4096上限。超过候选总量返回明确失败，精确全名仍可点查。所有 target_resolve_ 控制类型均不进入正文历史。

已有 outbox 以请求摘要优先重放；新 composite 候选表迁移旧唯一行，原表仅写唯一项供旧读取兼容，不删除业务件/unknown围栏。解析失败不回退旧别名。离线只能使用已有可信绑定。内部已绑定跨属主发送保留 canonical full 再路由，避免缩短地址丢失属主。

真实 helper 联跑另钉住：Agent解析协商不被另一份飞书能力回包撤销；已协商的无#输入只走Agent解析，ou_/oc_前缀不回退飞书API；已接管件重放优先查原记录，断线后同样不重新分类换目标。

## 2026-11-30 普通路由协商阻断返工（SAR-003）
resolveAgentAlias只从请求上下文的subAgentClientKey取得认证sessionClient，核from与连接key/session一致、该对象仍是当前已发布连接，并在stateMu下读取非空targetResolveNonce。任一不满足即返回空canonical/no-error，让调用处逐字继续旧路由，不查新目录、不从env.From反查并借用另一连接capability。该入口同时覆盖普通addressSession与selector。恢复请求已固定stableID时仍走原接管保护；完整名旧路径不变。

同一独立测试文件在edb83a83与候选执行15格：默认关/旧.47/显式false/撤回/重连旧.47×外部裸短名/AG/显示名。真实WS能力协商、RouteEnvelope连接上下文、真实WS失败回包、PG外部队列均核；错误/失败body/队列数逐行比较。各模式精确full旧路径仍入队；候选另验协商后普通四形态及WS真入队，并拒无上下文借cap。基线不具新capability，候选启用正例单列，不能冒称它们在旧版也支持。

收到本令时18:58:29，已推的版本位5449和报告3d不改写。本修复追加其后，保留0.2.3.51，修复提交作为新SOURCE完整重跑三门；旧SOURCE绿单不代表本阻断已解决。

首轮b086整包两条旧测试失败，原因已由edb差异核实：原候选将未协商的跨属主短名改期望成功，并把禁用属主的旧失败文案改成新错误码。恢复agent_from_rewrite_test.go为edb83a83原始字节，不删旧断言；另加target_optin_enabled_test.go真实WS协商后内部cross-owner selector/普通短名成功，以及退组后的拒绝/不泄漏。产品guard与b086一致，修正测试后提交新SOURCE，三门重新整跑；首轮失败与各门真实SOURCE保留，不当通过。
