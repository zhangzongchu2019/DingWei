# P2d-c 复现命令

所有命令在分支 `k31t2075/delivery-backlog-p2d-20261204` 的产品 SOURCE `d824ae508d994c64fd17cd45d7f2ce8ef27c2fc0` 执行。未连接现网、未部署、未并 main。

## 定向与兼容

```bash
go test ./internal/m8 -run 'TestP2D|TestDeliveryWithdraw' -count=1
PYTHONPATH="$PWD/tools/sessionhelper" /opt/dingwei/sessionhelper-venv/bin/python \
  -m unittest discover -s tools/sessionhelper/tests -p 'test_delivery_status.py'
PYTHONPATH="$PWD/tools/sessionhelper" /opt/dingwei/sessionhelper-venv/bin/python \
  -m unittest discover -s tools/sessionhelper/tests -p 'test_delivery_withdraw.py'
```

## build 与 OpenSpec

```bash
df -h / /tmp /data
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
  HOME=/home/is3 TMPDIR=/tmp GOPATH=/home/is3/go \
  GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build \
  scripts/run-build-tests.sh
/home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec validate --all --strict
```

## PG strict

每个包分别执行，包名为 `./internal/store`、`./internal/m8`、`./internal/datad`、`./cmd/workpulse`：

```bash
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/bin:/bin \
  HOME=/home/is3 TMPDIR=/tmp HUB_TEST_PG_STRICT=1 \
  HUB_TEST_PG_SKIP_OK=0 HUB_TEST_PG_EMBEDDED=1 \
  GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod \
  GOCACHE=/home/is3/.cache/go-build \
  go test -json -p 1 -timeout 30m -count=1 PACKAGE
```

`cmd/workpulse` 另显式设置 `DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python`；这是该真实本地 MCP 进程的既有必填输入，不继承宿主 DW_* 环境。

原始 JSON、stderr、rc 与机器汇总均在 `evidence/gates/`；未把日志里的 PASS 文本当成 rc 的替代。

## 浏览器

```bash
export NODE_PATH=/tmp/k31-playwright/node_modules
export PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright
node view-service/renderer-delivery-withdraw-regression.js
node view-service/renderer-delivery-withdraw-regression.js --webkit
node view-service/console-receiver-backlog-regression.js
node view-service/console-receiver-backlog-regression.js --webkit
python3 tools/run-browser-regressions.py --selftest-env-coverage
python3 tools/run-browser-regressions.py --selftest-pwa-engine-routing
python3 tools/run-browser-regressions.py --receipt RECEIPT_PATH
```

WebKit 缺宿主库，原文保留并标 ENV NOT_RUN；未安装 root 依赖。canonical runner 因此 rc3。

诊断续跑（不替代 canonical，不宣称双引擎 PASS）：

```bash
python3 docs/reviews/delivery-backlog-p2d-c-20261205/evidence/browser/run_all_after_webkit_preflight.py   --receipt docs/reviews/delivery-backlog-p2d-c-20261205/evidence/browser/full-diagnostic.receipt
```

该包装器只对显式 `--webkit` 套件加 20 秒环境保护，防止既有夹具在启动失败后由本地 server 保持存活；Chromium 不缩短业务等待。前片干净 `c1b190ed` 用同一包装器跑 96 套对照，`compare_receipts.py` 生成共同套件逐项比较。`console_specs_browser` 的唯一码变化另以候选 3 次、基线 1 次独立复跑归属。

基线既有 `delivery-ack-v2-browser-regression.js` 红，以 c1b190ed 干净 detached 工作树同环境对照，候选与基线原文都保留。

## 撤修刀

浏览器 fixture 自带 `--mutate=state|unknown|terminal|stale`，直接运行即得业务红。Go／CLI 刀在 SOURCE 的独立 detached 工作树执行；路径记录于 `evidence/mutations/worktree.path`，每案保存 diff、原始 log 与 rc。编译错的首个公共原因试验不计入结果，最终有效刀见 `results.json`。
