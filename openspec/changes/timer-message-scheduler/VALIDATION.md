# 验证记录

- 源码：460d7cf1b95e53f307da6947c6d8f725ce870738。
- 本地与独立复核均15/15通过，包括实际send.py到本地Unix IPC替身的完整调用。
- TM-001至TM-004及pending恢复、停止信号共6组变异，baseline=0、mutation=1，均红在对应业务断言。
- 配置transport=null、schedule=[]和非字符串时间均明确ValueError，daemon暂停调度。
- 目标环境空配置validate通过，tasks=0。容器已启动，state=running、restarts=0；状态查询为空，未发送消息。
- OpenSpec strict通过。
- 测试没有向真实Agent发送消息；历史调度不导入，由业主自行配置。

测试命令：`python3 -m unittest discover -s tools/timer-scheduler/tests -v`。

原始日志保存在timer-verification-20261222，配置、正文和运行数据库不进入源码仓库。

- 完整构建门与独立完整构建门均 rc=0；双 profile 各1714/1714，最终 BUILD_TESTS_OK helper_profiles=2 python=27 shell=2。
