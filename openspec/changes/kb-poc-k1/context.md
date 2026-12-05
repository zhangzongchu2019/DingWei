# 上下文

先读 openspec/specs/knowledge-base-poc/context.md、spec.md，再读本change。旧知识库设计读序见冻结 2e8f6561 的 knowledge-base/context.md/spec.md；本单不修改该分支。

代码：internal/kbpoc/{doc,policy,interfaces,policy_test}.go；工具 tools/kb-poc/README.md、test-policy-mutations.py。对齐/里程碑 docs/design/KB-POC-KICKOFF-20261126.md；证据 docs/reviews/kb-poc-kickoff-20261126/。

环境：普通UID、Go1.22.2、Python lock venv、Node22+/OpenSpec1.16.0，隔离HOME/短TMPDIR/PG strict。当前骨架无I/O/网络/服务接线，后续Git reader只接隔离本机bare克隆。旧datad只作代码与回归对照，不启动其无授权query/ingest演示。


续做实现读序：tools/kb-poc/README.md、internal/kbpoc/local_git.go、metadata.go、generation.go及对应正式测试；命令入口tools/kb-poc/cmd，合成演示run-sandbox.py，实际四ref仅inventory-local.py，datad专用临时PG门run-datad-pg.py。D-K1-01已批准；原“无I/O/无具体实现”为开工历史。现有生产包仍零变更，独立复核另列T-09。
