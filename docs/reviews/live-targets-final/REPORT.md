# S-R63-LIVE-TARGETS-IMPL 全件作者交接

固定全门源 `dba709f47bec9abe38dd583208f8f58d632eab51`，tree `1b4d66ddd569446f411f6afbe0910c5a466d9869`；基线 `5248e813a11443f1f0a2948508337fd1e6ee5eec`。产品/测试实现源0357fca9c，之后增加回退夹具、文档，以及dba709f47的迁移清单测试修正；源至交件仅文档差异须以最终结构证据核。VERSION仍0.2.3.41，只新增PG0117，不改旧迁移、不写dedup拥有的数据。0117已获组长再次确认；r63集成人处理与r62发布线组合，不自行重基。

完成：64稳定ID租户政策、修订/CAS/审计/幂等seed；人类cookie、拒所有Authorization头、active platform_admin与事务内重核；平台管理tab；打开/选择/签发各自实时PG校验；跨Hub无本地名单缓存；故障不回退env；未初始化手工流程与显式空名单无目标接入；旧件静态配置同步回退。作者全门与变异不替代qwen独立验收。

## 对外状态码变更表（组长要求单列）

这里只列本片造成的行为，已有401/503等分支不冒充新增；“旧”指本片基线5248e813的同条件路径。具体端点的正常返回会受既有接入方式影响，不能把某一正常状态码推广到所有流程。

| 路由 | 旧码 | 新码 | 精确触发条件 |
| --- | --- | --- | --- |
| GET/POST `/mcp/oauth/feishu/callback` | 400 `access_denied` | 503 `temporarily_unavailable` | 新增名单PG读取或末端Guard存储失败，被分类为ErrConsentPolicyUnavailable；不是身份拒绝、令牌失效或所有数据库错误的统一改码 |
| GET `/feishu/connect` | 正常200 | 503 | OAuth状态/身份基础设施正常，仅0117名单读取失败；拒用静态env替代 |
| POST `/feishu/connect` | 正常303进入授权 | 503 | 消费合法表单后，当前名单PG读取失败；既有状态库故障503不算本片新改 |
| POST `/feishu/connect` | 合法旧静态目标通常303 | 409，重新确认页 | 页面绑定修订与当前PG修订不同；不按新名单静默替用户选择 |
| OAuth callback/选择后的签发路径 | 满足原条件时继续成功流程 | 新选择页200 | 期间名单修订/目标身份变化，要求本人重新选择，仍沿用原五分钟到期点；原本就可能出现选择页的流程不是新200 |
| GET `/api/console/platform/consent-targets/{tenant}` | 无本片API契约 | 200/401/403/503 | 成功；无人类cookie；Authorization头/非active platform_admin/租户越界；名单存储故障 |
| PUT 同上 | 无本片API契约 | 200/400/401/403/409/503 | 成功；格式/重复/超过64；无人类cookie；鉴权/Origin/租户拒绝；CAS或目标失效；存储故障 |

回调的既有认证拒绝仍400；未认证`/mcp`的401与initialize协议协商不由本片改写。核心health不读取名单PG；运维ready/probe如何解释新503须由组长/发布GO明确，本片没有生产探测变更授权。新接口错误码与中文提示由PublicError固定映射，不返回原SQL或凭据。

## 安全、事务及多Hub边界

每租户上限64是常量，不接受env调整，不静默截断。HTTP层拒任意Authorization头（包括同时带cookie和bearer），要求人类会话；PG事务重新锁定核active platform_admin。可信tenant来自服务端装配；路径tenant不能创造scope。新仓储使用显式普通AccessCtx，实际隔离仍由身份绑定和SQL租户条件承担，不冒充RLS。

签发事务的既有去重/复用/淘汰先发生，GuardTx最后只读0117两表并持共享咨询锁至提交。失败不创建新令牌，也不撤销旧令牌；PG序列空洞不在回滚保证内。两组真实事务/限权PG角色格验证该契约，但基线尚无0116真实dedup实现；实际0116组合必须在r63集成源补跑，不把前置夹具冒充组合实测。原目标身份锁定核验仍由既有身份/临时配对服务负责。

双Hub是同一测试进程中独立HTTP handlers、PG连接、状态库/身份服务，飞书上游为桩；不是两台部署Hub、真实飞书或真实外部客户端验收。重选/刷新不延长原五分钟TTL。策略缺失保留手工模式，明确空集合不回到手工；已有无目标/恢复路径保留，未获授权的目标仍不得签发。

## 回退

