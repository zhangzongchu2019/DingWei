#!/bin/bash
# S-NOTICE-TOAST items 1-3 + 4/6 withdrawal knives (lead full-scope clarification
# 2026-12-06T10:53Z dw-dlv_94d832b5). Each knife: withdraw -> named gate RED on a
# named business assertion -> restore -> GREEN. Raw readings land beside this script.
set -u
ROOT="$(cd "$(dirname "$0")/../../../.." && pwd)"
cd "$ROOT" || exit 1
OUT="$ROOT/docs/reviews/notice-toast-impl-20261206/evidence"
export NODE_PATH=/home/is3/pwrun/node_modules
export PLAYWRIGHT_BROWSERS_PATH=/home/is3/.cache/ms-playwright
export PW_WEBKIT_EXECUTABLE=/home/is3/wk-libs/webkit-wrapper.sh
export GIO_EXTRA_MODULES=/tmp/r67supp-h2-tls/gio
RENDERER=view-service/renderer-canary-sse.html
BK="$(mktemp -d)"
cp "$RENDERER" "$BK/renderer.html"
restore() { cp "$BK/renderer.html" "$RENDERER"; }
trap restore EXIT
FAILURES=0
note() { echo "$@" | tee -a "$OUT/nt-ui-knives-summary.txt"; }
: > "$OUT/nt-ui-knives-summary.txt"
expect_red() { local name="$1" log="$2" marker="$3"; if grep -q "$marker" "$log"; then note "KNIFE $name RED-ON-NAMED-ASSERTION ok ($marker)"; else note "KNIFE $name MISSING-MARKER FAIL ($marker)"; FAILURES=$((FAILURES+1)); fi; }
expect_rc() { local name="$1" log="$2" rc="$3" want="$4"; if [ "$rc" = "$want" ]; then note "KNIFE $name rc=$rc ok"; else note "KNIFE $name rc=$rc want=$want FAIL ($log)"; FAILURES=$((FAILURES+1)); fi; }
withdraw() { python3 - "$RENDERER" "$1" "$2" <<'PY'
import sys
path, old, new = sys.argv[1], sys.argv[2], sys.argv[3]
text = open(path, encoding='utf-8').read()
assert text.count(old) == 1, f'expected exactly 1 occurrence, got {text.count(old)}'
open(path, 'w', encoding='utf-8').write(text.replace(old, new))
PY
}
ui_run() { node view-service/notice-toast-ui-regression.js "$@"; }
note "=== nt-ui knives start $(date -u +%FT%TZ) commit=$(git rev-parse HEAD) ==="

# K1 modal-restore: role back to alertdialog + steal focus to close button.
withdraw "box.setAttribute('role', 'status');" "box.setAttribute('role', 'alertdialog');"
withdraw "n6FailureNoticeRegion.appendChild(box);" "n6FailureNoticeRegion.appendChild(box);
        close.focus({ preventScroll: true });"
ui_run > "$OUT/knife-nt-modal-chromium.log" 2>&1; RC=$?
expect_rc nt-modal-chromium "$OUT/knife-nt-modal-chromium.log" "$RC" 2
expect_red nt-modal-chromium "$OUT/knife-nt-modal-chromium.log" 'FAIL NT_TOAST_NON_MODAL'
ui_run --webkit > "$OUT/knife-nt-modal-webkit.log" 2>&1; RC=$?
expect_rc nt-modal-webkit "$OUT/knife-nt-modal-webkit.log" "$RC" 2
expect_red nt-modal-webkit "$OUT/knife-nt-modal-webkit.log" 'FAIL NT_TOAST_NON_MODAL'
restore
ui_run > "$OUT/knife-nt-modal-restore.log" 2>&1; RC=$?
expect_rc nt-modal-restore "$OUT/knife-nt-modal-restore.log" "$RC" 0

# K2 merge-off: group key falls back to per-notice id (no same-source merge).
withdraw "const groupKey = sourceId || ('notice:' + id);" "const groupKey = 'notice:' + id;"
ui_run > "$OUT/knife-nt-merge-chromium.log" 2>&1; RC=$?
expect_rc nt-merge-chromium "$OUT/knife-nt-merge-chromium.log" "$RC" 2
expect_red nt-merge-chromium "$OUT/knife-nt-merge-chromium.log" 'FAIL NT_TOAST_MERGE_SAME_SOURCE'
ui_run --webkit > "$OUT/knife-nt-merge-webkit.log" 2>&1; RC=$?
expect_rc nt-merge-webkit "$OUT/knife-nt-merge-webkit.log" "$RC" 2
expect_red nt-merge-webkit "$OUT/knife-nt-merge-webkit.log" 'FAIL NT_TOAST_MERGE_SAME_SOURCE'
restore
ui_run > "$OUT/knife-nt-merge-restore.log" 2>&1; RC=$?
expect_rc nt-merge-restore "$OUT/knife-nt-merge-restore.log" "$RC" 0

