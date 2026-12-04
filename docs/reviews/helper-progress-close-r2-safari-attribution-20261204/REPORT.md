# P2BC-R2 Safari UX＋PWA 精确父／r71归属补证

request_id49745281，补53b7d82e／0c6612c3归属要求。结论：**Safari UX两引擎、PWA布局三格均“基线既有、r71已修”，不算R2新引入回归**。原红不豁免、完整门不改写；不是整体PASS。

## 固定坐标与结果

父A `24b058e1974416d98e5b90ea5c3b44ef091d1e73`；r71冻结B `29657998e3a69abebd4da691dea9455948b5aa39`（产品SOURCE `3b8bd09f33403c02d8b4ca41b31465daddf8903f`）。每个Safari套件各跑一次，只有runner原参数：Chromium `node view-service/console-safari-ux-regression.js`，WebKit加`--webkit`。无筛选内部断言、无变异、无重试改绿。

| 本次Safari对照 | rc | UTC开始 | UTC结束 |
| --- | --- | --- | --- |
| A-parent24-chromium | 1 | 2026-12-04T11:07:06.127906+00:00 | 2026-12-04T11:07:57.483641+00:00 |
| A-parent24-webkit | 1 | 2026-12-04T11:07:57.658611+00:00 | 2026-12-04T11:08:10.498635+00:00 |
| B-r71-frozen296-chromium | 0 | 2026-12-04T11:08:11.027979+00:00 | 2026-12-04T11:08:34.234101+00:00 |
| B-r71-frozen296-webkit | 0 | 2026-12-04T11:08:34.401724+00:00 | 2026-12-04T11:08:46.441579+00:00 |

A Chromium业务红：`SU1 mobile help install and update remain hittable together`，393px视口内关闭按钮中心x=402.375、y=813，inside=false/hit=false；15pass/1fail。A WebKit同一断言红，x=400.375、y=813；15pass/1fail。两B均16pass/0fail。a绿停报条件未触发；b双绿，按派单不新增O-SAFARI-UX-393（该项仅b仍红才登记）。raw内四份原文与逐运行JSON完整保留。

PWA布局的同锚精确对照已在证据tip `a713b8795a93435ac70cb436d95725117500d3d1` 完成：A于10:25:55～10:26:40Z rc2（fixed!=static，脚本65业务断言），B于10:26:41～10:27:04Z rc0（两变体×1280/393四格PASS）。本轮复用这两次原始结果，没有重复跑；从该已推送Git提交取回原日志并按原manifest核原文SHA，附于raw/reused-layout，不靠重写或转述填格。原报告 ../helper-progress-close-r2-layout-attribution-20261204/REPORT.md。

## 同环境、同参数与归属更正

沿用原5c完整runner及此前PWA精确对照的安全白名单环境、同一NODE_PATH／浏览器安装、Go1.22.2、Node22。Chromium141.0.7390.37、WebKit26.6；PW_WEBKIT_EXECUTABLE保持原runner的webkit266-tls-run.sh原路径与同一文件SHA，不悄悄换引擎或执行参数。A/B只替换SOURCE_COMMIT、源码cwd及本轮专用scratch路径，其余运行条件一致；版本和wrapper SHA见raw/environment-public.json。原缺宿主库的两PWA格与后续标准native补库复跑是既有另一组证据，本轮不改写其ENV_NOT_RUN历史。

两份浏览器脚本在24b、5c、3b、296和当前cb36的Git blob均一致。24b..5c只有runner登记P2A_CONSOLE_SOURCE_ROOT，不含这三格UI产品变化。此前main1d绿的读数保留，但main1d不是指定父24b，不能据此判R2引入；旧followup报告中三项“本件回归”的历史归属被本精确父／r71对照更正。

当前分支**已经**在此前53b7d82e追加要求下纳入r71两份Go精确blob，产品SOURCE `cb36fa3d89ab70fa9f92674e371dcb1e6da17a72`，原交件5ae于09:37Z。此事实已在此前a713披露；本轮仅追加归属文档，不新增cherry-pick或产品修复，不撤销或改写已推送历史。旧c203的5c整门2/96执行93绿、当前cb36整门2/96执行95绿、build0与其余原始证据均保持。当前整门唯一红inbox_lag_chromium及两个观察项不因本次归属对照关闭。

r72须以r71后的main集成P2bc，复跑Safari两引擎及PWA布局至绿；本归属不作为红项放行，也不提前验收r72。完整build／PG／runner本轮不重跑：没有产品改动，本单明确要求精确基线单跑，既有当前SOURCE的完整门原文已交；OpenSpec文档strict另附。

## 证据与后续队列

新Safari实跑时间如上，均11:07Z以后，不回填10:00Z前；原9:37交件与10:25布局证据时间原样保留。运行前df原文及每套件前可用字节在raw；TMPDIR/GOCACHE等隔离在本席/data/ai-dev-data/c56-p2bc-safari-attribution，无真实SH/DINGWEI变量、无在线实例操作、无凭据或env入Git。

结果追加在原分支coder56solzzc/delivery-backlog-p2bc-20261203。推送核远端后删除仅本轮scratch与两个临时检出，删前逐个核status空、最新远端..HEAD空、无进程cwd；原证据、在办／冻结件、共享缓存、venv／工具链及他席件保留。

后续队列状态澄清：巡检R6＋R7合并复核已交FAIL F-R67-01（review303b416b8c17caa8d4df823daa6a3b58ef9fb7e6，原valid_pass接纳后漏验截止；build0、真实GO NOT_RUN）；P3-a＋P3-b已分别PASS（review31a9b2fce67108f56b1547df5825151221c66988，P3-c总门NOT_RUN）。不重复执行这两件；待负责人安排k31对P2BC增量复审。

文档门：OpenSpec strict rc0、91/0；scope-proof确认当前两份Go产品blob仍等于cb36，只有docs与本件OpenSpec文档变动。

## 推送核远端后清理

首证4f2aaa262bb37b17ae9f6f1ff5e262010fd15f66核远端后，于2026-12-04T11:12:03.087986+00:00只删本轮scratch与两个临时检出。各status（含ignored）空、最新远端..HEAD空、全部可见进程无cwd占用；原证据与共享／冻结件保留。清理清单及原始核验raw/CLEANUP.json。

本轮占用：

```text
588320768	/data/ai-dev-data/c56-p2bc-safari-attribution
1310826496	/tmp/wt-c56-p2bc-parent24-safari-20261204
1288773632	/tmp/wt-c56-r71-296-safari-20261204
```

清前df：

```text
Filesystem         1B-blocks          Used    Available Use% Mounted on
overlay        1373754650624 1020311945216 291557711872  78% /
overlay        1373754650624 1020311945216 291557711872  78% /
/dev/vda3       474918653952  222822666240 232674549760  49% /data/ai-dev-data
```

清后df：

```text
Filesystem         1B-blocks          Used    Available Use% Mounted on
overlay        1373754650624 1017701543936 294168113152  78% /
overlay        1373754650624 1017701543936 294168113152  78% /
/dev/vda3       474918653952  222234370048 233262845952  49% /data/ai-dev-data
```
