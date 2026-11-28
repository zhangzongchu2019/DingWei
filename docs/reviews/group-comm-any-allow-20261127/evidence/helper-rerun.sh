#!/bin/bash
GOROOT=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64
W=/home/is3/dw-gcaa
E=/tmp/gcaa-evidence
cd "$W"
echo "HELPER_RERUN_START_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)"
env -i \
  PATH="$GOROOT/bin:/tmp/qwen-fout-venv/bin:/usr/local/bin:/usr/bin:/bin" GOROOT="$GOROOT" \
  GOCACHE=/home/is3/.cache/go-build GOMODCACHE=/home/is3/go/pkg/mod GOPATH=/home/is3/go \
  GOPROXY=https://goproxy.cn,direct GOSUMDB=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOMAXPROCS=2 \
  TMPDIR=/tmp TZ=UTC LANG=C.UTF-8 USER=is3 LOGNAME=is3 SHELL=/bin/bash \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 OPENSPEC_TELEMETRY=0 \
  DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-fout-venv/bin/python3 \
  HOME=/tmp/gcaa-home \
  bash -c "cd $W && scripts/run-build-tests.sh" > "$E/helper-all.log" 2>&1
HRC=$?; echo "HELPER_RERUN_RC=$HRC UTC=$(date -u +%FT%TZ)"; grep -E "HELPER_GATE_RESULT|BUILD_TESTS_OK" "$E/helper-all.log" | tail -4
