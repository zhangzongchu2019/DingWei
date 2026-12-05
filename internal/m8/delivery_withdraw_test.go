package m8

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

type withdrawSocket struct {
	client *websocket.Conn
	server *websocket.Conn
}

func newWithdrawSocket(t *testing.T) *withdrawSocket {
	t.Helper()
	accepted := make(chan *websocket.Conn, 1)
	release := make(chan struct{})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		accepted <- conn
		<-release
	}))
	client, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(ts.URL, "http"), nil)
	if err != nil {
		ts.Close()
		close(release)
		t.Fatal(err)
	}
	server := <-accepted
	t.Cleanup(func() {
		client.CloseNow()
		server.CloseNow()
		close(release)
		ts.Close()
	})
	return &withdrawSocket{client: client, server: server}
}

func (s *withdrawSocket) read(t *testing.T) model.Envelope {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, raw, err := s.client.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var env model.Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	return env
}

type withdrawEnv struct {
	h        *Hub
	ctx      context.Context
	source   *sessionClient
	target   *sessionClient
	sourceWS *withdrawSocket
	targetWS *withdrawSocket
	sourceID string
	targetID string
}

func newWithdrawEnv(t *testing.T) *withdrawEnv {
	t.Helper()
	h, oldTarget, _ := diskEnv(t)
	ctx := context.Background()
	agents := &agentEnv{t: t, ctx: ctx, hub: h, svc: h.Identity}
	_, sourceID := agents.enroll("withdraw-source", "WithdrawSource")
	_, leaderID := agents.enroll("withdraw-leader", "WithdrawLeader")
	group, err := h.Identity.CreateGroup(ctx, "zzc", leaderID, "withdraw")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{sourceID, oldTarget.metricsAgentID} {
		if err := h.Identity.JoinGroup(ctx, "zzc", group.Code, id); err != nil {
			t.Fatal(err)
		}
	}
	sourceWS := newWithdrawSocket(t)
	targetWS := newWithdrawSocket(t)
	source := &sessionClient{conn: sourceWS.server, keyID: oldTarget.keyID, sessionName: "withdrawsource", metricsAgentID: sourceID, metricsGeneration: strings.Repeat("b", 32), connSeq: 4}
	target := &sessionClient{conn: targetWS.server, keyID: oldTarget.keyID, sessionName: oldTarget.sessionName, metricsAgentID: oldTarget.metricsAgentID, metricsGeneration: oldTarget.metricsGeneration, connSeq: 7, deliveryWithdrawV1: true}
	h.sessionClients[source.keyID][source.sessionName] = source
	h.sessionClients[target.keyID][target.sessionName] = target
	return &withdrawEnv{h: h, ctx: ctx, source: source, target: target, sourceWS: sourceWS, targetWS: targetWS, sourceID: sourceID, targetID: oldTarget.metricsAgentID}
}

