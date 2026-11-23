## 代码与环境

- internal/m8/console_auth.go：Console抽屉/主题/顶行/可视区。
- view-service/renderer-canary-sse.html：会话视图、状态、输入与分页。
- view-service/console-mobile-regression.js：既有runner套件扩格，--webkit 使用WebKit并断言实际引擎名称；默认 Chromium。--webkit-executable 可指定本地等效启动封装，供非root环境补齐原生库搜索路径。
- view-service/r15-session-history-browser-regression.js 与 mutations：真实滚动及原断言。
- Node22、Playwright1.56 WebKit2215（实际引擎26.0）；393×852 DPR3和通用iPhone Safari UA（本机catalog仅到15，UA不含硬件型号）；本地只读依赖解包到临时目录，无系统安装；未新增产品环境变量。
- 既有 console-session-history 规格及能力时间线为前置；不改后端历史协议、存储容量与授权。

## 追加复核记录

r15格通过真实wheel触发网络请求，响应先发头再暂缓JSON正文，等待WebKit连续滚动结束后量锚点再释放正文；保持原时间顺序、去重、≤2px及容量断言，另加等待中不重入与失败须新手势。既有CLI格经真实“更多”摘要打开按钮；夹具明确history=503禁用，避免缺失端点404额外失败提示污染纯CLI像素对照。六把分页刀覆盖上述保护。

旧套件中的截屏/CLI入口经真实“更多”展开，历史入口统一改真实wheel；保留原排序、去重、锚点、折叠、配色和截图断言。增加短页wheel、方向性touch、空页和点按不触发场景；短页逃逸、失败重试、IO、排序、锚点和实时容量分别有变异。

最终运行包为Playwright1.56.1、实际WebKit26.0。全量runner59套rc0；初版fa635054e的WebKit空开关不作为WebKit证据，独立第10条补件及旧五套动作/断言原文核对见交件报告。PC重复绘制的圆角色阶差异通过父页与iframe相同的根元素重绘步骤稳定，前后四组及相同版本重复均PNG字节一致；无像素遮盖或容差。

## PASS后测试补件

93f16d879只新增8行测试，产品保持4a91dba1。追加Playwright1.63.0／Chromium153.0.8010.12，与原1.56.1／Chromium141.0.7390.37、实际WebKit26.0对照；依赖只在/tmp，无产品环境变化。注册脚本打印每次resize后的CSS变量/visualViewport.height；证据新入口docs/reviews/mobile2-followup-20261122，旧VERIFY保留工作树固定源约束，新VERIFY在原tip临时detached工作树运行旧核验。

提交前同步复核分支dc1544c56fe1c6add7bbd99dd2b2163bb995a1e4新增事项四，测试85474d58dbc95bbb591d8a54e8f73cd627698e90将DPR读取移至有viewport meta的登录页；追加官方WebKit2359／26.6，同一临时库封装，正式正向与viewport刀完整再跑，旧候选37/1滚动原件与空白页DPR失败另存development，不计正式绿门。
