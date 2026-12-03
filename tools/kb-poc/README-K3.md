# K3 隔离只读演示

范围：只新增，不接现网 Console、PWA、Hub、helper，不部署。K2 原契约不改；Source/fetch 无须绑定发现它的查询（复核 d47646ca 重判），仍绑定主体、权限域与代际。

## 固定输入

`internal/kbpocdemo/fixtures/` 三份 JSON 在 **b6bbf7f813b97eb09dcbd5f7a56328d701789548** 先冻结，此提交尚无 K3 查询实现。`corpus.json` 是完整的合成资料，`pins.json` 是四个真实 Git commit，`answers.json` 是20题及期望 ref/commit/path/chunk。运行时用固定日期、作者、Git plumbing 重建对象并核全部 pins，不读真实仓库正文、用户 HOME 或网络。测试不按结果改题。

alpha 可读普通合成资料，beta 额外可读合成私有 canary；两者只在可信启动时 Bind。首页允许选择这两个**测试身份**，不代表真实认证、NP/SP3 绑定或生产权限界面。随机 URL 仅指向预绑定 context，查询参数不能自报身份。

## 启动

使用普通 UID、Go1.22.2。以下新建的 task_root 必须位于 /tmp 且不使用在线实例路径。源码与依赖先由独立准备步骤取得，运行期没有 fetch；不要继承 SH_*、DINGWEI_* 或生产连接参数。

```sh
task_root=$(mktemp -d /tmp/kb3-manual-XXXXXX)
mkdir -m 700 "$task_root/home" "$task_root/tmp" "$task_root/sandbox"
env -i PATH=/tmp/coder-r63-official-toolchain-cache/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin:/usr/bin:/bin \
  HOME="$task_root/home" TMPDIR="$task_root/tmp" \
  WP_DB_PATH="$task_root/unused.db" WP_ADDR=127.0.0.1:0 WP_INTERNAL_ADDR=127.0.0.1:0 \
  GOTOOLCHAIN=local GOCACHE=/home/dev/.cache/go-build GOMODCACHE=/home/dev/go/pkg/mod GOPATH=/home/dev/go \
  go run ./tools/kb-poc/k3-demo --sandbox "$task_root/sandbox"
```

stdout 首行 JSON 给回环 URL；浏览器访问首页后选 alpha 或 beta。命令没有外部监听地址选项。停止用 Ctrl-C；确认本次进程退出后清理本次 task_root，切勿清理其它席位目录。已存在非空 sandbox 直接拒绝；不会把失败启动当覆盖索引的许可。

页面仅服务端 HTML；GET 查询/详情与 HEAD，其他方法405。GET 只产生 K2 必要审计元数据，不写源资料；HEAD 不检索也不写审计。所有响应 no-store，无 JS/SW/浏览器存储写入。内容用 html/template 转义，不把 Markdown 中 HTML 渲染成可执行 DOM。跨 ref 保留不可变四元组，原查询作为子串，不做关键词改写、向量或语义检索。

## 门与专项

在上述同等隔离环境下执行：

```sh
go test -count=1 -v ./internal/kbpoc ./internal/kbpocdemo
go test -race -count=1 ./internal/kbpocdemo
python3 tools/kb-poc/run-k3-browser.py --out /tmp/your-private-k3-browser
python3 tools/kb-poc/test-k3-mutations.py --out /tmp/your-private-k3-cuts
./scripts/run-build-tests.sh
OPENSPEC_TELEMETRY=0 /tmp/coder56solzzc-openspec-1.16.0/node_modules/.bin/openspec validate --all --strict
```

本机浏览器环境使用既有 Playwright，`NODE_PATH=/tmp/coder-view-idle-h2-tls/node_modules`、`PLAYWRIGHT_BROWSERS_PATH=/home/dev/.cache/ms-playwright`；WebKit 26.6 使用既有包装器 `PW_WEBKIT_EXECUTABLE=/tmp/coder-view-idle-h2-tls/webkit266-tls-run.sh` 和 `GIO_EXTRA_MODULES=/tmp/coder-view-idle-h2-tls/gio`。异机应替换为审核过的本机路径，缺依赖如实报，不安装系统包。

只新增要求优先于修改旧全量 runner 的登记惯例，因此新专项在 **run-k3-browser.py 的 SUITES** 显式登记 Chromium/WebKit，两条必跑。旧 tools/run-browser-regressions.py 不改。浏览器测试启动真实 K3 服务器和真实 K2/K1，不 mock 搜索结果；三刀用 Go overlay 编译隔离测试二进制，不改工作树。该二进制不是发版制品。

无 DSN 的 focused 运行，`TestK2AuditDedicatedPostgres` 按原代码具名 SKIP；若需要完整 K2 PG 复跑，复用 README-K2 的 run-k2-pg.py，专用临时库及合成角色，DSN 不出私有临时根。K3 本身不新增数据库。

## 证据与边界

报告和逐轮原始日志见 `docs/reviews/kb-poc-k3-20261202/REPORT.md`。Top5 的正例分母18，2道排除负例另列；四个自然改写漏召回仍计入失败样本，不能靠把分母换成14宣称100%。只度量固定合成资料，无真实中文质量、真实认证、生产接线、浏览器磁盘取证或语义检索结论。独立复核另派，不自验收。
