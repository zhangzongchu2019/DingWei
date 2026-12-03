# P2 gate commands

Product and test SOURCE: `194aaf634dbe133ba22ce7722d8c6799000212a4` (implementation `78aa121bc21ded7ec6495a7a73217b3ff000d68e`, followed only by test completion).

```bash
go test -run '^$' ./...
go vet ./internal/repotree
go test -race -count=1 -timeout=60m ./internal/repotree

PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH \
HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 \
  go test -v -count=1 -p=2 -timeout=60m \
  ./internal/repotree ./internal/store ./internal/store/migrate \
  ./internal/specread ./internal/m8 ./cmd/workpulse

PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH scripts/run-build-tests.sh

NODE_PATH=/tmp/k31-playwright/node_modules \
  node view-service/repo-tree-panel-regression.js
NODE_PATH=/tmp/k31-playwright/node_modules \
  node view-service/repo-tree-preview-regression.js
NODE_PATH=/tmp/k31-playwright/node_modules \
  node view-service/repo-tree-preview-regression.js --webkit

OPENSPEC_TELEMETRY=0 \
  /home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec \
  validate --all --strict --no-interactive
```

Browser knives: `--knife=danger-scheme`, `closed-set-image`, `script-execution`, `html-escape`, `pixel-budget`, `byte-budget`, `count-budget`, `duplicate-image`, `image-concurrency`, and `late-response`. Every knife must exit nonzero on its named business assertion; unmodified Chromium must pass before and after the set.

Backend knives: image dimension, animation data, preview closure, service authorization, NUL classification, and preview size. Sources were changed only in detached scratch worktrees (`/tmp/k31-p2-knives-78aa` and `/tmp/k31-p2-knives-auth`), never in the implementation worktree. Each mutation patch, business-red log and rc is preserved; restored source was rerun green.

Verify evidence from this directory with `sha256sum -c --strict SHA256SUMS`.
