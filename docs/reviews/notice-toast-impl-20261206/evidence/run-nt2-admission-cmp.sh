#!/bin/bash
# O-ADMISSION-WINDOW same-shape comparison: candidate vs r72 baseline a73d2715
# (helper code byte-identical, git diff empty). Alternating rounds, quiet load.
set -u
EV=/home/is3/dw-notice-toast-impl/docs/reviews/notice-toast-impl-20261206/evidence
H=$(mktemp -d /tmp/qwnt2ch.XXXX); T=$(mktemp -d /tmp/qwnt2ct.XXXX)
BASE="PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$H TMPDIR=$T LANG=C.UTF-8 TZ=UTC"
echo "cmp START_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$EV/nt2-admission-cmp.meta"
for round in 1 2 3 4 5; do
  for side in cand base; do
    if [ "$side" = cand ]; then ROOT=/home/is3/dw-notice-toast-impl; else ROOT=/tmp/wt-nt2-base; fi
    (cd "$ROOT/tools/sessionhelper/tests" && env -i $BASE PYTHONPATH="$ROOT/tools/sessionhelper:$ROOT/view-service" SH_DRIVER=codex HELPER_TEST_DRIVER=codex SH_PROVISION_NO_EXIT=1 /opt/dingwei/sessionhelper-venv/bin/python3 -m unittest -v test_dispatch_lifecycle.AdmissionDeadlineTest) > "$EV/nt2-admission-cmp-$side-r$round.log" 2>&1
    echo "cmp $side r$round RC=$? LOAD=$(cat /proc/loadavg)" >> "$EV/nt2-admission-cmp.meta"
  done
done
echo "cmp END_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$EV/nt2-admission-cmp.meta"
python3 -c "import shutil; shutil.rmtree('$H',ignore_errors=True); shutil.rmtree('$T',ignore_errors=True)"
echo CMP_DONE >> "$EV/nt2-admission-cmp.meta"
