# Tasks

- [x] T-01 回执、读取基线、定位两个变量及CLI启动时序。 【r691b完成证据：docs/reviews/selfhost-send-sock-review-20261201/REWORK-REVIEW-20261201.md @ b05c2d95454ad6d22304ffef90ebf593836d8bc5 】
- [x] T-02 双变量导出、tmux显式环境、本席私有发现与明确失败。 【r691b完成证据：docs/reviews/selfhost-send-sock-review-20261201/REWORK-REVIEW-20261201.md @ b05c2d95454ad6d22304ffef90ebf593836d8bc5 】
- [x] T-03 双布局真进程回归、陈旧/跨席/权限/歧义保护及业务撤修。 【r691b完成证据：docs/reviews/selfhost-send-sock-review-20261201/REWORK-REVIEW-20261201.md @ b05c2d95454ad6d22304ffef90ebf593836d8bc5 】
- [x] T-04 固定SOURCE完整run-build-tests两profile、OpenSpec strict、证据。 【r691b完成证据：docs/reviews/selfhost-send-sock-review-20261201/REWORK-REVIEW-20261201.md @ b05c2d95454ad6d22304ffef90ebf593836d8bc5 】
- [x] T-05 报告、普通push核tip/tree/lsremote、send.py交件，等独立复核。 【r691b完成证据：docs/reviews/selfhost-send-sock-review-20261201/REWORK-REVIEW-20261201.md @ b05c2d95454ad6d22304ffef90ebf593836d8bc5 】

- [x] T-06 复核返工：独立席位/path绑定与绑定后inode发布、同UID双helper真回归。 【r691b完成证据：docs/reviews/selfhost-send-sock-review-20261201/REWORK-REVIEW-20261201.md @ b05c2d95454ad6d22304ffef90ebf593836d8bc5 】
- [x] T-07 旧候选反例、撤修业务红、固定SOURCE两profile完整门、追加交件。 【r691b完成证据：docs/reviews/selfhost-send-sock-review-20261201/REWORK-REVIEW-20261201.md @ b05c2d95454ad6d22304ffef90ebf593836d8bc5 】

## 交接记录
2026-12-01，coder56solzzc：开发态双布局各3模式成功，专项及环境门11例绿；原初版强停WS的夹具关闭日志保留，后版只忽略正常fixture teardown的ConnectionClosed。未部署。下一步固定源码、同探针基线/撤修与完整门。

2026-12-01，coder56solzzc，SOURCE1ca7818a：双布局真实进程、同测试基线2业务红、8刀业务红与还原11绿、完整两profile/strict绿；报告证据齐。T05本地准备完成，实际push/lsremote/send.py状态记私有交接，不伪造独立验收。下一步docs-only普通push并交件，不部署。

2026-12-01，coder56solzzc，基3e0e4d4d：收到同UID错席阻断，已补身份/path/inode与真实双helper回归，开发专项13绿。首次专项命令误写环境检查模块名而ImportError，未计业务红，日志保留。下一步固定SOURCE与完整门。

2026-12-01，coder56solzzc，18767e37首轮完整门rc1：两profile同为心跳持久IPC精简配置缺session_name导致发布回调异常。修为缺席位时只禁用发现发布（明确OSError），不阻断既有IPC启动；不改心跳测试断言。原失败保留，下一步新SOURCE重跑全部门。


## r691b 结项交接（2026-12-01）

coder56solzzc；发布基 acc84f98cf1f871acfc36e48196573d6d8ef9a0f。完成：逐项复核，已勾项所附Git坐标可cat-file读取。阻塞/保留：全部任务有证据，进入文档归档；不是新一次发布或现场验收。下一步：运行文档归档门，主干快进与镜像由组长执行。
首轮REPORT为FAIL，最终结论取REWORK-REVIEW-20261201.md的PASS；测试是隔离真进程/合成Hub契约，非Mac或真实Docker现场验收。
