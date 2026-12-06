#!/bin/bash
# S-NOTICE-TOAST item5 甲 withdrawal knives (lead ruling 2026-12-06T06:5xZ).
# Each knife: apply withdrawal -> named gate must go RED on a named business
# assertion -> restore -> gate GREEN. Raw readings land beside this script.
set -u
ROOT="$(cd "$(dirname "$0")/../../../.." && pwd)"
cd "$ROOT" || exit 1
OUT="$ROOT/docs/reviews/notice-toast-impl-20261206/evidence"
export NODE_PATH=/home/is3/pwrun/node_modules
export PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh
export GIO_EXTRA_MODULES=/tmp/r67supp-h2-tls/gio
export GOMAXPROCS=2
RENDERER=view-service/renderer-canary-sse.html
STORE=internal/store/session_delivery_reconciliation.go
M8=internal/m8/session_delivery_reconciliation.go
BK="$(mktemp -d)"
cp "$RENDERER" "$BK/renderer.html"
cp "$STORE" "$BK/store.go"
cp "$M8" "$BK/m8.go"
restore() { cp "$BK/renderer.html" "$RENDERER"; cp "$BK/store.go" "$STORE"; cp "$BK/m8.go" "$M8"; }
trap restore EXIT
FAILURES=0
note() { echo "$@" | tee -a "$OUT/item5-knives-summary.txt"; }
: > "$OUT/item5-knives-summary.txt"

expect_red() { # name logfile expected_marker
  local name="$1" log="$2" marker="$3"
  if grep -q "$marker" "$log"; then note "KNIFE $name RED-ON-NAMED-ASSERTION ok ($marker)"; else note "KNIFE $name MISSING-MARKER FAIL ($marker)"; FAILURES=$((FAILURES+1)); fi
}
expect_rc() { # name logfile rc expected
  local name="$1" log="$2" rc="$3" want="$4"
  if [ "$rc" = "$want" ]; then note "KNIFE $name rc=$rc ok"; else note "KNIFE $name rc=$rc want=$want FAIL ($log)"; FAILURES=$((FAILURES+1)); fi
}

note "=== item5 knives start $(date -u +%FT%TZ) commit=$(git rev-parse HEAD) ==="

# K1 heal-off: remove both healing call sites (auto + manual panel).
python3 - "$RENDERER" <<'PY'
import sys
path = sys.argv[1]
text = open(path, encoding='utf-8').read()
a = 'healWaitingDeliveriesFromReconciliation(payload);'
b = 'healWaitingDeliveriesFromReconciliation(await response.json());'
assert text.count(a) == 1 and text.count(b) == 1
text = text.replace(a, 'void payload;').replace(b, 'await response.json();')
open(path, 'w', encoding='utf-8').write(text)
PY
node view-service/notice-toast-reconcile-regression.js > "$OUT/knife-heal-off-chromium.log" 2>&1; RC=$?
expect_rc heal-off-chromium "$OUT/knife-heal-off-chromium.log" "$RC" 2
expect_red heal-off-chromium "$OUT/knife-heal-off-chromium.log" 'FAIL NOTICE_TOAST_AUTO_HEAL_EXAMPLE1_CLASS'
expect_red heal-off-chromium "$OUT/knife-heal-off-chromium.log" 'FAIL NOTICE_TOAST_MANUAL_PANEL_HEAL'
node view-service/notice-toast-reconcile-regression.js --webkit > "$OUT/knife-heal-off-webkit.log" 2>&1; RC=$?
expect_rc heal-off-webkit "$OUT/knife-heal-off-webkit.log" "$RC" 2
expect_red heal-off-webkit "$OUT/knife-heal-off-webkit.log" 'FAIL NOTICE_TOAST_AUTO_HEAL_EXAMPLE1_CLASS'
node view-service/notice-toast-healing-gap-probe.js > "$OUT/knife-heal-off-probe.log" 2>&1; RC=$?
expect_rc heal-off-probe "$OUT/knife-heal-off-probe.log" "$RC" 2
expect_red heal-off-probe "$OUT/knife-heal-off-probe.log" 'FAIL NOTICE_TOAST_HEALING_GAP'
restore
node view-service/notice-toast-reconcile-regression.js > "$OUT/knife-heal-restore-chromium.log" 2>&1; RC=$?
expect_rc heal-restore-chromium "$OUT/knife-heal-restore-chromium.log" "$RC" 0
node view-service/notice-toast-healing-gap-probe.js > "$OUT/knife-heal-restore-probe.log" 2>&1; RC=$?
expect_rc heal-restore-probe "$OUT/knife-heal-restore-probe.log" "$RC" 0

