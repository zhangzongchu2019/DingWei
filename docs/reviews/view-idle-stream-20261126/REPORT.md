# S-VIEW-IDLE-STREAM-20261126 交件

候选自测通过，提交独立复核；不部署，不并入 r66，不推 main。未改版本、helper或迁移。

## 坐标

工蜂 wego-ai/dingwei，`coder56solzzc/view-idle-stream-20261126`。基 `22887ead7f0a0ebe3721e6e5204291bb8bf94a6e`；首个产品 `a93fefa9c86cd97a7fb3c6c8587fbed4bc433716`，命名控制帧补门产品 `eeeb1a4ac0a7002f016e3be789769dfda512f575`；测试源 `6885d03f29dc617dc9e5f16867d171028798c3c8`（tree b0376609883cbf986808947177aef3dfee4d25f4）。首次交件在此之后为 docs／OpenSpec；后续 HTTP/2 补证只追加测试与文档（见末节），三个产品文件保持此锚原字节。最终 tip 以远端 Git 为准。

## 定因一句

已复现可控半开下的静默失活：原 Hub 的30秒注释 ping 不交给 JS，而客户端没有最后收帧守卫；基线两引擎丢帧但不断TCP后100秒不恢复，重开即补出正文。Linux普通空闲未复现，因此 **macOS 15.7.7 现场具体断点仍待网络记录或现场复测**，不把可控复现冒充现场网络定因。

## 原链路与改动

- 原 Hub HandleInternalViewEvents 周期30秒，只写 `: ping` 并flush；旧renderer仅 open/error与序号跳号补缺，无无帧超时检测。SSE注释不是浏览器消息事件，基线实闲置的JS heartbeat计数为0。
- 现 Hub `internal/m8/terminal.go:1289` 在同一个30秒控制帧保留ping注释并加命名heartbeat、data为空对象；**无id、不消耗业务序号**，仍flush。新旧客户端可共存，旧客户端忽略命名帧。
- 实际 View `view-service/view_service.py:1326` 按最后一个event字段透明转发heartbeat／replay_gap控制帧并flush，先绕开成本投影。必要性：active/subject投影会先拒绝无业务id帧；不能只加Hub帧而让VS在30秒后关流。正常业务仍走原投影、鉴权、游标。较早event字段写过heartbeat但最终为message时仍须投影，不能豁免成本；replay_gap无业务id，须同样绕过该投影以免补缺先被关流。
- `renderer-canary-sse.html:6207`：90秒（三倍心跳）无可监听帧则 close旧EventSource，显示断线并用既有1/2/5/10/30秒退避、after与replay_gap补收。最后帧时间随open、message及已有两种控制帧/新heartbeat更新。只保留一个检查定时器，高频事件仅更新时间，不逐帧重建定时器。
- heartbeat只证明传输活性；不调用markStreamConnected，不推进游标、不重置重试数、不清完整性告警。旧代回调不能刷新新代时间。pagehide清理，BFCache恢复重建；managed mux不得开旁路EventSource。
- visibilitychange/focus、submitInput之前及finally之后按相同阈值检查；不阻塞输入等待恢复、不自动重发POST、不改request_id与权限检查。

## 心跳与代理边界

本轮浏览器链路为真实原生EventSource → 可控HTTP丢帧代理 → **真实Python View服务（独立进程、临时库/目录、剥继承env）** → 合成Hub事件源。代理继续读上游但不向第一条下游连接写字节，不FIN、不伪造onerror；重连新连接透传。Hub实际handler的30秒帧另由Go真实HTTP测试核验，约30.0秒收到、不带id。业务模型/真人/现网不参与。

仓库 nginx-dingwei.conf 的普通反代read_timeout为3600秒，未按SSE事件名过滤；Hub和VS均设X-Accel-Buffering:no并flush，样例HTML sub_filter不处理event-stream。**NGINX-RUNTIME-01 SKIP**：当前PATH/标准安装位置及包缓存未找到可用nginx，不读取/修改现网nginx；这是首轮仓库静态核验，不能独立证明现场部署态；后续prodops转交事实与HTTP2补证见文末。

