#!/bin/bash
# S-NOTICE-TOAST item5 gates (lead ruling 2026-12-06T06:5xZ): m8 full PG strict,
# browser dual-engine FULL, run-build-tests isolated venv env -i, OpenSpec strict.
# Serial discipline: one PG chain at a time; loadavg recorded before/after each.
set -u
ROOT=/home/is3/dw-notice-toast-impl
EV=$ROOT/docs/reviews/notice-toast-impl-20261206/evidence
cd "$ROOT" || exit 1
META="$EV/item5-gates.meta"
{
  echo "SOURCE=$(git rev-parse HEAD)"
  echo "START_UTC=$(date -u +%Y-%m-%dT%H:%M:%S.%NZ)"
  df -h / | tail -1
  echo "LOADAVG_START=$(cat /proc/loadavg)"
} > "$META"
H=$(mktemp -d /tmp/qwnt5h.XXXX); T=$(mktemp -d /tmp/qwnt5t.XXXX)
ln -s /home/is3/.embedded-postgres-go "$H/.embedded-postgres-go"
BASEENV="PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$H TMPDIR=$T GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 LANG=C.UTF-8 TZ=UTC"
PGENV="HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3"
begin(){ echo "$1 BEGIN_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$META"; }
end(){ echo "$1 RC=$2 END_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$META"; }

begin build
env -i $BASEENV /usr/bin/go build ./... > "$EV/item5-build.log" 2>&1; end build $?

begin vet-m8-store
env -i $BASEENV /usr/bin/go vet ./internal/m8 ./internal/store > "$EV/item5-vet.log" 2>&1; end vet-m8-store $?
begin vet-store-only
env -i $BASEENV /usr/bin/go vet ./internal/store > "$EV/item5-vet-store.log" 2>&1; end vet-store-only $?

begin pg-m8-full
env -i $BASEENV $PGENV /usr/bin/go test ./internal/m8 -count=1 -p=1 -timeout 90m > "$EV/item5-pg-m8.log" 2>&1; end pg-m8-full $?

begin pg-store-full
env -i $BASEENV $PGENV /usr/bin/go test ./internal/store -count=1 -p=1 -timeout 60m > "$EV/item5-pg-store.log" 2>&1; end pg-store-full $?

begin browser-full
env -i $BASEENV $PGENV NODE_PATH=/home/is3/pwrun/node_modules PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh GIO_EXTRA_MODULES=/tmp/r67supp-h2-tls/gio OPENSPEC_TELEMETRY=0 /usr/bin/python3 tools/run-browser-regressions.py --receipt "$EV/item5-browser.receipt" > "$EV/item5-browser.log" 2>&1; end browser-full $?

begin canonical
env -i $BASEENV $PGENV bash scripts/run-build-tests.sh > "$EV/item5-canonical.log" 2>&1; end canonical $?

begin openspec
env -i PATH=/usr/local/bin:/usr/bin:/bin HOME="$H" TMPDIR="$T" OPENSPEC_TELEMETRY=0 node /tmp/qw-openspec/node_modules/.bin/openspec validate --all --strict --no-interactive > "$EV/item5-openspec.log" 2>&1; end openspec $?

{
  echo "END_UTC=$(date -u +%Y-%m-%dT%H:%M:%S.%NZ)"
  df -h / | tail -1
  echo "STATUS_AFTER=$(git status --porcelain | wc -l)"
} >> "$META"
python3 -c "import shutil; shutil.rmtree('$H',ignore_errors=True); shutil.rmtree('$T',ignore_errors=True)"
echo CHAIN_DONE >> "$META"
