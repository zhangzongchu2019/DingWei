# S-DELIVERY-BACKLOG-P2A 候选交件

作者自测候选；独立复核、集成和上线由组长另派，不在本单自行验收。

## 坐标与范围

仓库：ssh://git@git.code.tencent.com/wego-ai/dingwei.git。分支：coder56solzzc/delivery-backlog-p2a-20261203。
基线：1d5941bc690182d7c54250833e665229f9614cb5（产品树与r70.1相同）。SOURCE：16aeae10d828e9f37fef9d832231f3cedd3311b8；tree：65579826b0c8af5c5caa220f8dace3a6a6e5b780。报告与证据尾提交只改docs/openspec。origin/main核对见MAIN.json；若main未推进，则0a67d284已为基线祖先，无额外合并可做。
依据：投递积压设计6f9ae7dd第8节P2a、rulings986fbf9e补248，以及组长07:54Z补充0c0d3d3616c549bc87ace8030a6dd3e7。只做积压可见性；不做P2b以后，不改变租约、重投、终止、撤回、历史failed复活或飞书重试。无迁移、不改版本、不制包、不部署、不推main；联系人A/B冻结件未并入。

## 行为、数据口径与兼容

1. helper复用DeliveryInbox/InboxProgress，只读汇总本席尚未准入事件。已admitted/processed与终态不计；legacy saved ACK不冒充模型准入。driver只读现有串行状态，长回合依赖同一已准入turn的连续观测。ACK拷贝缓存，不读库/抓屏/探CLI；同一认证WS协商receiver-backlog/v1后才启用5秒观测心跳。旧Hub不发送新类型，不改变旧连接任务调度。采样串行化，快照与WS绑定，重连旧采样不能覆盖新连接。SQLite只读有预算，不创建缺失库、不持业务mutex。
2. Hub以session_delivery现存状态计算hub_queued；helper的本地pending/busy/long_turn是自报。公开receiver_backlog严格七字段：hub_queued、receiver_local_pending、receiver_busy、receiver_long_turn、oldest_pending_age_seconds、as_of、stale。未知为null/stale；未就绪时整个加性对象省略，不能伪造新鲜0。Hub与helper数量分开显示，不相加冒充去重总量。缺不可变目标身份、含未解子路由或读取失败时保守未知；dw-ext_属于后续P2f，保持旧路径。
3. 快照绑定真实认证Agent/owner/当前连接，不信From；instance/seq拒重放。新鲜度以Reader到帧的单调基准减helper缓存龄计算，不能因worker排队、重复ACK、旧实例或客户端墙钟重新变新。helper15秒过期；Hub聚合就绪缓存5秒有效，每目标单inflight/1秒再采样间隔，全局8并发、4096项上限、单次50ms预算，旧连接作废。未完成的查询不占无界线程或槽位；输入10个标量/2048字节限额，不存正文。
4. **原submit与--status不新增查询、不等待**。outbound_recovery.py功能AST与基线完全相同，见OUTBOUND-RECOVERY-AST.json。Hub原受理/查单先按原逻辑完成，附带字段仅从就绪内存缓存读取；缺值省略，并触发独立后台采样。独立只读SQLite连接池经repo.OpenSQLite创建，真实AccessCtx+SQL精确身份过滤，mode=ro/query_only，不占唯一业务连接，不跑迁移。该观测不在租约/状态回执关键路径。
5. send.py保留原JSON/rc；响应已有观测对象时stderr显示。需要主动读取时用新增`send.py --backlog DELIVERY_ID`，复用既有delivery_status_v1只读IPC与Hub按投递鉴权路径，不发送正文、不写caller journal、不复活投递。冷缓存原状态照返，提示“尚未就绪”，需用户后续再查；不是自动等待或补发。该查询ok=0、拒绝/不支持/非法=1、未知=2；普通发信accepted/local与Hub均0、unknown2、definitive_failure1不变。
6. 发送方只能查自己的投递，重新核当前权限、原source/target不可变Agent ID；撤权、同名换人拒绝。Console复用原owner守卫并在handler二次核本人，只GET/no-store；当前AgentID、页签实例、请求序号与本地过期计时均有保护。六页签夹具中其余五页iframe/草稿不变；不发业务POST、不用local/sessionStorage缓存正文。默认告警阈值严格>1800秒/14400秒；配置DW_DELIVERY_BACKLOG_NOTICE_SECONDS、DW_DELIVERY_BACKLOG_ALERT_SECONDS，正整数且后者更大，否则回默认；只改变显示等级。
7. 旧helper连新Hub，本地状态未知但原ACK照常；新helper连旧Hub无新控制帧。真实旧send.py（0a67d284和1d5941bc）及候选通过UNIX IPC子进程跑3客户端×4结果×有无加性字段=24格，rc逐格不变。显式--backlog另跑ready/cold/denied/unknown四格。helper文件库存109，允许清单不放宽。

