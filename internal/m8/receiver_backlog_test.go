package m8

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func backlogSample(seq int64, count int64) map[string]any {
	var age any
	if count > 0 {
		age = int64(2400)
	}
	return map[string]any{"schema": receiverBacklogCapability, "instance": strings.Repeat("a", 32), "seq": seq, "age_ms": int64(0), "available": true, "local_pending": count, "busy": true, "long_turn": false, "oldest_age_seconds": age, "as_of": "2026-12-03T00:00:00Z"}
}

func TestReceiverBacklogFreshnessReplayAndReplacement(t *testing.T) {
	h, c, _ := diskEnv(t)
	ctx := context.Background()
	now := time.Now().UTC()
	h.NowFunc = func() time.Time { return now }
	if err := h.Repo.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "queue-a", KeyID: c.keyID, SessionName: c.sessionName, TargetAgentID: c.metricsAgentID, State: "queued", CreatedAt: now.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	h.observeReceiverBacklog(ctx, c, backlogSample(1, 3))
	b := h.receiverBacklogForTarget(ctx, c.keyID, c.sessionName, c.metricsAgentID)
	if b.Stale || b.HubQueued == nil || *b.HubQueued != 1 || b.ReceiverLocalPending == nil || *b.ReceiverLocalPending != 3 || b.OldestPendingAgeSeconds == nil || *b.OldestPendingAgeSeconds != 3600 {
		t.Fatalf("DBL_MERGE %+v", b)
	}
	raw, _ := json.Marshal(b)
	var fields map[string]any
	_ = json.Unmarshal(raw, &fields)
	if len(fields) != 7 || strings.Contains(string(raw), "queue-a") || strings.Contains(string(raw), c.metricsAgentID) {
		t.Fatalf("DBL_SEVEN_PUBLIC_FIELDS %s", raw)
	}
	now = now.Add(14 * time.Second)
	h.observeReceiverBacklog(ctx, c, backlogSample(1, 99))
	now = now.Add(time.Second)
	b = h.receiverBacklogForTarget(ctx, c.keyID, c.sessionName, c.metricsAgentID)
	if !b.Stale || b.ReceiverLocalPending != nil || b.ReceiverBusy != nil || b.HubQueued == nil || *b.HubQueued != 1 {
		t.Fatalf("DBL_REPLAY_CANNOT_RENEW %+v", b)
	}
	replacement := &sessionClient{keyID: c.keyID, sessionName: c.sessionName, metricsAgentID: c.metricsAgentID}
	h.sessionClients[c.keyID][c.sessionName] = replacement
	now = now.Add(time.Second)
	h.observeReceiverBacklog(ctx, c, backlogSample(2, 99))
	if replacement.receiverBacklog != nil {
		t.Fatal("DBL_OLD_CONNECTION_REPOPULATED")
	}
	h.observeReceiverBacklog(ctx, replacement, backlogSample(2, 4))
	b = h.receiverBacklogForTarget(ctx, c.keyID, c.sessionName, c.metricsAgentID)
	if b.Stale || b.ReceiverLocalPending == nil || *b.ReceiverLocalPending != 4 {
		t.Fatalf("DBL_RECONNECT %+v", b)
	}
}

