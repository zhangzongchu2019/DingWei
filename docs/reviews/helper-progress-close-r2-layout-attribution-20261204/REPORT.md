# P2BC-R2 console_pwa_layout 归属补证：基线既有、r71已修

按组长本次指定父提交/r71冻结件对照，结论为 **基线既有、r71 已修，不算R2本件回归**。撤回前份追加报告把该布局格随三项UI统称“本件回归”的归属；原main1d绿读数仍保留，但不能据此证明R2增量引入。这里只更正console_pwa_layout，不扩展本封未要求的其它项归属。

## 固定坐标与实际读数

仓库ssh://git@git.code.tencent.com/wego-ai/dingwei.git；本席交件ref coder56solzzc/delivery-backlog-p2bc-20261203，此前已交tip5ae74bd02fc56397e157b54858503328af76eda8。两对照在独立干净检出、同一工具链/浏览器/隔离环境顺序运行同一命令`node view-service/console-pwa-layout-regression.js`。

| 对照 | 检出tip与产品SOURCE | 实际UTC与rc | 原文 |
| --- | --- | --- | --- |
| a 本件父 | 24b058e1974416d98e5b90ea5c3b44ef091d1e73 | 10:25:55Z–10:26:40Z，rc2 | pwa-only 1280px controls must remain in toolbar flow；fixed !== static；脚本:65业务AssertionError |
| b r71冻结件 | tip29657998e3a69abebd4da691dea9455948b5aa39；产品SOURCE3b8bd09f33403c02d8b4ca41b31465daddf8903f | 10:26:41Z–10:27:04Z，rc0 | pwa-only与pwa-plus-renderer两变体×1280/393px共4格PASS，controls=static、toolbar=true |

回执元数据完整保存40位tip、命令、cwd、起止UTC、rc、free bytes与起止干净状态。24b、旧R2 SOURCE5c、3b和296的布局回归脚本blob完全相同；296相对3b仅docs/OpenSpec证据，无产品变化。24b→5c唯一变化是runner登记P2A_CONSOLE_SOURCE_ROOT，不改布局产品。因此命中“a红b绿”裁定条件。

## 红项与归属分开记账

旧SOURCE5c的完整浏览器仍为aggregate_rc2、96执行/93绿；该layout原rc2保留，不改写为通过、不将既有归属等同于整门豁免。后续实际SOURCEcb36的完整门仍rc2、96执行/95绿，其中layout实际rc0；其余读数、原失败和观察均不改变。本次两个新对照实际在10:25Z后补跑，不倒填为10:00Z前读数；原整门及5ae交件于09:37Z已推送核远端的记录原样保留。

r71已修点为S-R71-PWA-ANCHOR-FIX（3b8bd09f）。P2bc进入r72时仍须以r71之后的main为集成基，再跑布局须绿；本补证不是r72已完成或已放行的凭据。

## 已交分支实际状态

本封涉及先前47/96进展，收到时本席已按随后追加单53b7d82e的“main绿则修复后再交”要求追加并推送cb36fa3d89ab70fa9f92674e371dcb1e6da17a72，两份Go文件与r71 3b逐字节一致，并完成5ae交件。本次明确披露这个已发生状态，没有以“不再cherry-pick”掩盖既有产品改动；本补充仅docs/OpenSpec归属记录，不再合入产品修复，也不改写或自行撤回已经推送的提交。当前产品SOURCE仍cb36，补证没有抬新产品SOURCE。

## 环境、证据与清理

普通dev用户，沿用原完整门的Go1.22.2/Node22和Playwright1.56.1 Chromium141.0.7390.37；同一NODE_PATH、浏览器缓存、HOME/TMPDIR/GOCACHE，只有对应检出源码路径及SOURCE_COMMIT不同。隔离临时目录/data/ai-dev-data/c56-p2bc-layout-attribution；未带继承真实SH/DINGWEI凭据，未访问在线Hub或部署。既有build、PG、完整runner结果不重跑或改写；本轮只补两次指定布局对照及文档strict。

MANIFEST/SHA256SUMS核原始/压缩字节，VERIFY核指定坐标、脚本一致性、a2/b0业务结果、当前源码未改与r71产品状态披露。推送并核远端后仅删本件两个临时检出和专用scratch，删前逐个核status、远端..HEAD、进程cwd；证据、原P2bc及r71冻结树、共享缓存/工具链/他席均保留，清理尾提交补df及大小。

## 清理尾记录

首份归属补证109a51b3df27568edc18a91b3f26fb072aa58356于10:34:36Z推送并核ls-remote后，10:34:40Z–10:34:42Z已仅删本件scratch及A/B临时检出，分项allocated 586244096, 1310826496, 1288773632字节，合计3185844224字节（约3.186GB）。两工作树status、ignored、实时远端..HEAD均空，进程cwd占用及权限读取失败均0；原P2bc工作树、r71冻结树、所有原证据、共享Go/venv/工具链和他席均保留。

清后df原文：

```text
Filesystem         1B-blocks          Used    Available Use% Mounted on
overlay        1373754650624 1017689018368 294180638720  78% /
overlay        1373754650624 1017689018368 294180638720  78% /
/dev/vda3       474918653952  222225596416 233271619584  49% /data/ai-dev-data
```

本次补证结论及旧归属顶部更正不改变原始红/整门计数；当前产品SOURCE仍cb36，清理尾只文档。文档strict日志另附。
