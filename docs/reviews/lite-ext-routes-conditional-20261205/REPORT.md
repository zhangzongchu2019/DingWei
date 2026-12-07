# S-LITE-EXT-ROUTES-CONDITIONAL 实现检查点

**实现交件，待组长另派独立复核。** SOURCE `b790d6d6b4a729a72d18a2037fb4d5b6332eaf28`，实施分支 `coder56solzzc/lite-helper-impl-20261204`。父检查点 `2995607f5592f9ec25d718d8d394ddef42b44672`；中间仅 O-INC-01 文书校验修正。固定 main `c3423c47eb96ea5a8cce83d4105c3cddf7793b6c` 已为祖先，未改写既有提交、未部署或安装依赖。

## 行为

- 外部 Console 注册器同时要求服务和登录组件；默认关、任一组件缺失、开启但装配失败时均不登记外部 Console 路由。既有 handler 的直接调用防御保留，HTTP 404 不充作零注册证明。
- R53 仅在外部开关开启且全部 worker 准入成功后公布服务/登录组件。晚期临时编组 worker 失败与最后席位 worker 失败分别覆盖，不能把公布点移到二者之间。
- 开启成功，三条本人页面/会话/退出路由全部存在，沿用独立外部 cookie、本席、写 Origin、撤销与世代现核；未增加令牌或权限。
- 两个产品文件：`internal/m8/external_console_auth.go`、`cmd/workpulse/r53_extseat.go`；其余为真实路由测试、基线 fixture、规格与证据。原默认路由扫描的三个无条件豁免已移除，无迁移或 scope 改动。

默认关闭整表来自独立 main 工作树的实际 `wireNewPlatform/registerConsoleRoutes`：旧模式195条、N3模式222条，候选逐项相等；不是从候选减去三条路由生成预期。原始 probe、main 输出、fixture 摘要与来源在 evidence 中。其余全Mux注册入口的范围证明见 main-full-registration-scope.json：cmd/workpulse 的生产Go文件除console_routes.go多一个外部注册调用、r53_extseat.go之外，全部与main blob一致（含main.go/newplat.go）；关闭态R53在构造/注册前返回，新增外部调用零注册。因此变化路径已实测，剩余main注册路径逐文件零差；未把此证明写成“启动了完整生产run进程”。

## 具名判据与撤修

正常矩阵包含旧/N3两模式和三个关闭值；真实 R53 装配正常、缺 key、非法 Console OAuth、临时编组准入拒绝、最后席位准入拒绝。两个开启正常分支实际发起本人读、匿名/两种内部cookie、跨席三路由、错 Origin、本人退出及旧cookie失效请求。部分组件三种组合另有直接注册计数。

同一探针在父299修前具名红，SOURCE上正常与恢复通过；原测试文件/golden只覆盖到父工作树，不改父产品。作者刀九项见 `evidence/mutations-summary.json`：无条件注册、删服务门、删登录门、三条开启路由分别漏登记、跨席核验错用本人seat、公布点提前到全部准入前、公布点提前到最后席位准入前。只计原生业务红，不计编译、panic或启动失败。

## 原生门

| 门 | 原生结果 |
| --- | --- |
| pg-full-changed-and-dependents | rc0；含子项{'pass': 3354, 'skip': 43} |
| related-race-count3 | rc0；含子项{'pass': 246} |
| canonical | rc0；双profile各1540（1528＋12）；Python27/shell2 |
| strict | rc0；93/0 |
| same-probes-before | rc1；含子项{'fail': 20, 'pass': 2} |
| knives-positive | rc0；含子项{'pass': 22} |
| knives-restored | rc0；含子项{'pass': 22} |
| browser-chromium | rc0；旧/N3两模式真实本地假OAuth＋PG |
| browser-webkit | rc0；旧/N3两模式真实本地假OAuth＋PG |
| o-inc01-source | rc0 |

改动包与全部仓内反向依赖由 go list 实际反查，共6包：cmd/workpulse、internal/admin、internal/m8及三个依赖fixture包；另加 extconsole/store，对8个目标运行整包命令；其中5包有测试，3个fixture包无测试文件、完成编译，原输出明确保留。PG strict作用于实际PG测试路径。逐包、逐名SKIP及原文在 gate-summary.json 和原始 JSON 日志中。全部固定 GOMAXPROCS=2、Go1.22.2、官方locked Python3.12.3；每门跑前记录df，原码不覆写。

## 保留的初轮红与 O-INC-01

首轮定向 rc1 是新夹具误以为可选 MCP 装配失败必须返回非nil错误；既有可选网关会关闭该能力并返回nil。修正为记录确实到达 Console OAuth 配置点、断言零注册；只有晚期 worker 准入失败要求错误。未因此改产品错误协议。原红与修正后定向/最后准入预检原文保留，最终正式门以固定 SOURCE 为准。

本次也落实组长 O-INC-01：旧 L02 补件 VERIFY 的范围钉在最终文书检查点2995607f，允许docs＋openspec，后续产品不误算成L02补件。原四门、27原缺件SHA、原MANIFEST及L03原报告保持；修前rc1/修后rc0。该修正独立位于SOURCE父文书提交，不修改既有产品。

## 后续与 NOT_RUN

L05独立计划见 `docs/implementation/ext-helper-lite/L05-INDEPENDENT-PLAN.md`，计划已先报组长853fa8bfb8c04158a09168e2aa545c2e：路由检查点12-06T03:00Z，L05a输入内核12-07T18:00Z，L05b只读框架12-09T18:00Z。完整L05预算7.5～13人日不变。

真实飞书、新凭据/外部服务、生产GO、L04收发/首次注入、真实C1帧源/反向输入、真实CLI/WAN、L05c及整片验收均 NOT_RUN／BLOCKED，不能用本件路由与L03浏览器替代。raw-key≤2s与既有最长5s准备窗口的已持有键超时结果，已报组长7a19c18f45194135969f557695f239d5；本件不自改冻结上限，此分支待裁定。

所有证据经 MANIFEST、压缩前后SHA、Git对象与全新远端检出核；原私有env/通信正文不入库。交件核远端后仅清本件scratch，保留证据、冻结件与共享缓存。
