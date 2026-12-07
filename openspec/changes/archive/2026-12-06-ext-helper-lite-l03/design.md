# L03 设计落点

独立extconsole服务只接受服务端OAuth证明；复用feishulogin客户端协议，不调用其IssueToken路径，不续席位token或AG。PG后端在事务内读取np_external_principal/席位/Agent/属主/有效token/可选AG，采样锁后时钟再判，生成会话hash并持久化绑定；每请求再次读取权威记录，双世代、撤销、租户或到期不符拒绝。会话最长12小时，不滑动续会话。可选AG用明确0快照表示无AG，实际有AG则必须相等且当前有效。

浏览器只取dw_extconsole cookie，Secure/HttpOnly/SameSite=Lax，path=/以覆盖console与api两条外部前缀；内部cookie名和解析器保持。席位bearer形态不作为此cookie或Authorization头接受。安全状态只给本席标识与授权元数据，不包括消息正文或凭据。

OAuth状态绑定随机一次性state和同浏览器HttpOnly cookie、固定服务端redirect URI与短TTL；回调只消费唯一code/state，跨浏览器/重放/取消/到期拒绝。多个已验证席位用服务端候选闭集与一次性选择状态，不允许请求自称主体或未绑定seat。未命中不建用户、Agent、外部principal或席位。

新旧登录页只有外部服务已装配时加入独立入口；外部路由单独守卫，不进入newPlatformPrincipal/syncNewPlatformUser。旧飞书命令的内部成功路径保留；外部身份登录不使用N3口令/绑定流程。

0126确认前仅写非SQL接口/服务及规格。依赖报号后追加迁移及PG实现、迁移完整清单与兼容测试。R53四scope不变，terminal_view仅本人独立能力，rules只读辅助资源与匿名公共目录边界只增补合同；真实帧/规则REST装配分别在L05/L04。

实现细化：callback的多席选择用新一次性选择cookie及固定/login/select文档，不在含OAuth code的URL渲染原生表单。无秘密URL的原生表单使用same-origin Referrer-Policy以保留正常Origin；callback及API保持no-referrer。旧#console额外浏览器nonce仅外部后备使用，原内部ticket语义保留；无可信sender tenant或多席时拒绝并引导独立OAuth选择，不猜身份。
0126获确认后已增加CREATE-only DDL与PG后端；每次现核不续租。状态页尚无终端帧，不作L05闭环。PG测试证明令牌与会话期限不变、旧表shape和旧账本digest不变。

CSP追加：原生form重定向到飞书也受form-action约束。NewLogin只格式化既有OAuthClient URL取得固定授权origin（不发请求/不建state），Page的form-action仅self+该origin，Start返回origin也必须逐字相同；default-src仍none，普通选择/退出form仍仅self。跨源假身份服务是第二个隔离TLS loopback origin，修前两引擎具名红、修后两引擎绿。

SOURCE 6a28dbda97cf34c3a2333f0e03be37775c4452d9已追加合并r71结项main c3423c47，完整门与原始红项见docs/reviews/lite-helper-l03-20261204/REPORT.md。0126明确确认且只增新表。执行环境为本席隔离scratch及既有PG18.3/OpenSpec1.16.0/锁定Python/Playwright，不安装依赖；未做真实飞书/旧Hub HTTP服务启动/后续片或部署。

## L03-007 路由注册收口（2026-12-05）

来源：组长 S-LITE-EXT-ROUTES-CONDITIONAL。沿用 KB B4-R2 的成功装配标记方式；只有完整 R53 成功装配才公布服务/登录组件，注册器同时要求两者。把 handler 内 fail-closed 与路由零注册分别检验；晚期 worker 准入失败不能提前暴露 Console 组件。默认关与固定 main 整表对照，不只检查 HTTP 404。详细文件/门/期限见 L05-INDEPENDENT-PLAN.md。