见docs/runbooks/LIVE-TARGETS-ROLLBACK.md。保留0117与最新库，不删除审计/恢复旧库；冻结编辑和新OAuth，等五分钟TTL加余量，导出当前批准快照，逐旧Hub同步静态配置并重建。旧进程不会因PG修改或外部env变化自动更新。空快照且旧自动无目标流程未获原授权时，继续阻断新OAuth，不为回退擅自启用GROUPS。

固定旧源5248生产代码测试进程在真实隔离PG上运行实际旧boot/wiring/HTTP，验证保留0117账本仍启动、旧静态A与PG B差别、同步配置重建后B、旧实例不变、空名单自动路径与手工反例；不是正式旧release exe或已部署Hub。夹具只临时注入自己拥有的测试文件，保留vet、拒绝清理改动树。正式GO仍须核完整旧release set其他安全闸。

## 变异与首轮失败披露

检查点一六刀见原报告；检查点二最终源0357的25刀Go与3刀浏览器见SUPPLEMENT及VERIFY。本次最终源与这些刀涉及的产品/测试文件逐字一致（MUTATION-SOURCE-EQUALITY.json），复用既有原日志而不虚称重新在文档SHA上跑28刀。Go每刀编译0、业务断言红、无panic/超时、原SHA恢复且同格绿；浏览器三刀AssertionError，非TimeoutError。

早期API disabled预期403实际既有401、PG夹具prepared多语句、extwire迁移表数、repo-boundary测试上下文计数、rollback虚拟overlay被vet阻断等失败均原样保留在检查点与PRE-FREEZE证据。修正不改门/白名单，最终门不用历史拼接读数。具体完整门与所有SKIP及Z-3逐轮读数在下表和evidence；未运行/真实服务边界不写PASS。

最终门首轮eb42在workpulse三遍rc1：两Unix socket格因长TMPDIR路径bind失败，改用指向同一数据盘目录的短路径/tmp/lt56-live；空库迁移清单继承16项而实际19，dba709f47只改测试为显式19个迁移名并逐项核账，重启仍核19。0112/0113漏记已在基线测试存在，0117为本片新增，未删计数/重启断言。首轮八个包组绿与workpulse九个失败记录全部保留；新源重新完整串行跑全门，不拼接首轮八包绿。

迁移清单19项仅对应本任务固定基线加0117：该基线尚无0115/0116。r63合入DCR/dedup后，集成人须按实际合后迁移补齐DCR0115及实际新增项的账本断言（0116为预留，不能凭编号添加不存在的SQL）并重跑，不能把19当跨版本永久常量，也不能为使本分支测试绿提前引入他片SQL。

第二轮dba同源九包组三遍与canonical均绿，但m8第1轮DesktopMCPRoundTrip/enrolled_stop_hook因BRIDGE_ERROR KeyError失败（父项也红），非Z-3、无interrupted。该轮完整停门，不继续r2。定因：/tmp/lt56-live是符号链接，desktop_stop_hook._private_path按既有安全约束拒绝路径链接、CLI返回空对象，夹具访问decision报KeyError。同源原格环境对照：symlink一次rc1、真实/data/lt56三次rc0；仅定因，不作全门通过。产品/fixture/hook均未改、未放宽安全检查；本最终轮使用真实数据盘短私有目录，完整重新串行执行，不拼接前两轮读数。原日志及对照均归档。


补充：第三次真实短目录全门在PG首包运行时被组长生产控制器复核插队，按本席进程组停下；完整日志与中止记录见attempt-dba-interrupted-for-controller，不计通过且不拼接。另按组长要求，5248e813基线用同一软链接TMPDIR单跑同一stop-hook格也红于KeyError decision；修后源软链接红/真实目录三绿的对照已保留。最终以真实目录全新串行完整门为准。


第四次同锚全门九组PG严格三遍已完整rc0后，组长插队S-R62-WIRING-TEST-FIX；本席按自身进程组停掉尚未完成的canonical，原日志标中止不计。小单后保留这九组同源已完成读数，重新从头跑canonical，之后m8五轮全新且连续，再完成余门；未裁剪任何FAIL或使用旧canonical局部输出，未并行Go负载。该暂停/接续原文与脚本均归档，不能把整套19阶段声称为无插队的一条连续进程。

组长2026-11-19T21:00:42Z核收插队WIRING测试修订842263d7，并确认r62结项、main为03b248ba，r63集成从该新main起；本席依令继续同锚dba门，不自行重基或把新main的新增迁移混进本源测试。实际合后0115/0116/0117及迁移清单由集成人重新核。


