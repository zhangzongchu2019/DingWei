# 上下文

基线 ed4e516b，K2 重判 d47646ca。无主 spec 的 demo 是新能力，最小基线为未实现；现有授权契约见 kb-poc-k2 change。

新增路径：internal/kbpocdemo（固定夹具、SSR、审计、测试），tools/kb-poc/k3-demo（loopback 启动）、k3-browser-regression.js、run-k3-browser.py、test-k3-mutations.py。资料固定输入及答案见 fixtures 下三个 JSON。新浏览器登记在 run-k3-browser.py SUITES，双引擎均必跑。

环境：普通 UID、官方 Go1.22.2、已装 Playwright、Chromium/WebKit；无需新系统包，不启动 Hub/helper。所有命令剥继承 SH/DINGWEI，以私有 HOME、WP 路径和短 TMPDIR 执行。源码只走 Git；原始证据和 SHA256SUMS 交在 docs/reviews/kb-poc-k3-20261202。
