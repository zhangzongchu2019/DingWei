package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type fr1WorkerJournal struct {
	feishureply.Journal
	mu        sync.Mutex
	intent    feishureply.Intent
	completes int
}

func (j *fr1WorkerJournal) EverEnabled(context.Context) (bool, error) { return true, nil }
func (j *fr1WorkerJournal) Get(context.Context, string) (feishureply.Intent, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.intent, nil
}
func (j *fr1WorkerJournal) Begin(_ context.Context, id, attempt string) (feishureply.Intent, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.intent.State = "sending"
	j.intent.AttemptID = attempt
	return j.intent, nil
}
func (j *fr1WorkerJournal) Complete(_ context.Context, id, attempt, msg string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.completes++
	j.intent.State = "sent"
	j.intent.MessageID = msg
	return nil
}
func (j *fr1WorkerJournal) Cleanup(context.Context, time.Time, int) error { return nil }

// Simulate the same retained SQLite row after Ack response loss/recovery. The
// actual production loop must consult the journal on BOTH dequeues.
type fr1ReplayQueue struct {
	mu             sync.Mutex
	msg            model.Message
	dequeues, acks int
	cancel         context.CancelFunc
}

func (q *fr1ReplayQueue) Enqueue(context.Context, model.Message) error { return nil }
func (q *fr1ReplayQueue) Dequeue(ctx context.Context) (*model.Message, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.dequeues >= 2 {
		q.cancel()
		return nil, nil
	}
	q.dequeues++
	m := q.msg
	return &m, nil
}
func (q *fr1ReplayQueue) Ack(context.Context, string) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.acks++
	return fmt.Errorf("lost Ack response")
}
func (q *fr1ReplayQueue) Fail(context.Context, string, string) error {
	panic("FR1 must never enter ordinary retry")
}
func TestFR1ProductionOutboundLoopAckLoss(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	db, e := store.OpenSQLite(filepath.Join(t.TempDir(), "app.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = db.Migrate(ctx); e != nil {
		t.Fatal(e)
	}
	if e = db.RequireFR1Guard(ctx); e != nil {
		t.Fatal(e)
	}
	s := feishureply.Scope{Bot: "bot", App: "app", Tenant: "tenant", Epoch: "1"}
	p := feishureply.Payload{Channel: "bot", ToID: "ou_FAKE9", ToType: "personal", Text: "once"}
	key := []byte(strings.Repeat("k", 32))
	j := &fr1WorkerJournal{intent: feishureply.Intent{ID: "intent", SourceID: "source", Scope: s, SenderAgentID: "stable", OwnerLC: "owner", State: "prepared", HMAC: feishureply.Signature(key, s, "stable", "owner", p), KeyVersion: feishureply.KeyVersion}}
	c := &feishureply.Controller{Journal: j, Latch: db, Key: key, Domains: map[string]feishureply.Domain{"bot": {AppID: "app", Tenant: "tenant", Epoch: "1"}}}
	q := &fr1ReplayQueue{cancel: cancel, msg: model.Message{ID: "source", FR1IntentID: "intent", BotChannelID: "bot", ChatEntityID: "bot:personal:ou_FAKE9", ChatType: model.ChatPersonal, Content: `{"text":"once"}`}}
	g := &feishu.Fake{}
	runOutboundLoopGuarded(ctx, nilLogger(), q, g, time.Millisecond, nil, c)
	if len(g.SentMessages()) != 1 || q.acks != 2 || j.completes != 1 {
		t.Fatalf("FR1-004 production writer sent=%d Ack=%d complete=%d", len(g.SentMessages()), q.acks, j.completes)
	}
}
func TestFR1StandardWebhookSeparateAuthority(t *testing.T) {
	db, e := store.OpenSQLite(filepath.Join(t.TempDir(), "app.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	ctx := context.Background()
	if e = db.Migrate(ctx); e != nil {
		t.Fatal(e)
	}
	// Verification token belongs only to an isolated synthetic channel.
	if e = db.UpsertBotChannel(ctx, model.BotChannel{ID: "fr1", Name: "fr1", AppID: "app", VerificationToken: "test-verification", Active: true, CanReceive: true, CanSend: true}); e != nil {
		t.Fatal(e)
	}
	raw := `{"schema":"2.0","header":{"token":"test-verification","event_type":"im.message.receive_v1","event_id":"event","app_id":"app","tenant_key":"tenant"},"event":{"sender":{"sender_type":"user","tenant_key":"tenant","sender_id":{"open_id":"ou_FAKE9"}},"message":{"message_id":"om_FF","chat_id":"oc_FFY","chat_type":"p2p","parent_id":"om_FAKE0A","message_type":"text","create_time":"1795464000000","content":"{\"text\":\"hello\"}"}}}`
	q := &fr1CaptureQueue{}
	req := httptest.NewRequest("POST", "/webhook/fr1", strings.NewReader(raw))
	if _, e = handleFeishuWebhook(ctx, nilLogger(), db, q, "fr1", req, httptest.NewRecorder()); e != nil {
		t.Fatal(e)
	}
	r := q.msg.FeishuReply
	if r == nil || !r.FR1Verified || r.Authenticated || r.ParentID != "om_FAKE0A" || r.AppID != "app" || r.SenderTenant != "tenant" || r.CreatedMillis == "" {
		t.Fatalf("FR1-003 standard webhook authority %+v", r)
	}
	h := sha256.Sum256([]byte(q.msg.Content))
	if r.ContentSHA != fmt.Sprintf("%x", h) {
		t.Fatal("FR1-003 content proof mismatch")
	}
	// Parser by itself cannot grant the adapter's authority.
	untrusted, e := feishu.WebhookMessageFromPayload("fr1", []byte(raw))
	if e != nil || untrusted.FeishuReply == nil || untrusted.FeishuReply.FR1Verified || untrusted.FeishuReply.Authenticated {
		t.Fatal("FR1-003 parser self promoted authority")
	}
	encoded, _ := json.Marshal(q.msg.FeishuReply)
	if strings.Contains(string(encoded), "test-verification") {
		t.Fatal("verification credential persisted in reply metadata")
	}
}

type fr1CaptureQueue struct{ msg model.Message }

func (q *fr1CaptureQueue) Enqueue(_ context.Context, m model.Message) error { q.msg = m; return nil }
func (q *fr1CaptureQueue) Dequeue(context.Context) (*model.Message, error)  { return nil, nil }
func (q *fr1CaptureQueue) Ack(context.Context, string) error                { return nil }
func (q *fr1CaptureQueue) Fail(context.Context, string, string) error       { return nil }

type fr1NativeApp string

func (a fr1NativeApp) ReplyApplication(string) (string, bool) { return string(a), true }
func TestFR1DisabledCaptureStillRequiresNativeTransportForMarkedRows(t *testing.T) {
	t.Setenv("DW_FEISHU_REPLY_ROUTE_ENABLED", "0")
	t.Setenv("DW_FEISHU_REPLY_CHANNEL_DOMAINS_JSON", `{"bot":{"app_id":"app","tenant_key":"tenant","epoch":"1"}}`)
	t.Setenv("FCS_RPC_URL", "")
	ctx := context.Background()
	db, e := store.OpenSQLite(filepath.Join(t.TempDir(), "app.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = db.Migrate(ctx); e != nil {
		t.Fatal(e)
	}
	if e = db.UpsertBotChannel(ctx, model.BotChannel{ID: "bot", Name: "bot", AppID: "app", Active: true, CanSend: true, CanReceive: true}); e != nil {
		t.Fatal(e)
	}
	scope := feishureply.Scope{Bot: "bot", App: "app", Tenant: "tenant", Epoch: "1"}
	for _, tc := range []struct {
		name    string
		gateway any
		want    bool
	}{{"native", fr1NativeApp("app"), true}, {"wrong-app", fr1NativeApp("other"), false}, {"proxy", struct{}{}, false}} {
		t.Run(tc.name, func(t *testing.T) {
			c := &feishureply.Controller{Latch: db}
			if e := configureFeishuReplyRoute(ctx, c, db, tc.gateway, false); e != nil {
				t.Fatal(e)
			}
			e := c.CheckDomain(ctx, scope)
			if (e == nil) != tc.want {
				t.Fatalf("FR1-003 marked transport scope e=%v want allowed=%v", e, tc.want)
			}
		})
	}
	c := &feishureply.Controller{Latch: db}
	if e = configureFeishuReplyRoute(ctx, c, db, fr1NativeApp("app"), false); e != nil {
		t.Fatal(e)
	}
	t.Setenv("FCS_RPC_URL", "http://127.0.0.1:1/not-contacted")
	if e = c.CheckDomain(ctx, scope); e == nil {
		t.Fatal("FR1-003 marked row fell through to FCS with capture off")
	}
}
