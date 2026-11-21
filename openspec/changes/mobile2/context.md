## 代码与环境

- internal/m8/console_auth.go：Console抽屉/主题/顶行/可视区。
- view-service/renderer-canary-sse.html：会话视图、状态、输入与分页。
- view-service/console-mobile-regression.js：既有runner套件扩格，--webkit 使用WebKit；默认 Chromium。
- view-service/r15-session-history-browser-regression.js 与 mutations：真实滚动及原断言。
- Node22、Playwright1.56 WebKit2215；本地只读依赖解包到临时目录，无系统安装；未新增产品环境变量。
- 既有 console-session-history 规格及能力时间线为前置；不改后端历史协议、存储容量与授权。
