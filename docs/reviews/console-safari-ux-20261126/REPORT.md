# S-CONSOLE-SAFARI-UX-20261126 交审

候选修复与回归已交，**不是自验收PASS；第3项macOS现场白条仍未按像素复现/验收**。Linux WPE WebKit26.6与Chromium的规范字体/完整行高、主题、滚动与命中均通过，不能拿它冒充Cocoa Safari现场。未部署、不推main。

源锚4eda905871962a5fc0c8de277d08dbfe884ab9b8。产品初修8b569a460，手机控件共存补修9ff6deed0；测试末提交4dc9db7bca6f6d74eb1eeb14c3d8669fb40badf3。交件报告提交仅docs/openspec；root/helper/Go版本元数据与源锚相同。5个产品文件SHA如下；完整源blob与测试哈希见SOURCE-HASHES.json。

- `internal/m8/console_pwa.go`：`0577b4e992296baadd44e08a8db380d256c1f30c2ab2f2c0e49617750405abd7`
- `internal/m8/pwa-assets/client.js`：`b6fed0d8d4dd421a990e0905870247d19b4ae4fdaa75bd21a704660ef72c2898`
- `internal/m8/console_login.go`：`9a6f640957388762fa24fa0f3fbb23259a05fde39b9b691a8ea0dae86aaa6b02`
- `internal/m8/console_login_newplat.go`：`12db6f1da5f76832c9e1550d09d534f484652a3a28f87917c79ea9d23477173b`
- `view-service/renderer-canary-sse.html`：`02ae8a59f99df1733772d6784c640a62f4ccd962582f18306bb31a52eefe2e79`

## 四项定因与实现

1. 桌面Safari没有beforeinstallprompt，原1.5秒兜底每次都亮、无关闭；改桌面默认隐藏，手机帮助可关闭记住，存储被拒也能本页关，三控件共存不遮挡。
2. 原按钮只show不hide，另窗激活/controllerchange/worker redundant后残留，点击无waiting静默return；改监听状态消失隐藏、点击缺waiting提示并经同意刷新、拒绝/超时/异常显示理由并保留草稿/重试。
3. textarea漏font继承、UA normal行高和原生appearance/横滚，WPE实测旧高42px、16px -webkit-standard；候选消除此平台路径并保留42～140px和竖滚。**约14px白条在WPE没有复现，需原macOS复测**，详见FINDING.md。
4. 两登录页原说明只说“飞书/机器人”，没有具体目的地；明确UnifiedRobot且不要发进Agent对话，补CONSOLE-LOGIN.md。Agent页精确命令形状发送前确认方案约0.5～1人日，本单不实现。

## 门与失败对照

|项|最终读数|证据|
|---|---|---|
|完整run-build-tests（UID1001、隔离HOME、lock venv、剥继承env、PG strict=1/skip_ok=0）|rc0；双profile各1368/1368，inventory100；python27/shell2|helper-final.log.gz/json；初轮helper-all亦rc0|
|m8整包PG strict|rc0；含子用例PASS1849/FAIL0/SKIP29，逐名原因见SKIPS.md|m8-final.log.gz/json、M8-COUNTS-SKIPS.json；初轮m8-all亦rc0|
|新增正式UX双引擎|Chromium16/0、WebKit16/0；同锚22把撤修全业务红，撤修后16/0|browser-ux-postknife-*；KNIVES.md/json|
|原PWA真实SW与真实Console-frame|Chromium/WebKit四套均rc0|browser-related-pwa-*|
|原MOBILE-2整套|双引擎38/0；原断言行逐字保留|browser-mobile-*-final；ASSERTION-AUDIT.json|
|原composer整套|双引擎各12/12|browser-related-composer-*|
|PWA-only/叠加已审renderer热修布局|4/4 rc0，393更新中心350px、命中自身|browser-pwa-layout-final|
|OpenSpec1.16 strict|69/0 rc0|strict-final|
|md-render既有回写|未改md-render-core.js；6段同步、parity103/103 rc0|md-sync/md-parity|
|新增页面版本字面量|0命中|PAGE-LITERAL-SCAN.json|
|runner登记/路由及env自检|新增Chromium/WebKit两腿，两个自检rc0；未冒称全量runner已跑|runner-selftest-final/runner-env-selftest|

原始4eda产品只叠加4252741d6的测试/真实Go登录fixture：两引擎各1通过/14失败，复现旧安装/更新/文案/平台字体缺口；**不是白条像素复现**。后加的第16格是三控件共存。初轮新增关闭布局失败与旧PWA布局393更新中心397.23px越界留原文，补修后绿。旧MOBILE WebKit在当前/4eda均37/1（即时读取smooth scroll为0），≤3秒同谓词等待后正式38/0；不删断言、不改产品scroll行为。详情FINDING.md。

## 删改面与复现

原PWA layout删掉一条“等待desktop自动显示帮助”的夹具等待，改为显式设置帮助可见，继续测试帮助/安装/更新共存；其全部assert行与源锚逐字相同。原mobile只把scrollSession.evaluate改async，设置scrollTop后在3秒内等同一scrollTop>0条件；全部assert行逐字相同。fixture新增legacy/newplat输出模式，走真实handler，不复制页面；runner仅追加新套件与WebKit参数，没有删除旧套件。

复现（已备Node22/Playwright/Go1.22.2与规范隔离环境后）：`node view-service/console-safari-ux-regression.js`；WebKit加`--webkit`，需要本机WPE wrapper时显式设PW_WEBKIT_EXECUTABLE。每刀加`--mutate=<KNIVES.md刀名>`，应rc1；正常rc0。PWA实际SW的检查另跑console-pwa-regression.js及console-pwa-real-console-regression.js两引擎，不能拿SW边界替身当真实激活证明。wrapper/二进制SHA、版本见ENV-PROBE.json。辅助probes保留原执行时路径，复核时固定`--source-ref=4eda9058`并按本机工作树调整root路径；不将辅助observe模式当正式PASS。

截图只存evidence/screenshots，全为本机合成整视口；尺寸≥64、SHA登记IMAGES.json，不嵌薄条/裁图。业主原JPEG只登记尺寸/字节/SHA、不入Git。新老登录的真实飞书、原macOS Safari和部署均未做；UX-LIVE-MAC-03待补。

client.js与登录/metadata是Go embed/字符串输出，后续上线需按整件构建Hub并配套renderer；旧已开页须重新加载新客户端。本文只说明影响面，不包含执行授权。
