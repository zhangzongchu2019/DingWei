# S-R64C-CLOSEOUT B：方案甲第1～3步

清账基 `5c64fdb5a602bef8fd6b9e1af605bedf5c3c43c7`，r64c现网源 `21952da1ea9401c0ff8697dda4a2870953170fe9`，0.2.3.46。A独立结项复核 PASS：`review/coder56solzzc/r64c-closeout-review-20261125 @ 3140c331a73263c4fb6f7d1f920fc5ec59dd6aa8`，tree `78a7fee9d3edf529a0774a9e82a2c2719fda43f5`，入口 `docs/reviews/r64c-closeout-review-20261125/REVIEW.md`。

本单只改docs/openspec任务交接，无产品、测试、迁移、版本、helper改变。B／EXT-TARGET冻结分支不动；不触现网、不发飞书、不部署、不推main，方案甲第4～7步仍由组长执行。

## 第1步：逐条清账

17个active change，原190条任务逐条保留原文/行号/完成层次；新增一条真实未执行任务后191条，159完成、32未完成。本次不新增完成勾选。`TASK-AUDIT.json` 可逐条对固定base取原文，比对证据对象；`TABLE.md` 每行给可 `git cat-file` 取得的证据坐标，原始历史完成项引用r64b已收清账表，不把“设计/实现/自测完成”提升成真实QA。

飞书地址A原T-01～06都是实现、测试、交件任务，已经完成。新增T-07明确承接真实业主私聊地址头与具名群聊/相邻提及实样；prodops RESULT和rulings补179/180都明确未执行、不阻断SWITCH_PASS。上线成功不等于真实业务格通过，故本变更本轮不归档。未新增产品范围或授权。

## 第2步：归档判断

**归档名单：无（0项）。** 逐项核后17项各有未完成任务，eligible=0，因此不执行会错误归档的CLI命令，也没有新生成主spec/Purpose/context。`CHANGES.json` 记录每项完成数/总数、未完成编号、责任与原因；所有tasks追加完成/阻塞/下一步交接。

|未归档change|完成/总数|原因／下一步|
|---|---|---|
|agent-http-mcp-gateway|11/14|真实回复/自主循环互操作及订阅取舍待组长/QA与PM。|
|composer-bottom-fix|6/7|T-07业主桌面/手机实际目视pending。|
|feishu-account-observation-b|6/7|FB-LIVE三格真实飞书窗口未执行。|
|feishu-agent-sticky-default|12/14|真实桌面/移动复制、重启/迟到矩阵和专属独立验收缺口未闭合。|
|feishu-reply-route-a|7/8|FR1-LIVE三格真实灰度未执行，仍默认关/operation0。|
|feishu-visible-return-address-a|6/7|新增T-07真实飞书私聊与授权实样仍未执行；技术/独立复核/发布已完成。|
|hub-graceful-shutdown|15/16|T-11完整专属QA/发布范围未补齐，S011仅补T-10，不以通用GO代替。|
|mobile2|9/10|真实iPhone目视未回写，WebKit不代真机。|
|pwa-console-entry|26/27|iOS/Android物理安装、冷启动、登录/退出撤销仍具名SKIP。|
|r1-identify-high-risk-changes|5/8|真实提供方ACL、评论/双端、隔离MR独立QA未齐。|
|r11-freeze-legacy-console-spec|5/8|LCS-002业主只读旧列表未实现及关联S003/006、预发待补。|
|r5-render-openspec-readonly|6/8|真实仓库获权/失权CSR矩阵、授权预发网络/审计待补。|
|r6-coordinate-review|6/8|真实Git/独立主体QA与授权预发出站/提醒验收待补。|
|r62-live-consent-targets|17/18|指定0116/0117组合后qwen专项复核坐标缺；组长补派或调整责任，保留GuardTx。|
|r7-confirm-immutable-version|5/11|真实提供方/ACL/策略接线、QA/预发未完成；bridge默认503。|
|r8-evidence-driven-change-lifecycle|6/8|真实审批/PM/委员会/可信主体事实与独立QA/预发未齐。|
|r9-pm-decision-request|11/12|独立验收后预发/生产GO与切换就绪专项证据未齐。|

以上16个历史待办沿已核收r64b交接：没有新专属证据就不假勾；r64c发布没有替它们增设QA结论。飞书A真实格也仍由组长协调业主，不代发探测消息。

## 第3步：门

规范环境为普通UID1001，白名单重建env剥离继承SH_/DINGWEI_/凭据，独立HOME，lock venv，短TMPDIR=/tmp，TZ=UTC，官方golang.org/toolchain Go1.22.2，HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0。命令/起止UTC/rc/环境元数据与完整原始输出随证据提交；Go JSON原流gzip保存，不截取失败/跳过。

要求的cmd/workpulse、changeflow、coordinatereview、specconfirm、specread、taskdispatch、store、m8八包全部实跑，并额外跑internal/version，以覆盖本次Hub/helper版本差异约束。完整run-build-tests另跑，不以Go包代替。

## 最终门读数与结论

**第1～3步 PASS**，可交组长继续方案甲第4～7步；本席不执行这四步。

- 九包完整 `go test -json -count=1 -p 1 -timeout=90m`：rc0，887.761秒，9/9包PASS；3146 PASS／42具名SKIP／0 FAIL（含子例；顶层1754 PASS／24 SKIP）。cmd/workpulse、changeflow、coordinatereview、specconfirm、specread、taskdispatch、store、m8、version全部完成。原始JSON流原样gzip，SHA单列；SKIP逐名/理由见 `evidence/SKIPS.md` 与 `GO-SKIPS.json`，没有PG不可达降级跳过。
- 完整 `scripts/run-build-tests.sh`：rc0，588.359秒，claude与codex各1344/1344，inventory99，另27个Python文件313例、2个shell文件，末行 `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`。helper无unittest SKIP；没有只跑Go包代替此门。
- OpenSpec1.16.0 `validate --all --strict --no-interactive`：rc0，66/0。
- 原 `check_coords.py` 不改字节：本次TABLE 195 checked／0 missing；原全局TABLE 377／0。逐任务另核191条来源/证据，0缺失；不把一般坐标存在性当作真实格验收。
- 归档0项、未归档17项／32条未完成。没有新主spec，因此Purpose/context补齐步骤无新对象，不生成占位文件。
- 普通UID1001；本机 `readlink` 官方Go路径为 `/tmp/coder-r63-official-toolchain-cache/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin/go`，二进制SHA `0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4`，与现场U1钉的官方go相同；不是Ubuntu包。实际工具版本/环境/UTC在evidence中。

门输入HEAD为5c64fdb5；清账只改docs/OpenSpec任务交接，源21952da1→5c64fdb5及5c64fdb5→交件均保证产品、测试、helper、迁移、版本零差异。最终脚本可离线核SHA、任务来源、范围、未归档条件和门结果。`.log` 显式 `git add -f`；没有把完整源、私有快照、凭据或二进制传到文件服务。

A补充复算（B evidence/A-SUPPLEMENT.json）：U1其余四依赖与原准备件逐字一致；收据42种stage中无failure/rollback/ALERT，唯一终止SWITCH_PASS。现场仍仅用prodops所列时刻原始日志，不冒充本席新现场观察。B／EXT-TARGET远端冻结锚分别d8b83ee4／d6adb377，未追加。
