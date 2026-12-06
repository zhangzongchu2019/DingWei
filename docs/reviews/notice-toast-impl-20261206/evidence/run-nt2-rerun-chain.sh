#!/bin/bash
# Full quiet rerun chain after fixture fix + O-ADMISSION-WINDOW comparison.
set -u
ROOT=/home/is3/dw-notice-toast-impl
EV=$ROOT/docs/reviews/notice-toast-impl-20261206/evidence
cd "$ROOT" || exit 1
META="$EV/nt2-gates.meta"
H=$(mktemp -d /tmp/qwnt2rh.XXXX); T=$(mktemp -d /tmp/qwnt2rt.XXXX)
ln -s /home/is3/.embedded-postgres-go "$H/.embedded-postgres-go"
BASEENV="PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$H TMPDIR=$T GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 LANG=C.UTF-8 TZ=UTC"
PGENV="HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3"
begin(){ echo "$1 BEGIN_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg) SOURCE=$(git rev-parse HEAD)" >> "$META"; }
end(){ echo "$1 RC=$2 END_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$META"; }

begin browser-rerun
env -i $BASEENV $PGENV NODE_PATH=/home/is3/pwrun/node_modules PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh GIO_EXTRA_MODULES=/tmp/r67supp-h2-tls/gio OPENSPEC_TELEMETRY=0 /usr/bin/python3 tools/run-browser-regressions.py --receipt "$EV/nt2-browser-rerun.receipt" > "$EV/nt2-browser-rerun.log" 2>&1; end browser-rerun $?

begin canonical-rerun
env -i $BASEENV $PGENV bash scripts/run-build-tests.sh > "$EV/nt2-canonical-rerun.log" 2>&1; end canonical-rerun $?

begin openspec-rerun
env -i PATH=/usr/local/bin:/usr/bin:/bin HOME="$H" TMPDIR="$T" OPENSPEC_TELEMETRY=0 node /tmp/qw-openspec/node_modules/.bin/openspec validate --all --strict --no-interactive > "$EV/nt2-openspec-rerun.log" 2>&1; end openspec-rerun $?

echo "RERUN_CHAIN_END_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$META"
df -h / | tail -1 >> "$META"
python3 -c "import shutil; shutil.rmtree('$H',ignore_errors=True); shutil.rmtree('$T',ignore_errors=True)"
echo RERUN_CHAIN_DONE >> "$META"
