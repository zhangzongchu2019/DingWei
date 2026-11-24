# 上下文

基线 Hub 为 `81b52f2fb157d4f76a69bdecb5cf23532981f2b9` / 0.2.3.44。新路由接在 `cmd/workpulse/console_routes.go`；Console 登录与主页面分别位于 `internal/m8/console_login_newplat.go`、`internal/m8/console_auth.go`。当前登录及主页面设置 `Cache-Control: no-store`，认证仍由现有 middleware 完成。共享 JS/PNG/HTML 静态资源采用 Go embed 与明确 GET 路由。PWA UI 代码作为无凭据的外链同源资源。

浏览器回归以 `tools/run-browser-regressions.py` 为完整 runner，PWA 专项放在 `view-service/console-pwa-regression.js` 并登记 suite。Chrome 可用；本执行环境 Playwright 1.56.1 Chromium 141 可启动，WebKit 2215 可执行文件未安装，需替代运行位或批准补齐依赖。真机 iOS/Android 安装由人工验收，本自动化不冒充真机。
