# Commands

All product-gate logs under `raw/checkpoint/` were anchored to SOURCE `5435ecb0bce28b87de3e7a20003fe54fbd139eb5`; later commits changed only `tasks.md` and this evidence directory.

```bash
PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH scripts/run-build-tests.sh

go test -v -count=1 -p=2 -timeout=60m \
  ./internal/repotree ./internal/store ./internal/store/migrate \
  ./internal/specread ./internal/m8 ./cmd/workpulse
# Environment: HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0
# DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3

go test -run '^$' ./...
go test -race -count=1 ./internal/repotree
go vet ./internal/repotree ./cmd/repotree-sync
```

The exact environment-stripping PG runner and mutation runner are preserved in `raw/checkpoint/commands/`. The complete Codex scratch control invoked the standard helper runner's `run_profile(root, 'codex', files)` in a detached tree where only `test_guide_staging.py` came from qwen `0b67f7d1`; its runner and diff are in `raw/ruling-supplement/def-guide/`.

```bash
# Existing Playwright 1.45.3; no package upgrade, no root dependency installation.
/tmp/k31-playwright/node_modules/.bin/playwright install webkit chromium

NODE_PATH=/tmp/k31-playwright/node_modules \
  node view-service/repo-tree-panel-regression.js

NODE_PATH=/tmp/k31-playwright/node_modules \
  node view-service/repo-tree-panel-regression.js --webkit

PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH \
NODE_PATH=/tmp/k31-playwright/node_modules \
  python3 tools/run-browser-regressions.py --receipt full-browser-after-install.receipt

# Local pinned OpenSpec, not a global install.
npm install --prefix /home/is3/tools/openspec-1.16.0 \
  --no-save --no-package-lock @fission-ai/openspec@1.16.0
OPENSPEC_TELEMETRY=0 \
  /home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec \
  validate --all --strict --no-interactive
```

Verify this evidence directory from its own directory:

```bash
sha256sum -c --strict SHA256SUMS
```
