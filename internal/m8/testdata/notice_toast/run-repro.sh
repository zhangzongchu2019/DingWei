#!/usr/bin/env bash
# S-NOTICE-TOAST item5 B1/B2 repro knives (repo knife convention: sources kept
# as .go.txt under testdata so the default build/gates stay green pre-fix).
# Expectation: go test rc=1 with BOTH named assertions failing
# (NOTICE_TOAST_B1_PROJECTION_LOST, NOTICE_TOAST_B2_RECONNECT_GAP).
# Lead-approved direction 甲 fixes the COMMON ROOT CAUSE on the View side
# (durable terminal reconciliation); the Hub-side publish gap pinned here is
# intentionally NOT changed in this slice and stays red by design. Hub-side
# hardening is registered as follow-up S-HUB-TERMINAL-EVENT-DURABILITY.
# The late-chain control is a regular green test
# (TestDeliveryACKV2LateAdmissionUnknownChainPublishesTurnProcessed).
set -u
cd "$(dirname "$0")/../../../.." || exit 2
DIR=internal/m8/testdata/notice_toast
B1=internal/m8/zz_notice_toast_b1_repro_test.go
B2=internal/m8/zz_notice_toast_b2_repro_test.go
cleanup() { rm -f "$B1" "$B2"; }
trap cleanup EXIT
cp "$DIR/b1_subview_empty_repro.go.txt" "$B1" || exit 2
cp "$DIR/b2_ring_rotation_repro.go.txt" "$B2" || exit 2
GOMAXPROCS=2 go test ./internal/m8 -run 'TestNoticeToastB1ConfirmedProcessedWithoutProjection|TestNoticeToastB2RingRotationLosesTurnProcessedAcrossSSEReconnect' -count=1 -v -timeout 120s
rc=$?
echo "NOTICE_TOAST_REPRO_RC=$rc"
exit "$rc"
