# P2b/P2c 设计工作稿

基70a8baf4；本稿为在办输入，不是完成实现或已通过复核。

## S-HELPER-PROGRESS-CLOSE扩围（2026-12-03）

main1d5941bc仍有两条settle提前返回及app未知路径漏progress。只在既有未知事务完成后补尽力观察，不改ACK SQL、原生证据门或重放原则；原生processed早返回补terminal观察。构造旧库存量时不把legacy processed等同模型完成。

helper的progress/status与P2a local_pending共用生命周期/观察阶段投影：原生admitted/processed证据优先，admission_unknown排除待交付、另计结果不明。读投影不改inbox或ACK。现有单表观察行可保留历史；v2明细只列计入当前unknown计数的ID闭集，避免误用历史非计数unknown扣减当前数。

观测兼容：既有X-DW-Inbox-Progress=inbox-progress/v1保留；新增X-DW-Inbox-Projection=inbox-projection/v1，helper仅在该头存在时发schema=inbox-progress/v2，控制信封类型仍为inbox_progress_v1。旧Hub无新头即v1回退，旧helper忽略新头；不改业务ACK版本。公共aggregate不暴露ID、正文或新权限。

Hub只复用当前认证连接的规范turn_completed与已获权历史页，不新增历史扫描或查单/租约I/O。每连接最多4096个完成ID、只对v2当前计数闭集匹配做显示排除，重复不重复扣；256ID明细不能覆盖当前unknown时保守未知，不编造精确数。源连接/Agent替换不能借旧席完成事实影响新席。既有归档扣减与完成扣减取ID并集，不能双扣。

公共加性projection_seq标识同helper采样下新观察到的显示细化；View仍验证原连接/实例/采样单调。相同采样接受更高projection_seq时用原deadline与新deadline最小值，不因查询或显示细化延长新鲜期。状态栏分别显示真实未交付数与“结果不明N条”；旧Hub无projection_seq按0，保持原采样规则。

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

## 实施段一（核心已写，尚非交件）

取消单席与全局sweep的transport时间/次数终止；capability_pending必须等真实协商，否定协商仍保留unsupported原子终止。FailSessionDeliveryRetryable保留旧签名，maxFailed不再决定终止；failed_count饱和不溢出，退避仍封顶。尚未写入前的ACKv2 queue_full改queued/15秒，重复ACK不刷新期限；确认帧与原代际不改，历史dead不复活。旧helper未类型化failed不作为永久证明，Hub现有当前身份/授权/子席守卫继续负责确定不可达。

保留N-1c/N6原有session_unavailable的确证非提交拒绝：它由明确绑定/原生拒绝落本地failed，不能把已落账失败原ID直接重新模型提交。不是时间/次数上限，仍按原事务通知；一般网络/入场不确定继续unknown不重放。此处不是新做helper requeue/generation协议。

应用SQLite原字段可表达全部核心转换；本段不新增PG或SQLite迁移，不改版本。旧transport失败码只读追溯，不再自动产生相应dead或新回溯通知。已提交的旧notice outbox仍可继续递送，不代表原文自动重发。

## 实施段二（未冻结）

DBP-004 新增可选 repository 的元数据 keyset 扫描与终态事务：独立维护每页100件、每轮5秒，不读取正文。真实身份缺失、原目标绑定变化、确证撤权可终止；身份库临时错误、空结果不作证据。事务再次核对原身份与未收件阶段，真实 queued ACK 已先到则不覆盖。缺少历史不可变目标ID的旧行不猜新身份。通知失败整体回滚。实际物理发送也核当前身份授权。

sticky 的投递前守卫保留既有拒绝逻辑，同时把存储异常与确证撤权分离：临时错误只延后原件，不写 r14_target_unavailable；接单前 bool 包装仍不放行未知授权。业务规格/协调任务自身有效期与授权合同不变，不能宣称本单删除了业务期限。

## 整包发现及修正：复核重入身份锁

31116661 的第一次 m8 整包停于既有 TestR8HTTPRealReliableReviewAndHumanOnlyFinalize；仅对本席该测试进程发 SIGQUIT 取栈，原始日志保留，不能算通过。原因是 sendSpecAgentRequest 在 WithOwnedAgentAuthorization 持锁回调内同步 drain，新增 GetAgent 再入相同 MemStore 锁。沿用现有 PM/coordinate 的延后唤醒方式，凡带 Hub 内部 durableTargetIdentityContextKey 的业务派发统一延后10ms唤醒；背景 drain 从头重核当前身份，绝不跳过鉴权、放宽校验或把线上 metadata 当锁凭据。不为普通查单/积压增加等待，也不改变 ACK 协议。后续以新 SOURCE 重跑目标格与整包。

## 旧协议不可重试失败的保守边界

实核 app.py 的 CLI 模式会在重复 failed 且 is_idle 时允许 retry_failed；因此把旧协议任意 retryable=false 统一重排过宽，不能由无原生证据推断从未提交。修正为 legacy_admission_unknown：原ID保存admission_unknown，原ACK协议/代际不变，不伪造V2/received/model证据，不自动Claim/Release/Retry；晚到busy/delivered/failed不能解除未知，晚到真实legacy processed/injected只转原有transport-only legacy_received。明确retryable=true和未保存前queue_full仍续投。SQL守卫原子阻止对V2或终态的回退；独立通知故障与未知状态不混为永久失败。需要人工核对或真实后续回执，不能宣称旧协议已提供exactly-once执行。

维护预算表述精确为每轮5秒context传给依赖；Store若不响应context（例如阻塞于互斥锁）不承诺强杀调用。每Hub TryLock避免维护并发。生产PG的QueryContext使用该超时；不把本地MemStore锁可抢占作为承诺。
