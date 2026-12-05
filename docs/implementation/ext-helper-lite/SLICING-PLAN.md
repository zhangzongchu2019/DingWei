# S-LITE-HELPER-IMPL v1 切片计划

本次交付 **docs-only 切片计划**，产品与迁移均未开写。实施分支 `coder56solzzc/lite-helper-impl-20261204` 从 r71 冻结发布件 `29657998e3a69abebd4da691dea9455948b5aa39` 建立。下列业务门和撤修刀均为实施验收计划，实际执行记录另见 VALIDATION.md，不预填实现 PASS。

## 1. 冻结输入、当前基线与交接

- 派单来源：opus50tc2k.zzc 的 S-LITE-HELPER-IMPL（2026-12-04，本席回执 request_id `631c6b80ff4f`），第一步收到后4小时内交本计划。复核方由组长另派，设计方qwen或togpt60待定。
- 设计 R4：`45be96c5f`；定稿注记：`33775b5212a8c1e3db293656dd9bcb2d48a421af` 的 `docs/design/ext-helper-lite/DESIGN.md`。本席R4复核PASS `bb967d5f5`。完整40位及design blob见[INPUTS.json](INPUTS.json)。本文按修订§10–13覆盖历史前缀，费用唯一取§11.3。
- 业主㊿-补236：D1复用helper；D2 lite唯一持席位令牌、Hub令牌模型保持；D4 v1不支持Windows原生；D7=A不自动重开过期编组；D8一条不丢、发送方可见积压；D9 Claude资源与View选择器两路都做。
- ㊿-补246：安装默认A=TOFU，发布页及安装入口明示首次信任下载源、源失陷时首次安装不设防；独立公告摘要校验为可选加固入口。安装后固定根及升级验签保持硬门。
- ㊿-补248④：**v1不做本地loopback View降级页**。OAuth/PKCE的一次性回环授权回调仍按既有native-app流程使用；不把授权回调扩成CLI画面服务。Hub通道断线时提示断线，本地CLI直接交互继续。
- 本次起始观察main=`1d5941bc690182d7c54250833e665229f9614cb5`，尚未包含r71冻结件。每次交片前fetch；确认main含296后，在本实施分支追加merge新main、记录merge前后tip和冲突处理，不改写已推提交。main尚未快进时不把旧main重复merge作“已集成”，本计划先按296交；main实际更新及复核读数入每片输入记录。
- R8巡检增量复审一旦另派，按组长插队；先停在可重入检查点，保存本片SOURCE、dirty清单、正在跑的门、证据和下一步。P3-a/57与P3-b/91已核收冻结，不搬动其工作树或冻结件。

## 2. 在296上的复用核查

| 面 | 当前可复用件 | 本件实际增量 |
| --- | --- | --- |
| helper核心 | app.py、inbox.py／inbox_*、send_dingwei.py、本地出站账本、CLIAdapter、injection_safety.py | 传输和身份接线，共用FIFO／幂等／注入协调器，不复制第二套worker |
| 外部通讯 | internal/mcpgw/gateway.go 的POST /api/external/四通讯工具、extseat收件／路由／received ACK；15天续期已在r71 | 长轮询循环、出站账本适配与失败分类；不改四scope文本，不添并行持令牌客户端 |
| 默认规则 | RulesCache、default_rules_client、defaultrules.Resolver；mcpgw/default_rules.go已按seat.AgentID组装规则访问主体，已有MCP辅助工具 | 冻结设计的REST辅助适配与lite接线；296的generic REST只接POST knownTool，不能把现有MCP辅助工具误称已实现GET /api/external/rules |
| Console/终端 | m8内部登录、内部owner守卫、terminal.go、injection_safety.go、renderer受控DOM草稿组件 | 独立外部cookie／会话／本人View、C1 REST/SSE、输入seq/epoch和raw-key有界仲裁；不借内部用户投影提权 |
| backlog | receiver_backlog模型、Hub合并、helper快照和现有呈现 | P2a／P2f能力按其权威契约交接；本件D8仅external spool差异，P2f外部承载未核闭环的部分列依赖，不重复报价 |
| 安装/升级 | bootstrap.py、package_release.py、self_update.py、update_launcher/{launcher_main,guard}.py、macOS install-launchd.sh | TOFU入口、固定根、canonical签名catalog、公共同源只读分发、sequence、外部offer与原生平台门 |

