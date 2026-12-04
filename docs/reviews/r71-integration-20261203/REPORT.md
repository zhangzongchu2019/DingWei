# r71 集成候选（不自验收）

SOURCE `3b8bd09f33403c02d8b4ca41b31465daddf8903f`，tree `0d1a4cf5c62673ddfa6d8604ddf4344fd0a9ab53`，版本0.2.3.56。基main `1d5941bc690182d7c54250833e665229f9614cb5`，分支 coder56solzzc/r71-integration-20261203。本报告与证据尾提交只改docs/OpenSpec；未推main、未部署、未上传制品。原派单 b3abe9efc6794c92bf4898f33dfc379d；追加PWA修复授权61c65c690d3b493799b844706f97da06；压力观察冻结裁定03c917d953834dbf97fd4b1b8ed82570。

## 输入、合并与第四复核点

| 输入 | 冻结tip | no-ff合并提交 | 冲突 |
|---|---|---|---|
| contact-A | `0eaf8460fb905b3fcdebccab9d909b3aac040f08` | `fe04d26315107fa8e8fa2d5e9175946513c0d1a3` | 无冲突 |
| guide-001-002 | `dbe172e2f4377e8386554bb24d55e74229ea11ad` | `56111b86025029e15b23b303566af0a904155812` | 无冲突 |
| P2a | `70a8baf4e9fd793c72bbe81eda36065bc3668347` | `b636ff044f28588814c2f1aa93688d58d195b4a9` | 无冲突 |

三组冻结输入含四项功能：联系人A中性文案、GUIDE001/002、积压P2a。每步实际合并树与试合相同。另单独提交S-R71-PWA-ANCHOR-FIX `3b8bd09f33403c02d8b4ca41b31465daddf8903f`，按组长要求作为**第四个集成复核点**：生产改动仅console_pwa.go锚点，另有真实Console常驻测试及OpenSpec同步，见evidence/PWA-FIX-DELTA.json。P2a冻结分支没动。无联系人B、P2bc、KB、文件树；无SQL/迁移改动。

版本73cd1465独立五文件，lastReleased=.55。runner14f0b103仅登记P2A_CONSOLE_SOURCE_ROOT。首轮遗漏的三份测试五个版本常量，按6081adfd/2e16846a授权在f4d77397追加，断言不动。允许清单审计0d7efe24独立，仅加tests/test_guide_staging.py精确路径及00133d13765/002da6fc568/输入dbe172e2旁注，不改守卫断言或锁摘要，依据032c537a。旧0d相对末次输入的9文件常量/登记/审计逆转证明在evidence/SOURCE-DELTA-PROOF.json，之后新SOURCE只增加上述PWA两文件与规格同步，不含其它产品调整。最终38个非docs/OpenSpec路径见evidence/FINAL-SOURCE-SCOPE.json；旧范围快照保留旧SOURCE标签。

语义核：A实际仅四份Console/飞书文案及断言，不改helper/IPC；GUIDE只改夹具。P2a在既有delivery_status_v1、ACK/心跳上加性附挂，send.py --backlog不替代原发送/查单；受限socket守卫保留，积压查询不等待租约/原查单关键路径，读不到省略而不伪造零。完整精确helper入口清单109个测试文件，不与CTRL/STRFRAME子并集103混算。

## 新SOURCE门

所有新SOURCE门在同一干净`3b8bd09f33403c02d8b4ca41b31465daddf8903f`执行。普通UID1001、官方Go1.22.2、锁定Python3.12.3，明确HOME/WP/回环地址/短TMPDIR，allowlist剥继承SH_*、DINGWEI_*及生产凭据，只有隔离临时PG。命令、UTC、df、dirty与原始输出在evidence/gates/pwa-fixed。

- build.sh rc0，2026-12-03T16:40:45.111674+00:00～2026-12-03T16:51:38.776696+00:00；内置run-build-tests整门，两profile各1497用例（1485+12）、109测试文件、0失败/0SKIP；27个Python入口、2个shell入口。两个profile摘要另存evidence/FINAL-HELPER-PROFILE-COUNTS.json。
- PG七包整命令 **rc0**，2026-12-03T16:40:45.133703+00:00～2026-12-03T16:53:09.574091+00:00；原始结果不换算。具名SKIP共38项（含子测试），每项理由见evidence/FINAL-SKIPS.md。internal/model无测试文件，单列。
- OpenSpec all strict rc0，91 passed/0 failed。
- 全量浏览器原runner，不选格、不加速，**93/94 suite rc0，renderer_flood_stress rc1，aggregate_rc=2原样保留**（O-FLOOD-X0-RATE，组长03c917d953834dbf97fd4b1b8ed82570准予冻结，不自行放行），Chromium和WebKit真实执行。回执是文本格式evidence/browser-receipt-3b8bd09f.txt，不是JSON。WebKit使用已存在TLS wrapper，实际引擎26.6原输出/环境登记照留，未安装系统包。
- helper包同SOURCE白名单生成并校验80/80，不含key/env/私态，不上传。
- 原C2浏览器脚本另列T-166既有缺口：硬断言25通过，KNOWN-DEFECT仍在4、形态改变0（详见evidence/BROWSER-KNOWN-DEFECTS.json及原日志）。此脚本与main同字节，renderer也未改；四项不算通过断言，本件未新加豁免。套件结果不等于系统没有既有缺陷。

