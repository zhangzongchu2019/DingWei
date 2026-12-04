#!/bin/bash
ROOT=/home/is3/dw-kb-phase1
H=$(mktemp -d /tmp/qwkbh.XXXX); T=$(mktemp -d /tmp/qwkbt.XXXX)
cd "$ROOT"
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME="$H" TMPDIR="$T" WP_DB_PATH="$H/main.db" WP_ADDR=127.0.0.1:0 WP_INTERNAL_ADDR=127.0.0.1:0 GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh LANG=C.UTF-8 TZ=UTC /usr/bin/go test ./internal/kbpoc ./internal/datad -count=1 -p 1 -timeout 20m 2>&1
echo "KB_RC=$?"