现有runtime lock只锁websockets，不能假定已含Ed25519验证库。L01先核已有验证后端与跨平台可用性；验签依赖不足即列依赖单停报，不临时apt/brew/系统pip、不自写密码算法或跳过验签。发布真实签名私钥交运维custody，本席仅用公开测试向量和虚构测试标识写离线测试。

## 3. 切片顺序与预算

执行顺序分为安装/唯一持令牌、Hub与收发/View、升级回退三段。下表是冻结费用行的重新分摊，不另加已完成复用成本；单位为人日，等待测试机、授权或独立复核的日历时间另记。R53相关实现门中的本路包＋m8/store整包、race三遍按片执行，收口工时4–6单列为跨模块/真实环境门，模块自身单测在其原行内，不重复计费。

| 片 | 可复核交付 | 人日 | 冻结费用行分摊 | 前置 |
| --- | --- | --- | --- | --- |
| L01 | 安装包边界、TOFU与固定根骨架 | 3–4.5 | D5 2–3＋打包1–1.5 | 设计输入冻结 |
| L02 | OAuth、唯一持令牌、external profile／shim裁剪 | 4.5–7 | OAuth2–3＋profile2–3＋传输基座0.5–1 | L01 |
| L03 | R53辅助能力契约、外部Console会话与授权 | 3–5 | D3登录2–3＋合同1–2 | L02；迁移写前报号 |
| L04 | 持久收发、received映射、规则REST屏障及spool差异 | 4–7.5 | 传输余2.5–4＋D6 1–2.5＋D8 0.5–1 | L02/L03；P2f接口核查 |
| L05 | C1终端/View与输入安全接线 | 7.5–13 | D3余6–10＋注入仲裁1.5–3 | L03/L04 |
| L06 | Claude resources＋View提及接线 | 1.5–3 | D9全行；View浮层组件已计D3 | L04/L05 |
| L07 | 签名公共升级、健康回退、原生安装收尾 | 4–7.5 | D5余3–6＋打包余1–1.5 | L01/L02；发布根/平台资源 |
| L08 | 组合门、预发验收材料与独立复核收口 | 4–6 | 测试与门全行 | L01–L07 |
| **合计** | | **31.5–53.5** | 与设计§11.3逐行核算一致 | |

11个原费用行核算：传输3–5、OAuth2–3、profile2–3、仲裁1.5–3、D3 9–15、D9 1.5–3、D6 1–2.5、D5 5–9、D8 0.5–1、打包2–3、组合门4–6。P2a合并/呈现及P2f承载不计入lite新增量，二者设计总量不可直接相加。下列文件名标“新增”为实施拟名；每片开写时在context落最终路径，改名须同步验收入口。

## 4. 每片文件、门与撤修刀

路径约定：以下`sessionhelper/`和`tests/`前缀均相对`tools/sessionhelper/`；同段只写文件名的条目沿前述同级目录，`internal/`、`view-service/`、`docs/`均相对仓根。拟新增路径在本次均未创建，详细实现分片SOURCE再钉最终路径。

### L01 安装、TOFU、固定根（3–4.5）

**文件**：新增 `tools/sessionhelper/install-lite.sh`、`tools/sessionhelper/sessionhelper/lite_install.py`、`tools/sessionhelper/tests/test_lite_install.py`、`docs/lite/INSTALL.md`、`docs/lite/RELEASE-TRUST.md`；复用/按profile扩展 `bootstrap.py`、`package_release.py`，拟加 `tests/test_lite_package.py`。写对应OpenSpec小变更，不把后续所有增量塞入一个大变更。

**门**：本片仅在私有临时HOME模拟安装；bundle必须来自干净SOURCE、允许清单与私有状态排除均机器检查；令牌、key、env、状态库、用户CLI凭据不入包。默认TOFU及独立公告加固入口在安装命令、发布页同时可见。安装后根目录0700、公钥0444，后续验证只读固定根；不随下载源替换。验签/摘要失败则执行或激活次数0；缺前置工具诚实退出，不安装系统包。独立公告内容若来自同一被攻陷源，不能冒称带外验证。

**撤修刀**：删包SHA检查→`L01_BAD_PACKAGE_MUST_NOT_EXECUTE`红；升级器改读随下载根→`L01_PINNED_ROOT_MUST_NOT_CHANGE`红；删TOFU边界文案→`L01_BOTH_ENTRIES_MUST_DISCLOSE_TOFU`红；可选加固摘要不匹配仍执行→`L01_HARDENED_BAD_DIGEST_EXECUTIONS_ZERO`红。TOFU首次源失陷的自洽替换是默认A声明的边界，不报成已防护。

