# S-VIEW-IDLE-STREAM-20261126 交件

候选自测通过，提交独立复核；不部署，不并入 r66，不推 main。未改版本、helper或迁移。

## 坐标

工蜂 wego-ai/dingwei，`coder56solzzc/view-idle-stream-20261126`。基 `22887ead7f0a0ebe3721e6e5204291bb8bf94a6e`；首个产品 `a93fefa9c86cd97a7fb3c6c8587fbed4bc433716`，命名控制帧补门产品 `eeeb1a4ac0a7002f016e3be789769dfda512f575`；测试源 `6885d03f29dc617dc9e5f16867d171028798c3c8`（tree b0376609883cbf986808947177aef3dfee4d25f4）。交件在此之后仅 docs／OpenSpec 交接；最终 tip 由消息和 ls-remote 给出。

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

仓库 nginx-dingwei.conf 的普通反代read_timeout为3600秒，未按SSE事件名过滤；Hub和VS均设X-Accel-Buffering:no并flush，样例HTML sub_filter不处理event-stream。**NGINX-RUNTIME-01 SKIP**：当前PATH/标准安装位置及包缓存未找到可用nginx，不读取/修改现网nginx；这是仓库配置静态核验，不能证明现场部署态。

**NATIVE-MAC-01 SKIP**：本机Linux WebKit26.6，不是macOS15.7.7 Safari。后续小版须Hub＋VS＋renderer成套发布，原现场再验；本单未部署。旧Hub无命名心跳时，新renderer健康空闲也可能每90秒刷新一次连接，沿用旧游标/重放兼容语义；推荐同版更新以免这种兼容性额外连接。

## 双引擎实测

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

## 完整门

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