# K2 freq-off: remove the 60s throttle guard.
python3 - "$RENDERER" <<'PY'
import sys
path = sys.argv[1]
text = open(path, encoding='utf-8').read()
a = 'if(now-noticeReconcileLastFetchAt<NOTICE_RECONCILE_MIN_INTERVAL_MS)return;'
assert text.count(a) == 1
open(path, 'w', encoding='utf-8').write(text.replace(a, ''))
PY
node view-service/notice-toast-reconcile-regression.js > "$OUT/knife-freq-off-chromium.log" 2>&1; RC=$?
expect_rc freq-off-chromium "$OUT/knife-freq-off-chromium.log" "$RC" 2
expect_red freq-off-chromium "$OUT/knife-freq-off-chromium.log" 'FAIL NOTICE_TOAST_RECONCILE_FREQUENCY_GUARD'
node view-service/notice-toast-reconcile-regression.js --webkit > "$OUT/knife-freq-off-webkit.log" 2>&1; RC=$?
expect_rc freq-off-webkit "$OUT/knife-freq-off-webkit.log" "$RC" 2
expect_red freq-off-webkit "$OUT/knife-freq-off-webkit.log" 'FAIL NOTICE_TOAST_RECONCILE_FREQUENCY_GUARD'
restore
node view-service/notice-toast-reconcile-regression.js > "$OUT/knife-freq-restore-chromium.log" 2>&1; RC=$?
expect_rc freq-restore-chromium "$OUT/knife-freq-restore-chromium.log" "$RC" 0

# K3 crossseat-off: drop seat scoping from the store query (auth boundary).
python3 - "$STORE" <<'PY'
import sys
path = sys.argv[1]
text = open(path, encoding='utf-8').read()
a = 'WHERE key_id=? AND session_name=? AND archived_at IS NULL'
assert text.count(a) == 1
open(path, 'w', encoding='utf-8').write(text.replace(a, 'WHERE key_id=? AND (session_name=? OR 1=1) AND archived_at IS NULL'))
PY
go test ./internal/m8 -run 'TestSessionDeliveryReconciliationNoticeToastTerminalFieldsAndIDsFilter' -count=1 > "$OUT/knife-crossseat-off.log" 2>&1; RC=$?
expect_rc crossseat-off "$OUT/knife-crossseat-off.log" "$RC" 1
expect_red crossseat-off "$OUT/knife-crossseat-off.log" 'cross-seat ID must not be fetchable'
restore
go test ./internal/m8 -run 'TestSessionDeliveryReconciliationNoticeToastTerminalFieldsAndIDsFilter' -count=1 > "$OUT/knife-crossseat-restore.log" 2>&1; RC=$?
expect_rc crossseat-restore "$OUT/knife-crossseat-restore.log" "$RC" 0

# K4 idsfilter-off: drop the optional ids filter skip.
python3 - "$M8" <<'PY'
import sys
path = sys.argv[1]
text = open(path, encoding='utf-8').read()
a = 'if len(idFilter) > 0 && !idFilter[row.DeliveryID] {'
assert text.count(a) == 1
open(path, 'w', encoding='utf-8').write(text.replace(a, 'if false && !idFilter[row.DeliveryID] {'))
PY
go test ./internal/m8 -run 'TestSessionDeliveryReconciliationNoticeToastTerminalFieldsAndIDsFilter' -count=1 > "$OUT/knife-idsfilter-off.log" 2>&1; RC=$?
expect_rc idsfilter-off "$OUT/knife-idsfilter-off.log" "$RC" 1
expect_red idsfilter-off "$OUT/knife-idsfilter-off.log" 'ids filter wrong'
restore
go test ./internal/m8 -run 'TestSessionDeliveryReconciliationNoticeToastTerminalFieldsAndIDsFilter' -count=1 > "$OUT/knife-idsfilter-restore.log" 2>&1; RC=$?
expect_rc idsfilter-restore "$OUT/knife-idsfilter-restore.log" "$RC" 0

note "=== item5 knives end $(date -u +%FT%TZ) failures=$FAILURES ==="
exit "$FAILURES"
