package m8

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/bus"
	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/feishu"
	"github.com/zhangzongchu2019/dingwei/internal/feishureply"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

type fpmRig struct {
	e      *agentEnv
	s      *identity.PGStore
	pool   *repo.Pool
	access repo.AccessCtx
	now    time.Time
	ag     *identity.Agent
}

func fpmFixture(t *testing.T) *fpmRig {
	t.Helper()
	t.Setenv("FCS_RPC_URL", "")
	t.Setenv("WP_FEISHU_CONTACTS_ENABLED", "1")
	e := newAgentEnv(t)
	pool := pgtest.Pool(t)
	a, x := repo.NewAccessCtx("fpm", "synthetic PM real Hub PG fixture")
	if x != nil {
		t.Fatal(x)
	}
	now := time.Now().UTC()
	ag, x := e.svc.Store.GetAgent(e.ctx, e.agID)
	if x != nil {
		t.Fatal(x)
	}
	ddl := `CREATE TABLE audit_log(id bigserial PRIMARY KEY,actor text,action text,target text,after_json text,ts timestamptz);` + identity.PGSchemaSQL
	if _, x = pool.Exec(e.ctx, a, ddl); x != nil {
		t.Fatal(x)
	}
	if _, x = pool.Exec(e.ctx, a, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at) VALUES('zzc','zzc','zzc','zzc','member','active',$1),('other','other','other','other','member','active',$1)`, now); x != nil {
		t.Fatal(x)
	}
	if _, x = pool.Exec(e.ctx, a, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,credential_hash,created_at) VALUES($1,'zzc',$2,$3,'selfhost','active',$4,$5)`, ag.ID, ag.Name, strings.ToLower(ag.Name), ag.CredentialHash, now); x != nil {
		t.Fatal(x)
	}
	s := identity.NewPGStore(pool)
	svc := identity.NewService(s, func() time.Time { return now }, nil)
	e.svc = svc
	e.hub.Outbound = bus.NewDBQueue(e.hub.Repo.(*store.SQLite), model.DirectionOut)
	e.hub.Identity = svc
	e.hub.Onboarding = identity.NewOnboarding(svc)
	e.hub.NowFunc = func() time.Time { return now }
	e.hub.PublicOrigin = npOrigin
	e.hub.RegisterBot("devplatform", "ExampleBot_FAKE_TEST_ONLY")
	e.hub.FeishuReplies = &feishureply.Controller{Domains: map[string]feishureply.Domain{"devplatform": {AppID: "app", Tenant: "tenant", Epoch: "e1"}}, CheckDomain: func(context.Context, feishureply.Scope) error { return nil }}
	return &fpmRig{e, s, pool, a, now, ag}
}
func (r *fpmRig) principal() identity.ContactPrincipal {
	return identity.ContactPrincipal{ContactScope: identity.ContactScope{Bot: "devplatform", App: "app", Tenant: "tenant", Epoch: "e1"}, OpenID: "ou_FX"}
}
func (r *fpmRig) msg(id, text string) model.Message {
	content := `{"text":` + string(fpmJSON(text)) + `}`
	digest := sha256.Sum256([]byte(content))
	return model.Message{ID: id, FeishuMsgID: id, BotChannelID: "devplatform", ChatEntityID: "devplatform:personal:ou_FX", ChatType: model.ChatPersonal, SenderOpenID: "ou_FX", Content: content, IngressProvenance: model.IngressFeishuWSAuthenticated, FeishuAccount: &model.FeishuAccountProof{Verified: true, Bot: "devplatform", App: "app", Tenant: "tenant", SenderTenant: "tenant", Subject: "ou_FX", SenderType: "user", MessageID: id, ContentSHA: hex.EncodeToString(digest[:])}}
}
func fpmJSON(v any) []byte { b, _ := json.Marshal(v); return b }
func (r *fpmRig) grant(t *testing.T) *identity.ContactGrant {
	t.Helper()
	i := identity.ContactInvite{ID: identity.ContactRandom(), Owner: "zzc", AgentID: r.ag.ID, Digest: identity.ContactDigest(identity.ContactRandom()), Scope: r.principal().ContactScope, Expires: r.now.Add(identity.ContactInviteTTL)}
	if e := r.s.CreateContactInvite(r.e.ctx, i, r.now); e != nil {
		t.Fatal(e)
	}
	g, e := r.s.RedeemContactInvite(r.e.ctx, i.Digest, r.principal(), r.now)
	if e != nil {
		t.Fatal(e)
	}
	return g
}
func (r *fpmRig) sender() context.Context {
	return withAMRRootSourceIdentity(r.e.ctx, amrRootSourceIdentity{agentID: r.ag.ID, credential: r.ag.CredentialHash, keyID: "u_zzc", sessionName: r.ag.Name})
}
func TestFPMHubBindingAndProofPG(t *testing.T) {
	r := fpmFixture(t)
	code := identity.ContactRandom()
	i := identity.ContactInvite{ID: identity.ContactRandom(), Owner: "zzc", AgentID: r.ag.ID, Digest: identity.ContactDigest(code), Scope: r.principal().ContactScope, Expires: r.now.Add(identity.ContactInviteTTL)}
	if e := r.s.CreateContactInvite(r.e.ctx, i, r.now); e != nil {
		t.Fatal(e)
	}
	m := r.msg("bind", "#联系绑定 "+code)
	bad := m
	copy := *m.FeishuAccount
	copy.Tenant = "FEISHU_ID_FAKE_TEST_d9298a10d1"
	bad.FeishuAccount = &copy
	got, e := r.e.hub.Dispatch(r.e.ctx, bad, "#联系绑定 "+code)
	if e != nil || !strings.Contains(got.Reply, "失败") {
		t.Fatal("FPM_DOMAIN_BIND", got, e)
	}
	got, e = r.e.hub.Dispatch(r.e.ctx, m, "#联系绑定 "+code)
	if e != nil || !strings.Contains(got.Reply, "已绑定") {
		t.Fatal("FPM_BIND_SUCCESS", got, e)
	}
	got, e = r.e.hub.Dispatch(r.e.ctx, m, "#联系绑定 "+code)
	if e != nil || !strings.Contains(got.Reply, "无效") {
		t.Fatal("FPM_BIND_REPLAY", got, e)
	}
	grants, _ := r.s.ContactGrants(r.e.ctx, r.principal().ID())
	if len(grants) != 1 {
		t.Fatal("FPM_BIND_SINGLE", len(grants))
	}
	spoof := r.msg("spoof", "not delivered")
	spoof.IngressProvenance = model.IngressUntrusted
	got, e = r.e.hub.Dispatch(r.e.ctx, spoof, "not delivered")
	if e != nil || !strings.Contains(got.Reply, "验证失败") {
		t.Fatal("FPM_PROOF_FAIL_CLOSED", got, e)
	}
	t.Setenv("WP_FEISHU_CONTACTS_ENABLED", "0")
	got, e = r.e.hub.Dispatch(r.e.ctx, r.msg("paused", "hi"), "hi")
	if e != nil || !strings.Contains(got.Reply, "暂停") {
		t.Fatal("FPM_EMERGENCY", got, e)
	}
}
func TestFPMHubBidirectionalRealWSPG(t *testing.T) {
	r := fpmFixture(t)
	g := r.grant(t)
	w := subWire(t, r.e)
	w.send(model.Envelope{Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true}})
	got, e := r.e.hub.Dispatch(r.e.ctx, r.msg("pm-in", "hello from PM"), "hello from PM")
	if e != nil || !strings.Contains(got.Reply, "已受理") {
		t.Fatal("FPM_PM_TO_AGENT", got, e)
	}
	delivered := w.until(func(e model.Envelope) bool { return e.ID == "pm-in" })
	if delivered.Body != "hello from PM" || metaString(delivered.Meta, "fpm_grant") != g.ID {
		t.Fatal("FPM_WRONG_BODY_OR_TARGET", delivered)
	}
	// Real /ws/agent outbound uses authenticated connection identity, not claimed From.
	w.send(model.Envelope{ID: "pm-out", From: sessionAddress(r.ag.Name, "enrolled"), To: "ou_FX#u_zzc#ExampleBot_FAKE_TEST_ONLY", Body: "agent to PM", Meta: map[string]any{"type": "agent_route"}})
	deadline := time.Now().Add(3 * time.Second)
	var j *identity.ContactJob
	for time.Now().Before(deadline) {
		j, e = r.s.ContactJob(r.e.ctx, "pm-out")
		if e == nil && j != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if j == nil {
		t.Fatal("FPM_AGENT_TO_PM_NOT_QUEUED", e)
	}
	calls := 0
	send := func(_ context.Context, out feishu.OutMessage) (string, error) {
		calls++
		if out.ToID != "ou_FX" || !strings.Contains(out.Text, "agent to PM") {
			t.Fatal("FPM_EXACT_PM", out)
		}
		return "physical-synthetic", nil
	}
	if ok, e := r.e.hub.RunFeishuContactOnce(r.e.ctx, send); e != nil || !ok || calls != 1 {
		t.Fatal("FPM_PHYSICAL_ONCE", ok, calls, e)
	}
	if _, e = r.e.hub.RunFeishuContactOnce(r.e.ctx, send); e != nil || calls != 1 {
		t.Fatal("FPM_NO_DOUBLE_SEND", calls, e)
	}
	// Actual durable inbound -> RTO path must keep the frozen PM/grant.
	did := metaString(delivered.Meta, "delivery_id")
	if did == "" {
		t.Fatal("FPM_DURABLE_SOURCE_MISSING")
	}
	p := r.e.hub.amr
	p.replyToOrigin(amrRouteJob{key: amrTurnKey{KeyID: "u_zzc", Session: identity.Lower(r.ag.Name), DeliveryID: did, TurnID: "pm-turn"}, body: "automatic answer", sourceAgentID: r.ag.ID, sourceCredential: r.ag.CredentialHash})
	// Next PG job is the generated return, never owner/ou_FAKE4.
	calls = 0
	_, e = r.e.hub.RunFeishuContactOnce(r.e.ctx, func(_ context.Context, out feishu.OutMessage) (string, error) {
		calls++
		if out.ToID != "ou_FX" || !strings.Contains(out.Text, "automatic answer") {
			t.Fatal("FPM_RTO_EXACT_ORIGIN", out)
		}
		return "physical-rto", nil
	})
	if e != nil || calls != 1 {
		t.Fatal("FPM_RTO_NOT_SENT", calls, e)
	}
	if e = r.s.RevokeContact(r.e.ctx, "zzc", g.ID, r.now); e != nil {
		t.Fatal(e)
	}
	got, e = r.e.hub.Dispatch(r.e.ctx, r.msg("after-revoke", "blocked"), "blocked")
	if e != nil || strings.Contains(got.Reply, "已受理") {
		t.Fatal("FPM_REVOKED_INBOUND", got, e)
	}
	env := model.Envelope{ID: "after-revoke-out", From: sessionAddress(r.ag.Name, "u_zzc"), To: "ou_FX#u_zzc#ExampleBot_FAKE_TEST_ONLY", Body: "blocked"}
	if e = r.e.hub.RouteEnvelope(r.sender(), env); e == nil {
		t.Fatal("FPM_REVOKED_OUTBOUND")
	}
}
func TestFPMQueueRevocationTimeoutAndProjectionPG(t *testing.T) {
	r := fpmFixture(t)
	g := r.grant(t)
	env := model.Envelope{ID: "queued", From: sessionAddress(r.ag.Name, "u_zzc"), To: "ou_FX#u_zzc#ExampleBot_FAKE_TEST_ONLY", Body: "queued body"}
	if e := r.e.hub.RouteEnvelope(r.sender(), env); e != nil {
		t.Fatal(e)
	}
	if e := r.s.RevokeContact(r.e.ctx, "zzc", g.ID, r.now); e != nil {
		t.Fatal(e)
	}
	calls := 0
	if _, e := r.e.hub.RunFeishuContactOnce(r.e.ctx, func(context.Context, feishu.OutMessage) (string, error) { calls++; return "", nil }); e != nil || calls != 0 {
		t.Fatal("FPM_QUEUED_REVOKE", calls, e)
	}
	g = r.grant(t)
	env.ID = "timeout"
	if e := r.e.hub.RouteEnvelope(r.sender(), env); e != nil {
		t.Fatal(e)
	}
	if _, e := r.e.hub.RunFeishuContactOnce(r.e.ctx, func(context.Context, feishu.OutMessage) (string, error) {
		calls++
		return "", errors.New("synthetic timeout")
	}); e != nil {
		t.Fatal(e)
	}
	_, _ = r.e.hub.RunFeishuContactOnce(r.e.ctx, func(context.Context, feishu.OutMessage) (string, error) { calls++; return "duplicate", nil })
	if calls != 1 {
		t.Fatal("FPM_UNKNOWN_NOT_RESENT", calls)
	}
	rec := &externalsend.Record{JobID: env.ID, Key: externalsend.Key{Sender: r.ag.ID}, CredentialHash: r.ag.CredentialHash}
	result := r.e.hub.projectContactExternalResult(r.e.ctx, rec)
	if result.State != externalsend.Unknown {
		t.Fatal("FPM_HELPER_UNKNOWN", result.State)
	}
	_ = g
}
func TestFPMConsoleOwnerAndCSRFPg(t *testing.T) {
	r := fpmFixture(t)
	handler := r.e.hub.HandleConsoleFeishuContacts
	request := func(owner, origin, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "http://fixture/api/console/feishu-contacts", strings.NewReader(body))
		req = req.WithContext(context.WithValue(req.Context(), consolePrincipalContextKey{}, owner))
		req.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		handler(w, req)
		return w
	}
	body := `{"action":"generate","agent_id":"` + r.ag.ID + `","bot":"devplatform"}`
	if w := request("other", npOrigin, body); w.Code != 403 {
		t.Fatal("FPM_CONSOLE_FOREIGN_OWNER", w.Code)
	}
	if w := request("zzc", "https://dw123.ai", body); w.Code != 403 {
		t.Fatal("FPM_CONSOLE_CSRF", w.Code)
	}
	w := request("zzc", npOrigin, body)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "#联系绑定") {
		t.Fatal("FPM_CONSOLE_CODE", w.Code, w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("FPM_CODE_NO_CACHE", w.Header())
	}
	_ = http.MethodGet
}

