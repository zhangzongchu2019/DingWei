#!/bin/bash
set -u
ROOT=/home/is3/dw-notice-toast-impl
EV=$ROOT/docs/reviews/notice-toast-impl-20261206/evidence
cd "$ROOT" || exit 1
H=$(mktemp -d /tmp/qwnt2br.XXXX); T=$(mktemp -d /tmp/qwnt2bt.XXXX)
ln -s /home/is3/.embedded-postgres-go "$H/.embedded-postgres-go"
echo "browser-rerun BEGIN_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg) SOURCE=$(git rev-parse HEAD)" >> "$EV/nt2-gates.meta"
env -i PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME="$H" TMPDIR="$T" GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 LANG=C.UTF-8 TZ=UTC HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3 NODE_PATH=/home/is3/pwrun/node_modules PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh GIO_EXTRA_MODULES=/tmp/r67supp-h2-tls/gio OPENSPEC_TELEMETRY=0 /usr/bin/python3 tools/run-browser-regressions.py --receipt "$EV/nt2-browser-rerun.receipt" > "$EV/nt2-browser-rerun.log" 2>&1
RC=$?
echo "browser-rerun RC=$RC END_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$EV/nt2-gates.meta"
python3 -c "import shutil; shutil.rmtree('$H',ignore_errors=True); shutil.rmtree('$T',ignore_errors=True)"
echo BROWSER_RERUN_DONE >> "$EV/nt2-gates.meta"
