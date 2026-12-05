# 复算（隔离环境）

从私有Git完整克隆并checkout报告SOURCE，核HEAD和干净树。先df，使用官方Go1.22.2和已锁依赖Python；所有门用独立临时HOME/WP_DB_PATH/WP_ADDR/WP_INTERNAL_ADDR/短TMPDIR，剥继承SH_*、DINGWEI_*及生产凭据，PG严格只走本机临时实例。

- SOURCE_COMMIT=SOURCE SOURCE=SOURCE bash scripts/run-build-tests.sh（完整双profile，不能仅挑helper方法）。
- go test ./internal/m8 ./internal/store ./cmd/workpulse -count=1 -timeout=45m -json（HUB_TEST_PG_STRICT=1；原命令与隔离参数在各START.json）。
- go test ./internal/version -run TestExternalHelperPathsAndLockRemainBounded -count=1 -v，独立审计只加三路径，待真实独立复核后补旁注。
- openspec validate --all --strict --no-interactive。
- canonical结束、工作树干净后，node view-service/inbox-lag-regression.js 与 --webkit；Console receiver-backlog同样双引擎；node view-service/renderer-delivery-status-regression.js。使用真实Playwright浏览器，WebKit依赖缺失不得冒充绿。
- 原基线业务红在evidence/gates/baseline-helper（b411016d）：两提前返回、四未知写入与只读投影；新增两个独立边界反例deadline-gap-baseline和active-cache-baseline原rc1保留。最终撤修9＋14业务红分别在MUTATIONS-FINAL5.json、final5-p2bc-new-source/verified-mutations/RESULTS.json。
- 复跑撤修请创建独立私有worktree；使用所附final5脚本，按自己的工作树替换唯一root路径和本机工具链/依赖路径。每刀INPUT.diff应恰为一个产品文件，逐刀恢复后再下一刀，不能用编译/依赖失败充数。脚本assertion来自原始业务输出；原失败全部保留。

START.json/RUN.json记录命令、源码、时刻、df和脏树状态；INPUT.diff为空才是完整门。rc0只代表该行命令真实结果，不代表独立验收。receipt-*五行同时要求外层干净树检查通过；此前wrapper失败的RUN记录raw_process_rc=0及status_after非空，应按外层rc1看，不可冒称全门通过。canonical的.esc.err为夹具短暂输出，最终由夹具清理；未删任何在线/其它席位文件。

SHA256SUMS相对本目录，排除自身。交件时另以Git blob读取每项核SHA，不依赖工作树文件内容相同的假设。
