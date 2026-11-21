## 代码与环境

- internal/m8/console_auth.go：Console抽屉/主题/顶行/可视区。
- view-service/renderer-canary-sse.html：会话视图、状态、输入与分页。
- view-service/console-mobile-regression.js：既有runner套件扩格，--webkit 使用WebKit并断言实际引擎名称；默认 Chromium。--webkit-executable 可指定本地等效启动封装，供非root环境补齐原生库搜索路径。
- view-service/r15-session-history-browser-regression.js 与 mutations：真实滚动及原断言。
- Node22、Playwright1.56 WebKit2215（实际引擎26.0）；393×852 DPR3和通用iPhone Safari UA（本机catalog仅到15，UA不含硬件型号）；本地只读依赖解包到临时目录，无系统安装；未新增产品环境变量。
- 既有 console-session-history 规格及能力时间线为前置；不改后端历史协议、存储容量与授权。

## 追加复核记录

r15格通过真实wheel触发网络请求，响应先发头再暂缓JSON正文，等待WebKit连续滚动结束后量锚点再释放正文；保持原时间顺序、去重、≤2px及容量断言，另加等待中不重入与失败须新手势。既有CLI格经真实“更多”摘要打开按钮；夹具明确history=503禁用，避免缺失端点404额外失败提示污染纯CLI像素对照。五把分页刀覆盖上述保护。
