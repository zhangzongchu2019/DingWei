package bus

import (
	"context"
	"encoding/json"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFBAccountProofNotPersistedAndBounded(t *testing.T) {
	ctx := context.Background()
	db, e := store.OpenSQLite(filepath.Join(t.TempDir(), "app.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = db.Migrate(ctx); e != nil {
		t.Fatal(e)
	}
	p := &model.FeishuAccountProof{Verified: true, Subject: "ou_FAKE000_000000_000000000", UnionID: "on_FAKE0_000000_000000000"}
	m := model.Message{ID: "proof", Content: `{"text":"hello"}`, FeishuAccount: p}
	wire, _ := json.Marshal(m)
	if strings.Contains(string(wire), p.UnionID) {
		t.Fatal("FR1-009 proof serialized")
	}
	q := NewDBQueue(db, model.DirectionIn)
	if e = q.Enqueue(ctx, m); e != nil {
		t.Fatal(e)
	}
	stored, e := db.GetFR1Message(ctx, m.ID)
	if e != nil || stored == nil || stored.FeishuAccount != nil {
		t.Fatal("FR1-009 proof persisted in message")
	}
	got, e := q.Dequeue(ctx)
	if e != nil || got == nil || got.FeishuAccount == nil || *got.FeishuAccount != *p {
		t.Fatal("FR1-009 transient proof did not reach consumer")
	}
	if len(q.accounts) != 0 {
		t.Fatal("FR1-009 proof retained after delivery")
	}
	q.accounts = map[string]accountProofEntry{"expired": {*p, time.Now().Add(-time.Second)}}
	q.expireAccounts()
	if len(q.accounts) != 0 {
		t.Fatal("FR1-009 expired proof retained")
	}
	for i := 0; i < accountProofCapacity; i++ {
		q.accounts[string(rune(i+1))] = accountProofEntry{*p, time.Now().Add(time.Hour)}
	}
	q.rememberAccount(model.Message{ID: "overflow", FeishuAccount: p})
	if len(q.accounts) != accountProofCapacity {
		t.Fatal("FR1-009 proof cache unbounded")
	}
	m.ID = "restart"
	if e = q.Enqueue(ctx, m); e != nil {
		t.Fatal(e)
	}
	fresh := NewDBQueue(db, model.DirectionIn)
	got, e = fresh.Dequeue(ctx)
	if e != nil || got == nil || got.FeishuAccount != nil {
		t.Fatal("FR1-009 restart fabricated authenticated proof")
	}
}