func TestReceiverBacklogUnsupportedUnavailableAndInvalidAreUnknown(t *testing.T) {
	for _, mode := range []string{"unsupported", "unavailable", "negative", "identity-spoof", "unbound", "old-instance"} {
		t.Run(mode, func(t *testing.T) {
			h, c, _ := diskEnv(t)
			ctx := context.Background()
			sample := backlogSample(1, 3)
			switch mode {
			case "unavailable":
				sample["available"] = false
				sample["local_pending"] = nil
				sample["busy"] = nil
				sample["long_turn"] = nil
				sample["oldest_age_seconds"] = nil
			case "negative":
				sample["local_pending"] = int64(-1)
			case "identity-spoof":
				sample["agent_id"] = "other"
			case "unbound":
				c.metricsAgentID = ""
			case "old-instance":
				h.observeReceiverBacklog(ctx, c, sample)
				h.NowFunc = func() time.Time { return time.Now().Add(16 * time.Second) }
				sample["instance"] = strings.Repeat("b", 32)
				sample["seq"] = int64(2)
			}
			if mode != "unsupported" {
				h.observeReceiverBacklog(ctx, c, sample)
			}
			ag, _ := h.newPlatformAgentAt(ctx, c.keyID, c.sessionName)
			b := h.receiverBacklogForTarget(ctx, c.keyID, c.sessionName, ag.ID)
			if !b.Stale || b.ReceiverLocalPending != nil || b.ReceiverBusy != nil {
				t.Fatalf("DBL_UNKNOWN_NOT_ZERO mode=%s %+v", mode, b)
			}
		})
	}
}

func TestReceiverBacklogThresholdsAreConfigurableAndObservational(t *testing.T) {
	for _, v := range []struct {
		age   int64
		level string
	}{{1800, "normal"}, {1801, "notice"}, {14400, "notice"}, {14401, "alert"}} {
		age := v.age
		if got := backlogLevel(model.ReceiverBacklog{OldestPendingAgeSeconds: &age}); got != v.level {
			t.Fatalf("DBL_THRESHOLD %d %s", age, got)
		}
	}
	t.Setenv("DW_DELIVERY_BACKLOG_NOTICE_SECONDS", "10")
	t.Setenv("DW_DELIVERY_BACKLOG_ALERT_SECONDS", "20")
	age := int64(21)
	if backlogLevel(model.ReceiverBacklog{OldestPendingAgeSeconds: &age}) != "alert" {
		t.Fatal("DBL_CONFIG_IGNORED")
	}
	t.Setenv("DW_DELIVERY_BACKLOG_ALERT_SECONDS", "5")
	n, a := backlogThresholds()
	if n != 1800 || a != 14400 {
		t.Fatal("invalid threshold pair accepted")
	}
}

func TestReceiverBacklogFrameNeverBecomesBusinessOrACK(t *testing.T) {
	h, c, _ := diskEnv(t)
	before := c.inboxLag
	handled := h.handleReceiverBacklogHeartbeat(context.Background(), c, model.Envelope{Body: "not business", Meta: map[string]any{"type": "receiver_backlog_v1", "receiver_backlog": backlogSample(1, 2)}})
	if !handled || c.receiverBacklog == nil || c.inboxLag != before {
		t.Fatal("DBL_RESERVED_HEARTBEAT")
	}
	// Even malformed control is consumed; it cannot fall through into model input.
	if !h.handleReceiverBacklogHeartbeat(context.Background(), c, model.Envelope{Meta: map[string]any{"type": "receiver_backlog_v1"}}) {
		t.Fatal("DBL_INVALID_FALLTHROUGH")
	}
}

func TestReceiverBacklogConsoleRequiresOwnerEvenWithoutRouteGuard(t *testing.T) {
	h, c, mem := diskEnv(t)
	h.Onboarding = &identity.Onboarding{}
	if err := mem.CreateUser(context.Background(), identity.User{UserID: "other", ShortName: "other", State: identity.UserActive, Type: identity.UserPlatformAdmin}); err != nil {
		t.Fatal(err)
	}
	ag, err := h.Identity.Store.GetAgent(context.Background(), c.metricsAgentID)
	if err != nil {
		t.Fatal(err)
	}
	full := h.Identity.FullName(context.Background(), ag)
	for _, v := range []struct {
		owner string
		want  int
	}{{"", 401}, {"other", 403}, {"zzc", 200}} {
		req := httptest.NewRequest("GET", "/api/console/agents/"+full+"/delivery-backlog", nil)
		req.SetPathValue("sessionName", full)
		req = req.WithContext(context.WithValue(req.Context(), consolePrincipalContextKey{}, v.owner))
		rr := httptest.NewRecorder()
		h.HandleConsoleReceiverBacklog(rr, req)
		if rr.Code != v.want {
			t.Fatalf("DBL_CONSOLE_OWNER owner=%s code=%d body=%s", v.owner, rr.Code, rr.Body)
		}
		if rr.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("DBL_CONSOLE_NO_STORE")
		}
		if rr.Code == 200 && strings.Contains(rr.Body.String(), "sample_instance") {
			t.Fatal("DBL_PRIVATE_EPOCH_LEAK")
		}
	}
}