**NATIVE-MAC-01 SKIP**：本机Linux WebKit26.6，不是macOS15.7.7 Safari。后续小版须Hub＋VS＋renderer成套发布，原现场再验；本单未部署。旧Hub无命名心跳时，新renderer健康空闲也可能每90秒刷新一次连接，沿用旧游标/重放兼容语义；推荐同版更新以免这种兼容性额外连接。

## 双引擎实测（HTTP/1 首轮）

|格|Chromium141.0.7390.37|WebKit26.6|
|---|---|---|
|基线普通闲置3分钟再发送|rc0；一连接、JS heartbeat0、输出正常|rc0；一连接、JS heartbeat0、输出正常|
|修复普通闲置3分钟再发送|180104ms；6心跳、一连接、输出正常|180082ms；6心跳、一连接、输出正常|
|基线丢帧不断TCP|rc1；100秒不自动恢复，重载显示遗漏正文|rc1；100秒不自动恢复，重载显示遗漏正文|
|修复丢帧不断TCP|约91708ms恢复；onerror0，after=ab12-1，POST一次，正文一次|约91660ms恢复；同样onerror0/正确after/POST一次/正文一次|
|完整新套件（实际墙钟）|11/0 rc0|11/0 rc0|
|加速clock补充故障探针|10/0 rc0|10/0 rc0|

修前/修后相同合成正文、序号和丢帧条件；基线renderer与VS从Git不可变锚读取、使用原注释ping。若服务端报overflow／epoch_changed，保留原完整性提示，不声称ring外历史已恢复，也不重投输入。正常注册runner不使用--quick，3分钟闲置及90秒窗口均实际墙钟。开发期positive-*读数与首轮browser-all与最终browser-final原文一并保留，不把时钟加速的几十毫秒写成线上恢复耗时。

## 判据与撤修

|判据|正式用例与负测|
|---|---|
|VSL-001 命名心跳/透传|TestViewIdleStreamHeartbeatHasNoBusinessCursor真实HTTP30秒；test_events_named_heartbeat_skips_active_cost_projection；撤Hub命名帧红在observable/unsequenced心跳断言，撤VS旁路红在不得触碰成本投影断言|
|VSL-002 半开、after、去重|natural-idle／half-open／dedup；watchdog、after、dedup三刀各双引擎业务红|
|VSL-003 触发与生命周期|focus／visibility／send-before／send-after／generation／managed／lifecycle；相应五刀各双引擎业务红|
|VSL-004 心跳不冒充业务|heartbeat：告警保留、cursor不变、retry计数不归零；heartbeat刀双引擎业务红|

命名控制补门前的1fdd版View原字节放进新47例测试集时，replay_gap透传与业务投影两格同红；新源47/0，原文见CONTROL-PRIOR-VS-FINAL.json及对应日志。

客户端共18刀（每引擎9刀），替换次数均≥1；精确红句在BROWSER-KNIVES-FINAL.json。服务器/VS三刀 rc1（含event字段次序分类）、恢复两项rc0在SERVER-KNIVES-FINAL.json及压缩原文。客户端变体只在隔离HTTP fixture内替换实际产品字节，原生EventSource及Python转发不被替换；恢复正向通过。未知刀名/缺锚/零执行不允许假绿。

## 完整门（首轮测试源6885）

- UID1001；剥SH_*/DINGWEI_*继承env，隔离HOME，lock venv，官方Go1.22.2路径，PG strict=1、skip_ok=0，短TMPDIR、TZ=UTC；具体命令与env白名单见*.json。
- 完整 scripts/run-build-tests.sh rc0（helper profiles与实际计数以helper-final.log.gz为准），没有用Go包替代该门。
- m8整包 rc0，PASS 1850／SKIP 29／FAIL0（含子用例）；每个SKIP名称和原因原句见SKIPS.json，不写成PASS。
- 全量runner不选格 **72/72 rc0**，含新双引擎11格/原套件；内置KNOWN-DEFECT单列BROWSER-KNOWN-NOTES.json；压力原读数单列FLOOD-READINGS.json（轮询间隔等READING可能超过参考线，按原runner口径不作硬失败），不删断言、不改阈值。
- View单元47/0；md-render-core-sync --check rc0（未改共享markdown片段）；OpenSpec strict70/0；check_coords377/0。
- 开发夹具准备失败原文保留：最初错误cost mode、临时目录模块搜索路径、clock安装时机均已纠正；不是把这些环境/夹具红判为产品业务负测。正式门在已提交源上执行。首轮1fdd源完成后，另以6885源重跑完整helper、m8与72套浏览器，未在运行中的工作树改代码；两轮原文均保留。

