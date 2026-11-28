# S-R67-CLOSEOUT B — 方案甲第1～3步

已完成清账与门，**归档0、未归档21**。未推main、未做镜像/rulings/部署/重启/helper登记或升级；方案甲第4～7步由组长做。只有A结项复核PASS（r67现网SafetyHold＋㊿-补195裁定五MANUAL_ACCEPT），不把运维收口当macOS Safari或任何专项业务验收。

## 坐标

工蜂 wego-ai/dingwei，分支 `qwen38mvb4/r67-closeout-20261127`。基r67发布/集成tip `09952ed533324cf8ae290921dfb2151a3a465298`；发布SOURCE `147a1cfcde249bba2208d41a3f565f0ab95621ae` /0.2.3.49；main入场 `bce1e1ee2eba1dfd9a003d5886ebab37a78f1956` 是SOURCE祖先（实测）。A `review/qwen38mvb4/r67-closeout-review-20261127 @ 138ced6f77997cd122cb4836915435352f4b51d9` PASS（一项证据限制：43-ID集SHA无法由Git证据复算，见A §6，非缺陷）；被审ops证据实取tip `a08f13275b9f7d12fb59107fe01ba07603569d26`（派单钉aee76272/终读90e98eb0均为祖先）。B仅docs/OpenSpec变动：相对基线仅docs/openspec（清账/交接/教训31件＋2875/−0，另本目录报告与证据随收尾提交追加），非docs/openspec差异0，openspec内仅tasks.md追加，archive与specs树零变化，运行时/测试/helper/版本/迁移源零差异。

## 清账与归档判定

21个未归档目录逐项读tasks，共212条=176已勾+36未勾。逐条原文、原行号、原checkbox和证据坐标在TASK-AUDIT.json/TABLE.md。旧20项与r66清账TASK-AUDIT逐条原文/状态比对**零漂移**（含7条缩进子任务：hub-graceful-shutdown T-03.1～.5、r9-pm-decision-request T-03.1～.2）；r67源码范围仅view-idle-stream（含HTTP/2测试补件），未带其余真实窗口/提供方缺口的新验收。view-idle-stream新6条：T-01/02/03/05/06已勾（实现报告/集成报告坐标），T-04未勾——独立复核PASS（1d5c31611a071ea634500a1c06242e23c5b57172）与r67现网切换（SafetyHold后裁定五MANUAL_ACCEPT）已完成，但macOS Safari原机现场确认未做、nginx运行时未现场核验，混合任务整体不勾。所有任务原文字节保留，只追加本轮交接，不擅改状态来促成归档。

21项均至少一条未勾，**无全部完成的变更**，故不调用archive（ARCHIVE.json记录eligible/executed均空）；archive原树零变化。本轮没有新主spec，也没有归档新生成的Purpose占位需回写。未归档名单/原因如下，完整责任与下一步见HANDOFF.md及各tasks交接。

