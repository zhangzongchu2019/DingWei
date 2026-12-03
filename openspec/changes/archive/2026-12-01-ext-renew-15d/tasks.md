# Tasks
- [x] T-01 回执、读取r69/补228，代码定因与存量恢复选项先报。 【r691b完成证据：docs/reviews/ext-renew-15d-20261201/REPORT.md @ 0c0bc80e42c2be59bdb054e98dbddafc5a3dee19 】
- [x] T-02 十五天常量、成功鉴权续组与一小时持久节流，禁止自动重开。 【r691b完成证据：docs/reviews/ext-renew-15d-20261201/REPORT.md @ 0c0bc80e42c2be59bdb054e98dbddafc5a3dee19 】
- [x] T-03 真PG边界/并发写计数、内部发送、消息独立性、真实MCP/REST轮询。 【r691b完成证据：docs/reviews/ext-renew-15d-20261201/REPORT.md @ 0c0bc80e42c2be59bdb054e98dbddafc5a3dee19 】
- [x] T-04 固定SOURCE相关整包PG strict、run-build-tests、OpenSpec strict与撤修。 【r691b完成证据：docs/reviews/ext-renew-15d-20261201/REPORT.md @ 0c0bc80e42c2be59bdb054e98dbddafc5a3dee19 】
- [x] T-05 报告/原始证据、普通push核tip/tree/lsremote及send.py交件，等独立复核。 【r691b完成证据：docs/reviews/ext-renew-15d-20261201/REPORT.md @ 0c0bc80e42c2be59bdb054e98dbddafc5a3dee19 】

## 交接记录
2026-12-01，coder56solzzc，基03884457：P0已插队，代码定因及R1～R3选项已先发组长（request coder56-ext-renew-15d-diagnosis-20261201，local_queued不是送达证明）。开发PG十五天/并发19鉴权各1UPDATE与MCP/REST四格绿。现场UNKNOWN、不自动重开、不部署。下一步固定SOURCE跑整门及有效撤修。

2026-12-01，coder56solzzc，SOURCE31830300：首轮PG整包两处既有夹具同时到token/group15天，先返回TokenExpired，原断言要求GroupDissolved。隔离夹具只延长token使组边界独立，拒绝/去重/错误断言不变，trial全绿；补r69 routing开启的鉴权续组/内部发送、真实MCP/REST及鉴权失败原子回滚。生产文件零改，原门保留原工作树继续记录，新工作树固定新SOURCE重新全门。


## r691b 结项交接（2026-12-01）

coder56solzzc；发布基 acc84f98cf1f871acfc36e48196573d6d8ef9a0f。完成：逐项复核，已勾项所附Git坐标可cat-file读取。阻塞/保留：全部任务有证据，进入文档归档；不是新一次发布或现场验收。下一步：运行文档归档门，主干快进与镜像由组长执行。
