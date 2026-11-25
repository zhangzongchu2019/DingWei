# 回放入口

仓库工蜂wego-ai/dingwei；源码锚21952da1ea9401c0ff8697dda4a2870953170fe9，交件docs尾不作SOURCE_COMMIT。先fetch交件分支，并按INHERITED-EVIDENCE-REFS.json fetch旧清账的5条独立证据ref；另fetch review/togpt60lunazzc/feishu-addr-a-review-20261125（固定c773a5fa）。固定坐标须能git cat-file，不能用聊天源码补传。

在交件检出根运行VERIFY.py（只核证据、范围与SHA）及CHECK_COORDS.py（实际调用原check_coords并核继承任务来源）。VERIFY可选 --artifacts <四件本机目录>，从字节独立核SHA；二进制未随Git/对象存储上传。

实跑门见evidence/*-ENV.json与*.json的完整命令。必须用普通UID1001、白名单env（剥继承SH_*/DINGWEI_*）、隔离HOME、lock venv、TMPDIR=/tmp、TZ=UTC、PG strict1/skip_ok0；Go9门显式DW_DESKTOP_INTEGRATION_PYTHON=lock venv python，以运行真实跨运行时用例。Go9为派单八包加internal/version；helper完整canonical为scripts/run-build-tests.sh，不是只跑Go包。

浏览器必须原字节python3 tools/run-browser-regressions.py --receipt <path>，不传选格。原生正式口径包括所有68套及注册WebKit腿；本席Chromium141.0.7390.37、真WebKit26.6（引擎/用户态库wrapper证据）。NODE_PATH选本地具有相同双引擎的Playwright安装，若用本席用户态WebKit库wrapper须按机器路径改写；不能悄悄把webkit转Chromium。额外“所有chromium也强转webkit”的兼容诊断非原生登记契约，候选/434均全跑68，逐格rc相同，原文分列；它不能冒充原生套件全绿。

官方构建需单独干净检出SOURCE21952；不要在交件docs尾用SOURCE21952构建（build.sh会拒锚不一致）。先readlink -f核官方golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin/go，并核TOOLCHAIN.txt里的go/compile/link/asm SHA；不得以Ubuntu包同版本字符串替代。PATH前置该官方bin，GOTOOLCHAIN=local，以SOURCE_COMMIT=21952... sh build.sh <仓外目录>执行完整脚本。另一个worktree避免并行canonical短暂.esc.err污染清洁检查。用普通本机运行用户执行产物workpulse version（该子命令在配置/服务启动前退出，不触现网），必须输出报告的版本与SOURCE。不得手写go build冒充四件。

升级探针仅使用实际434与21952迁移引擎、临时SQLite/history/PG；不是现网库副本。probe/migration-main.go.txt与migration-test.go.txt是实际使用的review-only fixture；overlay仅替换旧docs/reviews/r64b-integration-20261124/probe两文件，不覆盖产品。先把这两份原样fixture复制到本机临时*.go，再按evidence/migration-overlay.json与migration.json将绝对检出/证据路径换成本机路径，GOFLAGS=-overlay=<新overlay>，显式R64C_BASELINE_WS、R64C_CANDIDATE_WS、R64C_MIGRATION_EVIDENCE；执行其记录的go test。R64B_PROBE_DSN只在子进程环境传递，日志不得含其值。判定83/2/23、三库version/digest/applied_at原行不变、PG Applied为空、三canary保留；repeat再次同判。

版本4刀用独立测试检出执行python3 probe/version-knives.py <隔离源码检出> <白名单ENV.json> <证据输出目录>，每刀结束finally恢复文件；禁止对在线helper目录运行。额外真实MCP负测执行python3 probe/mcp-negative.py <隔离源码检出> <候选检出> <白名单ENV.json> <证据输出目录>；改前/改后focused命令与lockPython见mcp-before/after.json。负测源码只走Git。本席原始日志大件gzip不截断，.log实际force入库，SHA覆盖压缩文件。

R64C-O1：禁止从r64c树生产/冻结helper包（.45代码会被根版本标为.46）；3包装脚本未作发版入口，既有隔离fixture单元/负测保留。下次携带helper发版恢复同号时解除。真实飞书/预发现网与真实服务账户验收仅由组长授权窗口执行，本席没有部署/重启/推main。
