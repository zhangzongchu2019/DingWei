#!/bin/bash
ROOT=/home/is3/dw-imgslice1
goenv() {
  H=$(mktemp -d /tmp/qwb6h.XXXX); T=$(mktemp -d /tmp/qwb6t.XXXX)
  env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME="$H" TMPDIR="$T" WP_DB_PATH="$H/main.db" WP_ADDR=127.0.0.1:0 WP_INTERNAL_ADDR=127.0.0.1:0 GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 PYTHONPATH="$ROOT/tools/sessionhelper:$ROOT/tools/sessionhelper/tests:$ROOT/view-service" LANG=C.UTF-8 TZ=UTC "$@"
}
cd "$ROOT"
echo "=== M8 FULL PG STRICT ==="
goenv /usr/bin/go test ./internal/m8 -count=1 -p 1 2>&1
echo "M8_RC=$?"
echo "=== STORE FULL PG STRICT ==="
goenv /usr/bin/go test ./internal/store -count=1 -p 1 2>&1
echo "STORE_RC=$?"
echo "=== VERSION MODEL WORKPULSE ==="
goenv /usr/bin/go test ./internal/version ./internal/model ./cmd/workpulse -count=1 -p 1 2>&1
echo "VMW_RC=$?"
echo "=== HELPER TARGETED (merged tree) ==="
cd "$ROOT/tools/sessionhelper"
H=$(mktemp -d /tmp/qwb6h.XXXX); T=$(mktemp -d /tmp/qwb6t.XXXX)
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME="$H" TMPDIR="$T" PYTHONPATH="$ROOT/tools/sessionhelper:$ROOT/tools/sessionhelper/tests:$ROOT/view-service" LANG=C.UTF-8 TZ=UTC DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 /opt/dingwei/sessionhelper-venv/bin/python3 -m unittest tests.test_feishu_media tests.test_feishu_media_input tests.test_feishu_image_fullchain -v 2>&1 | tail -25
echo "HELPER_RC=${PIPESTATUS[0]}"
echo "=== GATES DONE ==="
