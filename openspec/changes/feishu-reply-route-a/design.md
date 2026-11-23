## 冻结设计
以 6b233430 的 DESIGN.md 为准。PG 为唯一账本；SQLite 仅持久内部引用及不可逆 guard_required。写连接锁先于 PG 准入事务，提交后释放 PG 锁再执行有界单次物理写；撤权事务不得持有 PG 锁等待连接锁。

## 实施补充
N-1：入站 PG 决策已落、SQLite 明确失败时保持原 operation pending；同 operation 重试仅按冻结目标读回／补入，不重新走路由。已 accepted 而 SQLite 明确不存在视为状态损坏，拒绝自动重投。
N-2：fence 容量生产 1000000；构造参数仅给测试缩小容量，不设线上降保护环境变量。
N-3：双库同时恢复启用前快照会丢失启用证据，不能自动判断安全；降级必须外部冻结并恢复 fence 证据。
N-4：HMAC 统一规范化最终实际载荷，准入锁排序及撤权并发属于复核必查。

## 状态
outbound prepared→sending→sent／unknown，sending 不回到 prepared；同 attempt 回填 sent，未知不自动再发。reply operation pending→accepted／unconfirmed／rejected，唯一键不含可变目标与 epoch。新增状态与接口由 FR1-001、004、005、006、008 覆盖。
