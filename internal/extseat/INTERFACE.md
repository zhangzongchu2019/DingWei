# A 路初始消费者接口

基线262f4747；PG0105由A编写，D仅0106。本件为接口中间件，未经最终门，不作交件验收。

- D消费者见types.go的Groups。CreateTempGroup持有A传入repo.Tx，分配AG后调用CreateExternal回调一次，再写双成员。这样AG名称决定external名称，且np_group_member外键成立；失败由A事务整体回滚。D不调用Service、不另开事务。
- RecheckGroup必须锁组、核席位是本组成员、generation、到期/解散；返回指定Target（与external恰好双成员）。TouchGroup持久事件键去重，kind只用extshared两种值。
- C调用IssueToken(ctx,extshared.Principal,short,targetFullName)，仅限完成飞书服务端验证的内部路径；A再核tenant/主体字段与目标活跃，不暴露自行签发端点。
- B调用Authenticate(ctx,bearer) (Seat,error)、Recheck(ctx,Seat) error、ListOnline(ctx,Seat)、Send(ctx,Seat,to,body,clientMessageID,expectReply可选)、Wait(ctx,Seat,max)、Ack(ctx,Seat,deliveryID,gen)。业务入口再次现核快照，不接受JSON Seat作为凭据。
- token首次返回raw，Seat带TokenID；后续raw认证计算哈希、恒时比较。Recheck不续token；成功ListOnline/Wait/Send/Ack才触达presence。AG仅发送首次受理与received首次成功确认触达。
- 收件权威PG，lease到期原delivery重取，ACK只有received；外部→helper用Projector消费outbox，入SQLite后只改投影状态，不充received。
- 共享包当前未定义target/receipt结构；本包DTO是消费者结果和接口容器，内部固定字段引用extshared.Principal/AGCode/phase/stage/kind/errors，不另定义这些枚举。集成若补共享DTO可平移，不改语义。

## 授权资源与固定 scope（组长合同第6节）

依据工蜂 opus50tc2k/r53-integration，593ed5efdaa51bf671cc41fa5d8dc0b7c20ed78e 的 docs/design/R53-MVP-CONTRACT.md 第6节。

- main 由组长统一装配 Service.TenantKey（DW_FEISHU_TEAM_TENANT_KEY）与 Service.Resource（暂定 https://dw123.cmjrt.com/mcp），A/B/C 使用同一配置；A不读独立环境项，也不内置资源默认值。缺资源时签发与鉴权拒绝。
- 0105 令牌行持久 audience 与固定 scope 文本 `list_online send_message wait_for_messages ack`，四项全授予，不支持子集；Authenticate/Recheck及业务入口均从DB核资源与完整scope，失败不续期。B的metadata与权限面须同此合同。
- IssueToken 签名保持不变。C只交已验证的Principal，不交飞书 access_token/refresh_token；飞书凭据只在C回调内使用、用完即弃，不由A保存。

## C路消费者适配说明

C路k31t2075报告已独立fetch并核验A中间锚2e5e0b02b5d77db0428c5d357152ce7e418f54bf（tree 2b099a6150b6db951453a7c033c019025c77177d）及Groups与e261aaa5无差异。C使用IssueRequest／IssuedToken容器的消费者接口，目前仅假实现测试；与A公开签名语义一致但Go类型不直接满足。拟由组长集成层薄适配器调用A并映射Seat.ID、group和token／错误，A与C均不为此改包。本条为对接报告及集成待验证项，不是已完成真实装配、A路独立验收或阻塞结论。

## 投影锁与时钟重核

ProjectOne在同一PG事务中锁住outbox、外部席位/Agent/属主、AG及helper目标Agent/属主，并把锁内读取的Delivery.SourceAgent和目标快照交给Projector。SourceAgent不序列化到通讯响应；HubExtseatProjector不再通过Identity另取PG连接查询双方身份，只使用上述内部快照写稳定ID的SQLite队列。消费者不得把该内部Projector当公开HTTP输入面。

