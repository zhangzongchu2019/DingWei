# S-R65-CLOSEOUT B：方案甲第1～3步

基r65交件 `5439ddb112c65e38668d389c7df8f00d6193797f`，产品锚 `48a4affa929038f4b71fc5c1cc36b9227af84340`、0.2.3.47。只写docs/OpenSpec，未改产品/测试/helper/版本/迁移或重新构建发布件；第4～7步留组长。本报告与A只读复核两条分支独立交件，不推main、不触现网、不升级席位。

## 第1步：逐条清账

19项变更、202条任务，168已勾、34未勾。逐条原行/原文/状态/原hash与Git证据见TASK-AUDIT.json、TABLE.md；每份tasks末尾追加本次交接，不抹旧事实、不增加假完成。原r64c的17项按其不可变清账链重新读取；新增B/EXT按冻结实现、r65集成全门和qwen独立复核证据核。全局原checker377坐标与本次TABLE另跑checker，必须均missing0。

B末项T-06包含规范门、独立复核、真实飞书、三席升级；前两项已有证据，但后几项未做，保留整项未勾并写拆分交接。EXT末项T-05含真实窗口，亦保留。现场SWITCH_PASS和helper目录登记均不作为业务验收；不把“尚未升级”改写成已升级。

## 第2步：归档名单0；未归档19

|变更|未归档原因|
|---|---|
|agent-http-mcp-gateway|真实外部端收回复/自主循环互操作及订阅取舍未齐。|
|composer-bottom-fix|业主桌面/手机目视T-07未回写。|
|external-mcp-target-reply|真实外部Agent/旧新helper席位授权窗口及升级尚未执行；交件/集成独立复核不替代。|
|external-send-result-b|生产B开关未开；FB-B-LIVE三格、三席升级、生产unknown SLO未执行。|
|feishu-account-observation-b|FB-LIVE-01/02/03真实窗口未执行。|
|feishu-agent-sticky-default|真实桌面/手机复制、重启/迟到矩阵和专项独立验收缺口仍在。|
|feishu-reply-route-a|FR1-LIVE-01/02/03未执行，现场FR1仍关。|
|feishu-visible-return-address-a|业主私聊头及群聊/相邻提及实样验收待授权回写。|
|hub-graceful-shutdown|T-11完整HLC独立QA/发布范围未补齐；保留既有交接。|
|mobile2|真实iPhone目视待业主，WebKit不替代。|
|pwa-console-entry|iOS/Android实际安装、冷启动、退出撤销真机格未执行。|
|r1-identify-high-risk-changes|真实提供方ACL/双端评论/隔离MR独立QA未齐。|
|r11-freeze-legacy-console-spec|业主只读旧列表及LCS-S003/006与预发缺口。|
|r5-render-openspec-readonly|真实仓库获权/失权CSR矩阵及授权预发未齐。|
|r6-coordinate-review|真实Git/独立主体QA及预发出站/提醒验收未齐。|
|r62-live-consent-targets|指定0116/0117组合专项独立复核闭合坐标仍缺，保持原待办，不拿本次通用发布替代。|
|r7-confirm-immutable-version|真实提供方/ACL/策略接线、QA、预发未完成，bridge边界不变。|
|r8-evidence-driven-change-lifecycle|真实审批/PM/委员会/可信主体事实与独立QA/预发未完成。|
|r9-pm-decision-request|专项独立验收后预发/生产GO与切换就绪未齐。|

没有全部已勾项，未调用archive。archive原目录逐字节不变，无新主spec，Purpose占位句/context补写不适用；不是跳过本可归档项。CHANGES.json附每项剩余任务编号和责任交接。

## runbook补充（仅文档）

- HUB-RELEASE-ORDER.template.md：官方golang.org/toolchain go1.22.2＋实际readlink＋Go二进制SHA硬前提，明确Debian/Ubuntu补丁版同go version仍会产出不同字节，不迁就差异改预期SHA；引用qwen O-1不可变证据及prodops官方复打记录。
- 新HUB-ROLLBACK-SYSTEMD.md，并由发布模板链接：获批回退内先保存失败status/show/journal/receipt，核回退版本/数据库/B隔离及无遗留写者，再对唯一批准的Hub unit执行reset-failed、读回，再依执行单启动旧件和全门验证。禁止全局reset/改限频/循环重试。此次只写步骤，未运行系统操作。

## 第3步：门读数

完整原文、命令与逐门UTC/rc已收齐，见evidence；规范环境为普通UID1001、剥继承env、隔离HOME、lock venv、短TMPDIR、TZ=UTC、PG strict1/skip_ok0。九包含runbook七包＋m8＋version；cmd/workpulse整包不选例。完整run-build-tests实际执行，不以Go包代替。具名SKIP由GO-SKIPS.json/SKIPS.md与原文逐条给出。

结构strict首条命令因白名单PATH没有openspec入口报FileNotFoundError，保留strict-path-attempt；换为原钉版OpenSpec1.16.0绝对入口后rc0。未改spec或判据来掩盖环境错误。

### 最终门读数

- 完整run-build-tests：rc0，585.182s；claude/codex各1368/1368、inventory100；其它Python27件313例、shell2件；无unittest SKIP。末行BUILD_TESTS_OK，完整原文helper-all.log.gz。
- 九Go整包：rc0，911.796s；含子例3203 PASS/42具名SKIP/0FAIL；顶层1784 PASS/24 SKIP。每个包的终态均pass；没有PG不可用降级，理由逐名在evidence/SKIPS.md、GO-SKIPS.json。
- OpenSpec1.16.0 strict：最终68/0、rc0；门前与交付前两次均通过。
- 原check_coords：377 checked/0missing；本次202任务逐条表＋qwen独立复核＋A结项复核共204 checked/0missing。checker源码未改，只给本次调用指定TABLE。
- A复核tip9356e7a3569e57650fab4426af0a37f5305fc183，远端原行在evidence/A-LS-REMOTE.log；A/本树产品、测试、helper字节相同，故共享本次实际canonical门，源零差异证明在A-B-SOURCE-SCOPE.json。

本次无归档、无新主spec，无新编译制品和helper包上传/安装。原r65冻结交件与产品锚不改写；B末项与EXT真实窗口继续保持未勾。最终分支tip/tree在交件回信和ls-remote给出。
