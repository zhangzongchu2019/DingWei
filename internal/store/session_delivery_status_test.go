package store

import (
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestSessionDeliveryQueuePositionMatchesClaimOrder(t *testing.T) {
	db, ctx := newTestSQLite(t)
	base := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	rows := []model.SessionDelivery{
		{ID: "fresh-b", KeyID: "owner", SessionName: "seat", CreatedAt: base.Add(time.Second)},
		{ID: "fresh-a", KeyID: "owner", SessionName: "seat", CreatedAt: base.Add(time.Second)},
		{ID: "fresh-old", KeyID: "owner", SessionName: "seat", CreatedAt: base},
		{ID: "retry", KeyID: "owner", SessionName: "seat", State: "sent", Attempts: 1, CreatedAt: base.Add(-time.Hour)},
		{ID: "other-seat", KeyID: "owner", SessionName: "other", CreatedAt: base.Add(-2 * time.Hour)},
	}
	for _, row := range rows {
		if err := db.EnqueueSessionDelivery(ctx, row); err != nil {
			t.Fatal(err)
		}
	}
	for id, want := range map[string]int64{"fresh-old": 1, "fresh-a": 2, "fresh-b": 3, "retry": 4, "other-seat": 1} {
		got, err := db.SessionDeliveryQueuePosition(ctx, id, "owner", map[bool]string{true: "other", false: "seat"}[id == "other-seat"], "agent", base.Add(2*time.Second))
		if err != nil || got == nil || *got != want {
			t.Fatalf("QUEUE_POSITION %s got=%v want=%d err=%v", id, got, want, err)
		}
	}
	claimed, err := db.ClaimSessionDelivery(ctx, "owner", "seat", base.Add(2*time.Second))
	if err != nil || claimed == nil || claimed.ID != "fresh-old" {
		t.Fatalf("QUEUE_CLAIM_AGREEMENT claimed=%+v err=%v", claimed, err)
	}
	// The active send blocks every other candidate, including the claimed row
	// whose next attempt moved into the future. Nil is not a fake position zero.
	for _, id := range []string{"fresh-old", "fresh-a", "fresh-b", "retry"} {
		got, err := db.SessionDeliveryQueuePosition(ctx, id, "owner", "seat", "agent", base.Add(2500*time.Millisecond))
		if err != nil || got != nil {
			t.Fatalf("QUEUE_ACTIVE_SEND_NULL %s got=%v err=%v", id, got, err)
		}
	}
}

func TestSessionDeliveryQueuePositionNullForNonQueueAndUnknown(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	for _, state := range []string{"processed", "dead", "cancelled", "admission_unknown", "withdrawing", "withdrawn"} {
		if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: state, KeyID: "owner", SessionName: "seat", State: state, CreatedAt: now}); err != nil {
			t.Fatal(err)
		}
		got, err := db.SessionDeliveryQueuePosition(ctx, state, "owner", "seat", "agent", now)
		if err != nil || got != nil {
			t.Fatalf("QUEUE_TERMINAL_NULL %s got=%v err=%v", state, got, err)
		}
	}
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "backoff", KeyID: "owner", SessionName: "seat", State: "sent", CreatedAt: now, NextAttemptAt: now.Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	got, err := db.SessionDeliveryQueuePosition(ctx, "backoff", "owner", "seat", "agent", now)
	if err != nil || got != nil {
		t.Fatalf("QUEUE_BACKOFF_NULL got=%v err=%v", got, err)
	}
	got, err = db.SessionDeliveryQueuePosition(ctx, "missing", "owner", "seat", "agent", now)
	if err != nil || got != nil {
		t.Fatalf("QUEUE_MISSING_NULL got=%v err=%v", got, err)
	}
}

func TestSessionDeliveryQueuePositionUsesSeparateReadPool(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "queued", KeyID: "owner", SessionName: "seat", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	held, err := db.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	got, err := db.SessionDeliveryQueuePosition(ctx, "queued", "owner", "seat", "agent", now)
	if err != nil || got == nil || *got != 1 {
		t.Fatalf("QUEUE_READ_POOL got=%v err=%v", got, err)
	}
}
