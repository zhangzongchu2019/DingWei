#!/bin/bash
ROOT=/home/is3/dw-r731-integration
MAINTREE=/home/is3/dw-r73-closeout
EV=/tmp/qw-r731-probes
cd "$ROOT" || exit 1
GOBIN=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin
mkdir -p "$EV"
H=$(mktemp -d /tmp/qwr731p.XXXX); T=$(mktemp -d /tmp/qwr731pt.XXXX)
ln -sfn /home/is3/.embedded-postgres-go "$H/.embedded-postgres-go"
BASEENV="PATH=$GOBIN:/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$H TMPDIR=$T GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 LANG=C.UTF-8 TZ=UTC"
PGENV="$BASEENV HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-defguide-venv/bin/python3"
{ date -u +%FT%TZ; cat /proc/loadavg; echo "PROBES_SOURCE=$(git rev-parse HEAD)"; echo "MAIN_TREE=$MAINTREE MAIN_HEAD=$(git -C $MAINTREE rev-parse HEAD)"; "$GOBIN/go" version; } > "$EV/probes.meta"
if [ -n "$(git status --porcelain)" ]; then echo "DIRTY_TREE_ABORT" >> "$EV/probes.meta"; exit 1; fi
cp docs/reviews/feishu-image-slice2-20261206/evidence/probes/zz_s2_pg_upgrade_test.go.txt internal/store/migrate/zz_r731_pg_upgrade_test.go
env -i $PGENV S2_PG_MAIN_DIR="$MAINTREE/internal/store/migrate/migrations" "$GOBIN/go" test ./internal/store/migrate -run '^TestS2PGUpgradeProbe$' -count=1 -p=1 -timeout 10m -v > "$EV/pg-upgrade.log" 2>&1
echo "PG_UPGRADE_RC=$? $(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$EV/probes.meta"
python3 -c "import os; os.remove('$ROOT/internal/store/migrate/zz_r731_pg_upgrade_test.go')"
cp docs/reviews/feishu-image-slice2-20261206/evidence/probes/zz_s2_probe_test.go.txt cmd/workpulse/zz_r731_probe_test.go
env -i $BASEENV S2_PROBE_OUT="$EV/probe-candidate-off.json" "$GOBIN/go" test ./cmd/workpulse -run '^TestS2ZeroExposureProbe$' -count=1 > "$EV/probe-candidate-off.log" 2>&1
echo "PROBE_CAND_OFF_RC=$? $(date -u +%FT%TZ)" >> "$EV/probes.meta"
env -i $BASEENV S2_PROBE_OUT="$EV/probe-candidate-on.json" DW_FEISHU_INBOUND_POST_ENABLED=1 DW_FEISHU_INBOUND_IMAGE_ENABLED=1 "$GOBIN/go" test ./cmd/workpulse -run '^TestS2ZeroExposureProbe$' -count=1 > "$EV/probe-candidate-on.log" 2>&1
echo "PROBE_CAND_ON_RC=$? $(date -u +%FT%TZ)" >> "$EV/probes.meta"
python3 -c "import os; os.remove('$ROOT/cmd/workpulse/zz_r731_probe_test.go')"
cp docs/reviews/feishu-image-slice2-20261206/evidence/probes/zz_s2_probe_test.go.txt "$MAINTREE/cmd/workpulse/zz_r731_probe_test.go"
(cd "$MAINTREE" && env -i $BASEENV S2_PROBE_OUT="$EV/probe-main.json" "$GOBIN/go" test ./cmd/workpulse -run '^TestS2ZeroExposureProbe$' -count=1 > "$EV/probe-main.log" 2>&1)
echo "PROBE_MAIN_RC=$? $(date -u +%FT%TZ)" >> "$EV/probes.meta"
python3 -c "import os; os.remove('$MAINTREE/cmd/workpulse/zz_r731_probe_test.go')"
python3 - <<'PYEOF' >> "$EV/probes.meta" 2>&1
import json
ev='/tmp/qw-r731-probes'
off=json.load(open(ev+'/probe-candidate-off.json'))
on=json.load(open(ev+'/probe-candidate-on.json'))
main=json.load(open(ev+'/probe-main.json'))
print('PATTERNS_OFF_EQ_MAIN=', off['patterns']==main['patterns'])
print('PATTERNS_ON_EQ_OFF=', on['patterns']==off['patterns'])
print('REQUESTS_OFF_EQ_MAIN=', off['requests']==main['requests'])
print('PATTERN_COUNT=', len(off['patterns']))
PYEOF
{ date -u +%FT%TZ; cat /proc/loadavg; echo "CAND_STATUS=$(git status --porcelain | wc -l)"; echo "MAIN_STATUS=$(git -C $MAINTREE status --porcelain | wc -l)"; echo PROBES_DONE; } >> "$EV/probes.meta"
python3 -c "import shutil; shutil.rmtree('$H',ignore_errors=True); shutil.rmtree('$T',ignore_errors=True)"
