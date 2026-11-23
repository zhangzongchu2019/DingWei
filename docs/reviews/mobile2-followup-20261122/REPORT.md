# S-MOBILE-2 非阻断事项补件

原 tip 9f0145ecf08d405f5f00127362d05181a4b51de0、门源4a91dba1，经组长独立复核 PASS；复核报告冻结于 wego-ai/dingwei 的 review/opus50tc2k/mobile2-review-20261121，ea191ae4956b598302ebf9ffbb6159308b9c550b，docs/reviews/mobile2-leader-review/REPORT.md。本补件只追加测试与文档，不改产品、VERSION、helper；测试提交见 SUMMARY.json.source。

## 一、跨版本 viewport 刀

旧判据只量 body/composer，Chromium153 的 100dvh 会随 setViewportSize 自动变化，不能证明 JS resize 同步发生。原注册文件在 Playwright1.63.0／Chromium153.0.8010.12 的 m2-viewport 刀整套 rc0、38/0，本轮复现原问题并保留 original153-knife 原件；重放原件只调整文件根目录与 fixture 模块引用，未更改业务判据、选格或提前退出。

测试提交只在既有键盘 resize 格追加8行，不删除或改写原布局、iframe、输入边界断言，也不改刀的变异。等待变量更新最多3秒后记录 CSS 变量、visualViewport.height 和 scale，再断言两高度四舍五入到 px 相等；空变量得到 NaN，不能靠 100dvh 通过。注册套件完整运行全部38格，未选格、未提前退出。

|实际引擎／Playwright|正向|m2-viewport 刀|393刀态 CSS／visualViewport.height|
|---|---|---|---|
|Chromium141.0.7390.37／1.56.1|rc0，38/0|rc1，35通过／3失败|852px／500|
|Chromium153.0.8010.12／1.63.0|rc0，38/0|rc1，35通过／3失败|空／500|
|WebKit26.0／1.56.1|rc0，38/0|rc1，35通过／3失败|852px／500|
|WebKit26.6／1.63.0|rc0，38/0|rc1，35通过／3失败|852px／500|

四版本均在393×852、390×844、360×780三格命中同一句：`M2-8 --mobile-vv-height must equal visualViewport.height after keyboard resize`。393使用DPR3。正向三宽度变量均500px，对应visualViewport.height=500。Chromium141与WebKit刀态保留初始852/844/780px；Chromium153刀态变量为空，精确覆盖组长指出的漏检。版本与测值均在每次完整原日志中，不仅是说明文案。

命令为注册文件 `node view-service/console-mobile-regression.js`，刀态追加 `--mutate=m2-viewport`；WebKit再追加 `--webkit --webkit-executable=<本地封装>`。NODE_PATH分别选择锁定Playwright1.56.1与1.63.0，WebKit封装仍为原交件的官方2215／MiniBrowser26.0加临时库搜索路径。无截图进入会话。

## 二、登录页40px过滤的来源与范围

没有“登录页某个元素触发”这件事。实际触发者是会话阅读页中闭合 `<details id=mobileTools>` 内的 `#cliViewBtn`：早期真WebKit26诊断原件 actual-webkit-candidate2.log 中，三宽度均报告该按钮 width=0、height=0、offsetParent却非空。修订e1552e07c统一替换可见目标过滤时，同一写法被一并用于新平台登录页；不是修复登录页布局。此前泛称“闭合details子项”指这个会话页按钮，不应理解为登录控件。

闭合details的子控件本就不应占可点布局，因此保留原生闭合状态，改测试按实际矩形判可见；将该元素改成强制可见会破坏“更多”的产品语义。展开更多后另有原注册格验证CLI可见及工具点击框≥40px。登录页额外过滤属于同批统一写法，没有单独的登录页失败证据，不把它说成必要产品修复。

本轮用独立DOM探针直接加载未修改的新平台登录模板，在上述三引擎393×852 DPR3逐项记录所有input/button的offsetParent、矩形、hidden祖先与computed display。过滤前后集合完全相同：pwUser、pwPass、pwGo、fsUser、fsGo，共5项，均44px。changeSection下chOld/chNew/chNew2/chGo及隐藏fsRetry在两种过滤中均被排除。证据为三份 *-login 日志；探针源码在 replay/login-probe.js，仅取DOM元数据，无截图。当前首屏测量不冒充改密/飞书状态完整业务验收。

## 三、远端新追加事项四：DPR读取时机

提交前同步复核分支最新dc1544c56fe1c6add7bbd99dd2b2163bb995a1e4，报告追加WebKit26.6独立实跑及事项四。本席复现原注册文件在about:blank的DPR为1.2030612230300903、rc1；将同一DPR3断言移到首个登录页goto后，页面viewport meta已生效，不改断言值。本次追加独立测试提交，不改产品。最终注册套件在WebKit26.6及此前三版本完整再跑，读数与源提交见SUMMARY.json。

候选诊断首轮DPR断言已过，但393滚动检查读scrollTop=0，37/1；同一候选不改代码重跑38/0。两轮原件均保留在development目录，不拼成最终正式门。此处不将该滚动竞态说成DPR修复；正式门单独记录。

复核方最新报告已撤销原事项三：WebKit26.6由组长独立跑通（DPR前提使用评审侧变体），r15正向锚点0.27px。r15六刀仅Chromium，本补件未新增WebKit r15刀，不误报为双引擎。

## 四、验证与发布边界

本次 canonical 在viewport断言提交93f16d879完整新跑（随后仅将DPR测试前提移到带meta的页面；canonical消费的Go/Python/shell与产品源逐字未变）；结果见 evidence/canonical.json/log.gz。此次只变测试文件，手机注册整套在两个Chromium版本和实际WebKit全部新跑，不重复不受影响的m8与59套全量门；原正式源门和组长独立门保持历史坐标，不将旧读数改记为补件提交读数。

运行 `python3 docs/reviews/mobile2-followup-20261122/VERIFY.py` 核验本次提交范围、所有日志SHA、具名红句、正向值及登录集合，并自动在临时detached原tip工作树执行原VERIFY。原docs/reviews/mobile2/VERIFY.py含工作树必须等于旧固定源的约束，原文保持；追加测试后请使用此次入口，或在原tip单独运行旧入口。

组长初版ea191ae4未实跑WebKit，最新dc1544c5已补独立WebKit26.6；本补件作者WebKit也仅为Linux上的实际引擎测试。预发iPhone地址栏/键盘目视由业主执行，未完成，不代签。按指令等r63上线后随小修版走；本席无部署、无main推送、无版本修改。
