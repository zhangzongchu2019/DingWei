package m8

import (
	"testing"
	"time"
)

func TestP2DDeliveryUpdateUsesPublicStatusProjection(t *testing.T) {
	now := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, stored, reason, publicState string
		terminal                          any
		withdrawn                         bool
	}{
		{name: "withdrawing", stored: "withdrawing", publicState: "withdrawing"},
		{name: "withdrawn", stored: "withdrawn", publicState: "withdrawn", terminal: "withdrawn_by_sender", withdrawn: true},
		{name: "dead_public_reason", stored: "dead", reason: "sub_agent_not_found", publicState: "dead", terminal: "sub_agent_not_found"},
		{name: "dead_private_reason", stored: "dead", reason: "SQL /private/target", publicState: "dead"},
		{name: "unknown_storage_enum", stored: "future_private_state", publicState: "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			event := deliveryUpdateEventWithPublicState("msg", "dw-dlv_0123456789abcdef0123456789abcdef", tc.stored, "helper_received", "", tc.reason, now, true)
			if event["delivery_state"] != tc.publicState || event["terminal_reason"] != tc.terminal || event["withdrawn"] != tc.withdrawn {
				t.Fatalf("P2D_CONSOLE_PUBLIC_STATUS got state=%#v reason=%#v withdrawn=%#v", event["delivery_state"], event["terminal_reason"], event["withdrawn"])
			}
			if position, present := event["queue_position"]; !present || position != nil {
				t.Fatalf("P2D_CONSOLE_UNKNOWN_QUEUE_NOT_ZERO position=%#v present=%t", position, present)
			}
		})
	}
}

func TestP2DWithdrawResultWireKeepsLegacyShape(t *testing.T) {
	id := "dw-dlv_0123456789abcdef0123456789abcdef"
	for _, tc := range []struct {
		status        string
		ok, withdrawn bool
	}{
		{status: "withdrawn", ok: true, withdrawn: true},
		{status: "already_withdrawn", ok: true, withdrawn: true},
		{status: "withdrawing"},
		{status: "not_withdrawable"},
		{status: "upgrade_required"},
		{status: "denied"},
		{status: "unknown"},
	} {
		t.Run(tc.status, func(t *testing.T) {
			got := deliveryWithdrawResult(tc.status, id)
			if len(got) != 4 || got["ok"] != tc.ok || got["withdrawn"] != tc.withdrawn {
				t.Fatalf("P2D_WITHDRAW_LEGACY_WIRE_RESULT %#v", got)
			}
			if _, present := got["delivery_state"]; present {
				t.Fatalf("P2D_OLD_HELPER_CLOSED_SET_BROKEN %#v", got)
			}
		})
	}
}
