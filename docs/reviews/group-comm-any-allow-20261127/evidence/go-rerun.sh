#!/bin/bash
GOROOT=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64
W=/home/is3/dw-gcaa
E=/tmp/gcaa-evidence
cd "$W"
echo "GO_RERUN_START_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)"
env -i \
  PATH="$GOROOT/bin:/tmp/qwen-fout-venv/bin:/usr/local/bin:/usr/bin:/bin" GOROOT="$GOROOT" \
  GOCACHE=/home/is3/.cache/go-build GOMODCACHE=/home/is3/go/pkg/mod GOPATH=/home/is3/go \
  GOPROXY=https://goproxy.cn,direct GOSUMDB=off GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOMAXPROCS=2 \
  TMPDIR=/tmp TZ=UTC LANG=C.UTF-8 \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
  DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-fout-venv/bin/python3 \
  HOME=/tmp/gcaa-home \
  bash -c "cd $W && go test -json -count=1 -p 1 -timeout=120m ./internal/identity/... ./internal/extseat ./internal/m8 ./cmd/workpulse" > "$E/go-full.jsonl" 2> "$E/go-full.stderr"
GRC=$?; echo "GO_RERUN_RC=$GRC UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)"
