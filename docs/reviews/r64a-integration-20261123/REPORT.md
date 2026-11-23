# S-R64A-INT 第一段集成交审

基工蜂 wego-ai/dingwei main `2c16b482f210a4a454032aff9353a113cf5510fc`，集成分支 `coder56solzzc/r64a-integration-20261123`。只并两个冻结件，保留原提交历史，不抬版本、不出发布制品、不部署、不推 main。helper 返工件未并入，第二段另令。

## 精确输入与合并

| 顺序 | 冻结提交 | 独立复核 | 本段 no-ff merge |
|---|---|---|---|
| 1 S-MOBILE-2 | 80ce1356261ae038eaffb3d90e96bb816a5e26c6 | 76ec27282848c288f1e52f76c40fc434b6679036 | 643fd6b84e808610c790ce49bb2ce10839f024e4 |
| 2 S-R64A-FIX | 74311126a776759078d2200668d6aa2580f9c5f8 | 66d8483656fbb1ef217a287ea54b9a90dc74f4ed | 4e67bae4f6733c08d4483db20c1b1ec58f23535e |

所有产品/测试门固定组合源 `4e67bae4f6733c08d4483db20c1b1ec58f23535e`，tree `16080e1dc3c27d13d5b9f8d15c670532c49e015c`。之后仅集成 OpenSpec 流程记录和本报告/证据；没有冲突解法或额外产品/测试修补提交。MERGES.json 保存父链、文件集合与被测源哈希。

## 冲突与语义逐处核查

文本冲突 0；两个冻结输入相对各自基线的改动文件交集为空，并非仅“自动合上即通过”。

| 接口面 | MOBILE-2 | FIX | 组合判断 |
|---|---|---|---|
| Console/抽屉/主题/键盘视口 | console_auth.go 的 HTML/CSS/JS | 无 Console 文件改动 | 集成 Console 字节等于80ce；桌面/手机与DPR仍由原注册门覆盖 |
| View/历史分页/输入权限/状态 | renderer-canary-sse.html + 原回归动作 | 无 View 文件改动 | 整个 view-service 相对80ce零差异；历史游标、权限判定协议未被FIX改写 |
| 回程投递展示 | 既有显示/滚动 | reply_to_origin 传当前冻结 job.sourceAgentID | FIX只补 durable 来源，不改 Envelope 目标、kind、正文及前端字段协议；不引入同名补查 |
| Console与CLI数据库访问 | 正常Hub运行访问不改 | dry-run专用 OpenSQLiteZeroWrite；apply/普通OpenSQLiteReadOnly保持行为 | 不把归档只读方式扩到Console写操作，迁移/权限/列表逻辑不改变 |
| 桌面/页面旧动作 | 两件Mobile测试自身已有工具/滚动路径更新 | FIX无浏览器测试改动 | 原动作更新照单并入，没有因集成删断言、改阈值或缩小runner |

关键产品文件分别逐字比对80ce/743，均与对应冻结输入一致。VERSION仍 **0.2.3.43**；VERSION、build.sh、go.mod/go.sum及tools/sessionhelper相对2c16零差异。受审helper `14e85c79` 不是本段祖先。没有调用build.sh生成发布件；浏览器/Go测试自身的临时测试Hub编译不作为制品。

## 必跑门

完整 canonical rc0（helper 两profile各1299、Python27文件/shell2套）；三包PG strict均rc0；正式浏览器runner **59/59套、aggregate_rc=0**；OpenSpec strict **59/0**。命令、UTC、耗时与退出码见GATES.json/BROWSER.json/browser.receipt。

- cmd-workpulse：顶层 {'pass': 185, 'fail': 0, 'skip': 8}；含子项 {'pass': 297, 'fail': 0, 'skip': 8}。
- internal-m8：顶层 {'pass': 1007, 'fail': 0, 'skip': 27}；含子项 {'pass': 1684, 'fail': 0, 'skip': 45}。
- internal-store：顶层 {'pass': 432, 'fail': 0, 'skip': 5}；含子项 {'pass': 705, 'fail': 0, 'skip': 5}。


UID1001，隔离HOME；Go1.22.2，HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、GOMAXPROCS=2。清除继承 SH/DW/DINGWEI/WP 与生产DSN。Go缓存复用仅为测试依赖，测试DB/监听由夹具在隔离临时目录/loopback创建。每包不选-run、count=1；SKIP逐名逐原因见SKIPS.json。

