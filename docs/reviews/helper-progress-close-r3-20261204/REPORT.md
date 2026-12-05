# P2BC-R3 测试修复检查点（待k31增量复核）

仓库 `wego-ai/dingwei`，分支 `coder56solzzc/delivery-backlog-p2bc-20261203`。SOURCE `a8b0f376dbe3eb348a614de17910726328bc8671`，tree `a66cae21766083fa811ed409a84d080490a5fc88`，父 `807c3e795f8a960a653f5f6a90ebcade78e8ae62`，产品锚 `cb36fa3d89ab70fa9f92674e371dcb1e6da17a72`。本件只改四个测试文件，源码后仅追加本报告/OpenSpec交接；产品Go/renderer/helper/迁移/runner登记均未修改。派单复核锚ef9aa8a3冻结6c41552d；读取时复核分支已到a6b4abcc补充F6结论，本件仍交指定固定证据坐标，不倒填原冻结件。无main合并、部署、系统/运行时依赖安装。

## F4 修复与不变量

原`record.deadline` TypeError是本件新增探针缺陷，不再用main无同点的expiry红豁免。新的test-only projectionDeadline在解引用前分别要求record对象存在、deadline为有限数、当前时间有效且严格早于deadline；null/undefined、缺失/null/字符串/NaN/Infinity期限、恰到期/过期及非有限当前时间都有具名AssertionError。有效样本返回原deadline，不转型、不补默认值、不加宽限。浏览器前、后快照都经过同一前提校验；合法unknown/null反例在两引擎均rc1/HPC_PROJECTION_RECORD_REQUIRED，没有TypeError。

先让初始页面及新鲜样本等待正常完成，再暂停Playwright虚拟时钟，后续仅由原5s/10s runFor推进；不再让宿主调度耗尽projection样本后才访问期限。原HPC_PROJECTION_AFTER_UNKNOWN_MUST_NOT_RENEW_ORIGINAL_DEADLINE业务断言条件与文案逐字保留；原过期、unknown、倒序、跨Agent、隐藏/关闭停止轮询断言也保留，未删除或豁免。状态机/clear/last保存期限的产品逻辑未动。

四文件：view-service/inbox-lag-regression.js、inbox-lag-probe-assertions.js、inbox-lag-probe-assertions.test.js、test_inbox_lag_resource.py。纯Node前提契约测试由已有Python资源测试调用，因此完整构建门也运行它，不新增browser suite、不改变96套集合。共有12个契约输入（2种空record、5种无效deadline、2个到期边界/2个无效当前时间、1个新鲜样本）。

## 撤修与合法null反例

| test-only刀 | 必须命中的契约断言 | 原文结果 |
| --- | --- | --- |
| remove-record-precondition | `HPC_PROJECTION_NULL_MUST_FAIL_AT_RECORD_PRECONDITION` | rc1，AssertionError具名红 |
| remove-deadline-precondition | `HPC_PROJECTION_INVALID_DEADLINE_MUST_FAIL_AT_DEADLINE_PRECONDITION` | rc1，AssertionError具名红 |
| remove-unexpired-precondition | `HPC_PROJECTION_EXPIRED_SAMPLE_MUST_FAIL_AT_FRESHNESS_PRECONDITION` | rc1，AssertionError具名红 |

三刀只在本件独立测试副本删除指定前提行；最终失败均是具名AssertionError，不以编译/启动失败计红。删除record保护后产生的TypeError由assert.throws契约测试捕获，并以“HPC_PROJECTION_NULL_MUST_FAIL_AT_RECORD_PRECONDITION”失败；不是把未捕获TypeError当业务红。两份真实浏览器故障副本只将合法renderer unknown/null注入到快照前，C/W均命中record前提、没有TypeError。恢复SOURCE原测试rc0。精确删除行、命令、UTC、原文见mutation-results及各RUN/log。

开发最初一次变量名与旧before重名导致SyntaxError，随后一次过早pause使initial waitForFunction超时，两引擎原文均保留；它们是开发期测试设置失败，不计撤修业务红，也不冒称产品缺陷。调整后开发C/W均rc0；正式读数只采用固定SOURCE完整门。

## 完整门原文

| 门 | 结果 |
| --- | --- |
| run-build-tests全门 | rc0；claude实际1504项/109文件、rc0；codex实际1504项/109文件、rc0；其余Python/shell门见canonical原文 |
| 全量浏览器runner | 无筛选，96/96实际执行，aggregate_rc=0；96套均rc0 |
| inbox_lag_chromium / webkit | rc0 / rc0；完整runner中的原槽，不用单跑替代 |
| OpenSpec all/strict | rc0；原文strict.log |
| PG strict三整包 | NOT_RUN；本轮仅测试改动，产品与原cb36相同；ef9aa8a3报告F5已确认store/cmd原整包0及m8完整重跑0；不声称R3新跑PG |

原套件已有KNOWN-DEFECT标记按名另存runner-existing-observations.json；它们不因suite rc0消失，也不是本轮新增豁免，原文保留。

