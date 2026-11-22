# S-MOBILE-2 作者交件

本分支实现十项手机会话页与 Console 精简，提交组长独立 WebKit 复核；本件不代签验收。仓库 wego-ai/dingwei，分支 coder56solzzc/mobile2，基 eb1d47a6b79e6ab2f8775e26a18855d411e68fc3。正式门固定源 4a91dba1a36e8b701b39160878b6b548ed0003c9，tree 见 MANIFEST.json；其后只追加本交件和 OpenSpec 记录。

第10条是分支第一提交 5b54b1427ba59039f4eb4605c6db17b4aaa30ac3，仅改 internal/m8/console_auth.go，独立测试 fa635054e；可按单提交取该修复，不依赖后续精简。产品、测试、规格/证据分提交，不改 VERSION、helper、md-render-core.js，不推 main、不部署。现网版本字面量没有写入页面。

来源：裁定分支 review/opus50tc2k/rulings 77ae0151e81319098770ffb0433541f5534e1a6b，docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md ㊿-补149及三条补；以组长十项派单为本次范围。

## 十项实现与判别力

|项|结果/正向格|删除保护刀（两个引擎各自业务红）|
|---|---|---|
|1|健康 statusbar 高0；事件流断开/补收、注入未知/滞后、资源告警/过期才显示单行；时钟隐藏、自动重连沿用|m2-status|
|2|Console/View 默认系统，PC 手选优先、手机无主题按钮；系统改变不覆盖已有手选|m2-theme|
|3|聚焦期间权限失效也立即禁用输入及发送；窄屏明确灰底和一句短提示，无复制解锁入口|m2-disable、m2-input-gray|
|4|isConsoleView 隐藏 header.topbar；独立页保留；PC同样生效|m2-header|
|5|四个输入属性 off/off/off/false|m2-input-attrs|
|6|393展示间距实测减半，正文14px；可点控件透明40px框、内缩背景，表单关联label留白实点能聚焦|m2-spacing、mobile-session-small-targets、m2-console-hit、m2-console-label|
|7|第一事件卡充当IO哨兵，真实滚动分页；原游标/顺序/去重/≤2px锚点/实时容量断言不放宽；失败须新手势，无IO与键盘/读屏入口|六把r15刀，见下|
|8|固定外层，visualViewport窗口改变更新高度；iframe占顶行外剩余空间，852→500输入始终在屏内|m2-viewport：仅撤resize监听，不破坏初次布局|
|9|菜单与tabs同一flex行，tabs横滚、document无横溢出|m2-toprow|
|10|border-box min(80vw,300px)，关闭按钮/遮罩/菜单选择及ESC均关闭|mobile-drawer-width、mobile-drawer-close、mobile-drawer-mask|

r15六刀分别撤短页手势逃逸、失败重试手势闩、顶部观察、历史节点移动、锚点修正、恢复实时逐出。均实际运行并红于各自业务断言。手机刀在注册测试的临时副本运行，仅调整夹具路径和首个失败即退出，不改任何业务断言；复现脚本replay/run-knives.py保留这两项变换。只有“删除并编译/运行后命中业务断言”计入刀；超时或环境错不计。

第7条的原生辅助按钮默认视觉裁剪，Tab聚焦会显示；无IntersectionObserver时显示降级入口，按钮语义及Enter保留。短页/无可见卡片但尚有历史时也接受向上wheel和方向性touch；touch位移须大于8px且同手势最多一次，点按不翻页。失败后提示可见，IO因布局变化不能自行重试，新手势可重试。r15夹具先发送响应头、暂缓正文直到惯性滚动结束后量锚点，再释放响应，不移动原断言或提高2px阈值。

五套旧浏览器动作按真实新UI改写：renderer_0206_file_render 与 renderer_in_console_iframe 通过“更多”打开截屏，手机配色跟系统；timeline_order、epoch_order、offturn_fold 经真实wheel触发更早页。文件、叠层几何、对比度、排序、折叠及容量断言保持；共享动作在 renderer-regression-selfhost.js，不模拟点击隐藏控件。