**双profile/浏览器**：canonical两profile均过，既有内部bootstrap/打包行为保持；当前无新增浏览器脚本。若增加浏览器发布页，须Chrome/WebKit实测两入口与篡改拒绝并登记runner，文档链接不冒充浏览器E2E。

### L02 唯一持令牌、OAuth及本地shim（4.5–7）

**文件**：新增 `sessionhelper/lite_config.py`、`lite_identity.py`、`lite_oauth.py`、`lite_transport.py`（传输接口基座）、`tools/sessionhelper/run-lite.sh`及各`tests/test_lite_*.py`；有界修改 `__main__.py`、`config.py`、`app.py`、`mcp_shim.py`，明确external profile分流先于内部SH_SECRET必填解析。既有运行配置默认internal。

**门**：lite唯一对外令牌持有进程，单实例锁及0600令牌文件；CLI只连stdio→本地UDS shim，CLI env/配置/transcript/日志里不得有席位bearer；本地shim仅四通讯工具＋安全本地状态查询，内部执行/文件/宿主/规格/管理工具硬拒。OAuth走既有公共客户端DCR/PKCE S256、一次性state和code、数字回环随机端口、绑定回调scheme/host/path；验证器只在内存。浏览器只得外部Console cookie，席位bearer不进浏览器。测试用本地假身份提供者，真实飞书/新凭据按资源门停报。

**撤修刀**：去profile工具白名单→`L02_EXTERNAL_INTERNAL_TOOL_DENIED`红；将bearer传给shim/CLI→`L02_BEARER_NOT_IN_CHILD_OR_CONFIG`红；去state/PKCE校验→`L02_BAD_CALLBACK_NO_TOKEN`红；去单实例锁→`L02_ONE_TOKEN_OWNER_PROCESS`红；令牌文件权限放宽→`L02_TOKEN_FILE_MODE_0600`红。

**双profile/浏览器**：claude/codex各跑本地shim收发/禁止工具/无bearer子进程；两profile canonical整门。Chrome/WebKit各跑假OAuth回环成功、重复code、错state、取消/超时；真实飞书未获测试授权记NOT_RUN。v1不新增loopback画面或降级页路由。

### L03 Hub辅助能力、外部Console授权（3–5）

**文件**：`docs/design/R53-MVP-CONTRACT.md`、`internal/extseat/INTERFACE.md`、`internal/mcpgw/INTERFACE.md`及OpenSpec对应增量；新增 `internal/extconsole/{service.go,sessions_pg.go,*_test.go}`、`internal/m8/external_console_auth.go`、`external_console_login.go`与测试；修改 `cmd/workpulse/console_routes.go`及外部装配文件。有且仅有经报号的加性会话迁移及其migrate清单/计数/兼容测试，不先创建0126文件。

**门**：固定四通讯scope保持，terminal_view独立本人能力、rules只读辅助资源按设计增补；旧内部升级面继续拒外部，匿名只读公共目录另记。新`np_extconsole_session`仅存会话hash/seat/principal/双世代/期限，独立`dw_extconsole` cookie（Secure/HttpOnly/SameSite=Lax），TTL≤12h。旧与N3登录分支均覆盖；不自动创建np_user/np_agent、不借newPlatformPrincipal投影。每请求现核tenant/seat/auth_generation/ag_generation/撤销/到期，外部cookie打内部路由与反向均拒；OAuth席位bearer不当Console cookie。全部读/写在授权后才触及业务内容。

**撤修刀**：去本人seat核验→`L03_CROSS_SEAT_NO_BODY_OR_WRITE`红；省一项世代/撤销→对应`L03_STALE_SESSION_DENIED`红；外部走内部投影→`L03_NO_INTERNAL_PRINCIPAL_CREATED`红；去租户门→`L03_CROSS_TENANT_LOGIN_DENIED`红。每个刀让其它授权前置有效，避免被冗余门先挡住充数。

**双profile/浏览器**：helper双profile canonical保持；PG strict `internal/extconsole/extseat/identity/store`相关完整包及m8/store整包，迁移组合/旧二进制可读兼容；Chrome/WebKit在旧/N3两部署模式做登录、cookie/身份隔离、本人/他席/内部直链、撤销后读写拒绝。新增浏览器套件须登记SUITES/SUITE_ARGS。