func TestReceiverBacklogDelayedACKAndWorkerCannotRenewSample(t *testing.T) {
	for _, mode := range []string{"cached-ack", "worker-queue"} {
		t.Run(mode, func(t *testing.T) {
			h, c, _ := diskEnv(t)
			now := time.Now().UTC()
			h.NowFunc = func() time.Time { return now }
			s := backlogSample(1, 0)
			if mode == "cached-ack" {
				s["age_ms"] = int64(15000)
			} else {
				c.ingress = &sessionIngress{activeAt: now.Add(-16 * time.Second)}
			}
			h.observeReceiverBacklog(context.Background(), c, s)
			b := h.receiverBacklogForTarget(context.Background(), c.keyID, c.sessionName, c.metricsAgentID)
			if !b.Stale || b.ReceiverLocalPending != nil {
				t.Fatalf("DBL_DELAY_CANNOT_RENEW mode=%s %+v", mode, b)
			}
		})
	}
}

func TestReceiverBacklogSenderOwnDeliveryImmutableIdentityAndCurrentACL(t *testing.T) {
	h, target, mem := diskEnv(t)
	ctx := context.Background()
	e := &agentEnv{t: t, ctx: ctx, hub: h, svc: h.Identity}
	_, sourceID := e.enroll("lag-source", "Source")
	_, leaderID := e.enroll("lag-leader", "Leader")
	source := &sessionClient{keyID: target.keyID, sessionName: "source", metricsAgentID: sourceID, metricsGeneration: strings.Repeat("b", 32)}
	h.sessionClients[source.keyID][source.sessionName] = source
	group, err := h.Identity.CreateGroup(ctx, "zzc", leaderID, "lag")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{sourceID, target.metricsAgentID} {
		if err := h.Identity.JoinGroup(ctx, "zzc", group.Code, id); err != nil {
			t.Fatal(err)
		}
	}
	id := "dw-dlv_" + strings.Repeat("a", 32)
	raw, _ := json.Marshal(model.Envelope{From: sessionAddress(source.sessionName, source.keyID), Body: "private body must not leak"})
	if err := h.Repo.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: id, KeyID: target.keyID, SessionName: target.sessionName, Envelope: string(raw), SourceMessageID: "source-original", SourceType: "agent_route", SourceAgentID: sourceID, TargetAgentID: target.metricsAgentID}); err != nil {
		t.Fatal(err)
	}
	h.handleInboxLagControl(ctx, target, lagEnvelope(id, 1))
	h.observeReceiverBacklog(ctx, target, backlogSample(1, 2))
	waitReceiverBacklogView(t, h, target.keyID, target.sessionName, target.metricsAgentID, 2)
	got := h.deliveryStatusForSender(ctx, source, id, true)
	if got["ok"] != true || got["phase"] != "adapter_queued" {
		t.Fatal(got)
	}
	b := got["receiver_backlog"].(model.ReceiverBacklog)
	if b.Stale || b.ReceiverLocalPending == nil || *b.ReceiverLocalPending != 2 {
		t.Fatalf("DBL_SENDER_AUTHORIZED_VIEW %+v", b)
	}
	// No new shape on an old query; immutable provenance is mandatory only for
	// the additive aggregate, historical per-delivery status stays compatible.
	legacy := h.deliveryStatusForSender(ctx, source, id)
	if _, present := legacy["receiver_backlog"]; present {
		t.Fatal("DBL_LEGACY_QUERY_CHANGED")
	}
	for i, row := range []struct{ name, source, target string }{
		{"historical", "", ""}, {"other-source", "retired-source", target.metricsAgentID},
		{"other-target", sourceID, "retired-target"},
	} {
		otherID := "dw-dlv_" + strings.Repeat(string(rune('b'+i)), 32)
		if err := h.Repo.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: otherID,
			KeyID: target.keyID, SessionName: target.sessionName, Envelope: string(raw),
			SourceAgentID: row.source, TargetAgentID: row.target}); err != nil {
			t.Fatal(err)
		}
		other := h.deliveryStatusForSender(ctx, source, otherID, true)
		if _, present := other["receiver_backlog"]; present {
			t.Fatalf("DBL_IMMUTABLE_PROVENANCE %s %+v", row.name, other)
		}
	}
	aggregate := got["inbox_lag"].(map[string]any)
	for _, field := range []string{"connection_generation", "sample_instance"} {
		if _, leaked := aggregate[field]; leaked {
			t.Fatal("sender query leaked target private epoch", field)
		}
		if h.inboxLagForClient(ctx, target)[field] == nil {
			t.Fatal("View lost its own epoch field", field)
		}
	}
	encoded, _ := json.Marshal(got)
	if strings.Contains(string(encoded), "private body") {
		t.Fatal("message body leaked")
	}
	if got := h.deliveryStatusForSender(ctx, target, id, true); got["status"] != "denied" {
		t.Fatal("other sender can inspect delivery", got)
	}
	if err := mem.SetGroupLeaderOnly(ctx, group.Code, "zzc", true, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := h.deliveryStatusForSender(ctx, source, id, true); got["status"] != "denied" {
		t.Fatal("leader-only policy bypass", got)
	}
	if err := mem.SetGroupLeaderOnly(ctx, group.Code, "zzc", false, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := h.Identity.LeaveGroup(ctx, "zzc", group.Code, sourceID); err != nil {
		t.Fatal(err)
	}
	if got := h.deliveryStatusForSender(ctx, source, id, true); got["status"] != "denied" {
		t.Fatal("revoked membership retained visibility", got)
	}
}

func TestReceiverBacklogAuthenticatedWireReceiptAndQuery(t *testing.T) {
	e := newAgentEnv(t)
	ctx, cancel := context.WithTimeout(e.ctx, 8*time.Second)
	defer cancel()
	targetCred, targetID := e.enroll("lag-wire-target", "LagTarget")
	group, err := e.svc.CreateGroup(ctx, "zzc", e.agID, "lagwire")
	if err != nil {
		t.Fatal(err)
	}
	if err = e.svc.JoinGroup(ctx, "zzc", group.Code, targetID); err != nil {
		t.Fatal(err)
	}
	source, headers := e.dialWithHeaders(e.cred, "")
	defer source.CloseNow()
	if headers.Get("X-DW-Inbox-Progress") != "inbox-progress/v1" {
		t.Fatal(headers)
	}
	target, _, _ := e.dial(targetCred, "")
	defer target.CloseNow()
	key := AgentKeyID("zzc")
	send := func(conn *websocket.Conn, name string, env model.Envelope) {
		t.Helper()
		env.From = name + "#enrolled"
		if env.ID == "" {
			env.ID = randomHex(16)
		}
		if env.To == "" {
			env.To = "workpulse#" + key
		}
		if err := writeEnvelope(ctx, conn, env); err != nil {
			t.Fatal(err)
		}
	}
	readKind := func(conn *websocket.Conn, kind string) model.Envelope {
		t.Helper()
		for {
			env := readEnvelope(t, ctx, conn)
			if metaString(env.Meta, "type") == kind {
				return env
			}
		}
	}
	send(source, "agentalpha167", model.Envelope{Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true, outboundReceiptRequestKey: true, "outbound_receipt_cap_nonce": strings.Repeat("b", 32), "receiver_backlog_v1": true}})
	cap := readKind(source, "outbound_capabilities")
	if cap.Meta["receiver_backlog_v1"] != true || headers.Get("X-DW-Receiver-Backlog") != receiverBacklogCapability {
		t.Fatal("DBL_CAP_NEGOTIATION", cap, headers)
	}
	send(target, "lagtarget", model.Envelope{Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true}})
	waitFor(t, time.Second, "target capability", func() bool {
		e.hub.mu.Lock()
		c := e.hub.sessionClients[key]["lagtarget"]
		e.hub.mu.Unlock()
		return c != nil && e.hub.sessionSupportsDeliveryACK(c)
	})
	send(source, "agentalpha167", model.Envelope{To: "lagtarget#" + key, Body: "synthetic queued message", Meta: map[string]any{inboxReceiptRequestKey: true, outboundReceiptNonceKey: strings.Repeat("c", 32)}})
	receipt := readKind(source, "outbound_receipt")
	id := metaString(receipt.Meta, "delivery_id")
	if !inboxDeliveryID.MatchString(id) || metaString(receipt.Meta, "state") != "queued" {
		t.Fatal(receipt)
	}
	delivered := readKind(target, "delivery")
	if delivered.Meta[inboxReceiptRequestKey] != nil || delivered.Meta[outboundReceiptNonceKey] != nil {
		t.Fatal("private receipt fields reached target", delivered.Meta)
	}
	send(target, "lagtarget", model.Envelope{Meta: map[string]any{"type": "delivery_ack", "delivery_id": id, "state": "injected", "receiver_backlog": backlogSample(1, 2)}})
	sample := lagEnvelope(id, 1)
	send(target, "lagtarget", sample)
	waitFor(t, time.Second, "queued snapshot", func() bool {
		e.hub.mu.Lock()
		defer e.hub.mu.Unlock()
		c := e.hub.sessionClients[key]["lagtarget"]
		return c != nil && c.inboxLag != nil
	})
	waitReceiverBacklogView(t, e.hub, key, "lagtarget", targetID, 2)
	send(source, "agentalpha167", model.Envelope{Meta: map[string]any{"type": "delivery_status_query_v1", "delivery_id": id, "nonce": strings.Repeat("d", 32), "receiver_backlog_v1": true}})
	result := readKind(source, "delivery_status_result_v1")
	status, _ := result.Meta["result"].(map[string]any)
	backlog, _ := status["receiver_backlog"].(map[string]any)
	if backlog["receiver_local_pending"] != float64(2) || backlog["stale"] != false {
		t.Fatalf("DBL_WIRE_ACK_PIGGYBACK %v", status)
	}
	if status["phase"] != "adapter_queued" {
		t.Fatal("legacy injected ACK became model admission", result)
	}
	// Advancing both independent ingress clocks avoids timing-based test sleeps.
	e.hub.mu.Lock()
	e.hub.sessionClients[key]["lagtarget"].lastInboxAttempt = time.Time{}
	e.hub.sessionClients[key]["agentalpha167"].lastInboxQuery = time.Time{}
	e.hub.mu.Unlock()
	var admitted inboxLagSample
	json.Unmarshal([]byte(sample.Body), &admitted)
	admitted.Seq = 2
	admitted.Count = 0
	admitted.Oldest = nil
	admitted.Deliveries[id] = "model_admitted"
	raw, _ := json.Marshal(admitted)
	sample.Body = string(raw)
	send(target, "lagtarget", sample)
	waitFor(t, time.Second, "admitted snapshot", func() bool {
		e.hub.mu.Lock()
		defer e.hub.mu.Unlock()
		return e.hub.sessionClients[key]["lagtarget"].inboxLag.sample.Seq == 2
	})
	send(source, "agentalpha167", model.Envelope{Meta: map[string]any{"type": "delivery_status_query_v1", "delivery_id": id, "nonce": strings.Repeat("e", 32)}})
	result = readKind(source, "delivery_status_result_v1")
	status, _ = result.Meta["result"].(map[string]any)
	if status["phase"] != "model_admitted" {
		t.Fatal(result)
	}
}

