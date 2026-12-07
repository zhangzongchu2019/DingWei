#!/bin/bash
set -u
ROOT=/home/is3/dw-notice-toast-impl
EV=$ROOT/docs/reviews/notice-toast-impl-20261206/evidence
cd "$ROOT" || exit 1
META="$EV/nt2-gates.meta"
H=$(mktemp -d /tmp/qwnt2c2h.XXXX); T=$(mktemp -d /tmp/qwnt2c2t.XXXX)
ln -s /home/is3/.embedded-postgres-go "$H/.embedded-postgres-go"
echo "canonical-rerun2 BEGIN_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg) SOURCE=$(git rev-parse HEAD)" >> "$META"
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME="$H" TMPDIR="$T" GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 LANG=C.UTF-8 TZ=UTC HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 bash scripts/run-build-tests.sh > "$EV/nt2-canonical-rerun2.log" 2>&1
RC=$?
echo "canonical-rerun2 RC=$RC END_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$META"
python3 -c "import shutil; shutil.rmtree('$H',ignore_errors=True); shutil.rmtree('$T',ignore_errors=True)"
echo CANONICAL_RERUN2_DONE >> "$META"
