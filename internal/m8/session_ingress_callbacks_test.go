package m8

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

func TestHIOBatchAMRRoutesOnceWithoutMissingFragments(t *testing.T) {
	f := newACKV2FixtureWithKindHook(t, true, "", false, func(e *agentEnv) { laneHistory(t, e); e.hub.Onboarding = identity.NewOnboarding(e.svc) })
	codes, _ := f.svc.Store.ListAgentGroups(f.ctx, f.agID)
	cred := f.enrollInGroup("hio-amr-target", "Kimi", codes[0])
	target, _, _ := f.dial(cred, "")
	if target == nil {
		t.Fatal("target absent")
	}
	defer target.CloseNow()
	f.sendEnv(target, model.Envelope{Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true, "delivery_ack_v2": true, "processing_mode": "driver"}})
	waitFor(t, time.Second, "target reliable admission", func() bool {
		f.hub.mu.Lock()
		c := f.hub.sessionClients[AgentKeyID("zzc")]["kimi"]
		f.hub.mu.Unlock()
		if c == nil {
			return false
		}
		c.stateMu.Lock()
		defer c.stateMu.Unlock()
		return c.helperReady
	})
	reader(f.conn)
	for _, ev := range []map[string]any{textEv("hio-amr", "turn", "@Kimi.zzc HIO-AMR-ONE ", nil), textEv("hio-amr", "turn", "TWO", nil), doneEv("hio-amr", "turn", nil), doneEv("hio-amr", "turn", nil)} {
		emitTurnEvent(t, f.ctx, f.conn, ev)
	}
	wire := f.readEnvUntil(target, 3*time.Second, func(e model.Envelope) bool {
		return strings.Contains(e.Body, "HIO-AMR-ONE") && metaString(e.Meta, "type") == "delivery"
	})
	if wire == nil || !strings.Contains(wire.Body, "HIO-AMR-ONE TWO") {
		t.Fatal("batch AMR lost fragments or reliable route")
	}
	id := metaString(wire.Meta, "delivery_id")
	if row, err := f.hub.Repo.GetSessionDelivery(f.ctx, id); err != nil || row == nil {
		t.Fatal("AMR route missing real durable ledger")
	}
	laneWaitEmpty(t, f.client)
	// A typed status fence waits for every callback, then observe no second route.
	if duplicate := f.readEnvUntil(target, 120*time.Millisecond, func(e model.Envelope) bool {
		return strings.Contains(e.Body, "HIO-AMR-ONE") && metaString(e.Meta, "delivery_id") != id
	}); duplicate != nil {
		t.Fatal("duplicate terminal routed twice")
	}
}

func TestHIOBatchMentionReplyIsCompleteAndUnique(t *testing.T) {
	e := newVMEnv(t)
	laneHistory(t, e.agentEnv)
	dlv := e.mentionBeta(t, "b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1", "batch mention")
	for _, ev := range []map[string]any{textEv(dlv, "hio-mention", "甲", nil), textEv(dlv, "hio-mention", "乙", nil), doneEv(dlv, "hio-mention", nil), doneEv(dlv, "hio-mention", nil)} {
		emitTurnEvent(t, e.ctx, e.xConn, ev)
	}
	got := e.waitReplies(t, 1)
	if len(got) != 1 || got[0]["text"] != "甲乙" {
		t.Fatal("batch mention lost/duplicated content", got)
	}
	e.hub.mu.Lock()
	c := e.hub.sessionClients[AgentKeyID("zzc")]["beta"]
	e.hub.mu.Unlock()
	laneWaitEmpty(t, c)
	if len(e.aReplies(t)) != 1 {
		t.Fatal("duplicate terminal duplicated mention reply")
	}
	if pendingDeliveryFor(t, e, AgentKeyID("zzc"), "kimi") {
		t.Fatal("display mirror became model delivery")
	}
}