| PG包 | PASS含子测试 | FAIL | SKIP含子测试 | 顶层PASS |
|---|---:|---:|---:|---:|
| cmd/workpulse | 326 | 0 | 8 | 199 |
| internal/m8 | 1947 | 0 | 24 | 1126 |
| internal/store | 743 | 0 | 5 | 465 |
| internal/identity | 249 | 0 | 0 | 93 |
| internal/feishu | 33 | 0 | 1 | 25 |
| internal/version | 7 | 0 | 0 | 7 |

TestGroupReplyMCP在锁定Python下通过。**本次新SOURCE PG实际rc0，没有换算或豁免**；旧0d的rc1与具名main对照仍保留在下节，不把历史失败抹掉。

## PWA真实回归、最小修复与撤修

旧SOURCE0d的全量runner在console_pwa_layout第65行红：pwa-only1280px controls must remain in toolbar flow，fixed!==static。原runner本来会继续下一套件，巡检时已到console_task_board；当时按停报口径只对本次自有runner进程组SIGTERM，最终rc-15/INTERRUPTED，不能声称94项通过或有完整回执。STOP/START/RUN和整份raw.log保留在evidence/gates/fixed/browser-all。61c65c69后明确要求以后跑完全部再汇总，本次新SOURCE遵守，没有中途停或改源码。

定因对照：相同环境原浏览器脚本，main1d rc0，旧0d rc2；生成HTML main有pwa-toolbar-controls，旧0d没有。console_pwa.go:106旧锚绑定tabs结束与panes开始，P2a的console_auth.go插入receiverBacklogPanel后打断邻接；旧函数落入末尾追加兜底，CSS变fixed，属于新集成交互回归而非flake。三份证据（旧整门、main与旧候选定向）均入Git，生成HTML以.txt后缀保存，不产生可编译Go证据文件。

修复只锚tabs本身并紧随插入控件，CSS及通用无tabs页的历史兜底不改；真实Console新增TestConsolePWARealConsoleControlsStayInToolbar，断言class存在、控件确在工具栏内、唯一且保留积压区/panes顺序，所以真实模板不能静默走fixed。该用例在未修函数业务红，修后与旧通用页测试绿；原浏览器两renderer变体×1280/393四格全绿。独立工作树从新SOURCE仅恢复console_pwa.go为旧0d，撤修rc1红于PWA_REAL_CONSOLE_CONTROLS_IN_TOOLBAR；随后还原干净，无编译/依赖红充数。见evidence/pwa-anchor-fix与evidence/PWA-FIX-SOURCE.json。

## 旧SOURCE真实失败与既有观察

首轮SOURCE1fe55d56两profile各三格版本常量红；PG有PC_RELEASE_VERSION_DRIFT和guide允许清单守卫红。按明确授权追加修复，旧日志原样保留evidence/gates/source；不把旧日志标绿。旧0d build rc0与PG rc1也保留evidence/gates/fixed。

旧0d PG唯一失败TestExternalSeatSenderReplyRoundTripPGAndHub，15:36:45Z在test:332 Wait提交超时。瞬时loadavg当时无采样，UNKNOWN；包时间线证实build.sh与cmd/workpulse/m8并行，不能据此虚定锁/IO/调度慢因。按27593b9f三组顺序测试：候选0d单跑30/30、main1d单跑28/30（同断言commit timeout1、223行SQLSTATE40P01死锁1）、候选0d加负载30/30，同行canonical与workpulse PG均rc0。命令为go test ./internal/m8 -run '^TestExternalSeatSenderReplyRoundTripPGAndHub$' -count=30 -timeout=10m -json，Go-json含-v输出；每秒loadavg和所有逐轮原文见extseat-30。

