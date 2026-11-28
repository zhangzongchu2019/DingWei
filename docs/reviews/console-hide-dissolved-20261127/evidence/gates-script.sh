#!/bin/bash
GOROOT=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64
W=/home/is3/dw-hide-dissolved
E=/tmp/hide-dissolved-evidence
OS=/home/is3/.npm/_npx/2e6f94dbd680ce26/node_modules/.bin/openspec
{ echo "GO_READLINK=$(readlink -f $GOROOT/bin/go)"; $GOROOT/bin/go version; sha256sum $GOROOT/bin/go; echo "UID=$(id -u)"; } > "$E/toolchain.log"
cd "$W"
echo "GATES_START_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)"
env -i PATH="$GOROOT/bin:/tmp/qwen-fout-venv/bin:/usr/local/bin:/usr/bin:/bin" \
  HOME=/tmp/hide-dissolved-home TMPDIR=/tmp TZ=UTC LANG=C.UTF-8 OPENSPEC_TELEMETRY=0 \
  "$OS" validate --all --strict --no-interactive > "$E/strict.log" 2>&1
SRC=$?; echo "STRICT_RC=$SRC UTC=$(date -u +%FT%TZ)"; tail -2 "$E/strict.log"
echo "GO_START_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)"
env -i \
  PATH="$GOROOT/bin:/tmp/qwen-fout-venv/bin:/usr/local/bin:/usr/bin:/bin" \
  GOROOT="$GOROOT" \
  GOCACHE=/home/is3/.cache/go-build GOMODCACHE=/home/is3/go/pkg/mod GOPATH=/home/is3/go \
  GOPROXY=https://goproxy.cn,direct GOSUMDB=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOMAXPROCS=2 \
  TMPDIR=/tmp TZ=UTC LANG=C.UTF-8 \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
  DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-fout-venv/bin/python3 \
  HOME=/tmp/hide-dissolved-home \
  bash -c "cd $W && go test -json -count=1 -p 1 -timeout=120m ./internal/identity/... ./internal/m8 ./cmd/workpulse" > "$E/go-full.jsonl" 2> "$E/go-full.stderr"
GRC=$?; echo "GO_RC=$GRC UTC=$(date -u +%FT%TZ)"
echo "HELPER_START_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)"
env -i \
  PATH="$GOROOT/bin:/tmp/qwen-fout-venv/bin:/usr/local/bin:/usr/bin:/bin" \
  GOROOT="$GOROOT" \
  GOCACHE=/home/is3/.cache/go-build GOMODCACHE=/home/is3/go/pkg/mod GOPATH=/home/is3/go \
  GOPROXY=https://goproxy.cn,direct GOSUMDB=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOMAXPROCS=2 \
  TMPDIR=/tmp TZ=UTC LANG=C.UTF-8 USER=is3 LOGNAME=is3 SHELL=/bin/bash \
  NODE_PATH=/tmp/r64b-gates/node_modules PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright \
  PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 OPENSPEC_TELEMETRY=0 \
  DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-fout-venv/bin/python3 \
  HOME=/tmp/hide-dissolved-home \
  bash -c "cd $W && scripts/run-build-tests.sh" > "$E/helper-all.log" 2>&1
HRC=$?; echo "HELPER_RC=$HRC UTC=$(date -u +%FT%TZ)"; tail -3 "$E/helper-all.log"
echo "BROWSER_START_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)"
env -i \
  PATH="$GOROOT/bin:/tmp/qwen-fout-venv/bin:/usr/local/bin:/usr/bin:/bin" \
  GOROOT="$GOROOT" \
  GOCACHE=/home/is3/.cache/go-build GOMODCACHE=/home/is3/go/pkg/mod GOPATH=/home/is3/go \
  GOPROXY=https://goproxy.cn,direct GOSUMDB=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOMAXPROCS=2 \
  TMPDIR=/tmp TZ=UTC LANG=C.UTF-8 USER=is3 LOGNAME=is3 SHELL=/bin/bash \
  NODE_PATH=/tmp/r64b-gates/node_modules PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright \
  PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 OPENSPEC_TELEMETRY=0 \
  DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-fout-venv/bin/python3 \
  HOME=/tmp/hide-dissolved-home \
  bash -c "cd $W && python3 tools/run-browser-regressions.py --receipt $E/browser-full.receipt" > "$E/browser-full.log" 2>&1
BRC=$?; echo "BROWSER_RC=$BRC UTC=$(date -u +%FT%TZ)"
echo "HIDE_DISSOLVED_GATES_DONE STRICT=$SRC GO=$GRC HELPER=$HRC BROWSER=$BRC"
