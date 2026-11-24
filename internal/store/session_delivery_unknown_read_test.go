package store

import (
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestReadSessionDeliveryUnknownSnapshotExactSeatScopeAndArchiveFilter(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	for _, row := range []model.SessionDelivery{
		{ID: "u-a", KeyID: "owner-a", SessionName: "seat-a", State: "admission_unknown", CreatedAt: now},
		{ID: "u-b", KeyID: "owner-a", SessionName: "seat-a", State: "injected", CreatedAt: now},
		{ID: "u-c", KeyID: "owner-a", SessionName: "seat-a", State: "delivered", CreatedAt: now},
		{ID: "other-owner", KeyID: "owner-b", SessionName: "seat-a", State: "delivered", CreatedAt: now},
	} {
		if err := db.EnqueueSessionDelivery(ctx, row); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.db.ExecContext(ctx, `UPDATE session_delivery SET archived_at=? WHERE id='u-c'`, now.Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	snapshot, err := db.ReadSessionDeliveryUnknownSnapshot(ctx, "owner-a", "seat-a", 10)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Total != 2 || len(snapshot.Rows) != 2 || snapshot.ByState["admission_unknown"] != 1 || snapshot.ByState["injected"] != 1 || snapshot.ByState["delivered"] != 0 {
		t.Fatalf("snapshot=%+v", snapshot)
	}
	if _, err := db.ReadSessionDeliveryUnknownSnapshot(ctx, "owner-a", "seat-a", 1); err == nil {
		t.Fatal("oversized snapshot was silently truncated")
	}
}

func TestReadSessionDeliveryUnknownSnapshotMarksRetryDerivatives(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	for _, row := range []model.SessionDelivery{
		{ID: "derived-by-envelope", KeyID: "owner-a", SessionName: "seat-a", Envelope: `{"meta":{"r52_retry_of":"root-a"}}`, State: "admission_unknown", CreatedAt: now},
		{ID: "derived-by-link", KeyID: "owner-a", SessionName: "seat-a", Envelope: `{}`, State: "admission_unknown", CreatedAt: now},
		{ID: "plain-root", KeyID: "owner-a", SessionName: "seat-a", Envelope: `{}`, State: "admission_unknown", CreatedAt: now},
	} {
		if err := db.EnqueueSessionDelivery(ctx, row); err != nil {
			t.Fatal(err)
		}
	}
	stamp := now.UTC().Format(time.RFC3339Nano)
	if _, err := db.db.ExecContext(ctx, `INSERT INTO unknown_delivery_retry_link(original_delivery_id,retry_delivery_id,operation_id,actor_id,created_at) VALUES('root-b','derived-by-link','op-prior','owner-a',?)`, stamp); err != nil {
		t.Fatal(err)
	}
	snapshot, err := db.ReadSessionDeliveryUnknownSnapshot(ctx, "owner-a", "seat-a", 10)
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]bool, len(snapshot.Rows))
	for _, row := range snapshot.Rows {
		got[row.ID] = row.RetryDerivative
	}
	if !got["derived-by-envelope"] || !got["derived-by-link"] || got["plain-root"] {
		t.Fatalf("retry derivative classification=%+v", got)
	}
}

func TestReadSessionDeliveryUnknownSnapshotDoesNotCountArchivedUnknownRows(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "archived-still-unknown", KeyID: "owner-a", SessionName: "seat-a", Envelope: `{}`, State: "admission_unknown", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.ExecContext(ctx, `UPDATE session_delivery SET archived_at=? WHERE id='archived-still-unknown'`, now.Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	snapshot, err := db.ReadSessionDeliveryUnknownSnapshot(ctx, "owner-a", "seat-a", 10)
	if err != nil || snapshot.Total != 0 || len(snapshot.Rows) != 0 {
		t.Fatalf("archived unknown row counted: snapshot=%+v err=%v", snapshot, err)
	}
}
