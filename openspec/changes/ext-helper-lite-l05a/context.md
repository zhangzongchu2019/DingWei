# 代码与工具

父检查点1f0f9be3，冻结设计33775b52 §9.1.3/10.2，组长核准L05a期限2026-12-07T18:00Z。拟新增tools/sessionhelper/sessionhelper/lite_terminal.py与tests/test_lite_terminal.py，登记scripts/helper-test-files.txt。原InjectionCoordinator、CLIAdapter不改公共行为。测试复用官方Go1.22.2/locked Python3.12.3，隔离HOME/TMPDIR/GOCACHE，GOMAXPROCS=2；系统包/真实凭据/外部服务仍先停报。
