# version-030 上下文

读取基线：openspec/specs/helper-release-order/context.md、spec.md 与 helper-offer-idempotence 规格；进行中变更未对本次版本兼容表作冲突修改。

实现位置：internal/m8/hub.go、console_helper_updates.go、helper_update.go 既有比较器、internal/m8/console_helper_updates.js、tools/sessionhelper/sessionhelper/self_update.py 既有数值比较器、internal/version 与三处同号钉值。

官方工具链 go1.22.2；Go 门使用 GOMAXPROCS=2、PG strict、短 TMPDIR。浏览器由 tools/run-browser-regressions.py 双引擎总门执行；build 使用隔离 venv、env -i。无迁移、无新依赖、无外部服务或现网动作。
