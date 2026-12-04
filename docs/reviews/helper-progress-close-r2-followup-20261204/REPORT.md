# P2BC-PROGRESS-CLOSE-R2 追加复核与回归修复

> **当前WebKit判定口径（门后不再改宿主依赖）**：本件两槽沿已完成的wrapper rc0；togpt60原51ef缺22库仍为其执行环境的ENV_NOT_RUN，不算产品红。此封到达后不执行系统包安装、升级、卸载或其它宿主依赖调整。下面两组原文并列保存，不把本席绿倒填对方环境。
>
> **历史执行事实必须保留**：早先53b7d82e曾要求“能装则装后复跑”；依此在本封到达前已经完成补库（52新包、5依赖更新）和额外原生两槽rc0，并已在5ae原交件披露。该历史不能改写成“从未安装”；原安装日志、包版本与原生读数均保留为历史附录，不作为本件验收前置。按本封新边界，此后不再变更系统包，也不擅自卸载已装包。

| 套件／执行环境 | 本件判定 | 对应原文（均为已交证据，未重跑） |
| --- | --- | --- |
| console_pwa_webkit，本席原5c全量wrapper | rc0 | [wrapper原日志](evidence/old5c-console_pwa_webkit.log.gz) |
| console_pwa_webkit，togpt60原51ef | ENV_NOT_RUN，rc3，缺22库 | [原stderr](evidence/reviewer-webkit-original/console-pwa-webkit.startup.stderr) |
| console_pwa_real_webkit，本席原5c全量wrapper | rc0 | [wrapper原日志](evidence/old5c-console_pwa_real_webkit.log.gz) |
| console_pwa_real_webkit，togpt60原51ef | ENV_NOT_RUN，rc3，缺22库 | [原stderr](evidence/reviewer-webkit-original/console-pwa-real-webkit.startup.stderr) |

两执行环境的非敏感坐标见[复核方环境原件](evidence/reviewer-webkit-original/webkit-environment.json)与本席既有全门receipt与环境说明（见下文）。复核方原件来自174723f2；相同VM-4-12-ubuntu标签不证明两进程处在相同库命名空间。缺库原stderr（含行尾空格）保持原字节。

m8 BRIDGE_ERROR/KeyError对照与整包复跑已经完成，不重复执行：同一软链接TMPDIR，candidate/main各count3均3红；换真实目录后两边各count3均3绿；最后candidate m8整包rc0。联合首轮rc1保留。[四组汇总](evidence/pg-path-paired-summary.json)、[原命令/时间/rc](evidence/post-pg-results.json)、[m8完整复跑原文](evidence/pg-recheck-internal-m8.log.gz)。本轮仅补当前判定口径，无产品或系统变更，无新增测试运行。


> **三格归属最终更正（精确父24b／r71冻结296）**：Safari双引擎父rc1/1、r71 rc0/0；PWA父rc2、r71 rc0，三格均“基线既有、r71已修”，不算R2新回归。原红、日志、聚合计数及下文历史处理记录保留，原main1d绿不能代替本件父对照。补证见[Safari与PWA精确归属](../helper-progress-close-r2-safari-attribution-20261204/REPORT.md)。当前cb36已纳入的修复状态明确保留，本轮无新增产品变化。

> **console_pwa_layout 归属更正（父24b/r71冻结件对照）**：指定父24b实跑rc2（fixed!=static），r71冻结296／SOURCE3b实跑rc0，故该格判“基线既有、r71已修”，不算R2新回归。下文将三项UI统称“本件回归”的历史归属对layout不再适用；原命令、原始红和计数保留。补证见[独立归属报告](../helper-progress-close-r2-layout-attribution-20261204/REPORT.md)。已推送cb36的真实产品状态亦在该报告披露，本次无新增产品修复。


request_id 49745281。旧5c完整门的Safari双引擎及PWA布局三项均在main基线通过，按本件回归处理，未登记为既有豁免；采用r71精确两Go文件修复后定向三项通过。新SOURCE完整浏览器仍rc2（95/96套rc0），不能报整门通过；最终读数见下表，原报告c203997a7及全部原红保留。

## 固定坐标与最小修复

