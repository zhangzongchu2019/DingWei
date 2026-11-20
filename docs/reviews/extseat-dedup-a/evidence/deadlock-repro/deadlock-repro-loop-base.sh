#!/bin/bash
set -u
W=/tmp/wt-dedup-base
E=/tmp/wt-extseat-dedup-a/docs/reviews/extseat-dedup-a/evidence/deadlock-repro
mkdir -p "$E"
cd "$W"
T='^TestExternalSeatSenderReplyRoundTripPGAndHub$'
N=${1:-40}
echo "=== BASE REPRO LOOP start=$(date -u +%Y-%m-%dT%H:%M:%SZ) head=$(git rev-parse HEAD) N=$N ===" | tee -a "$E/summary.txt"
for i in $(seq -w 1 "$N"); do
  la=$(cat /proc/loadavg | cut -d' ' -f1-3)
  DW_PGLOG_KEEP="$E/base-pglog-$i" HUB_TEST_PG_STRICT=1 go test ./internal/m8 -run "$T" -count=1 -p 1 -timeout 10m -v > "$E/base-run-$i.log" 2>&1
  rc=$?
  dl=$(grep -c '40P01' "$E/base-run-$i.log" || true)
  echo "base-run-$i rc=$rc deadlock40P01=$dl loadavg=$la" | tee -a "$E/summary.txt"
  if [ "$dl" -gt 0 ]; then
    echo "BASE REPRODUCED at base-run-$i — DETAIL in base-run-$i.log, server log in base-pglog-$i/" | tee -a "$E/summary.txt"
    grep '40P01' "$E/base-run-$i.log" | head -3 | tee -a "$E/summary.txt"
    exit 0
  fi
done
echo "=== BASE REPRO LOOP DONE no deadlock in $N runs end=$(date -u +%Y-%m-%dT%H:%M:%SZ) ===" | tee -a "$E/summary.txt"
