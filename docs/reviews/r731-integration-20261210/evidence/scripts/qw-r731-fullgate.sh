#!/bin/bash
ROOT=/home/is3/dw-r731-integration
EV=/tmp/qw-r731-fullgate
OUT=/tmp/qw-r731-out
cd "$ROOT" || exit 1
GOBIN=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin
PY=/tmp/qwen-defguide-venv/bin/python3
mkdir -p "$EV" "$OUT"
H=$(mktemp -d /tmp/qwr731g.XXXX); T=$(mktemp -d /tmp/qwr731gt.XXXX)
ln -sfn /home/is3/.embedded-postgres-go "$H/.embedded-postgres-go"
BASEENV="PATH=$GOBIN:/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$H TMPDIR=$T GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 LANG=C.UTF-8 TZ=UTC"
PGENV="$BASEENV HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-defguide-venv/bin/python3"
SOURCE=$(git rev-parse HEAD)
{ echo "FULLGATE_SOURCE=$SOURCE"; date -u +%FT%TZ; cat /proc/loadavg; df -h / | tail -1; echo "TOOLCHAIN_READLINK=$(readlink -f $GOBIN/go)"; "$GOBIN/go" version; sha256sum "$GOBIN/go"; } > "$EV/fullgate.meta"
cp "$EV/fullgate.meta" "$EV/TOOLCHAIN.txt"
if [ -n "$(git status --porcelain)" ]; then echo "DIRTY_TREE_ABORT" >> "$EV/fullgate.meta"; exit 1; fi
for i in $(seq 1 90); do
  L1=$(awk '{print int($1)}' /proc/loadavg)
  if [ "$L1" -lt 8 ]; then echo "QUIET_OK attempt=$i LOAD=$(cat /proc/loadavg) $(date -u +%FT%TZ)" >> "$EV/fullgate.meta"; break; fi
  if [ "$i" = 90 ]; then echo "QUIET_TIMEOUT LOAD=$(cat /proc/loadavg)" >> "$EV/fullgate.meta"; fi
  sleep 60
done
echo "BUILD_BEGIN $(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$EV/fullgate.meta"
env -i $BASEENV SHELL=/bin/sh SOURCE_COMMIT="$SOURCE" DW_DESKTOP_INTEGRATION_PYTHON=$PY sh build.sh "$OUT" > "$EV/build.log" 2>&1
echo "BUILD_RC=$? $(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$EV/fullgate.meta"
sha256sum "$OUT/workpulse" "$OUT/fcs" "$OUT/file-service" "$OUT/nodeagent" > "$EV/artifacts.sha" 2>&1
env -i $BASEENV "$PY" tools/sessionhelper/package_release.py --repo "$ROOT" --commit "$SOURCE" --output "$OUT/helper-0.3.0.1.tar.gz" > "$EV/helper-package.log" 2>&1
echo "HELPER_PKG_RC=$?" >> "$EV/fullgate.meta"
sha256sum "$OUT/helper-0.3.0.1.tar.gz" >> "$EV/artifacts.sha" 2>/dev/null
while read -r pkg; do
  [ -n "$pkg" ] || continue
  name=$(echo "$pkg" | tr '/' '-')
  echo "PKG_BEGIN $pkg $(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$EV/fullgate.meta"
  timeout 70m env -i $PGENV "$GOBIN/go" test "./$pkg" -count=1 -p=1 -timeout 65m > "$EV/pg-$name.log" 2>&1
  echo "PKG_RC $pkg=$? $(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$EV/fullgate.meta"
done < /tmp/qw-r731-pg-packages.txt
OPENSPEC_TELEMETRY=0 /tmp/qw-openspec/node_modules/.bin/openspec validate --all --strict > "$EV/openspec.log" 2>&1
echo "OPENSPEC_RC=$?" >> "$EV/fullgate.meta"
echo "BROWSER_BEGIN $(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$EV/fullgate.meta"
env -i $BASEENV DW_DESKTOP_INTEGRATION_PYTHON=$PY NODE_PATH=/home/is3/pwrun/node_modules PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh GIO_EXTRA_MODULES=/tmp/r67supp-h2-tls/gio OPENSPEC_TELEMETRY=0 /usr/bin/python3 tools/run-browser-regressions.py --receipt "$EV/browser.receipt" > "$EV/browser.log" 2>&1
echo "BROWSER_RC=$? $(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$EV/fullgate.meta"
env -i $PGENV NODE_PATH=/home/is3/pwrun/node_modules PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh GIO_EXTRA_MODULES=/tmp/r67supp-h2-tls/gio /usr/local/bin/node view-service/lite-readonly-view-regression.js --webkit > "$EV/webkit-standalone-l05b.log" 2>&1
echo "WEBKIT_STANDALONE_RC=$? $(date -u +%FT%TZ)" >> "$EV/fullgate.meta"
{ date -u +%FT%TZ; cat /proc/loadavg; df -h / | tail -1; echo FULLGATE_DONE; } >> "$EV/fullgate.meta"
python3 -c "import shutil; shutil.rmtree('$H',ignore_errors=True); shutil.rmtree('$T',ignore_errors=True)"
