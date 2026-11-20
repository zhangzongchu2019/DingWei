# 检查点二增量：访问上下文与临时故障分类

固定新源 `0357fca9c0b22aa74b56d18534ab9357da828ffe`；前次 f0a68772f 读数保留为历史，本轮补充不覆盖它。迁移/VERSION/依赖未改。本增量仍不是最终全件门。

- 前置 repo-boundary 检出新测试夹具带入一次系统上下文，计数17→18。1babafbec 把夹具改为明确测试访问上下文，不改闸与基线；重新三条静态闸及策略包三遍均通过。初始失败原日志 repo-boundary-gate-early.log.gz 保留。
- c03a511a5 为名单两个新运行时仓储构造点使用可信租户的普通 AccessCtx，不复用原链路系统上下文；原有 extseat 事务上下文不在本片改写。业务租户边界仍由明确 WHERE/绑定校验承担，AccessCtx 不冒充 RLS。
- a0302bee1/667390849 将名单读取/事务内存储故障保留为临时类别；真实 OAuth callback 返回503 temporarily_unavailable，不落既有400 access_denied分支。原鉴权拒绝、修订变化重选、不签发/不撤旧令牌的边界保留。

本轮25刀Go均编译0→业务红→原SHA恢复→恢复绿，另三刀浏览器同源重跑 AssertionError 红/恢复七格绿，总28刀；三条静态闸同源通过。新增三刀分别钉住callback临时HTTP、事务内存储类别和issuer临时映射。C2T原日志与摘要逐条对应，本轮没有编译错/panic/超时计刀。中间C2F读数也原样保留，不混作新源读数。

- checkpoint2-policy-temporary：rc0，{'pass_all': 51, 'pass_top': 45}，SKIP []。
- checkpoint2-http-login-temporary：rc0，{'pass_all': 627, 'pass_top': 333}，SKIP []。
- checkpoint2-wiring-temporary：rc0，{'pass_all': 103, 'pass_top': 68}，SKIP []。
- strict：rc0，{}，SKIP []。

本轮源码仍只在检查点二功能范围；旧源回退配置夹具与完整canonical/m8五轮/全PG包/race/浏览器全量仍待最终段。
