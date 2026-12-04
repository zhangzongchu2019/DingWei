# lite L03 检查点

实现检查点与本地门原文提交独立复核；race仍红，逐项归属及未复现限制见下文，**不报PASS**，不作上线许可。仓库 `wego-ai/dingwei`，分支 `coder56solzzc/lite-helper-impl-20261204`。SOURCE `6a28dbda97cf34c3a2333f0e03be37775c4452d9`，tree `166759344b64f0f3afae6fde9d5f723d0984f51f`，L02父 `4f836b667bb65dc1780a551565ea811c10b4d79c`。按授权追加merge r71结项main `c3423c47eb96ea5a8cce83d4105c3cddf7793b6c`（相对29657998只有文档/OpenSpec）；已推提交不改写。冻结设计33775b52未变。后续提交仅文档与证据。

## 实现与0126

独立 `internal/extconsole` 服务复用服务端飞书身份证明，旧页与N3页均有独立外部入口；不投影内部用户、Agent或内部会话。外部cookie只走外部本人路由，内部cookie反向也拒绝，写操作核精确Origin。每次请求在PG事务内复核tenant/issuer、seat、token当前状态与scope/audience、双世代、属主/Agent状态、可选AG及目标/成员有效性；锁后重采时钟，恰到期拒绝。外部页面当前只显示本人状态和退出，终端帧/输入为L05。

浏览器只得 `dw_extconsole`（Secure/HttpOnly/SameSite=Lax，path=/），新随机值只存SHA256。OAuth一次性state绑定同浏览器，固定回调与授权origin；多席选择为服务端闭集、固定无code的选择页，再发独立单seat会话。旧命令后备仅在内部身份未命中且飞书可信同app/双tenant证明满足时走外部，原内部分支保持；旧命令多席拒绝，引导OAuth选择，不猜测tenant。未知外部身份不建号、不签席位bearer、不续token/AG/Console期限。

迁移号由组长明确确认：0126为本件，组长确认时下一号0127（本席未占用其他号）。DDL原文见 [0126_extconsole_session.sql](0126_extconsole_session.sql)，与SOURCE逐字节相同，SHA256 `0471befc3149f3be7742fbcd3c2333e9e1ce8b7445d2a68c111ff0ad465b41a0`。只CREATE `np_extconsole_session` 与其两个索引，无ALTER/DROP/既有表数据更新，不提供down migration。`session_hash`为64位小写hex；principal/seat外键，auth_generation正数，ag_generation非负且无AG明确0；created/expires绝对TTL为(0,12h]，`revoked_at`可空且不得早于created，非空即拒绝。过期/撤销记录保留，不依赖后台删除器；退出只写该会话撤销列。旧表shape、旧SQL与旧账本digest/applied_at均保持。固定账本断言更新为全部27、Hub26（原25），包含m8跨运行时客户端和cmd空库Hub入口精确清单，expected未改为从待测代码动态推导。

实际编译父提交4f836b66的迁移/仓储组件二进制，在新迁移后的隔离PG上实跑：applied0、skipped25、读users1/agents2/ledger26；全26条账本digest/applied_at与新会话1行不变，rc0。原始输出和可复现探针随证据；这是旧组件二进制兼容，另从同父提交完整编译Hub二进制，生产bootstrap-admin入口在新DDL隔离PG上到达既有管理员拒建门，用户仍1条、旧账本及新会话行不变、rc0（探针预期旧CLI拒建退出非0，探针本身0）。完整HTTP服务启动NOT_RUN。

## 完整门