func TestReceiverBacklogHostedScalarQueryDoesNotEnableOSMetrics(t *testing.T) {
	runBacklogHostedScalar(t, nil)
}
func runBacklogHostedScalar(t *testing.T, inject func(*Hub)) {
	e := newAgentEnv(t)
	ag, err := e.svc.Store.GetAgent(e.ctx, e.agID)
	if err != nil {
		t.Fatal(err)
	}
	ag.Origin = identity.OriginHosted
	e.svc.Store = &backlogHostedIdentityStore{Store: e.svc.Store, agentID: e.agID}
	if inject != nil {
		inject(e.hub)
	}
	ctx, cancel := context.WithTimeout(e.ctx, 3*time.Second)
	defer cancel()
	conn, headers := e.dialWithHeaders(e.cred, "")
	defer conn.CloseNow()
	if headers.Get("X-DW-Inbox-Progress") != "" || headers.Get("X-DW-Receiver-Backlog") != receiverBacklogCapability {
		t.Fatal("DBL_HOSTED_SCALAR_ONLY", headers)
	}
	id := "dw-dlv_" + strings.Repeat("f", 32)
	raw, _ := json.Marshal(model.Envelope{From: sessionAddress("agentalpha167", AgentKeyID("zzc"))})
	if err := e.hub.Repo.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: id,
		KeyID: AgentKeyID("zzc"), SessionName: "agentalpha167", SourceAgentID: e.agID, TargetAgentID: e.agID, Envelope: string(raw), State: "queued"}); err != nil {
		t.Fatal(err)
	}
	if inject == nil {
		waitFor(t, 2*time.Second, "hosted ready view", func() bool {
			e.hub.refreshReceiverBacklogLater(AgentKeyID("zzc"), "agentalpha167", e.agID)
			b, ok := e.hub.readyReceiverBacklog(AgentKeyID("zzc"), "agentalpha167", e.agID)
			return ok && b.HubQueued != nil && *b.HubQueued == 1
		})
	}
	began := time.Now()
	if err := writeEnvelope(ctx, conn, model.Envelope{ID: "hosted-scalar", From: "agentalpha167#enrolled", To: "workpulse#enrolled", Meta: map[string]any{
		"type": "delivery_status_query_v1", "delivery_id": id, "nonce": strings.Repeat("b", 32), "receiver_backlog_v1": true}}); err != nil {
		t.Fatal(err)
	}
	for {
		r := readEnvelope(t, ctx, conn)
		if metaString(r.Meta, "type") != "delivery_status_result_v1" {
			continue
		}
		status, _ := r.Meta["result"].(map[string]any)
		b, _ := status["receiver_backlog"].(map[string]any)
		if status["ok"] != true || (inject == nil && (b["hub_queued"] != float64(1) || b["stale"] != true)) || (inject != nil && b != nil) || time.Since(began) > 300*time.Millisecond {
			t.Fatal("DBL_HOSTED_BACKLOG_QUERY", status)
		}
		break
	}
}

