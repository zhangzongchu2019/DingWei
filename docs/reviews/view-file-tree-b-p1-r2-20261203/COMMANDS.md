# Commands

产品树：`e4f2d5def8391699c4e173e6ccb26b2acf705597`。所有日志均在 `raw/`。

```bash
PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH scripts/run-build-tests.sh

env -i HOME=/home/is3 USER=is3 LOGNAME=is3 \
  PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
  DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 \
  go test -v -count=1 -p=2 -timeout=60m \
  ./internal/repotree ./internal/store ./internal/store/migrate \
  ./internal/specread ./internal/m8 ./cmd/workpulse

go test -run '^$' ./...
go test -race -count=1 ./internal/repotree
go vet ./internal/repotree ./cmd/repotree-sync

NODE_PATH=/tmp/k31-playwright/node_modules PW_CHANNEL=chrome \
  node view-service/renderer-cli-view-regression.js
NODE_PATH=/tmp/k31-playwright/node_modules PW_CHANNEL=chrome \
  node view-service/repo-tree-panel-regression.js
NODE_PATH=/tmp/k31-playwright/node_modules \
  PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh \
  node view-service/repo-tree-panel-regression.js --webkit
```

补充 WebKit CLI 运行（不改官方套件字节，仅 preload 替换启动引擎）：

```bash
NODE_PATH=/tmp/k31-playwright/node_modules \
  NODE_OPTIONS='--require=/tmp/k31-p1-r2-evidence-work/webkit-as-chromium-preload.cjs' \
  node view-service/renderer-cli-view-regression.js
```

R1 撤修刀在 `/tmp/k31-p1-r2-knife-20261203` 独立 worktree 执行：

```bash
go test -count=1 ./internal/repotree \
  -run '^TestUnregisteredRepositoryPrecedesAuthorization$'
```

在本目录校验证据：

```bash
sha256sum -c --strict SHA256SUMS
```
