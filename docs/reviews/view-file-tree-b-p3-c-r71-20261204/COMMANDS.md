# P3-c r71-main 续跑命令

SOURCE `9d8c57c66e0fc2320881f75e59dfa50f59ea88e4`，在干净 detached worktree `/home/is3/work/k31-p3-c-gates` 执行；main 对照在 `/home/is3/work/k31-main-c3423`，锚定 `c3423c47eb96ea5a8cce83d4105c3cddf7793b6c`。未连接现网、未执行部署。

```bash
# 标准门（原始日志 raw/build/；rc0）
PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH scripts/run-build-tests.sh

# 指定 helper 模块 candidate/main 各三次，记录 raw/targeted/results.tsv。
/opt/dingwei/sessionhelper-venv/bin/python3 scripts/test-helper-suite.py \
  --driver codex --pattern test_guide_staging.py
/opt/dingwei/sessionhelper-venv/bin/python3 scripts/test-helper-suite.py \
  --driver claude --pattern test_dispatch_lifecycle.py
/opt/dingwei/sessionhelper-venv/bin/python3 scripts/test-helper-suite.py \
  --driver codex --pattern test_update_release_core.py

# 六包 PG strict；使用本任务私有临时 PG，短真实 TMPDIR，-p=1，剥离继承环境。
HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 \
  go test -json -count=1 -p=1 -timeout=90m \
  ./internal/repotree ./internal/store ./internal/store/migrate \
  ./internal/specread ./internal/m8 ./cmd/workpulse

# 首轮 m8 唯一 40P01 的精确 candidate/main 各三次及 m8 整包复跑见 raw/pg/。
HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 \
  go test -json -count=1 -p=1 -timeout=60m ./internal/m8

OPENSPEC_TELEMETRY=0 \
  /home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec \
  validate --all --strict --no-interactive

export NODE_PATH=/tmp/k31-playwright/node_modules
export PW_CHANNEL=chrome
export PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh
python3 tools/run-browser-regressions.py --receipt /path/to/full-runner.receipt
# 七个非零套件的 main 直接对照由 raw/browser/compare_main.py 逐项执行。

# 固定 flood 顺序与阈值见 raw/flood/PLAN.md；实际驱动 raw/flood/run-fixed-pairs.sh。
RENDERER_OVERRIDE=/path/to/main-renderer.html STRESS_READINGS=/path/to/main-1.readings.json \
  node view-service/renderer-flood-stress-regression.js
RENDERER_OVERRIDE=/path/to/candidate-renderer.html STRESS_READINGS=/path/to/candidate-1.readings.json \
  node view-service/renderer-flood-stress-regression.js
# 固定顺序 main-1 → candidate-1 → main-2 → candidate-2 → main-3 → candidate-3；不挑轮。
```

浏览器环境：Playwright 1.45.3；`PW_CHANNEL=chrome`；WebKit 使用已记录的本地 wrapper。每扇大门前 df 原文见 `raw/df-before-*.txt`。