| 门 | 原文结果 |
| --- | --- |
| `bash scripts/run-build-tests.sh` | rc0，2026-12-04T15:18:34.867040+00:00至2026-12-04T15:29:04.338170+00:00，claude/codex各1540项、114文件；后续全部Python/shell门见canonical原文 |
| PG strict完整8包 | 原组合rc1：七包PASS，m8仅diagnostics/revoked的1s日志等待红；m8随后完整无筛选复跑rc0。原组合顶层2025、含子项3505通过，skip 37；不把原rc1改成0 |
| m8整包对照 | candidate复跑rc0，顶层1128、含子项1957通过，skip24；main完整复跑rc0，原始结果见RUN/log与下面观察项 |
| 同8包 `-race -count=3`（合同允许分片） | 逐包/穷尽分片聚合rc1，原未完成组合native143保留；5包原count3完整PASS，余3包每片count3/timeout90m、由完整顶层清单互斥划分并验每测试恰3次；不是把原组合143改为0。顶层事件6044、含子项事件10481通过，skip事件111；重复事件按三轮记；race-three.log为明确标记的派生事件流，各原始完整组合/分片log及RUN都保留 |
| OpenSpec1.16.0 `--all --strict` | rc0，93 passed/0 failed；合并main归档后项数由95变93，无本件删规格 |
| Chromium / WebKit26.6 | 各rc0，均真实导航旧页/N3两模式及同principal多席选择；本人cookie、跨席/内部直链、撤销读写拒绝、错tenant零写入、跨源授权跳转通过；真实身份服务请求0 |
| 撤修与恢复 | 10刀全部rc1、具名业务断言红；恢复SOURCE三包TestL03，61项rc0 |
| runner注册自检 | env coverage与engine routing各rc0，已登记2槽及PGTEST_BIN；全量runner留L08 NOT_RUN |

L03具名TestL03用例三轮逐项校验：含子项61个具名用例，每项恰三次，PASS事件183、skip事件0，无fail；见l03-specific-race-results.json。这不替代完整race门的原红。

PG完整8包为 `internal/extconsole`、`internal/extseat`、`internal/identity`、`internal/store`、`internal/m8`、`internal/store/migrate`、`internal/extwire`、`cmd/workpulse`，具体命令以RUN.json数组为准（store/migrate是单独包）。

| 包 | strict 顶层/含子项PASS/skip | race三轮 顶层/含子项PASS/skip |
| --- | --- | --- |
| `extconsole` | 17 / 46 / 0 | 51 / 138 / 0 |
| `store` | 465 / 743 / 5 | 1395 / 2229 / 15 |
| `extseat` | 79 / 118 / 0 | 237 / 354 / 0 |
| `identity` | 93 / 249 / 0 | 279 / 747 / 0 |
| `m8` | 1128 / 1957 / 24 | 3350 / 5831 / 72 |
| `migrate` | 34 / 52 / 0 | 102 / 156 / 0 |
| `extwire` | 11 / 16 / 0 | 33 / 48 / 0 |
| `workpulse` | 199 / 326 / 8 | 597 / 978 / 24 |

表内PG逐包最终读数采用七包原次PASS与m8完整复跑PASS，全部同SOURCE；原组合的rc1和失败项仍保留。跳过项逐名、条件与原文见 [SKIPS.md](SKIPS.md) 和pg-and-race-summary.json；不把跳过算通过。Chromium结束时canonical仓储闸曾有本席临时未跟踪 `.esc.err`（RUN原文保留）；该闸随后自行清除，跟踪源码不变，最终git clean。每个大门前df原文在证据，Go完整门TMPDIR为真实本件/tmp短目录，GOCACHE/HOME在/data本件scratch；canonical自行使用/tmp/rbt短目录并在退出时清除。

## 撤修刀

从同SOURCE Git导出私有副本，依赖亦由Git冻结树导出，原工作树不改。刀的逐字替换、命令、UTC、失败测试名见mutation-results与各RUN；不以编译或环境红充数。

| 刀 | 具名断言 | 结果 |
| --- | --- | --- |
| cross-seat | `L03_CROSS_SEAT_NO_BODY_OR_WRITE` | rc1，业务断言红 |
| auth-generation | `L03_STALE_SESSION_DENIED` | rc1，业务断言红 |
| ag-generation | `L03_STALE_SESSION_DENIED` | rc1，业务断言红 |
| session-revocation | `L03_STALE_SESSION_DENIED` | rc1，业务断言红 |
| seat-revocation | `L03_STALE_SESSION_DENIED` | rc1，业务断言红 |
| lock-deadline | `L03_LOCK_WAIT_EXACT_EXPIRY_DENIED` | rc1，业务断言红 |
| cross-tenant | `L03_CROSS_TENANT_LOGIN_DENIED` | rc1，业务断言红 |
| internal-principal-context | `L03_NO_INTERNAL_PRINCIPAL_CREATED` | rc1，业务断言红 |
| cookie-secure | `L03_EXTERNAL_COOKIE_FLAGS_AND_TTL` | rc1，业务断言红 |
| browser-binding | `L03_CALLBACK_BINDING_BEFORE_EXCHANGE` | rc1，业务断言红 |