96套逐名rc及执行顺序见browser-and-build-summary.json、browser-full.receipt.json与browser-full.log。receipt.json沿用本次命令文件名，内容是runner原生DW_BROWSER_RECEIPT_V1文本而非JSON，字节原样保留。SOURCE与96个实际suite开始标记/唯一性均由VERIFY独立核验；红项/ENV NOT_RUN若有按原rc列，不计为通过。浏览器环境：Node 22.23.1、Playwright 1.56.1、Chromium 141.0.7390.37；WebKit沿用既有wrapper，实际引擎版本原文可见。无源码根覆盖；未安装或调整宿主依赖。所有大门前后df原文随件，阈值100GB。

## F6 固定提交与文件

6c41552d冻结件缺失的完成证据不倒填为其当时已PASS。下面各行固定提交+文件+Git blob，另有SHA256与文件最后变更commit见F6-fixed-coordinates.json：

| 可独立fetch的证据提交 | 精确文件 | Git blob |
| --- | --- | --- |
| `5ae74bd02fc56397e157b54858503328af76eda8` | `docs/reviews/helper-progress-close-r2-followup-20261204/evidence/apt-isolated-options.json` | `7b72eaef327a9a7cee83e4b0decf80b147f69fd8` |
| `5ae74bd02fc56397e157b54858503328af76eda8` | `docs/reviews/helper-progress-close-r2-followup-20261204/evidence/scratch-cleanup-followup.json` | `0fc3a62e6ec22c2ad8301a0c15315547ead3ae9b` |
| `cd9a96bae4be15b907567bc77c420151509a5774` | `docs/reviews/helper-progress-close-r2-followup-20261204/evidence/system-dependencies/source-cleanup-audit.json` | `d151cb7443366ef9a470a4bce923254b6f200c9d` |
| `cd9a96bae4be15b907567bc77c420151509a5774` | `docs/reviews/helper-progress-close-r2-followup-20261204/evidence/system-dependencies/audit-scratch-cleanup.json` | `da5dada41e787fa3848a58a8601e3d8679eda15d` |
| `807c3e795f8a960a653f5f6a90ebcade78e8ae62` | `docs/reviews/helper-progress-close-r2-followup-20261204/evidence/system-dependencies/source-cleanup-audit.json` | `d151cb7443366ef9a470a4bce923254b6f200c9d` |
| `807c3e795f8a960a653f5f6a90ebcade78e8ae62` | `docs/reviews/helper-progress-close-r2-followup-20261204/evidence/system-dependencies/peer-visibility-comparison.json` | `08dd65329b62d4e3abafd07348e4268881a87026` |

原5ae74bd0的apt-isolated-options固定临时源在/data/ai-dev-data/c56bc3/apt/ubuntu.list，scratch-cleanup-followup记录整个c56bc3等四路径删除且all_paths_absent=true。cd9a96ba及807c3e79均含system-dependencies/source-cleanup-audit.json：task_source_absent=true、entire_original_scratch_absent=true、persistent_config_mentions_task_path=false；cd9另附audit-scratch-cleanup及dpkg发布前后原文，807补peer可见性对照。source-cleanup-audit最初随b2962f2d入树，不能误称807首次生成。原qualification明确缺安装前源内容快照，不将旧mtime/事务局部参数审计冒充密码学逐字前后对照。R3只读既有Git证据，没有apt动作、没有再改系统配置。

## 复核与收口

python3 docs/reviews/helper-progress-close-r3-20261204/VERIFY.py：无损gzip原文/存储双SHA及SHA256SUMS、96套实际开始标记、Source、命令rc与三刀/两故障反例均核。全量runner源未筛选。真实身份/生产动作与build.sh均NOT_RUN；本件不包含L03续写或产品修复。若读数确认产品缺陷，按派单停报，不自行扩大范围。

证据检查点推送且ls-remote精确一致后才清本件/data scratch与真实/tmp短目录；在办W、证据、冻结件、共享缓存/venv/工具链保留，实际清理另追加。交由组长派k31仅增量核F4/F6，本席不自验收。

原C2套件既有观察：HARD PASS25，T-166四项仍在（C2.2a legacy中断立即确认、C2.2b流上control事件、C2.2c无回执超时、C2.2d重复点击防重）。四项原文及汇总逐名保留于runner-existing-observations.json；suite rc0不代表消缺，本轮未改C2或新增豁免。

## 推送后临时目录收口

检查点855c8239f6fc737e486fcb03d8931bb8847b31f2 push/ls-remote一致后，只删除本件S/T共700680752表观字节。仅为Git导出测试副本/私有缓存，未删除Git工作树；进程cwd/argv占用0。本片W+S+T口径du -sb：1955438900→1254758148，非全席独占总量。在办W/证据/冻结件/共享缓存/venv/工具链及他席件保留。

```text
Filesystem         1B-blocks          Used    Available Use% Mounted on
overlay        1373754650624 1032310157312 279559499776  79% /
overlay        1373754650624 1032310157312 279559499776  79% /
/dev/vda3       474918653952  223697649664 231799566336  50% /data/ai-dev-data
```

首完整证据检查点855c8239f6fc737e486fcb03d8931bb8847b31f2已push/ls-remote精确一致，才清S/T。父proof与更早source-only proof随证据，二者为历史固定锚，不冒称当前远端仍指旧tip。最终交件tip的自指proof保留E并在交件消息报告。清理后用自动删除的私有临时HOME再跑文档strict rc0；未装包、未动共享配置。
