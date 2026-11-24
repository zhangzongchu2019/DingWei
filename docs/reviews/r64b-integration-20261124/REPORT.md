# S-R64B-INTEGRATION

状态：集成自测通过，交独立复核。执行身份 UID1001 coder56solzzc；不部署、不触现网、不推 main，不出发布制品。

仓库：工蜂 `wego-ai/dingwei`。分支 `coder56solzzc/r64b-integration-20261124`。集成/测试源锚 `434e151837100ff262ccfa994677940f6bafb2da`，源树 `81e0b8cdb465e3420e585efa04eb2f426ebcea6e`；后续交件提交只增加报告与证据。基 `5e7bd343d2766ea08ef5d9a6803d8dd04e6abb82`。版本元数据 0.2.3.45。

## 合入链

|序|冻结件|no-ff merge|第一父|第二父/冻结输入|
|---|---|---|---|---|
|1|A 私聊回复路由|`c29b400d6925fa2b1d94d474f6078e3bbc0633a6`|`5e7bd343d2766ea08ef5d9a6803d8dd04e6abb82`|`dad976f71216e4bb88eac2a31de1149369fb395d`|
|2|B 账号观察/本人查看|`17a64618441aa688eb8154f3df4e234b2376fb68`|`c29b400d6925fa2b1d94d474f6078e3bbc0633a6`|`1b90a1df0845dd0c4122ad41163ea300ff7bfbe3`|
|3|未知投递|`b69b7da7a17ad108dd2774724f4df066a42c5034`|`17a64618441aa688eb8154f3df4e234b2376fb68`|`f8e2228e014f7cfb9f17bc6f8484cd235ee9f21a`|
|4|PWA|`97a99a681823196d9977886fed5cd753cc0fc9fe`|`b69b7da7a17ad108dd2774724f4df066a42c5034`|`2bd1532c7016c516d34143446832c3a54d4bbf2f`|
|5|MCP 自动收信文档|`e73ea677a6fb006f3c27e3b3ba27fd00ea528c84`|`97a99a681823196d9977886fed5cd753cc0fc9fe`|`aafbef65155e52b7ea169b94d449fcf61bd2a971`|

只合以上五件；没有顺带并入 r64b 登记项。文本冲突、自动合并交叉及版本钉值的具体取舍见 [CONFLICTS.md](CONFLICTS.md)。源码范围与 PWA/热修保留检查见 `evidence/FINAL-SOURCE-AUDIT.json`。`evidence/INPUT-LS-REMOTE.txt` 为输入坐标读数。

## 新旧数据库

PG strict=1，短 TMPDIR，独立临时实例/目录；没有连接现网、使用现网 SQL 或复制凭据。

|路径|SQLite 迁移账本|Hub PG 账本|结果|
|---|---|---|---|
|新库|83|23|rc0；随后再次迁移无新增、ledger 完全不变|
|真实 r64a checkout 建旧库|81|21|先用 `5e7bd343` 的真实引擎建库，植入旧投递与 canary|
|原库交集成引擎升级|81→83|21→23|rc0；PG 仅应用 0118/0119，旧 migration digest 全相等|
|升级后再启动|83|23|rc0；没有重复迁移或旧数据重建|

SQLite 新号 0083/0084，PG 新号 0118/0119；编号无冲突，基线旧 SQL 文件字节未变。PG 文件目录含非 Hub 域文件，目录总数不等于 Hub 账本。`FR1OperationID` 与 `TargetAgentID` 同时写入后经正式仓储 API 读回相等；旧 SourceAgentID、SQLite 与 PG canary 都保留。见 `MIGRATION-RESULTS.json`、五份逐相结果与 `migration.log`。公共 probe 由两端 checkout 独立编译，探针 SHA 与路径见 `MIGRATION-SOURCES.json`；源码在 `probe/`。

## 门

|门|完整读数|rc|证据|
|---|---|---|---|
|Go 四包整包 PG strict|cmd/workpulse 309 PASS / 8 SKIP；m8 1749 / 45；store 717 / 5；internal/version 5 / 0；合计 2780 PASS、0 FAIL、58 SKIP|0|go.log、GO-COUNTS-SKIPS.json|
|完整 run-build-tests|claude/codex 各 1344/1344，inventory 99；其后 Python 27、shell 2 及脚本其他门走完|0|helper.log、HELPER-COUNTS.json|
|OpenSpec 1.16.0 --all --strict|64 PASS / 0 FAIL|0|strict.log|
|正式全量 browser runner，不选格|68/68 suite rc0，aggregate_rc=0；含 PWA 两条显式 WebKit 腿及账号页内部双引擎|0|browser.log、browser.receipt|
|额外真 WebKit MOBILE-2 / 热修|MOBILE-2 38/0；composer 12/0、initial-history 7/0、gap 4/0|0|WEBKIT-MOBILE-HOTFIX.json、四份 raw log|
|真实引擎新旧数据库迁移|fresh、r64a upgrade、repeat 全通过，83/23 双字段 roundtrip 与 canary 留存|0|migration.log、MIGRATION-RESULTS.json|
|PWA/未知筛选组合正向及撤修刀|正向每引擎 12/0；仅撤声明默认值，两引擎均业务红，replacement_count=1|正向0；刀1|PWA-COMPAT-KNIFE.json、pwa-compat-final/knife-*.log|

