package store

import (
	"context"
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
		dead, count, next, err := db.FailSessionDeliveryRetryable(ctx, id, "cli_unavailable", now, 2*time.Second, 300*time.Second, 30)
		if err != nil || dead || count != n || next.IsZero() || next.Sub(now) > 300*time.Second {
			t.Fatalf("DBP_RETRY_BUDGET_MUST_NOT_TERMINATE: n=%d dead=%v count=%d next=%v err=%v", n, dead, count, next, err)
		}
	}
	got, err := db.GetSessionDelivery(context.Background(), id)
	if err != nil || got == nil || got.State != "queued" {
		t.Fatalf("DBP_RETRY_PERSISTED: %+v %v", got, err)
	}
}
