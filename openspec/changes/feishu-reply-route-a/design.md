## 冻结设计
以 6b233430 的 DESIGN.md 为准。PG 为唯一账本；SQLite 仅持久内部引用及不可逆 guard_required。写连接锁先于 PG 准入事务，提交后释放 PG 锁再执行有界单次物理写；撤权事务不得持有 PG 锁等待连接锁。

## 实施补充
N-1：入站 PG 决策已落、SQLite 明确失败时保持原 operation pending；同 operation 重试仅按冻结目标读回／补入，不重新走路由。已 accepted 而 SQLite 明确不存在视为状态损坏，拒绝自动重投。
N-2：fence 容量生产 1000000；构造参数仅给测试缩小容量，不设线上降保护环境变量。
N-3：双库同时恢复启用前快照会丢失启用证据，不能自动判断安全；降级必须外部冻结并恢复 fence 证据。
N-4：HMAC 统一规范化最终实际载荷，准入锁排序及撤权并发属于复核必查。

## 状态
outbound prepared→sending→sent／unknown，sending 不回到 prepared；同 attempt 回填 sent，未知不自动再发。reply operation pending→accepted／unconfirmed／rejected，唯一键不含可变目标与 epoch。新增状态与接口由 FR1-001、004、005、006、008 覆盖。

## 实施中的安全细化
原始凭据摘要与 stable ID 一起捕获，AMR 和 reply-to-origin 都携带；不存凭据原文。实际连接写锁内权限提交后再次核当前连接及到期时间，避免 PG 等待期间重连越过旧代栅栏。
维护经 Hub owned 生命周期登记并在关闭库前收齐，独立于捕获／粘滞开关。PG guard_state 增加不清理的 last_observed_at：按锁取得后读时钟并前移；回拨使新准入、入站决定与清理拒绝，避免清理后因回拨重放过期事件（FR1-008）。锁序为 guard 时间观察独立提交，再 owner→Agent 短权限事务；维护从 guard→operation→intent，禁止反向持锁等待连接。

## 双库检查点恢复
维护按 SQLite 既有非终态 FR1 投递分页（每次最多200，ID游标轮转）核 PG operation；只在原入站消息、渠道、principal、parent 与冻结 HMAC、delivery ID 全相符时补 PG 接受状态并唤醒同一条投递。PG accepted 但调用方未获回执时也唤醒原 SQLite 行，不重入路由。没有 SQLite 投递的 pending 保持待确认，不由维护生成新正文或新 target。所有恢复均受有界上下文并加入 Hub owned 生命周期（FR1-005／008）。
