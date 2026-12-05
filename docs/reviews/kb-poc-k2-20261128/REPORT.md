# S-KB-POC K2 受权检索交件

本件交隔离沙箱实现与自测证据，待别席独立复核；不宣称生产接入或自验收PASS，不进入K3。

## 输入、源与新增范围

- K1独立核收：产品/报告tip cae96d989dd2318f12b91c45221de55d9c16247b，qwen独立复核4b22472b，组长确认后授权K2。
- 按恢复派工先交自动收信，再在原分支coder56solzzc/kb-poc-k1-20261126续做。按原补充令合入指定main 3ee430cfc95f11b1543e060eb227d0e4793241aa；合并基9e3c19d68e32ad5b95b0d0bc03baeea432278faf。从K1看见的r67/VERSION变更属获准继承，不是K2改版。
- 初稿2af3278a4445e3d63a8e36dec07a12fdb1b5d81d；PG集成修复a8d6074f4f9a81f58845cbc2c6739b7b8806bfd0；最终产品/测试源f75a215c2a880f12c625f4656f4ecf85fcb598aa。后续交件提交只追加本报告、任务进度与证据，不改产品。
- 相对合并基仅新增internal/kbpoc/{provider,audit_datad,sandbox_policy,provider_test,provider_pg_test}.go、K2 OpenSpec change五件、tools/kb-poc/{README-K2.md,run-k2-pg.py,test-k2-mutations.py,k2pgfixture/setup_test.go}及本报告/证据。既有源码/go.mod/go.sum/版本/Console/helper未修改；不改冻结设计或K1历史任务勾选。

## 行为与关键边界

冻结datad.KBProvider有编译期实现断言。Query返回KBHit.Source不透明引用，QueryPage和Fetch返回服务端SourceAnchor、强Meta与有界正文；ref固定在已核构造scope内。正文catalog只在可信内部初始化/构建时加载完整K1代际，用户Query只读CURRENT元数据，按合成可信主体/企业/owner-domain-visibility先选CandidateSet，engine只能枚举该IDs且Read先校集合。未授权body spy/计分均为0；高分私有条目不改变受权topK与审计受权候选数。

Source ID、Meta/commit/块摘要及锚在同代关联，不默认public/owner。wrapper拒绝未知/重复/未授权ID、非法score；片段按真实命中位置截取，最多400Unicode字符，不因长正文前缀漏掉末尾命中。查询≤256字节、topK默认5/最大20，fetch≤K1块预算16KiB。结果与锚切片返回拷贝，调用者不能污染catalog。

SandboxPolicy.Bind只供可信harness注册的明确合成主体，不从HTTP字段、模型自报名字或服务账号派生。cursor绑定企业/主体/查询/scope/policy/revision/grants/generation/排序位置，fetch引用绑定Source ID和同权限域；每页/fetch重新核权，策略或代际变化拒旧引用。进程重启随机HMAC key变化使旧引用保守失效。真实NP/SP3身份桥接未做。

Query/page/fetch/拒绝均尝试可靠AppendAudit。成功正文返回前审计必须成功，审计前后重新Resolve；失败无正文。审计有query_id、已核主体或unverified、企业、scope/ref/generation、只按受权阶段计算的候选/命中数、allow/deny、闭集原因、稳定Source IDs、UTC；不记录原查询/正文、无权标题/路径或过滤前全库规模。DatadAudit不用旧void audit。拒绝审计也失败时仍拒读，不虚称已有记录。

Ingest(KBDoc)总拒绝，BuildVerifiedLocal仅保留K1验证过的内部具体Reader/Gate构建通路，无UI/工具入口。原FSGrep不参与此provider、不挂载全索引Dir；旧HTTP误接本provider也因无可信context拒query，coordinator不能绕过Ingest。**旧FSGrep原实现仍保留历史行为，正式一期接线前须另行关闭/改造旧旁路，本单没有修生产入口。**

## 正式验证

最终源f75的专用临时PG：datad与kbpoc合计126 PASS / 0 FAIL / 0 SKIP，普通UID1001，专用库dingwei_test_kb_k2、独立角色、动态回环端口，进程退出0、本人postgres剩余PID为空、私有DSN/角色目录已删除。新PG用例实际证明query/fetch/拒绝审计已提交，关闭真实audit writer后读取失败关闭；不用MemStore冒充PG。脚本不导出原PG私有日志或DSN值。

定向race：18 PASS / 0 FAIL / 1 SKIP / 0 DATA RACE；唯一SKIP是TestK2AuditDedicatedPostgres（该回合无DSN），已在上述专用PG非race门实际通过。不能将两种读数混称“PG race通过”。

九把撤修均baseline0、mutant1、restore0，且正式测试断言红，不接受编译失败：

|条目|撤修|正式断言|
|---|---|---|
|KBK2-001/002|先授权候选门|私有Source到达engine枚举即红|
|KBK2-003|强Meta owner校验|非法清单刷新不得成功|
|KBK2-003|命中位置片段|长文末尾Unicode查询仍在片段中|
|KBK2-004|cursor权限绑定|变策略后旧cursor必须拒绝|
|KBK2-004|CURRENT/catalog代际门|冷Query不得读旧catalog|
|KBK2-005|审计失败关闭|审计失败不得返回正文|
|KBK2-005|拒绝审计|每个拒绝都有审计尝试|
|KBK2-006|统一错误字符串|hidden/notfound必须同单例闭集错误|
|KBK2-007|Ingest拒绝|不得绕过内部已验证构建通路|

KBK2-008由新增范围、专用PG地址正检、完整门与进程清理证明；没有删除测试库限定去连接任意库。并发八Query、身份/企业/owner/visibility/no-default、审计中撤权、引用篡改、suspect与代际切换、清单错块/错版本、错误结果空结构和旧HTTP负测均在正式包内。

完整canonical、strict与最终静态门以GATES.json最终读数为准。canonical于2af清洁源启动；后续产品改动只在新增K2目录，受canonical执行的helper/scripts/deploy/view-service/internal/m8及其既有依赖与启动源逐字一致，新产品由最终f75的PG/race/撤修门覆盖。最终静态门再核当前新增源，不拿旧源产品读数外推；等价范围见SOURCE-EQUIVALENCE.json。

## 已发现并修复的真实反例

1. 初稿scope使用NUL分隔，内存审计可存，但PostgreSQL JSONB拒绝\u0000，导致实际PG读取按设计关闭。初轮124 PASS/1 FAIL/0 SKIP留存，a8d改为结构化JSON tuple字符串，并加审计不含NUL回归；修正后125/0/0，最终新增片段回归后的f75为126/0/0。
2. 原片段只取前400字符，合法长文在后部命中时片段未含命中。正式用例先红，f75按Unicode命中位置取有界窗口，撤回该定位门再次业务红。
3. 首轮两刀因Go unused变量编译失败，均明确不计有效。修正overlay保留变量引用后，最终九刀皆正式断言红；初轮日志留作历史，不包装成保护通过。

## 限制与下一步

只有合成授权与隔离索引，没有接真实用户/NP/SP3、后台采集、HTTP/Console/helper、真实四ref全文或生产PG；K3页面/20题召回/K4整包另单。body spy仅证明用户查询阶段的未授权读体/计分隔离，内部可信初始化仍读取完整K1代际；不声称物理I/O或远程时序侧信道已完全消除。审计保留/阅读角色、生产授权与网络响应的跨系统事务仍另定；不把本地并发测试当真实全局事务保证。

交件后等组长另派独立复核；不自验收、不推main、不部署，不启动K3。
