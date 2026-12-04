#!/bin/bash
set -u
PIDS=()
for n in $(seq 1 64); do
  /usr/bin/python3 /tmp/qwen-dg002-loadgen.py 300 &
  PIDS+=($!)
done
printf '%s\n' "${PIDS[@]}" > /tmp/qwen-dg002-loadpids.txt
sleep 3
echo "LOAD_AFTER_SPAWN $(cat /proc/loadavg)"
ORIG=/home/is3/dw-kb-phase1/tools/sessionhelper
FIX=/home/is3/dw-defguide002/tools/sessionhelper
HO=/tmp/qwen-dg002-orig; HF=/tmp/qwen-dg002-fix; mkdir -p $HO $HF
CASE=tests.test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two
echo "=== ORIGINAL (unfixed) under load ==="
ored=0
for i in $(seq 1 30); do
  env -i PATH=/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$HO TMPDIR=$HO TZ=UTC LANG=C.UTF-8 SH_DRIVER=codex PYTHONPYCACHEPREFIX=/tmp/qwen-dg002-pyc-o PYTHONPATH=$ORIG /tmp/qwen-defguide-venv/bin/python -m unittest $CASE > $HO/run-$i.log 2>&1
  rc=$?; if [ $rc -ne 0 ]; then ored=$((ored+1)); fi; echo "ORIG$i RC=$rc"
done
echo "ORIG_RED_COUNT=$ored / 30"
echo "=== FIXED under same load ==="
fred=0
for i in $(seq 1 20); do
  env -i PATH=/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$HF TMPDIR=$HF TZ=UTC LANG=C.UTF-8 SH_DRIVER=codex PYTHONPYCACHEPREFIX=/tmp/qwen-dg002-pyc-f PYTHONPATH=$FIX /tmp/qwen-defguide-venv/bin/python -m unittest $CASE > $HF/run-$i.log 2>&1
  rc=$?; if [ $rc -ne 0 ]; then fred=$((fred+1)); fi; echo "FIX$i RC=$rc"
done
echo "FIX_RED_COUNT=$fred / 20"
echo "LOAD_BEFORE_KILL $(cat /proc/loadavg)"
for p in "${PIDS[@]}"; do kill "$p" 2>/dev/null; done
wait 2>/dev/null
echo "LOADGEN_KILLED"
echo "VERIFY_DONE"