跨tenant刀同时撤服务层与PG层，保证别的授权条件有效；内部context刀直接向内部principal context投影外部主体，原守卫测试在业务处理器内确认隔离，确实转红。锁等待刀在实际PG锁阻塞被观测后推进固定时钟到期，撤末次期限门转红。

## 原始红项与中止记录

最终race逐名归属见 [OBSERVATIONS.md](OBSERVATIONS.md)；该清单覆盖原分片全部具名失败，包含基线具体复现、同旧夹具机制与未复现限制，不能合并为PASS。

开发期PG首红为夹具缺created_by_display，后续为账本清单/形状精确断言；浏览器首红为no-referrer导致原生POST的Origin空。全部原文保留。首SOURCE97e59b4f的完整门审计发现CSP form-action self会阻飞书跨源跳转，本席仅改夹具跨源后，C/W均红在L03_CROSS_ORIGIN_AUTHORIZATION_REDIRECT_ALLOWED；追加6cc26708仅放行配置授权origin，默认加载仍none，跨源两模式恢复绿。第二轮SOURCE6cc26708完整PG中m8认领5子场景因旧固定清单漏0126红，cmd同类清单补齐；分别中止本席三门进程rc143、不完整，不报完整绿。追加4d13d28与main merge后新SOURCE全门重跑。原始前两轮log、中止元数据均未改写。

临时路径限制的归属对照如下，全部原文/UTC/命令与非0结果保留：

- SOURCEbaa4ec3f完整PG整包rc1：长/data TMP使helper IPC路径108字节超过107字节上限，current先红、随后resolve四场景收件计数串红；cmd三个notify Unix socket也因长路径bind invalid argument；崩溃边界测试子进程固定TMPDIR=/tmp，会拒绝父进程/data路径夹具。另有extwire静态映射旧13表清单漏0126，追加6a28dbda仅补测试清单/数量14，产品源码不变。原完整rc1不是环境豁免，也未改写为绿。
- 最终SOURCE6a的短/data symlink路径消除长度问题，但Stop hook原安全门拒绝link父目录，测试未取得decision后报KeyError；cmd崩溃夹具仍要求真实/tmp。该轮部分PG/race主动中止rc143、不完整，原文另存source4-data-alias前缀。安全门未放宽。
- **同环境反向证据**：candidate6a与main c3423c47在/data/c56l03-t symlink下，仅enrolled_stop_hook原场景各-count=3均三次KeyError；/tmp/c56l03真实0700目录下，两边桌面桥接和旧helper回环套件各-count=3均rc0。_private_path直接探针接受真实短目录、拒绝symlink为unsafe parent；Stop hook代码blob在两边相同（946cd06aa5f2ccf38deb7f114adac65f9a733b9df75ca04a9832debf0ad3d3c0）。属于临时目录触发现有边界，未作产品修复。bridge-comparison/bridge-alias-cause及stop-hook-path-proof保留原文。
- 最终PG8包及m8完整复跑与race3均使用本件真实/tmp/c56l03；GOCACHE/HOME仍在/data本件scratch。两端盘位均高于100GB，不安装依赖、不改变系统配置。最终门结果以表格和独立RUN为准，不以定向对照代替整包。
- PG原组合的m8原有TestSessionDiagnosticsRevokeAndShutdownReasons/revoked等待session_end日志1s超时（顶层及子项红）；同环境candidate/main该原用例各-count=3均0，随后两边m8整包复跑，所有原文分列。仅作为未复现时限观察，不声称已修复，也不据单跑推断原组合通过；本片未改session diagnostics及其用例。
- 最终SOURCE首次完整canonical中，claude1540项有1项test_codex_unsupported_does_not_send_turn取到None后TypeError，codex1540全0，原rc1保留source4-control-result-wait前缀。测试submit在FIFO空闲后next_control_result(.2)返回None；candidate/main在claude profile各单跑3次均0，未复现，保留为未复现异步取值观察，不声称修复或把原红改绿。本片没有改helper控制命令/driver adapter或该用例。随后同SOURCE完整双profile与后续27Python/2shell门重新跑到rc0；最终RUN有独立UTC，原失败不覆盖。

race新增观察：TestExternalCapabilitySurvivesDirectoryOutageWithoutLegacyFallback旧夹具external_send_test.go:210退出时写回Identity.Store，与WS退出goroutine的Hub.ownerKeyForKey读发生DATA RACE。candidate6a与main c342同环境-race-count3单跑均rc1，均实际运行3次、其中1次race失败和2次PASS；测试/安全控制相关文件的逐字SHA相等证据随件。L03未修改该旧夹具或该读取函数。此红归基线旧夹具，原分片rc1保留，不以重跑凑绿；最小方向是夹具停止并join WS后再恢复Store，或在起WS前装故障代理，后续另行复核，不混称本件已修复。

