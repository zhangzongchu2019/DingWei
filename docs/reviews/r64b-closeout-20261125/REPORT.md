# S-R64B-CLOSEOUT B：方案甲第1～3步

状态：PASS；清账、归档与全部第1～3步门完成。基62a75ebc2a4f386448c6e25a438686dcebbbfae1，发布源434e151837100ff262ccfa994677940f6bafb2da。A独立复核PASS，官方复打四件全等，详review/coder56solzzc/r64b-closeout-review-20261125，tip 53f9cdd74b73ff13d8628ece58fb887823cd57aa、tree a7cbf78d9fd2b0559043ec746fa65185e7aa19b5。仅docs/OpenSpec变更，无产品/测试/迁移/版本/helper改动，不推main、不部署、不触现网。

## 逐条清账

原17项、190条任务逐条记录，补勾7项；PWA补列真实未执行T-10后共191条。TABLE.md由原check_coords.py机器核192坐标/0缺，另核191任务来源/0缺；原文与行号在TASK-AUDIT.json，原已勾仅保持原设计/实现/自测层次，不扩写成真实QA。

补勾：A T-07、B T-06，依据qwen独立PASS及既有基线项裁定；PWA T-05/T-07/T-09、两条原WebKit交接，依据38f96448独立真WebKit与完整门＋62a集成门。未勾的FR1/FB三格、物理设备与提供方/PM待办不受生产GO替代。

## 归档1项

- r64-unknown-delivery-operations → openspec/changes/archive/2026-11-25-r64-unknown-delivery-operations，全部7任务已勾，qwen PASS776ab3a7、集成门62a、生产核收㊿-补169；Console未知预览在该裁定明示可选，不阻断。执行真实openspec archive -y（有规格增量，不用--skip-specs），新增unconfirmed-delivery-operations主spec、更新view-unknown-ux两条；补当前实现context，Purpose写成实际用途，无TBD占位。

## 未归档16项

|change|完成/总数|未完成/原因|
|---|---|---|
|agent-http-mcp-gateway|11/14|T-04/T-10真实标准MCP回复/自主循环互操作未齐；T-13订阅取舍待PM，不以纯docs收信套件替代实际互操作。|
|composer-bottom-fix|6/7|T-07业主桌面/手机实际目视仍pending；热修和r64b运维硬门不代替业主目视。|
|feishu-account-observation-b|6/7|FB-LIVE-01/02/03真实飞书授权窗口未执行；prodops封存flags表明开关未启用。|
|feishu-agent-sticky-default|12/14|真实桌面/手机复制回入、重启/迟到矩阵及原独立QA专属缺口未有新的精确闭合证据，沿r64a交接，不以本次GO代替。|
|feishu-reply-route-a|7/8|FR1-LIVE-01/02/03真实灰度未执行；prodops封存flags表明开关未启用。|
|hub-graceful-shutdown|15/16|T-11完整HLC独立QA/发布范围仍未补齐；S011证据明确只补T-10、不包含完整总门及GO，保持原交接。|
|mobile2|9/10|T-10真实iPhone目视未回写；WebKit自动化不代替真机。|
|pwa-console-entry|26/27|自动化/WebKit/门及交审已补齐；iOS/Android物理安装、冷启动与登录/退出撤销仍SKIP，新增明确T-10待业主/授权真机执行；不把记录SKIP勾选当执行通过。|
|r1-identify-high-risk-changes|5/8|真实提供方ACL/审阅评论合并接线及独立MR双端QA待补，当前stub不洗绿。|
|r11-freeze-legacy-console-spec|5/8|LCS-002业主只读旧列表尚未实施，相关S003/006及预发证据未齐。|
|r5-render-openspec-readonly|6/8|真实仓库获权/失权主体CSR矩阵、授权预发网络/审计验收未齐。|
|r6-coordinate-review|6/8|真实受控Git仓/独立权限主体QA与授权预发出站/提醒证据未齐。|
|r62-live-consent-targets|17/18|原指定0116/0117组合后独立qwen专项复核坐标仍缺；保留GuardTx只读与最后核验边界，未据集成全绿替代指定验收。|
|r7-confirm-immutable-version|5/11|真实提供方/ACL及版本有效性接线与QA/预发仍未完成，bridge默认503不等于完成。|
|r8-evidence-driven-change-lifecycle|6/8|真实批准/PM/委员会/可信主体事实与独立QA/预发仍未完成。|
|r9-pm-decision-request|11/12|T-10验收后独立预发/生产GO与切换就绪证据仍缺；通用r64b发布不冒认R9功能验收。|

