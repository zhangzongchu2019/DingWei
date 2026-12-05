# P2d-a 撤修刀

SOURCE：`ad42ac66d29dfe4e6cda1b218bbac47be2615026`。在独立 detached worktree 逐把修改、逐把恢复；每把均要求非零退出且日志含指定业务断言，不把编译错当业务红。

| 刀 | 撤修内容 | 必须命中的业务断言 | rc |
| --- | --- | --- | --- |
| M1-queue-id-order | Claim 同刻 ID 次序反向 | `QUEUE_POSITION` | 1 |
| M2-raw-terminal-reason | 公共终态原因改为原始 lastError | `P2D_STATE_PHASE_SEPARATION` | 1 |
| M3-remote-overwrite | 远端状态直接覆盖本地受理 outcome | `P2D_REMOTE_CANNOT_OVERWRITE_LOCAL` | 1 |
| M5-no-state-presentation | 去掉 CLI 状态展示 | `P2D_BACKLOG_STATE_PRESENTATION` | 1 |
| M7-sender-auth-bypass | 去掉原 sender 地址归属检查 | `other sender can inspect delivery` | 1 |

原始日志逐刀保存。M3 同时证明远端伪造成 definitive_failure 也不能改写本地 accepted；M7 恢复越权可见时既有 ACL 测试业务红。
