# Context

首次能力基线：旧调度脚本未恢复。业主明确自行重建调度信息，因此部署 tasks.empty.json，不从历史记录自动导入任务。

代码 tools/timer-scheduler/scheduler.py；配置示例 tasks.example.json；测试 tests/test_scheduler.py。Python 3.10+ 标准库，Linux 独占锁；transport 指定本席 Python、send.py 和 Unix socket 的绝对路径，不包含凭据。
