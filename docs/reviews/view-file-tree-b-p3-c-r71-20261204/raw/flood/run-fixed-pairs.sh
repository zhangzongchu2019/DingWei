#!/usr/bin/env bash
set -u
EV=/home/is3/evidence/view-file-tree-b-p3-c-r71-9d8c57c6/flood
SCRIPT=/home/is3/work/k31-p3-c-gates/view-service/renderer-flood-stress-regression.js
export NODE_PATH=/tmp/k31-playwright/node_modules PW_CHANNEL=chrome
: > "$EV/fixed-pairs.tsv"
( while :; do date -u +%Y-%m-%dT%H:%M:%SZ; cat /proc/loadavg; sleep 1; done ) > "$EV/loadavg.txt" 2>&1 &
LOADPID=$!
trap 'kill "$LOADPID" 2>/dev/null || true' EXIT
for spec in main-1:main candidate-1:candidate main-2:main candidate-2:candidate main-3:main candidate-3:candidate; do
  name=${spec%%:*}; which=${spec##*:}
  start=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  echo "START $name $start $(cat /proc/loadavg)"
  RENDERER_OVERRIDE="$EV/$which-renderer.html" STRESS_READINGS="$EV/$name.readings.json" \
    node "$SCRIPT" > "$EV/$name.log" 2>&1
  rc=$?
  end=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  printf '%s\t%s\t%s\t%s\t%s\n' "$name" "$which" "$rc" "$start" "$end" | tee -a "$EV/fixed-pairs.tsv"
done