正式浏览器命令只有 `python3 tools/run-browser-regressions.py --receipt ...`，无选格或更换源文件；套件列表与80ce/2c16的runner一致。Playwright1.56.1/Chromium141，固定已装缓存；host requirement跳过仅跳ldconfig检测，runner仍实际启动并逐套运行。浏览器环境/覆盖项与压力时loadavg均入receipt。选格反事实诊断不冒充正式门。

额外WebKit按S-MOBILE-2既有口径：Playwright1.63.0/WebKit26.6，固定MiniBrowser与本地库封装，无系统安装；393×852 DPR3；正向手机38/0、r15锚点≤2px，19把手机注册刀各rc1并命中对应业务红句。r15六刀由正式runner在Chromium运行，不误报成WebKit刀。另以Chromium153跑手机正向38/0与m2-viewport刀rc1，红于键盘resize后 --mobile-vv-height 等于 visualViewport.height。

19刀用原注册JS临时副本，只调整夹具路径及遇首个失败即退出（沿用既有replay做法）；不删改业务断言。WEBKIT.json记录原始命令、engine/version、退出码和首红句，防止把参数/环境红或错格红计入19把业务红。

## WebKit首轮37/1：保留失败并追基线

1. 首轮WebKit26.6手机正向rc1、37/1：393×852的既有scroll格读到 `{found:true,scrollTop:0,scrollHeight:15263,clientHeight:672}`。这是测试在DOM内设scrollTop后的即时读数，不是wheel事件。第二轮完全不改产品/注册测试、同环境原样跑为38/0。76ec组长报告此前已登记同形37/1后重跑38/0的时序波动，此处不以该历史结论替代本次核查。
2. 先按同一滚动函数/同一正向断言，在eb1d47a6、80ce1356、集成源各3次诊断：自然初始状态共9/9绿（SCROLL_CONTROLS.json）。诊断仅选393滚动格并初始化Console页；所有三个产品树使用同一测试派生脚本SHA，不作为正式全量门。
3. 匹配首红初始 `scrollTop=0` 的受控条件后，三树均在**原即时正向断言**红，300ms后实际都已滚动：eb1 0→15569，80ce/集成0→14591；三者CSS均为 `scroll-behavior:smooth`（SCROLL_TIMING.json及原日志）。既有r63滚动断言本就未等平滑滚动完成，具有同形的即时测量竞态；没有调低scrollTop>0断言，也没有改产品CSS。匹配条件下基线同红，未满足“基线绿→回归二分”的前提，因此未启动首坏提交定位。这个控制实验支持已有即时滚动测量竞态；首轮未受控失败的完整因果溯源仍受原始日志保留限制，不声称已找到新产品回归。
4. UI/注册测试输入与冻结80ce逐字相同，FIX没有Node自托管夹具所读的UI输入变更；全量正式runner与补充正向/变异分别记录，不以重跑掩去首轮观察项。

**证据保留限制：**首轮完整stdout在补跑时被本席覆写，这是本席日志保留错误；FIRST_WEBKIT_RETAINED_EXTRACT.json / INITIAL_WEBKIT_INVALID_NAMES.json 只保留当时实际记录的engine、rc、耗时和FAIL摘录，明确不是完整原始stdout。后续各轮原始日志与反事实对照独立保留。复核者可独立使用replay诊断；此限制不隐去，也不拿摘录冒充完整原日志。

另：本席补跑脚本首次名单解析误把逗号当名称，产生unknown mutation，未计业务红；后以注册数组的字面解析重做。全量继续失败的诊断版本因会串联后续超时而主动停止，正式19刀采用既有fail-fast方式；三把旧刀的预期文案映射首次写错，核对源码后单独复跑确认。相关INITIAL/ABORTED/EXPECTATION_MAP记录是调试读数，不算产品门。

## 交付与后续

仅两个merge与集成文档；没有新增产品修补、版本变更、helper合入或部署行为。OpenSpec集成流程change使用skip_specs=true，因为本段没有新产品规格增量；原mobile2与r64a-fix规格保留。正式发布构建、版本0.2.3.44与helper返工合入均留第二段。

自测交审，不自签验收。WebKit首轮观察与原日志保留限制提请复核席明确核收；手机真机目视仍由业主按既有口径验收，本机仿真不代替真机。
