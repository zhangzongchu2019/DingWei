# 复跑命令

以下均在 SOURCE `06c121f108c7acb035701604bac4633f37243ca0` 检出执行；`$TMP` 是本件新建短真实目录，`$CACHE` 是本件 Go 缓存。

```sh
# m8 整包 PG strict
 env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
  HOME=/home/is3 GOPATH=/home/is3/go GOCACHE="$CACHE" TMPDIR="$TMP" \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 HUB_TEST_PG_EMBEDDED=1 \
  go test -json -p=1 -count=1 -timeout=40m ./internal/m8

# 完整 build 门
 env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
  HOME=/home/is3 GOPATH=/home/is3/go GOCACHE="$CACHE" TMPDIR="$TMP" \
  OPENSPEC_TELEMETRY=0 scripts/run-build-tests.sh

# OpenSpec
 env -i PATH=/usr/local/bin:/usr/bin:/bin HOME=/home/is3 OPENSPEC_TELEMETRY=0 \
  /home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec \
  validate --all --strict --no-interactive

# 两个直接相关浏览器门（第二项加 --webkit）； renderer 按报告另作基线归属
 env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin \
  HOME=/home/is3 GOPATH=/home/is3/go GOCACHE="$CACHE" TMPDIR="$TMP" \
  NODE_PATH=/tmp/k31-playwright/node_modules \
  PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright PW_CHANNEL=chrome \
  PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh \
  P2A_CONSOLE_SOURCE_ROOT="$PWD" \
  node view-service/console-receiver-backlog-regression.js
```

修前探针在 `ad42ac66d29dfe4e6cda1b218bbac47be2615026` 的独立检出放置 `probes/p2d_identity_review_probe_test.go` 为 `internal/m8/delivery_identity_regression_test.go`，以同一 PG strict 环境运行：

```sh
go test -json -p=1 -count=1 -timeout=15m ./internal/m8 \
  -run '^TestReviewP2dRebuiltIdentityCannotReadNewState$'
```

`evidence/run_mutations.py` 记录四刀的精确 SOURCE、文本锚点、测试与判定；每刀自行创建并清理独立 worktree。
