# 实施位置与复核边界

基线5248e813，作者全门源dba709f47，交件后待qwen独立复核，未部署。实现合同见docs/design/LIVE-TARGETS-IMPLEMENTATION.md；完整原始门和首次失败见docs/reviews/live-targets-final/REPORT.md及各检查点。

- PG0117：internal/store/migrate/migrations/0117_live_consent_targets.sql；internal/consenttargets/{store,seed,admin,issuance}.go。只新增政策/成员/审计，不写dedup拥有的数据，不增加依赖。
- 管理：identity/httpapi/consent_targets.go，GET/PUT /api/console/platform/consent-targets/{tenant}；人类cookie、拒Authorization、active platform_admin与事务重核；m8/console_auth.go平台管理tab与m8/newplat_console.go可信租户元数据。
- OAuth：feishulogin/live_targets.go与connect/handler/types/defaults；状态带稳定ID/tenant/revision。extwire/issuer.go传递服务端绑定，extseat/service.go末端GuardTx；mcpgw/oauth.go只对新政策存储故障返回503 temporarily_unavailable。详见全件报告状态码表。
- 装配：cmd/workpulse/newplat.go与r53_extseat.go；旧DW_MCP_CONSENT_TARGETS_JSON仅幂等seed。上限64是常量，不新增容量env。未初始化手工流程保留；显式空策略保留原已批准无目标路径。
- 浏览器：view-service/console-live-targets-regression.js登记tools/run-browser-regressions.py；新管理套件用实际HTML、HTTP依赖为桩；跨Hub为独立handlers/PG连接/状态库，非两台部署节点。
- 回退：docs/runbooks/LIVE-TARGETS-ROLLBACK.md，tools/live-targets/run-old-source-rollback.py；不删0117/旧审计、不恢复旧库。旧源生产代码测试进程非正式release exe。空列表旧手工反例须按手册阻断。
- 测试：普通dev、Go1.22.2、锁定Python3.12.3、真实隔离PG strict、DW_DESKTOP_INTEGRATION_PYTHON；源码与环境绑定在evidence。实际PG SELECT version为18.3。短TMPDIR为数据盘真实目录/data/lt56、不经过符号链接，仅本地测试环境，不是产品配置。

下一步由r63集成人在r62发布线重核0115/0116/0117与版本位；真实dedup实现组合（0116为预留，09cabc5d未含该SQL）须保持GuardTx在去重/撤销之后、外层提交之前，并重新验证失败时旧令牌不撤销。
