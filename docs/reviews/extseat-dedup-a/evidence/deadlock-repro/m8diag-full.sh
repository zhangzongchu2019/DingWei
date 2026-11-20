#!/bin/bash
set -u
W=${2:-/tmp/wt-extseat-dedup-a}
E=$W/docs/reviews/extseat-dedup-a/evidence/deadlock-repro
mkdir -p "$E"
cd "$W"
P=${1:-m8diag-round1}
echo "=== DIAG FULLPKG $P start=$(date -u +%Y-%m-%dT%H:%M:%SZ) head=$(git rev-parse HEAD) ===" | tee -a "$E/summary.txt"
cat /proc/loadavg > "$E/$P.loadavg-start"
DW_PGLOG_KEEP="$E/$P-pglog" HUB_TEST_PG_STRICT=1 go test ./internal/m8 -count=1 -p 1 -timeout 90m -v > "$E/$P.log" 2>&1
rc=$?
echo "$rc" > "$E/$P.rc"
cat /proc/loadavg > "$E/$P.loadavg-end"
gzip -f "$E/$P.log"
python3 /tmp/m8_analyze.py "$E/$P.log" "$rc" > "$E/$P.analysis" 2>&1 || true
dl=$(zcat "$E/$P.log.gz" | grep -c '40P01' || true)
echo "$P rc=$rc deadlock40P01=$dl end=$(date -u +%Y-%m-%dT%H:%M:%SZ)" | tee -a "$E/summary.txt"
cat "$E/$P.analysis" | tee -a "$E/summary.txt"
if [ "$dl" -gt 0 ]; then
  echo "DEADLOCK CAPTURED in $P — grepping pglog for DETAIL" | tee -a "$E/summary.txt"
  grep -rl 'deadlock detected' "$E/$P-pglog/" 2>/dev/null | head -5 | tee -a "$E/summary.txt"
fi