- 仓库 ssh://git@git.code.tencent.com/wego-ai/dingwei.git；分支 coder56solzzc/delivery-backlog-p2bc-20261203。
- 新SOURCE `cb36fa3d89ab70fa9f92674e371dcb1e6da17a72`，tree `3d08194926b30a37fd8a7412e94ea018063e7363`；父为旧证据tip `c203997a77f6137a8f8ee296ea59dfa7e8030281`。
- 原SOURCE `5c1c9cc6b69fc14fa307ec290664842548d93898` 保留登记 `P2A_CONSOLE_SOURCE_ROOT` 的单行修复。
- 同环境基线选main `1d5941bc690182d7c54250833e665229f9614cb5`；三份浏览器脚本与5c逐字节一致。未用r71作绿色基线，也未把r71已有修复当成既有问题豁免。
- 本轮仅修改 `internal/m8/console_pwa.go` 与 `console_pwa_test.go` 两份Go文件，均与上游 `3b8bd09f33403c02d8b4ca41b31465daddf8903f` 对应blob完全一致；其余为本件OpenSpec/证据文档。页签绑定的模板锚不再要求紧邻panes，避免P2bc积压控件组合后工具栏落到错误位置。未调整CSS或浏览器断言。
- 先把新增真实模板保护测试应用在旧产品，得到业务断言 `PWA_REAL_CONSOLE_CONTROLS_IN_TOOLBAR` 红（并非编译失败）；再应用产品修复，相关Go与三项浏览器定向均rc0。原文见pwa-protection-old-red、pwa-go-green及focused-fixed。

## 逐项归属

| 套件 | togpt60旧51ef | 本席旧5c全量 | main1d同环境基线 | 修复定向 | 新SOURCE全量 |
| --- | --- | --- | --- | --- | --- |
| console_safari_ux_chromium | 断言红 | rc1 | rc0，16/16 | rc0，16/16 | rc0 |
| console_safari_ux_webkit | 断言红 | rc1 | rc0，16/16 | rc0，16/16 | rc0 |
| console_pwa_layout | 断言红 | rc2 | rc0 | rc0 | rc0 |
| console_pwa_webkit | rc3，环境NOT_RUN | rc0 | 无需基线复跑（本席旧门绿） | 沿既有wrapper rc0；原生仅历史附录 | rc0 |
| console_pwa_real_webkit | rc3，环境NOT_RUN | rc0 | 无需基线复跑（本席旧门绿） | 沿既有wrapper rc0；原生仅历史附录 | rc0 |

前三格归属为本件组合回归，修复后重新执行完整门；原旧门SU1的393px越界与1280px布局fixed断言原文、main基线及修复后三方日志均附。后两格原复核环境未执行，不算产品红也不改写成通过；本席旧绿只证明本席既有运行配置能执行，不替代对复核机器缺库的说明。

## 新SOURCE完整门

| 门 | 实际结果 |
| --- | --- |
| run-build-tests完整门 | rc0；08:01:24Z–08:11:11Z |
| PG strict三包首轮联合 | rc1；08:11:11Z–08:19:35Z，原红保留 |
| PG strict最终各整包 | store0、workpulse0沿首轮；m8真实目录整包复跑0，09:03:05Z–09:12:19Z |
| 全量浏览器（无筛选，双引擎） | aggregate_rc=2；96套实际执行，95套rc0；08:19:36Z–09:02:25Z |
| OpenSpec1.16.0 all strict | 源码提交前及文档交件复核均rc0，91 passed/0 failed |
| 标准Playwright WebKit额外两项 | 补装宿主库后各rc0；原始环境NOT_RUN另存，不改写 |

全量唯一非零为 `inbox_lag_chromium` rc1，`view-service/inbox-lag-regression.js:58`：expected“排队采样已过期”、actual“注入状态未知”。该脚本及读取的renderer在5c与cb36逐字节相同，此项也没有加载本轮修改的Go PWA模板。旧5c完整门曾rc0，不以旧绿覆盖新红。

登记 **O-INBOX-LAG-EXPIRY-CLOCK**：同默认Chromium141.0.7390.37成对三跑，候选原脚本rc为[1,0,0]。main原脚本为[1,1,1]，但三次均是390px处旧`visible`等待超时，属于不同失败，不能用这些rc1证明同根因。另存独立expiry探针：只把main的移动端前置等待改为attached以到达相同过期断言，保留main原renderer及该断言，失败后额外读状态；候选断言未改。两边探针三次均为[0,0,1]（候选）及[0,1,1]（main）；main后两次原文复现同样expected/actual过期断言，状态unknown、record=null。故过期时序不稳定在main产品上可复现，登记既有观察；这是有明确适配范围的独立基线探针，并非main原完整套件通过/同点失败的宣称。preload仅移除main脚本自带的chrome channel默认值，使两侧使用全量门同一默认Chromium；实际浏览器版本、启动参数和全部探针字节均保存。