type backlogHostedIdentityStore struct {
	identity.Store
	agentID string
}

func (s *backlogHostedIdentityStore) GetAgent(ctx context.Context, id string) (*identity.Agent, error) {
	ag, err := s.Store.GetAgent(ctx, id)
	if ag != nil && ag.ID == s.agentID {
		ag.Origin = identity.OriginHosted
	}
	return ag, err
}
func (s *backlogHostedIdentityStore) ResolveAgentByCredential(ctx context.Context, hash string) (*identity.Agent, error) {
	ag, err := s.Store.ResolveAgentByCredential(ctx, hash)
	if ag != nil && ag.ID == s.agentID {
		ag.Origin = identity.OriginHosted
	}
	return ag, err
}

func waitReceiverBacklogView(t *testing.T, h *Hub, key, session, agent string, want int64) {
	t.Helper()
	waitFor(t, 3*time.Second, "backlog aggregate ready", func() bool {
		h.refreshReceiverBacklogLater(key, session, agent)
		b, ok := h.readyReceiverBacklog(key, session, agent)
		return ok && b.ReceiverLocalPending != nil && *b.ReceiverLocalPending == want
	})
}

func TestReceiverBacklogSlowQueriesDoNotDelayOriginalDoubleCLI(t *testing.T) {
	for _, mode := range []string{"delay", "hang"} {
		t.Run(mode, func(t *testing.T) { runHostedBodySendAcrossRealHub(t, true, mode) })
	}
}

