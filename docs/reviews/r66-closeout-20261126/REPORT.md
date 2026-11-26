# S-R66-CLOSEOUT B — 方案甲第1～3步

已完成清账与门，**归档0、未归档20**。未推main、未做镜像/rulings/部署/重启/helper登记或升级；方案甲第4～7步由组长做。只有A运维复核PASS，不把SWITCH_PASS或WPE当macOS Safari业务验收。

## 坐标

工蜂 wego-ai/dingwei，分支 `coder56solzzc/r66-closeout-20261126`。基 `71f8a18d6995c379d067ac8d7468a7eb901ecd4c`；发布SOURCE `22887ead7f0a0ebe3721e6e5204291bb8bf94a6e` /0.2.3.48；main入场 `4eda905871962a5fc0c8de277d08dbfe884ab9b8` 是祖先。A `review/coder56solzzc/r66-closeout-review-20261126 @ 37908bed4504c49f5932633ea3629fe3e4d0d4f4` PASS；被审ops冻结 `0806dc83218609301faf48f8a91a5c1d1ed3b891`。B仅docs/OpenSpec变动，运行时/测试/helper/版本/迁移源相对基线零差异。

## 清账与归档判定

20个未归档目录逐项读tasks，共206条=171已勾+35未勾。逐条原文、原行号、原checkbox和证据坐标在TASK-AUDIT.json/TABLE.md。原19项与r65已核主干任务原文逐条比较，证据保留原完成层次；r66只带Safari修复，未带这些旧业务/提供方缺口的新验收。Safari的3条实现/自测任务已有集成交件证据；T-04虽已交审/独立复核和切换，但macOS安装提示、更新按钮、输入框现场未做，整体仍未完成。所有任务原文字节保留，追加本轮交接，不擅改状态来促成归档。

20项均至少一条未勾，**无全部完成的变更**，故不调用archive（ARCHIVE.json记录eligible/executed均空）；archive原树零变化。本轮没有新主spec，也没有归档新生成的Purpose占位需回写。未归档名单/原因如下，完整责任与下一步见HANDOFF.md及各tasks交接。

|change|未勾任务|原因|
|---|---|---|
|agent-http-mcp-gateway|T-04, T-10, T-13|真实外部端收回复/自主循环互操作及订阅取舍未齐；由组长/QA另排真实SDK与许可窗口。|
|composer-bottom-fix|T-07|T-07业主桌面/手机目视仍pending；运维硬门和WebKit不替代业主目视。|
|console-safari-ux|T-04|T-04交审/独立复核及r66运维切换已完成；macOS Safari安装提示、更新按钮、输入框三项现场实测未做，不能以WPE或SWITCH_PASS替代。|
|external-mcp-target-reply|T-05|T-05交审/独立复核已完成，真实外部Agent及旧新helper业务窗口/三席升级未闭合，需组长另排。|
|external-send-result-b|T-06|T-06门与独立复核已完成；B仍关、三席未升级、真实飞书/SLO未验；r66 helper包未登记/未推，不以同号版本视作升级。|
|feishu-account-observation-b|T-07|T-07 FB-LIVE-01/02/03真实飞书窗口未执行；由组长安排业主/QA。|
|feishu-agent-sticky-default|T-08, T-09|T-08真实桌面/手机复制、重启/迟到矩阵及T-09专属验收缺口沿前次交接，未有新独立闭合。|
|feishu-reply-route-a|T-08|T-08 FR1-LIVE-01/02/03真实灰度未执行，FR1仍默认关/operation0；由组长另排。|
|feishu-visible-return-address-a|T-07|技术实现/独立复核/集成/现网运维已完成；业主可信飞书私聊头实测及授权群聊/相邻提及实样未执行，补列T-07，不以补180非阻断SWITCH_PASS冒充业务验收。|
|hub-graceful-shutdown|T-11|T-11完整HLC独立QA/发布范围未补齐，既有S011只补T-10；沿组长原任务边界交接，不假勾。|
|mobile2|T-10|T-10真实iPhone目视未回写，双引擎自动化不代替真机。|
|pwa-console-entry|T-10|T-10 iOS/Android物理安装、冷启动、登录/退出撤销未执行；自动化已完成但不替代真机。|
|r1-identify-high-risk-changes|T-03, T-05, T-08|T-03/05/08真实提供方ACL/双端评论与隔离MR独立QA未齐；当前stub不算接通。|
|r11-freeze-legacy-console-spec|T-05, T-07, T-08|T-05业主只读旧列表未实施，T-07相关S003/006与T-08预发未齐。|
|r5-render-openspec-readonly|T-07, T-08|T-07真实仓库获权/失权主体CSR矩阵与T-08授权预发网络/审计验收未齐。|
|r6-coordinate-review|T-07, T-08|T-07真实Git/独立权限主体QA与T-08授权预发出站/提醒验收未齐。|
|r62-live-consent-targets|Integration-follow-up|指定0116/0117组合后独立qwen专项复核坐标仍缺；保留GuardTx最后只读门，待组长补派或调整专属验收责任。|
|r7-confirm-immutable-version|T-03, T-04, T-05, T-06, T-07, T-08|真实提供方/ACL/版本策略接线、QA及预发未完成，bridge默认503；保留T-03至08。|
|r8-evidence-driven-change-lifecycle|T-03, T-08|T-03真实审批/PM/委员会/可信主体事实和T-08独立QA/预发未完成。|
|r9-pm-decision-request|T-10|T-10独立验收后预发/生产GO及切换就绪未齐；通用r64c发布不冒认R9专项验收。|

