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
