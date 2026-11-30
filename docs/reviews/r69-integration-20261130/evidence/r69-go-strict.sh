#!/bin/bash
# usage: r69-go-strict.sh <tree> <outdir>
set -u
TREE="$1"; OUT="$2"
mkdir -p "$OUT"
SHORT=$(mktemp -d /tmp/r69.XXXXXX)
cd "$TREE" || exit 2
git rev-parse HEAD > "$OUT/source.txt"
git status --porcelain > "$OUT/status_before.txt"
date -u +%FT%T.%NZ > "$OUT/start.txt"
env -i PATH=/tmp/qwen-staleack-venv/bin:/usr/local/go/bin:/usr/bin:/bin \
  HOME=/tmp/r69-go-home TMPDIR="$SHORT" \
  GOPATH=/home/is3/go GOMODCACHE=/home/is3/go/pkg/mod GOCACHE=/home/is3/.cache/go-build \
  GOPROXY=https://goproxy.cn,direct GOTOOLCHAIN=local \
  DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-staleack-venv/bin/python3 \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
  go test -json -count=1 -p 1 -timeout=120m \
  ./internal/identity/... ./internal/extseat/... ./internal/m8 ./cmd/workpulse ./internal/version \
  > "$OUT/raw.jsonl" 2> "$OUT/stderr.log"
rc=$?
echo "GO_RC=$rc" | tee "$OUT/rc.txt"
date -u +%FT%T.%NZ > "$OUT/end.txt"
git status --porcelain > "$OUT/status_after.txt"
echo "SHORT_TMPDIR=$SHORT" > "$OUT/tmpdir.txt"
