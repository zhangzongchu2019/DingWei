# P2-R2 reproduction commands

Fixed product/test SOURCE: `e4f4ea97e5cb57fab39d140e837cd82e1646f682`; baseline `381493deda68599919726211dc1aa722a95848bb`. Run from the repository root. This handoff is not self-acceptance.

```bash
# Standard helper/build gate and six complete PG-strict packages.
PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH scripts/run-build-tests.sh
PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH \
HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 \
  go test -v -count=1 -p=2 -timeout=60m \
  ./internal/repotree ./internal/store ./internal/store/migrate \
  ./internal/specread ./internal/m8 ./cmd/workpulse

OPENSPEC_TELEMETRY=0 \
  /home/is3/tools/openspec-1.16.0/node_modules/.bin/openspec \
  validate --all --strict --no-interactive

# Local pinned Playwright 1.45.3; no package upgrade and no root install-deps.
export NODE_PATH=/tmp/k31-playwright/node_modules
PW_CHANNEL=chrome node view-service/repo-tree-panel-regression.js
PW_CHANNEL=chrome node view-service/repo-tree-preview-regression.js
PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh \
  node view-service/repo-tree-panel-regression.js --webkit
PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh \
  node view-service/repo-tree-preview-regression.js --webkit

node view-service/console-pwa-real-console-regression.js --chromium
PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh \
  node view-service/console-pwa-real-console-regression.js --webkit
node view-service/console-pwa-regression.js --chromium
PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh \
  node view-service/console-pwa-regression.js --webkit

# The reviewer's original 2-second, five-close/reopen fixture, copied verbatim.
PW_CHANNEL=chrome node docs/reviews/view-file-tree-b-p2-r2-20261203/raw/cross-instance-concurrency.js
PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh \
  node docs/reviews/view-file-tree-b-p2-r2-20261203/raw/cross-instance-concurrency.js --webkit

# Pixel-frozen CLI/View gate.
PW_CHANNEL=chrome CLI_VIEW_SHOT_DIR=/tmp/k31-p2r2-cli-shots \
  node view-service/renderer-cli-view-regression.js

# Full registered browser runner; receipt is preserved beside its raw log.
NODE_PATH=/tmp/k31-playwright/node_modules \
PW_WEBKIT_EXECUTABLE=/tmp/k31-wk-libs/webkit-wrapper.sh \
  python3 tools/run-browser-regressions.py --receipt /tmp/k31-p2r2-full-browser.receipt
```

## Mutation knives

The five mutations were applied one at a time to actual product source in a detached scratch worktree based on the fixed SOURCE. They were never applied to the implementation worktree. Each `.patch`, complete raw `.log`, and numeric `.rc` is under `raw/knives/`.

| Knife | Required red assertion |
|---|---|
| `apng-actl` | `P2_ANIMATION_DOWNLOAD_ONLY` |
| `gif-frame-bounds` | `P2_REAL_FRAME_DIMENSION_BUDGET` |
| `page-concurrency` | `P2_PAGE_REAL_FETCH_CONCURRENCY_LE_2 actual=3` |
| `frame-lifecycle` | `PWA_SAFE_PREVIEW_FRAME_REMOVED_ON_CLOSE` |
| `preview-abort` (additional cancellation guard) | `P2_CLOSE_ABORTS_PENDING_PREVIEW_FETCH` |

Unmodified source passes the same backend tests and both browser engines. Browser red results are assertion failures, not launch errors or timeouts; backend red results are assertion failures, not compile failures.

Verify this evidence directory with `sha256sum -c --strict SHA256SUMS`.