## 本版两条runbook教训

1. `docs/runbooks/HUB-RELEASE-ORDER.template.md` 新增预发开场只读Console入口门：核拟用浏览器通道、Host/SNI/TLS/HTTP/登录页标识；`/console/login`被nginx Basic401挡住时按计划STOP，不能以直连Hub200替代原通道，不自动改认证/白名单或重置密码。受保护Console/API的正常401仍保留。R66-O1根因未定、U2waiver不等于修复，证据指向ops冻结U1/U2原文。
2. 同文档新增S1恢复旧Hub后的全量进程钉值重取、manifest/配对preflight同步、**相对冻结候选完整diff**要求。说明422876→738946仍旧r65，切后747123才是新r66；不删除守卫迁就失配。`HUB-ROLLBACK-SYSTEMD.md` 同步回退/恢复后下一轮基准要求，保留授权及reset-failed边界。只写文档，没有执行这些命令。

## 门与实际读数

- 规范环境UID1001、剥继承SH_*/DINGWEI_*、隔离HOME、lock venv、短TMPDIR、TZ=UTC、官方Go1.22.2（实际path/hash见TOOLCHAIN.json）、PG strict=1/skip_ok=0。
- Go源码/任务门锚 `d92a34378caf82762073586d1455027e5d94d1ef`：runbook八包 cmd/workpulse、internal/changeflow、coordinatereview、specconfirm、specread、taskdispatch、store、m8，再加本版相关version，共**9整包rc0**。含子用例PASS3203／SKIP42／FAIL0；一级PASS1784／SKIP24。每包与每个SKIP名称/条件见GO-SUMMARY.json、GO-SKIPS.json、SKIPS.md和完整go-all.log.gz。没有把PG不可用当SKIP；42项是正式用例的子进程入口、旧件/真CLI/专用解释器/性能opt-in或待裁定条件，不记为通过。
- **完整scripts/run-build-tests.sh rc0**；Claude/Codex各1368/1368，inventory100，Python27文件/313例，shell2。原文helper-all.log.gz；没有只跑Go包替代完整门。
- OpenSpec1.16.0 **69/0 rc0**；本轮206条任务+1条A引用的坐标检查 **207/0 rc0**，原全局TABLE检查 **377/0 rc0**。核验器逐字等于原check_coords.py，没有修改解析规则或跳过坐标。
- 初次新TABLE表头用中文分号紧贴A的40位hash，解析器把后文一起当commit，coords-local为207/1；这不是对象缺失。先在临时副本只加空白得到207/0；保持运行中的Go/helper源码树不变，待两门退出后才将同一分隔修正回写，正式coords-final 207/0。三份原文都保留，不把格式红当产品红或删掉失败证据。
- Go/helper门后新增的只有本报告/证据与TABLE分隔格式等docs，OpenSpec/运行代码未再变化。VERIFY.py检查门源之后非docs差异为0，并核原任务文字/状态、归档树、全量包/环境/日志及两条runbook；SHA256SUMS覆盖本目录。没有为只读结项重打B源码的发布包，实际发布制品仍是SOURCE22887ead，A已独立官方复打核相等。

## 交接

原macOS Safari三项、真实飞书/外部MCP/三席升级、旧提供方/QA/D项仍按各条原因另排授权。相关任务不归档；r66 helper包未登记、未推任何席位，不把root/helper源码同号当成已升级。A中两轮seat_alert及重连时长null告警如实保留，不写成所有轮/所有时长目标全绿。

第4～7步（main快进、镜像、下一版接线、rulings）未做，交组长。两条分支最终tip/tree与ls-remote原行在交件回信，不改写已推提交。
