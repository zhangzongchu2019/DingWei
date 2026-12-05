# L05a 最小基线

父检查点1f0f9be3包含已冻结L01～L03及条件路由收口。lite_launch仍仅启动broker，真实CLI/收发/首次注入依赖L04/P2f。内部InjectionCoordinator和CLIAdapter.inject_text已有共享写锁、prepare/grant/claim、模态/草稿探测与未知写语义；外部C1尚无生产装配。本增量只提供被动本地适配库与假CLI门，不注册HTTP、WS、凭据或新scope。