type backlogBlockedReadRepo struct {
	*store.SQLite
	started, release chan struct{}
	once             sync.Once
	delay            time.Duration
}

func (r *backlogBlockedReadRepo) ReadDeliveryBacklog(ctx context.Context, key, session, agent string) (model.DeliveryBacklogCounts, error) {
	r.once.Do(func() { close(r.started) })
	var timer <-chan time.Time
	if r.delay > 0 {
		timer = time.After(r.delay)
	}
	select {
	case <-r.release:
		return model.DeliveryBacklogCounts{}, errors.New("synthetic cancelled read")
	case <-timer:
		return r.SQLite.ReadDeliveryBacklog(ctx, key, session, agent)
	}
}
func TestReceiverBacklogSlowReadsDoNotDelayHostedWS(t *testing.T) {
	for _, mode := range []string{"delay", "hang"} {
		t.Run(mode, func(t *testing.T) {
			runBacklogHostedScalar(t, func(h *Hub) {
				r := &backlogBlockedReadRepo{SQLite: h.Repo.(*store.SQLite), started: make(chan struct{}), release: make(chan struct{})}
				if mode == "delay" {
					r.delay = 2 * time.Second
				}
				h.Repo = r
				t.Cleanup(func() { close(r.release) })
				h.refreshReceiverBacklogLater(AgentKeyID("zzc"), "agentalpha167", func() string {
					ag, _ := h.newPlatformAgentAt(context.Background(), AgentKeyID("zzc"), "agentalpha167")
					return ag.ID
				}())
				select {
				case <-r.started:
				case <-time.After(time.Second):
					t.Fatal("DBL_FAULT_NOT_LIVE")
				}
			})
		})
	}
}

