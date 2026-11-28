# S-HUB-INGRESS-OVERFLOW-20261128 第一段上下文

基线 main `3ee430cfc95f11b1543e060eb227d0e4793241aa`；交分支 `coder56solzzc/hub-ingress-overflow-20261128`。本段只新增带标签的本地测试、工具、方案与证据，不修改运行时代码，不部署。自动收信/K2 两分支冻结，K3 不开工。

已按顺序读取 hub-session-keepalive、console-session-history 的 context/spec、进行中的 hub-graceful-shutdown；时间线据主规格的 r60 入站修订及 r67 main 结项，不虚构独立平台时间线接口。诊断授权来自 rulings ㊿-补206，精确来源见 proposal。该裁定只授权诊断；改变投递/事件处理的实现须组长核方案后另发第二段。

现状：`internal/m8/session_ingress.go` 唯一 Reader 将所有应用帧放进同一通道，worker 在 hub.go 解码并依次处理。2048 项包含 active/正在读取责任；32MiB/全局65536项、256MiB界同时有效。overflow 时 CloseNow 整条 WS。`terminal.go` 的 session_event 同步串行等待 SessionHistory.Append、publishSessionEvent，再交 AMR、unknown 收口及 mentionMirror。`internal/store/session_history.go` 的历史 writer 最多32条、收集窗口2ms；单连接 worker 每次只提交一个请求并等待，不能独自凑出32条。发布订阅通道满时非阻塞，发布前取 Hub.mu 并维护受限 ring。

**重要语义**：session_event 不全是显示垃圾。AMR 根据回合文本/结束事件解析发信，mentionMirror 和 admission_unknown 也依赖它。现行 HKF-002/RIF-001 禁止静默丢 canonical 事件，故本提案不把整类事件擅自改成可丢。

新位置：`internal/m8/ingress_overflow_probe_test.go` 使用 `ingress_overflow_probe` 标签；`tools/hub-ingress-overflow/run-probes.py` 以 env 允许列表运行真实回环 HTTP/WS、临时 SQLite、MemStore 合成身份。显式 HOME/WP_DB_PATH/WP_ADDR/WP_INTERNAL_ADDR，不继承 SH_/DINGWEI_/DW_/生产凭据。Hub 是测试进程内真实 Hub，不是现网进程；newTestHub 另外创建测试专用 m8.db，显式 WP_DB_PATH 是防误接护栏而非该 fixture 实际路径。端口由 httptest 分配回环临时端口；不启动完整 workpulse 进程、不接真实 helper/模型/PG。

依赖沿仓库 go.mod（Go1.22.2）、锁定 Python 环境、OpenSpec1.16.0/Node22。既有 canonical 门照跑；已知必红的未来保护测试显式独立运行，不把其 rc1 说成产品门通过。