主要代码：internal/m8/receiver_backlog.go（校验/缓存/Console）、internal/store/delivery_backlog.go（独立只读聚合）、internal/model/receiver_backlog.go（七字段）；helper app.py/inbox.py/driver_adapter.py/outbound_receipt.py/send_dingwei.py；Console模板console_auth.go与专用双引擎回归。接口与常驻测试均可从SOURCE读取。

## 最终门

| 门 | 结果 |
|---|---|
| run-build-tests | rc0；helper claude/codex各1497例（库存109）；额外27个Python文件、2个shell文件均过 |
| PG strict internal/m8 | rc0；含子例PASS 1946 / SKIP 24 / FAIL 0；顶层 {'pass': 1125, 'skip': 9}；包PASS1 |
| PG strict cmd/workpulse | rc0；含子例PASS 326 / SKIP 8 / FAIL 0；顶层 {'pass': 199, 'skip': 8}；包PASS1 |
| PG strict internal/store | rc0；含子例PASS 743 / SKIP 5 / FAIL 0；顶层 {'pass': 465, 'skip': 5}；包PASS1 |
| OpenSpec all strict | rc0，88通过/0失败 |
| CLI/helper专项 | 20方法绿；24格旧/新CLI退出码实跑，显式--backlog四档绿 |
| Console积压专项 | Chromium10/10、WebKit10/10；同引擎各基线1格红、UI撤修3格红 |
| 邻页pointer-events | 17919b932上11格绿；16aeae10d仅构造器加初始化，不改模板，完整积压专项重跑并含五邻页保护 |


命令、UTC、SOURCE、dirty、df、原始输出在evidence/gates/accepted等目录。官方Go1.22.2，锁定Python；独立HOME/WP/短TMPDIR，剥继承SH_*/DINGWEI_*与现网凭据。PG仅本机隔离临时测试schema。SKIP逐条见SKIPS.md，未将SKIP计为PASS。浏览器有WebKit依赖，双引擎实际跑成；本单按要求跑相关套件，未宣称全量浏览器runner通过。

## 可判定的故障注入与撤修

最终SOURCE上11/11类保护各业务红（非编译红），见evidence/MUTATION-MATRIX-16aeae10d.json：

| 撤除保护 | 红断言 |
|---|---|
| store-identity | DBL_STORE_SCOPE |
| hub-replay | DBL_REPLAY_CANNOT_RENEW |
| hub-delayed-capture | DBL_DELAY_CANNOT_RENEW |
| helper-capability | AssertionError |
| helper-native-admission | DBL_LOCAL_SCOPE_AND_ADMISSION |
| sender-current-acl | leader-only policy bypass |
| cached-read-nonblocking | TestReceiverBacklogSlowReadsDoNotDelayHostedWS/delay |
| original-status-nonblocking | wire deliveries / 1 committed creations |
| cache-connection | DBL_READY_CACHE_OLD_CONNECTION |
| cache-deadline | DBL_READY_CACHE_DEADLINE |
| separate-read-pool | DBL_BACKLOG_SEPARATE_READ_POOL |


组长追加的慢查询要求：TestReceiverBacklogSlowQueriesDoNotDelayOriginalDoubleCLI用原真实双CLI端到端判据，注入2秒延迟与挂起两档仍各1创建/1物理投递；TestReceiverBacklogSlowReadsDoNotDelayHostedWS两档均在300ms内先返回原状态、未就绪字段省略。注入确实启动，不是空转；恢复同步等待时原物理投递业务断言红。独立持有唯一业务连接时仍能取得聚合，撤独立池即红DBL_BACKLOG_SEPARATE_READ_POOL。

