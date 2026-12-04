# r71 上下文

基1d5941bc690182d7c54250833e665229f9614cb5（main远端核同值）。冻结分支/源坐标见docs/reviews/r71-integration-20261203/PRECHECK.md，trial/actual JSON；发布源后固定，证据尾提交仅docs/openspec。

入口：build.sh内置scripts/run-build-tests.sh；internal/m8、internal/store、cmd/workpulse，联系人内部identity/feishu与version包。helper双profile，tools/run-browser-regressions.py全量SUITES，package_release.py从Git白名单制包并复验。

环境：Go官方1.22.2、Node22、锁Python；TOOLCHAIN.txt钉真实可执行件/摘要。allowlist剥SH_与DINGWEI_，显式隔离HOME/WP/短TMPDIR，普通UID；临时PG通过缓存包装器、无生产DSN。浏览器WebKit可用wrapper与TLS依赖原样进receipt，缺环境不能当Chromium成功。

无凭据/新外部组件，无部署/main权限；R71优先，P2bc在5719f3bc在办检查点暂停，P2a冻结70a不动。

PWA交互修复入口：internal/m8/console_pwa.go addConsolePWAMetadata；常驻真实模板回归TestConsolePWARealConsoleControlsStayInToolbar；浏览器view-service/console-pwa-layout-regression.js。老0d证据在外部私有/tmp/r71-integration-evidence-20261203，最终随新SOURCE交件入Git；不把老版已绿门冒充新SOURCE。