PWA的T-08只是“记录人工SKIP”，不是执行真机；因此补明确T-10保留，不能因字面任务全勾而洗成真机验收。旧R62组合专项qwen复核、HLC完整独立QA等沿r64a交接保留，未找到新专属坐标则不假勾。每个未归档change已追加完成/阻塞/责任/下一步交接。

## 归档操作观察

第一次CLI因宿主America/Los_Angeles产生2026-11-24目录，未提交；保存原日志后仅回退本次工具生成的文档，再以TZ=UTC原命令重做，正式目录2026-11-25。初次/UTC日志都保留，未改已推历史。规范环境以后固定TZ=UTC。

CLI提示该既有冻结变更含超过10条增量（10 ADD＋2 MODIFY），非阻断。未在结项时改动已审需求编号或重切实现范围；strict门另验。本次新增主spec和context说明实际代码/0084/权限/未假终态；既有归档中的context保留历史基线。

## 门与交付

必须执行规范环境完整run-build-tests、cmd/workpulse、internal/changeflow/coordinatereview/specconfirm/specread/taskdispatch/store、internal/m8八包PG strict、OpenSpec strict；原始输出落文件并git add -f，具名SKIP单列。第4～7步由组长执行，未推main、未同步镜像、未变更现网。


## 最终实跑门（普通 UID1001）

白名单环境剥离继承 SH_/DINGWEI_ 等变量，隔离 HOME、lock venv、TMPDIR=/tmp、TZ=UTC、PG strict=1/skip_ok=0；工具链使用官方 golang.org/toolchain Go1.22.2，与A复打同来源。门输入 e08034639f5dbb63dbc7bcf27a47c750d23371c2；之后只追加本报告、回放脚本与证据，产品/测试/迁移/helper零差异，见B-SCOPE.json。

- 八包整包 go test -json -count=1 -p1 -timeout=90m：rc0，777.318秒；8/8包PASS，3065 pass／58具名skip／0 fail（含子用例，不等于顶层用例数）。cmd/workpulse、changeflow、coordinatereview、specconfirm、specread、taskdispatch、store、m8全部完成；SKIP逐名/原因为evidence/SKIPS.md，不能算执行通过。
- 完整 scripts/run-build-tests.sh：rc0，574.325秒；claude与codex各1344/1344，inventory99，Python27、shell2，BUILD_TESTS_OK。不是只跑Go包。
- OpenSpec1.16.0 validate --all --strict --no-interactive：rc0，64/0。
- 原check_coords.py实际调用：192 checked／0 missing；任务来源核191／0 missing。首次TABLE标点格式造成1缺，修正后0，首次失败及修复日志并存；不是缺Git对象而跳过。
- A独立复核：PASS；新克隆三份清单54/54；官方readlink来源后build.sh rc0，四产物与现网记录一致。真实现场信息仅来自固定prodops证据，本席未触现网。

完整JSON原始Go流原样gzip，未截断；其余.log显式强制入Git，SHA覆盖实际文件。VERIFY.py可离线核包、范围、任务、门与SHA；需先按EVIDENCE-REFS.json fetch独立报告/rulings对象，见REPRODUCE.md。仅归档1项、保留16项/31条未完成；第4～7步仍由组长执行。