func TestFPMProductionAsyncProofAndCodePrivacyPG(t *testing.T) {
	r := fpmFixture(t)
	db := r.e.hub.Repo.(*store.SQLite)
	ctx, cancel := context.WithCancel(r.e.ctx)
	defer cancel()
	q := bus.NewAsyncDBQueue(ctx, db, model.DirectionIn, bus.AsyncDBQueueConfig{BatchSize: 1, FlushInterval: time.Millisecond})
	defer func() { _ = q.SealAndFlush(context.Background()) }()
	code := identity.ContactRandom()
	i := identity.ContactInvite{ID: identity.ContactRandom(), Owner: "zzc", AgentID: r.ag.ID, Digest: identity.ContactDigest(code), Scope: r.principal().ContactScope, Expires: r.now.Add(identity.ContactInviteTTL)}
	if e := r.s.CreateContactInvite(ctx, i, r.now); e != nil {
		t.Fatal(e)
	}
	text := "#联系绑定 " + code
	m := r.msg("async-bind", text)
	// Native JSON may escape the command prefix while retaining valid text.
	m.Content = `{"text":"\u0023\u8054\u7cfb\u7ed1\u5b9a ` + code + `"}`
	digest := sha256.Sum256([]byte(m.Content))
	m.FeishuAccount.ContentSHA = hex.EncodeToString(digest[:])
	feishu.PrepareContactProof(&m)
	if e := q.Enqueue(ctx, m); e != nil {
		t.Fatal(e)
	}
	if e := q.Flush(ctx); e != nil {
		t.Fatal(e)
	}
	stored, e := db.GetFR1Message(ctx, m.ID)
	if e != nil || stored == nil || strings.Contains(stored.Content, code) || stored.FeishuContact == nil || stored.FeishuAccount != nil || stored.FeishuReply != nil {
		t.Fatal("FPM_CODE_DURABLE_PRIVACY", e)
	}
	got, e := q.Dequeue(ctx)
	if e != nil || got == nil || got.FeishuContact == nil || got.FeishuAccount != nil {
		t.Fatal("FPM_ASYNC_PROOF_LOST", e)
	}
	reply, e := r.e.hub.Dispatch(ctx, *got, text)
	if e != nil || !strings.Contains(reply.Reply, "已绑定") {
		t.Fatal("FPM_REAL_QUEUE_BIND", reply, e)
	}
	_ = q.Ack(ctx, m.ID)
	// Normal redacted content survives a fresh queue/worker with durable proof.
	normal := r.msg("async-normal", "手机号 13812345678")
	feishu.PrepareContactProof(&normal)
	if e = q.Enqueue(ctx, normal); e != nil {
		t.Fatal(e)
	}
	if e = q.Flush(ctx); e != nil {
		t.Fatal(e)
	}
	fresh := bus.NewDBQueue(db, model.DirectionIn)
	got, e = fresh.Dequeue(ctx)
	if e != nil || got == nil || got.FeishuContact == nil {
		t.Fatal("FPM_RESTART_PROOF", e)
	}
	if strings.Contains(got.Content, "13812345678") {
		t.Fatal("FPM_REDACTED_BODY_LEAK")
	}
	if _, ok := r.e.hub.contactPrincipal(ctx, *got); !ok {
		t.Fatal("FPM_STORED_CANONICAL_PROOF")
	}
	tampered := *got
	tampered.Content = `{"text":"substituted"}`
	if _, ok := r.e.hub.contactPrincipal(ctx, tampered); ok {
		t.Fatal("FPM_PROOF_CONTENT_SUBSTITUTION")
	}
	_ = fresh.Ack(ctx, got.ID)
	// Losing a transient code after restart cannot recover plaintext from SQLite.
	code = identity.ContactRandom()
	i.ID = identity.ContactRandom()
	i.Digest = identity.ContactDigest(code)
	if e = r.s.CreateContactInvite(ctx, i, r.now); e != nil {
		t.Fatal(e)
	}
	text = "#联系绑定 " + code
	m = r.msg("async-restart-bind", text)
	feishu.PrepareContactProof(&m)
	_ = q.Enqueue(ctx, m)
	_ = q.Flush(ctx)
	got, e = fresh.Dequeue(ctx)
	if e != nil || got == nil {
		t.Fatal(e)
	}
	var body struct {
		Text string `json:"text"`
	}
	_ = json.Unmarshal([]byte(got.Content), &body)
	reply, e = r.e.hub.Dispatch(ctx, *got, body.Text)
	if e != nil || strings.Contains(reply.Reply, "已绑定") {
		t.Fatal("FPM_RESTART_MUST_NOT_RECOVER_CODE", reply, e)
	}
}

