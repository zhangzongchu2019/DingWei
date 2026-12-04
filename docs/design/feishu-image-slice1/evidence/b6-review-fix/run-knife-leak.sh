#!/bin/bash
ROOT=/home/is3/dw-imgslice1
run_one() {
  H=$(mktemp -d /tmp/qwb6h.XXXX); T=$(mktemp -d /tmp/qwb6t.XXXX)
  cd "$ROOT"
  env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME="$H" TMPDIR="$T" WP_DB_PATH="$H/main.db" WP_ADDR=127.0.0.1:0 WP_INTERNAL_ADDR=127.0.0.1:0 GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 PYTHONPATH="$ROOT/tools/sessionhelper:$ROOT/tools/sessionhelper/tests:$ROOT/view-service" LANG=C.UTF-8 TZ=UTC /usr/bin/go test ./internal/m8 -run 'TestFeishuImageSlice1EnvelopeIDMatchesTextConvention' -count=1 -p 1 2>&1
  echo "RC=$?"
}
echo "=== KNIFE_E (AssetID=FileID) expect RED ==="
run_one
echo "=== RESTORE expect GREEN ==="
cp /tmp/qw-b6-knifeE-snapshot.go "$ROOT/internal/m8/feishu_inbound_image.go"
run_one
