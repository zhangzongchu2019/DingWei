# L05a 被动内核设计

L05A-001～005只约束本地可信装配接口，不授权外部HTTP调用；L04/P2f的原scope、规则屏障与terminal_view/audience装配未完成前不接真实运行路径。InputLedger只存epoch内的正文摘要与prepared/unknown/applied，旧缓存淘汰只允许已应用行，容量满明确拒绝。异常信息固定化，不回显正文。

LiteTerminalInput引用adapter.injection_safety和adapter.write_lock本身。连接轮换持写锁；控制处理只持原协调器condition，使探测期间迟到active仍能撤销fast grant。人工写声明在共享锁/condition内线性化，实际I/O用已捕获的旧写者，连接替换须等同一写锁；断线后的已声明I/O保持unknown，不把旧输入迁往新写者。原投递路径不改，仍由CLIAdapter.inject_text完成prepare/probe/claim/write/finish。

本地回执字段为epoch、input_seq、state、applied_seq、reason，均无正文/异常/凭据。state闭集沿用摘要账本prepared/unknown/applied，并增加deferred、not_ready、stale_epoch、invalid_input、conflict、out_of_order、stale_seq、receipt_limit、binding_changed、raw_mode_disabled、raw_policy_pending；这些不是新增Hub协议状态或delivery_ack状态。未绑定/旧epoch回执不能标注为新epoch成功。控制序号缺口只在完整view_state快照上容许跳进；非快照缺口失联，避免丢了active却误走fast grant。新绑定保守view_active，首个真实快照决定活动状态。

raw-key默认关闭；裁定A已到，显式开启用≤4096字节/≤2s独立截止。结果为applied/not_applied/unknown，固定C1文案见L05A-007；未写原文到期清除，已声明写保守unknown，晚返回不覆盖。未确认结果保留到显式ack，槽满拒绝接纳。非阻塞flush由未来finish/有界轮询触发，定时器只结算不写。手动恢复只接新seq，unknown须新绑定。完整终端帧源、输入轮询、Console SSE、生产权限与UI待后续片，测试假写者不能替代真实CLI/WAN验收。

裁定附注：docs/design/ext-helper-lite/L05-RAW-TIMEOUT-ADDENDUM.md；InputLedger新增独立settled推进以允许未应用之后显式新seq，applied_seq仍不跨未应用/未知。DOM/raw前缀进入摘要避免模式切换。
