# L05 独立部分与路由收口计划

2026-12-05，依据组长核收 P2d-c FAIL 后的派单 S-LITE-EXT-ROUTES-CONDITIONAL。本席计划先报消息 `853fa8bfb8c04158a09168e2aa545c2e`。本计划仅拆独立检查点，不修改冻结 L05 整片 7.5～13 人日估算，不宣称完成 L05。

| 检查点 | 文件与交付 | 预计交件 UTC |
| --- | --- | --- |
| 路由收口 | m8 外部 Console 注册器、必要的 R53 装配成功发布点、cmd/workpulse 真实路由扫描与固定 main 路由表、L03-007 增补；无迁移 | 2026-12-06T03:00Z |
| L05a 独立输入安全内核 | lite_terminal.py 与专属测试；复用 InjectionCoordinator/write_lock，epoch/control_seq/input_seq、有界 raw-key 持有与未知物理写处理；假 CLI 与本地夹具，不启动真实 CLI | 2026-12-07T18:00Z |
| L05b 本人只读 View 框架 | 复用 L03 会话与现核授权，安全 DOM、断线状态与只读帧模型；新增脚本登记 runner；模拟帧明确标注，真实终端通道未接线 | 2026-12-09T18:00Z |
| L05c 与整片 C1 | 真实帧源、输入反向轮询、投递并发与首次注入原 scope 门、真实 CLI/WAN；依赖 L04/P2f 设计与实施 | BLOCKED，无虚构期限 |

## 路由判据与门

默认关闭与冻结 main `c3423c47eb96ea5a8cce83d4105c3cddf7793b6c` 的真实注册表逐项相同（旧/N3 两模式）。只有开关开且服务与登录组件装配成功，才登记 GET /console/ext/{seatID}、GET /api/console/ext/{seatID}/session、POST /api/console/ext/{seatID}/logout。开启但早期或后期装配失败、任一组件未就绪均零注册；handler 内 404 仅保留直接调用防御，不能充当零路由证明。参照 KB B4-R2 `58a1c3d7e9c78e91616c932711f869a07445ed96` 的配置成功标记语义，保持既有本人 cookie、跨席拒绝、写 Origin 与撤销现核。

正常、撤修、恢复均记录 SOURCE 与原生 rc。刀覆盖无条件注册、任一组件缺失、开启漏路由、绕本人认证、晚失败提前发布装配结果；不得用编译/启动失败充数。测试设置 GOMAXPROCS=2，完整执行改动包及 go list 反查的仓内依赖包；PG strict 保留每项 SKIP 原因，相关 race 三轮，官方 run-build-tests 双 profile，OpenSpec strict。L03 浏览器双引擎复跑，真实 OAuth 不调用。

## 独立实现边界

L05a 只实现可离线验证的协议和输入安全内核，生产绑定要求显式连接的 InjectionCoordinator，不能把未绑定 begin() 的兼容 None 当 C1 授权。L05b 只读框架不启用输入/投递接口，不扩四通讯 scope，不创造 terminal_view bearer 能力接口。raw-key 显式开关、4KiB/2s、共享锁/claim、未知写不重放 Enter 与模态/草稿屏障按冻结设计分别验收。

新凭据、服务或系统包均按资源门停报。每次大门前记录 df，缓存仅在本席专用 scratch，交件推送并核远端后按 status／远端..HEAD／进程 cwd 审计清理；保留原证据。P2d-c 正式返工增量到达后的插队调整另报。