Authenticate取得令牌行锁后重新采样时钟，在Group消费者返回后再次核token/AG整点失效与回拨。业务入口复用同一检查；发送、收件领取与received确认在后续身份/消息锁返回后再核，拒绝排队期间已经过期的授权或消息。后台Run遇瞬态投影失败保留PG行并下一轮按原ID重试，错误回调不得记录Bearer或正文。

## 集成补充（组长，rulings ㊹-补12 ②④）
- RecheckGroup 的实现必须由 agent_id 反查权威 AG；入参 Seat 的 Group／Generation 只作断言，不作为查找依据（outbox 传入的 Seat 只有 ID／AgentID）。
- TouchGroup 事件键：由调用方给并带方向前缀；去重由 D 路保证；同键重放为 no-op、不报错；同键异 kind 报 extshared.ErrIdempotencyKey。

## S-MCP-AUTH-DIAG（2026-11-09）

`IssueToken` 对全名解析不到的目标仍返回 `ErrTargetNotInAG`，并额外携带仅供内部安全诊断使用的 `extshared.ErrTargetMissing`。协议响应继续隐藏目标是否存在；C/B 只把它转换为页面原因说明和 `missing` 类别，不记录目标全名。

## S-EXTSEAT-SENDER（2026-11-09）

`Send` 可选 `expectReply` 默认 false。该值与请求正文、目标共同参与 `clientMessageID` 幂等哈希，并持久化在 PG outbox；投影到 helper 的信封仅在 true 时设置 `meta.reply_policy=expect_reply`，从而让生产 reply-origin 将回合输出投回外部席位。false 不请求自动回程。

## lite L03 外部Console与辅助能力边界（2026-12-04实施追加）

依据冻结设计33775b52§10.1/10.4及组长L03派单；迁移0126已由组长确认，下一号0127。本附录不改前文固定四scope：`list_online send_message wait_for_messages ack`，不新增席位令牌或audience，不把MCP bearer交给浏览器。

- 外部浏览器会话独立表`np_extconsole_session`与`dw_extconsole` cookie；只保存session_hash、principal/seat、auth_generation/ag_generation、created/expires/revoked。绝对TTL≤12h，DB约束，不滑动续会话；revoked_at非空即拒绝，过期/撤销行保留，不依赖扫描器。新增DDL仅CREATE一表与其索引，旧表/旧迁移digest不改，无DROP/down migration。
- 飞书服务端同租户证明只查已有外部主体与本人席位，不自动创建/投影np_user或np_agent。旧与N3页面均有独立外部OAuth入口；旧#console内部principal未命中时，仅可信SDK/webhook租户/AppID证明＋原浏览器nonce可落外部会话，多席位请用独立选择入口。缺租户证明拒绝，不从频道或页面猜身份。内部登录成功路径与默认页面HTML字面量保持。
- 外部守卫只用于`/console/ext/*`与`/api/console/ext/*`；每请求核本人seat、当前主体/租户、Agent与属主、有效token、双世代、撤销/到期和可选AG。无AG显式0快照；有AG须核当前AG及目标，锁等待后再采样。只读Console不续token/AG，不改变R53十五天活跃租约模型；旧AG已失效时Console按冻结10.1拒绝，不扩大普通通讯权限。
- `terminal_view`是独立、限本人的画面能力，不能借其读他席或内部升级/管理面；本片只有授权与安全本人状态页，帧/输入由L05装配。规则是只读辅助资源，计划`GET /api/external/rules`沿同席鉴权、复用同一Resolver/offer与发布源，四scope文本不变；实际REST接线和启动规则屏障留L04，不从本片合同增补推断已可用。
- 内部Console升级目录/WS offer继续拒外部cookie。匿名只读签名公共目录是独立分发面，由L07收口，不借该目录取得内部授权；TOFU与固定根按已定稿设计。

真实飞书与生产新回调资源本片不执行，仅本地假OAuth/隔离PG验证；真实资源、系统包、新凭据均按资源门另报。回滚旧二进制保留新增表/会话行，不作破坏性迁移。