|change|未勾任务|原因|
|---|---|---|
|agent-http-mcp-gateway|T-04, T-10, T-13|真实外部端收回复/自主循环互操作及订阅取舍未齐；由组长/QA另排真实SDK与许可窗口。|
|composer-bottom-fix|T-07|业主桌面/手机目视仍pending；运维硬门和WebKit不替代业主目视。|
|console-safari-ux|T-04|macOS Safari安装提示、更新按钮、输入框三项现场实测未做（r67派单明示仍未做），不能以WPE或SWITCH_PASS/MANUAL_ACCEPT替代。|
|external-mcp-target-reply|T-05|真实外部Agent及旧新helper业务窗口/三席升级未闭合，需组长另排。|
|external-send-result-b|T-06|B仍关、三席未升级、真实飞书/SLO未验；r67为Hub+View发布，未登记/未推helper包，不以同号版本视作升级。|
|feishu-account-observation-b|T-07|FB-LIVE-01/02/03真实飞书窗口未执行；由组长安排业主/QA。|
|feishu-agent-sticky-default|T-08, T-09|真实桌面/手机复制、重启/迟到矩阵及专属验收缺口沿前次交接，未有新独立闭合。|
|feishu-reply-route-a|T-08|FR1-LIVE-01/02/03真实灰度未执行，FR1仍默认关/operation0；由组长另排。|
|feishu-visible-return-address-a|T-07|业主可信飞书私聊头实测及授权群聊/相邻提及实样未执行，不以非阻断运维收口冒充业务验收。|
|hub-graceful-shutdown|T-11|完整HLC独立QA/发布范围未补齐，既有S011只补T-10；沿组长原任务边界交接，不假勾。|
|mobile2|T-10|真实iPhone目视未回写，双引擎自动化不代替真机。|
|pwa-console-entry|T-10|iOS/Android物理安装、冷启动、登录/退出撤销未执行；自动化已完成但不替代真机。|
|r1-identify-high-risk-changes|T-03, T-05, T-08|真实提供方ACL/双端评论与隔离MR独立QA未齐；当前stub不算接通。|
|r11-freeze-legacy-console-spec|T-05, T-07, T-08|业主只读旧列表未实施，相关S003/006与预发未齐。|
|r5-render-openspec-readonly|T-07, T-08|真实仓库获权/失权主体CSR矩阵与授权预发网络/审计验收未齐。|
|r6-coordinate-review|T-07, T-08|真实Git/独立权限主体QA与授权预发出站/提醒验收未齐。|
|r62-live-consent-targets|Integration-follow-up|指定0116/0117组合后独立qwen专项复核坐标仍缺；保留GuardTx最后只读门，待组长补派或调整专属验收责任。|
|r7-confirm-immutable-version|T-03, T-04, T-05, T-06, T-07, T-08|真实提供方/ACL/版本策略接线、QA及预发未完成，bridge默认503。|
|r8-evidence-driven-change-lifecycle|T-03, T-08|真实审批/PM/委员会/可信主体事实和独立QA/预发未完成。|
|r9-pm-decision-request|T-10|独立验收后预发/生产GO及切换就绪未齐；通用r67发布不冒认R9专项验收。|
|view-idle-stream|T-04|macOS Safari原机现场确认（空闲后发信实时输出）未做，nginx运行时未现场核验；独立复核与现网切换完成不替代业主现场业务验收。|

## 本版三条runbook教训（只改文档）

1. **R67-O1**（docs/runbooks/HUB-RELEASE-ORDER.template.md 新增节）：切后heartbeat门须等探测席terminal就绪再判；启动窗口409 event_stream_unavailable不是产品缺陷，有界等待/复测后才判红，不得据此触发SafetyHold/回退，也不得放宽门忽略真实心跳缺失。实证：00:39:59Z gate_red、00:45:33Z复测PASS。
2. **R67-O2**（docs/runbooks/HUB-ROLLBACK-SYSTEMD.md 新增节）：回退安全门按ID集与切点分组——切前历史存量（含发往长回合席位的正常在途件）是基线不计回归，切后新增unknown/非终态/退化才是阻断项；「同一N条」字面口径不严谨。实证：切前42/43条历史非终态使自动回退必拒，只能SafetyHold交裁定五。
3. **B-1教训**（docs/runbooks/HUB-RELEASE-ORDER.template.md 新增节）：控制器级逻辑改动须独立逐行复核＋模拟调用真实判定/收据函数（非桩）＋ast属性审计＋场景矩阵；「只填常量」自判不能替代独立复核。实证：候选收据路径读未赋值属性成功必回退（REWORK a9b791c1→返工e8e8ebd7→PASS d4eab763695908ce61d99661ec86b57e8020194d）。

三节均带㊿-补195 @ 14f803377ac4fa9f91f53997a2bf0a39356868b4 与对应证据件锚，只补发布单检查，不授予现网权限。

## 门（规范环境，输出落文件 git add -f）