# K3 timer-off: auto-dismiss timer never armed.
withdraw "function armN6FailureBubbleTimer(groupKey) {" "function armN6FailureBubbleTimer(groupKey) { if (groupKey) return;"
ui_run > "$OUT/knife-nt-timer-chromium.log" 2>&1; RC=$?
expect_rc nt-timer-chromium "$OUT/knife-nt-timer-chromium.log" "$RC" 2
expect_red nt-timer-chromium "$OUT/knife-nt-timer-chromium.log" 'FAIL NT_TOAST_AUTO_DISMISS_15S'
ui_run --webkit > "$OUT/knife-nt-timer-webkit.log" 2>&1; RC=$?
expect_rc nt-timer-webkit "$OUT/knife-nt-timer-webkit.log" "$RC" 2
expect_red nt-timer-webkit "$OUT/knife-nt-timer-webkit.log" 'FAIL NT_TOAST_AUTO_DISMISS_15S'
restore
ui_run > "$OUT/knife-nt-timer-restore.log" 2>&1; RC=$?
expect_rc nt-timer-restore "$OUT/knife-nt-timer-restore.log" "$RC" 0

# K4 dock-off: renderError no longer appends the dock card (B record removed).
withdraw "content.innerHTML = \`\${escapeHtml(text)}<div class=\"subtitle\">\${escapeHtml(ev.data?.code || '')}</div>\`;
      appendDockCard('activity', card);" "content.innerHTML = \`\${escapeHtml(text)}<div class=\"subtitle\">\${escapeHtml(ev.data?.code || '')}</div>\`;
      void card;"
ui_run > "$OUT/knife-nt-dock-chromium.log" 2>&1; RC=$?
expect_rc nt-dock-chromium "$OUT/knife-nt-dock-chromium.log" "$RC" 2
expect_red nt-dock-chromium "$OUT/knife-nt-dock-chromium.log" 'FAIL NT_TOAST_B_DOCK_RECORD'
node view-service/renderer-failure-dock-regression.js > "$OUT/knife-nt-dock-failure-dock.log" 2>&1; RC=$?
expect_rc nt-dock-failure-dock "$OUT/knife-nt-dock-failure-dock.log" "$RC" 2
ui_run --webkit > "$OUT/knife-nt-dock-webkit.log" 2>&1; RC=$?
expect_rc nt-dock-webkit "$OUT/knife-nt-dock-webkit.log" "$RC" 2
expect_red nt-dock-webkit "$OUT/knife-nt-dock-webkit.log" 'FAIL NT_TOAST_B_DOCK_RECORD'
restore
ui_run > "$OUT/knife-nt-dock-restore.log" 2>&1; RC=$?
expect_rc nt-dock-restore "$OUT/knife-nt-dock-restore.log" "$RC" 0

# K5 sidebar-off: unknown entries stay in the message stream (no sidebar move).
withdraw "const target = toSidebar ? dockSections.get('unconfirmed').list : waitingList;" "const target = waitingList;"
ui_run > "$OUT/knife-nt-sidebar-chromium.log" 2>&1; RC=$?
expect_rc nt-sidebar-chromium "$OUT/knife-nt-sidebar-chromium.log" "$RC" 2
expect_red nt-sidebar-chromium "$OUT/knife-nt-sidebar-chromium.log" 'FAIL NT_SIDEBAR_UNKNOWN_MOVED'
ui_run --webkit > "$OUT/knife-nt-sidebar-webkit.log" 2>&1; RC=$?
expect_rc nt-sidebar-webkit "$OUT/knife-nt-sidebar-webkit.log" "$RC" 2
expect_red nt-sidebar-webkit "$OUT/knife-nt-sidebar-webkit.log" 'FAIL NT_SIDEBAR_UNKNOWN_MOVED'
restore
ui_run > "$OUT/knife-nt-sidebar-restore.log" 2>&1; RC=$?
expect_rc nt-sidebar-restore "$OUT/knife-nt-sidebar-restore.log" "$RC" 0

note "=== nt-ui knives end $(date -u +%FT%TZ) failures=$FAILURES ==="
exit "$FAILURES"
