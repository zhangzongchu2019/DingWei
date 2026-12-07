# L03 外部Console上下文

组长已核收L02 4f836b66/SOURCE47ef8d02并授权续L03；L01/L02独立复核合并交qwen，反馈只追加。读取extseat-lifetime、ext-helper-lite实施计划/context/spec与冻结33775b52§10.1；父4f836b667bb65dc1780a551565ea811c10b4d79c。main复核仍1d5941bc，待r71结项快进再追加merge。

报号申请0126已发送（request_id 0ed74977c768），等待组长确认，不创建迁移或写SQL。已知0125为qwen图片首片；本片只新增np_extconsole_session并按现有迁移账本追加，不改旧DDL/digest。

现有console_login在Onboarding非空时先走N3；N3会投影np_user，不能让外部会话借用。复用feishulogin.OAuthClient及ResolvePrincipal的服务端身份/同租户证明，独立受限会话不调用席位令牌签发或内部用户投影。现有extseat支持无AG路由身份；有AG时现核有效性/代次，无AG时显式代次0，不伪造AG。

当前可推进非SQL的服务合同、OAuth状态/浏览器绑定与守卫；SQL及PG实现等报号确认。真实飞书、新凭据、系统依赖、注册生产回调、部署均不在当前执行范围；测试只用本地假OAuth和隔离PG。后续帧/输入为L05，不用L03身份门冒称真实View闭环。

组长随后明确确认0126归lite L03，文件0126_extconsole_session.sql；远端全分支核无占用，下一号0127。资源门解除，可以写SQL。交件附DDL原文、仅新表无旧表改动、TTL/撤销语义、账本更新及PG strict完整包。

SOURCE 6a28dbda97cf34c3a2333f0e03be37775c4452d9已追加合并r71结项main c3423c47，完整门与原始红项见docs/reviews/lite-helper-l03-20261204/REPORT.md。0126明确确认且只增新表。执行环境为本席隔离scratch及既有PG18.3/OpenSpec1.16.0/锁定Python/Playwright，不安装依赖；未做真实飞书/旧Hub HTTP服务启动/后续片或部署。

2026-12-04 O-EXT-CAP-OUTAGE-FIXTURE-RACE：原两边日志仍位于本change报告evidence/race-existing-fixture-*.log.gz固定8afe；命名与独立修复分支/证据坐标见docs/reviews/lite-helper-l03-20261204/OUTAGE-FIXTURE-RACE-RULING.md。产品SOURCE、DDL、测试与原native门均不变。

## L03-007（2026-12-05）

组长新增条件注册要求，参照KB B4-R2 58a1c3d7e；代码仍在m8/external_console_auth.go、cmd/workpulse/r53_extseat.go。新增完整真实注册表对照cmd/workpulse/lite_ext_routes_test.go及testdata/lite_ext_routes_main_c3423c47.json（旧195/N3 222，固定main c3423c47真实注册器提取），m8组件缺失测试external_console_routes_test.go。完整默认关闭行为以零注册与整表相同替代旧handler404口径；直接调用防御保留。