另登记 **O-P2BC-PROJECTION-NULL-PROBE**：第三次候选expiry诊断在投影保护前读取`record.deadline`时遇null（probe:39，对应原脚本:39），是另一条诊断失败，并非过期断言。没有用main的过期失败替其定因/豁免。该候选脚本/renderer同样未被本轮两Go修复改动；具体竞态及修复仍未关闭，交组长/k31核观察归属，不宣称完整浏览器门PASS。此两观察均附全部逐次原文；未为这些观察改动产品源码、过期断言、时钟推进或runner退出码使门转绿。

所有门均固定干净SOURCE执行。build两profile各1504 helper用例/109文件，另27 Python与2 shell，原日志BUILD_TESTS_OK。因本轮Go产品变化，重新执行PG三包，不再沿用旧SOURCE豁免。

首轮store/workpulse完整包PASS；m8仅`TestDesktopMCPRoundTripAcrossRealHub/enrolled_stop_hook`报`BRIDGE_ERROR KeyError`。根因归属证据为临时路径：`/tmp/cb3pg`是指向本件/data scratch的软链接，而`desktop_stop_hook.py:50–66`的既有私有路径检查用lstat拒绝软链接父级；hook返回空结果后fixture读取`requested[decision]`报KeyError。三相关Go/Python文件与main blob相同。candidate/main在同一软链接下各3/3同KeyError失败，在真实`/tmp/cb3pgr`下各3/3通过；随后完整m8包rc0（并非仅以单跑替代整包）。保留联合rc1和四组count3原文，不把首轮改写成联合rc0。未降低安全检查、未改fixture、未动共享PG/Go缓存。

全量浏览器无筛选，注册、启动及receipt逐项对齐96套；Chromium141.0.7390.37（Playwright1.56.1）、WebKit26.6（Playwright1.63.0）沿用旧轮既有适配器。原生依赖补装后的额外两项与此全量配置分别记账，不把局部绿替代整门。

既有观察继续具名：O-FLOOD-X0-RATE按本轮实际退出码与速率保留；OBS-P2A-BASELINE-CLI-WINDOW不属本修复范围；T-166仍按日志KNOWN-DEFECT记录，不以套件rc0宣称缺陷关闭。任何这些观察均不豁免前三项回归。

## 复核WebKit宿主环境

原始Git证据来自review/togpt60/helper-progress-close-20261204，tip `174723f2e5a4da0dc9f272425cc46e514904e821`（续原06c9f4b0）。机器 `VM-4-12-ubuntu`，Ubuntu24.04.4 LTS、x86_64，Playwright1.63.0/WebKit26.6；该标签也出现在本席环境，不能据hostname推定库命名空间相同。两份原启动stderr保留Git字节及哈希。

实际原文缺22库（不只报告摘要列出的4个）：libgtk-4.so.1、libgraphene-1.0.so.0、libxslt.so.1、libevent-2.1.so.7、libgstallocators-1.0.so.0、libgstapp-1.0.so.0、libgstpbutils-1.0.so.0、libgstaudio-1.0.so.0、libgsttag-1.0.so.0、libgstvideo-1.0.so.0、libgstgl-1.0.so.0、libgstcodecparsers-1.0.so.0、libgstfft-1.0.so.0、libavif.so.16、libharfbuzz-icu.so.0、libwayland-server.so.0、libmanette-0.2.so.0、libenchant-2.so.2、libsecret-1.so.0、libhyphen.so.0、libGLESv2.so.2、libx264.so。

本席相同主机标签上的标准依赖安装与复跑已完成。首轮默认腾讯HTTP镜像超时（apt update100、模拟安装100），原文保留；随后仅在本件scratch写临时官方Ubuntu HTTPS源文件，使用Ubuntu archive key签名校验，隔离apt列表与下载缓存，未改系统源配置。官方源update及模拟均0；安装首轮0（51个新依赖、5个图形/libevent依赖更新、0删除），标准WebKit启动仍rc3并明确要求`libflite1`，该首轮原文另存native-after-first-install。再补装libflite1 rc0；最终总计52个新包、5个依赖更新，精确包名/前后版本见installed-library-changes.json。未执行apt upgrade/autoremove、未请求服务重启，安装使用NEEDRESTART_MODE=l。

