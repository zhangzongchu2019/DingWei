#!/bin/bash
# R72-CLOSEOUT step3 gates: 8 packages PG strict (GOMAXPROCS=2), serial single chain.
# Go tree is docs-independent of the openspec archive; readings valid pre/post archive.
set -u
ROOT=/home/is3/dw-r72-closeout
EV=$ROOT/docs/reviews/r72-closeout-20261206/evidence
cd "$ROOT" || exit 1
META="$EV/closeout-gates.meta"
{ echo "SOURCE=$(git rev-parse HEAD)"; echo "START_UTC=$(date -u +%FT%TZ)"; df -h / | tail -1; echo "LOADAVG_START=$(cat /proc/loadavg)"; } > "$META"
H=$(mktemp -d /tmp/qwr72ch.XXXX); T=$(mktemp -d /tmp/qwr72ct.XXXX)
ln -s /home/is3/.embedded-postgres-go "$H/.embedded-postgres-go"
BASEENV="PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$H TMPDIR=$T GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 LANG=C.UTF-8 TZ=UTC"
PGENV="HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=/opt/dingwei/sessionhelper-venv/bin/python3"
begin(){ echo "$1 BEGIN_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$META"; }
end(){ echo "$1 RC=$2 END_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$META"; }
begin build
env -i $BASEENV /usr/bin/go build ./... > "$EV/closeout-build.log" 2>&1; end build $?
for pkg in cmd/workpulse internal/changeflow internal/coordinatereview internal/specconfirm internal/specread internal/taskdispatch internal/store internal/m8; do
  name=$(echo "$pkg" | tr '/' '-')
  begin "pg-$name"
  env -i $BASEENV $PGENV /usr/bin/go test "./$pkg" -count=1 -p=1 -timeout 90m > "$EV/closeout-pg-$name.log" 2>&1; end "pg-$name" $?
done
{ echo "END_UTC=$(date -u +%FT%TZ)"; df -h / | tail -1; echo "LOADAVG_END=$(cat /proc/loadavg)"; } >> "$META"
python3 -c "import shutil; shutil.rmtree('$H',ignore_errors=True); shutil.rmtree('$T',ignore_errors=True)"
echo GO_GATES_DONE >> "$META"
