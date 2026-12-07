package m8

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/bus"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// This fault journal exercises Hub paths with real SQLite and credential WS.
// PG transaction/CAS/fence behavior is separately tested against a real PG.
type fr1HubJournal struct {
	feishureply.Journal
	mu                       sync.Mutex
	r                        *r14Env
	mapping                  feishureply.Intent
	ops                      map[string]feishureply.Operation
	prepared                 []feishureply.Intent
	failAccept, failLookup   bool
	prepareErr               error
	prepareCommitBeforeError bool
	prepareCalls             int
	admission                func()
}

func (j *fr1HubJournal) Enable(context.Context) error { return nil }
func (j *fr1HubJournal) Prepare(_ context.Context, i feishureply.Intent) (feishureply.Intent, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.prepareCalls++
	if j.prepareErr != nil && !j.prepareCommitBeforeError {
		return feishureply.Intent{}, j.prepareErr
	}
	i.ID = feishureply.ID()
	j.prepared = append(j.prepared, i)
	// A committed intent can accompany an error when the commit response is lost.
	return i, j.prepareErr
}
func (j *fr1HubJournal) Lookup(_ context.Context, s feishureply.Scope, parent string) (feishureply.Intent, error) {
	if j.failLookup {
		return feishureply.Intent{}, errors.New("PG unavailable")
	}
	if parent != "om_FAKE0A" || s != j.mapping.Scope {
		return feishureply.Intent{}, feishureply.ErrMissing
	}
	return j.mapping, nil
}
func (j *fr1HubJournal) Decide(_ context.Context, o feishureply.Operation) (feishureply.Operation, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	o.ID = feishureply.OperationID(o.Scope, o.InboundID)
	if old, ok := j.ops[o.ID]; ok {
		if !old.EqualRequest(o) {
			return old, feishureply.ErrConflict
		}
		return old, nil
	}
	o.State = "pending"
	o.ExpiresAt = o.CreatedAt.Add(feishureply.Retention)
	j.ops[o.ID] = o
	return o, nil
}
func (j *fr1HubJournal) GetOperation(_ context.Context, id string) (feishureply.Operation, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	o, ok := j.ops[id]
	if !ok {
		return o, feishureply.ErrMissing
	}
	return o, nil
}
func (j *fr1HubJournal) Accept(_ context.Context, id, delivery string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.failAccept {
		return errors.New("PG checkpoint failed")
	}
	o := j.ops[id]
	o.State = "accepted"
	o.DeliveryID = delivery
	j.ops[id] = o
	return nil
}
func (j *fr1HubJournal) Authorize(ctx context.Context, id, owner, cred string) error {
	if j.admission != nil {
		j.admission()
	}
	a, e := j.r.svc.Store.GetAgent(ctx, id)
	if e != nil || a == nil || a.State != identity.AgentActive || a.OwnerLC != owner || a.CredentialHash != cred {
		return feishureply.ErrDenied
	}
	return nil
}
func fr1HubFixture(t *testing.T) (*r14Env, *fr1HubJournal) {
	t.Helper()
	t.Setenv("FCS_RPC_URL", "")
	r := newR14Env(t, "Beta")
	s := feishureply.Scope{Bot: "devplatform", App: "app", Tenant: "tenant", Epoch: "epoch1"}
	j := &fr1HubJournal{r: r, ops: map[string]feishureply.Operation{}, mapping: feishureply.Intent{ID: "intent", Scope: s, SenderAgentID: r.agID, OwnerLC: "zzc", RecipientUserLC: "zzc", Recipient: "ou_FAKE4", ChatID: "devplatform:personal:ou_FAKE4"}}
	r.hub.FeishuReplies = &feishureply.Controller{Journal: j, Latch: r.repo.SQLite, Key: []byte(strings.Repeat("k", 32)), Enabled: true, Domains: map[string]feishureply.Domain{"devplatform": {AppID: "app", Tenant: "tenant", Epoch: "epoch1"}}}
	return r, j
}
func fr1Inbound(r *r14Env, id, body string) model.Message {
	m := feishuInboundMessage(id, body)
	m.CreatedAt = r.now()
	digest := sha256.Sum256([]byte(m.Content))
	m.FeishuReply = &model.FeishuReplyMetadata{Authenticated: true, FR1Verified: true, CreatedMillis: strconv.FormatInt(r.now().UnixMilli(), 10), ContentSHA: hex.EncodeToString(digest[:]), EventID: "event_" + id, MessageID: id, ParentID: "om_FAKE0A", MessageType: "text", Tenant: "tenant", SenderTenant: "tenant", AppID: "app", ChatID: "oc_FAKE_000_0000", SenderType: "user"}
	return m
}
func TestFR1HubRoutingAndBoundaries(t *testing.T) {
	t.Run("FR1-007-hit-dedup-no-sticky-renewal", func(t *testing.T) {
		r, j := fr1HubFixture(t)
		r.choose("Beta")
		before := *r.state()
		m := fr1Inbound(r, "in_hit", "reply-content")
		res, handled, e := r.hub.dispatchFeishuReply(r.ctx, m, "reply-content")
		if e != nil || !handled || res.Reply != "" {
			t.Fatalf("hit %v %v %v", res, handled, e)
		}
		o, _ := j.GetOperation(r.ctx, feishureply.OperationID(j.mapping.Scope, m.ID))
		d, e := r.repo.GetFR1Delivery(r.ctx, o.ID)
		if e != nil || d == nil || d.SessionName != "agentalpha167" {
			t.Fatalf("wrong original target %v %v", d, e)
		}
		if !strings.Contains(d.Provenance, `"kind":"feishu"`) {
			t.Fatalf("FR1-003 Feishu provenance lost %q", d.Provenance)
		}
		var original model.Envelope
		if json.Unmarshal([]byte(d.Envelope), &original) != nil || metaString(original.Meta, "source_bot_channel_id") != "devplatform" || metaString(original.Meta, "source_kind") != "feishu" {
			t.Fatal("FR1-003 reply lost canonical source context")
		}

		got := r.readEnvUntil(r.peers["agentalpha167"], time.Second, func(e model.Envelope) bool { return e.Body == expectedFeishuReturnBody(e.From, "reply-content") })
		if got == nil {
			t.Fatal("FR1-007 no physical reply")
		}
		_, _, e = r.hub.dispatchFeishuReply(r.ctx, m, "reply-content")
		if e != nil {
			t.Fatal(e)
		}
		if len(j.ops) != 1 {
			t.Fatal("duplicate operation")
		}
		r.hub.mu.Lock()
		var events []string
		if st := r.hub.terminals[terminalKey(AgentKeyID("zzc"), "agentalpha167")]; st != nil {
			events = append(events, st.eventRing...)
		}
		r.hub.mu.Unlock()
		posted := 0
		for _, raw := range events {
			var event map[string]any
			if json.Unmarshal([]byte(raw), &event) == nil && event["kind"] == "input_posted" && event["delivery_id"] == d.ID {
				posted++
			}
		}
		if posted != 1 {
			t.Fatalf("FR1-007 View input observation count=%d want1", posted)
		}
		after := r.state()
		if after.AgentID != before.AgentID || !after.ExpiresAt.Equal(before.ExpiresAt) {
			t.Fatal("reply changed sticky selection or TTL")
		}
	})
	t.Run("FR1-007-M0-no-body-own-candidates", func(t *testing.T) {
		r, _ := fr1HubFixture(t)
		r.choose("Beta")
		m := fr1Inbound(r, "miss", "private")
		m.FeishuReply.ParentID = "missing"
		res, handled, e := r.hub.dispatchDefaultPersonalSession(r.ctx, m, "private")
		if e != nil || !handled || !strings.Contains(res.Reply, "正文未投递") || !strings.Contains(res.Reply, "#Beta.zzc") || r.repo.count() != 0 {
			t.Fatalf("M0 failed: %v %v count=%d", res, e, r.repo.count())
		}
	})
	t.Run("FR1-007-selector-before-reply", func(t *testing.T) {
		r, _ := fr1HubFixture(t)
		m := fr1Inbound(r, "selector", "#Beta explicit")
		m.FeishuReply.ParentID = "missing"
		res, handled, e := r.hub.dispatchSelector(r.ctx, m, "#Beta explicit")
		if e != nil || !handled || res.Reply != "" || r.repo.count() != 1 || r.repo.last().Body != expectedFeishuReturnBody(r.repo.last().From, "explicit") {
			t.Fatalf("selector lost: %v %v count=%d", res, e, r.repo.count())
		}
	})
	for _, tc := range []struct {
		name   string
		change func(*model.Message)
	}{
		{"unverified", func(m *model.Message) { m.FeishuReply.FR1Verified = false }},
		{"wrong-tenant", func(m *model.Message) { m.FeishuReply.Tenant = "foreign" }},
		{"wrong-app", func(m *model.Message) { m.FeishuReply.AppID = "foreign" }},
		{"sender-tenant-missing", func(m *model.Message) { m.FeishuReply.SenderTenant = "" }},
		{"forged-content", func(m *model.Message) { m.Content = "changed" }},
		{"root-not-parent", func(m *model.Message) { m.FeishuReply.RootID = m.FeishuReply.ParentID; m.FeishuReply.ParentID = "" }},
		{"missing-time", func(m *model.Message) { m.FeishuReply.CreatedMillis = "" }},
		{"old-time", func(m *model.Message) {
			m.FeishuReply.CreatedMillis = strconv.FormatInt(m.CreatedAt.Add(-8*24*time.Hour).UnixMilli(), 10)
		}},
		{"proxy", func(m *model.Message) { m.IngressProvenance = model.IngressUntrusted }},
	} {
		t.Run("FR1-003-"+tc.name, func(t *testing.T) {
			r, _ := fr1HubFixture(t)
			m := fr1Inbound(r, "bad", "private")
			tc.change(&m)
			res, handled, e := r.hub.dispatchFeishuReply(r.ctx, m, "private")
			if e != nil || !handled || res.Reply == "" || r.repo.count() != 0 {
				t.Fatalf("unsafe reply accepted: %v %v sends=%d", res, e, r.repo.count())
			}
		})
	}
	t.Run("FR1-003-cross-recipient", func(t *testing.T) {
		r, j := fr1HubFixture(t)
		j.mapping.Recipient = "ou_FAKE5"
		res, _, _ := r.hub.dispatchFeishuReply(r.ctx, fr1Inbound(r, "foreign", "private"), "private")
		if res.Reply == "" || r.repo.count() != 0 {
			t.Fatal("cross recipient delivered")
		}
	})
	t.Run("FR1-003-journal-outage-is-not-miss", func(t *testing.T) {
		r, j := fr1HubFixture(t)
		j.failLookup = true
		res, _, _ := r.hub.dispatchFeishuReply(r.ctx, fr1Inbound(r, "pgdown", "private"), "private")
		if !strings.Contains(res.Reply, "无法验证") || r.repo.count() != 0 {
			t.Fatal("PG outage became fallback")
		}
	})
	t.Run("FR1-005-SQLite-failed-pending-retry-original", func(t *testing.T) {
		r, j := fr1HubFixture(t)
		r.repo.failRoute = true
		m := fr1Inbound(r, "sqlfail", "once")
		res, _, _ := r.hub.dispatchFeishuReply(r.ctx, m, "once")
		o, _ := j.GetOperation(r.ctx, feishureply.OperationID(j.mapping.Scope, m.ID))
		if res.Reply == "" || o.State != "pending" || r.repo.count() != 0 {
			t.Fatal("N1 clear SQLite failure incorrectly accepted")
		}
		r.repo.failRoute = false
		j.mapping.SenderAgentID = r.agents["beta"]
		_, _, _ = r.hub.dispatchFeishuReply(r.ctx, m, "once")
		d, _ := r.repo.GetFR1Delivery(r.ctx, o.ID)
		if d == nil || d.SessionName != "agentalpha167" {
			t.Fatal("N1 retry changed frozen target")
		}
	})
	t.Run("FR1-005-PG-checkpoint-failure-no-duplicate", func(t *testing.T) {
		r, j := fr1HubFixture(t)
		j.failAccept = true
		m := fr1Inbound(r, "checkpoint", "once")
		if e := r.repo.SQLite.EnqueueMessage(r.ctx, m); e != nil {
			t.Fatal(e)
		}
		res, _, _ := r.hub.dispatchFeishuReply(r.ctx, m, "once")
		if res.Reply == "" || r.repo.count() != 1 {
			t.Fatal("checkpoint failed evidence missing")
		}
		j.failAccept = false
		r.hub.FeishuReplies.Enabled = false // independent of capture and provider replay
		if e := r.hub.reconcileFR1Pending(r.ctx); e != nil {
			t.Fatal(e)
		}
		o, e := j.GetOperation(r.ctx, feishureply.OperationID(j.mapping.Scope, m.ID))
		if e != nil || o.State != "accepted" {
			t.Fatalf("FR1-005 maintenance did not settle existing SQLite evidence: %v %v", o, e)
		}
		got := r.readEnvUntil(r.peers["agentalpha167"], time.Second, func(e model.Envelope) bool { return e.Body == expectedFeishuReturnBody(e.From, "once") })
		if got == nil {
			t.Fatal("FR1-005 reconciled delivery never reached physical writer")
		}

		if r.repo.count() != 1 {
			t.Fatal("checkpoint retry duplicated SQLite")
		}
	})
	t.Run("FR1-005-accepted-but-missing-SQLite-no-replay", func(t *testing.T) {
		r, j := fr1HubFixture(t)
		m := fr1Inbound(r, "accepted-missing", "once")
		_, _, _ = r.hub.dispatchFeishuReply(r.ctx, m, "once")
		id := feishureply.OperationID(j.mapping.Scope, m.ID)
		j.mu.Lock()
		o := j.ops[id]
		j.mu.Unlock()
		if o.State != "accepted" {
			t.Fatal("fixture not accepted")
		}
		fresh, _, _ := newTestHub(t)
		r.hub.Repo = fresh.Repo
		res, _, _ := r.hub.dispatchFeishuReply(r.ctx, m, "once")
		if res.Reply == "" {
			t.Fatal("FR1-005 accepted missing SQLite replayed")
		}
		stored, e := r.hub.Repo.GetSessionDelivery(r.ctx, o.DeliveryID)
		if e != nil || stored != nil {
			t.Fatal("FR1-005 corrupt accepted evidence fabricated")
		}
	})
	t.Run("FR1-009-010-A-does-not-collect-accounts", func(t *testing.T) {
		r, j := fr1HubFixture(t)
		m := fr1Inbound(r, "no-b", "hello")
		_, _, _ = r.hub.dispatchFeishuReply(r.ctx, m, "hello")
		ids, e := r.svc.Store.ResolveIdentity(r.ctx, identity.Identity{Provider: "feishu", Issuer: "devplatform", Subject: "ou_FAKE4"})
		if e != nil || ids == nil || ids.UserIDLC() != "zzc" || len(j.ops) != 1 {
			t.Fatalf("A changed identity inventory %v %v", ids, e)
		}
	})
}
func TestFR1OriginalIdentityCapture(t *testing.T) {
	r, j := fr1HubFixture(t)
	ag, e := r.svc.Store.GetAgent(r.ctx, r.agID)
	if e != nil {
		t.Fatal(e)
	}
	msg := model.Message{ID: "original", ChatEntityID: "devplatform:personal:ou_FAKE4", BotChannelID: "devplatform", ChatType: model.ChatPersonal, Content: `{"text":"hello"}`}
	ctx := withAMRRootSourceIdentity(r.ctx, amrRootSourceIdentity{agentID: r.agID, credential: ag.CredentialHash, keyID: AgentKeyID("zzc"), sessionName: "agentalpha167"})
	if e = r.hub.prepareFeishuReply(ctx, model.Envelope{}, &msg, "ou_FAKE4"); e != nil || msg.FR1IntentID == "" || len(j.prepared) != 1 || j.prepared[0].SenderAgentID != r.agID {
		t.Fatalf("FR1-002 stable identity missing: %v %+v", e, j.prepared)
	}
	missing := msg
	missing.FR1IntentID = ""
	missing.ID = "missing"
	if e = r.hub.prepareFeishuReply(r.ctx, model.Envelope{}, &missing, "ou_FAKE4"); e != nil || missing.FR1IntentID != "" {
		t.Fatal("FR1-002 invented sender by name")
	}
}
func TestFR1GuardAfterFeatureOffAndWriteGate(t *testing.T) {
	r, j := fr1HubFixture(t)
	r.hub.mu.Lock()
	target := r.hub.sessionClients[AgentKeyID("zzc")]["agentalpha167"]
	r.hub.mu.Unlock()
	o := feishureply.Operation{ID: "guard-op", Scope: j.mapping.Scope, TargetAgentID: r.agID, PrincipalLC: "zzc", Decision: "hit", State: "accepted", DeliveryID: "guard-delivery", ExpiresAt: r.now().Add(time.Hour)}
	j.ops[o.ID] = o
	env := model.Envelope{ID: "message", Body: "private", From: "feishu", To: sessionAddress(target.sessionName, target.keyID), Meta: map[string]any{"fr1_operation_id": o.ID}}
	raw, _ := json.Marshal(env)
	d := &model.SessionDelivery{ID: o.DeliveryID, FR1OperationID: o.ID, Envelope: string(raw)}
	r.hub.FeishuReplies.Enabled = false
	t.Setenv("DW_FEISHU_STICKY_ENABLED", "0")
	// Hold the actual socket gate; no PG row lock/authorization may be attempted.
	target.writeGateOnce.Do(func() { target.writeGate = make(chan struct{}, 1); target.writeGate <- struct{}{} })
	<-target.writeGate
	called := make(chan struct{}, 1)
	j.admission = func() { called <- struct{}{} }
	done := make(chan error, 1)
	go func() { done <- r.hub.writeSubAgentDelivery(r.ctx, target, d, env) }()
	select {
	case <-called:
		t.Fatal("FR1-006 PG admission before actual connection gate")
	case <-time.After(30 * time.Millisecond):
	}
	// Mark current identity revoked without disconnect side effects; old c still
	// exists, so passing this test requires the authorization check itself.
	if _, e := r.svc.Store.Revoke(r.ctx, r.agID, "zzc", "zzc", time.Now()); e != nil {
		t.Fatal(e)
	}
	target.writeGate <- struct{}{}
	select {
	case e := <-done:
		if !errors.Is(e, feishureply.ErrDenied) {
			t.Fatalf("FR1-006 revoked write returned %v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("FR1-006 lock order deadlock")
	}
	if e := r.hub.RouteEnvelope(r.ctx, env); !errors.Is(e, feishureply.ErrDenied) {
		t.Fatalf("FR1-006 forged reference accepted %v", e)
	}
}

func TestFR1ReplyOriginCarriesOriginalJobIdentity(t *testing.T) {
	r, j := fr1HubFixture(t)
	ag, e := r.svc.Store.GetAgent(r.ctx, r.agID)
	if e != nil {
		t.Fatal(e)
	}
	r.hub.RegisterBot("devplatform", "ExampleBot_FAKE_TEST_ONLY")
	out := bus.NewDBQueue(r.repo.SQLite, model.DirectionOut)
	r.hub.Outbound = out
	inbound := model.Envelope{ID: "human-source", To: sessionAddress("agentalpha167", AgentKeyID("zzc")), From: feishuAddress("ou_FAKE4", AgentKeyID("zzc"), "ExampleBot_FAKE_TEST_ONLY"), Body: "ask", Meta: map[string]any{"type": "delivery", "source_bot_channel_id": "devplatform", "source_chat_type": "personal"}}
	raw, _ := json.Marshal(inbound)
	d := model.SessionDelivery{ID: "human-delivery", KeyID: AgentKeyID("zzc"), SessionName: "agentalpha167", Envelope: string(raw), SourceMessageID: inbound.ID, SourceType: "feishu_inbound"}
	if e = r.repo.EnqueueSessionDelivery(r.ctx, d); e != nil {
		t.Fatal(e)
	}
	p := testAMRProcessor()
	p.hub = r.hub
	p.routeEnvelope = r.hub.RouteEnvelope
	p.routeTimeout = time.Second
	p.replyToOrigin(amrRouteJob{key: amrTurnKey{KeyID: d.KeyID, Session: d.SessionName, DeliveryID: d.ID, TurnID: "turn"}, body: "reply", sourceAgentID: r.agID, sourceCredential: ag.CredentialHash})
	m := waitOutbound(t, r.ctx, out)
	if m == nil || m.FR1IntentID == "" || len(j.prepared) != 1 || j.prepared[0].SenderAgentID != r.agID {
		t.Fatalf("FR1-002 reply origin lost original job identity message=%+v captures=%d", m, len(j.prepared))
	}
}

func TestFR1ConnectionReplacementDuringAdmission(t *testing.T) {
	r, j := fr1HubFixture(t)
	r.hub.mu.Lock()
	target := r.hub.sessionClients[AgentKeyID("zzc")]["agentalpha167"]
	r.hub.mu.Unlock()
	o := feishureply.Operation{ID: "replace-op", Scope: j.mapping.Scope, TargetAgentID: r.agID, PrincipalLC: "zzc", Decision: "hit", State: "accepted", DeliveryID: "replace-delivery", ExpiresAt: r.now().Add(time.Hour)}
	j.ops[o.ID] = o
	env := model.Envelope{Body: "private", Meta: map[string]any{"fr1_operation_id": o.ID}}
	raw, _ := json.Marshal(env)
	d := &model.SessionDelivery{ID: o.DeliveryID, FR1OperationID: o.ID, Envelope: string(raw)}
	j.admission = func() {
		r.hub.mu.Lock()
		r.hub.sessionClients[target.keyID][target.sessionName] = &sessionClient{keyID: target.keyID, sessionName: target.sessionName, metricsAgentID: target.metricsAgentID}
		r.hub.mu.Unlock()
	}
	e := r.hub.writeSubAgentDelivery(r.ctx, target, d, env)
	r.hub.mu.Lock()
	r.hub.sessionClients[target.keyID][target.sessionName] = target
	r.hub.mu.Unlock()
	if !errors.Is(e, feishureply.ErrDenied) {
		t.Fatalf("FR1-006 replaced generation crossed physical boundary: %v", e)
	}
}

func TestFR1MaintenanceOwnedAndIndependentOfFlags(t *testing.T) {
	t.Setenv("DW_FEISHU_STICKY_ENABLED", "0")
	h, db, ctx := newTestHub(t)
	j := &fr1HubJournal{}
	h.FeishuReplies = &feishureply.Controller{Journal: j, Latch: db, Enabled: false}
	before := h.lifetime().background.Snapshot()["owned"]
	h.StartFeishuReplyMaintenance()
	if h.FeishuReplies.Reconcile == nil {
		t.Fatal("FR1-005 maintenance reconciliation not wired")
	}
	h.StartFeishuReplyMaintenance()
	if h.lifetime().background.Snapshot()["owned"] != before+1 {
		t.Fatal("FR1-008 disabled maintenance missing or duplicated")
	}
	h.Close()
	if h.lifetime().background.Snapshot()["owned"] != 0 {
		t.Fatal("FR1-008 maintenance escaped Hub shutdown")
	}
	_ = ctx
}

func TestFR1ReconciliationRejectsUnboundStoredBody(t *testing.T) {
	r, j := fr1HubFixture(t)
	j.failAccept = true
	m := fr1Inbound(r, "bad-reconcile", "private")
	if e := r.repo.SQLite.EnqueueMessage(r.ctx, m); e != nil {
		t.Fatal(e)
	}
	_, _, _ = r.hub.dispatchFeishuReply(r.ctx, m, "private")
	id := feishureply.OperationID(j.mapping.Scope, m.ID)
	j.mu.Lock()
	o := j.ops[id]
	o.HMAC = "wrong-body"
	j.ops[id] = o
	j.mu.Unlock()
	j.failAccept = false
	if e := r.hub.reconcileFR1Pending(r.ctx); e != nil {
		t.Fatal(e)
	}
	o, _ = j.GetOperation(r.ctx, id)
	if o.State != "pending" || r.repo.count() != 1 {
		t.Fatalf("FR1-005 reconciliation accepted unbound body %v", o.State)
	}
}
func TestFR1ReconciliationDoesNotInventSQLiteSubmission(t *testing.T) {
	r, j := fr1HubFixture(t)
	r.repo.failRoute = true
	m := fr1Inbound(r, "missing-sqlite", "private")
	if e := r.repo.SQLite.EnqueueMessage(r.ctx, m); e != nil {
		t.Fatal(e)
	}
	_, _, _ = r.hub.dispatchFeishuReply(r.ctx, m, "private")
	r.repo.failRoute = false
	if e := r.hub.reconcileFR1Pending(r.ctx); e != nil {
		t.Fatal(e)
	}
	o, _ := j.GetOperation(r.ctx, feishureply.OperationID(j.mapping.Scope, m.ID))
	if o.State != "pending" || r.repo.count() != 0 {
		t.Fatal("FR1-005 maintenance invented a new submission without retained delivery")
	}
}

func TestFR1ReconciliationWakesAmbiguousAcceptedRow(t *testing.T) {
	r, j := fr1HubFixture(t)
	j.failAccept = true
	m := fr1Inbound(r, "ambiguous-accepted", "existing")
	if e := r.repo.SQLite.EnqueueMessage(r.ctx, m); e != nil {
		t.Fatal(e)
	}
	_, _, _ = r.hub.dispatchFeishuReply(r.ctx, m, "existing")
	id := feishureply.OperationID(j.mapping.Scope, m.ID)
	j.mu.Lock()
	o := j.ops[id]
	o.State = "accepted"
	o.DeliveryID = "fr1_" + o.ID
	j.ops[id] = o
	j.mu.Unlock()
	// Accept continues to fail: reconciliation must read the committed state and
	// wake the same retained row, without needing a second acceptance RPC.
	if e := r.hub.reconcileFR1Pending(r.ctx); e != nil {
		t.Fatal(e)
	}
	got := r.readEnvUntil(r.peers["agentalpha167"], time.Second, func(e model.Envelope) bool { return e.Body == expectedFeishuReturnBody(e.From, "existing") })
	if got == nil || r.repo.count() != 1 {
		t.Fatal("FR1-005 ambiguous accepted row was not recovered without re-submission")
	}
}

// Count calls at the production queue boundary and delegate to real SQLite, so
// ignoring prepare errors cannot pass by merely omitting an FR1 marker.
type fr1PrepareQueue struct {
	*bus.DBQueue
	enqueues int
}

func (q *fr1PrepareQueue) Enqueue(ctx context.Context, m model.Message) error {
	q.enqueues++
	return q.DBQueue.Enqueue(ctx, m)
}

func TestFR1PrepareFailureNoOutboundEnqueue(t *testing.T) {
	for _, tc := range []struct {
		name      string
		committed bool
	}{
		{"PG-prepare-explicit-failure", false},
		{"PG-prepare-commit-unknown", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, j := fr1HubFixture(t)
			ag, err := r.svc.Store.GetAgent(r.ctx, r.agID)
			if err != nil {
				t.Fatal(err)
			}
			q := &fr1PrepareQueue{DBQueue: bus.NewDBQueue(r.repo.SQLite, model.DirectionOut)}
			r.hub.Outbound = q
			ctx := withAMRRootSourceIdentity(r.ctx, amrRootSourceIdentity{agentID: r.agID, credential: ag.CredentialHash, keyID: AgentKeyID("zzc"), sessionName: "agentalpha167"})
			env := model.Envelope{ID: "prepare-fault", From: sessionAddress("agentalpha167", string(AgentKeyID("zzc"))), To: "feishu:ou_FAKE4", Body: "private reply"}
			to := address{Kind: addressFeishu, OpenID: "ou_FAKE4", BotName: "devplatform"}
			injected := errors.New(tc.name)
			j.prepareErr, j.prepareCommitBeforeError = injected, tc.committed
			err = r.hub.routeToFeishu(ctx, to, env)
			if q.enqueues != 0 {
				t.Fatalf("FR1-R1 prepare error crossed outbound Enqueue: calls=%d", q.enqueues)
			}
			if !errors.Is(err, injected) {
				t.Fatalf("FR1-R1 prepare error not propagated: got=%v want=%v", err, injected)
			}
			if j.prepareCalls != 1 || len(j.prepared) != map[bool]int{false: 0, true: 1}[tc.committed] {
				t.Fatalf("fault injection not reached: calls=%d committed=%d", j.prepareCalls, len(j.prepared))
			}
			if m, err := q.Dequeue(r.ctx); err != nil || m != nil {
				t.Fatalf("FR1-R1 SQLite outbound not empty: message=%+v err=%v", m, err)
			}
			// Clear only the fault. A healthy call through the same production
			// route and real queue must produce exactly one marked outbound row.
			j.prepareErr, j.prepareCommitBeforeError = nil, false
			if err := r.hub.routeToFeishu(ctx, to, env); err != nil || q.enqueues != 1 {
				t.Fatalf("healthy prepare control failed: err=%v calls=%d", err, q.enqueues)
			}
			m, err := q.Dequeue(r.ctx)
			if err != nil || m == nil || m.FR1IntentID == "" || m.ID != env.ID {
				t.Fatalf("healthy marked SQLite row missing: message=%+v err=%v", m, err)
			}
		})
	}
}
