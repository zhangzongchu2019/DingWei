#!/bin/bash
ROOT=/home/is3/dw-r731-integration
EV=/tmp/qw-r731-knives
cd "$ROOT" || exit 1
GOBIN=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin
H=$(mktemp -d /tmp/qwr731kg.XXXX); T=$(mktemp -d /tmp/qwr731kgt.XXXX)
ln -sfn /home/is3/.embedded-postgres-go "$H/.embedded-postgres-go"
BASEENV="PATH=$GOBIN:/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$H TMPDIR=$T GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 LANG=C.UTF-8 TZ=UTC"
PGENV="$BASEENV HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-defguide-venv/bin/python3"
{ date -u +%FT%TZ; cat /proc/loadavg; echo "GREEN_SOURCE=$(git rev-parse HEAD)"; echo "CAND_STATUS=$(git status --porcelain | wc -l)"; } > "$EV/knives-green.meta"
env -i $PGENV "$GOBIN/go" test ./internal/m8 -run '^TestR3ProbeTextFirstPostSecondNoBindingNoDownload$' -count=1 -p=1 -timeout 6m -v > "$EV/R3-TEXT-03-green.log" 2>&1
echo "R3-TEXT-03 GREEN_RC=$?" >> "$EV/knives-green.meta"
env -i $PGENV "$GOBIN/go" test ./internal/m8 -run '^TestR3ProbePostFirstTextSecondDeliveryOnce$' -count=1 -p=1 -timeout 6m -v > "$EV/R3-TEXT-04-green.log" 2>&1
echo "R3-TEXT-04 GREEN_RC=$?" >> "$EV/knives-green.meta"
env -i $PGENV "$GOBIN/go" test ./internal/store/migrate -run '^TestFeishuPost0127OldSchemaUnchanged$' -count=1 -p=1 -timeout 6m -v > "$EV/R4-MIG-01-green.log" 2>&1
echo "R4-MIG-01 GREEN_RC=$?" >> "$EV/knives-green.meta"
env -i $PGENV "$GOBIN/go" test ./internal/store/migrate -run '^TestFeishuPost0127OldSchemaUnchanged$' -count=1 -p=1 -timeout 6m -v > "$EV/R4-MIG-02-green.log" 2>&1
echo "R4-MIG-02 GREEN_RC=$?" >> "$EV/knives-green.meta"
{ date -u +%FT%TZ; echo "CAND_STATUS_FINAL=$(git status --porcelain | wc -l)"; echo KNIVES_GREEN_DONE; } >> "$EV/knives-green.meta"
python3 -c "import shutil; shutil.rmtree('$H',ignore_errors=True); shutil.rmtree('$T',ignore_errors=True)"
