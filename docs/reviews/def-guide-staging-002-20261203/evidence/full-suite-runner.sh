#!/bin/bash
set -u
PIDS=()
for n in $(seq 1 48); do /usr/bin/python3 /tmp/qwen-dg002-loadgen.py 150 & PIDS+=($!); done
sleep 3
echo "FULL_LOAD $(cat /proc/loadavg)"
SH=/home/is3/dw-defguide002/tools/sessionhelper
for P in codex claude; do
  OUT=/tmp/qwen-dg002-full2-$P; mkdir -p $OUT
  env -i PATH=/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$OUT TMPDIR=$OUT TZ=UTC LANG=C.UTF-8 SH_DRIVER=$P PYTHONPYCACHEPREFIX=/tmp/qwen-dg002-pyc-full2-$P PYTHONPATH=$SH /tmp/qwen-defguide-venv/bin/python -m unittest tests.test_guide_staging -v > $OUT/full.log 2>&1
  echo "FULL_$P RC=$?"
  tail -3 $OUT/full.log
done
for p in "${PIDS[@]}"; do kill "$p" 2>/dev/null; done
wait 2>/dev/null
echo "FULL_DONE"