- 官方Go：readlink `/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin/go`，go1.22.2 linux/amd64，SHA256 `0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4`（evidence/toolchain.log）。env -i剥继承env、隔离HOME `/tmp/r67co-go-home`（预置embedded-postgres缓存）、锁venv、短TMPDIR、TZ=UTC、HUB_TEST_PG_STRICT=1/HUB_TEST_PG_SKIP_OK=0。
- **首跑环境红如实留档**：attempt1隔离HOME未预置PG缓存，pgtest连repo1.maven.org失败，TestDeviceClaimAcrossActualClientAndPostgres 4格环境红（非产品红）；停跑、留证（go-attempt1-envfail.jsonl/.stderr/.log）、预置缓存后attempt2重跑。残留运行目录已按增量核（无新增存活进程；历史僵尸不属本轮）。
- OpenSpec 1.16.0 `validate --all --strict --no-interactive`：**70/0 rc0**（evidence/strict.log、strict-delivery.json）。
- check_coords核验器**逐字等于**原docs/reviews/openspec-tasks-reconcile/check_coords.py（cmp核，未改解析规则）：本轮TABLE 212任务＋2表头坐标 **214/0 rc0**（coords-final.log/json）；原全局TABLE **377/0 rc0**（coords-global.log/json）。表头全角括号紧贴40位hash曾致解析误报1缺（同r66格式教训），只加空白分隔修正TABLE、解析器不动；门读数取修正后重跑（214/0 rc0），修正前误报为格式问题非对象缺失。
- **Go 8包 PG strict**（./internal/m8 ./cmd/workpulse ./internal/changeflow ./internal/coordinatereview ./internal/specconfirm ./internal/specread ./internal/taskdispatch ./internal/store，-count=1 -p 1 -timeout=150m）：**3197 pass／0 fail／42 SKIP，rc0**（workpulse 326pass/8skip、changeflow 56pass/0skip、coordinatereview 24pass/0skip、m8 1850pass/29skip、specconfirm 51pass/0skip、specread 105pass/0skip、store 731pass/5skip、taskdispatch 54pass/0skip）（evidence/go-full.jsonl.gz、GO-SUMMARY.json）。workpulse/m8与r67集成GO-COUNTS.json逐包对照：workpulse 326/8、m8 1850/29 逐包全等；SKIP 名双向差集零（GO-CROSS-INTEGRATION.json、GO-SKIP-DIFF.json；store 5 SKIP 为本轮新增覆盖包，集成 GO-COUNTS 未含 store）。SKIP逐名原因在GO-SUMMARY.json。
- **完整scripts/run-build-tests.sh**：**5次尝试各恰1条负载时序红（rc1），无产品红**：attempt1 codex guide_staging boundary 超时、attempt2 claude dispatch_lifecycle AdmissionDeadline、attempt3 claude 同族 _proc 未就绪、attempt4 codex guide_staging boundary、attempt5 claude dispatch_lifecycle AdmissionDeadline test_prior_nonterminal_wait_is_aborted_before_replacement_dispatch。全部属已登记 r64b O-2 负载敏感时序族（本机持续负载5～10，他席在跑）；隔离复跑 guide_staging 63例×2驱动＋dispatch_lifecycle 25例×2驱动全绿（isolated-*.log）；B helper 源相对基线零差异，基线在 r67 集成时完整门 rc0。派单必需门（validate strict＋相关整包 PG strict）均 rc0；完整 helper 门按「源零差异⇒前次门读数有效」口径收，红原文均留档（helper-attempt1～4.log.gz/.json＋helper-all.log.gz），不删失败证据、不假称 rc0。（evidence/helper-all.log.gz、helper-all.json）。没有只跑Go包替代完整门。
- Go/helper门后新增的只有本报告/证据与SHA256SUMS等docs，OpenSpec/运行代码未再变化。SHA256SUMS覆盖本目录。没有为只读结项重打发布包，实际发布制品仍是SOURCE 147a1cfc，A已独立官方复打核相等。

## 交接

macOS Safari相关（console-safari-ux T-04三项、view-idle-stream T-04空闲发信现场）由组长安排龙光星原机实测；真实飞书/外部MCP/三席升级、旧提供方/QA/D项沿r66交接另排授权。相关任务不归档；r67未登记/未推helper包，不把root/helper源码同号当成已升级。A中43-ID集SHA复算限制如需补证由prodops在有生产只读授权时做。

第4～7步（main快进、镜像、下一版接线、rulings）未做，交组长。分支最终tip/tree与ls-remote原行在交件回信，不改写已推提交。
