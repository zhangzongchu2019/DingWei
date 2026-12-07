# L05b 本人只读 View 独立框架检查点

**本片实施门完成，待独立复核；不是整片L05或真实C1验收。** 新SOURCE `e10a7dbbfb1ff52b021a06af5cf18084efa4c742`，父检查点 `1b267b16f757c103fb190484d49205fb610ae37d`。分支 `coder56solzzc/lite-helper-impl-20261204`，仓库 `ssh://git@git.code.tencent.com/wego-ai/dingwei.git`；精确证据tip由交件消息及ls-remote给出。SOURCE/tree/11文件清单见SOURCE-SCOPE.json。

## 范围与行为

原本人 `/console/ext/{seatID}` 页在L03服务端现核成功后输出只读框架。只加编译内嵌的固定脚本及其精确SHA256 CSP，姓名仍html/template自动转义，帧正文只写textContent。登录/其他页CSP不变，没有新增路由、scope、token、迁移、依赖包或真实OAuth调用。条件注册收口b790/1f0冻结逻辑与RequireExternalConsolePrincipal本身未改。

被动模型固定seat_id；连接轮换epoch、严格安全整数seq，拒旧帧/重复/跨席；序号缺口清画面并提示history_gap，完整snapshot才能恢复。单帧UTF8≤32768字节，历史≤1MiB/1000事件；epoch记忆≤64次且不复用，超限须新建实例，不无界留存。disconnect清内容并拒迟到帧；显示实例也核seat绑定。参数只是本地可信适配接口，**没有宣布生产C1线协议**。

生产页没有帧提供者或任何自动连接，保持未连接提示；没有输入控件/写路径、SSE、frames/input端点、WS、iframe消息监听、动态HTML或自动外链。全局库仅提供被动模型/文本显示，不是授权或真实帧入口；不能拿客户端seat过滤替代服务端授权。模拟帧只在隔离测试注入，实际C1/CLI/WAN、首次注入原scope及L04/P2f继续BLOCKED。原raw-A硬2s内核未改；L05a仍非整片验收，本轮不重跑已独立核过的raw-A专属刀。

## 同一SOURCE的门

| 门 | 原生读数 |
|---|---|
| 官方Go1.22.2，GOMAXPROCS=2；run-build-tests | rc0；Claude/Codex各1581（1569+桌面12），Python27、shell2，115文件清单未下调。 |
| 新真实本人页浏览器 | Chromium rc0、WebKit rc0，各52格（旧/N3各26）；原L03真实登录/PG/cookie/跨席/撤销守卫，合成帧。 |
| 原L03浏览器两腿 | 两引擎rc0，各旧/N3两部署；原日志保留。 |
| 改动包及仓内反向依赖整包 | 六包命令全部rc0；3包实际有测试，3个fixture包无测试文件仅编译；2567个具名PASS事件、38个具名SKIP、0FAIL，见下表及SKIPS.json条件原文。 |
| 相关race -count=3 | rc0，9个具名测试各恰3轮，共27个PASS事件；含新页面两项和原L03旧/N3守卫。 |
| OpenSpec strict | SOURCE与最终docs各rc0，95/0。 |
| runner登记 | 新两腿已入SUITES、WebKit参数已入SUITE_ARGS；环境注册/PWA分路selftest均rc0，无新未登记env输入。 |

反向依赖以`go list ./...`的完整`.Deps`闭包反查，不是手挑；flags为HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0。包与全部具名SKIP原条件可独立复算，不将无测试包冒称PG功能通过：

| 包 | rc | 具名PASS / SKIP | 范围 |
|---|---|---|---|
| ./cmd/workpulse | 0 | 344 / 8 | 完整整包 |
| ./internal/admin | 0 | 274 / 1 | 完整整包 |
| ./internal/m8 | 0 | 1949 / 29 | 完整整包 |
| ./view-service/console-hosted-page-fixture | 0 | 0 / 0 | 无测试文件；仅编译 |
| ./view-service/console-pwa-handler-fixture | 0 | 0 / 0 | 无测试文件；仅编译 |
| ./view-service/lite-external-console-fixture | 0 | 0 / 0 | 无测试文件；仅编译 |

## 撤修、父件与恢复

11把显示库刀分别去：seat、epoch、重复seq、UTF8帧容量、缺口清屏、断线清屏、事件数上限、字节上限、安全文本DOM、显示实例seat、epoch不可重用。两个真实浏览器各一轮，**22/22原生rc1且红在对应具名业务断言**，正常/恢复各引擎rc0；MUTANTS.json含SHA、UTC、断言与原生rc。该harness加载同一JS源的撤保护字节及同一业务oracle，不是Go/鉴权/真实C1的替代门。

另两把Go页面刀：unsafe-inline替换精确CSP→`L05B_ONLY_COMPILED_SCRIPT_HASH_ALLOWED`红；去服务端principal存在检查→`L05B_UNAUTHENTICATED_PAGE_CONTENT_ZERO`红；两次原生rc1、恢复rc0。真实页面浏览器还实测未授权script不执行、恶意帧仅文本、跨席/撤销页拒绝及内容零泄漏、零terminal/外部网络。

同一新探针复制到父1b检查点，两引擎原生rc1，都先红在`L05B_EXACT_HASH_CSP`，是父件尚无本片的预期业务红；不是TypeError/缺库/启动失败，不把其算候选回归。初轮dirty预检（Go两项及Chromium50格）发生在最终显示实例seat断言补齐前，仅作诊断；全部正式门只认上述新SOURCE。保留原日志，不用后轮改写前轮。

## 复现、完整性及NOT_RUN

- ENVIRONMENT.json记录普通uid1001、官方Go工具四SHA、既有Playwright/WebKit wrapper/PG工具与严格flags；独立HOME/短TMPDIR/GOCACHE，不继承在线身份或真实DSN，不安装系统包、不动共享缓存。所有门跑前df有原文，均高于100GB。
- 证据全部入Git：压缩日志有解压原文SHA，MANIFEST/SHA256SUMS全量覆盖，VERIFY核Git blob、SOURCE谱系、docs-only追加范围及22把JS刀的实际字节SHA；独立SSH全新克隆再核，不能以工作树存在替代入库。
- `probes/REPLAY.py`参数化入口已在另一自建目录原生rc0复现22项具名红及恢复绿；rc0表示重现撤修判据，不是mutant通过。Go页两刀原始字节修改与恢复另附可复现入口。
- canonical全量浏览器runner **NOT_RUN**：本独立框架按批准计划跑新两腿和旧L03两腿，不冒称全量runner通过。发布build.sh/新制品 **NOT_RUN**：此处只验证实施检查点，无发版任务。
- 真OAuth、真实帧源/C1/终端输入、CLI/WAN、完整单写者/提及/仲裁接线、L04/P2f、部署/现网均 **BLOCKED/NOT_RUN**，不能用合成帧或loopback冒充完整外部View验收。没有并main或部署。
- L05b独立范围截止仍2026-12-09T18:00Z；L05a按上一单实际插队约50分04秒顺延到12-07T18:50Z。R72返工到件另按组长6小时窗口插队，本次不擅自判作者75ba返工。