规范环境记录在 `evidence/ENV.json`：`env` 白名单重建，隔离 HOME，lock venv PATH 优先，TMPDIR=/tmp，PG strict=1 / skip-ok=0；未继承生产 env。Go 测试工具不是发布构建依据，本单不构建制品。实际浏览器：Chromium 141.0.7390.37、真 WebKit 26.6，见 ENGINES.log。WebKit 用已存在的用户态 wrapper，不安装 sudo 系统包、不假装 Chromium 是 WebKit。

正式全量 runner 无 suite 参数、不选格，68 个注册套件全部执行；其中 PWA contract 和真实 Console/iframe 各有显式 Chromium/WebKit 两腿。 账号页 suite 内部也实际执行 Chromium/WebKit × 393/1280 四格。账号页版本日志统一读取入口模块的 package.json，故 WebKit 行的 playwright=1.56.1 指入口元数据；真正 WebKit 库为 1.63.0、引擎 26.6，原始模块和 wrapper SHA 详 ENGINE-PROVENANCE.json，不把该元数据误作 WebKit 库版本。旧格以各自注册引擎执行，**不声称所有 68 套均能切成 WebKit**。额外在最终源锚用 `--webkit` 跑 MOBILE-2 及三套 renderer 热修，四套均 rc0。详 `WEBKIT-MOBILE-HOTFIX.json`。

Go/完整 helper 启动源锚与最终源锚之间仅新增浏览器测试夹具与复核迁移 probe，产品 Go/helper/renderer 和四包测试无差异；probe 经 repo API 修正后才启动最终完整 helper。见 `GATE-SOURCE-EQUIVALENCE.json`。OpenSpec 与最终 full browser 在最终源锚重跑。报告追加不改变产品与运行门输入。

## 发现与刀

未知投递下拉框与 PWA dirty 检查的组合缺陷见 CONFLICTS；最小产品修正为一个显式默认属性，未放松 PWA。两引擎各 12/0；仅撤该修正各 rc1，红于原句 `clean real Console and iframe allow confirmed activation`。原始双引擎失败、DOM `selected/defaultSelected` 读数和替换次数=1 自检都留档。

中间诊断不混作最终门：第一轮浏览器在原源锚开始，PWA 失败后曾在其后半段修改本地源，故整轮仅作诊断；另有两次新增夹具因折叠的 select 可见性超时而红，已用真实控件 force 选择修正，未改产品保护。最终完整 runner 固定源锚运行。迁移探针初稿有 QueryRow 返回值编译错误；一次补跑漏传路径而明确失败；另一次完整 helper 被直接 sql.Open 的 review probe 阻断，已改 repo API，两端探针相同并重跑。所有失败原日志保留，未删失败格或加豁免清单。

前两轮 full runner 另有 `feishu_account` 环境红：本地双引擎 Node 适配目录只暴露 index.js，缺 `playwright/package.json`，账号页格在业务断言前读取版本即 MODULE_NOT_FOUND。第二轮其余 67 套 rc0，仍如实记 aggregate rc2。补齐原 Chromium Playwright 包元数据的 symlink 后重新完整跑 68 套；没有改账号测试、跳过它或拼接单格结果。环境更改和包元数据 SHA 在 ENGINE-METADATA-FIX.json。

## SKIP 与验收边界

Go 每个 SKIP 的测试名、包与原因为 `SKIP.md`，不把跳过记为通过。另有以下现场格未经授权、不代作：

- FR1-LIVE-01／FR1-LIVE-02／FR1-LIVE-03：真实飞书私聊回复路由灰度，待组长授权窗口。
- FB-LIVE-01／FB-LIVE-02／FB-LIVE-03：分别为真实机器人注册/登录补 union、真实 MCP OAuth 完整签发后观察、业主 N3 本人列表核对；本次只有正式合成测试，没有真实账号操作。
- PWA-S002-iOS-Safari-AddToHomeScreen-ColdStart／PWA-S002-Android-Chrome-Install-ColdStart／PWA-S007-iOS-LoginLogoutSessionRevocation／PWA-S007-Android-LoginLogoutSessionRevocation：物理安装、冷启动与认证撤销待业主或授权真机执行；WebKit 自动化不等于真机验收。

没有自动重发旧 unknown，没有向业主飞书发送消息。未新增部署、重启或 GO 授权。源码只经 Git 交付，未使用文件服务。

## 既有观察

`renderer_c2` 原套件的 T-166 legacy 中断四格仍打印 KNOWN-DEFECT；不是本次新回归，也没有在本单修复或降级。该测试文件相对 main 5e7bd343 的 blob 完全相同（PREEXISTING-T166.json），既有门控口径保留。逐句列在 SKIP.md 的既有观察节；runner 套件 rc0 不等于这些既有缺陷已修好。 任务看板日志的 K13 deferred 亦对应具名 Go SKIP（尚缺 case-record model），没有在本单补做或冒记覆盖。

## 复核入口

`python3 docs/reviews/r64b-integration-20261124/probe/VERIFY.py`；`sha256sum -c SHA256SUMS`（在本目录）。raw `.log` 使用 `git add -f` 入库，并纳入 SHA256SUMS。独立复核由组长另派。

本次最终全量压力读数：flood 推入 5996/s、事件峰值 20001/20100、全文一致=True；late-order 推入 5983/s、事件峰值 20001/20100、全文一致=True。未出现需要以 idle 重跑消除的新 40P01 或抖动红；原始各轮结果分列保留。
