package m8

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/bus"
	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

func externalHubFixture(t *testing.T, beforeWS ...func(*agentEnv)) (*agentEnv, *subAgentWire, *store.SQLite) {
	t.Helper()
	e := newAgentEnv(t)
	bindFeishuForAgentEnv(t, e, "ou_FAKE4")
	db := e.hub.Repo.(*store.SQLite)
	e.hub.Outbound = bus.NewDBQueue(db, model.DirectionOut)
	e.hub.RegisterBot("devplatform", "ExampleBot_FAKE_TEST_ONLY")
	e.hub.FeishuReplies = &feishureply.Controller{Latch: db, Key: []byte(strings.Repeat("k", 32)), Domains: map[string]feishureply.Domain{"devplatform": {AppID: "app", Tenant: "tenant", Epoch: "epoch1"}}, CheckDomain: func(context.Context, feishureply.Scope) error { return nil }}
	cfg := externalsend.DefaultConfig()
	cfg.Enabled = true
	if err := e.hub.ConfigureExternalSend(e.ctx, cfg, []byte(strings.Repeat("b", 32))); err != nil {
		t.Fatal(err)
	}
	for _, setup := range beforeWS {
		setup(e)
	}
	w := subWire(t, e)
	w.send(model.Envelope{Meta: map[string]any{"type": "session_capabilities", externalSendCapability: true, "external_send_cap_nonce": strings.Repeat("1", 32)}})
	cap := w.typ("outbound_capabilities")
	if !metaBool(cap.Meta, externalSendCapability) || metaString(cap.Meta, "external_sender_agent_id") != e.agID {
		t.Fatalf("external stable capability not negotiated: %+v", cap.Meta)
	}
	return e, w, db
}
func externalHubEnvelope(id string) model.Envelope {
	return model.Envelope{ID: id, From: "agentalpha167#enrolled", To: "ou_FAKE4#u_zzc#ExampleBot_FAKE_TEST_ONLY", Body: "external native body", Meta: map[string]any{externalSendCapability: true, "external_send_nonce": strings.Repeat("2", 32), "external_request_digest": strings.Repeat("3", 64), ipcBodyAMRMetaKey: true}}
}
func TestExternalHubDurableAdmissionQueryAndConflict(t *testing.T) {
	e, w, db := externalHubFixture(t)
	env := externalHubEnvelope(strings.Repeat("a", 32))
	w.send(env)
	response := w.typ(externalSendCapability)
	if !metaBool(response.Meta, "durable") || metaString(response.Meta, "state") != externalsend.Queued {
		t.Fatalf("Hub queue is not API acceptance: %+v", response.Meta)
	}
	key := externalsend.Key{Sender: e.agID, Owner: AgentKeyID("zzc"), Source: env.ID}
	r, err := db.GetExternalSendResult(e.ctx, key)
	if err != nil || r == nil || r.JobID == env.ID {
		t.Fatalf("composite identity did not own independent job: %+v %v", r, err)
	}
	m, err := db.GetExternalSendPayload(e.ctx, r.JobID)
	if err != nil || m == nil || m.Direction != model.DirectionOut {
		t.Fatalf("not atomically queued %+v %v", m, err)
	}
	// Repeating the same intent reads the durable result instead of calling Route.
	w.send(env)
	again := w.typ(externalSendCapability)
	if metaString(again.Meta, "state") != externalsend.Queued {
		t.Fatal(again.Meta)
	}
	env.Body = "changed semantic body with unchanged client digest"
	w.send(env)
	conflict := w.typ(externalSendCapability)
	if metaString(conflict.Meta, "reason") != "idempotency_conflict" {
		t.Fatal("client digest trusted instead of server body", conflict.Meta)
	}
	// The fact injection stands for the separately tested native worker boundary;
	// this test verifies Hub persistence/control, not a real Feishu API call.
	if _, ok, err := db.BeginExternalSend(e.ctx, r.JobID, "native-attempt"); err != nil || !ok {
		t.Fatal(err)
	}
	if err = db.CompleteExternalSend(e.ctx, r.JobID, "native-attempt", "om_FAKE00_0000", time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	q := model.Envelope{To: "workpulse#enrolled", Meta: map[string]any{"type": "external_send_status_query_v1", "version": 1, "nonce": strings.Repeat("4", 32), "source_message_id": key.Source, "request_digest": r.RequestDigest, "no_mirror": true}}
	w.send(q)
	status := w.typ("external_send_status_result_v1")
	if metaString(status.Meta, "state") != externalsend.Sent || metaString(status.Meta, "external_message_id") != "om_FAKE00_0000" {
		t.Fatalf("durable API fact not queried %+v", status.Meta)
	}
	preserved, err := db.GetExternalSendResult(e.ctx, key)
	if err != nil || preserved.JobID != r.JobID || preserved.Attempt != "native-attempt" {
		t.Fatalf("query altered intent %+v %v", preserved, err)
	}
	q.To = "workpulse#u_other"
	w.send(q)
	denied := w.typ("external_send_status_result_v1")
	if metaString(denied.Meta, "state") != externalsend.Rejected || metaString(denied.Meta, "external_message_id") != "" {
		t.Fatalf("cross-owner status leaked %+v", denied.Meta)
	}
}
func TestExternalHubPGPrepareFailureNeverAdmitsQueue(t *testing.T) {
	for _, commitUnknown := range []bool{false, true} {
		t.Run(map[bool]string{false: "definite", true: "commit_unknown"}[commitUnknown], func(t *testing.T) {
			r, j := fr1HubFixture(t)
			r.hub.FeishuReplies.CheckDomain = func(context.Context, feishureply.Scope) error { return nil }
			r.hub.Outbound = bus.NewDBQueue(r.repo, model.DirectionOut)
			r.hub.RegisterBot("devplatform", "ExampleBot_FAKE_TEST_ONLY")
			cfg := externalsend.DefaultConfig()
			cfg.Enabled = true
			if err := r.hub.ConfigureExternalSend(r.ctx, cfg, []byte(strings.Repeat("b", 32))); err != nil {
				t.Fatal(err)
			}
			j.prepareErr = errors.New("injected prepare failure")
			j.prepareCommitBeforeError = commitUnknown
			r.hub.mu.Lock()
			c := r.hub.sessionClients[AgentKeyID("zzc")]["agentalpha167"]
			r.hub.mu.Unlock()
			c.stateMu.Lock()
			c.externalSendReady = true
			c.stateMu.Unlock()
			env := externalHubEnvelope(strings.Repeat("c", 32))
			env.From = sessionAddress("agentalpha167", AgentKeyID("zzc"))
			ctx := context.WithValue(r.ctx, subAgentClientKey{}, c)
			if !r.hub.handleExternalSend(ctx, c, env) {
				t.Fatal("external request not handled")
			}
			key := externalsend.Key{Sender: r.agID, Owner: AgentKeyID("zzc"), Source: env.ID}
			record, err := r.repo.GetExternalSendResult(r.ctx, key)
			if err != nil || record == nil || record.State != externalsend.Unknown {
				t.Fatalf("failed Prepare outcome %+v %v", record, err)
			}
			msg, err := r.repo.GetExternalSendPayload(r.ctx, record.JobID)
			if err != nil || msg != nil {
				t.Fatalf("PG Prepare failure reached external queue %+v %v", msg, err)
			}
			if j.prepareCalls != 1 {
				t.Fatalf("did not exercise real Prepare error: calls=%d", j.prepareCalls)
			}
		})
	}
}
func TestExternalHubNumberDecoderDoesNotRoundBusinessMetadata(t *testing.T) {
	var env model.Envelope
	raw := []byte(`{"id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","meta":{"external_send_receipt_v1":true,"kind":9007199254740993}}`)
	if err := decodeExternalSendNumbers(raw, &env); err != nil {
		t.Fatal(err)
	}
	number, ok := env.Meta["kind"].(json.Number)
	if !ok || number.String() != "9007199254740993" {
		t.Fatalf("business metadata precision lost: %#v", env.Meta["kind"])
	}
	if err := decodeExternalSendNumbers(append(raw, []byte(` {}`)...), &env); err == nil {
		t.Fatal("trailing JSON accepted")
	}
}

func TestExternalHubSupportedConnectionCannotDowngradeToLegacySend(t *testing.T) {
	e, w, db := externalHubFixture(t)
	e.hub.RegisterBot("devplatform", "机器人")
	targets := []string{"ou_FAKE4#u_zzc#ExampleBot_FAKE_TEST_ONLY", " ou_FAKE4#u_zzc#ExampleBot_FAKE_TEST_ONLY ", "ou_FAKE4#u_zzc#机器人"}
	targets = append(targets, targets...)
	e.hub.mu.Lock()
	current := e.hub.sessionClients[AgentKeyID("zzc")]["agentalpha167"]
	e.hub.mu.Unlock()
	for _, legacyMeta := range []map[string]any{{}, {"kind": "reply"}, {"type": "terminal_output"}, {"type": "session_event"}, {"producer": true}} {
		env := externalHubEnvelope(strings.Repeat("0", 32))
		env.Meta = legacyMeta
		if e.hub.handleExternalSend(e.ctx, current, env) {
			t.Fatalf("B captured legacy reply/mirror/producer/control traffic: %+v", legacyMeta)
		}
	}

	for n, target := range targets {
		env := externalHubEnvelope(strings.Repeat(string(rune('a'+n)), 32))
		env.To = target
		delete(env.Meta, externalSendCapability)
		delete(env.Meta, "external_send_nonce")
		delete(env.Meta, "external_request_digest")
		if n >= 3 {
			env.Meta = map[string]any{externalSendCapability: false}
		} // New helper's late-negotiation fallback has no business AMR marker.
		w.send(env)
		w.send(model.Envelope{To: "workpulse#enrolled", Meta: map[string]any{"type": "external_send_status_query_v1", "version": 1, "nonce": strings.Repeat("5", 32), "source_message_id": env.ID, "request_digest": strings.Repeat("3", 64)}})
		result := w.typ("external_send_status_result_v1")
		if metaString(result.Meta, "state") != externalsend.Unknown {
			t.Fatal(result.Meta)
		}
		if m, err := db.GetExternalSendPayload(e.ctx, env.ID); err != nil || m != nil {
			t.Fatalf("new capable connection fell through unguarded legacy queue target=%q message_present=%t err=%v", target, m != nil, err)
		}
	}
	legacy := externalHubEnvelope(strings.Repeat("9", 32))
	legacy.Meta = map[string]any{}
	w.send(legacy)
	w.send(model.Envelope{To: "workpulse#enrolled", Meta: map[string]any{"type": "external_send_status_query_v1", "version": 1, "nonce": strings.Repeat("8", 32), "source_message_id": legacy.ID, "request_digest": strings.Repeat("3", 64)}})
	w.typ("external_send_status_result_v1")
	if msg, err := db.GetExternalSendPayload(e.ctx, legacy.ID); err != nil || msg == nil {
		t.Fatalf("legacy automatic mirror lost its original outbound path: present=%t err=%v", msg != nil, err)
	}

}

// A temporary directory outage may reject bodies, but cannot turn an already
// supported protocol into the legacy unguarded sender.
type externalDirectoryUnavailable struct {
	identity.Store
	unavailable atomic.Bool
}

func (s *externalDirectoryUnavailable) GetAgent(ctx context.Context, id string) (*identity.Agent, error) {
	if s.unavailable.Load() {
		return nil, errors.New("synthetic directory unavailable")
	}
	return s.Store.GetAgent(ctx, id)
}
func TestExternalCapabilitySurvivesDirectoryOutageWithoutLegacyFallback(t *testing.T) {
	var directory *externalDirectoryUnavailable
	e, w, db := externalHubFixture(t, func(e *agentEnv) {
		e.hub.mu.Lock()
		connected := e.hub.sessionClients[AgentKeyID("zzc")]["agentalpha167"] != nil
		e.hub.mu.Unlock()
		if connected {
			t.Fatal("EXT_CAP_OUTAGE_PROXY_MUST_PRECEDE_WS")
		}
		// Install once before WS readers start; never swap Store during teardown.
		directory = &externalDirectoryUnavailable{Store: e.hub.Identity.Store}
		e.hub.Identity.Store = directory
	})
	directory.unavailable.Store(true)
	w.send(model.Envelope{Meta: map[string]any{"type": "session_capabilities", externalSendCapability: true, "external_send_cap_nonce": strings.Repeat("6", 32)}})
	cap := w.typ("outbound_capabilities")
	if !metaBool(cap.Meta, externalSendCapability) {
		t.Fatal("directory outage withheld B protocol support")
	}
	env := externalHubEnvelope(strings.Repeat("e", 32))
	w.send(env)
	denied := w.typ(externalSendCapability)
	if metaString(denied.Meta, "state") != externalsend.Rejected || metaBool(denied.Meta, "durable") {
		t.Fatalf("outage failed open: %+v", denied.Meta)
	}
	r, err := db.GetExternalSendResult(e.ctx, externalsend.Key{Sender: e.agID, Owner: AgentKeyID("zzc"), Source: env.ID})
	if err != nil || r != nil {
		t.Fatalf("unauthorized directory outage admitted business: %+v %v", r, err)
	}
}

type externalFactJournal struct {
	feishureply.Journal
	Fact feishureply.Intent
}

func (j *externalFactJournal) Get(context.Context, string) (feishureply.Intent, error) {
	return j.Fact, nil
}
func TestExternalPGFactRepairRequiresExactImmutableBindings(t *testing.T) {
	e, _, db := externalHubFixture(t)
	h := e.hub
	ctx := e.ctx
	ag, err := e.svc.Store.GetAgent(ctx, e.agID)
	if err != nil {
		t.Fatal(err)
	}
	key := externalsend.Key{Sender: e.agID, Owner: AgentKeyID("zzc"), Source: strings.Repeat("f", 32)}
	r, _, err := db.ReserveExternalSend(ctx, externalsend.Record{Key: key, RequestDigest: strings.Repeat("1", 64), SemanticDigest: strings.Repeat("2", 64), CredentialHash: ag.CredentialHash, KeyVersion: externalsend.KeyVersion}, externalsend.DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	scope, _ := h.FeishuReplies.Scope("devplatform")
	r.Bot = scope.Bot
	r.App = scope.App
	r.Tenant = scope.Tenant
	r.Epoch = scope.Epoch
	r.Recipient = "ou_FAKE4"
	r.ChatType = "personal"
	r.FR1IntentID = "synthetic-intent"
	const body = "synthetic signed body"
	r.PayloadHMAC = externalsend.PayloadSignature(h.ExternalSends.Key, *r, body)
	msg := model.Message{ID: r.JobID, Direction: model.DirectionOut, BotChannelID: r.Bot, ChatType: model.ChatPersonal, ChatEntityID: r.Bot + ":personal:" + r.Recipient, FR1IntentID: r.FR1IntentID, Content: `{"text":"synthetic signed body"}`}
	if err = db.CommitExternalSendMessage(ctx, *r, msg); err != nil {
		t.Fatal(err)
	}
	r, _, err = db.BeginExternalSend(ctx, r.JobID, "original-attempt")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.MarkExternalSendUnknown(ctx, r.JobID, r.Attempt); err != nil {
		t.Fatal(err)
	}
	r, err = db.GetExternalSendResult(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	fact := feishureply.Intent{ID: r.FR1IntentID, SourceID: r.JobID, SenderAgentID: key.Sender, OwnerLC: "zzc", SenderCredential: r.CredentialHash, Scope: scope, Recipient: r.Recipient, State: "sent", MessageID: "om_FAKE_000000000_0000", KeyVersion: feishureply.KeyVersion}
	fact.HMAC = feishureply.Signature(h.FeishuReplies.Key, scope, key.Sender, "zzc", feishureply.Payload{Channel: r.Bot, ToID: r.Recipient, ToType: r.ChatType, Text: body})
	journal := &externalFactJournal{Fact: fact}
	h.FeishuReplies.Journal = journal
	cases := []struct {
		name   string
		mutate func(*feishureply.Intent)
	}{
		{"job", func(i *feishureply.Intent) { i.SourceID = "another-job" }},
		{"sender", func(i *feishureply.Intent) { i.SenderAgentID = "another-stable-agent" }},
		{"owner", func(i *feishureply.Intent) { i.OwnerLC = "another-owner" }},
		{"credential", func(i *feishureply.Intent) { i.SenderCredential = "rotated-credential" }},
		{"tenant", func(i *feishureply.Intent) { i.Scope.Tenant = "FEISHU_ID_FAKE_TEST_81ba280b04" }},
		{"epoch", func(i *feishureply.Intent) { i.Scope.Epoch = "another-epoch" }},
		{"recipient", func(i *feishureply.Intent) { i.Recipient = "ou_FAKE003" }},
		{"key-version", func(i *feishureply.Intent) { i.KeyVersion = "unsupported" }},
		{"HMAC", func(i *feishureply.Intent) { i.HMAC = strings.Repeat("0", 64) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			journal.Fact = fact
			tc.mutate(&journal.Fact)
			if h.restoreExternalSendFact(ctx, r) != nil {
				t.Fatal("mismatched PG fact confirmed unrelated B result")
			}
			got, e := db.GetExternalSendResult(ctx, key)
			if e != nil || got.State != externalsend.Unknown {
				t.Fatalf("failed repair changed state: %+v %v", got, e)
			}
		})
	}
	journal.Fact = fact
	got := h.restoreExternalSendFact(ctx, r)
	if got == nil || got.State != externalsend.Sent || got.MessageID != fact.MessageID || got.Attempt != "original-attempt" {
		t.Fatalf("exact PG fact failed metadata-only repair: %+v", got)
	}
}

func TestExternalHubQueryRateAndWaiterCapacityFailClosed(t *testing.T) {
	e, w, db := externalHubFixture(t)
	h := e.hub
	h.mu.Lock()
	c := h.sessionClients[AgentKeyID("zzc")]["agentalpha167"]
	h.mu.Unlock()
	c.stateMu.Lock()
	c.externalWaiters = h.ExternalSends.Config.MaxPending
	c.stateMu.Unlock()
	env := externalHubEnvelope(strings.Repeat("9", 32))
	w.send(env)
	denied := w.typ(externalSendCapability)
	if metaString(denied.Meta, "reason") != "external_result_capacity" {
		t.Fatal(denied.Meta)
	}
	r, err := db.GetExternalSendResult(e.ctx, externalsend.Key{Sender: e.agID, Owner: AgentKeyID("zzc"), Source: env.ID})
	if err != nil || r != nil {
		t.Fatal("waiter overload admitted new business", err)
	}
	// Every request is real WS traffic; no successful result is forged by a timer.
	h.ExternalSends.Config.QueryPerSecond = 1
	q := model.Envelope{To: "workpulse#enrolled", Meta: map[string]any{"type": "external_send_status_query_v1", "version": 1, "nonce": strings.Repeat("8", 32), "source_message_id": env.ID, "request_digest": strings.Repeat("3", 64)}}
	limited := false
	for n := 0; n < 4; n++ {
		w.send(q)
		out := w.typ("external_send_status_result_v1")
		if metaString(out.Meta, "reason") == "external_result_capacity" {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("query rate cap did not reject control overload")
	}
}

func TestExternalObserversAndMaintenanceJoinHubLifetime(t *testing.T) {
	e, w, _ := externalHubFixture(t)
	e.hub.StartExternalSendMaintenance()
	w.send(externalHubEnvelope(strings.Repeat("7", 32)))
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if e.hub.LifecycleCounts()["background_owned"] >= 2 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if e.hub.LifecycleCounts()["background_owned"] < 2 {
		t.Fatal("observer or maintenance not lifetime owned")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := e.hub.CloseContext(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.hub.LifecycleCounts()["background_owned"]; n != 0 {
		t.Fatalf("Hub shutdown left %d external result tasks", n)
	}
}

func TestExternalHubFeatureOffPreservesOldAndNewHelperOneShot(t *testing.T) {
	e := newAgentEnv(t)
	bindFeishuForAgentEnv(t, e, "ou_FAKE4")
	db := e.hub.Repo.(*store.SQLite)
	e.hub.Outbound = bus.NewDBQueue(db, model.DirectionOut)
	e.hub.RegisterBot("devplatform", "ExampleBot_FAKE_TEST_ONLY")
	if err := e.hub.ConfigureExternalSend(e.ctx, externalsend.DefaultConfig(), nil); err != nil {
		t.Fatal(err)
	}
	w := subWire(t, e)
	for n, newHelper := range []bool{false, true} {
		env := externalHubEnvelope(strings.Repeat(string(rune('5'+n)), 32))
		delete(env.Meta, externalSendCapability)
		delete(env.Meta, "external_send_nonce")
		delete(env.Meta, "external_request_digest")
		if newHelper {
			env.Meta[externalSendCapability] = false
		}
		w.send(env)
		w.send(model.Envelope{To: "workpulse#enrolled", Meta: map[string]any{"type": "external_send_status_query_v1", "version": 1, "nonce": strings.Repeat("7", 32), "source_message_id": env.ID, "request_digest": strings.Repeat("3", 64)}})
		out := w.typ("external_send_status_result_v1")
		if metaString(out.Meta, "state") == externalsend.Sent {
			t.Fatal("feature-off legacy was falsely API confirmed")
		}
		if m, err := db.GetExternalSendPayload(e.ctx, env.ID); err != nil || m == nil {
			t.Fatalf("feature-off broke one-shot compatibility new_helper=%t present=%t err=%v", newHelper, m != nil, err)
		}
	}
}