### L04 持久收发、规则与spool（4–7.5）

**文件**：补全 `sessionhelper/lite_transport.py`，新增 `lite_rules.py`、外部profile接线和`tests/test_lite_transport.py`、`test_lite_spool.py`、`test_lite_rules.py`；有界适配 `app.py`、`inbox.py`／`inbox_ack.py`／`inbox_lifecycle.py`、`send_dingwei.py`；Hub规则REST适配 `internal/mcpgw/lite_rules.go`与测试，复用`default_rules.go`、Resolver及既有错误分类。extseat改动只为已明定加性接线，不顺手引入行代次bump或received→queued。

**门**：Wait≤25s，断流按既有退避；先持久落spool再ACK received，磁盘满/事务失败不ACK、Hub消息留可重领状态，D8不丢旧条。入站按D去重；S未出现在既有Delivery wire，不假定已暴露，不为复合术语临时加S字段；出站同client_message_id不换ID/通道重试。ACK仅received，processed/failed属本地状态，received不回退。自然租约到期重领同D/g1；人工SQL g+1为单独防御夹具，不冒充自然重连。

规则按seat.agent_id映射访问主体，复用RulesCache与现有offer/来源/overlay/boot_id＋双钟校验。冷启动失败只在unavailable且缓存≤24h有效时降级；401/403/坏摘要/撤销不降级，429退避且不伪装unavailable；阻止CLI启动，运行期失败只stale、不杀进程或热换pin，暂存版本下次启动生效。积压最终字段严格用receiver_busy/receiver_long_turn等正式名，快照输入仍local_pending/busy/long_turn/oldest_age/as_of；未知保持未知。

**撤修刀**：持久化前ACK→`L04_DISK_FAIL_ACKS_ZERO`红；spool键改(D,g)→`L04_SAME_D_INJECTIONS_ONE`红；R-B SQL层构造异D绕开主键后撤源消息UNIQUE→重复入库计数红，API层独立测同body幂等/异body冲突；单删冗余约束不能命中时写合并刀范围。R-C固化原route/AG，分别覆盖Hub未领取和本地已持久pending；换用新AG授权→`L04_OLD_ROUTE_PENDING_NO_FIRST_INJECTION`红。规则错403降cache、错主体、过期cache、运行中热换pin各有具名业务红。

**依赖门**：P2f拥有外部快照承载、状态/撤回透传。先核其实际接口/回执，lite只计spool差异。尤其本地pending在原scope失效后首次注入必须有原scope门；若现有P2f/Hub接口无法提供所需授权判据，停报接口缺口，维持不注入，不以D去重或新AG权限替代；不自行新增未冻结授权接口。实现与P2f复审分开记账。

**双profile/浏览器**：claude/codex各跑crash前后持久重领、注入计数、busy/长回合、盘满、撤销/旧AG和规则启动屏障；真临时PG覆盖R-A1/A2/R-B/R-C及两条ACK分支。按R53本路包＋m8/store整包及race三遍；Chrome/WebKit复跑已有收件积压/发送回执相关套件，新增浏览器断言不以mock数据替代Hub授权测试。

### L05 C1终端/View及注入安全（7.5–13）

本片按可审提交拆L05a帧/输入C1（3–5）、L05b外部View与帧源（3–5）、L05c仲裁接线（1.5–3）；三段未合齐前外部View验收不闭合。

**文件**：新增 `internal/mcpgw/lite_terminal.go`、`internal/m8/external_terminal.go`、`external_console_page.go`及测试；复用/小范围抽公共函数 `internal/m8/injection_safety.go`与`terminal.go`；新增 `sessionhelper/lite_terminal.py`、相关`tests/test_lite_terminal.py`；新增 `view-service/lite-console-regression.js`、`lite-input-safety-regression.js`并登记runner；外部View页面拟独立 `internal/m8/console_external.html/.js`，复用xterm与renderer受控composer组件，不复制内部鉴权逻辑。

