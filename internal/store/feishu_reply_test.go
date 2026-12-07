package store

import (
	"context"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"path/filepath"
	"testing"
)

func TestFR1SQLiteMarkersAndConflictChecks(t *testing.T) {
	ctx := context.Background()
	db, e := OpenSQLite(filepath.Join(t.TempDir(), "app.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = db.Migrate(ctx); e != nil {
		t.Fatal(e)
	}
	m := model.Message{ID: "source", FR1IntentID: "intent", ChatEntityID: "bot:personal:ou_FFFA", BotChannelID: "bot", FeishuMsgID: "source", ChatType: model.ChatPersonal, Direction: model.DirectionOut, Content: `{"text":"hello"}`}
	if e = db.EnqueueMessage(ctx, m); e != nil {
		t.Fatal(e)
	}
	if e = db.EnqueueMessage(ctx, m); e != nil {
		t.Fatal(e)
	}
	collision := m
	collision.FR1IntentID = ""
	if e = db.EnqueueMessage(ctx, collision); !errors.Is(e, ErrFR1Conflict) {
		t.Fatalf("FR1-001 unmarked collision bypassed %v", e)
	}
	changed := m
	changed.Content = `{"text":"changed"}`
	if e = db.BatchEnqueueMessages(ctx, []model.Message{changed}); !errors.Is(e, ErrFR1Conflict) {
		t.Fatalf("FR1-004 batch body conflict bypassed %v", e)
	}
	conflictID := m
	conflictID.ID = "different"
	if e = db.EnqueueMessage(ctx, conflictID); e == nil {
		t.Fatal("FR1-001 transport key collision acknowledged without source match")
	}
	got, e := db.ClaimNextMessage(ctx, model.DirectionOut)
	if e != nil || got == nil || got.FR1IntentID != m.FR1IntentID {
		t.Fatalf("FR1-001 claim lost marker %+v %v", got, e)
	}
	if _, e = db.RecoverProcessing(ctx); e != nil {
		t.Fatal(e)
	}
	got, e = db.ClaimNextMessage(ctx, model.DirectionOut)
	if e != nil || got == nil || got.FR1IntentID != m.FR1IntentID {
		t.Fatalf("FR1-001 recovery lost marker %+v %v", got, e)
	}
	d := model.SessionDelivery{ID: "delivery", FR1OperationID: "operation", KeyID: "key", SessionName: "seat", Envelope: `{"body":"hello"}`}
	if e = db.EnqueueSessionDelivery(ctx, d); e != nil {
		t.Fatal(e)
	}
	unmarked := d
	unmarked.FR1OperationID = ""
	if e = db.EnqueueSessionDelivery(ctx, unmarked); !errors.Is(e, ErrFR1Conflict) {
		t.Fatalf("FR1-005 unmarked delivery collision %v", e)
	}
	replaced := d
	replaced.ID = "replacement"
	if e = db.EnqueueSessionDelivery(ctx, replaced); !errors.Is(e, ErrFR1Conflict) {
		t.Fatalf("FR1-005 duplicate op replacement %v", e)
	}
	stored, e := db.GetFR1Delivery(ctx, "operation")
	if e != nil || stored == nil || stored.FR1OperationID != "operation" {
		t.Fatalf("FR1-001 delivery scan lost marker %v %v", stored, e)
	}
	required, e := db.FR1GuardRequired(ctx)
	if e != nil || required {
		t.Fatalf("FR1-004 latch baseline %v %v", required, e)
	}
	if e = db.RequireFR1Guard(ctx); e != nil {
		t.Fatal(e)
	}
	if e = db.RequireFR1Guard(ctx); e != nil {
		t.Fatal(e)
	}
	required, e = db.FR1GuardRequired(ctx)
	if e != nil || !required {
		t.Fatalf("FR1-004 latch commit %v %v", required, e)
	}
	if e = db.UpsertAppConfig(ctx, "fr1_guard_required", "false"); e == nil {
		t.Fatal("FR1-008 generic config upsert reset latch")
	}
	if _, e = db.CompareAndSwapAppConfig(ctx, "fr1_guard_required", true, "true", "false"); e == nil {
		t.Fatal("FR1-008 generic config CAS reset latch")
	}
	if e = db.DeleteAppConfig(ctx, "fr1_guard_required"); e == nil {
		t.Fatal("FR1-008 generic config delete erased latch")
	}

	rows, e := db.FR1QueuedDeliveries(ctx, "", 1)
	if e != nil || len(rows) != 1 || rows[0].FR1OperationID != "operation" {
		t.Fatalf("FR1-005 reconciliation enumeration %v %v", rows, e)
	}
	rows, e = db.FR1QueuedDeliveries(ctx, "delivery", 1)
	if e != nil || len(rows) != 0 {
		t.Fatalf("FR1-005 reconciliation cursor repeated first row %v %v", rows, e)
	}
	if _, e = db.FR1QueuedDeliveries(ctx, "", 201); e == nil {
		t.Fatal("FR1-008 reconciliation accepted unbounded batch")
	}

}
