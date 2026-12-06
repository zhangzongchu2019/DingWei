# 上下文

产品分支coder56solzzc/delivery-backlog-p2bc-20261203，旧检查点5719f3bc、旧产品7854288c；main1d5941bc的漏收口已静态核实。测试先行提交4dfa23ade1e42aa6dc0315ea275ce87d27e1c338，尚未运行/实现，不作完成候选。路径与隔离环境见本change的specs上下文及P2bc/context.md。

不改冻结P2a、r71或任何发布件；当前仅本席单执行者，仍在P2bc收口前完成此扩围。实际门日志/SHA交件时进Git，运行进程与凭据目录不入仓。

2026-12-04 P2BC-R2：固定SOURCE 5c1c9cc6b69fc14fa307ec290664842548d93898，只补tools/run-browser-regressions.py的P2A_CONSOLE_SOURCE_ROOT环境登记（同14f0b103）。实际完整门、原失败、count3诊断、工具版本和隔离边界见docs/reviews/helper-progress-close-r2-20261204；未改Go/SQL/helper/View产品字节，PG沿用旧51ef作者及a1a746d7独立证据，不称新SOURCE实跑。完整browser未通过（93/96、rc2），不得把相关双引擎绿代替全门。临时运行目录为本席/data专用scratch，按组长要求交件核远端后删除，运行态/env不进Git。

2026-12-04 P2BC-R3 SOURCE a8b0f376dbe3eb348a614de17910726328bc8671，四测试文件/无产品改动；完整门/撤修/F6固定证据见docs/reviews/helper-progress-close-r3-20261204/REPORT.md。沿用既有Node/Playwright/WebKit wrapper及锁定Python，不安装依赖；TMPDIR为真实私有/tmp/c56r3，GOCACHE/HOME仅本件/data scratch，push核验后删除。

2026-12-04 当前追加合并SOURCE 36ec8c3a6dd2fddcb7becc3a53b1b6491259f2db，main c3423c47已入祖先；原R3/F6历史原文保留，新门与隔离证据见docs/reviews/p2bc-r3-main-merge-20261204/REPORT.md。lite同main早已由baa4合入，不重复。
