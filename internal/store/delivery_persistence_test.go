package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// New contract: age/retry observations are not proof of permanent non-delivery.
func TestDeliveryPersistenceTransportAgeDoesNotTerminate(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	d := model.SessionDelivery{ID: "dw-dlv_persistence_age", KeyID: "persist-owner", SessionName: "offline", Envelope: `{"id":"persist-message"}`, SourceMessageID: "persist-message", CreatedAt: now.Add(-48 * time.Hour)}
	if err := db.EnqueueSessionDelivery(ctx, d); err != nil {
		t.Fatal(err)
	}
	ended, err := db.ExpireSessionDeliveries(ctx, d.KeyID, d.SessionName, now)
	if err != nil {
		t.Fatal(err)
	}
	got, err := db.GetSessionDelivery(ctx, d.ID)
	if err != nil || got == nil || got.State != "queued" || len(ended) != 0 {
		t.Fatalf("DBP_TRANSPORT_TTL_MUST_NOT_TERMINATE: got=%+v ended=%d err=%v", got, len(ended), err)
	}
	claimed, err := db.ClaimSessionDelivery(ctx, d.KeyID, d.SessionName, now.Add(time.Minute))
	if err != nil || claimed == nil || claimed.ID != d.ID || claimed.SourceMessageID != d.SourceMessageID {
		t.Fatalf("DBP_RESUME_ORIGINAL_ID: %+v %v", claimed, err)
	}
}

func TestDeliveryPersistenceRetryBudgetDoesNotTerminate(t *testing.T) {
	db, ctx, id := newFailedCapDB(t)
	now := time.Now().UTC()
	for n := 1; n <= 35; n++ {
		dead, count, next, err := db.FailSessionDeliveryRetryable(ctx, id, "cli_FAKE0000000", now, 2*time.Second, 300*time.Second, 30)
		if err != nil || dead || count != n || next.IsZero() || next.Sub(now) > 300*time.Second {
			t.Fatalf("DBP_RETRY_BUDGET_MUST_NOT_TERMINATE: n=%d dead=%v count=%d next=%v err=%v", n, dead, count, next, err)
		}
	}
	got, err := db.GetSessionDelivery(context.Background(), id)
	if err != nil || got == nil || got.State != "queued" {
		t.Fatalf("DBP_RETRY_PERSISTED: %+v %v", got, err)
	}
}