## 状态栏保留清单的窄屏去向

基线 renderer 状态栏内注释明记业主2026-09-19决定；本次按新手机令逐项取舍，PC同主题保持：

|原项目|窄屏处理|
|---|---|
|主机时间兼连接状态|时钟隐藏；断流/补收显示细提示，既有自动重连继续；严重流异常原有重试提示仍在|
|只读状态、复制解锁|由禁用灰输入/发送及“暂不可输入”替代；隐藏复制解锁按钮|
|文件选择|移入“更多”；粘贴、拖放、上传队列/进度仍保留|
|截屏|移入“更多”，不替代文件/粘贴入口|
|内存读数|正常不占状态栏；使用率≥90%显示告警|
|Agent磁盘读数|正常不占状态栏；高用量或样本过期显示告警，来源仍是可信Agent样本|
|已移除的归属/空闲/负载/模型/会话/独立重连等|不恢复；无新增常驻展示|

后续增加的主题按钮改系统主题；CLI切换和未知条目详情保留在“更多”；注入状态只在未知/滞后显示；资源刷新失败/过期显示。严重流完整性、上传进度等原有告警不因折叠状态栏而删除。90%用量、资源样本90秒是本次UI实现阈值，非业主逐字指定；不改后端采样或权限。

## 393实测：展示与可点分开