浏览器全量57/57机器回执aggregate_rc=0后，父级汇总脚本把一行JSON整数当对象调用get，AttributeError退出1；原错误和16段已完成结果归档于attempt-parent-parser-error-after-browser。产品/浏览器未变，也未复跑已经完成的浏览器；按钉定runner源码的return aggregate契约及带源码SHA的完整57格回执恢复browser阶段rc0，字段rc_basis明示证据来源，父级异常不抹去。父级未持久化browser精确开始UTC，记null并给出前段结束下界，结束UTC取runner generated_at_utc，不伪造精确起点。修复汇总器跳过非object JSON后继续未执行的rollback/strict，原57套结果逐字保留。

## 最终完整门

全部命令串行，普通dev、Go1.22.2、Python3.12.3、env白名单、HUB_TEST_PG_STRICT=1、GOPROXY=off、独立HOME及数据盘短TMPDIR，DW_DESKTOP_INTEGRATION_PYTHON明确锁定。SOURCE_COMMIT=dba709f47bec9abe38dd583208f8f58d632eab51；每段前核HEAD及工作树干净。表内计数为执行实例，包含-count=3的重复，不声称唯一用例数。完整命令/UTC/rc/原SHA在evidence/FINAL-GATES.json，环境和原日志逐字gzip归档（大原文按512KiB原字节分片，逐片及整文SHA同时核验）。

| 门 | rc | 顶层PASS/FAIL/SKIP | 含子项PASS/FAIL/SKIP | interrupted行 |
| --- | --- | --- | --- | --- |
| pg-workpulse | 0 | 525/0/18 | 843/0/18 | 0 |
| pg-policy | 0 | 42/0/0 | 48/0/0 | 0 |
| pg-extseat | 0 | 132/0/0 | 225/0/0 | 0 |
| pg-tempgroup | 0 | 30/0/0 | 69/0/0 | 0 |
| pg-identity | 0 | 360/0/0 | 852/0/0 | 0 |
| pg-login | 0 | 174/0/0 | 375/0/0 | 0 |
| pg-gateway | 0 | 246/0/6 | 1110/0/18 | 0 |
| pg-extwire | 0 | 30/0/0 | 45/0/0 | 0 |
| pg-store | 0 | 1365/0/15 | 2358/0/15 | 0 |
| canonical | 0 | 0/0/0 | 0/0/0 | 0 |
| m8-r1 | 0 | 1002/0/11 | 1682/0/29 | 0 |
| m8-r2 | 0 | 1002/0/11 | 1682/0/29 | 0 |
| m8-r3 | 0 | 1002/0/11 | 1682/0/29 | 0 |
| m8-r4 | 0 | 1002/0/11 | 1682/0/29 | 0 |
| m8-r5 | 0 | 1002/0/11 | 1682/0/29 | 0 |
| race | 0 | 70/0/0 | 129/0/4 | 0 |
| browser | 0 | 0/0/0 | 0/0/0 | 0 |
| rollback | 0 | 0/0/0 | 0/0/0 | 0 |
| strict | 0 | 0/0/0 | 0/0/0 | 0 |

canonical以BUILD_TESTS_OK原文为准；browser/rollback/strict不是Go JSON，表内0计数不冒充零用例。canonical末尾原文：

```text
Ran 44 tests in 0.036s
Ran 2 tests in 0.504s
Ran 16 tests in 8.047s
Ran 9 tests in 0.276s
Ran 8 tests in 0.250s
Ran 5 tests in 0.160s
Ran 6 tests in 0.215s
Ran 3 tests in 2.079s
Ran 9 tests in 6.968s
Ran 9 tests in 0.299s
Ran 1 test in 1.058s
BUILD_TESTS_OK helper_profiles=2 python=27 shell=2
```

浏览器完整机器回执：

