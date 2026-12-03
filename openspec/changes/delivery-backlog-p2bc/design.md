# P2b/P2c 设计工作稿

基70a8baf4；本稿为在办输入，不是完成实现或已通过复核。

## 已核实

1. SQLite.ExpireSessionDeliveries按30分钟或attempts>=12写dead并原子发失败通知；Resolve/ExpireCapabilityPending同样有30分钟上限。传输lease本身只是ClaimSessionDelivery的next_attempt_at，正常到期重投与上述永久终止不同，不得一起删除。
2. FailSessionDeliveryRetryable按maxFailed写dead并发retry_exhausted通知；指数退避需保留且有封顶，计数保留诊断用途，不能以清零伪装无限重试。
3. ApplySessionDeliveryACK的queue_full仅在ACKv2显式协商、未持久received、无injected证据时接受；现为终态并通知。helper OverflowError分支在DeliveryInbox.accept抛出后发回此ACK，未创建inbox行。新重排必须保留这一先决条件，已queued/injected后的迟到queue_full不准回退。
4. ACKv2 session_unavailable不等同队列满。helper inbox_lifecycle.record_rejected已写本地failed；driver模式duplicate不带retry_failed，旧ACK链仍可重放。同ID直接重排将再次得到原失败，不是续投成功。不得盲目提升generation或重新turn/start。
5. Hub真实drain另有子席世代、sticky权限、spec/coordinate业务请求有效性校验；查库错误与确证撤销必须区分，不能为持久等待放松守卫。

## 实施顺序

先固定基线红格；逐个拆除三类transport终止而不触碰已入场状态；核queue_full/迟到ACK与failure notice事务；重启、断线、多次失败后续投；再实核永久不可达原因映射、存量盘点及回退。新状态/错误码/接口若必要先更新规格，未定不先加。已有原始session_delivery与helper账本能承接时不新增schema。

## 保护边界

不改变P2a关键路径零等待；不把未知模型入场解释为未执行；不复活旧dead/cancelled/processed/legacy_received；不为同名重建目标换不可变Agent ID；不扩当前授权或目标会话；不把原业务合同期限误当transport TTL。任何新“永久不可达”判断必须能给可信证据、事务通知和撤修反例。
