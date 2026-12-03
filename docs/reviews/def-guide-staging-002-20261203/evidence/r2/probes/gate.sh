#!/bin/sh
E=/home/is3/dw-defguide002/docs/reviews/def-guide-staging-002-20261203/evidence/r2
VENV=/tmp/qwen-defguide-venv
GOBIN=/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin
HOMEDIR=$(mktemp -d /tmp/dg2r2-gatehome.XXXXXX)
TMPD=$(mktemp -d /tmp/dg2r2.XXXXXX)
cd /home/is3/dw-defguide002 || exit 9
df -h /tmp /home/is3 > "$E/gate-df-before.txt" 2>&1
date -u +%Y-%m-%dT%H:%M:%S.%N+00:00 > "$E/gate-start.txt"
git rev-parse HEAD > "$E/gate-source.txt"
git status --porcelain > "$E/gate-status.txt"
env -i \
  PATH="$GOBIN:$VENV/bin:/usr/local/bin:/usr/bin:/bin" \
  HOME="$HOMEDIR" TMPDIR="$TMPD" \
  GOTOOLCHAIN=local GOCACHE=/home/is3/.cache/go-build \
  GOMODCACHE=/home/is3/go/pkg/mod GOPATH=/home/is3/go \
  GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOMAXPROCS=2 \
  TZ=UTC LANG=C.UTF-8 LC_ALL=C.UTF-8 OPENSPEC_TELEMETRY=0 \
  WP_DB_PATH="$HOMEDIR/main.db" WP_ADDR=127.0.0.1:0 WP_INTERNAL_ADDR=127.0.0.1:0 \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
  PGTEST_BIN=/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh \
  sh scripts/run-build-tests.sh > "$E/gate-run-build-tests.log" 2>&1
RC=$?
date -u +%Y-%m-%dT%H:%M:%S.%N+00:00 > "$E/gate-end.txt"
echo "rc=$RC" >> "$E/gate-run-build-tests.log"
echo "$RC" > "$E/gate-rc.txt"
echo GATE_DONE > "$E/gate-done.txt"
