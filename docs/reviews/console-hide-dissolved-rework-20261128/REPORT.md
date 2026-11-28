# Console 已解散页签返工候选

组长 S-CONSOLE-HIDE-DISSOLVED-REWORK-20261128；基原作者 7a9293d84d4cf329ecabdbb2a1f218872a7dffa5，按独立复核 5e235c19 的 REVIEW.md 阻断节返工。产品/测试源 fec4f5a31d9fadb40739e119dd2d6c1e920c82e3，分支 coder56solzzc/console-hide-dissolved-rework-20261128。交件末提交只补文档/证据，最终 tip/tree/远端原行随消息核报。

## 修复与范围

applyAgentSnapshot 先读取临时组已解散/过期集合，再把UI可用性的online定义为原Agent在线且未解散。原agentSnapshot仍保留真实旧在线值；页签状态文字、title、banner、aria-disabled、offline样式和iframe pointer-events沿原路径共同采用收窄后的online。refreshTempGroups应用新编组快照时立即生效，dissolveTempGroup成功路径不依赖Agent列表刷新。允许切换/关闭旧页签查看原因，不销毁iframe或改src。

相对原作者只改internal/m8/console_auth.go和既有view-service/console-hide-dissolved-regression.js，另增本件OpenSpec/证据；不改服务端隐藏查询、helper、协议、VERSION或原9刀合同。已有runner双引擎登记直接覆盖HD7，无新增脚本漏登记。

## 红绿与撤修证据

| 判据 | 读数 | 证据 |
| --- | --- | --- |
| 旧产品＋正式HD7 | rc2，仅HD7业务红；agentStillOnline=true、stateText为空、stateHidden/reasonHidden=true、pointerEvents=auto | baseline-red/raw.log、RUN.json |
| 修复后双引擎 | Chromium HD1～HD7 7/7，WebKit26.6 HD1～HD7 7/7；撤刀后在干净fec4f5a31再次两条腿7/7 | restored-chromium、restored-webkit |
| 新刀 dissolved-priority | 仅去掉 `&&!dissolved`；两个引擎均rc2且HD7“dissolved must override stale online state”断言红 | knife-*-dissolved-priority，BROWSER-KNIVES.json |
| 原4把浏览器刀 | dissolved-hint/reason、expiry-criterion、temp-refresh-apply，在两个引擎共8次均rc2且HD业务断言红；原HD1～HD6仍执行 | knife-*，BROWSER-KNIVES.json |
| 原5把PG刀 | hide-filter、expiry-criterion、regular-group-guard、owner-scope、boundary-exclusive，均rc1且CV-PG业务断言红，无编译/起库失败冒充；恢复后原PG用例绿 | go-*，GO-KNIVES.json |
| 可见性正门 | PG 2＋HTTP 3＝5 PASS / 0 FAIL / 0用例SKIP（identitytest空包无用例） | go-focused/raw.log、RUN.json |
| 完整canonical | rc0；双profile各1368，Python文件27、shell文件2 | canonical/raw.log.gz、RUN.json |
| OpenSpec 1.16.0 strict | 71 passed / 0 failed | strict/raw.log、RUN.json |

HD7严格只修改临时组响应并调用refreshTempGroups；保留Agent在线列表与agentSnapshot=true。断言已解散文字、banner可见、禁用样式与aria-disabled、iframe计算pointer-events=none，同时保存并比较iframe对象和src。原HD1～HD6的列表隐藏、有效组保留、历史保留、普通离线措辞、到期判据和无页面异常均保留。

五把Go刀在独立detached工作树施加，try/finally逐字节还原；返工主树与canonical不被变异污染。hide-filter用false && hidden[ag.ID]保留变量引用，因此红在HTTP业务断言而非unused variable。每刀的命令、UTC、源码差异hash和原始输出留存。

## 环境、来源与边界

普通UID1001，Go官方1.22.2、锁定Python3.12.3、Playwright1.56.1。隔离HOME、短TMPDIR、显式WP_DB_PATH/WP_ADDR/WP_INTERNAL_ADDR，白名单环境不继承SH/DINGWEI凭据。PG严格模式1/skip_ok0，现有专用PG测试缓存，不连生产。

WebKit复用本机已有26.6用户态MiniBrowser与libxslt/GIO依赖包装器，完整路径与SHA见BROWSER-ENV.json。未安装系统包、未修改共享浏览器安装或系统库。原复核机缺libxslt的环境问题没有冒充本机缺陷，也没有以Chromium替代WebKit。

所有原始日志/压缩前hash、SHA256SUMS与Git对象可核；压缩不删改正文。VERIFY.py检查固定产品blob、证据完整性、基线祖先与新增范围。日志均为隔离合成测试，不含席位凭据。未部署、未推main、未改冻结的自动收信/K2/入站第二段，INGRESS-P3不实施。作者完成不代表独立复核或发布GO；之后依派单另起r68-v2顺序集成。
