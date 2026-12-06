# L02上下文

来源：组长核收L01 9cac7683/SOURCE9d1b1e6f后，明确续L02；L01独立复核派qwen，反馈只追加修复。父9cac7683，现main仍1d，待r71结项快进再追加merge。冻结33775b52§1.2/1.4/2.1–2.4及已核切片计划L02；读ext-helper-lite context/spec、agent-http-mcp-gateway context/spec、internal/mcpgw/{oauth,dcr,dcr_policy,gateway,tools}.go与既有launch/mcp_shim/config。

新增lite_config/identity/oauth/transport/ipc/shim/launch模块与run-lite.sh；只在launch.main及mcp_shim._dispatch加早期profile分流，默认internal保持。OAuth端点只按现有metadata、DCR public none、code/S256、精确resource/scope及回调iss，不新增Hub接口。真实飞书、真实新凭据/服务或系统包先停报；本片执行只用numeric loopback假提供者。

L02持令牌owner本地broker可装配处理器；当前程序四通讯入口返回component_not_ready，不直接把Hub Wait数据交CLI，避免绕过L04落盘/received/规则屏障。L04后复用原FIFO/账本，L02不建第二套收件语义。只启身份及本地IPC，不启动真实CLI；测试子进程只用假CLI。

令牌文件0600及私有目录是同用户应用约束，不声称能隔绝同UID恶意进程。子CLI/shim环境、配置/响应不含席位bearer；shim不读身份文件。初始expires_at是OAuth快照，不能替代服务端15天滑动续期或将其当静态到期强制重登；后续请求鉴权/失效事实由Hub核，L02不声称在线续约。

源码入口__main__现传播main返回码，避免明确拒绝仍被shell当成功；无内部业务流程变更。lite打包加入run-lite.sh，默认internal包仍不要求/输出该入口，L01最小夹具同步提供该文件。库存111→114，两槽浏览器显式登记，未新加override env。

首个SOURCE28cd9fb3完整门rc1（各1540，4红）：原有version/hook/本地配置不读enrollment合同与新增profile混用、身份模块绕过环境单入口。修正version始终最先无环境，config.execution_profile专取非凭据SH_PROFILE，与enrollment读取分离；身份子环境经既有env_snapshot。原__main__保持，退出码只在external分流用SystemExit传播。未知profile正常操作拒绝，--version为无环境公共信息。原门原样保留并重跑全部。

冻结SOURCE 47ef8d024718d43951719347dd021f4cb55cf167已完本地假OAuth与隔离门，完整读数和NOT_RUN见docs/reviews/lite-helper-l02-20261204/REPORT.md；不扩大为真实身份或L04收发完成。准备包wrapper显式用/bin/sh调用，不更改L01准备文件0644约定。