以下为Chromium393×852测量，原始结构化值含height/padding/margin/gap/font在 evidence/visual/*measurements.json。WebKit主图为393×852 DPR3（1179×2556 PNG）。字体正文始终14px；输入字体从浏览器默认13.33升16以避免Safari聚焦自动放大。

|类别/元素|高度 前→后(px)|padding 前→后|margin 前→后|gap 前→后|
|---|---:|---|---|---|
|展示：嵌入header|46.59→0|12 18→6 9（隐藏）|0→0|12→6|
|展示：主区|505.41→684.81|10→5|0→0|normal|
|展示：timeline|442.41→671.81|0 4 0 0→不变|0→0|10→5|
|展示：普通statusbar|52→0|5 10（隐藏）|0 0 8（隐藏）|10（隐藏）|
|展示：composer|187→120.19|10→5|0→0|normal|
|展示：composerInner|91→52|8→4|0→0|8→4|
|展示：Console提示|38→28|10→5|0→0|normal|
|展示：Console工作区|739→805（可用视口增大）|12→6|0→0|normal|
|展示：管理栏|48→48|0→0|0→0|12→6|
|可点：菜单|40→40|6 12→3 6|6→3|6→6|
|可点：Agent按钮|40→40|4 6→2 3|3 0→1.5 0|normal|
|可点：输入|73→42|8→4|0→0|normal|
|可点：发送/中断|40→40|原值保留|0→0|7→7|
|可点：关联表单label|29→40|0→0|8 0→4 0|normal|
|可点：表单input/select本体|29→27/26|5→2.5|0→0|normal|
|可点：文件/截屏/CLI（展开更多）|原34/40/40→40/40/40|使用透明触控框|2px|7px|

菜单/Agent/标签/管理按钮实际40px区域，背景伪元素上下内缩7px；管理按钮原有margin/padding维持，展示间距和背景收紧。表单本体紧凑，其原生关联label提供≥40px透明点击区，实点本体外留白仍聚焦；未把非交互展示冒当按钮。抽屉实测总宽321→300px，右侧93px可点遮罩。普通状态栏无占位；本截图夹具注入状态未知，故额外细提示约15.59px，不把该异常态说成健康零高度。

## PC像素与图片纪律

1440×900，固定时钟2026-11-21T08:01Z、字体就绪、无动画/光标。Console、两种登录页、嵌入会话同主题四组PNG逐字节相同，changed_pixels均0。嵌入会话用--pc-reverse-source仅在初次加载前还原第4条header与第7条隐藏按钮两个CSS规则，证明其余布局像素不变；另外有实际第4/7条效果及各自单独效果截图。没有遮盖区域、容差或图片编辑。

两侧截图前同样对父页面及全部iframe根元素触发display恢复并同步布局，消除原生圆角在不同绘制批次造成的色阶差异；一次重拍出现39点（同一未改基线前后自身也是相同39点），原图及比较留pc-paint-disclosure，再把同一重绘步骤覆盖到iframe根元素后四组0差，未改几何或产品源码。可复现脚本 replay/visual.js 保留该步骤。基线内容直接 git show 不可变eb1d47a6读取，无替代源码；当前来源见记录中的固定源。第2条明确要求PC系统默认，与“PC除4/7像素不变”存在文字张力，按更具体条款实现：相同浅色主题像素0，系统深色默认的前后图单列，不冒称该情形像素不变。第3条PC发送确实禁用，但未引入PC灰色CSS，外观同主题不变。

图片只登记SHA与尺寸，见 evidence/visual/images.json，均为完整画面且两边≥64px；无细条图进入模型上下文。WebKit是Linux WebKit26.0实际引擎而非换UA的Chromium；DPR/视口按iPhone16要求，UA来自本地catalog通用iPhone Safari（catalog到15，字符串无硬件型号）。不是原生iOS硬件实测；Safari地址栏/软键盘用visualViewport与缩小到500px验收，原生键盘最终由组长/业主实机目视。

## 失败和环境披露

- 开发早期--webkit仅被传入而启动器仍选Chromium，曾误标，已纠正并加实际browserType断言与ENGINE/VERSION日志。这类旧结果不计WebKit；本交件WebKit证据全部有实际引擎记录。
- 第一次实际WebKit发现闭合details内子项rect为0但offsetParent非空，以及文件/截屏原有sb-res被窄屏隐藏；修复为实际可见rect筛选、展开更多后逐项验证入口，最终38格全跑。
- 早期两段未完整包因已知CLI入口和后续Console触控改动中止，记录留development目录，不拼为绿门。
- 固定源e7897453那轮完整浏览器aggregate_rc=2，五套旧入口红，原整包receipt及log留prior-S。最终源在修订动作、短页产品及首次错误提示修复后完整重跑；另附五套定向诊断receipt，诊断不替代全量。
- 初版viewport刀把整页高度改1000px，先导致工具点按超时，判无效不计业务红。终版仅撤窗口/visualViewport resize监听，初次布局完好，红于缩小视口后外层高度断言。
- 固定源F首轮全量runner在flood stress收到SIGTERM，执行会话返回143，未产最终receipt；终止发起方未能定因，无业务断言红也不能算绿。原日志和NOTE在interrupted-F。相同源改用独立会话启动全量未选格runner，从头重跑，该轮随后因发现首次失败提示问题主动停止，记录F-manual-stop；补正确提示与新断言后再固定最终源，把全部门从头完整跑一次，不拼接F读数。
- 无root环境下下载官方WebKit2215；系统库只解包到临时目录，以未修改MiniBrowser加库路径和软件Mesa封装启动。宿主ldconfig探测不识临时库，故跳过该静态探测，实际引擎断言及完整渲染必须成功；不将启动失败当业务红。工具链版本与SHA在 evidence/TOOLCHAIN.txt，测试Go为Ubuntu go1.22.2，本单不出发布产物。

## 重放

在Git固定源安装仓内锁定的测试依赖后，设置HUB_TEST_PG_STRICT=1及可用Postgres环境；DW_FAILURE_NOTICE_PYTHON指向已锁定helper运行时。私有env不入Git。

```sh
bash scripts/run-build-tests.sh
go test -json -count=1 -p 1 -timeout=45m ./internal/m8
python3 tools/run-browser-regressions.py --receipt /tmp/mobile2-browser.receipt
node view-service/console-mobile-regression.js --webkit
node view-service/r15-session-history-browser-regression.js --webkit
node view-service/r15-session-history-mutations.js
openspec validate --all --strict
python3 docs/reviews/mobile2/VERIFY.py
```

非系统安装WebKit可用--webkit-executable指定封装，必须实际ENGINE=webkit。手机删除保护刀使用console-mobile-regression.js --mutate=名称（两个引擎各跑）；视觉重放MOBILE_SHOT_DIR指定本地输出，node docs/reviews/mobile2/replay/visual.js，--before为基线，--pc-reverse-source仅还原4/7，--dark为系统深色。证据gzip解压后的SHA与旁边json.sha256相同；SHA256SUMS覆盖全部归档件。

## 组长补件：独立第10条与五套旧格逐套对照

fa635054e的ENGINE虽已声明，但launch仍用Chromium、DPR为2；其--webkit是空开关，不能作为单独件WebKit证据。本次不改写该提交，另以5b54b142的产品文件（通过git show只读取不可变提交）配最终源注册的console-mobile-regression.js，选393×852 DPR3及抽屉grid运行。既有宽度、关闭按钮、遮罩断言逐字保留，额外打印三个PASS标记，三把刀首个失败即退出。混合源边界与SHA在evidence/drawer-standalone/summary.json；正向rc0（三项标记齐），三刀各rc1，分别红于“抽屉总宽不得超过…”、“点内部关闭按钮后抽屉必须收起”、“点遮罩空白处后抽屉必须收起…”。不将该选格诊断冒充全量门。

五套的所有含assert语句行按基线/最终源比较逐字相同（包括其引用声明），记录在evidence/actions/assertions.json；完整动作/注释/import差异在evidence/actions/five-suites.diff.gz。动作原文如下：

|套件|原动作|新动作|断言删改|
|---|---|---|---|
|renderer_0206_file_render|5处`await page.click('#shotBtn');`及2处`await fpage.click('#shotBtn');`|5处`await revealMobileTools(page); await page.click('#shotBtn');`及2处对应fpage动作；新增共享helper导入|0行|
|renderer_in_console_iframe|2处`await frame.click('#shotBtn');`|2处`await revealMobileTools(frame); await frame.click('#shotBtn');`；新增helper导入|0行|
|renderer_in_console_iframe配色|手机先navToggle.click、等nav.open、themeBtn.click、navMask.click、等nav关闭；PC直接themeBtn.click|`if(vp.width<=768)await page.emulateMedia({colorScheme:'dark'}); else await page.click('#themeBtn');`；删除手机旧抽屉动作及相应说明注释，保留等待iframe主题传播|0行，几何/对比度/遮罩断言原样|
|renderer_timeline_order|`await page.locator('#historyOlder').click();`|`await scrollToHistoryTop(page);`；新增helper导入|0行|
|renderer_epoch_order|2处`await page.locator('#historyOlder').click();`|2处`await scrollToHistoryTop(page);`；新增helper导入|0行；原有提前return未改|
|renderer_offturn_fold|`await page.click('#historyOlder');`|`await scrollToHistoryTop(page);`；新增helper导入|0行|

共享revealMobileTools仅在窄屏更多可见且关闭时真实点summary；scrollToHistoryTop等history就绪，定位timeline边缘并真实wheel，不调用load函数。另有较早单独修订的renderer_cli_view：手机G9先点更多再点CLI；夹具history明确503功能禁用，不以意外404失败提示污染CLI像素测试，原G9像素断言不变。r15本身新增断言与HTTP暂停夹具的完整变更在Git，可另核；不将新增误写成旧断言删减。

## 固定源最终门读数

所有下表门均在 4a91dba1a36e8b701b39160878b6b548ed0003c9、clean工作树、同一SOURCE_COMMIT上新跑；不沿用此前分段结果。

|门|结果|原件|
|---|---|---|
|canonical|rc0；两profile各1299测试；BUILD_TESTS_OK helper_profiles=2 python=27 shell=2|evidence/gates/canonical.log.gz|
|m8|rc0；PASS顶层1023／含子1725；SKIP顶层10／含子28；FAIL0；interrupted0|evidence/gates/m8.log.gz|
|browser|aggregate_rc=0；59套全rc0，未选格|evidence/gates/browser.log.gz|
|webkit|actual WebKit26.0，38 PASS／0 FAIL，393×852 DPR3等全矩阵|evidence/gates/webkit.log.gz|
|r15-webkit|rc0；锚点0.00px、实时新增后锚点0.00px；短页wheel/touch/空页与点按阴格、降级及错误路径均跑|evidence/gates/r15-webkit.log.gz|
|r15-mutations|rc0；6把均为业务断言红|evidence/gates/r15-mutations.log.gz|
|strict|rc0；57 passed／0 failed|evidence/gates/strict.log.gz|

15把手机保护刀×Chromium/WebKit＝30次全部命中具名业务红(rc1)；正向完整套件均绿。每次运行命令、开始/结束UTC、固定源、原日志SHA见json，刀摘要见 evidence/knives/summary.json。

m8条件性SKIP明细（所有子项原文见m8.json.skip_outputs）：

|顶层名|条件|
|---|---|
|TestChangeEvidenceConsoleBrowser|console_change_evidence_test.go:186: set CHANGEFLOW_PLAYWRIGHT to installed Playwright for Chrome integration|
|TestMuxProductHTTP1EightSeats|console_mux_product_test.go:34: set MUX_PUPPETEER to installed puppeteer-core for actual Chrome product integration|
|TestConsolePlatformPayloadDump|console_platform_agentgroups_test.go:134: 仅在浏览器闸取真载荷时运行(设 DW_CONSOLE_PLATFORM_PAYLOAD_OUT)|
|TestConsoleTaskBoardStartedTaskRestrictionsPendingCaseRecordModel|console_task_board_page_test.go:122: K13 deferred: task case record model does not exist, so started state cannot be derived mechanically|
|TestDeliveryACKActualCLILateWireTerminal|delivery_ack_real_cli_e2e_linux_test.go:733: INCONCLUSIVE: set DW_ACK_V2_E2E_PYTHON for actual CLI/Hub acceptance|
|TestGroupReplyMCP|group_reply_test.go:104: requires locked helper Python; set DW_SPEC_E2E_PYTHON|
|TestHelper0232MixedVersionEndToEnd|helper_update_e2e_test.go:55: explicit immutable release pins required|
|TestEnvelopeReadTimeoutEnvironmentChild|hub_timeout_contract_test.go:50: subprocess probe only|
|TestSessionHistoryTwentyAgentPublishP99|session_history_test.go:520: set DW_SESSION_HISTORY_PERF=1 for isolated 20-agent latency gate|
|TestSpecMCPEndToEnd|spec_mcp_e2e_test.go:211: set DW_SPEC_E2E_PYTHON for actual helper/MCP subprocesses|

全量浏览器的flood stress以套件业务断言与rc记账；性能READING是观测值，不能写成时延承诺：

- STRESS READINGS flood {"scenario":"flood","late_cursor":null,"late_after":null,"renderer_sha256":"d7fbb9e0cf0d4acb9903ed1e9ac00221a01dc6adc7230994558936a0e567b336","total":100000,"pushed":100000,"aborted_at_deadline":false,"target_rate":6000,"margin":100,"bound":20100,"push_seconds":17.87,"push_rate":5595,"page_unresponsive":false,"last_sample_age_ms":273,"beacon_samples":40,"receive_seconds":26.93,"receive_rate":3713,"last_seq":100002,"peak_events":20001,"final_events":10020,"peak_nodes":55,"final_nodes":55,"big_sorts":0,"text_same":true,"first_diff":688890,"text_len":688890,"expected_len":688890,"text_sha256":"186e15aeda937dff81ec2112f849f6d84767e758c019591556f128ee794b7f20","calm_sent":299,"calm_complete":true,"agents_poll_ms":1000,"agents_requests_in_window":10,"agents_gap_max_ms":5661,"agents_gaps_ms":[1056,5246,5661,4083,4087,4385,2579,903,1000,104],"longtask_supported":true,"longtask_count":36,"longtask_max_ms":3051,"longtask_total_ms":76305}
- STRESS READINGS late-order {"scenario":"late-order","late_cursor":12000,"late_after":21000,"renderer_sha256":"d7fbb9e0cf0d4acb9903ed1e9ac00221a01dc6adc7230994558936a0e567b336","total":30000,"pushed":30000,"aborted_at_deadline":false,"target_rate":6000,"margin":100,"bound":20100,"push_seconds":5.02,"push_rate":5981,"page_unresponsive":false,"last_sample_age_ms":49,"beacon_samples":36,"receive_seconds":9.23,"receive_rate":3252,"last_seq":30002,"peak_events":20001,"final_events":10006,"peak_nodes":55,"final_nodes":55,"big_sorts":1,"text_same":true,"first_diff":198890,"text_len":198890,"expected_len":198890,"text_sha256":"178afc31c5ec6be5a1b61e4884744eb1fc92115167392b0763991a3d11402024","calm_sent":123,"calm_complete":true,"agents_poll_ms":1000,"agents_requests_in_window":6,"agents_gap_max_ms":5377,"agents_gaps_ms":[1035,5377,2970,618,1000,379],"longtask_supported":true,"longtask_count":9,"longtask_max_ms":3210,"longtask_total_ms":24540}
-   READING agents 最大间隔 5661 ms（2 倍正常间隔 2000 ms） 超；窗口内请求 10 次
-   READING longtask 最大 3051 ms、36 次、合计 76305 ms
-   READING agents 最大间隔 5377 ms（2 倍正常间隔 2000 ms） 超；窗口内请求 6 次
-   READING longtask 最大 3210 ms、9 次、合计 24540 ms
- G12_READINGS {"scenario":"flood","pushed":0,"lastSeq":100002,"seconds":"19.3","peakEvents":20001,"finalEvents":10020,"peakNodes":55,"finalNodes":55,"peakCliNodes":14,"finalCliNodes":14,"pagerCount":1,"bound":20100}
- G12_READINGS {"scenario":"late-order","pushed":0,"lastSeq":30002,"seconds":"5.0","peakEvents":20001,"finalEvents":10006,"peakNodes":55,"finalNodes":55,"peakCliNodes":14,"finalCliNodes":14,"pagerCount":1,"bound":20100}
- G12_READINGS {"scenario":"toggle-storm","toggles":55,"mismatches":0,"maxNodeDelta":42,"finalMatch":true,"finalEvents":6002}
- suite.renderer_flood_stress.loadavg_start=2.75 3.73 4.11
- suite.renderer_flood_stress.loadavg_end=2.68 3.56 4.03

原始动作diff包含标准补丁上下文空格，作为gzip原样归档，避免文档whitespace闸误把补丁上下文当尾随空白；解压SHA登记于actions/assertions.json，无原文归一化。

## 独立复核 PASS 后的非阻断事项补件

组长受审tip9f0145ec／门源4a91dba1独立复核PASS（冻结报告ea191ae4956b598302ebf9ffbb6159308b9c550b），本次追加测试93f16d879及后续DPR测试85474d58d与独立证据，产品未变。新增CSS变量精确断言后四版本正向各38/0，m2-viewport各rc1、35/3，Chromium153旧刀rc0原件保留。登录过滤实际源于会话页闭合更多中的cliViewBtn，登录无对应触发元素；三引擎登录首屏过滤前后5项相同、各44px。完整说明、canonical新门及复核入口为 docs/reviews/mobile2-followup-20261122/REPORT.md、VERIFY.py。原证据固定旧源，未改写或重新计账；旧VERIFY仍在原tip运行，新VERIFY同时复核两份证据。业主预发iPhone目视仍待执行，不部署、不推main。
