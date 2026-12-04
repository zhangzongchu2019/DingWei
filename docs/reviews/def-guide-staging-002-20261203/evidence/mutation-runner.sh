#!/bin/bash
set -u
PIDS=()
for n in $(seq 1 48); do /usr/bin/python3 /tmp/qwen-dg002-loadgen.py 150 & PIDS+=($!); done
sleep 3
echo "MUT_LOAD $(cat /proc/loadavg)"
SH=/home/is3/dw-defguide002/tools/sessionhelper
HM=/tmp/qwen-dg002-mut; mkdir -p $HM
CASE=GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two
for V in a b; do
  red=0
  for i in $(seq 1 12); do
    env -i PATH=/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$HM TMPDIR=$HM TZ=UTC LANG=C.UTF-8 SH_DRIVER=codex PYTHONPYCACHEPREFIX=/tmp/qwen-dg002-pyc-m PYTHONPATH=/tmp/qwen-dg002-mut:$SH:$SH/tests /tmp/qwen-defguide-venv/bin/python -m unittest mut_$V.$CASE > $HM/mut_$V-$i.log 2>&1
    rc=$?; if [ $rc -ne 0 ]; then red=$((red+1)); fi
  done
  echo "MUT_$V RED=$red / 12"
done
for p in "${PIDS[@]}"; do kill "$p" 2>/dev/null; done
wait 2>/dev/null
echo "MUT_DONE"