最终使用标准`/tmp/coder-mobile2-pw163/node_modules` Playwright1.63.0，并移除PW_WEBKIT_EXECUTABLE、LD_LIBRARY_PATH及自定义GIO模块覆盖，两项原生命令都在固定cb36上rc0（09:16:35Z起），合约44条/真实Console12条通过。该结果证明本席该环境补装后可执行，不能倒填复核方原51ef的NOT_RUN。原缺22库、补装后新增flite要求、成功安装和最终两次原文分别保存。

## 盘位、证据及清理

各门跑前df均附；/tmp和/data可用分别遵守150GB/200GB阈值。本件独占scratch `/data/ai-dev-data/c56bc3`，PG路径别名 `/tmp/cb3pg`；额外真实短路径及基线副本如使用，在清理记录逐项列出。结论推送并ls-remote核对后仅删除本件新建临时目录；旧原文、原工作树、冻结件、共享缓存与他席件保留。

首份结论推送并核远端后按通知立即仅清本件scratch/路径别名/真实PG临时目录及干净main基线副本；实际删除清单、df与本席容器可见占用前后读数将在清理尾提交补入。旧报告列出的两个历史候选副本保留；它们的status/远端包含证明见旧cleanup-candidates.json，删除前仍须重新确认无冻结/在办/保留要求，不能凭旧清单直接删。

证据MANIFEST核保存字节及压缩前SHA256；VERIFY核新旧结果、96套清单、精确Go blob、基线及SOURCE范围。原00:36失败及旧5c红仍见原报告，未经改写。此件不作自行验收，也无部署/升级/main合并授权。

## 首份推送前占用记录

2026-12-04T09:17Z起至09:25Z完成的容器可见du：/tmp 280019189760、/data/ai-dev-data 164178702336、/home/dev 6485667840字节，合计450.684GB。非本席独占配额、非原子快照；不得把所有变化归因本席。原文含两个本件apt partial目录权限警告，后以root核两目录均为空；该次du单独rc未捕获，未声称测量无警告。root另核本件可清临时范围：scratch1324281856、真实PG临时目录4096、main基线副本1208913920字节，合计约2.533GB。基线status空、实时fetch main为1d5941bc且远端..HEAD空；37个ignored文件仅本次生成的Python字节码，删除时逐个核路径后清理。详见cleanup-plan.json。

## 清理尾记录（产品SOURCE仍为cb36）

首份证据`6c41552d72effad7c106b74ea5dcd30d70f087d2`推送并于09:31:57Z核ls-remote精确一致后，09:31:57Z–09:31:58Z已删除本件`/tmp/cb3pg`、`/tmp/cb3pgr`、`/data/ai-dev-data/c56bc3`及`/tmp/wt-c56-p2bc-baseline-1d-20261204`，四路径均不存在。37份ignored文件逐个确认为本次Python字节码后清除，基线status及实时远端..HEAD均空；删除前确认无本件活跃运行进程。root只用于删本件apt缓存子目录；已安装宿主库保留，未清共享缓存或触及原源码/证据、冻结件、他席件。

本席容器可见占用读数：**450.684GB → 448.149GB**。统计不是本席独占配额、不是原子快照，不能将期间所有变化归因本席；本件已删范围的分项allocated合计约2.533GB另存cleanup-plan。后读数原文：

```text
278808465408	/tmp
162854486016	/data/ai-dev-data
6486441984	/home/dev
```

清理后df：/tmp所在文件系统294216421376、/data/ai-dev-data所在文件系统233286184960字节可用，均高于150GB/200GB阈值。清理及SSH失败/成功原文、精确首次远端证明均随尾证据保存；首两次失败未触发删除，第三次推送与核远端成功才清理。当前结论仍为build0、96套browser rc2/95绿，指定五格全0；没有用清理尾提交改写测试结果。

VERIFY需本仓库固定SOURCE、main1d、上游r71 3b及复核174对象，可按本文仓库/ref坐标通过Git独立获取。
