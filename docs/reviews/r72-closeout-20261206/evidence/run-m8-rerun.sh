#!/bin/bash
set -u
cd /home/is3/dw-r72-closeout || exit 1
EV=docs/reviews/r72-closeout-20261206/evidence
META=$EV/m8-rerun.meta
{ echo "BEGIN_UTC=$(date -u +%FT%TZ)"; echo "LOADAVG_BEGIN=$(cat /proc/loadavg)"; df -h / | tail -1; } > "$META"
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=/tmp/qwr72rh.bpUT TMPDIR=/tmp/qwr72rt.Xfc0 GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 LANG=C.UTF-8 TZ=UTC HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 /usr/bin/go test ./internal/m8 -count=1 -p=1 -timeout 90m > "$EV/closeout-pg-internal-m8-rerun.log" 2>&1
rc=$?
{ echo "RC=$rc"; echo "END_UTC=$(date -u +%FT%TZ)"; echo "LOADAVG_END=$(cat /proc/loadavg)"; echo M8_RERUN_DONE; } >> "$META"
