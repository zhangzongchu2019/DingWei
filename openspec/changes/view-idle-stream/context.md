# View stream liveness context

基 r66 SOURCE 22887ead7f0a0ebe3721e6e5204291bb8bf94a6e；候选测试源6885d03f29dc617dc9e5f16867d171028798c3c8。运行件为internal/m8/terminal.go、view-service/view_service.py与renderer-canary-sse.html。Hub保留原30秒ping注释并加命名heartbeat（无id）；VS按最后event字段分类heartbeat/replay_gap，直接flush，不绕过业务成本投影。页面90秒无帧主动close并沿after补收；只对直接EventSource生效，managed mux由父协议管理。

新注册renderer-idle-stream-regression.js默认双引擎各跑3分钟实际闲置和真实90秒半开；--quick只是故障探针加速，不作真实时间读数。代理丢帧而不关闭TCP；真实Python View在独立子进程/临时状态目录运行，不连接现网/真实模型。Hub真实周期由Go TestViewIdleStreamHeartbeatHasNoBusinessCursor验证，View控制/成本边界由47例单元核。标准env为UID1001、隔离HOME、剥继承env、lock venv和PG strict。

本机Linux Chromium141/WebKit26.6，非macOS15.7.7现场；本机无nginx运行态，仓库配置和X-Accel-Buffering:no静态核验不等于线上配置核验。普通闲置基线未复现，而可控半开基线能复现并通过重载恢复。报告区分这两类结论，部署和macOS现场验证另授权。

2026-11-26 现场版本补记：组长转龙光星（sumcue9b.lgx）实机为macOS 15.7.7（24G720）、Safari 26.5.2（20624.2.5.18.7）；本机Linux Playwright WebKit 26.6与之接近但不是同一构建/系统。用于本单及r66输入框半格后续对照，不新增现场PASS或实跑读数。

2026-11-26 HTTP2增量：组长转prodops只读nginx/H2事实与日志边界已写REPORT末节。仅测试与文档追加；产品不变。WebKit TLS依赖通过用户目录解包Ubuntu glib-networking 2.80.0并注册私有GIO模块补齐；私有NODE_PATH包装器允许PW_WEBKIT_EXECUTABLE选择该启动器，不更改共享安装，脚本与包SHA见evidence/http2。H2前端模拟而非nginx实跑，现场Safari与生产断点仍待复测；全量74套/双引擎和helper门见1a490d3ee9a400eb491d9bcdcab26cfc3a9c589f对应证据。

2026-11-26T15:20:13.506494+00:00 r67集成：SOURCE 147a1cfcde249bba2208d41a3f565f0ab95621ae，root/Go/helper同为0.2.3.49（版本只在元数据/正式测试，页面不写号）。本版同时包含Hub命名心跳、View服务转发和renderer活性检测，需重启View；旧View遇新heartbeat在active mux成本投影处关流，因此View先Hub后，回退反序/同窗。基线仍为r66 SOURCE22887ead；额外HTTP2四个测试提交由本轮集成独立复核方补审。Mac现场和真实nginx根因不作本机PASS。