race另两项时限观察也做相同环境-race-count3对照：TestBlockerAcrossRealHTTPHelperIPCMCP/missing_identity_ack_returns_to_hub等待Hub消费legacy receipt ACK 1s，TestReceiverBacklogReadyCacheRechecksConnectionAndDeadline等待backlog aggregate ready 3s；candidate6a与main c342均三次同红，相关测试和生产模块逐字SHA相同。原native红保留，归基线时限限制，未改产品等待预算、未改测试阈值或加跳过。见race-timeouts-comparison及两边原文；全量穷尽分片是否另有失败仍由最终失败清单逐名列出，不因测试旧就豁免。

race两项R14假时钟观察分别为TestR14PendingMaintenanceJoinsLifetime（feishu_sticky_test.go:571写）与TestR14S008ActualAgentLateReplyDoesNotRenew（同文件:694写），都与WebSocket退出诊断读取同夹具r.now（:106）并发。第一项candidate/main各-race-count3均rc1；第二项candidate定向3轮rc0，main定向3轮rc1（分片中candidate已有原始race红）。两边夹具、session_diag.go、console_auth.go逐字SHA相等，归既有夹具竞态，原红保留；不声称定向每轮必现，不修入L03。见race-r14与race-r14-late-reply两组原文。

backlog完整同组12项在candidate/main各-race-count3均rc1：FreshnessReplayAndReplacement在DBL_MERGE取到stale/HubQueued空，其余SenderOwnDeliveryImmutableIdentityAndCurrentACL、AuthenticatedWireReceiptAndQuery、HostedScalarQueryDoesNotEnableOSMetrics、ReadyCacheRechecksConnectionAndDeadline为ready视图2s/3s未就绪；两边具名红点相同。原查询有50ms存储预算，本片未修改这一控制，也不据超时解释作豁免。完整前缀对照没有筛掉组内其他7项，三轮原文和精确次数随race-backlog-all；早先两项定向对照也保留。

ACK投影旧夹具在AnotherMessagesTurnEndConvergesUnknownDelivery、AdmissionUnknownStaysPendingUntilAnySameSessionTurnEnds、LateAdmissionAndProcessedConfirmationsSupersedeUnknownProjection/processed等待queued receipt时收到hub_received更新而红（view_retry_v2_test.go:178/:203/:223）。candidate/main定向LateAdmission各三轮均rc1，命中的子项均为injected；main再跑该文件5项整组三轮，AnotherMessages与LateAdmission/injected各出现同类顺序红。因此两个父项有基线具体复现，原AdmissionUnknown用例与processed子项在这些main对照中未复现，单独保留这一限制，不能把父项红当作该子项复现。HIO4096EventsBusinessAndACKStayConnected在4096突发发送遇broken pipe，candidate/main各-race-count3均三次同红；原断言HIO-S001及完整原文保留。

R14另跑main同文件夹具整组三轮，exact_three核验通过，仅PendingMaintenanceJoinsLifetime与S008ActualAgentLateReplyDoesNotRenew具体复现；其他已见R14假时钟变体在该次main未复现。它们的原分片DATA RACE共同指向test:106假时钟读与对应测试直接写r.now，相关夹具/诊断/clock模块逐字相同，因此矩阵单列“同旧夹具机制、具体用例基线三轮未复现”，不声称每个变体都在main红。

O-LITE-L03-SELFUPDATE-HEALTH-10S：TestHelperSelfUpdateEndToEnd/install_restart_confirm原分片一次等待10s Hub健康确认失败（helper_update_e2e_test.go:351）；candidate/main同环境原用例各-race-count3均rc0。main再用同一分片匹配的141个既有顶层用例、相同原序与相同90m预算各三轮，2026-12-04T16:25:51Z至17:12:03Z完整rc0/无失败，逐项exact_three。唯一候选独有TestL03ExternalGuardOldAndN3PG在main不存在，明列为absent，不声称两者全部用例字面相同。该原超时未复现，**归属未定，不判基线既有，不判修复或豁免**。相关helper_update测试/生产文件逐字SHA相等仅作辅助；不能代替复现证据。若再次出现，需在失败时记录job.Stage、ActivationConnSeq、升级后实际版本/health到达时间与对应Hub处理阶段（仅非敏感字段）；原次未采到这些读数，不能追写补造。该端到端用例只操作本件合成HOME中的真实factory测试进程/外部测试supervisor，不是生产helper升级或部署。全部原红与两边定向/基线前序组原文保留。

