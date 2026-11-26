# S-CONSOLE-SAFARI-UX-20261126 定因与边界

源锚：4eda905871962a5fc0c8de277d08dbfe884ab9b8。产品初修8b569a460、最终产品补刀9ff6deed0；正式测试锚4dc9db7bc。以下是源码/本机合成浏览器事实；现网截图由组长提供，本席未接现网/未部署。截图只保留本机私有件，报告登记尺寸/摘要，不把现场登录码及聊天正文入Git。

## 1 安装帮助

原client.js:133～135在非standalone时对iOS直接显示、其它平台等1.5秒未收到beforeinstallprompt也显示。桌面Safari不提供该Chromium安装事件，故每次访问都会显示。原两处HTML没有关闭按钮，也没有关闭持久化。

修复：桌面默认不显示手机安装帮助；iPhone/iPad及MacIntel多触点iPadOS才显示，standalone隐藏。新增“关闭”按钮与同源localStorage的dw-pwa-install-help-dismissed=1；存储被拒仍能本页关闭。真正beforeinstallprompt的安装按钮保持。两处真实HTML同步改，手机帮助/等待更新共存时关闭按钮保持40px可点击，不把关闭藏进省略区域。

## 2 更新按钮

原showUpdate仅在waiting存在时把hidden=false，从不反向隐藏；仅监听安装中的statechange。用户在另一个受控窗口同意激活时，waiting可转active、触发controllerchange；新worker替代或安装失败可使旧worker变redundant。原页残留按钮。原click第一句!registration.waiting即return，确实连确认框都没有；版本握手失败、activated=false同样静默结束。正常SW install没有自动skipWaiting，本次不放松它。

修复：同时跟踪installing/waiting状态，activated/redundant/消失时隐藏；controllerchange隐藏；点击重新取waiting，缺失时显示解释，用户明确同意并保存后才刷新（取消不刷新）；安全拒绝明确提示有窗口未保存/写入未完/安全未确认，超时和异常分别提示。版本握手、每session版本一次刷新、全窗口/嵌套frame/写入安全检查均保留，未改sw.js缓存/消息来源/准入守卫。状态提示role=status，不把失败变成激活成功。

## 3 输入白条：可证根因与尚未复现部分

原renderer:58只有button,input继承字体，漏textarea；textarea:1033起仍是原生appearance、UA font/normal line-height、overflow-x:auto，虽然min-height=42px，却未规范主题字体与原生滚动条/绘制。基线WPE WebKit26.6真实Console iframe里可输入/只读、暗色/亮色的测量为高42px，字体16px -webkit-standard、line-height=normal，与body的14px/1.55系统字体不一致。

**没有在WPE复现macOS截图约14px白条，不能据这张截图认定textarea DOM只有14px高，也不能写成现场根因已完全证实。** WPE和macOS Safari的原生控件/滚动条绘制不同；本机无macOS执行位。候选修复规范appearance:none、font:inherit、显式1.55行高、min-width:0与overflow-x:hidden，消除原生字体/横向滚动条占位路径，保留42～140px和长草稿竖滚。Chromium/WebKit均需桌面1440/393px、两主题的完整行高/命中/长草稿断言与撤修红；真实macOS白条消失仍需组长/业主在预发复测，列为具名未验证，不冒充已完成。

## 4 登录码误发

旧console_login.go只写“请在飞书发送”，新console_login_newplat.go写“向机器人发送”，都没有具体机器人和禁止Agent对话说明。Agent输入仅按业务文本发送，不是登录入口；本单不改登录码解析/有效期/本人认证。

修复两页可见文案及docs/guides/CONSOLE-LOGIN.md：“请在飞书里发给 UnifiedRobot 机器人，不要发进 Agent 对话”。两个真实handler输出分别跑浏览器并有独立撤文案刀。

Agent页后续方案（本单不实现）：只对去首尾空白后严格匹配完整登录命令形状的文本，发送前显示本地确认，解释正确目的地，可取消并保留草稿；默认不提交，用户仍可明确选择按业务原文发送。不要拦所有井号/console/代码块，不转发登录码、不写日志、不把正文当认证证据。纯页面+回归约0.5～1人日，须另批，后端授权不变。

## 既有回归夹具与补充修正

PWA布局旧件原先等待desktop自动显示帮助，与本令桌面默认隐藏冲突。现在明确构造帮助显示＋安装＋长更新文字共存场景，全部高度/命中断言保留；首次393px更新中心397.23越界，补控件区手机换行后中心350px且命中自身，两个variant均绿。新SU1共存格与nowrap撤修在双引擎同判据覆盖。

MOBILE-2原件在WebKit26.6初跑与原始4eda基线均37/1，完全同一句：393px设置scrollTop后即时读到0（scrollHeight15263/clientHeight672）。CSS原有scroll-behavior:smooth，WPE异步应用滚动；加≤3秒等待后原38格全绿。正式夹具只把evaluate改async并轮询同一scrollTop>0条件，原业务断言逐字保留，不关smooth、不改产品滚动、不延长15秒历史等待。原始失败、基线对照和辅助探针日志分别留证。
