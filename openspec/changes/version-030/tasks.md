# 任务

- [x] T-01 按裁定修改八处版本钉值、自动升级资格与 WS 显式兼容表。
- [x] T-02 增加 Hub 排序／offer、helper 自升级、Console JS 与 WS 边界测试。
- [x] T-03 每条新增判据执行撤修刀并红在 VERSION030 具名业务断言。
- [x] T-04 跑改动包与反查依赖整包 PG strict、run-build-tests、双引擎全量浏览器、OpenSpec strict。
- [x] T-05 交件报告记录 enforce／warn 代码与 deploy 事实、门读数、SOURCE 和证据坐标。

## 交接记录

2026-12-06 k31t2075：基 r72 SOURCE a73d2715c010f4ae8b0df18314b7e9773056bfa1 新开实施分支。完成：产品、钉值和精确边界测试已写，helper 侧无 Hub 版本门，代码默认 warn 且 deploy 无 enforce 覆盖。阻塞：无。下一步：定向测试与撤修刀，再跑完整指定门。

2026-12-06 k31t2075：六把撤修刀均 rc1 且红在 VERSION030 具名断言；Go 九包反查依赖 PG strict rc0（3033 PASS／44 具名 SKIP）；run-build-tests rc0（Claude／Codex 各 1619）；OpenSpec strict 106/106。全量浏览器实际执行 108 套，102 套 rc0；feishu_contacts、Safari UX 双引擎、renderer_delivery_status 与 r72 基线同签名非零，feishu_account 与 console_specs_browser 单套补跑转绿，aggregate_rc=2 如实保留。console_helper_update 及 VERSION030 新格绿。证据与归属见 docs/reviews/version-030-20261206/；不推 main、不部署，交独立复核。