func TestFPMHelperNegotiatedReceiptPG(t *testing.T) {
	r := fpmFixture(t)
	r.grant(t)
	cfg := externalsend.DefaultConfig()
	cfg.Enabled = true
	if e := r.e.hub.ConfigureExternalSend(r.e.ctx, cfg, []byte(strings.Repeat("k", 32))); e != nil {
		t.Fatal(e)
	}
	w := subWire(t, r.e)
	w.send(model.Envelope{Meta: map[string]any{"type": "session_capabilities", externalSendCapability: true, "external_send_cap_nonce": strings.Repeat("1", 32)}})
	w.typ("outbound_capabilities")
	env := externalHubEnvelope(strings.Repeat("b", 32))
	env.To = "ou_FX#u_zzc#ExampleBot_FAKE_TEST_ONLY"
	w.send(env)
	receipt := w.typ(externalSendCapability)
	if metaString(receipt.Meta, "state") != externalsend.Queued {
		t.Fatal("FPM_NEGOTIATED_QUEUED", receipt.Meta)
	}
	db := r.e.hub.Repo.(*store.SQLite)
	key := externalsend.Key{Sender: r.ag.ID, Owner: "u_zzc", Source: env.ID}
	reserved, e := db.GetExternalSendResult(r.e.ctx, key)
	if e != nil || reserved == nil {
		t.Fatal(e)
	}
	if m, e := db.GetExternalSendPayload(r.e.ctx, reserved.JobID); e != nil || m != nil {
		t.Fatal("FPM_CONTACT_MUST_NOT_ENTER_LEGACY_QUEUE", e)
	}
	calls := 0
	_, e = r.e.hub.RunFeishuContactOnce(r.e.ctx, func(context.Context, feishu.OutMessage) (string, error) { calls++; return "physical-negotiated", nil })
	if e != nil || calls != 1 {
		t.Fatal("FPM_NEGOTIATED_SEND", calls, e)
	}
	w.send(model.Envelope{To: "workpulse#enrolled", Meta: map[string]any{"type": "external_send_status_query_v1", "version": 1, "source_message_id": env.ID, "request_digest": strings.Repeat("3", 64), "nonce": strings.Repeat("4", 32)}})
	result := w.typ("external_send_status_result_v1")
	if metaString(result.Meta, "state") != externalsend.Sent || metaString(result.Meta, "external_message_id") != "physical-negotiated" {
		t.Fatal("FPM_NEGOTIATED_RESULT", result.Meta)
	}
	w.send(env)
	duplicate := w.typ(externalSendCapability)
	if metaString(duplicate.Meta, "state") != externalsend.Sent {
		t.Fatal("FPM_NEGOTIATED_REPLAY_RESULT", duplicate.Meta)
	}
	_, _ = r.e.hub.RunFeishuContactOnce(r.e.ctx, func(context.Context, feishu.OutMessage) (string, error) { calls++; return "duplicate", nil })
	if calls != 1 {
		t.Fatal("FPM_NEGOTIATED_REPLAY_SENT", calls)
	}
}
func TestFPMSelectionAndFrozenInboundPG(t *testing.T) {
	r := fpmFixture(t)
	first := r.grant(t)
	ctx := r.e.ctx
	// An unauthorized exact name cannot expose the platform Agent directory.
	res, e := r.e.hub.Dispatch(ctx, r.msg("not-authorized", "#private.other body"), "#private.other body")
	if e != nil || strings.Contains(res.Reply, "private.other") || strings.Contains(res.Reply, "已受理") {
		t.Fatal("FPM_UNAUTHORIZED_DIRECTORY", res, e)
	}
	id := identity.ContactDigest("synthetic-source")
	if e = r.s.ReserveContactInbound(ctx, id, first.ID, "first-body", true, r.now); e != nil {
		t.Fatal(e)
	}
	if _, e = r.pool.Exec(ctx, r.access, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,credential_hash,created_at)VALUES('second','zzc','second','second','selfhost','active','second-cred',$1)`, r.now); e != nil {
		t.Fatal(e)
	}
	inv := identity.ContactInvite{ID: identity.ContactRandom(), Owner: "zzc", AgentID: "second", Digest: identity.ContactDigest(identity.ContactRandom()), Scope: r.principal().ContactScope, Expires: r.now.Add(identity.ContactInviteTTL)}
	if e = r.s.CreateContactInvite(ctx, inv, r.now); e != nil {
		t.Fatal(e)
	}
	second, e := r.s.RedeemContactInvite(ctx, inv.Digest, r.principal(), r.now)
	if e != nil {
		t.Fatal(e)
	}
	if e = r.s.SelectContact(ctx, r.principal().ID(), second.ID, r.now); e != nil {
		t.Fatal(e)
	}
	// Replay is pinned to the original grant and never changes the newer sticky.
	if e = r.s.ReserveContactInbound(ctx, id, first.ID, "first-body", true, r.now); e != nil {
		t.Fatal(e)
	}
	sticky, _ := r.s.ContactSelection(ctx, r.principal().ID())
	if sticky != second.ID {
		t.Fatal("FPM_OLD_REPLAY_OVERWROTE_STICKY")
	}
	if e = r.s.ReserveContactInbound(ctx, id, second.ID, "first-body", true, r.now); e == nil {
		t.Fatal("FPM_REPLAY_TARGET_CHANGED")
	}
	if e = r.s.ReserveContactInbound(ctx, id, first.ID, "changed-body", true, r.now); e == nil {
		t.Fatal("FPM_REPLAY_BODY_CHANGED")
	}
	// Read choice through a fresh authority object, not an in-memory last-target map.
	fresh := identity.NewPGStore(r.pool)
	if sticky, e = fresh.ContactSelection(ctx, r.principal().ID()); e != nil || sticky != second.ID {
		t.Fatal("FPM_STICKY_NOT_PERSISTED", e)
	}
	if e = r.s.RevokeContact(ctx, "zzc", first.ID, r.now); e != nil {
		t.Fatal(e)
	}
	if e = r.s.ReserveContactInbound(ctx, id, first.ID, "first-body", true, r.now); e == nil {
		t.Fatal("FPM_OLD_SOURCE_REVOKE_BYPASS")
	}
	// Unknown/cross-domain evidence on an already managed subject cannot fall through.
	m := r.msg("changed-domain", "#console test")
	m.FeishuAccount.Tenant = "FEISHU_ID_FAKE_TEST_d9298a10d1"
	res, e = r.e.hub.Dispatch(ctx, m, "#console test")
	if e != nil || !strings.Contains(res.Reply, "验证失败") {
		t.Fatal("FPM_DOMAIN_FALLTHROUGH", res, e)
	}
}
func TestFPMSourceContextAndAddressOverridePG(t *testing.T) {
	r := fpmFixture(t)
	g := r.grant(t)
	base := model.Envelope{ID: "source-proof", From: sessionAddress(identity.Lower(r.ag.Name), "u_zzc"), To: "ou_FX#u_zzc#ExampleBot_FAKE_TEST_ONLY", Body: "test"}
	badctx := withAMRRootSourceIdentity(r.e.ctx, amrRootSourceIdentity{agentID: r.ag.ID, credential: "not-current", keyID: "u_zzc", sessionName: r.ag.Name})
	if e := r.e.hub.RouteEnvelope(badctx, base); e == nil {
		t.Fatal("FPM_STALE_SOURCE_CREDENTIAL")
	}
	if e := r.e.hub.RouteEnvelope(r.e.ctx, base); e == nil {
		t.Fatal("FPM_MISSING_SOURCE_ATTESTATION")
	}
	override := base
	override.ID = "overridden-recipient"
	override.Meta = map[string]any{"source_chat_type": "personal", "source_chat_id": "ou_FAKE5", "source_bot_channel_id": "devplatform", "fpm_grant": g.ID}
	if e := r.e.hub.RouteEnvelope(r.sender(), override); e == nil {
		t.Fatal("FPM_FINAL_RECIPIENT_OVERRIDE_BYPASS")
	}
	// Closing the feature rejects all managed raw/automatic addresses, no fallback.
	t.Setenv("WP_FEISHU_CONTACTS_ENABLED", "false")
	if e := r.e.hub.RouteEnvelope(r.sender(), base); e == nil {
		t.Fatal("FPM_EMERGENCY_RAW_BYPASS")
	}
}

func TestFPMOldOwnerAndCrossMemberPathsPG(t *testing.T) {
	r := fpmFixture(t)
	ctx := r.e.ctx
	if _, e := r.pool.Exec(ctx, r.access, `INSERT INTO np_identity(provider,issuer,subject,user_id_lc)VALUES('feishu','devplatform','ou_FAKE9','zzc'),('feishu','devplatform','ou_FAKE0_0000','other')`); e != nil {
		t.Fatal(e)
	}
	if _, e := r.pool.Exec(ctx, r.access, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,credential_hash,created_at)VALUES('peer','other','peer','peer','selfhost','active','peer-cred',$1)`, r.now); e != nil {
		t.Fatal(e)
	}
	if _, e := r.pool.Exec(ctx, r.access, `INSERT INTO np_group(code,short_name,creator_lc,leader_agent_id,created_at,updated_at)VALUES('G1','fpm-test','zzc',$1,$2,$2)`, r.ag.ID, r.now); e != nil {
		t.Fatal(e)
	}
	if _, e := r.pool.Exec(ctx, r.access, `INSERT INTO np_group_member(code,agent_id,created_at)VALUES('G1',$1,$2),('G1','peer',$2)`, r.ag.ID, r.now); e != nil {
		t.Fatal(e)
	}
	for _, recipient := range []string{"ou_FAKE9", "ou_FAKE0_0000"} {
		env := model.Envelope{ID: "old-" + recipient, From: sessionAddress(identity.Lower(r.ag.Name), "u_zzc"), To: recipient + "#u_zzc#ExampleBot_FAKE_TEST_ONLY", Body: "old valid route"}
		if e := r.e.hub.RouteEnvelope(r.sender(), env); e != nil {
			t.Fatal("FPM_OLD_PERMISSION_CHANGED", recipient, e)
		}
		stored, e := r.e.hub.Repo.(*store.SQLite).GetFR1Message(ctx, env.ID)
		if e != nil || stored == nil {
			t.Fatal("FPM_OLD_QUEUE_CHANGED", e)
		}
		if j, _ := r.s.ContactJob(ctx, env.ID); j != nil {
			t.Fatal("FPM_OWNER_BECAME_CONTACT")
		}
	}
	// Existing owner/group routes also survive the contact emergency stop.
	t.Setenv("WP_FEISHU_CONTACTS_ENABLED", "0")
	env := model.Envelope{ID: "old-disabled", From: sessionAddress(identity.Lower(r.ag.Name), "u_zzc"), To: "ou_FAKE9#u_zzc#ExampleBot_FAKE_TEST_ONLY", Body: "owner remains"}
	if e := r.e.hub.RouteEnvelope(r.sender(), env); e != nil {
		t.Fatal("FPM_OWNER_STOP_REGRESSION", e)
	}
}

