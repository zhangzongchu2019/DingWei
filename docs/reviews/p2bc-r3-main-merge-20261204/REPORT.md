# P2BC-R3 追加合并 r71 结项 main

仓库 wego-ai/dingwei；分支 coder56solzzc/delivery-backlog-p2bc-20261203。新 SOURCE 36ec8c3a6dd2fddcb7becc3a53b1b6491259f2db，tree 4b481198741db99fbbed0fc2628209a22f57c7a5；双亲为 3b618c597e8667b8867aa604ea3f42d670fd9d61 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。按组长㊿-补257只追加 merge c3423c47eb96ea5a8cce83d4105c3cddf7793b6c，未改写已推历史；merge-tree 预检与实际 tree 一致，无冲突。SOURCE 之后仅文档/证据。

## 范围与原交件

相对第一父提交实际 Go 增量仅 internal/m8 的联系人文案/断言与 internal/version 版本同步。原R3四个F4测试文件Git blob逐个相等，原业务断言与保护不改；F6历史证据固定坐标沿用 docs/reviews/helper-progress-close-r3-20261204/REPORT.md。旧报告关于“本轮无main合并”描述的是a8b0f376原轮，不用于冒称当前产品锚仍cb36。新的当前门以本报告SOURCE为准。

lite 分支已在 baa4ec3f24bc4fd14bc0ae03e39748b7bf9ad806 追加合入同一main，现tip8afe20e29bc84d5b4909410e9b1005900a770a9a已含目标main，工作区clean，远端核验一致；不制造重复merge。L03 SOURCE6a28dbda97cf34c3a2333f0e03be37775c4452d9及其完整门已在merge之后，见该分支 docs/reviews/lite-helper-l03-20261204/REPORT.md。本次不重跑已完成且未变的L03门；原race aggregate1与O-LITE-L03-SELFUPDATE-HEALTH-10S归属未定等限制保持，不报PASS。

原R3三前提撤修刀与合法null反例证据仍固定在a8b0f376原检查点；四测试blob相等。本次只追加已复核main，不新增保护或修改断言，因此不重跑相同撤修刀。

## 本轮原文门

| 运行 | native rc |
| --- | --- |
| ['bash', 'scripts/run-build-tests.sh'] | 0 |
| ['go', 'test', '-json', '-count=1', '-p=1', '-timeout=30m', './internal/m8', './internal/version'] | 0 |
| ['node', 'view-service/feishu-contact-regression.js'] | 0 |
| ['node', 'view-service/feishu-contact-regression.js'] | 0 |
| ['node', 'view-service/console-feishu-contacts-panel-regression.js'] | 0 |
| ['node', 'view-service/console-feishu-contacts-panel-regression.js'] | 0 |
| ['node', 'view-service/inbox-lag-regression.js'] | 0 |
| ['node', 'view-service/inbox-lag-regression.js'] | 0 |
| ['/tmp/coder56solzzc-openspec-1.16.0/node_modules/.bin/openspec', 'validate', '--all', '--strict', '--no-interactive'] | 0 |
| ['node', 'view-service/inbox-lag-regression.js', '--webkit'] | 0 |

本轮 m8 顶层1134 PASS、含子项1956 PASS，skip24（其中顶层9）；version顶层7 PASS、skip0；两包native rc0。canonical双profile各1504项/109文件rc0，后续27 Python/2 shell均0。strict92 passed/0 failed。明确--webkit的inbox为28检查、1280/390双视口PASS。

Go为PG strict、完整包无用例筛选、count1/p1；逐包最终事件见go-package-summary.json，skip不计pass。构建门实际双profile结果见canonical-profile-summary.json；全部原始输出、命令、UTC与df随证据。

浏览器审计：第一组命令传BROWSER变量，但旧脚本不消费该变量：feishu-contact与panel各命令内部都跑C/W，inbox默认只跑Chromium。因此相应两次不是两个独立引擎配置；实际执行范围依据命令和原始PASS行，另以明确--webkit补跑inbox。重复原始运行全部保留，未声称全量96套。

全量浏览器96套本轮NOT_RUN；R3原SOURCE无筛选96/96 aggregate0原证据保留，不能直接改称新merge SOURCE全门通过。Go变化未触及F4/renderer；本轮按追加合并令补相关Go整包、canonical及受影响联系人/原F4定向双引擎。未加产品修改、未安装系统或运行时依赖、未跑build.sh发布、未部署、未推main。

## 隔离与证据

普通uid1001执行；沿用既有锁定Python/Go/Node/WebKit wrapper，不继承SH/DINGWEI生产变量，HOME/GOCACHE为本件/data scratch，TMPDIR为真实短/tmp目录；PG为本件临时PG，不连接生产库。env.json仅私有本地、不入Git。VERIFY.py校验无损gzip原文/存储双SHA、SHA256SUMS、合并双亲/树与F4四blob不变。结论仍交独立复核，不自验收。

首次推送并ls-remote核后，只删除本件scratch并追加清理证据；在办/冻结/证据/共享缓存/工具链/他席件保留。

## 推送后收口

检查点57e7bd1cbe53d0ba9f5d3aa12a7e07becfe2f217已push并ls-remote一致后，仅删除本件S/T合计661673890字节。无进程cwd/argv占用、无遗留Git检出；本片W+S+T表观占用1958996529→1297322639字节，非全席总量。所有证据/在办与冻结件/共享缓存/工具链/他席件保留。

```text
Filesystem         1B-blocks          Used    Available Use% Mounted on
overlay        1373754650624 1032357634048 279512023040  79% /
overlay        1373754650624 1032357634048 279512023040  79% /
/dev/vda3       474918653952  223712698368 231784517632  50% /data/ai-dev-data
```