**门**：按C1上行frames POST/反向input轮询和Console cookie SSE，不新开外部WS；32KB/0.12s批、1MB缓冲/1000事件环、history_gap、单写者和pageID五分钟回收覆盖。默认DOM composer与原生raw-key明确分路；DOM保存/恢复复用，raw-key显式开启且由同一write_lock/claim线性化，事务期间≤4KB/≤2s持有，超限拒新键并显提示。CLI模态/直接tmux草稿即延后，不以防抖充屏障；epoch在断流/重连/CLI重启轮换，control_seq乱序/重放丢弃。未知输入POST按原input_seq重试，未知物理写不自动重放Enter，applied_seq确认前后均有重启夹具。

**撤修刀**：撤共享write_lock或claim→`L05_HUMAN_AND_DELIVERY_BYTES_NOT_INTERLEAVED`红；去epoch/seq门→旧帧/重复Enter断言红；去迟到active撤销→`L05_LATE_ACTIVITY_REVOKES_GRANT`红；移除模态/草稿门→注入计数必须0的业务红；放宽raw-key缓存或吞溢出→具名显错/拒绝计数红；取消本人SSE授权/单写者门→他席内容0或写者数1断言红。每刀绑定正常绿和恢复绿。

**双profile/浏览器**：claude/codex各在隔离tmux/假CLI跑直接键入＋View输入＋投递并发、CLI重启/断流、长回合；Chrome/WebKit覆盖DOM草稿、IME/多行、raw-key开关、手机/桌面、未知POST重试/刷新、单写者重连和history_gap。注入协调器已有内部WS用例及Console核心套件也跑，不能只测新REST。WAN时延/带宽与真实CLI保真在批准环境实测，没条件写NOT_RUN并挡本片验收，不拿localhost mock顶替。

### L06 两路提及（1.5–3）

**文件**：`sessionhelper/mcp_shim.py`、新增`tests/test_lite_resources.py`；外部View页/提及组件接线与`view-service/lite-mention-regression.js`，登记runner。浮层组件自身归L05/D3，本片只资源暴露和可发送目标授权接线。

**门/撤修刀**：Claude resources list/read只提供本人当前可发送对象，读取时再核授权与撤销，不暴露bearer；Codex用View选择器＋list_online。过期/换组/撤销后两路立即移除旧目标。撤list/read作用域→`L06_FORBIDDEN_RESOURCE_TARGETS_ZERO`红；View只过滤不服务端现核→`L06_STALE_MENTION_SEND_DENIED`红；任一路漏做→双入口可达断言红。

**双profile/浏览器**：Claude资源路径与Codex View路径分别实测；不宣称Codex支持Claude资源自动补全。Chrome/WebKit用相同目标授权夹具复跑旧内部mention桥与外部选择器，旧iframe/跨origin消息不改目标或草稿。两profile canonical＋受影响Go包门保持。

### L07 公共升级、健康回退、原生收尾（4–7.5）

**文件**：新增 `sessionhelper/lite_catalog.py`、`lite_update.py`、`tests/test_lite_catalog.py`、`test_lite_update.py`、`tools/sessionhelper/publish-lite-catalog.py`、`docs/lite/UPDATE-ROLLBACK.md`与运维密钥交接规程；适配 `self_update.py`、`update_launcher/{launcher_main,guard}.py`、`package_release.py`、macOS `deploy/macos/install-launchd.sh`，按profile隔离内部offer。公共目录处理拟 `internal/m8/lite_public_catalog.go`与路由测试，仅匿名只读、不授权外部席位访问内部升级面。

**门**：canonical JSON排序/UTF-8/无重复键，Ed25519 detached签名；包SHA、无代理/重定向、32MB/60s限制复用。只接受sequence高于highest-accepted、期限≤14天且未过期，min_version只兼容；固定根不自动换。高sequence低version自动更新仍拒；健康nonce失败只回本地previous，highest-accepted不回滚。显式人工降级须签名rollback offer及原因，自动不走此路。切换崩溃点、current/previous保留、launcher/worker版本跨界和root轮换旧根签过渡/带外确认均测。

**撤修刀**：验签/重复JSON键/固定根/sequence/有效期/自动降级逐项撤保护→下载或激活次数0断言红；去health nonce→`L07_BAD_HEALTH_MUST_RETAIN_PREVIOUS`红；回退时降highest sequence→重放旧catalog断言红；放松允许清单→私有文件进入包计数必须0的业务红。冗余门测试均隔离前置，使指定刀命中业务oracle。

