package store

import (
	"context"
	"testing"
	"time"
)

func TestDeliveryCustodyPageAndACKCompareAndSwap(t *testing.T) {
	db, ctx, a, now := v2DeliveryFixture(t)
	if _, err := db.db.ExecContext(ctx, `UPDATE session_delivery SET target_agent_id='target',source_agent_id='source' WHERE id=?`, a.DeliveryID); err != nil {
		t.Fatal(err)
	}
	rows, err := db.ListUnreceivedSessionDeliveries(ctx, "", 100)
	if err != nil || len(rows) != 1 || rows[0].Envelope != "" || rows[0].TargetAgentID != "target" {
		t.Fatalf("DBP_CUSTODY_BOUNDED_METADATA: %+v %v", rows, err)
	}
	if _, err := db.ListUnreceivedSessionDeliveries(ctx, "", 101); err == nil {
		t.Fatal("DBP_CUSTODY_LIMIT")
	}
	expected := rows[0]
	wrong := expected
	wrong.TargetAgentID = "replacement"
	if _, changed, err := db.TerminateUnreceivedSessionDelivery(ctx, wrong, "outbound_permission_denied", now); err != nil || changed {
		t.Fatalf("DBP_CUSTODY_IMMUTABLE_TARGET: changed=%v err=%v", changed, err)
	}
	mustApplyACK(t, db, ctx, a, now)
	if d, changed, err := db.TerminateUnreceivedSessionDelivery(ctx, expected, "outbound_permission_denied", now.Add(time.Second)); err != nil || changed || d.State != "delivered" || d.DeliveredAt == nil {
		t.Fatalf("DBP_CUSTODY_CANNOT_ERASE_RECEIPT: %+v changed=%v err=%v", d, changed, err)
	}
	if rows, err := db.ListUnreceivedSessionDeliveries(ctx, "", 100); err != nil || len(rows) != 0 {
		t.Fatalf("DBP_CUSTODY_EXCLUDES_OWNED: %+v %v", rows, err)
	}
}

func TestDeliveryCustodyPermanentNoticeIsAtomicAndIdempotent(t *testing.T) {
	db, now := noticeFixture(t)
	d := noticeOriginal(t, db, "custody-terminal", "queued", "", now)
	if _, err := db.db.Exec(`UPDATE session_delivery SET target_agent_id='target' WHERE id=?`, d.ID); err != nil {
		t.Fatal(err)
	}
	d.TargetAgentID = "target"
	if _, err := db.db.Exec(`CREATE TRIGGER custody_notice_fault BEFORE INSERT ON session_delivery WHEN NEW.source_type='failure_notice' BEGIN SELECT RAISE(ABORT,'synthetic notice fault'); END`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := db.TerminateUnreceivedSessionDelivery(context.Background(), d, "outbound_permission_denied", now); err == nil {
		t.Fatal("DBP_CUSTODY_NOTICE_ATOMIC")
	}
	if got, _ := db.GetSessionDelivery(context.Background(), d.ID); got.State != "queued" {
		t.Fatalf("DBP_CUSTODY_PARTIAL_COMMIT: %+v", got)
	}
	if _, err := db.db.Exec(`DROP TRIGGER custody_notice_fault`); err != nil {
		t.Fatal(err)
	}
	ended, changed, err := db.TerminateUnreceivedSessionDelivery(context.Background(), d, "outbound_permission_denied", now)
	if err != nil || !changed || ended.State != "dead" || ended.LastError != "outbound_permission_denied" {
		t.Fatalf("DBP_CUSTODY_PERMANENT: %+v changed=%v err=%v", ended, changed, err)
	}
	if _, changed, err := db.TerminateUnreceivedSessionDelivery(context.Background(), d, "outbound_permission_denied", now); err != nil || changed {
		t.Fatalf("DBP_CUSTODY_IDEMPOTENT: %v %v", changed, err)
	}
	var n int
	db.db.QueryRow(`SELECT count(*) FROM session_delivery WHERE source_type='failure_notice'`).Scan(&n)
	if n != 1 {
		t.Fatalf("DBP_CUSTODY_NOTICE_ONCE: %d", n)
	}
	if _, _, err := db.TerminateUnreceivedSessionDelivery(context.Background(), d, "delivery_expired", now); err == nil {
		t.Fatal("DBP_CUSTODY_REJECTS_TRANSIENT_PROOF")
	}
}
