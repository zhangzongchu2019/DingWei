#!/bin/bash
# usage: r69-browser.sh <tree> <outdir>
set -u
TREE="$1"; OUT="$2"
mkdir -p "$OUT"
export PATH=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin:/tmp/qwen-staleack-venv/bin:/usr/local/bin:/usr/bin:/bin
export GOROOT=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64
export GOCACHE=/home/is3/.cache/go-build GOMODCACHE=/home/is3/go/pkg/mod GOPATH=/home/is3/go
export GOTOOLCHAIN=local GOMAXPROCS=2 TMPDIR=/tmp TZ=UTC LANG=C.UTF-8
export NODE_PATH=/tmp/r64b-gates/node_modules PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright
export PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh
export GIO_EXTRA_MODULES=/tmp/r67supp-h2-tls/gio
export HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 OPENSPEC_TELEMETRY=0
export DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-staleack-venv/bin/python3
export HOME=/tmp/r67supp-browser-home
cd "$TREE" || exit 2
git rev-parse HEAD > "$OUT/source.txt"
git status --porcelain > "$OUT/status_before.txt"
echo "BROWSER_FULL_START_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" | tee "$OUT/start.txt"
python3 tools/run-browser-regressions.py --receipt "$OUT/browser-full.receipt" > "$OUT/browser-full.log" 2>&1
rc=$?
echo "BROWSER_FULL_RC=$rc UTC=$(date -u +%FT%TZ)" | tee "$OUT/rc.txt"
git status --porcelain > "$OUT/status_after.txt"
echo R69_BROWSER_DONE
