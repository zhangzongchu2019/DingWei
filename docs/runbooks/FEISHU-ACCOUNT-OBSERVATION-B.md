# 飞书账号被动观察与本人查看

范围只 Phase 1 B：成功认证后的独立账号观察和现有 N3 本人会话查看。没有新登录、绑定、解绑、提醒、退订、群聊路由或跨应用换算；不据 union_id、姓名或席名合并 owner。来源保留 botChannel／OAuth appID 原 issuer，保守分行展示，不强行聚合。

## 配置与来源

观察默认关闭；按发布窗口配置 `DW_FEISHU_ACCOUNT_OBSERVATION_ENABLED=1`。必须是 newplat；非法值拒绝启动。关闭只停止新观察，不停止旧记录读取或独立清理。

机器人来源复用已审 A 的 `DW_FEISHU_REPLY_CHANNEL_DOMAINS_JSON` 受控 bot→app／tenant／epoch 证明和原生渠道检查；可只配置域而保持 A 路由捕获关闭。缺完整域、非原生或 FCS、域与当前渠道不一致时跳过机器人观察，不能猜补。OAuth 保留服务端 appID issuer与本团队租户证明，必须核完整签发结果的 seat.OwnerLC／当前 PG principal；缺机器人证明的 OAuth 行显示“机器人收件地址未验证”，不试发探测。

机器人证明由可信 SDK／校验后的 webhook 构造，绑定消息ID、内容摘要及发送者，不能从正文或 helper Meta 声明。新增 union_id 证明只经 DBQueue 内存旁路（最多256条，2分钟有效，消费即删除，空闲轮询清理），不进入普通 SQLite 消息或 JSON。过载、过期、崩溃允许漏采，下次成功认证补齐；不建立携带原始profile／token的补采队列。上游 user_access_token 仅保留原 ExchangeCode→UserInfo 的短生命周期，观察器没有 token 参数、列或持久化路径。本平台已有本地令牌hash及受保护OAuth状态仍遵循原合同，不能泛称所有token均不落库。

## 存储与期限

身份 PG 加性迁移0119（A0118之后）；SQLite仍为0083，无新增迁移。观察与最小审计分别独立表，不改 np_identity／np_external_principal 归属。可空 union_id 只对相同完整权威键补齐；冲突不覆盖、不续时间，记类型化冲突。观察写在成功认证之后，最多200ms，失败不改变已成功的注册、登录或OAuth签发；错误只报有限结果类型，限频日志不打印完整标识、异常正文、令牌或profile。

观察从成功认证 last_seen 起30天，最小审计7天；维护挂 Hub owned 生命周期，每分钟一批，两表合计最多200行，单批2秒，独立于捕获开关。GET实时过滤过期／未来时间记录，不随轮询续期。大积压时物理清理需多批，读取仍实时过期；后台失败只记限频结果类型。原认证绑定不因观察过期而删除，缺域证据的历史绑定只能以脱敏“域资料待下次成功认证补齐”显示，不伪造验证时刻。

## 本人查看与隐私

现有 Console 登录后的导航进入“飞书账号资料”，页面 `/console/account/feishu`；API仅 `GET /api/console/me/feishu-accounts`。每请求复用非渲染 N3 内核取得 active本人，不接受 owner／user_id 查询或 Agent bearer。无会话401、无新平台403、必须改密403；已停用／已吊销会话遵循现有 N3 内核按无效会话返回401，若解析得到 inactive 用户则403，均零数据。页面外层沿用现有登录页跳转守卫；API不渲染或重定向。已认证本人的 POST／DELETE 返回405；未认证写请求先按N3拒绝。

只显示来源、原issuer／应用域、掩码 open_id／union_id、时刻和域证明状态；原始标识不进入HTML／JSON／data属性／日志。标识不足12个字符全掩码，否则前三字符＋掩码＋末四字符；缺 union 明示“未获取”。服务端掩码，不依赖浏览器隐藏。响应 no-store/private，无跨域授权，页面固定脚本hash CSP，客户端仅 textContent，不存在删除或发送入口。角色为管理员也只看当前本人。当前最多显示最近200条观察＋200条旧绑定，页面明示上限。

纯 MCP ex-owner 没有 N3会话时只采集，不能借内部同名owner或 Agent bearer打开此页；本单不提供持续网页登录入口。现有登录／OAuth页面告知条件采集、本人核对用途、期限及不等同提醒同意；自动完成路径不增加阻断确认步骤。

## 门与回退边界

真实飞书注册／登录补union、真实OAuth签发采集、本人实际账号查看三格均待组长另批窗口，不向业主真实地址试发。先跑隔离 PG strict／完整helper／浏览器全量／OpenSpec及撤修。浏览器新增本人页含393px DPR3（带meta页面后读）及1280px，Chromium＋WebKit；runner缺WebKit或系统库返回环境rc3，不伪装suite红或自动降级。可用已核的用户目录运行环境；不默认授权sudo安装。

关闭捕获可停止新观察，读取与清理继续；观察数据从不作为登录许可或提醒许可。旧版本不识别新观察表时不会读它们；不得回改已施加迁移digest或删除认证身份。若降回没有清理器的旧版本，须另排受控清理以满足保留期限；不要把停止程序等同已删除观察。任何生产配置、迁移、回退、实际飞书验证仍需组长窗口授权。
