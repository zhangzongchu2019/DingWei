# S-R64A-COMPOSER-FLOAT 作者交件（含历史补充二／三，待独立复核）

基r64a发布锚81b52f2fb157d4f76a69bdecb5cf23532981f2b9，版本保持0.2.3.44。**产品仅renderer-canary-sse.html一个文件**：修复隐藏标题栏后的网格轨道，并按组长补充二加入有界首屏历史补足、补充三合并相邻缺史标记。不改变Console Go、后端协议、数据库、既有缺史文案，不部署或推main。

产品最终锚965fdd5d9，浏览器测试源码锚18ed77b1e（此前Go/helper门来Go/helper源4b79ff024，最终浏览器测试源18ed77b1e（只差两个旧浏览器夹具），产品/Go/helper字节完全相同）；交付tip只在其后追加证据与规格。产品SHA256 **b180987efb7cb1d3ec747b372ff6f374e724950c335033b77949b9c4361e6e58**。此前两行CSS件f4d9e04b5／2252388e…、补页件1702b051a／db5ad32a…均仅是中间轮，不是本次最终热修字节。

## 1. 布局根因与修复

MOBILE-2的12cc1df950在renderer:295隐藏`body.console-view header.topbar`，但.app:60仍保留auto 1fr auto三个轨道。隐藏header后只剩main/composer两个在流元素，main误占auto轨道，composer误占1fr轨道。短历史时主区按内容缩小，剩余空间被放进页脚内部，状态栏/输入框仍在页脚顶部。长历史撑开主区，掩盖问题；独立页header仍在，三轨与三个元素匹配。

修复只在隐藏header的同一条件下把.app改为minmax(0,1fr) auto。历史区占余量、输入区按内容定高；没有恢复重复header，也没有用fixed输入盖住历史，MOBILE-2原有40px目标、权限、灰态、可视高度与工具入口保留。

### 1280×900高度链（Chromium141，CSS px）

Console html/body/main均900；tabs41；panes与iframe859；renderer html/body/app859：外壳到iframe高度链本身正常。修前grid为约116.94／742.06／0，main仅116.94、composer高742.06，输入内容距底多582.0625px；修后grid为699／160，composer恢复160，额外贴底差0。r63有46.59375px header、652.40625px main与160px composer，额外贴底差亦0。

**只测footer.bottom会漏掉本bug**：修前被撑高的footer底本来已在视口底。正式回归同时检查composer-inner.bottom加原footer下内边距与iframe底之差≤2px、footer底、iframe/外壳矩形、长历史真实滚动、无横向溢出。保留桌面18px、手机5px的原设计下内边距，不将原有留白算成空浮。

原始矩形/计算样式见evidence/HEIGHTS.json和final-layout各RESULT.json；各层均量到html/body/app/header/main/timeline/composer/input。

## 2. 首屏历史补查与现场证据边界

组长转prodops聚合（dw-dlv_c081ace7da2a3d59e0fa827ce48003e0，原现场抓取UTC未附，本席未独立访问现网）：两次history均HTTP200，k31响应97290B、qwen87503B；同参数重建均100原始事件、has_older=true、gap_before=false、100个agent_capacity gaps。qwen为97 state_change＋3 tool_call，没有assistant_text；k31为94 assistant_text＋6 state_change。qwen自00:14Z起9436个事件、基本为状态。完整非正文输入保存evidence/SCENE-METADATA.json。

r63与81b的startApp都在SSE打开或2.1秒上界后主动await loadSessionHistory，再refreshStatus/startViewRefresh，不靠手势加载首屏。正式Network记录证实：合成Hub有短页时，首次history在翻史手势前HTTP200；“没发首屏请求”未复现。用户看到缺口提示来自`_history_gap`或history的gap_before/gaps/代际变化，提示本身不能证明没有发请求。该提示文案本修不改。

现场qwen形状能解释“加载了100条却没有正文”：原始事件条数不是对话条数。因此补充二要求的首屏可见内容补足纳入产品，而非靠CSS假装找回数据。

## 3. 有界补页行为

