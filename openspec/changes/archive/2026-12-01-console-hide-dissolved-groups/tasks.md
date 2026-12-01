# 任务

- [x] T-01 核固定派单、裁定、基线渲染与已有管理历史入口。 【r691b完成证据：docs/reviews/console-hide-dissolved-groups-20261130/REPORT.md @ 8a2742b6aa57b06d2280e6be5fa016e5ae983a75 】
- [x] T-02 新增双引擎浏览器回归，旧产品确认业务红。 【r691b完成证据：docs/reviews/console-hide-dissolved-groups-20261130/REPORT.md @ 8a2742b6aa57b06d2280e6be5fa016e5ae983a75 】
- [x] T-03 实现左栏显示过滤，验证有效/失效/边界及邻页稳定。 【r691b完成证据：docs/reviews/console-hide-dissolved-groups-20261130/REPORT.md @ 8a2742b6aa57b06d2280e6be5fa016e5ae983a75 】
- [x] T-04 撤去解散/到期保护分别业务红，恢复后双引擎绿。 【r691b完成证据：docs/reviews/console-hide-dissolved-groups-20261130/REPORT.md @ 8a2742b6aa57b06d2280e6be5fa016e5ae983a75 】
- [x] T-05 跑完整run-build-tests、m8整包PG strict、全量浏览器runner及OpenSpec strict，原始日志落件。 【r691b完成证据：docs/reviews/console-hide-dissolved-groups-20261130/REPORT.md @ 8a2742b6aa57b06d2280e6be5fa016e5ae983a75 】
- [x] T-06 核源码范围/校验值，普通推送、核ls-remote并向组长交件。 【r691b完成证据：docs/reviews/console-hide-dissolved-groups-20261130/REPORT.md @ 8a2742b6aa57b06d2280e6be5fa016e5ae983a75 】

## 交接记录

2026-11-30，coder56solzzc，基线3ee430cf：已核裁定与菜单/管理表分离现状；无阻塞；下一步先写真实浏览器回归并验证旧产品红。本单不部署，其他冻结分支不动。

2026-11-30，coder56solzzc：旧产品双引擎HG01业务红；补齐懒创建管理工作区夹具后，候选两引擎各5格通过。产品仅新增左栏纯过滤。首次夹具0行失败原始记录保留，不算产品失败。下一步撤修矩阵及固定源码整门。

2026-11-30，coder56solzzc，固定产品7c8858fa：两引擎各5格与3刀均验证，完整canonical、m8整包PG strict（对3ee SKIP双向差集0）、全量76套browser及strict72/0通过；无阻塞。仅文档/证据收口后普通推送并回报坐标；不部署。

2026-11-30T08:25:34Z，coder56solzzc：已核全部门、76项完整receipt、SOURCE字节和证据校验；候选报告收口，普通推送与发信紧随本次提交执行。最终tip/ls-remote以交件信为准，待组长独立复核，不部署。


## r691b 结项交接（2026-12-01）

coder56solzzc；发布基 acc84f98cf1f871acfc36e48196573d6d8ef9a0f。完成：逐项复核，已勾项所附Git坐标可cat-file读取。阻塞/保留：全部任务有证据，进入文档归档；不是新一次发布或现场验收。下一步：运行文档归档门，主干快进与镜像由组长执行。
