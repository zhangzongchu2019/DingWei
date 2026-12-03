package store

import (
	"context"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"testing"
	"time"
)

func TestDeliveryBacklogExactIdentityAndUnreceivedStates(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	rows := []model.SessionDelivery{
		{ID: "first", KeyID: "owner", SessionName: "seat", TargetAgentID: "agent", State: "queued", CreatedAt: now.Add(-time.Hour)},
		{ID: "second", KeyID: "owner", SessionName: "seat", TargetAgentID: "agent", State: "leased", CreatedAt: now},
		{ID: "old-agent", KeyID: "owner", SessionName: "seat", TargetAgentID: "old-agent", State: "queued", CreatedAt: now.Add(-2 * time.Hour)},
		{ID: "other-owner", KeyID: "other", SessionName: "seat", TargetAgentID: "agent", State: "queued", CreatedAt: now.Add(-3 * time.Hour)},
		{ID: "other-seat", KeyID: "owner", SessionName: "other", TargetAgentID: "agent", State: "queued", CreatedAt: now},
	}
	for _, state := range []string{"delivered", "injected", "processed", "dead", "cancelled", "admission_unknown", "legacy_received"} {
		rows = append(rows, model.SessionDelivery{ID: state, KeyID: "owner", SessionName: "seat", TargetAgentID: "agent", State: state, CreatedAt: now.Add(-4 * time.Hour)})
	}
	for _, row := range rows {
		if err := db.EnqueueSessionDelivery(ctx, row); err != nil {
			t.Fatal(err)
		}
	}
	got, err := db.ReadDeliveryBacklog(ctx, "owner", "seat", "agent")
	if err != nil || got.Queued != 2 || got.UnknownScope || got.Oldest == nil || !got.Oldest.Equal(now.Add(-time.Hour)) {
		t.Fatalf("DBL_STORE_SCOPE %+v err=%v", got, err)
	}
	// A read must not expire this hour-old queue, nor alter its source state.
	row, err := db.GetSessionDelivery(ctx, "first")
	if err != nil || row.State != "queued" {
		t.Fatalf("DBL_READ_ONLY %+v %v", row, err)
	}
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "historical", KeyID: "owner", SessionName: "seat", State: "queued", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	got, err = db.ReadDeliveryBacklog(ctx, "owner", "seat", "agent")
	if err != nil || !got.UnknownScope || got.Queued != 2 {
		t.Fatalf("DBL_LEGACY_UNKNOWN %+v %v", got, err)
	}
}

func TestDeliveryBacklogChildNamespaceAndSubsecondOrdering(t *testing.T) {
	db, ctx := newTestSQLite(t)
	base := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	for i, at := range []time.Time{base, base.Add(time.Nanosecond)} {
		id := string(rune('a' + i))
		if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: id, KeyID: "owner", SessionName: "seat", TargetAgentID: "agent", State: "queued", CreatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := db.ReadDeliveryBacklog(ctx, "owner", "seat", "agent")
	if err != nil || got.Oldest == nil || !got.Oldest.Equal(base) {
		t.Fatalf("DBL_OLDEST_TIMESTAMP_ORDER %+v %v", got, err)
	}
	if _, err := db.db.ExecContext(ctx, `UPDATE session_delivery SET state='delivered' WHERE id='a'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.ExecContext(ctx, `INSERT INTO session_delivery_sub_route(delivery_id,route_json) VALUES('a','{"to":{}}')`); err != nil {
		t.Fatal(err)
	}
	got, err = db.ReadDeliveryBacklog(ctx, "owner", "seat", "agent")
	if err != nil || got.Queued != 1 || !got.UnknownScope {
		t.Fatalf("DBL_CHILD_IS_NOT_FRESH_ROOT_ZERO %+v %v", got, err)
	}
}

func TestDeliveryBacklogUsesSeparateReadPool(t *testing.T) {
	db, ctx := newTestSQLite(t)
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "pool-proof", KeyID: "owner", SessionName: "seat", TargetAgentID: "agent", State: "queued", CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	// The business pool has one connection. Holding it must not make a view
	// borrow that connection; by symmetry a slow view cannot own its sole slot.
	held, err := db.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	bounded, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	got, err := db.ReadDeliveryBacklog(bounded, "owner", "seat", "agent")
	if err != nil || got.Queued != 1 {
		t.Fatalf("DBL_BACKLOG_SEPARATE_READ_POOL got=%+v err=%v", got, err)
	}
}