func (e *withdrawEnv) enqueue(t *testing.T, id, state string) *model.SessionDelivery {
	t.Helper()
	raw, _ := json.Marshal(model.Envelope{From: sessionAddress(e.source.sessionName, e.source.keyID), Body: "private body"})
	d := &model.SessionDelivery{ID: id, KeyID: e.target.keyID, SessionName: e.target.sessionName, Envelope: string(raw), SourceMessageID: "source-" + id, SourceType: "agent_route", SourceAgentID: e.sourceID, TargetAgentID: e.targetID}
	if err := e.h.Repo.EnqueueSessionDelivery(e.ctx, *d); err != nil {
		t.Fatal(err)
	}
	if state != "queued" {
		if err := e.h.Repo.UpdateSessionDelivery(e.ctx, id, state, "", time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	got, err := e.h.Repo.GetSessionDelivery(e.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func withdrawRequest(id, nonce string) model.Envelope {
	return model.Envelope{Meta: map[string]any{"type": "delivery_withdraw_request_v1", "delivery_id": id, "nonce": nonce, "no_mirror": true}}
}

func assertWithdrawPresentationEvent(t *testing.T, events <-chan string, state, status string) {
	t.Helper()
	select {
	case raw := <-events:
		var event map[string]any
		if json.Unmarshal([]byte(raw), &event) != nil || event["delivery_state"] != state || event["delivery_status"] != status || event["withdrawn"] != (state == "withdrawn") {
			t.Fatalf("P2D_CONSOLE_WITHDRAW_EVENT state=%v status=%v withdrawn=%v raw=%s", event["delivery_state"], event["delivery_status"], event["withdrawn"], raw)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("P2D_CONSOLE_WITHDRAW_EVENT timeout")
	}
}

func TestDeliveryWithdrawQueuedWinsBeforeClaim(t *testing.T) {
	e := newWithdrawEnv(t)
	id := "dw-dlv_" + strings.Repeat("a", 32)
	nonce := strings.Repeat("1", 32)
	e.enqueue(t, id, "queued")
	_, events, unsubscribe := e.h.subscribeSessionEvents(e.target.keyID, e.target.sessionName, "queued-withdraw-presentation")
	defer unsubscribe()
	if !e.h.handleDeliveryWithdrawControl(e.ctx, e.source, withdrawRequest(id, nonce)) {
		t.Fatal("withdraw control not consumed")
	}
	result := e.sourceWS.read(t)
	if metaString(result.Meta, "type") != "delivery_withdraw_result_v1" || metaString(result.Meta, "nonce") != nonce {
		t.Fatalf("result envelope %+v", result.Meta)
	}
	outcome := result.Meta["result"].(map[string]any)
	if outcome["status"] != "withdrawn" || outcome["withdrawn"] != true {
		t.Fatalf("P2D_QUEUED_WITHDRAW %+v", outcome)
	}
	assertWithdrawPresentationEvent(t, events, "withdrawn", "withdrawn")
	claimed, err := e.h.Repo.ClaimSessionDelivery(e.ctx, e.target.keyID, e.target.sessionName, time.Now())
	if err != nil || claimed != nil {
		t.Fatalf("P2D_WITHDRAWN_BODY_CLAIMED %+v %v", claimed, err)
	}
}

func TestDeliveryWithdrawSentRequiresCurrentHelperProof(t *testing.T) {
	e := newWithdrawEnv(t)
	id := "dw-dlv_" + strings.Repeat("b", 32)
	nonce := strings.Repeat("2", 32)
	e.enqueue(t, id, "sent")
	e.h.handleDeliveryWithdrawControl(e.ctx, e.source, withdrawRequest(id, nonce))
	request := e.targetWS.read(t)
	if metaString(request.Meta, "type") != "delivery_withdraw_v1" || metaString(request.Meta, "nonce") != nonce || request.Body != "" {
		t.Fatalf("P2D_HELPER_WITHDRAW_REQUEST %+v", request)
	}
	d, _ := e.h.Repo.GetSessionDelivery(e.ctx, id)
	if d.State != "withdrawing" {
		t.Fatalf("P2D_SUCCESS_BEFORE_HELPER_PROOF %+v", d)
	}
	e.h.handleSessionDeliveryWithdrawAck(e.ctx, e.target, model.Envelope{Meta: map[string]any{
		"type": "delivery_withdraw_ack_v1", "delivery_id": id, "nonce": nonce, "result": "withdrawn",
	}})
	result := e.sourceWS.read(t)
	outcome := result.Meta["result"].(map[string]any)
	if outcome["status"] != "withdrawn" {
		t.Fatalf("P2D_HELPER_WITHDRAW_RESULT %+v", outcome)
	}
	d, _ = e.h.Repo.GetSessionDelivery(e.ctx, id)
	if d.State != "withdrawn" {
		t.Fatalf("P2D_WITHDRAW_NOT_DURABLE %+v", d)
	}
}

func TestDeliveryWithdrawOldHelperRefusesWithoutStateChange(t *testing.T) {
	e := newWithdrawEnv(t)
	id := "dw-dlv_" + strings.Repeat("c", 32)
	nonce := strings.Repeat("3", 32)
	e.enqueue(t, id, "sent")
	e.target.deliveryWithdrawV1 = false
	if sessionSupportsDeliveryWithdraw(e.target) {
		t.Fatal("P2D_OLD_HELPER_CAPABILITY")
	}
	e.h.handleDeliveryWithdrawControl(e.ctx, e.source, withdrawRequest(id, nonce))
	result := e.sourceWS.read(t)
	if result.Meta["result"].(map[string]any)["status"] != "upgrade_required" {
		t.Fatalf("P2D_OLD_HELPER_NOT_REFUSED %+v", result.Meta)
	}
	d, _ := e.h.Repo.GetSessionDelivery(e.ctx, id)
	if d.State != "sent" {
		t.Fatalf("P2D_OLD_HELPER_FAKE_WITHDRAW %+v", d)
	}
}

func TestDeliveryWithdrawResumeFencesLateNonceAndConnection(t *testing.T) {
	e := newWithdrawEnv(t)
	id := "dw-dlv_" + strings.Repeat("d", 32)
	nonce := strings.Repeat("4", 32)
	e.enqueue(t, id, "delivered")
	e.h.handleDeliveryWithdrawControl(e.ctx, e.source, withdrawRequest(id, nonce))
	first := e.targetWS.read(t)
	oldTarget := e.target
	newTarget := &sessionClient{conn: e.targetWS.server, keyID: oldTarget.keyID, sessionName: oldTarget.sessionName, metricsAgentID: oldTarget.metricsAgentID, metricsGeneration: oldTarget.metricsGeneration, connSeq: 8, deliveryWithdrawV1: true}
	e.target = newTarget
	e.h.mu.Lock()
	e.h.sessionClients[newTarget.keyID][newTarget.sessionName] = newTarget
	e.h.mu.Unlock()
	// A delayed retry may still hold the replaced client. It must hand the
	// durable scan to the current connection and advance the persisted fence.
	e.h.resumeSessionDeliveryWithdrawals(e.ctx, oldTarget)
	intents, err := e.h.Repo.(deliveryWithdrawalRepository).ListSessionDeliveryWithdrawing(e.ctx, newTarget.keyID, newTarget.sessionName, "", 2)
	if err != nil || len(intents) != 1 || intents[0].ConnectionSeq != 8 {
		t.Fatalf("P2D_STALE_RESUME_DID_NOT_HANDOFF %+v %v", intents, err)
	}
	second := e.targetWS.read(t)
	if metaString(second.Meta, "nonce") != nonce || metaString(second.Meta, "delivery_id") != id {
		t.Fatalf("P2D_RESUME_NOT_IDEMPOTENT first=%+v second=%+v", first.Meta, second.Meta)
	}
	// Old connection and a wrong nonce cannot settle the new fence.
	e.h.handleSessionDeliveryWithdrawAck(e.ctx, oldTarget, model.Envelope{Meta: map[string]any{"type": "delivery_withdraw_ack_v1", "delivery_id": id, "nonce": nonce, "result": "withdrawn"}})
	e.h.handleSessionDeliveryWithdrawAck(e.ctx, newTarget, model.Envelope{Meta: map[string]any{"type": "delivery_withdraw_ack_v1", "delivery_id": id, "nonce": strings.Repeat("f", 32), "result": "withdrawn"}})
	d, _ := e.h.Repo.GetSessionDelivery(e.ctx, id)
	if d.State != "withdrawing" {
		t.Fatalf("P2D_LATE_ACK_SETTLED %+v", d)
	}
	newTarget.deliveryWithdrawV1 = false
	e.h.handleSessionDeliveryWithdrawAck(e.ctx, newTarget, model.Envelope{Meta: map[string]any{"type": "delivery_withdraw_ack_v1", "delivery_id": id, "nonce": nonce, "result": "withdrawn"}})
	d, _ = e.h.Repo.GetSessionDelivery(e.ctx, id)
	if d.State != "withdrawing" {
		t.Fatalf("P2D_UNNEGOTIATED_ACK %+v", d)
	}
	newTarget.deliveryWithdrawV1 = true
	e.h.handleSessionDeliveryWithdrawAck(e.ctx, newTarget, model.Envelope{Meta: map[string]any{"type": "delivery_withdraw_ack_v1", "delivery_id": id, "nonce": nonce, "result": "withdrawn"}})
	result := e.sourceWS.read(t)
	if result.Meta["result"].(map[string]any)["status"] != "withdrawn" {
		t.Fatalf("P2D_CURRENT_ACK_NOT_SETTLED %+v", result.Meta)
	}
}

func TestDeliveryWithdrawNotWithdrawableNeverRequeues(t *testing.T) {
	e := newWithdrawEnv(t)
	id := "dw-dlv_" + strings.Repeat("e", 32)
	nonce := strings.Repeat("5", 32)
	e.enqueue(t, id, "sent")
	_, events, unsubscribe := e.h.subscribeSessionEvents(e.target.keyID, e.target.sessionName, "refused-withdraw-presentation")
	defer unsubscribe()
	e.h.handleDeliveryWithdrawControl(e.ctx, e.source, withdrawRequest(id, nonce))
	_ = e.targetWS.read(t)
	assertWithdrawPresentationEvent(t, events, "withdrawing", "withdrawing")
	e.h.handleSessionDeliveryWithdrawAck(e.ctx, e.target, model.Envelope{Meta: map[string]any{"type": "delivery_withdraw_ack_v1", "delivery_id": id, "nonce": nonce, "result": "not_withdrawable"}})
	result := e.sourceWS.read(t)
	if result.Meta["result"].(map[string]any)["status"] != "not_withdrawable" {
		t.Fatalf("P2D_NOT_WITHDRAWABLE_RESULT %+v", result.Meta)
	}
	assertWithdrawPresentationEvent(t, events, "admission_unknown", "not_withdrawable")
	d, _ := e.h.Repo.GetSessionDelivery(e.ctx, id)
	if d.State != "admission_unknown" {
		t.Fatalf("P2D_UNCERTAIN_NOT_PRESERVED %+v", d)
	}
	claimed, err := e.h.Repo.ClaimSessionDelivery(e.ctx, e.target.keyID, e.target.sessionName, time.Now())
	if err != nil || claimed != nil {
		t.Fatalf("P2D_NOT_WITHDRAWABLE_REPLAY %+v %v", claimed, err)
	}
}

func TestDeliveryWithdrawAuthenticatedWireRoundTrip(t *testing.T) {
	e := newAgentEnv(t)
	ctx, cancel := context.WithTimeout(e.ctx, 8*time.Second)
	defer cancel()
	targetCred, targetID := e.enroll("withdraw-wire-target", "WithdrawWire")
	group, err := e.svc.CreateGroup(ctx, "zzc", e.agID, "withdrawwire")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.svc.JoinGroup(ctx, "zzc", group.Code, targetID); err != nil {
		t.Fatal(err)
	}
	source, _, _ := e.dial(e.cred, "")
	defer source.CloseNow()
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
	send(source, "opus50ts", model.Envelope{Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true, outboundReceiptRequestKey: true, "outbound_receipt_cap_nonce": strings.Repeat("a", 32)}})
	readKind(source, "outbound_capabilities")
	send(target, "withdrawwire", model.Envelope{Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v2": true, "delivery_withdraw_v1": true, "processing_mode": "driver"}})
	waitFor(t, time.Second, "withdraw capability", func() bool {
		e.hub.mu.Lock()
		c := e.hub.sessionClients[key]["withdrawwire"]
		e.hub.mu.Unlock()
		return sessionSupportsDeliveryWithdraw(c)
	})
	send(source, "opus50ts", model.Envelope{To: "withdrawwire#" + key, Body: "must not be submitted", Meta: map[string]any{inboxReceiptRequestKey: true, outboundReceiptNonceKey: strings.Repeat("b", 32)}})
	receipt := readKind(source, "outbound_receipt")
	id := metaString(receipt.Meta, "delivery_id")
	_ = readKind(target, "delivery")
	nonce := strings.Repeat("c", 32)
	send(source, "opus50ts", model.Envelope{Body: "", Meta: map[string]any{"type": "delivery_withdraw_request_v1", "delivery_id": id, "nonce": nonce, "no_mirror": true}})
	withdraw := readKind(target, "delivery_withdraw_v1")
	if metaString(withdraw.Meta, "delivery_id") != id || metaString(withdraw.Meta, "nonce") != nonce || withdraw.Body != "" {
		t.Fatalf("P2D_AUTHENTICATED_WITHDRAW_REQUEST %+v", withdraw)
	}
	send(target, "withdrawwire", model.Envelope{Meta: map[string]any{"type": "delivery_withdraw_ack_v1", "delivery_id": id, "nonce": nonce, "result": "withdrawn", "no_mirror": true, "system": true}})
	result := readKind(source, "delivery_withdraw_result_v1")
	outcome := result.Meta["result"].(map[string]any)
	if outcome["status"] != "withdrawn" || outcome["withdrawn"] != true {
		t.Fatalf("P2D_AUTHENTICATED_WITHDRAW_RESULT %+v", outcome)
	}
	d, err := e.hub.Repo.GetSessionDelivery(ctx, id)
	if err != nil || d.State != "withdrawn" {
		t.Fatalf("P2D_AUTHENTICATED_WITHDRAW_STATE %+v %v", d, err)
	}
}