早期刀副本漏本地third_party或Go embed、浏览器绑定刀未使用变量导致编译失败，均明确为harness失败，原文带harness/source1前缀；不计入业务红。最终10刀均在具名Test失败且无build failed。兼容探针仅用合成隔离PG，DSN从stdin传递，不记值；env.json不入证据。

## NOT_RUN与边界

真实飞书/生产回调注册、新凭据、外部服务、真实Mac均NOT_RUN；不安装任何包。L04持久收发/规则REST、L05终端帧与输入、L06资源、L07真实签名分发/激活回退、L08全量浏览器与组合验收均未在本片完成。固定四通讯scope不变；terminal_view/只读rules/匿名公共目录只增合同，无新增未冻结授权接口。未部署、未并main。后续由组长另派独立复核；反馈只追加修复。

## 复核与清理

`python3 docs/reviews/lite-helper-l03-20261204/VERIFY.py`；该程序验证gzip解压原文与存储双SHA/字节数并核SHA256SUMS。完整原文在Git evidence，报告不代替原文。结论证据push并核ls-remote一致后，仅删除本件S `/data/ai-dev-data/c56-lite-l03-scratch`、真实短目录T `/tmp/c56l03`、本件symlink和临时baseline工作树，在办工作树、证据、共享Go缓存、工具链和他席件保留；清理结果随后追加本报告。

证据文档整理后另跑OpenSpec all/strict/no-interactive，rc0；原文final-docs-strict与RUN保留，工作文档变更明确标记，不伪称这次运行工作树clean。

## 推送后本片盘位收口

首个证据检查点 `eee33ce23dec9ad44098401eee16333a6e09158e` 已push且ls-remote一致后，仅删除上述本件scratch、真实/tmp短目录和临时baseline工作树；删除合计8850682095字节，同时移除本件/data短路径symlink。baseline逐项status空、origin/main..HEAD空，全部待删路径进程cwd/argv占用0；普通撤修/探针副本为Git导出夹具、非Git工作树。按本片口径（W+S+T+临时baseline）占用由10043777690降至1193095595字节，证据另保留，不冒称全席历史文件总量。删除清单/大小与清前后df原文见evidence/scratch-cleanup.json。在办worktree、冻结件、证据、共享缓存、工具链和他席文件保留。

```text
Filesystem         1B-blocks          Used    Available Use% Mounted on
overlay        1373754650624 1030793482240 281076174848  79% /
overlay        1373754650624 1030793498624 281076158464  79% /
/dev/vda3       474918653952  223680229376 231816986624  50% /data/ai-dev-data
```

## Git传输原文与最终文档核验

首证据检查点 `eee33ce23dec9ad44098401eee16333a6e09158e`：前两次push等待200s/240s超时，native最终状态未知，两次ls-remote仍SOURCE6a；第三次native rc128（SSH服务器未响应）亦原文保留；第四次同提交push rc0、ls-remote精确一致，才执行本件清理。没有重建或改写提交，没有缩减原文。各次reconcile、progress日志与成功parent proof随证据；最终交件tip的自指proof保留本地并在交件消息报坐标。SOURCE-only proof也是历史固定父锚，不冒称远端现在仍指SOURCE。占用口径为本件W+S+T+B逐目录du -sb表观字节；df为各时刻原文，不把全宿主变化归因于本席。清理后在自动清除的私有临时HOME复跑文档strict rc0，未安装依赖、未写共享缓存。完整race仍rc1，所有逐项限制和NOT_RUN不变，不报PASS。

## O-EXT-CAP-OUTAGE-FIXTURE-RACE 组长裁定补记

本项已按组长定为基线夹具，L03内不修、原红保留。两边固定commit/path/blob/解压原文SHA与独立小单坐标见 [裁定与原文](OUTAGE-FIXTURE-RACE-RULING.md)。其它原失败及归属未定逐项保持，原完整race aggregate1不改写；整门余项口径已3ea0047e2eb9核对，待明确后追加。本次只文档，不改变SOURCE6a28dbda或0126。
