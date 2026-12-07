# 外部席位消费者接口

- 事务消费者见 types.go 的 Groups。CreateTempGroup 持有调用方传入的 repo.Tx，分配 AG 后调用 CreateExternal 回调一次，再写双成员。这样 AG 名称决定 external 名称，且 np_group_member 外键成立；失败由调用方事务整体回滚。本包不调用 Service、不另开事务。
- RecheckGroup必须锁组、核席位是本组成员、generation、到期/解散；返回指定Target（与external恰好双成员）。TouchGroup持久事件键去重，kind只用extshared两种值。
- 登录集成调用 IssueToken(ctx,extshared.Principal,short,targetFullName)，仅限完成飞书服务端验证的内部路径；席位服务再核 tenant／主体字段与目标活跃，不暴露自行签发端点。
- 协议层调用 Authenticate(ctx,bearer) (Seat,error)、Recheck(ctx,Seat) error、ListOnline(ctx,Seat)、Send(ctx,Seat,to,body,clientMessageID,expectReply可选)、Wait(ctx,Seat,max)、Ack(ctx,Seat,deliveryID,gen)。业务入口再次现核快照，不接受JSON Seat作为凭据。
- token首次返回raw，Seat带TokenID；后续raw认证计算哈希、恒时比较。Recheck不续token；成功ListOnline/Wait/Send/Ack才触达presence。AG仅发送首次受理与received首次成功确认触达。
- 收件权威PG，lease到期原delivery重取，ACK只有received；外部→helper用Projector消费outbox，入SQLite后只改投影状态，不充received。
- 共享包当前未定义target/receipt结构；本包DTO是消费者结果和接口容器，内部固定字段引用extshared.Principal/AGCode/phase/stage/kind/errors，不另定义这些枚举。集成若补共享DTO可平移，不改语义。

## 授权资源与固定 scope

- 集成装配必须注入 Service.TenantKey（DW_FEISHU_TEAM_TENANT_KEY）与 Service.Resource；Resource 使用 DW_PUBLIC_ORIGIN 对应配置。本包不读独立资源环境项，也不内置资源默认值；缺资源时签发与鉴权拒绝。
- 0105 令牌行持久 audience 与固定 scope 文本 `list_online send_message wait_for_messages ack`，四项全授予，不支持子集；Authenticate/Recheck及业务入口均从DB核资源与完整scope，失败不续期。协议层的 metadata 与权限面须使用同一配置。
- IssueToken 签名保持不变。登录集成只交已验证的 Principal，不交飞书 access_token／refresh_token；飞书凭据只在登录回调内使用、用完即弃，不由席位服务保存。

## 签发接口适配

登录集成使用 IssueRequest／IssuedToken 容器。适配器调用席位服务并映射 Seat.ID、group、token 与错误；两侧包语义保持不变。

## 投影锁与时钟重核

ProjectOne在同一PG事务中锁住outbox、外部席位/Agent/属主、AG及helper目标Agent/属主，并把锁内读取的Delivery.SourceAgent和目标快照交给Projector。SourceAgent不序列化到通讯响应；HubExtseatProjector不再通过Identity另取PG连接查询双方身份，只使用上述内部快照写稳定ID的SQLite队列。消费者不得把该内部Projector当公开HTTP输入面。

Authenticate取得令牌行锁后重新采样时钟，在Group消费者返回后再次核token/AG整点失效与回拨。业务入口复用同一检查；发送、收件领取与received确认在后续身份/消息锁返回后再核，拒绝排队期间已经过期的授权或消息。后台Run遇瞬态投影失败保留PG行并下一轮按原ID重试，错误回调不得记录Bearer或正文。

## 组成员与事件键
- RecheckGroup 的实现必须由 agent_id 反查权威 AG；入参 Seat 的 Group／Generation 只作断言，不作为查找依据（outbox 传入的 Seat 只有 ID／AgentID）。
- TouchGroup 事件键：由调用方给并带方向前缀；去重由本服务保证；同键重放为 no-op、不报错；同键异 kind 报 extshared.ErrIdempotencyKey。

## 目标缺失诊断

`IssueToken` 对全名解析不到的目标仍返回 `ErrTargetNotInAG`，并额外携带仅供内部安全诊断使用的 `extshared.ErrTargetMissing`。协议响应继续隐藏目标是否存在；协议层只把它转换为页面原因说明和 `missing` 类别，不记录目标全名。

## 自动回程选项

`Send` 可选 `expectReply` 默认 false。该值与请求正文、目标共同参与 `clientMessageID` 幂等哈希，并持久化在 PG outbox；投影到 helper 的信封仅在 true 时设置 `meta.reply_policy=expect_reply`，从而让生产 reply-origin 将回合输出投回外部席位。false 不请求自动回程。

## 外部 Console 与辅助能力边界

本附录不改前文固定四 scope：`list_online send_message wait_for_messages ack`，不新增席位令牌或audience，不把MCP bearer交给浏览器。

- 外部浏览器会话独立表`np_extconsole_session`与`dw_extconsole` cookie；只保存session_hash、principal/seat、auth_generation/ag_generation、created/expires/revoked。绝对TTL≤12h，DB约束，不滑动续会话；revoked_at非空即拒绝，过期/撤销行保留，不依赖扫描器。新增DDL仅CREATE一表与其索引，旧表/旧迁移digest不改，无DROP/down migration。
- 飞书服务端同租户证明只查已有外部主体与本人席位，不自动创建/投影np_user或np_agent。旧与N3页面均有独立外部OAuth入口；旧#console内部principal未命中时，仅可信SDK/webhook租户/AppID证明＋原浏览器nonce可落外部会话，多席位请用独立选择入口。缺租户证明拒绝，不从频道或页面猜身份。内部登录成功路径与默认页面HTML字面量保持。
- 外部守卫只用于`/console/ext/*`与`/api/console/ext/*`；每请求核本人seat、当前主体/租户、Agent与属主、有效token、双世代、撤销/到期和可选AG。无AG显式0快照；有AG须核当前AG及目标，锁等待后再采样。只读Console不续token/AG，不改变R53十五天活跃租约模型；旧AG已失效时Console按冻结10.1拒绝，不扩大普通通讯权限。
- `terminal_view`是独立、限本人的画面能力，不能借其读他席或内部升级/管理面；本接口只有授权与安全本人状态页，帧/输入由L05装配。规则是只读辅助资源，计划`GET /api/external/rules`沿同席鉴权、复用同一Resolver/offer与发布源，四scope文本不变；实际 REST 接线和启动规则屏障不属于本接口，不得从本说明推断其已可用。
- 内部Console升级目录/WS offer继续拒外部cookie。匿名只读签名公共目录是独立分发面，由独立分发配置收口，不借该目录取得内部授权；TOFU与固定根按已定稿设计。

真实飞书与生产新回调资源本接口不执行，仅本地假OAuth/隔离PG验证；真实资源、系统包与新凭据须由部署方显式提供。回滚旧二进制保留新增表/会话行，不作破坏性迁移。
