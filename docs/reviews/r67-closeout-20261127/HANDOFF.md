# r67未归档交接

归档0，未归档21；212条任务=176已勾+36未勾。发布/运维收口（SafetyHold＋裁定五MANUAL_ACCEPT）不替代业务验收；相对r66新增view-idle-stream的macOS现场缺口。r67现网事实链见A复核 docs/reviews/r67-closeout-review-20261127/REVIEW.md @ 138ced6f77997cd122cb4836915435352f4b51d9 。

|change|未勾任务|原因/下一步|
|---|---|---|
|agent-http-mcp-gateway|T-04, T-10, T-13|真实外部端收回复/自主循环互操作及订阅取舍未齐；由组长/QA另排真实SDK与许可窗口。|
|composer-bottom-fix|T-07|T-07业主桌面/手机目视仍pending；运维硬门和WebKit不替代业主目视。|
|console-safari-ux|T-04|T-04交审/独立复核及r66运维切换已完成；macOS Safari安装提示、更新按钮、输入框三项现场实测未做（r67派单明示仍未做），不能以WPE或SWITCH_PASS/MANUAL_ACCEPT替代。|
|external-mcp-target-reply|T-05|T-05交审/独立复核已完成，真实外部Agent及旧新helper业务窗口/三席升级未闭合，需组长另排。|
|external-send-result-b|T-06|T-06门与独立复核已完成；B仍关、三席未升级、真实飞书/SLO未验；r67为Hub+View发布，未登记/未推helper包，不以同号版本视作升级。|
|feishu-account-observation-b|T-07|T-07 FB-LIVE-01/02/03真实飞书窗口未执行；由组长安排业主/QA。|
|feishu-agent-sticky-default|T-08, T-09|T-08真实桌面/手机复制、重启/迟到矩阵及T-09专属验收缺口沿前次交接，未有新独立闭合。|
|feishu-reply-route-a|T-08|T-08 FR1-LIVE-01/02/03真实灰度未执行，FR1仍默认关/operation0；由组长另排。|
|feishu-visible-return-address-a|T-07|技术实现/独立复核/集成/现网运维已完成；业主可信飞书私聊头实测及授权群聊/相邻提及实样未执行，不以非阻断运维收口冒充业务验收。|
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
|r9-pm-decision-request|T-10|T-10独立验收后预发/生产GO及切换就绪未齐；通用r67发布不冒认R9专项验收。|
|view-idle-stream|T-04|T-04的macOS Safari原机现场确认（空闲后发信实时输出）未做，nginx运行时未现场核验；独立复核与r67现网切换（SafetyHold＋裁定五MANUAL_ACCEPT）已完成但不替代业主现场业务验收。|

macOS Safari相关（console-safari-ux T-04三项、view-idle-stream T-04空闲发信现场）由组长安排龙光星原机实测；真实飞书/外部MCP/三席升级、旧提供方/QA/D项沿r66交接另排授权。相关任务不归档；r67未登记/未推helper包，不把root/helper源码同号当成已升级。第4～7步（main快进、镜像、下一版接线、rulings）交组长。