- 初次history成功后、输入授权刷新完成后，后台补更早页；输入授权/草稿不等待补页。
- 当前阅读投影中不足20个非空用户/助手正文区且has_older，才继续。工具、状态、缺口提示、关闭的offturn内容不算正文；计数是可滚动阅读的正文区，不要求20条同时处于屏幕像素内。94个同回合片段通常只有一个正文区。
- 最近页＋后台补页合计至多5页；初次history开始计8秒预算，每请求至多2.1秒，timeout覆盖响应headers及JSON body。预算约束发页与可取消网络等待，不能抢占浏览器同步渲染。
- 初页失败、补页失败、游标无进展、时间/页数耗尽、用户在时间线交互均停止自动补页。手动上滑仍用原路径/游标/锚点；不自动重试错误、不改权限、不重置输入。
- **不是保证总能补出20条**：五页通常最多500原始事件；若前面9436条大量状态，预算内仍可能没有正文。保留上滑入口；按可读事件/回合的后端语义分页、状态合并或保留策略应另单，不扩大本次单文件热修。

旧r15错误提示断言检出了初页失败后SSE提供游标、误触发补页的问题，1702b051a增加initialHistoryLoaded成功门；原“初页失败应刷新”的断言保留且通过，没有改文案掩盖问题。

## 4. k31的94片段形状复现

在r63、81b和最终产品、Chromium/WebKit上造94 assistant_text＋6 state_change＋100 agent_capacity gaps：

| 归属形状 | 投影 | 正文保留 |
|---|---|---|
| 94片段同turn/delivery | 1个回合正文区 | 94个片段标记全部在正文 |
| 94片段不同turn/delivery | 94个回合正文区 | 94个标记均在 |
| 94片段无turn/delivery | 既有1个offturn折叠 | 点击展开后94个标记均在 |

两版与最终版一致，未发现仅因gaps数量或MOBILE-2吞掉94片段的回归。不能仅据assistant_text=94就期望94条独立对话。本修不拆散原有回合分组或强行展开offturn。现场究竟属于哪一类仍需身份形状聚合：已请求prodops给有无turn/delivery、distinct turn/delivery/item数量与正文长度，不出正文或完整ID；未把合成形状当现场定因。若后续证据显示不同回合被误并，再按证据追加处理。

补证追加（组长转达prodops现场只读聚合；本席未访问现网）：k31首屏94条assistant_text的turn_id、delivery_id均非空，distinct turn＝1、distinct delivery＝1、distinct item＝1；每段1～9字节，p50＝2字节，合计250字节。由此，该现场页符合上表“94片段同turn/delivery”的形状，“同一回合流式片段合成一张卡”的解释已有现场聚合支持，首次交件中这项“仍需身份形状聚合”的边界现予闭合；不能把94个流式片段数当成94条独立对话数。该聚合不外推为整段历史完整或容量淘汰内容已恢复。本次仅追加此文档与清单，不改产品/测试、不重跑门，最终renderer仍为b180987efb7cb1d3ec747b372ff6f374e724950c335033b77949b9c4361e6e58，原正反读数继续适用。

## 5. 正向、基线与撤修

evidence/final-layout：两引擎各12格（1280×900、1440×900、393×852 DPR3；一条短历史／150条长历史；生产Console模板的真实iframe／独立renderer）。r63各12/0；81b各9/3，恰为三短历史嵌入格；最终各12/0，最大额外贴底差0。撤两轨规则各rc1、9/3，同三个格红于composer input bottom must meet viewport；删首屏调用各rc1、12红于initial history MUST load actively，未以超时或环境错误充数。

evidence/final-history：两引擎各7格（稀疏首屏、页数上限、时间预算、已有20正文、k31三形状）均rc0；两版旧锚的稀疏自动补页格均rc1，证明旧版确无此能力；k31三形状在两版均绿。四把保护刀每引擎均rc1且红在对应判据：

| 刀 | 红句 |
|---|---|
| drop-fill | sparse initial page MUST automatically fetch older readable history |
| drop-page-bound | initial history MUST stop after five total pages |
| drop-time-bound | history fill total time budget MUST abort the slow final response |
| block-input | input authorization MUST complete before held background history fill |

最小证据命令：`node view-service/renderer-composer-bottom-regression.js`、`node view-service/renderer-initial-history-regression.js`；WebKit加--webkit与现有启动封装参数；--source-ref／--case／--mutate组合及原始UTC/rc/红句均记SUMMARY/MATRIX。全量runner不选格，三个新套件登记后共62套。

## 5a. 补充三：相邻缺史标记