组长6aadb76f分别登记O-EXTSEAT-COMMIT-TIMEOUT与O-EXTSEAT-DEADLOCK，判既有不在r71修；仅该具名范围适用。候选60/60不证明永无时序风险或P2a零性能影响，Fatal后的未执行SQL后置断言不宣称通过。test/inbox/service三文件候选与main字节一致；100ms Wait即使max0仍走claim/presence事务，具体慢因未知。新PWA两个文件之外未改这些路径。

辅助工具真实失误另列：本地产物证明脚本原先误以为go version -m必显示-X Commit，断言失败；官方strip/-buildvcs=false下不显示此字段，已改为build日志SOURCE+四件SHA、workpulse version交叉核验，不改制品、不虚造元数据。一次定向strict用裸openspec在allowlist PATH中不存在，标NOT_RUN/LAUNCH-ERROR，改用钉版绝对路径另跑rc0，不计产品失败。

## 本轮全部具名观察与压力门裁定

- O-ADMISSION-WINDOW、O-DRC-BUDGET、O-USAGE-FALLBACK：既有登记，本次新SOURCE的build/PG未触发，不宣称本件修复，也不为其它用例作泛化豁免。
- O-EXTSEAT-COMMIT-TIMEOUT、O-EXTSEAT-DEADLOCK：上节旧0d/main30次对照真实复现，组长6aadb76f分别登记；新3b8的PG实际rc0，历史失败照留。
- **O-FLOOD-X0-RATE**：本次全量runner唯一非零suite。原完整门flood推入4981/s，X0要求最低5000/s，故suite rc1且aggregate_rc2；其余正文、有界性、邻会话、late-order均绿。预先固定六组交错main/候选各3轮，不改RATE6000、门槛5000、软上限或期限。main flood4891/5017/4967（2红），候选5161/4903/5739（1红）；所有红仅X0。每秒宿主负载19.6～24.1，不归因给某席，原完整门压力段负载3.45→4.12，时段不同，不把复跑冒充原整门。详见evidence/flood-compare全部命令/原rc/READINGS/PLAN/采样。

组长03c917d953834dbf97fd4b1b8ed82570已核独立证据分支 `evidence/coder56solzzc/r71-flood-diagnosis-20261203` tip `d0a3cbda3c2dcb46ff027b4b1a8482efe508d555`，裁定基线可复现、登记O-FLOOD-X0-RATE，门槛不改，允许在保持93/94、aggregate2事实的前提冻结。集成复核方另机重跑该格，预发/现网以其读数为准。本席没有把aggregate改为0，也不把六组对照当作永无性能回归的证明。

## 制品与升级边界

四件由新SOURCE同一次官方build.sh生成，go version-m确认Go1.22.2 linux/amd64、CGO0；build日志含完整SOURCE且无-dirty，workpulse version同时回报0.2.3.56与完整SOURCE，不宣称go version-m存在未显示的-X字段。

| 名称 | 字节 | SHA256 |
|---|---:|---|
| workpulse | 44806296 | `bbd6ab85b7f1a60dd03d5097c29da76025c19f447bfd92d2ba4f9cd951956355` |
| fcs | 15634584 | `21343091b6bddbabd745c0c082491a50b163cafd23e4d77e48de64f10585cb15` |
| file-service | 9420952 | `80f6df08db446ef2337ae91c749a1db1dfb7b239d5c80d0fbe72e4518ea22f80` |
| nodeagent | 6099096 | `1a0de74f4487d319062e6654c35880ae1128cac87430e64f16d45a1945e119a9` |
| helper-0.2.3.56.tar.gz | 343517 | `0af535afd36e1456b87dddfdb389f888695a8a1a3b9b4254a0348e174e4a1261` |

本地目录/tmp/r71-artifacts-3b8bd09f-20261203；Git不包含二进制包。View两件与main1d逐字节相同（view_service.py7762bef9…、renderer6d9845be…），**View不需换**。无新迁移。P2a可选DW_DELIVERY_BACKLOG_NOTICE_SECONDS默认1800、DW_DELIVERY_BACKLOG_ALERT_SECONDS默认14400，缺值保持30分钟/4小时，无新必填凭据。

旧helper无快照显示unknown，旧send.py原字段/退出码路径保持，积压读不到不伪造零。OBS-P2A-BASELINE-CLI-WINDOW原无ACK短租约物理重投窗口不在本次修。默认规则保持现网既有开关状态，本件不新启用功能。

## 交接

交独立复核，不自验收。组长指定第四点PWA锚修复单列；预发/现网另派。SOURCE后的交付尾提交只允许docs/OpenSpec。所有原始.log用git add -f，SHA256SUMS覆盖本目录文件（自身除外），交件前按已提交Git blob复核摘要并核ls-remote。未改main，不部署、不上传包。