func TestDeliveryPersistenceCapabilityWaitNeedsRealNegotiation(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	for _, d := range []model.SessionDelivery{
		{ID: "waiting", KeyID: "k", SessionName: "seat", Envelope: `{}`, State: "capability_pending", Provenance: "capability_pending_ack_v1", CreatedAt: now.Add(-365 * 24 * time.Hour)},
		{ID: "historic", KeyID: "k", SessionName: "seat", Envelope: `{}`, State: "dead", LastError: "delivery_capability_unconfirmed_expired", Provenance: "capability_pending_ack_v1", CreatedAt: now.Add(-365 * 24 * time.Hour)},
	} {
		if err := db.EnqueueSessionDelivery(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
	ended, err := db.ExpireCapabilityPendingSessionDeliveries(ctx, now)
	if err != nil || len(ended) != 0 {
		t.Fatalf("DBP_CAPABILITY_WAIT: ended=%+v err=%v", ended, err)
	}
	if d, _ := db.GetSessionDelivery(ctx, "waiting"); d.State != "capability_pending" {
		t.Fatalf("DBP_CAPABILITY_NOT_TIMEOUT: %+v", d)
	}
	if d, err := db.ClaimSessionDelivery(ctx, "k", "seat", now); err != nil || d != nil {
		t.Fatalf("DBP_CAPABILITY_REQUIRED: %+v %v", d, err)
	}
	if dead, err := db.ResolveCapabilityPendingSessionDeliveries(ctx, "k", "seat", true, now); err != nil || len(dead) != 0 {
		t.Fatalf("DBP_LATE_CAPABILITY_RESUMES: %+v %v", dead, err)
	}
	d, err := db.ClaimSessionDelivery(ctx, "k", "seat", now)
	if err != nil || d == nil || d.ID != "waiting" {
		t.Fatalf("DBP_LATE_CAPABILITY_ORIGINAL: %+v %v", d, err)
	}
	if old, _ := db.GetSessionDelivery(ctx, "historic"); old.State != "dead" || old.LastError != "delivery_capability_unconfirmed_expired" {
		t.Fatalf("DBP_OLD_DEAD_INERT: %+v", old)
	}
}

func TestDeliveryPersistenceQueueFullKeepsOriginalGenerationAndDeadline(t *testing.T) {
	db, ctx, a, now := v2DeliveryFixture(t)
	failure := a
	failure.Phase = "failed"
	failure.FailureReason = "queue_full"
	queued, changed, err := db.ApplySessionDeliveryACK(ctx, failure, now)
	if err != nil || !changed || queued.State != "queued" || queued.LastError != "queue_full" || queued.AckGeneration != a.Generation || queued.DeliveredAt != nil || queued.InjectedAt != nil {
		t.Fatalf("DBP_PRESSURE_NOT_TERMINAL: %+v changed=%v err=%v", queued, changed, err)
	}
	deadline := queued.NextAttemptAt
	again, changed, err := db.ApplySessionDeliveryACK(ctx, failure, now.Add(10*time.Second))
	if err != nil || changed || !again.NextAttemptAt.Equal(deadline) {
		t.Fatalf("DBP_PRESSURE_REPLAY_NO_RENEWAL: %+v changed=%v err=%v", again, changed, err)
	}
	if d, err := db.ClaimSessionDelivery(ctx, a.KeyID, a.SessionName, now.Add(time.Second)); err != nil || d != nil {
		t.Fatalf("DBP_PRESSURE_BACKOFF: %+v %v", d, err)
	}
	d, err := db.ClaimSessionDelivery(ctx, a.KeyID, a.SessionName, now.Add(16*time.Second))
	if err != nil || d == nil || d.ID != a.DeliveryID || d.AckGeneration != 1 {
		t.Fatalf("DBP_PRESSURE_RESUME_ID: %+v %v", d, err)
	}
	// A rejected retry and its delayed persisted receipt can cross on the wire.
	if _, _, err := db.ApplySessionDeliveryACK(ctx, failure, now.Add(17*time.Second)); err != nil {
		t.Fatal(err)
	}
	mustApplyACK(t, db, ctx, a, now.Add(18*time.Second))
	if _, _, err := db.ApplySessionDeliveryACK(ctx, failure, now.Add(19*time.Second)); err == nil {
		t.Fatal("DBP_LATE_PRESSURE_CANNOT_REGRESS_RECEIPT")
	}
	got, _ := db.GetSessionDelivery(ctx, a.DeliveryID)
	if got.State != "delivered" || got.DeliveredAt == nil || got.AckGeneration != 1 {
		t.Fatalf("DBP_DURABLE_STAGE_PRESERVED: %+v", got)
	}
	var notices int
	if err := db.db.QueryRowContext(ctx, `SELECT count(*) FROM session_delivery WHERE source_type='failure_notice'`).Scan(&notices); err != nil || notices != 0 {
		t.Fatalf("DBP_PRESSURE_NO_FAILURE_NOTICE: count=%d err=%v", notices, err)
	}
}

func TestDeliveryPersistenceNeverReplaysV2OwnedOrUnknown(t *testing.T) {
	for _, phase := range []string{"delivered", "injected", "admission_unknown"} {
		t.Run(phase, func(t *testing.T) {
			db, ctx, a, now := v2DeliveryFixture(t)
			mustApplyACK(t, db, ctx, a, now)
			if phase != "delivered" {
				a.Phase = phase
				if phase == "injected" {
					a.TurnID = "original-turn"
				}
				mustApplyACK(t, db, ctx, a, now.Add(time.Second))
			}
			original, _ := db.GetSessionDelivery(ctx, a.DeliveryID)
			future := now.Add(365 * 24 * time.Hour)
			if _, err := db.ExpireSessionDeliveries(ctx, a.KeyID, a.SessionName, future); err != nil {
				t.Fatal(err)
			}
			if _, err := db.SweepSessionDeliveryFailures(ctx, future); err != nil {
				t.Fatal(err)
			}
			if _, err := db.ReleaseSessionDeliveryLeases(ctx, a.KeyID, a.SessionName, "reconnect", future); err != nil {
				t.Fatal(err)
			}
			if _, n, next, err := db.FailSessionDeliveryRetryable(ctx, a.DeliveryID, "cli_FAKE0000000", future, time.Second, time.Minute, 1); err != nil || n != 0 || !next.IsZero() {
				t.Fatalf("DBP_V2_ACK_OWNS_REPLAY: failed=%d next=%v err=%v", n, next, err)
			}
			if err := db.UpdateSessionDelivery(ctx, a.DeliveryID, "dead", "queue_full", future); err != nil {
				t.Fatal(err)
			}
			if d, err := db.ClaimSessionDelivery(ctx, a.KeyID, a.SessionName, future); err != nil || d != nil {
				t.Fatalf("DBP_UNKNOWN_NO_NATIVE_REPLAY: %+v %v", d, err)
			}
			got, _ := db.GetSessionDelivery(ctx, a.DeliveryID)
			if got.State != original.State || got.TurnID != original.TurnID || got.AckGeneration != original.AckGeneration || got.LastError != original.LastError {
				t.Fatalf("DBP_NO_STAGE_REGRESSION: before=%+v after=%+v", original, got)
			}
		})
	}
}

func TestDeliveryPersistenceOldDeadOnlyInventoryNoResurrection(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	for _, reason := range []string{"delivery_expired", "retry_exhausted", "delivery_capability_unconfirmed_expired", "queue_full"} {
		d := model.SessionDelivery{ID: "old-" + reason, KeyID: "k", SessionName: "seat", Envelope: `{}`, State: "dead", LastError: reason, SourceType: "session_inbound", CreatedAt: now.Add(-time.Hour)}
		if err := db.EnqueueSessionDelivery(ctx, d); err != nil {
			t.Fatal(err)
		}
		if err := db.UpdateSessionDelivery(ctx, d.ID, "dead", reason, now); err != nil {
			t.Fatal(err)
		}
		if _, n, next, err := db.FailSessionDeliveryRetryable(ctx, d.ID, "temporary", now, time.Second, time.Minute, 1); err != nil || n != 0 || !next.IsZero() {
			t.Fatalf("DBP_DEAD_NO_RETRY: %d %v %v", n, next, err)
		}
	}
	if ended, err := db.SweepSessionDeliveryFailures(ctx, now); err != nil || len(ended) != 0 {
		t.Fatalf("DBP_INVENTORY_ONLY: %+v %v", ended, err)
	}
	if _, err := db.ResolveCapabilityPendingSessionDeliveries(ctx, "k", "seat", true, now); err != nil {
		t.Fatal(err)
	}
	if d, err := db.ClaimSessionDelivery(ctx, "k", "seat", now); err != nil || d != nil {
		t.Fatalf("DBP_OLD_DEAD_CANNOT_CLAIM: %+v %v", d, err)
	}
	var total, dead int
	if err := db.db.QueryRowContext(ctx, `SELECT count(*),sum(CASE WHEN state='dead' THEN 1 ELSE 0 END) FROM session_delivery`).Scan(&total, &dead); err != nil || total != 4 || dead != 4 {
		t.Fatalf("DBP_OLD_FACTS_PRESERVED: total=%d dead=%d err=%v", total, dead, err)
	}
}

func TestDeliveryPersistenceReopenKeepsOriginalAndOwnedFacts(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "restart.db")
	db, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Migrate(ctx); err != nil {
		db.Close()
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, d := range []model.SessionDelivery{
		{ID: "restart-original", KeyID: "k", SessionName: "seat", SourceMessageID: "source-original", Envelope: `{}`, State: "queued", CreatedAt: now.Add(-48 * time.Hour)},
		{ID: "restart-historic", KeyID: "k", SessionName: "seat", SourceMessageID: "source-historic", Envelope: `{}`, State: "dead", LastError: "delivery_expired", CreatedAt: now.Add(-48 * time.Hour)},
		{ID: "restart-owned", KeyID: "k", SessionName: "seat", SourceMessageID: "source-owned", Envelope: `{}`, State: "queued", CreatedAt: now.Add(-48 * time.Hour)},
	} {
		if err = db.EnqueueSessionDelivery(ctx, d); err != nil {
			db.Close()
			t.Fatal(err)
		}
	}
	if _, err = db.db.ExecContext(ctx, `UPDATE session_delivery SET ack_protocol=2,ack_generation=7,processing_mode='driver' WHERE id IN ('restart-original','restart-owned')`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err = db.db.ExecContext(ctx, `UPDATE session_delivery SET state='admission_unknown',delivered_at=?,last_error='model_admission_unknown' WHERE id='restart-owned'`, now.Format(time.RFC3339Nano)); err != nil {
		db.Close()
		t.Fatal(err)
	}
	for i := 0; i < 35; i++ {
		if _, _, _, err = db.FailSessionDeliveryRetryable(ctx, "restart-original", "cli_FAKE0000000", now, time.Second, time.Minute, 30); err != nil {
			db.Close()
			t.Fatal(err)
		}
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	at := now.Add(72 * time.Hour)
	if _, err = db.SweepSessionDeliveryFailures(ctx, at); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ReleaseSessionDeliveryLeases(ctx, "k", "seat", "restart", at); err != nil {
		t.Fatal(err)
	}
	original, err := db.ClaimSessionDelivery(ctx, "k", "seat", at)
	if err != nil || original == nil || original.ID != "restart-original" || original.SourceMessageID != "source-original" || original.AckProtocol != 2 || original.AckGeneration != 7 {
		t.Fatalf("DBP_REAL_REOPEN_ORIGINAL: %+v %v", original, err)
	}
	var failures int
	if err = db.db.QueryRowContext(ctx, `SELECT failed_count FROM session_delivery WHERE id='restart-original'`).Scan(&failures); err != nil || failures != 35 {
		t.Fatalf("restart failed count=%d err=%v", failures, err)
	}
	owned, _ := db.GetSessionDelivery(ctx, "restart-owned")
	if owned == nil || owned.State != "admission_unknown" || owned.DeliveredAt == nil || owned.AckGeneration != 7 {
		t.Fatalf("DBP_REOPEN_NO_NATIVE_REPLAY: %+v", owned)
	}
	old, _ := db.GetSessionDelivery(ctx, "restart-historic")
	if old == nil || old.State != "dead" {
		t.Fatalf("DBP_REOPEN_NO_RESURRECTION: %+v", old)
	}
	if d, err := db.ClaimSessionDelivery(ctx, "k", "seat", at); err != nil || d != nil {
		t.Fatalf("DBP_REOPEN_OWNED_NOT_CLAIMABLE: %+v %v", d, err)
	}
}

func TestDeliveryPersistenceLegacyNonretryableUnknownCannotReplay(t *testing.T) {
	db, ctx, id := newFailedCapDB(t)
	now := time.Now().UTC()
	if err := db.UpdateSessionDelivery(ctx, id, "admission_unknown", "legacy_admission_unknown", now); err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{"hold", "retry", "busy", "disconnect"} {
		switch state {
		case "retry":
			if _, _, _, err := db.FailSessionDeliveryRetryable(ctx, id, "cli_FAKE0000000", now, time.Second, time.Minute, 30); err != nil {
				t.Fatal(err)
			}
		case "busy":
			if err := db.UpdateSessionDeliveryBusy(ctx, id, "late_busy", now); err != nil {
				t.Fatal(err)
			}
		case "disconnect":
			if _, err := db.ReleaseSessionDeliveryLeases(ctx, "k", "seat", "disconnect", now); err != nil {
				t.Fatal(err)
			}
		}
		got, err := db.GetSessionDelivery(ctx, id)
		if err != nil || got == nil || got.State != "admission_unknown" || got.LastError != "legacy_admission_unknown" {
			t.Fatalf("DBP_LEGACY_UNKNOWN_NO_AUTOREPLAY %s: %+v %v", state, got, err)
		}
		if claimed, err := db.ClaimSessionDelivery(ctx, got.KeyID, got.SessionName, now.Add(365*24*time.Hour)); err != nil || claimed != nil {
			t.Fatalf("DBP_LEGACY_UNKNOWN_NOT_CLAIMABLE %s: %+v %v", state, claimed, err)
		}
	}

	vdb, vctx, ack, stamp := v2DeliveryFixture(t)
	mustApplyACK(t, vdb, vctx, ack, stamp)
	if err := vdb.UpdateSessionDelivery(vctx, ack.DeliveryID, "admission_unknown", "legacy_admission_unknown", stamp); err != nil {
		t.Fatal(err)
	}
	if row, err := vdb.GetSessionDelivery(vctx, ack.DeliveryID); err != nil || row == nil || row.State != "delivered" || row.AckProtocol != 2 {
		t.Fatalf("DBP_LEGACY_CANNOT_ERASE_NATIVE_RECEIPT: %+v %v", row, err)
	}

}