## 变更件摘要

|路径|字节|SHA256|
|---|---:|---|
|internal/m8/terminal.go|94340|`fb0232fb1bbc7b480f9537d37606e000146cfe5037fcd144a37f2d07e212ba47`|
|view-service/view_service.py|80220|`26bf9a98cfe6922e2c55891c1c72f56c983c2c0f14dbe46ecb4111ce605ff630`|
|view-service/renderer-canary-sse.html|453089|`429304025fad7178189eceb0f3f0257c05f52a560c005787ffe4319107af3b38`|

这些是候选源码文件摘要，不是发版产物SHA；本单不出/上传发布制品。Hub新增命名帧、VS投影旁路和renderer须同版考虑，不能只替renderer宣称全链路验证完成。

下一步：独立复核、组长另排小版；原macOS现场复测与部署均不以本候选自测冒充完成。

## 现场环境补记（2026-11-26，组长转龙光星）

龙光星（sumcue9b.lgx）现场为 **macOS 15.7.7（24G720），Safari 26.5.2（20624.2.5.18.7）**。本机证据来自 **Linux Playwright WebKit 26.6**，版本接近但并非同一 Safari 构建、操作系统或原生控件环境，不能代替原机验证，也不据此断言行为一致。

此版本基线同时用于本单空闲后实时流失活的后续复现，以及 r66 第3项输入框半格的现场对照。该补记不新增实跑结果；两项 macOS 现场验证仍待完成，既有门与修复候选结论不变。


## HTTP/2 增量复核（组长转 prodops 09:21Z 只读事实）

### 现场事实与仍未证实的根因

以下为组长转交的 **prodops 现场只读证据**，本席未进入现网自行重查：dw123.cmjrt.com:443 的 cmjrt-wildcard.conf 启用 HTTP/2；/view/席位/events 经 location / 代理到 127.0.0.1:8791，proxy_http_version 1.1，read/send timeout 均3600s，未显式配置 proxy_buffering/keepalive_timeout。View 保留 text/event-stream、no-store、X-Accel-Buffering:no，每帧flush；Hub 每30s的注释ping仍不是JS事件。候选已改为同周期命名heartbeat且不带id，未用注释冒充客户端心跳。

现场 access 只在请求结束时记账；07:46～09:19Z 十条 events 为 HTTP/2.0 200，结束间隔2～57分钟、约4.8～50万字节。它们不能当作“卡死发生时间”。同时每5s的 inbox_lag_only 状态轮询持续200、View journal无断开原因。这不支持把普通 nginx 空闲超时定为根因；**macOS Safari/HTTP2 静默流失活仍是待现场验证的假设**。已证实的代码缺口是没有JS可见心跳与活性守卫，而非已定位生产网络哪层丢帧。合成半开不能排除业务过滤或渲染处理异常；若帧持续进入JS而仅正文渲染失败，本无帧守卫不会触发，仍需原机frame/console证据。

### 本地链路和边界

新增 `--http2`：真实原生 EventSource → **Node 内建 TLS HTTP/2 前端（只接受H2）** → HTTP/1.1 可控丢帧代理 → 实际 Python View → 合成 Hub。每个请求记录前端 http_version、H2 stream/session id、状态与关闭时间；SSE上游记录实际HTTP版本。正式断言要求前端2.0、代理上游1.1，禁止静默降级；半开时持续成功状态轮询也必须是H2。该前端模拟生产协议边界，**不是 nginx 运行时验证**；NGINX-RUNTIME-01、NATIVE-MAC-01仍具名SKIP。

代理只丢第一条SSE下游字节，不关闭TCP或制造onerror；其他状态/输入请求正常。浏览器可将 fetch 与 EventSource 放在不同H2连接，不能要求所有浏览器共用一条TCP；日志保留是否共用及连接编号。TLS为夹具临时自签证书，忽略证书校验仅限环回测试上下文；不改生产安全策略，临时私钥不入库。

