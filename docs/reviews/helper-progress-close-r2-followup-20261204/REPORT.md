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

## 系统依赖变更

本节按组长“既成不追溯、不回滚”的登记要求补入；不是安装申请、不是追加安装动作。本轮仅只读审计及下载公开签名元数据，未运行apt update/install、未卸载或回滚；未来任何系统包安装（包括测试补库）必须先停报opus50tc2k.zzc并待明确授权，已写入本席工作区AGENTS规则与交接。

### 1. 安装位置与他席可见范围

安装目标是**本容器的系统根文件系统**，不是共享/data目录，也不是直接写宿主自身的dpkg根。`findmnt -T /var/lib/dpkg`、`-T /etc/apt`及`-T /usr/lib/x86_64-linux-gnu`均归到`/`的overlay，upper为`/data2/containerd-new/io.containerd.snapshotter.v1.overlayfs/snapshots/126/fs`；`systemd-detect-virt --container`为docker。当前进程与PID1的mount namespace同为`mnt:[4026532601]`，PID namespace同为`pid:[4026532604]`。`/data/ai-dev-data`为另一`/dev/vda3`挂载，未发现dpkg／usr绑定到该共享盘。底层upper目录物理位于宿主磁盘不等于安装到了宿主自身的`/var/lib/dpkg`。原文见system-dependencies/mount-*.stdout、namespace.json、container.stdout。

**可见性结论有范围**：同容器／同根文件系统的进程可见这57项变更；具有独立根overlay的其他容器不会因为共享/data而获得这些/usr及dpkg变化。当前本席可见8个进程均在上述mount namespace，但这些本地读数不能证明所有其他席都使用独立根。此前已向togpt60lunazzc.zzc发只读mountns／版本对照（request3e5caed6936f）；后续实际回件见下段，不预填“所有他席不可见”。相同VM-4-12-ubuntu标签不足以推断相同根。本地原读数见visibility-local-evidence.json；不探读对方env／凭据。

### 1a. togpt60只读回件：具体他席根挂载已核

收到togpt60lunazzc.zzc对request3e5caed6936f的回件，原文见system-dependencies/peer-togpt60-readonly-reply.txt，结构化对照见peer-visibility-comparison.json。对端dpkg位于独立overlay根，upper snapshot132、lower131/130，mount namespace为mnt:[4026532616]；本席既有记录upper126、lower125/124、mnt:[4026532601]。不能只凭namespace编号不同断言根不同，本次同时有不同upper/lower根挂载与包状态作为证据。

对端libevent-core-2.1-7t64仍2.1.12-stable-9ubuntu2，本席安装记录为2.1.12-stable-9ubuntu2.3；对端明确报告libflite1无匹配包，本席已装2.2-6build3。对端libgtk-4-1行版本为空，不仅凭该行推断安装状态。本次核验支持**本席系统包变更未体现在已检查的togpt60根文件系统**，不是“所有其他席均不受影响”或宿主全量状态结论。对端未运行apt；本席此次只追加文字证据，未远程执行命令、未改系统、未安装／卸载／回滚。

回件未提供命令rc、独立采样时刻或原始stdout/stderr文件，因此按会话收到的文字原文保存，未伪造这些元数据；不把此对照当成新的WebKit测试通过。此前wrapper/native/ENV_NOT_RUN归属及所有原红读数不变。

### 2. 52新装／5更新完整清单、来源与签名

两次实际安装UTC窗口为09:15:26–09:15:41、09:16:32–09:16:35。原apt history事务时间是本地UTC-08的01:15/01:16；原始字节与行尾保留于[apt history两事务](evidence/system-dependencies/apt-history-original.transactions)、[dpkg安装窗口原文](evidence/system-dependencies/dpkg-original.install-window.log.gz)，原全文件SHA与摘录筛选规则见log-extraction-proof.json。dpkg的52条install／5条upgrade与原before/after清单逐项同名同版本，见dpkg-delta-crosscheck.json。命令虽含--no-upgrade，实际仍有5项依赖升级，按实际登记，不写成0升级。

