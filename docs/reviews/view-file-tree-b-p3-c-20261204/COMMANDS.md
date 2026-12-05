# P3-c 复算命令

最终 SOURCE `d4c2bd630f9ac8e24cab411cd9c494cf949a4cb3`。所有门从干净 detached worktree 执行，不连接现网。

```bash
# 最终标准 build；本件实际 rc1，不能作为 PASS 命令示例省略结果。
PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH scripts/run-build-tests.sh

# main guide 对照（在 1d5941bc 的干净 worktree）。
/opt/dingwei/sessionhelper-venv/bin/python3 \
  scripts/test-helper-suite.py --driver codex --pattern test_guide_staging.py

# 六包 strict 实际在 d7d92eb68 跑；d4c2 相对它只有独立 JS 测试锚点变化，*.go 零差。
PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH \
HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 \
  go test -v -count=1 -p=2 -timeout=60m \
  ./internal/repotree ./internal/store ./internal/store/migrate \
  ./internal/specread ./internal/m8 ./cmd/workpulse

OPENSPEC_TELEMETRY=0 \
  /home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec \
  validate --all --strict --no-interactive

export NODE_PATH=/tmp/k31-playwright/node_modules
export PW_CHANNEL=chrome
export PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh
python3 tools/run-browser-regressions.py --receipt /tmp/p3-c-final.receipt

# M-I2 修复后的独立复算。
node view-service/renderer-markdown-injection-regression.js
```

flood 严格按 `raw/flood/PLAN.md`，以 main `1d5941bc` 的 renderer 和候选 renderer 交替三轮；每轮仅设置 `RENDERER_OVERRIDE` 与 `STRESS_READINGS`，不改默认工作量或阈值：

```bash
RENDERER_OVERRIDE=/path/to/main-renderer.html \
STRESS_READINGS=/path/to/main-1.json \
  node view-service/renderer-flood-stress-regression.js
RENDERER_OVERRIDE=/path/to/candidate-renderer.html \
STRESS_READINGS=/path/to/candidate-1.json \
  node view-service/renderer-flood-stress-regression.js
# 然后依次 main-2 → candidate-2 → main-3 → candidate-3。
```