### 双引擎原生墙钟与撤修

|引擎|修后自然闲置格（含初始化）|修后半开格（含初始化）|丢帧期间正常状态轮询|
|---|---|---|---|
|chromium 141.0.7390.37|180250ms / 6 heartbeat / 1 connection|92081ms / onerror=0 / after=ab12-1 / POST=1|18 / max gap 5000ms / shared session=True|
|webkit 26.6|181965ms / 6 heartbeat / 1 connection|92151ms / onerror=0 / after=ab12-1 / POST=1|18 / max gap 5005ms / shared session=False|

两引擎各11/0，均不使用 `--quick`，自然闲置实等3分钟、半开实等90秒超时及退避；修复后正文仅一次、输入POST仅一次。基线也各做3分钟闲置（rc0）与100秒半开（rc1）；后者原句为 `half-open missing output must recover without onerror`，onerror=0、readyState=OPEN，重载恢复正文。H2-READINGS.json、各RESULT与压缩日志保留原值，不将正常空闲未复现写成现场已复现。本地重载补正文来自合成源SSE回放，history夹具返回503，不据此声称已实测生产历史库。

HTTP/2新增6刀：每引擎 watchdog／heartbeat／after 各一，均 rc1；红句依次为 `half-open missing output must recover without onerror`、`named heartbeat refreshes transport age`、`replacement must carry contiguous after cursor`；替换次数≥1。这些刀用clock加速，只证明守卫有效，不作为墙钟恢复时间。完整正向随后恢复绿；既有HTTP/1 18刀及服务器/VS3刀证据继续保留。

### 门、环境失败与范围

测试补证源 `1a490d3ee9a400eb491d9bcdcab26cfc3a9c589f`，新增2条H2正式runner腿，原H1腿全部保留。**全量runner 74/74 rc0**，不选格；内置已知缺陷/推迟断言与压力原读数分别见H2-BROWSER-KNOWN-NOTES.json、H2-FLOOD-READINGS.json，保持原runner判据；完整 `scripts/run-build-tests.sh` 在此源另跑 rc0，UID1001、隔离HOME、剥继承环境、lock venv、PG strict口径保持。helper claude/codex 各1368/1368，inventory100，额外Python27/ shell2；原文见h2-helper-final。原m8整包1850 PASS/29 SKIP/0 FAIL与服务器/VS门基于6885；此次相对该锚非docs/OpenSpec仅修改浏览器回归脚本和runner，两者之外所有产品、Go测试、helper、版本、迁移字节相同（H2-SCOPE.json），故原门读数按源零差异沿用，未称新跑。

准备期的失败单列，不当业务刀：原WPE26.6缺GIO TLS模块，H2访问报 `TLS support is not available`；规范入口对此返回rc3，负格h2-tls-missing-final实得rc3。用户目录解包官方Ubuntu glib-networking（SHA见H2-TLS-ENVIRONMENT.json）并生成私有模块缓存，无sudo/系统安装；另用私有Node包装层让启动器实际收到该TLS配置，不改共享Playwright模块。旧的包装层固定启动器导致最初配置未生效。`h2-quick-webkit`开发命令漏--webkit，实际为Chromium，**不算WebKit证据**；后续actual/fixed与正式runner的引擎、版本均独立记录。

另一次夹具误把H2状态请求与SSE共用TCP设成硬要求，在WebKit的正常分池下误红，已改为上述协议＋轮询判据并重新跑完整门。两次未完runner因环境/夹具修正由本席终止（rc=-15），原文保留、不计绿；只有h2-browser-complete的完整74套作为本次门。未修改产品三文件、不部署、不改r66、不新增现场根因定论；实际 macOS15.7.7/Safari26.5.2与本机Linux WebKit26.6的差异仍待原机验收。


增量文档门：在文档源 `88fc2092f` 上 OpenSpec strict **70/0 rc0**，check_coords **377/0 rc0**，原文与环境元数据已入 evidence/http2。T-04 仍未勾，不将候选自测视作独立复核或原机验收。