按dw-dlv_5fac708e56a290254596f81dae1de9dc新增标记类别和来源条目计数，在既有时间线MutationObserver内合并**直接相邻**的标记，再更新历史首元素观察。保留第一行、累计来源条目计数，不改原文字、不删除历史事件、不跨越正文；回调下一轮没有合并即稳定，计数属性变化不在childList观察范围。

两引擎各四格和撤修证据为evidence/final-gaps（HTTP/SSE合成；正文隔开为明确DOM边界控制）：

| 输入 | r63与81b | 修后 |
|---|---:|---:|
| 单页gaps数组100项 | 1行 | 1行 |
| 100个实时_history_gap状态事件 | 100行 | 1行，来源计数100 |
| 五个相邻纯控制页，各gaps=100 | 5行 | 1行，来源计数500 |
| 可见正文隔开两个标记 | 2行 | 2行，正文保留 |

计数仅记录合并的来源条目，可重复，不表示唯一缺口段数，因此不显示“共N段”。相同gaps可能跨页重复，不能把500当作500个独立缺口。

因此逐实时缺口一行是既有行为，不能把gaps数组100项说成必画100行；新补页会增加跨页标记，已一并保护。撤merge函数后两引擎各rc1：实时和跨页红于“adjacent history gap notices MUST coalesce”，单页和正文边界对照仍绿。既有“这段历史未保存”字串完全不变。

## 6. 删改的旧断言／动作原文对照

产品没有删除历史/错误分支或改消息文案。旧console-mobile等无关脚本不变；**r15调整短页夹具和一个请求序列断言；timeline-order/epoch-order保留手动场景并新增默认自动补页场景**，完整原文diff为evidence/R15-ASSERT-ACTION-DIFF.txt：

| 原文/动作 | 最终 | 原因 |
|---|---|---|
| 短页首屏单条eventRow(101)，或空控制页 | 最近501后依次401/301/201/101，前四页纯控制；第五页仍是原单条101或空页 | 先自然走满五页自动预算，再验证原手动短页/空页手势，不能让自动预取替手势断言“代做” |
| short高水位200；短empty时SSE仅注释 | short高水位600；所有short模式SSE仅注释 | 与新增501～600序号一致；隔离短页手势，不用另一条live正文撑版面；默认长页/live201格不变 |
| assert.deepStrictEqual(seenCursors.slice(startRequests),['latest','101'],'short-page paging must use one exclusive cursor request') | 期望['latest','501','401','301','201','101']，文案“bounded initial fill plus short-page gesture must use each exclusive cursor exactly once” | 背景五页＋原手动页各游标严格一次，保留exclusive判据 |

timeline-order/epoch-order原来无条件等待historyOlder可用再滚动；新默认自动补页会读完这些很小的夹具，使按钮正常变为disabled。首轮全量因此60/62；已用原脚本字节＋81b renderer独立复现两套基线rc0，证据BASELINE-ORDER.json与raw/final-baseline81-*。最终不是删掉排序判据：默认格直接验证自动补页后的原排序；另在首个history响应暂停时真实点按timeline（触发产品既有的停止自动补页规则），放行原HTTP响应后执行原等待按钮、真实wheel与全部排序/跨代次断言。timeline每轮同时跑auto/manual；epoch在其基线已有return之前新增两格，未把原return之后不可达的分支冒称实跑。完整动作diff见ORDER-ASSERT-ACTION-DIFF.txt；旧assert表达式全部保留。

其余原r15 assert行保留，包括tap不请求、真实wheel/touch、空页、时间顺序、配对去重、≤2px锚点、失败重试与401/404/500初页刷新提示。新增三套件不取代原套件。

## 7. 门、SKIP与异常记录

最终门以evidence/GATES.json及raw/final-*为准，Go/helper源4b79ff024，最终浏览器测试源18ed77b1e（只差两个旧浏览器夹具）；普通用户UID1001、隔离HOME、剥继承SH/DINGWEI等业务环境；PG strict=1、短TMPDIR=/tmp。完整run-build-tests、m8/cmd-workpulse整包、未选格62套Chromium、OpenSpec strict，以及WebKit新格＋MOBILE-2原38格＋r15分页。WebKit不是全62套：统一runner现接口及旧套件硬接Chromium，独立相关格覆盖实际26.6，不能冒称全套WebKit。

最终读数：