UI三类撤修（去过期、去主体匹配、去no-store）各在双引擎业务红；真实1d基线模板两引擎红DBL_PANEL_PRESENT。INPUT.diff是实际被撤保护，可在独立SOURCE工作树复做；编译/缺依赖红不计有效刀。首次独立池撤修漏删access变量仅编译红，原文保留且排除，校正后业务红；没有把无效刀换算通过。

## 第二次物理投递：根因与既有窗口

早期同步附加查询在原有100ms限速静默无回包时等了1秒，延长了两个CLI完成到夹具读取收件WS的时间。夹具目标协商ACK但刻意不回ACK，因此session_delivery的既有租约到期重投；相同delivery_id、attempts=2，数据库只有1次创建。这不是客户端再发正文，也不是2次受理。SQLite ClaimSessionDelivery的现有退避起点1秒，后续2、5、10秒等；本单不改。

真实基线1d原幂等格rc0；仅在测试中延迟1200ms观察，不改产品或CLI，原断言即红“2 wire deliveries / 1 committed creations”，并记录attempts=2/state=sent。证据在evidence/gates/baseline-window（原格与单一测试INPUT.diff）。因此原测试本就存在未ACK超过首租约的观察时序窗口，单列既有测试/租约观察风险OBS-P2A-BASELINE-CLI-WINDOW，不在P2a修租约或放宽断言。50ms只缩窗方案已撤回；最终以零等待及2秒/挂起故障注入证明隔离。

## 失败与中止记录（不得冒充最终绿）

- 开发夹具非hex delivery_id按规则被拒，测试直接断言类型panic；仅修合法ID和响应形状，不算产品故障/有效刀。
- 1b82522a整包EXT_TARGET_CLI_CONFIRM首先红：外部dw-ext_误入P2a额外未知提示，首格早退未ACK引发后格计数连锁红；已退出P2f，原兼容断言不改。最终普通恢复路径AST也与基线一致。
- f1aa7d736完整canonical跑完rc1，两helper profile各1495例、各2ERROR：旧SimpleNamespace未带新loop。协商cap才启动可选loop，未改旧夹具/库存/允许清单。
- f1aa7d736真实双CLI物理2/创建1；50ms中间方案不算最终证明，已按上述零等待修正。Hosted新夹具初版仅改返回副本，origin未持久化，三次红header；修测试Store读取适配，保留真实凭据与权限，不算有效刀。
- fde687c9e canonical在repo边界先红：裸sql.Open计数5→6。未放宽边界，改复用repo工厂；边界回到原5/escape1。17919b932完整canonical rc0，但PG整包TestNewInitializesEveryHubMap红新增cache map为nil；16aeae10d补New初始化，最终重跑。
- 需要换SOURCE时中止自己的非最终整门，保留原-15与INTERRUPTED；另有并行边界脚本短暂0字节.esc.err使PG记录dirty，换独立干净工作树重跑；accepted/constructor的单项同样捕获瞬时空文件而标dirty，只留参考，构造器以最终干净PG整包同名格为准。证据均区分SOURCE/dirty/rc，不使用中止或旧源码结果声称最终整门通过。
- 首次独立池刀编译红不计，校正刀另存；各阶段原始失败均保留在evidence/gates，最终有效矩阵单列。

## 集成与回退边界

候选无schema/版本变更。由组长独立复核并集成抬版本；建议Hub先、helper后，新旧协商兼容。回退换回旧组件，不回写投递状态、不清inbox。阈值由Hub进程环境配置，沿既有运维方式重启生效，无新增运行期写配置接口。未做P2b后的“不自动终止、可撤回、无限退避重试”，不宣称已实现完整不中途放弃。

本单不含真实现网验收。只读可见值是受限采样，冷缓存或超时保守未知；显式--backlog后续再查与Console轮询才能取得准备好的合并值。独立复核和发布待组长安排。
