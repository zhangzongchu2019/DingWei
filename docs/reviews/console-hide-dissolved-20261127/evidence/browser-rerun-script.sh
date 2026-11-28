#!/bin/bash
GOROOT=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64
W=/home/is3/dw-hide-dissolved
E=/tmp/hide-dissolved-evidence
echo "BROWSER_RERUN_START_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)"
env -i \
  PATH="$GOROOT/bin:/tmp/qwen-fout-venv/bin:/usr/local/bin:/usr/bin:/bin" \
  GOROOT="$GOROOT" \
  GOCACHE=/home/is3/.cache/go-build GOMODCACHE=/home/is3/go/pkg/mod GOPATH=/home/is3/go \
  GOPROXY=https://goproxy.cn,direct GOSUMDB=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOMAXPROCS=2 \
  TMPDIR=/tmp TZ=UTC LANG=C.UTF-8 USER=is3 LOGNAME=is3 SHELL=/bin/bash \
  NODE_PATH=/tmp/r64b-gates/node_modules PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright \
  PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh \
  GIO_EXTRA_MODULES=/tmp/r67supp-h2-tls/gio \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 OPENSPEC_TELEMETRY=0 \
  DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-fout-venv/bin/python3 \
  HOME=/tmp/hide-dissolved-home \
  bash -c "cd $W && python3 tools/run-browser-regressions.py --receipt $E/browser-full.receipt" > "$E/browser-full.log" 2>&1
BRC=$?; echo "BROWSER_RERUN_RC=$BRC UTC=$(date -u +%FT%TZ)"
echo "BROWSER_RERUN_DONE rc=$BRC"