```text
DW_BROWSER_RECEIPT_V1_BEGIN
generated_at_utc=2026-11-19T21:52:01Z
commit_sha=dba709f47bec9abe38dd583208f8f58d632eab51
overrides=PATH,GOPATH,GOMODCACHE,GOCACHE,NODE_PATH,PLAYWRIGHT_BROWSERS_PATH
suite.console_live_targets.rc=0
suite.history_provenance.rc=0
suite.console_extseat_groups.rc=0
suite.renderer_model_admission.rc=0
suite.mcp_zero_consent.rc=0
suite.sub_agent_tree.rc=0
suite.openspec_binding_admin.rc=0
suite.r14_sticky_browser.rc=0
suite.coordinate_review_browser.rc=0
suite.openspec_read_browser.rc=0
suite.renderer_0206_file_render.rc=0
suite.trusted_origins_file_flow.rc=0
suite.console_browser.rc=0
suite.console_mobile.rc=0
suite.console_quota.rc=0
suite.console_platform_admin.rc=0
suite.console_task_board.rc=0
suite.console_panel_pointerevents.rc=0
suite.console_specs_theme.rc=0
suite.console_temp_groups_offstate.rc=0
suite.console_temp_groups.rc=0
suite.renderer_in_console_iframe.rc=0
suite.history_event_object.rc=0
suite.view_input_capture_replay.rc=0
suite.renderer_sse_reconnect.rc=0
suite.r15_session_history_pagination.rc=0
suite.renderer_timeline_order.rc=0
suite.renderer_epoch_order.rc=0
suite.r15_session_history_mutations.rc=0
suite.r15_follow_release_after_replay.rc=0
suite.renderer_failcard.rc=0
suite.renderer_t054_errorboard.rc=0
suite.renderer_t074_delivery_id.rc=0
suite.renderer_card_status.rc=0
suite.renderer_provenance_icon.rc=0
suite.renderer_agent_icon_admission.rc=0
suite.renderer_storage_denied.rc=0
suite.terminal_storage_denied.rc=0
suite.renderer_t086_empty_ring_e2e.rc=0
suite.renderer_replay_seq.rc=0
suite.renderer_offturn_fold.rc=0
suite.renderer_upload_ticket_timeout.rc=0
suite.renderer_flood_stress.rc=0
suite.renderer_cli_view.rc=0
suite.renderer_c2.rc=0
suite.renderer_delivery_status.rc=0
suite.renderer_retry_role.rc=0
suite.console_specs_browser.rc=0
suite.console_spec_workflow.rc=0
suite.console_task_flow_r32.rc=0
suite.pm_spec_flow.rc=0
suite.md_render_core_sync.rc=0
suite.md_render_core_parity.rc=0
suite.renderer_markdown_image.rc=0
suite.renderer_markdown_injection.rc=0
suite.renderer_failure_dock_embedded.rc=0
suite.renderer_failure_dock.rc=0
suite.renderer_flood_stress.loadavg_start=1.78 2.06 2.40
suite.renderer_flood_stress.loadavg_end=2.60 2.27 2.45
aggregate_rc=0
DW_BROWSER_RECEIPT_V1_END

```

Z-3是该固定源全新串行五轮，完整rc0轮数=5/5，≥3才满足，未使用r62纯版本位特许。每次FAIL/中断明细如下；无记录时明确无。

- m8-r1：rc0；FAIL=[]；interrupted=[]。
- m8-r2：rc0；FAIL=[]；interrupted=[]。
- m8-r3：rc0；FAIL=[]；interrupted=[]。
- m8-r4：rc0；FAIL=[]；interrupted=[]。
- m8-r5：rc0；FAIL=[]；interrupted=[]。

逐名SKIP与条件见SKIPS.md及evidence/SKIPS-FINAL.json，重复遍次保留原记录；所有PG严格门使用真实隔离PostgreSQL，SQL版本实读18.3。最终回退记录见final-old-rollback结果，核old_worktree_clean=true；范围限旧源生产代码测试进程。

## 交接记录

完成：全件实现与作者门、回退kit、原始失败与删保护证据归档。阻塞：无已知作者实现阻断；qwen独立复核尚待，不自验收。下一步：组长安排qwen复核固定源，r63集成时与真实dedup实现重跑末端Guard组合、迁移槽/旧digest与版本位。未推main、未部署、不出发布件。

交件前迁移槽只读复核（详evidence/MIGRATION-SLOTS-FINAL.json）：实际main03b248ba2a940ab4137da3ecb035b221c92bf7a0、dedup09cabc5d4f9eb9fe3c1e17a1eaf85cf6d0cf4d16均无PG0117；本源相对基线只增0117_live_consent_targets.sql，旧PG迁移无改动。该槽保留本片使用，r63合后再核完整清单，不自行重基。

迁移盘点补充：本次独立取到的dedup09cabc5d分支在migrations目录未含0116，检查全树也无0116文件；0116目前按组长安排仍作预留，不将“预留”误写为“已经有迁移/去重表”。因此r63迁移数量必须按实际合后SQL算，不机械由19加2。该说明不改变本片0117或已跑门。