**双profile/浏览器/平台**：两profile各跑升级前后重启、收发账本连续与失败回退，完整canonical。Linux用户态隔离安装和Mac原生launchd各有批准测试机实测；Linux mock launchd不算Mac PASS。公共发布页与安装入口有页面时Chrome/WebKit验TOFU文案/下载失败；不对生产公网目录上传包或调用真实发布密钥。缺测试机/签名材料/目录服务先停报，不触发自动部署。

### L08 组合门与交付收口（4–6）

**文件**：新增组合测试入口与证据在`docs/reviews/lite-helper-impl-<片号>-<日期>/`；小范围维护 `scripts/run-build-tests.sh`／`scripts/run-helper-build-tests.py`的真实清单（新增用例须登记，不能下调已有数量）、`tools/run-browser-regressions.py`的SUITES/SUITE_ARGS；更新各OpenSpec tasks/context及安装/故障文档。不用改测试退出码或删断言消红。

**门**：固定新SOURCE，run-build-tests双profile；受影响Go包及m8/store整包、R53要求的race -count=3（分片日志）；PG strict迁移组合、身份/撤销/路由/重取/规则；Chrome/WebKit新增和旧受影响套件后跑无筛选全runner，逐项原rc/套件数/环境NOT_RUN保存。Linux/Mac真实安装/升级/回退和批准预发Hub/飞书E2E分别记录，无批准时NOT_RUN且不报v1通过。释放构建只走干净SOURCE的build.sh，制品打包私有排除检查，上传/上线另走组长授权。

**撤修刀及故障**：逐片正常→撤保护→恢复同环境闭环，所有有效刀红在具名业务断言；编译/启动缺依赖/超时本身不算有效业务红。离线、Hub重启、盘满、断电点、CLI重启、AG过期/撤销、内部cookie隔离、最高序列重放矩阵做最终交叉；将断言、前置门、期望side-effect次数、实际rc和原文索引成机读清单。已有观察按名称和双源对照保留，不能只凭suite rc0抹掉已知缺陷。

## 5. 迁移、跨片资源与中断规则

- **迁移号**：组长提示下一可用0126，qwen图片0125。L03开始SQL开写前再次fetch迁移清单、向组长报号并等确认占用；号冲突则协调，不自行抢号或改别人迁移。本次不创建SQL、不改清单计数。会话表加性迁移、前版Hub可读/不使用新表的回退验证列L03/L08；不以删除新表作为运行回退。
- **前置资源**：生产签名私钥/发布根custody、真实OAuth测试身份/租户、Mac原生机、公共只读目录资源和预发部署均由组长安排。先用公开测试向量、假身份和隔离本地Hub写代码；需求触及新凭据、外部服务、任何系统包安装时停报具体项，获明确授权前不生成真实凭据、不装包、不访问真实外部身份或部署服务。
- **P2a/P2f接口**：输入/输出字段、快照新鲜度、状态/撤回及本地pending原scope授权门要逐一对齐；保持总量去重。收到P2f交件后先核精确源码与wire字段，接口未实现时只记mock验证和依赖，不报真实闭环。
- **启动屏障**：身份就绪而规则未获可用pin时不启动CLI；mock控制面证明的P0不会被写成真实外部View验收，View闭环要等L03–L05。
- **R8插队**：冻结本片SOURCE/工作树状态和运行门日志；不把未结束的本地变更悄悄带入复审目标。结束插队后按保存的输入和未完成门恢复。
- **盘位与凭据**：每次大门前`df -B1 /tmp /data /data/ai-dev-data`原文；可用均≥100GB。使用本席独立/data scratch/cache，短UDS测试按既有脚本使用其私有短/tmp目录并由trap清理；门后推送核远端再删自建临时件。源码交换只经Git；不搬在办/冻结/证据/共享cache，私钥/env/令牌不出本机。

## 6. 交片与验收记录格式

每片附：设计/父SOURCE/本片SOURCE/精确tree、与上轮只改文件清单、单测/完整build双profile/Go与PG/race/浏览器双引擎及全runner实际rc和数量、每刀名/前置/业务断言/恢复绿、所有失败与NOT_RUN原文、主分支/设计派单后重核结果、df和自建临时占用前后、Git push与ls-remote相等证明。构建/门日志与公开测试输入放独立review目录，敏感环境文件仅本地留路径，source/patch不经消息正文或文件服务传递。

本计划本身的已运行门见[VALIDATION.md](VALIDATION.md)。计划总量不代表v1交付承诺日期；实际实现、独立复核与GO各有状态，组长安排复核方后按片交审。
