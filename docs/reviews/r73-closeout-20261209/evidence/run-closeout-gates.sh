#!/bin/bash
# R73-CLOSEOUT step3 gates: build + 8 openspec-reading packages PG strict.
# GOMAXPROCS=2, serial single chain, quiet window (load<8). Proven r73 env.
set -u
ROOT=/home/is3/dw-r73-closeout
EV=$ROOT/docs/reviews/r73-closeout-20261209/evidence
cd "$ROOT" || exit 1
GOBIN=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin
PY=/tmp/qwen-defguide-venv/bin/python3
META="$EV/closeout-gates.meta"
H=$(mktemp -d /tmp/qwr73co.XXXX); T=$(mktemp -d /tmp/qwr73cot.XXXX)
ln -sfn /home/is3/.embedded-postgres-go "$H/.embedded-postgres-go"
BASEENV="PATH=$GOBIN:/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$H TMPDIR=$T GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 LANG=C.UTF-8 TZ=UTC"
PGENV="$BASEENV HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=$PY"
{ echo "SOURCE=$(git rev-parse HEAD)"; echo "START_UTC=$(date -u +%FT%TZ)"; df -h / | tail -1; echo "LOADAVG_START=$(cat /proc/loadavg)"; echo "TOOLCHAIN=$("$GOBIN/go" version)"; } > "$META"
if [ -n "$(git status --porcelain | grep -vE 'openspec/|docs/')" ]; then echo "PRODUCT_DIRTY_ABORT" >> "$META"; exit 1; fi
for i in $(seq 1 90); do
  L1=$(awk '{print int($1)}' /proc/loadavg)
  if [ "$L1" -lt 8 ]; then echo "QUIET_OK attempt=$i LOAD=$(cat /proc/loadavg) $(date -u +%FT%TZ)" >> "$META"; break; fi
  if [ "$i" = 90 ]; then echo "QUIET_TIMEOUT LOAD=$(cat /proc/loadavg)" >> "$META"; fi
  sleep 60
done
begin(){ echo "$1 BEGIN_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$META"; }
end(){ echo "$1 RC=$2 END_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$META"; }
begin build
env -i $BASEENV "$GOBIN/go" build ./... > "$EV/closeout-build.log" 2>&1; end build $?
for pkg in cmd/workpulse internal/changeflow internal/coordinatereview internal/specconfirm internal/specread internal/taskdispatch internal/store internal/m8; do
  name=$(echo "$pkg" | tr '/' '-')
  begin "pg-$name"
  timeout 70m env -i $PGENV "$GOBIN/go" test "./$pkg" -count=1 -p=1 -timeout 65m > "$EV/closeout-pg-$name.log" 2>&1; end "pg-$name" $?
done
{ echo "END_UTC=$(date -u +%FT%TZ)"; df -h / | tail -1; echo "LOADAVG_END=$(cat /proc/loadavg)"; } >> "$META"
python3 -c "import shutil; shutil.rmtree('$H',ignore_errors=True); shutil.rmtree('$T',ignore_errors=True)"
echo GO_GATES_DONE >> "$META"
