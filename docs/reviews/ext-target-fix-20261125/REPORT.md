# S-EXT-TARGET-FIX 实施自测报告

实现及本机自测已完成，候选交件；独立复核与上线由组长另派。本单未部署、未升级席位helper、未发真实外部消息、未推main。B交件分支冻结未动。

工蜂wego-ai/dingwei；分支coder56solzzc/ext-target-fix-20261125。基d8b83ee440160e0dc82e1c3c74eb6283dba8e681，产品/测试源与tree见SOURCE.json。最终交件tip只追加docs/openspec，以回信及ls-remote原行为准。派单组长2026-11-25T10:05:30Z；定因5711475e。回执request_id=869d195ff0064fb08c99184627d286a1，to=opus50tc2k.zzc，local_queued不等于已读。

## 最终行为与最小范围

1. targets只删显式跳过external的3行；上游MentionCandidates的AgentsCanCommunicate/ExternalAgentsCanCommunicate不变。源external仍不能取内部helper恢复目录，1024条上限保留。
2. 恢复入口只去掉目标external一项拒绝；active Agent/owner、全名与稳定ID匹配、认证sender、当前consent、AMR限制均保留。通过后按target.ID调用原PG外部inbox，既有source/target/source_message_id摘要唯一键及正文冲突拒绝保留。抽出routeExternalSeatTarget供已解析的稳定身份使用，不再次按名字取替代Agent。内部To重写仅留在内部分支，外部保留原全名用于观察事件。零迁移。
3. helper receive与query_status精确接受dw-ext_后64位小写hex，同时保留dw-dlv_后32位。未放宽任意前缀/短串/大写/尾随字符，也未改来源、当前WS、nonce、durable、取消或pending清理。
4. 实核发现派单未列的第三道调用端白名单：send_dingwei.checked_outcome仍只认dw-dlv_；只改前两处会令CLI/MCP把真实持久queued降回unknown。因此同步改该处同一精确格式，已通过5d8caf19638d4949bba2749d4ccb1589报告组长，并补真实CLI --status和MCP dw_send_status经实际IPC验证。无此修正的正式调用端撤修刀必须红。
5. 只改7个产品文件、4个测试文件；CHANGES.diff给原文全量对照。自动回程禁用名单、replyToOrigin:89-95及出口门均零差异。没有修改B的结果状态机、生命周期/lock、版本、依赖或inventory。版本沿D-B01：实现期不占号，随B冻结/发布统一恢复同号；现在不打helper包。

## 真实受控链路与验收

`TestExternalTargetOldAndNewHelperPG`：临时真实PG、原生identity/tempgroup/extseat服务、真实认证Hub WS；所有凭据和数据均临时synthetic，未读在线helper配置。外部owner由IssueToken独立生成，与发送席owner不同。

- 冻结r61 4a349ee59a1d8d7b8b9c562c462bded2f8b0f192经Git导出原helper包，明确断言__version__=.41，无产品改写。实际queue/handler/recovery/broker在新Hub取目录并发出；发送方unknown。仅测试把同一原意图的调度due时间提前，累计恢复三次；真实PG Check/Wait仍仅一个原正文、一个delivery ID。
- 当前helper与同WS真实协商B能力，向真实IssueToken生成的ou_AG形式外部全名发送；实际handler入本地队列，writer/broker经WS得到dw-ext_持久queued；后续step不重发。真实Unix IPC监听后，实际send_dingwei子进程--status rc0且无stderr；实际mcp_shim._send_status经同IPC保留hub_durable_queued。
- 逐个重用上述source ID但改正文，PG不改原行、不增加行、不给queued；错公开全名但固定同target ID则target_identity_changed。解散权威AG后，即使目录镜像尚在，候选被过滤，持旧target ID直发permission_denied、PG零新项。
- helper正式负测包含错WS、错nonce、弱durable、短/大写/带尾部字符ID、错caller/source；原内部ID、取消与断线用例均保留。真3.10.22/3.12.3相关73例各自rc0（包含原writer生命周期），原文见evidence。

“旧helper可达”不等于旧helper能确认：.41不认dw-ext_而继续原有界恢复，PG摘要幂等防重复；未给它伪造dw-dlv_。只实际实跑冻结.41和当前helper；.44/.45中该Agent路径与格式守卫相同的兼容判断属源码推断，不冒称逐版现场实跑。

## 新增名称域裁定与改动点

组长2026-11-25T10:15:52Z批准第三道caller白名单；2026-11-25T10:34:41Z批准名称域冲突纳入本单（delivery cf4fddf8dfc20cfd66812b5422361b36）。scope-checkpoint/是裁定前问询及真实红例的历史快照，不是本报告的当前结论。新增两件产品改动单列PREFIX.diff，全部挂点行号见HOOKS.json：

| 文件/行 | 新增行为 |
|---|---|
|internal/m8/external_send.go:205|没有B字段、明确带Agent恢复协议key的帧交给紧随其后的恢复入口；false/畸形flag也会被该入口拒绝，不能落legacy Feishu。|
|tools/sessionhelper/sessionhelper/outbound_queue.py:119|按语法而非ou_/oc_前缀分类。只有完整合法飞书三段走external；合法Agent全名查稳定目录，查无仍拒。|

