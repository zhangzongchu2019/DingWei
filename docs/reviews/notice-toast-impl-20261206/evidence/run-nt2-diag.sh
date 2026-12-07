#!/bin/bash
# Quiet isolated diagnostics after nt2 first chain: retry-role fixture fix verify
# + AdmissionDeadlineTest (O-ADMISSION-WINDOW class) 3 rounds x both profiles.
set -u
ROOT=/home/is3/dw-notice-toast-impl
EV=$ROOT/docs/reviews/notice-toast-impl-20261206/evidence
cd "$ROOT" || exit 1
H=$(mktemp -d /tmp/qwnt2dh.XXXX); T=$(mktemp -d /tmp/qwnt2dt.XXXX)
BASE="PATH=/opt/dingwei/sessionhelper-venv/bin:/usr/local/bin:/usr/bin:/bin HOME=$H TMPDIR=$T LANG=C.UTF-8 TZ=UTC GOMAXPROCS=2"
echo "diag START_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg) SOURCE=$(git rev-parse HEAD)" >> "$EV/nt2-diag.meta"
env -i $BASE NODE_PATH=/home/is3/pwrun/node_modules PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright node view-service/renderer-retry-role-regression.js > "$EV/nt2-diag-retry-role.log" 2>&1
echo "retry-role RC=$? LOAD=$(cat /proc/loadavg)" >> "$EV/nt2-diag.meta"
for profile in claude codex; do
  for round in 1 2 3; do
    (cd tools/sessionhelper/tests && env -i $BASE PYTHONPATH="$ROOT/tools/sessionhelper:$ROOT/view-service" SH_DRIVER=$profile HELPER_TEST_DRIVER=$profile SH_PROVISION_NO_EXIT=1 /opt/dingwei/sessionhelper-venv/bin/python3 -m unittest -v test_dispatch_lifecycle.AdmissionDeadlineTest) > "$EV/nt2-diag-admission-$profile-r$round.log" 2>&1
    echo "admission $profile r$round RC=$? LOAD=$(cat /proc/loadavg)" >> "$EV/nt2-diag.meta"
  done
done
echo "diag END_UTC=$(date -u +%FT%TZ) LOAD=$(cat /proc/loadavg)" >> "$EV/nt2-diag.meta"
python3 -c "import shutil; shutil.rmtree('$H',ignore_errors=True); shutil.rmtree('$T',ignore_errors=True)"
echo DIAG_DONE >> "$EV/nt2-diag.meta"
