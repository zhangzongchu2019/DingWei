package feishureply

import (
	"context"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"github.com/zhangzongchu2019/dingwei/internal/store/migrate"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFR1Journal(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.Pool(t)
	ac, e := repo.NewAccessCtx("test", "fr1")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = migrate.Migrate(ctx, pool, migrate.HubDomains()); e != nil {
		t.Fatal(e)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, e := pool.Exec(ctx, ac, query, args...); e != nil {
			t.Fatal(e)
		}
	}
	now := time.Now().UTC()
	exec(`INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at)VALUES('owner','owner','o','o','member','active',$1)`, now)
	exec(`INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,credential_hash,created_at)VALUES('seat-id','owner','seat','seat','selfhost','active','credential-hash',$1)`, now)
	db, e := store.OpenSQLite(filepath.Join(t.TempDir(), "app.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = db.Migrate(ctx); e != nil {
		t.Fatal(e)
	}
	p := NewPG(pool, ac)
	p.now = func() time.Time { return now }
	scope := Scope{"bot", "app", "tenant", "epoch1"}
	key := []byte(strings.Repeat("k", 32))
	c := &Controller{Journal: p, Latch: db, Enabled: true, Key: key, Domains: map[string]Domain{"bot": {"app", "tenant", "epoch1"}}}
	if e = c.Sync(ctx); e != nil {
		t.Fatal(e)
	}
	payload := Payload{"bot", "ou_FAKE9", "personal", "hello"}
	prepare := func(source string) Intent {
		t.Helper()
		i, e := c.Prepare(ctx, Intent{SourceID: source, SenderAgentID: "seat-id", SenderCredential: "credential-hash", OwnerLC: "owner", Scope: scope, Recipient: "ou_FAKE9", RecipientUserLC: "owner", ChatID: "bot:personal:ou_FAKE9"}, payload)
		if e != nil {
			t.Fatal(e)
		}
		return i
	}
	t.Run("FR1-001-schema-and-monotonic-latch", func(t *testing.T) {
		if e := p.CheckSchema(ctx); e != nil {
			t.Fatal(e)
		}
		latched, e := db.FR1GuardRequired(ctx)
		if e != nil || !latched {
			t.Fatalf("latch %v %v", latched, e)
		}
		if _, e = NewPG(pool, ac).EverEnabled(ctx); e != nil {
			t.Fatal(e)
		}
	})
	t.Run("FR1-004-single-send-ack-loss-and-conflicts", func(t *testing.T) {
		i := prepare("source-sent")
		calls := 0
		send := func(context.Context, Payload) (string, error) { calls++; return "om_FAKE005", nil }
		managed, id, e := c.Send(ctx, i.SourceID, i.ID, payload, send)
		if e != nil || !managed || id != "om_FAKE005" || calls != 1 {
			t.Fatalf("first %v %q %v calls=%d", managed, id, e, calls)
		}
		_, id, e = c.Send(ctx, i.SourceID, i.ID, payload, send)
		if e != nil || id != "om_FAKE005" || calls != 1 {
			t.Fatalf("Ack-loss replay resent: %q %v %d", id, e, calls)
		}
		old, e := p.Get(ctx, i.ID)
		if e != nil {
			t.Fatal(e)
		}
		if e = p.Complete(ctx, i.ID, old.AttemptID, "different-id"); !errors.Is(e, ErrConflict) {
			t.Fatalf("message conflict=%v", e)
		}
		if e = p.Complete(ctx, i.ID, "wrong-attempt", "om_FAKE005"); !errors.Is(e, ErrDenied) {
			t.Fatalf("attempt conflict=%v", e)
		}
		altered := payload
		altered.Text += "!"
		_, _, e = c.Send(ctx, i.SourceID, i.ID, altered, send)
		if !errors.Is(e, ErrConflict) || calls != 1 {
			t.Fatalf("HMAC guard: %v calls=%d", e, calls)
		}
		found, e := p.Lookup(ctx, scope, "om_FAKE005")
		if e != nil || found.SenderAgentID != "seat-id" {
			t.Fatalf("map %v %v", found, e)
		}
		other := scope
		other.Tenant = "FEISHU_ID_FAKE_TEST_d9298a10d1"
		if _, e = p.Lookup(ctx, other, "om_FAKE005"); !errors.Is(e, ErrMissing) {
			t.Fatalf("cross tenant lookup=%v", e)
		}
	})
	t.Run("FR1-004-unknown-never-resent", func(t *testing.T) {
		i := prepare("source-unknown")
		calls := 0
		send := func(context.Context, Payload) (string, error) { calls++; return "", errors.New("response lost") }
		for n := 0; n < 2; n++ {
			_, _, e := c.Send(ctx, i.SourceID, i.ID, payload, send)
			if !errors.Is(e, ErrUnknown) {
				t.Fatalf("unknown=%v", e)
			}
		}
		if calls != 1 {
			t.Fatalf("unknown resent %d", calls)
		}
	})
	t.Run("FR1-004-completion-failure-only-receipt-retry", func(t *testing.T) {
		i := prepare("source-receipt")
		fault := &receiptFault{Journal: p}
		copy := *c
		copy.Journal = fault
		calls := 0
		_, _, e := copy.Send(ctx, i.SourceID, i.ID, payload, func(context.Context, Payload) (string, error) { calls++; return "om_FAKE000", nil })
		if e != nil || calls != 1 || fault.calls != 2 {
			t.Fatalf("receipt retry e=%v sends=%d completes=%d", e, calls, fault.calls)
		}
	})
	t.Run("FR1-004-ambiguous-begin-zero-send", func(t *testing.T) {
		i := prepare("source-ambiguous")
		copy := *c
		copy.Journal = beginFault{Journal: p}
		calls := 0
		_, _, e := copy.Send(ctx, i.SourceID, i.ID, payload, func(context.Context, Payload) (string, error) { calls++; return "never", nil })
		if e == nil || calls != 0 {
			t.Fatalf("ambiguous commit called send: %v %d", e, calls)
		}
		_, _, e = c.Send(ctx, i.SourceID, i.ID, payload, func(context.Context, Payload) (string, error) { calls++; return "never", nil })
		if e == nil || calls != 0 {
			t.Fatalf("restart resent ambiguous send: %v %d", e, calls)
		}
	})
	t.Run("FR1-005-frozen-operation-and-sqlite-failure", func(t *testing.T) {
		o, e := p.Decide(ctx, Operation{Scope: scope, InboundID: "im_reply", IntentID: "fixed", PrincipalLC: "owner", TargetAgentID: "seat-id", HMAC: "mac", Decision: "hit", CreatedAt: now})
		if e != nil {
			t.Fatal(e)
		}
		// PG accepted the frozen decision; a real SQLite failure must not move it
		// to another target. No delivery is present yet, so the same op can resume.
		closed, e := store.OpenSQLite(filepath.Join(t.TempDir(), "closed.db"))
		if e != nil {
			t.Fatal(e)
		}
		closed.Close()
		d := model.SessionDelivery{ID: "fr1_" + o.ID, FR1OperationID: o.ID, KeyID: "key", SessionName: "seat", Envelope: `{"body":"hello"}`}
		if e = closed.EnqueueSessionDelivery(ctx, d); e == nil {
			t.Fatal("wanted explicit SQLite failure")
		}
		frozen, e := p.GetOperation(ctx, o.ID)
		if e != nil || frozen.State != "pending" {
			t.Fatalf("decision lost: %v %v", frozen, e)
		}
		replay := o
		replay.TargetAgentID = "same-name-new-id"
		again, e := p.Decide(ctx, replay)
		if e != nil || again.TargetAgentID != "seat-id" {
			t.Fatalf("decision changed: %v %v", again, e)
		}
		if e = db.EnqueueSessionDelivery(ctx, d); e != nil {
			t.Fatal(e)
		}
		if e = p.Accept(ctx, o.ID, d.ID); e != nil {
			t.Fatal(e)
		}
		if e = db.EnqueueSessionDelivery(ctx, d); e != nil {
			t.Fatal(e)
		}
		changed := d
		changed.ID = "different"
		if e = db.EnqueueSessionDelivery(ctx, changed); e == nil {
			t.Fatal("operation duplicate accepted a different delivery")
		}
		got, e := db.GetFR1Delivery(ctx, o.ID)
		if e != nil || got == nil || got.ID != d.ID || got.FR1OperationID != o.ID {
			t.Fatalf("reference roundtrip %v %v", got, e)
		}
		replay.HMAC = "changed-body"
		if _, e = p.Decide(ctx, replay); !errors.Is(e, ErrConflict) {
			t.Fatalf("replay content conflict=%v", e)
		}
	})
	t.Run("FR1-006-revocation-and-credential-rotation", func(t *testing.T) {
		if e := p.Authorize(ctx, "seat-id", "owner", "credential-hash"); e != nil {
			t.Fatal(e)
		}
		exec(`UPDATE np_agent SET credential_hash='rotated' WHERE id='seat-id'`)
		if e := p.Authorize(ctx, "seat-id", "owner", "credential-hash"); !errors.Is(e, ErrDenied) {
			t.Fatalf("old credential allowed %v", e)
		}
		exec(`UPDATE np_agent SET state='revoked' WHERE id='seat-id'`)
		if e := p.Authorize(ctx, "seat-id", "owner", "rotated"); !errors.Is(e, ErrDenied) {
			t.Fatalf("revoked allowed %v", e)
		}
		exec(`UPDATE np_agent SET state='active',credential_hash='credential-hash' WHERE id='seat-id'`)
	})
	t.Run("FR1-004-late-same-attempt-receipt", func(t *testing.T) {
		i := prepare("source-late")
		attempt := "single-attempt"
		if _, e := p.Begin(ctx, i.ID, attempt); e != nil {
			t.Fatal(e)
		}
		if e := p.Unknown(ctx, i.ID, attempt); e != nil {
			t.Fatal(e)
		}
		if e := p.Complete(ctx, i.ID, attempt, "om_FFFC"); e != nil {
			t.Fatalf("late original receipt rejected %v", e)
		}
		old, e := p.Get(ctx, i.ID)
		if e != nil || old.State != "sent" {
			t.Fatalf("late receipt failed %v %v", old, e)
		}
	})
	t.Run("FR1-006-revoked-before-outgoing-admission", func(t *testing.T) {
		i := prepare("source-revoked")
		exec(`UPDATE np_agent SET state='revoked' WHERE id='seat-id'`)
		defer exec(`UPDATE np_agent SET state='active' WHERE id='seat-id'`)
		calls := 0
		_, _, e := c.Send(ctx, i.SourceID, i.ID, payload, func(context.Context, Payload) (string, error) { calls++; return "never", nil })
		if e == nil || calls != 0 {
			t.Fatalf("FR1-006 revoked outbound crossed admission %v calls=%d", e, calls)
		}
	})
	t.Run("FR1-009-010-B-schema-after-followup", func(t *testing.T) {
		r, e := pool.QueryRow(ctx, ac, `SELECT to_regclass('np_feishu_account_observation') IS NOT NULL`)
		if e != nil {
			t.Fatal(e)
		}
		var present bool
		if e = r.Scan(&present); e != nil || !present {
			t.Fatalf("FR1-009 B observation schema missing %v", e)
		}
	})
	t.Run("FR1-006-owner-Agent-lock-order-no-deadlock", func(t *testing.T) {
		work, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		locked, proceed := make(chan struct{}), make(chan struct{})
		writer := make(chan error, 1)
		go func() {
			writer <- pool.InTx(work, ac, nil, func(tx repo.Tx) error {
				var state string
				if e := tx.QueryRow(work, `SELECT state FROM np_user WHERE user_id_lc='owner' FOR UPDATE`).Scan(&state); e != nil {
					return e
				}
				close(locked)
				<-proceed
				_, e := tx.Exec(work, `UPDATE np_agent SET state='suspended' WHERE id='seat-id'`)
				return e
			})
		}()
		<-locked
		auth := make(chan error, 1)
		go func() { auth <- p.Authorize(work, "seat-id", "owner", "credential-hash") }()
		waiting := false
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			r, e := pool.QueryRow(work, ac, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock' AND query LIKE 'SELECT state FROM np_user%FOR SHARE%')`)
			if e != nil {
				close(proceed)
				t.Fatal(e)
			}
			if e = r.Scan(&waiting); e != nil {
				close(proceed)
				t.Fatal(e)
			}
			if waiting {
				break
			}
			time.Sleep(time.Millisecond)
		}
		close(proceed)
		if !waiting {
			t.Fatal("authorization did not reach held owner row")
		}
		if e := <-writer; e != nil {
			t.Fatalf("FR1-006 authority transaction deadlock: %v", e)
		}
		if e := <-auth; !errors.Is(e, ErrDenied) {
			t.Fatalf("FR1-006 post-revocation authorization %v", e)
		}
		exec(`UPDATE np_agent SET state='active' WHERE id='seat-id'`)
	})
	t.Run("FR1-008-clock-rollback-fails-closed", func(t *testing.T) {
		if e := p.observeClock(ctx); e != nil {
			t.Fatal(e)
		}
		saved := now
		now = now.Add(-time.Minute)
		if e := p.observeClock(ctx); !errors.Is(e, ErrDenied) {
			t.Fatalf("clock rollback admitted %v", e)
		}
		if _, e := p.Decide(ctx, Operation{Scope: scope, InboundID: "rollback", PrincipalLC: "owner", HMAC: "mac", Decision: "miss", CreatedAt: now}); !errors.Is(e, ErrDenied) {
			t.Fatalf("clock rollback reply admitted %v", e)
		}
		now = saved
	})
	t.Run("FR1-008-off-cleanup-and-unmarked-source-replay", func(t *testing.T) {
		i := prepare("source-expired")
		c.Enabled = false
		now = now.Add(8 * 24 * time.Hour)
		if e := p.Cleanup(ctx, now, 200); e != nil {
			t.Fatal(e)
		}
		calls := 0
		managed, _, e := c.Send(ctx, i.SourceID, "", payload, func(context.Context, Payload) (string, error) { calls++; return "never", nil })
		if !managed || e == nil || calls != 0 {
			t.Fatalf("unmarked replay: %v %v %d", managed, e, calls)
		}
		if _, e = p.Get(ctx, i.ID); !errors.Is(e, ErrMissing) {
			t.Fatalf("intent not cleaned %v", e)
		}
		c.Enabled = true
		if _, e = c.Prepare(ctx, i, payload); e == nil {
			t.Fatal("cleaned fence resurrected")
		}
		old := Operation{Scope: scope, InboundID: "expired", PrincipalLC: "owner", HMAC: "mac", Decision: "miss", CreatedAt: now.Add(-Retention - time.Second)}
		if _, e = p.Decide(ctx, old); !errors.Is(e, ErrDenied) {
			t.Fatalf("old inbound accepted %v", e)
		}
	})
	t.Run("FR1-008-total-cleanup-budget", func(t *testing.T) {
		_ = prepare("source-budget-intent")
		now = now.Add(48 * time.Hour)
		exec(`INSERT INTO np_fr1_reply_operation(operation_id,bot,app,tenant,inbound_message_id,domain_epoch,principal_lc,request_hmac,decision,state,created_at,expires_at) SELECT 'budget-'||n,'bot','app','tenant','budget-in-'||n,'epoch1','owner','mac','miss','pending',$1,$2 FROM generate_series(1,250)n`, now.Add(-8*24*time.Hour), now.Add(-time.Second))
		count := func() int {
			r, e := pool.QueryRow(ctx, ac, `SELECT (SELECT count(*) FROM np_fr1_reply_operation)+(SELECT count(*) FROM np_fr1_outbound_intent)+(SELECT count(*) FROM np_fr1_sent_map)`)
			if e != nil {
				t.Fatal(e)
			}
			var n int
			if e = r.Scan(&n); e != nil {
				t.Fatal(e)
			}
			return n
		}
		before := count()
		if e := p.Cleanup(ctx, now, 200); e != nil {
			t.Fatal(e)
		}
		if delta := before - count(); delta != 200 {
			t.Fatalf("FR1-008 cleanup total budget delta=%d want200", delta)
		}
	})
	t.Run("FR1-004-N2-capacity-seam", func(t *testing.T) {
		var count int64
		r, e := pool.QueryRow(ctx, ac, `SELECT fence_count FROM np_fr1_guard_state WHERE id=1`)
		if e != nil {
			t.Fatal(e)
		}
		if e = r.Scan(&count); e != nil {
			t.Fatal(e)
		}
		p.capacity = count
		_, e = c.Prepare(ctx, Intent{SourceID: "source-over-cap", SenderAgentID: "seat-id", SenderCredential: "credential-hash", OwnerLC: "owner", Scope: scope, Recipient: "ou_FAKE9", RecipientUserLC: "owner", ChatID: "bot:personal:ou_FAKE9"}, payload)
		if !errors.Is(e, ErrCapacity) {
			t.Fatalf("capacity guard %v", e)
		}
	})
}

type receiptFault struct {
	Journal
	calls int
}

func (f *receiptFault) Complete(ctx context.Context, id, attempt, msg string) error {
	f.calls++
	if f.calls == 1 {
		return errors.New("transient PG failure")
	}
	return f.Journal.Complete(ctx, id, attempt, msg)
}

type beginFault struct{ Journal }

func (f beginFault) Begin(ctx context.Context, id, attempt string) (Intent, error) {
	i, e := f.Journal.Begin(ctx, id, attempt)
	if e != nil {
		return i, e
	}
	return i, errors.New("commit result unknown")
}
func TestFR1DomainsAndCanonicalHMAC(t *testing.T) {
	for _, raw := range []string{`{}`, `{"b":{"app_id":"cli_FAKE_TEST_ca978112ca","tenant_key":"FEISHU_ID_FAKE_TEST_e3b98a4da3","epoch":"1"},"b":{"app_id":"cli_FAKE_TEST_ca978112ca","tenant_key":"FEISHU_ID_FAKE_TEST_e3b98a4da3","epoch":"2"}}`, `{"b":{"app_id":"cli_FAKE_TEST_ca978112ca","app_id":"cli_FAKE_TEST_ca978112ca","tenant_key":"FEISHU_ID_FAKE_TEST_e3b98a4da3","epoch":"1"}}`, `{"b":{"app_id":"","tenant_key":"FEISHU_ID_FAKE_TEST_e3b98a4da3","epoch":"1"}}`, `{"b":{"app_id":"cli_FAKE_TEST_ca978112ca","tenant_key":"FEISHU_ID_FAKE_TEST_e3b98a4da3","epoch":"1","unknown":"x"}}`} {
		if _, e := ParseDomains(raw); e == nil {
			t.Fatalf("accepted unsafe config %s", raw)
		}
	}
	if _, e := ParseDomains(`{"bot":{"app_id":"app","tenant_key":"tenant","epoch":"1"}}`); e != nil {
		t.Fatal(e)
	}
	key, _ := DeriveKey(strings.Repeat("k", 32))
	p := Payload{"bot", "ou_FFFA", "personal", "redacted@dw123.ai #markdown\n你好"}
	scope := Scope{"bot", "app", "tenant", "1"}
	same := Signature(key, scope, "id", "owner", p)
	if same == "" || same != Signature(key, scope, "id", "owner", p) {
		t.Fatal("canonical unstable")
	}
	p.Text += "!"
	if same == Signature(key, scope, "id", "owner", p) {
		t.Fatal("body not authenticated")
	}
}

type maintenanceProbe struct {
	Journal
	calls  int
	cancel context.CancelFunc
}

func (p *maintenanceProbe) Cleanup(context.Context, time.Time, int) error {
	p.calls++
	if p.calls == 10 {
		p.cancel()
	}
	return nil
}
func TestFR1MaintenanceTicksReconcileBeforeCleanup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	j := &maintenanceProbe{cancel: cancel}
	n := 0
	c := &Controller{Journal: j, Reconcile: func(work context.Context) error {
		n++
		if j.calls != 0 {
			t.Fatal("FR1-005 cleanup ran before reconciliation")
		}
		deadline, ok := work.Deadline()
		if !ok || time.Until(deadline) > 2*time.Second {
			t.Fatal("FR1-008 reconciliation lost bounded context")
		}
		return nil
	}}
	ticks := make(chan time.Time, 1)
	ticks <- time.Now()
	c.maintainTicks(ctx, ticks)
	if n != 1 || j.calls != 10 {
		t.Fatalf("FR1-005 maintenance tick reconcile=%d cleanup=%d", n, j.calls)
	}
}