func TestHIOBatchUnknownConvergesOnceWithoutLedgerSuccess(t *testing.T) {
	f := newACKV2FixtureWithKindHook(t, true, "", false, func(e *agentEnv) { laneHistory(t, e) })
	_, events, unsub := f.hub.subscribeSessionEvents(f.client.keyID, f.client.sessionName, "hio-unknown")
	defer unsub()
	f.sendAndConfirm("queued", "", "", f.stamp)
	f.sendAndConfirm("admission_unknown", "", "", f.stamp)
	event := map[string]any{"kind": "state_change", "delivery_id": "other-delivery", "data": map[string]any{"change": "turn_completed"}}
	emitTurnEvent(t, f.ctx, f.conn, event)
	emitTurnEvent(t, f.ctx, f.conn, event)
	laneWaitEmpty(t, f.client)
	count := 0
	until := time.NewTimer(150 * time.Millisecond)
	defer until.Stop()
loop:
	for {
		select {
		case raw := <-events:
			var ev map[string]any
			_ = json.Unmarshal([]byte(raw), &ev)
			if ev["reason"] == "unconfirmed_retryable" && ev["delivery_status"] == "unconfirmed_retryable" {
				count++
			}
		case <-until.C:
			break loop
		}
	}
	if count != 1 {
		t.Fatalf("batch unknown convergence count=%d want1", count)
	}
	if f.record().State != "admission_unknown" {
		t.Fatal("unknown observation forged successful ledger state")
	}
}

func TestHIOReplacementCancelsOldHistoryAndCallbacks(t *testing.T) {
	entered := make(chan struct{})
	var once sync.Once
	var history *store.SessionHistory
	f := newACKV2FixtureWithKindHook(t, true, "", false, func(e *agentEnv) {
		history = laneHistory(t, e)
		e.hub.sessionEventBeforeStore = func(ctx context.Context) { once.Do(func() { close(entered) }); <-ctx.Done() }
	})
	reader(f.conn)
	f.sendEnv(f.conn, laneEvent(0))
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("old batch gate absent")
	}
	// The credential protocol refuses to evict a live helper. Exercise the
	// legitimate closed-connection generation change, never bypass that rule.
	f.conn.CloseNow()
	waitFor(t, time.Second, "old generation offline", func() bool { return !f.hub.sessionOnline(f.client.keyID, f.client.sessionName) })
	replacement, _, _ := f.dial(f.cred, "version=0.2.3.14&os=linux")
	if replacement == nil {
		t.Fatal("replacement absent")
	}
	defer replacement.CloseNow()
	reader(replacement)
	select {
	case <-f.client.ingress.eventDone:
	case <-time.After(2 * time.Second):
		t.Fatal("old generation batch not canceled")
	}
	p, err := history.Page(f.ctx, f.client.ownerKey, f.client.metricsAgentID, f.client.sessionName, "", nil)
	if err != nil || p.HighWater != 0 {
		t.Fatal("old generation committed after replacement", err, p.HighWater)
	}
	f.hub.mu.Lock()
	current := f.hub.sessionClients[f.client.keyID][f.client.sessionName]
	f.hub.mu.Unlock()
	if current == f.client {
		t.Fatal("replacement did not own connection")
	}
}

func TestHIOBatchPrefixOutboundReplayKeepsOneDurableIdentity(t *testing.T) {
	e := newAgentEnv(t)
	history := laneHistory(t, e)
	w := subWire(t, e)
	w.send(model.Envelope{ID: "hio-recovery-cap", Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true, outboundReceiptRequestKey: true, "outbound_receipt_cap_nonce": strings.Repeat("a", 32)}})
	w.until(func(env model.Envelope) bool { return metaString(env.Meta, "type") == "outbound_capabilities" })
	for i := 0; i < 64; i++ {
		w.send(laneEvent(i))
	}
	env := model.Envelope{ID: strings.Repeat("f", 32), To: "agentalpha167.zzc#enrolled", Body: "HIO reliable replay", Meta: map[string]any{"type": "agent_route", outboundReceiptRequestKey: true, outboundRecoveryKey: true, outboundReceiptNonceKey: strings.Repeat("c", 32), "outbound_sender_id": e.agID, "outbound_target_id": e.agID}}
	receipt := func() model.Envelope {
		w.send(env)
		return w.until(func(e model.Envelope) bool { return metaString(e.Meta, "type") == "outbound_receipt" })
	}
	first := receipt()
	second := receipt()
	if metaString(first.Meta, "state") != "queued" || metaString(second.Meta, "delivery_id") != metaString(first.Meta, "delivery_id") {
		t.Fatal("outbound replay duplicated durable identity after canonical barrier")
	}
	db := e.hub.Repo.(*store.SQLite)
	intent, err := db.GetOutboundIntent(e.ctx, e.agID, env.ID)
	if err != nil || intent == nil || intent.DeliveryID != metaString(first.Meta, "delivery_id") {
		t.Fatal("replay receipt not backed by real ledger")
	}
	e.hub.mu.Lock()
	c := e.hub.sessionClients[AgentKeyID("zzc")]["agentalpha167"]
	e.hub.mu.Unlock()
	laneHistoryCount(t, history, c, 64)
}