func TestReceiverBacklogReadyCacheRechecksConnectionAndDeadline(t *testing.T) {
	h, c, _ := diskEnv(t)
	now := time.Now().UTC()
	h.NowFunc = func() time.Time { return now }
	h.observeReceiverBacklog(context.Background(), c, backlogSample(1, 2))
	waitReceiverBacklogView(t, h, c.keyID, c.sessionName, c.metricsAgentID, 2)
	now = now.Add(4 * time.Second)
	b, ok := h.readyReceiverBacklog(c.keyID, c.sessionName, c.metricsAgentID)
	if !ok || b.OldestPendingAgeSeconds == nil || *b.OldestPendingAgeSeconds != 2404 {
		t.Fatal("DBL_READY_CACHE_AGE", b)
	}
	now = now.Add(time.Second)
	if _, ok := h.readyReceiverBacklog(c.keyID, c.sessionName, c.metricsAgentID); ok {
		t.Fatal("DBL_READY_CACHE_DEADLINE")
	}
	now = now.Add(-time.Second)
	h.mu.Lock()
	h.sessionClients[c.keyID][c.sessionName] = &sessionClient{keyID: c.keyID, sessionName: c.sessionName, metricsAgentID: c.metricsAgentID}
	h.mu.Unlock()
	if _, ok := h.readyReceiverBacklog(c.keyID, c.sessionName, c.metricsAgentID); ok {
		t.Fatal("DBL_READY_CACHE_OLD_CONNECTION")
	}
}
