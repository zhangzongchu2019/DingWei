# identity 整包间歇红＝慢宿主负载敏感（R31 admin PG 并发用例，与本改无关）

本批 identity 改动仅 feishu_inbound_media.go/.sql（绑定存储）＋对应测试；未触 admin agent 代码。

整包两次运行各间歇红一个 R31 admin PG 并发/事务用例（admin_agents_tx_test.go），均为 context deadline exceeded：
- 首轮：TestR31AdminAgentPGNodeProjectionFailureRollsBackAudit（admin_agents_tx_test.go:84）。
- 复跑：TestR31AdminAgentPGConcurrentRevokeFirst（admin_agents_tx_test.go:157）。
- 第三跑：TestR31AdminAgentPGConcurrentRevokeListFirst（637.015s 整包）。

隔离单跑均绿（官方 Go 1.22.2，PG strict，同环境）：
- TestR31AdminAgentPGNodeProjectionFailureRollsBackAudit 单跑：ok 15.130s。
- TestR31AdminAgentPGConcurrentRevokeFirst 单跑：ok 4.216s。
- TestR31AdminAgentPGConcurrentRevokeListFirst 单跑：ok 14.302s。

这些用例用 pg_blocking_pids/pg_stat_activity＋goroutine＋row lock，依赖精确 PG 锁时序；慢宿主整包负载下偶发 context 超时。三跑各红一个不同的 R31 admin 并发用例、隔离单跑均绿，证为负载敏感flake簇而非确定回归。绑定表批 identity 整包曾 939.233s 绿（同基线含 0125），证其可整包绿。本批 feishu 绑定用例（TestMediaBinding*）在三跑整包内全绿。三跑日志 identity-first.log／identity-rerun.log／identity-3.log。本批未改 admin agent 任何代码（git diff 可核：仅 feishu_inbound_media.go/.sql＋测试）。
