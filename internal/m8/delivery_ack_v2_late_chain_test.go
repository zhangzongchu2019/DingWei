package m8

import (
	"testing"
	"time"
)

func TestDeliveryACKV2LateAdmissionUnknownChainPublishesTurnProcessed(t *testing.T) {
	f := newACKV2Fixture(t, true)
	f.sendAndConfirm("queued", "", "", f.stamp)
	f.sendAndConfirm("admission_unknown", "", "", f.stamp)
	if d := f.record(); d.State != "admission_unknown" {
		t.Fatalf("expected admission_unknown, got %+v", d)
	}
	f.sendAndConfirm("injected", "late-turn", "", f.stamp.Add(time.Second))
	if d := f.record(); d.State != "injected" {
		t.Fatalf("injected after admission_unknown failed: %+v", d)
	}
	f.sendAndConfirm("processed", "late-turn", "completed", f.stamp.Add(2*time.Second))
	if d := f.record(); d.State != "processed" {
		t.Fatalf("processed after admission_unknown failed: %+v", d)
	}
	waitFor(t, time.Second, "turn_processed projection after late admission", func() bool {
		for _, ev := range f.updates() {
			if ev["delivery_stage"] == "turn_processed" && ev["turn_id"] == "late-turn" && metaInt(ev, "ack_protocol") == 2 {
				return true
			}
		}
		return false
	})
}