func TestFPMFrozenGrantCannotBorrowLaterGroupPermissionPG(t *testing.T) {
	r := fpmFixture(t)
	ctx := r.e.ctx
	g := r.grant(t)
	if _, e := r.pool.Exec(ctx, r.access, `INSERT INTO np_identity(provider,issuer,subject,user_id_lc)VALUES('feishu','devplatform','ou_FX','other')`); e != nil {
		t.Fatal(e)
	}
	if _, e := r.pool.Exec(ctx, r.access, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,credential_hash,created_at)VALUES('peer','other','peer','peer','selfhost','active','peer-cred',$1)`, r.now); e != nil {
		t.Fatal(e)
	}
	if _, e := r.pool.Exec(ctx, r.access, `INSERT INTO np_group(code,short_name,creator_lc,leader_agent_id,created_at,updated_at)VALUES('G1','frozen-test','zzc',$1,$2,$2)`, r.ag.ID, r.now); e != nil {
		t.Fatal(e)
	}
	if _, e := r.pool.Exec(ctx, r.access, `INSERT INTO np_group_member(code,agent_id,created_at)VALUES('G1',$1,$2),('G1','peer',$2)`, r.ag.ID, r.now); e != nil {
		t.Fatal(e)
	}
	sourceID := identity.ContactDigest("feishu-contact-inbound-v1\x00" + r.principal().ID() + "\x00" + "frozen-in")
	if e := r.s.ReserveContactInbound(ctx, sourceID, g.ID, identity.ContactDigest("old-body"), true, r.now); e != nil {
		t.Fatal(e)
	}
	if e := r.s.RevokeContact(ctx, "zzc", g.ID, r.now); e != nil {
		t.Fatal(e)
	}
	late := model.Envelope{ID: "late-frozen-return", From: sessionAddress(identity.Lower(r.ag.Name), "u_zzc"), To: "ou_FX#u_zzc#ExampleBot_FAKE_TEST_ONLY", Body: "old contact return", Meta: map[string]any{"fpm_grant": g.ID}}
	if e := r.e.hub.RouteEnvelope(r.sender(), late); e == nil {
		t.Fatal("FPM_FROZEN_RETURN_BORROWED_GROUP")
	}
	if e := r.s.SelectContact(ctx, r.principal().ID(), "", r.now); e != nil {
		t.Fatal(e)
	}
	_, handled, e := r.e.hub.dispatchFeishuContact(ctx, r.msg("frozen-in", "old-body"), "old-body")
	if e != nil || !handled {
		t.Fatal("FPM_FROZEN_INGRESS_MODE_FALLTHROUGH", handled, e)
	}
	// A genuinely new operation can still use the unchanged independent group permission.
	late.ID = "new-independent-group-send"
	late.Meta = nil
	if e := r.e.hub.RouteEnvelope(r.sender(), late); e != nil {
		t.Fatal("FPM_NEW_GROUP_SOURCE_CHANGED", e)
	}
}