| 门 | 读数 |
|---|---|
| 完整scripts/run-build-tests.sh | rc0；claude/codex各1344/1344，99文件；python27、shell2 |
| internal/m8整包 PG strict | rc0；JSON pass动作1684、skip45（含子测试） |
| cmd/workpulse整包 PG strict | rc0；JSON pass动作297、skip8（含子测试） |
| 未选格Chromium全量runner | **62/62套rc0**；attempt2，首轮60/62分列保留 |
| WebKit26.6 | 新布局12/0、补页7/0、缺口4/0；原MOBILE-2 38/0、r15分页rc0（锚点0.27px） |
| OpenSpec1.16.0 --all --strict | rc0，61/0 |
| 布局／补页／缺口撤修 | 双引擎均业务红，细句见三套SUMMARY/MATRIX |

原C2套件仍打印T-166四条已登记KNOWN-DEFECT，形态变化0；保留且不计为新红，没有把suite rc0冒称无既有缺陷。Go/helper门取4b79ff024，浏览器最终门取18ed77b1e；SOURCE-COHORTS.json与VERIFY核两者只差两个旧浏览器测试文件，HTML/Go/helper字节相同。Go内部SKIP逐名及原因见evidence/SKIPS.json，真实现网、真实手机目视/CLI未在本机授权执行；本机截图/HTTP数据全部合成，现场聚合另列。

开发/中间轮分列保留：隔离HOME首轮漏PLAYWRIGHT_BROWSERS_PATH导致rc3；第一轮bootstrap负测因无截图时证据目录未建导致ENOENT、已修测试；WebKit Touch构造器不兼容、改仓内已有的方向性Event写法；新增补页后原r15短页手动前提不再成立，按第6节改夹具；初页错误提示原断言检出成功门缺失、已修产品。原始日志保留，不把这些红当业务撤修红或最终绿门。补充三首轮浏览器60/62的原日志另存attempt1；只改变上述两套测试动作后重跑全量，产品未再变化。早期只含CSS、未含补充三或运行途中扩范围的门均为中间轮，不作为最终产品门。

## 8. 截图、SHA与交付

PNG只登记SHA256和尺寸，evidence/PNG-SHA256-DIMENSIONS.json；保存前和登记时核长宽≥64，均完整视口，不在对话打开。正式修前/后：evidence/final-layout/chromium-before/1280-short-embedded.png与chromium-after同名；1440／393与WebKit路径同形。原开发轮PNG与日志另留，正式判据看final-layout/final-history。

最终renderer SHA256：**b180987efb7cb1d3ec747b372ff6f374e724950c335033b77949b9c4361e6e58**。原r64a：d7fbb9e0cf0d4acb9903ed1e9ac00221a01dc6adc7230994558936a0e567b336；r63：446c52d75fa97e099597c9602c412fe0c24fb6bec8b2782ab1a4721b7164c07a。完整commit/tree/blob与行号见SOURCE.json、SOURCE-LINES.txt，COLLECT.py可重建。SHA256SUMS与DRAFT-SHA256SUMS覆盖证据及OpenSpec草案，VERIFY.py核作者件完整性，不代替qwen独立复核。

文案建议（本修不实施）：区分已因容量淘汰、尚有更早页未读及完整性未确认；后续可显示“已读到X条可读对话/仍有更早记录”，不得将加载完成冒称历史完整。语义分页和状态事件保留成本应另立单。

交审后热修仍由组长另行安排。现有Console/iframe页面不会自动替换已加载脚本，热修效果需页面重新加载取得新renderer；页脚仍显示现网81b锚，文件以本报告SHA另核，不把本件当Go版本升级。

完整源坐标：

- 产品：`965fdd5d9b94d44bc25d2ba6f7e4de64a398ad87`，tree `900d4194b772e1647eb47eb7c99a7c4067cc24b7`
- 浏览器测试：`18ed77b1eb2604af2804b49e9d98e1fb373bb289`，tree `6084b95bffaefc27b8b04c9ff53984cb2862e2cc`
- Go/helper门：`4b79ff024a14ffdb7bf89e71f99623abf762d721`，tree `e77f5d33d664535d1bff48a95582702eaa7ecb69`

原始文本日志统一以.log.gz无损入库，避免仓库*.log忽略规则漏件；每份均在SHA256SUMS登记。
