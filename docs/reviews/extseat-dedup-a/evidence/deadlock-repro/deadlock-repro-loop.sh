#!/bin/bash
set -u
W=/tmp/wt-extseat-dedup-a
E=$W/docs/reviews/extseat-dedup-a/evidence/deadlock-repro
mkdir -p "$E"
cd "$W"
T='^TestExternalSeatSenderReplyRoundTripPGAndHub$'
N=${1:-40}
echo "=== REPRO LOOP start=$(date -u +%Y-%m-%dT%H:%M:%SZ) head=$(git rev-parse HEAD) N=$N ===" | tee -a "$E/summary.txt"
for i in $(seq -w 1 "$N"); do
  la=$(cat /proc/loadavg | cut -d' ' -f1-3)
  DW_PGLOG_KEEP="$E/pglog-$i" HUB_TEST_PG_STRICT=1 go test ./internal/m8 -run "$T" -count=1 -p 1 -timeout 10m -v > "$E/run-$i.log" 2>&1
  rc=$?
  dl=$(grep -c '40P01' "$E/run-$i.log" || true)
  echo "run-$i rc=$rc deadlock40P01=$dl loadavg=$la" | tee -a "$E/summary.txt"
  if [ "$dl" -gt 0 ]; then
    echo "REPRODUCED at run-$i — DETAIL in run-$i.log, server log in pglog-$i/" | tee -a "$E/summary.txt"
    grep -A2 '40P01' "$E/run-$i.log" | head -10 | tee -a "$E/summary.txt"
    exit 0
  fi
done
echo "=== REPRO LOOP DONE no deadlock in $N runs end=$(date -u +%Y-%m-%dT%H:%M:%SZ) ===" | tee -a "$E/summary.txt"