源为`https://archive.ubuntu.com/ubuntu`，实际包来自noble/main、noble/universe、noble-updates/main、noble-updates/universe；安装时额外启用noble-security但没有57包从其Get行下载。每包精确.deb URL如下；完整记录含原Get行、架构与签名索引中的.deb SHA256，见packages-full-source-register.json，选中的57份原索引stanza一并附入。

安装使用已有`/usr/share/keyrings/ubuntu-archive-keyring.gpg`作Signed-By，未增加或导入签名信任。ubuntu-keyring包2023.11.28.1，dpkg --verify rc0。当前重新取得的noble、noble-updates、noble-security三份InRelease均经gpgv验证通过，签名key完整指纹 **F6ECB3762474EDA9D21B7022871920D1991BC93C**（Ubuntu Archive Automatic Signing Key2018）。原keyring另含2012 Archive key790BC7277767219C42C86F933B4FE6ACC0B21F32和CD key843938DF228D22F7B3742BC0D94AA3F0EFE21092，原fingerprint输出保留。`signed-index-proof.json`逐个记录SHA256链：InRelease→4份Packages.xz→每包Filename/版本/SHA；gpgv原输出与InRelease原字节（压缩）均在本节证据。

**历史证据限度**：安装时的隔离InRelease/Packages已于09:31随scratch清理，没有单独归档其原始签名状态；本次给出的InRelease及VALIDSIG明确是当前独立复验，不冒充09:15原始签名原件。历史原Get行可证当时suite／包名／版本；本次认证索引补齐精确Filename/URL及当前签名指纹。大索引作为本席本地审计证据保留，Git发布其URL、签名原件、SHA与57份选中stanza，不把整份大索引塞进Git。此限度不能被补写为“已还原安装时索引SHA”。