helper完整改动点共3模块4挂点：outbound_queue.external_target、outbound_receipt.receive:133、outbound_receipt.query_status:150、send_dingwei.checked_outcome:235。outbound_recovery、app、asyncio_compat、全部driver/lock/lifecycle产品字节相对冻结B不变。

测试删除面说明：原test_explicit_personal_group_two_and_three_part_addresses_write_once改名为three_part，四种正向中的两种旧两段形式按最新裁定移为独立静态拒绝负测（零帧/零fence）；没有删除两种覆盖。合法三段两种正向及原逐字段断言保留，原counts 4→2仅对应当前正向种类数。新增旧两段fence模拟原五列记录，--status仍unknown/原source且不重发；新提交两段静态拒绝不改旧行。旧.41/.44/.45二进制未升级时不改其行为。短名以ou_/oc_开头时请使用完整Agent全名，不猜测裸open_id或替代owner。

真实PG测试现在使用ou_AG前缀跨owner目标，同连接真实B能力已ready，普通消息带ipc_body_amr_v1，防止用缺标记fixture绕过冲突。新正式探针确认三种前缀域归属，另测把Feishu三段伪装成Agent恢复协议true/false/畸形flag均被拒且零出站。未授权前缀Agent分别在helper目录与Hub当前consent两层拒绝。

## 查询与策略边界

queued仅表示Hub持久接管，不表示外部Agent已读或模型执行。query_status此次只是允许精确外部ID进入原协议；Hub现行delivery_status_query_v1及MCP dw_delivery_status仍限内部session_delivery，外部阅读状态可能unknown/不支持，不伪造结果。本地按caller request_id的--status/dw_send_status能返回已有持久queued。查询未知不会把已确认项重新发送。

静默禁用自动回程提示候选仅登记：逐回合/流式处理处直接追加提示会重复刷屏，连同限频、去重及正式负测超过20行；本单不展开，不改禁用策略。真实外部MCP通信、飞书、三席helper升级及生产GO均需另授权。

## 门与撤修

最终读数由GATES.json、KNIVES.json与原始日志机核；不得把初轮失败或环境错误删掉。

| 门 | 最终读数 |
|---|---|
|run-build-tests完整|rc0，claude/codex各1368/1368，inventory100，27 Python文件＋2 shell；逐文件缺项负测未删。|
|Go整包|cmd/workpulse、m8、version最终三包rc0；其余9包本单前轮rc0且包目录源零差异，GATES.json附git diff证明。合计12包PASS3547/FAIL0/SKIP42，包含派单八包，PG strict=1/skip_ok=0。|
|浏览器全量不选格|idle整包68/68，aggregate_rc0；Chromium141.0.7390.37、真WebKit26.6、Playwright1.56.1，正式两条PWA WebKit腿均绿。|
|OpenSpec/check_coords|strict 68/0；checked377/missing0，均rc0。|
|真解释器专项|CPython3.10.22/3.12.3各73例rc0（原生命周期覆盖在内）。|
|撤修|16刀、25次指定业务红、恢复25次绿；caller白名单刀另跑实际CLI --status。|

新增名称域使受影响三包与helper完整门在源5d1e86bc765057193fdab75256f5713a40b77bb6上重跑；其余9个Go包目录相对前轮c7c988107零差异，读数有效，未重复累加。浏览器idle从文档检查点bf4453b1启动，整个view-service/runner/Console页面源码相对最终源零差异，未因后台名称域补修挑选或删除套件；它完成后才记录68/68，不把首轮2红覆盖。flood 4575/s→idle5994/s，offturn历史顶端10s等待超时→idle原断言全绿。未改阈值。两个引擎版本另实启重算于BROWSERS.json。
每刀恰好替换1处，目标不存在自检报错。最终16把独立刀、25次指定业务红、恢复25次绿；实际CLI --status撤caller白名单红于EXT_TARGET_CLI_CONFIRM，恢复rc0。Go计数含测试框架父/子格与子进程事件，不当作独立故障次数。

初轮失败保留：新增Go探针未用context import导致编译失败；Git archive初次未设仓根cwd；撤权初次只删AG镜像未解除真实AG（证明两者不是同一权威）；MCP探针初次只配SH socket而未配DINGWEI socket，真实CLI已过但MCP报ipc_unavailable，现已正确隔离两者；browser --output参数错误按rc2登记，正式全量改用--receipt。撤修首轮遇到if !allowed两处同串即报count=2拒绝执行，后收紧为含拒绝分支的唯一目标。稳定名称守卫首刀曾因删除唯一strings用法而编译红，明确不计业务红；后改false&&保留表达式，才命中指定业务红句。飞书分类广刀初次令另一取消测试等待永远不会出现的写出事件，300s预算超时且finally恢复；该超时不计业务红，后仅跑直接对应的原正式正向用例并命中指定红句、恢复绿，产品路径未替换。原始输出不清洗成全绿。

## 复核入口

SOURCE.json核Git与字节；CHANGES.diff核删除面；GATES.json/SKIPS.md核整包与逐名跳过；KNIVES.json/probes/MUTATIONS.py核指定红句和恢复；SHA256SUMS/VERIFY.py核证据完整性。REPRO.md给规范环境及命令。继承B包只在冻结B坐标运行其VERIFY，不要求旧B只docs差异约束覆盖本次合法产品改动。