| 类型 | 包名 | 旧版本 → 新版本 | 精确来源URL |
| --- | --- | --- | --- |
| 新装 | `dictionaries-common` | 未安装 → `1.29.7` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/d/dictionaries-common/dictionaries-common_1.29.7_all.deb) |
| 新装 | `emacsen-common` | 未安装 → `3.0.5` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/e/emacsen-common/emacsen-common_3.0.5_all.deb) |
| 新装 | `glib-networking` | 未安装 → `2.80.0-1build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/g/glib-networking/glib-networking_2.80.0-1build1_amd64.deb) |
| 新装 | `glib-networking-common` | 未安装 → `2.80.0-1build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/g/glib-networking/glib-networking-common_2.80.0-1build1_all.deb) |
| 新装 | `glib-networking-services` | 未安装 → `2.80.0-1build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/g/glib-networking/glib-networking-services_2.80.0-1build1_amd64.deb) |
| 新装 | `gsettings-desktop-schemas` | 未安装 → `46.1-0ubuntu1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/g/gsettings-desktop-schemas/gsettings-desktop-schemas_46.1-0ubuntu1_all.deb) |
| 新装 | `hunspell-en-us` | 未安装 → `1:2020.12.07-2` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/s/scowl/hunspell-en-us_2020.12.07-2_all.deb) |
| 新装 | `libabsl20220623t64` | 未安装 → `20220623.1-3.1ubuntu3.2` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/a/abseil/libabsl20220623t64_20220623.1-3.1ubuntu3.2_amd64.deb) |
| 新装 | `libaspell15` | 未安装 → `0.60.8.1-1build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/a/aspell/libaspell15_0.60.8.1-1build1_amd64.deb) |
| 新装 | `libavif16` | 未安装 → `1.0.4-1ubuntu3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/liba/libavif/libavif16_1.0.4-1ubuntu3_amd64.deb) |
| 新装 | `libcairo-script-interpreter2` | 未安装 → `1.18.0-3build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/c/cairo/libcairo-script-interpreter2_1.18.0-3build1_amd64.deb) |
| 新装 | `libdav1d7` | 未安装 → `1.4.1-1build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/d/dav1d/libdav1d7_1.4.1-1build1_amd64.deb) |
| 新装 | `libegl-mesa0` | 未安装 → `25.2.8-0ubuntu0.24.04.5` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/m/mesa/libegl-mesa0_25.2.8-0ubuntu0.24.04.5_amd64.deb) |
| 新装 | `libegl1` | 未安装 → `1.7.0-1build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libg/libglvnd/libegl1_1.7.0-1build1_amd64.deb) |
| 新装 | `libenchant-2-2` | 未安装 → `2.3.3-2build2` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/e/enchant-2/libenchant-2-2_2.3.3-2build2_amd64.deb) |
| 新装 | `libevdev2` | 未安装 → `1.13.1+dfsg-1build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libe/libevdev/libevdev2_1.13.1+dfsg-1build1_amd64.deb) |
| 新装 | `libevent-2.1-7t64` | 未安装 → `2.1.12-stable-9ubuntu2.3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libe/libevent/libevent-2.1-7t64_2.1.12-stable-9ubuntu2.3_amd64.deb) |
| 更新 | `libevent-core-2.1-7t64` | `2.1.12-stable-9ubuntu2` → `2.1.12-stable-9ubuntu2.3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libe/libevent/libevent-core-2.1-7t64_2.1.12-stable-9ubuntu2.3_amd64.deb) |
| 新装 | `libflite1` | 未安装 → `2.2-6build3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/f/flite/libflite1_2.2-6build3_amd64.deb) |
| 新装 | `libgav1-1` | 未安装 → `0.18.0-1build3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/libg/libgav1/libgav1-1_0.18.0-1build3_amd64.deb) |
| 更新 | `libgbm1` | `25.2.8-0ubuntu0.24.04.2` → `25.2.8-0ubuntu0.24.04.5` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/m/mesa/libgbm1_25.2.8-0ubuntu0.24.04.5_amd64.deb) |
| 更新 | `libgl1-mesa-dri` | `25.2.8-0ubuntu0.24.04.2` → `25.2.8-0ubuntu0.24.04.5` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/m/mesa/libgl1-mesa-dri_25.2.8-0ubuntu0.24.04.5_amd64.deb) |
| 新装 | `libgles2` | 未安装 → `1.7.0-1build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libg/libglvnd/libgles2_1.7.0-1build1_amd64.deb) |
| 更新 | `libglx-mesa0` | `25.2.8-0ubuntu0.24.04.2` → `25.2.8-0ubuntu0.24.04.5` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/m/mesa/libglx-mesa0_25.2.8-0ubuntu0.24.04.5_amd64.deb) |
| 新装 | `libgraphene-1.0-0` | 未安装 → `1.10.8-3build2` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/g/graphene/libgraphene-1.0-0_1.10.8-3build2_amd64.deb) |
| 新装 | `libgssdp-1.6-0` | 未安装 → `1.6.3-1build3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/g/gssdp/libgssdp-1.6-0_1.6.3-1build3_amd64.deb) |
| 新装 | `libgstreamer-gl1.0-0` | 未安装 → `1.24.2-1ubuntu0.7` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/g/gst-plugins-base1.0/libgstreamer-gl1.0-0_1.24.2-1ubuntu0.7_amd64.deb) |
| 新装 | `libgstreamer-plugins-bad1.0-0` | 未安装 → `1.24.2-1ubuntu4` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/g/gst-plugins-bad1.0/libgstreamer-plugins-bad1.0-0_1.24.2-1ubuntu4_amd64.deb) |
| 新装 | `libgstreamer-plugins-base1.0-0` | 未安装 → `1.24.2-1ubuntu0.7` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/g/gst-plugins-base1.0/libgstreamer-plugins-base1.0-0_1.24.2-1ubuntu0.7_amd64.deb) |
| 新装 | `libgtk-4-1` | 未安装 → `4.14.5+ds-0ubuntu0.10` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/g/gtk4/libgtk-4-1_4.14.5+ds-0ubuntu0.10_amd64.deb) |
| 新装 | `libgtk-4-common` | 未安装 → `4.14.5+ds-0ubuntu0.10` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/g/gtk4/libgtk-4-common_4.14.5+ds-0ubuntu0.10_all.deb) |
| 新装 | `libgupnp-1.6-0` | 未安装 → `1.6.6-1build3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/g/gupnp/libgupnp-1.6-0_1.6.6-1build3_amd64.deb) |
| 新装 | `libgupnp-igd-1.6-0` | 未安装 → `1.6.0-3build3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/g/gupnp-igd/libgupnp-igd-1.6-0_1.6.0-3build3_amd64.deb) |
| 新装 | `libharfbuzz-icu0` | 未安装 → `8.3.0-2build2` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/h/harfbuzz/libharfbuzz-icu0_8.3.0-2build2_amd64.deb) |
| 新装 | `libhunspell-1.7-0` | 未安装 → `1.7.2+really1.7.2-10build3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/h/hunspell/libhunspell-1.7-0_1.7.2+really1.7.2-10build3_amd64.deb) |
| 新装 | `libhyphen0` | 未安装 → `2.8.8-7build3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/h/hyphen/libhyphen0_2.8.8-7build3_amd64.deb) |
| 新装 | `libmanette-0.2-0` | 未安装 → `0.2.7-1build2` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libm/libmanette/libmanette-0.2-0_0.2.7-1build2_amd64.deb) |
| 新装 | `libnice10` | 未安装 → `0.1.21-2build3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/libn/libnice/libnice10_0.1.21-2build3_amd64.deb) |
| 新装 | `liborc-0.4-0t64` | 未安装 → `1:0.4.38-1ubuntu0.1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/o/orc/liborc-0.4-0t64_0.4.38-1ubuntu0.1_amd64.deb) |
| 新装 | `libproxy1v5` | 未安装 → `0.5.4-4build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libp/libproxy/libproxy1v5_0.5.4-4build1_amd64.deb) |
| 新装 | `librav1e0` | 未安装 → `0.7.1-2` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/r/rust-rav1e/librav1e0_0.7.1-2_amd64.deb) |
| 新装 | `libsecret-1-0` | 未安装 → `0.21.4-1build3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libs/libsecret/libsecret-1-0_0.21.4-1build3_amd64.deb) |
| 新装 | `libsecret-common` | 未安装 → `0.21.4-1build3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libs/libsecret/libsecret-common_0.21.4-1build3_all.deb) |
| 新装 | `libsoup-3.0-0` | 未安装 → `3.4.4-5ubuntu0.11` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libs/libsoup3/libsoup-3.0-0_3.4.4-5ubuntu0.11_amd64.deb) |
| 新装 | `libsoup-3.0-common` | 未安装 → `3.4.4-5ubuntu0.11` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libs/libsoup3/libsoup-3.0-common_3.4.4-5ubuntu0.11_all.deb) |
| 新装 | `libsvtav1enc1d1` | 未安装 → `1.7.0+dfsg-2build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/s/svt-av1/libsvtav1enc1d1_1.7.0+dfsg-2build1_amd64.deb) |
| 新装 | `libva-drm2` | 未安装 → `2.20.0-2ubuntu0.2` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/libv/libva/libva-drm2_2.20.0-2ubuntu0.2_amd64.deb) |
| 新装 | `libva2` | 未安装 → `2.20.0-2ubuntu0.2` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/libv/libva/libva2_2.20.0-2ubuntu0.2_amd64.deb) |
| 新装 | `libwayland-server0` | 未安装 → `1.22.0-2.1build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/w/wayland/libwayland-server0_1.22.0-2.1build1_amd64.deb) |
| 新装 | `libx264-164` | 未安装 → `2:0.164.3108+git31e19f9-1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/x/x264/libx264-164_0.164.3108+git31e19f9-1_amd64.deb) |
| 新装 | `libx264-dev` | 未安装 → `2:0.164.3108+git31e19f9-1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/x/x264/libx264-dev_0.164.3108+git31e19f9-1_amd64.deb) |
| 新装 | `libxcb-xkb1` | 未安装 → `1.15-1ubuntu2` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libx/libxcb/libxcb-xkb1_1.15-1ubuntu2_amd64.deb) |
| 新装 | `libxkbcommon-x11-0` | 未安装 → `1.6.0-1build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libx/libxkbcommon/libxkbcommon-x11-0_1.6.0-1build1_amd64.deb) |
| 新装 | `libxslt1.1` | 未安装 → `1.1.39-0exp1ubuntu0.24.04.3` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/libx/libxslt/libxslt1.1_1.1.39-0exp1ubuntu0.24.04.3_amd64.deb) |
| 新装 | `libyuv0` | 未安装 → `0.0~git202401110.af6ac82-1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/universe/liby/libyuv/libyuv0_0.0~git202401110.af6ac82-1_amd64.deb) |
| 更新 | `mesa-libgallium` | `25.2.8-0ubuntu0.24.04.2` → `25.2.8-0ubuntu0.24.04.5` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/m/mesa/mesa-libgallium_25.2.8-0ubuntu0.24.04.5_amd64.deb) |
| 新装 | `session-migration` | 未安装 → `0.3.9build1` | [下载来源](https://archive.ubuntu.com/ubuntu/pool/main/s/session-migration/session-migration_0.3.9build1_amd64.deb) |

### 3. 临时源移除与系统源配置

原命令只用事务级`-o Dir::Etc::sourcelist=/data/ai-dev-data/c56bc3/apt/ubuntu.list`及`Dir::Etc::sourceparts=-`，列表、下载缓存也在c56bc3/apt下；原命令、临时源原文已留证。该临时源及整个c56bc3现在均不存在，09:31的删除原证明也保留于既有scratch-cleanup-followup.json。

当前/etc/apt/sources.list SHA256为8ce6407d5487bed332b5fcb4aab26dacf3f516d811c26792efb0c67f06f1958b；sources.list.d/ubuntu.sources为7b88b43009b69b94eb1cfe95b4e09a6de9522a85dbf77a873ce96ceb007b09b2，二者mtime均2026-08-07T05:54:41Z，早于安装。两份当前非敏感原文与stat/hash附后；/etc/apt/apt.conf(.d)、sources.list.d逐文件元数据审计无本件临时路径，无安装开始后改动项；当前apt-config有效源目录仍系统默认。未读取或复制/etc/apt/auth.conf等凭据件。见source-cleanup-audit.json和effective-apt-directory-config.original。

确认依据是原事务级选项＋源文件旧mtime＋当前配置/不存在性读数。**没有安装前源文件内容快照**，不能声称完成了安装前后逐字节密码学对比；报告据上述实际证据确认未改持久源，不编造缺失原件。无本件持久apt配置残留。本次审计新下载元数据放本席独立scratch，交件核远端后删scratch；本地认证索引为证据另留，系统目录不改。

### 4. 判定与后续纪律

本件判定保持**未改环境时wrapper两槽rc0**；togpt60原缺库为ENV_NOT_RUN。补库后的native两槽0仅作补充读数，不倒填对方原环境、不改变完整门browser2/96执行95绿或未关闭观察项。今后任何系统包安装先停报组长，未经明确授权不自行做；不需要卸载本次既成变更。

### 本次只读审计scratch清理

首证b2962f2dc5bdcd5727afe27a82905f430acfbcbc推送核远端后，于2026-12-04T11:27:37.526768+00:00仅移除本次只读审计scratch（20,217,856B），无进程cwd占用。认证公开包索引已核SHA并留作本地证据，未删证据。发布前后dpkg/status内容SHA、大小与mtime完全相同；系统目录未变。完整原文见audit-scratch-cleanup.json与dpkg-status-before/after-publication.json。

当前df：

```text
Filesystem         1B-blocks          Used    Available Use% Mounted on
overlay        1373754650624 1017703514112 294166142976  78% /
overlay        1373754650624 1017703514112 294166142976  78% /
/dev/vda3       474918653952  222262280192 233234935808  49% /data/ai-dev-data
```

togpt60具体根挂载与包状态回件已追加于§1a；“全体他席”的状态不作推断，历史环境与验收结论不变。

对端文字原文中libgtk-4-1的空版本字段保留行尾TAB；staged diff --check仅对此原文行报一项trailing whitespace（rc2），未为消除提示改写证据。其余改动无格式提示。
