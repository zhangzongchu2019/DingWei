package m8

import (
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

// Real authenticated WS request A→B, real AMR assistant turn B→A and durable
// delivery readback. Neither the reply row nor its source ID is test-injected.
func TestR64AReplyToOriginPersistsTurnSenderIdentity(t *testing.T) {
	e := newAgentEnv(t)
	e.hub.Onboarding = identity.NewOnboarding(e.svc)
	groups, err := e.svc.Store.ListAgentGroups(e.ctx, e.agID)
	if err != nil || len(groups) == 0 {
		t.Fatal(groups, err)
	}
	bcred := e.enrollInGroup("r64a-b", "Kimi", groups[0])
	bAgent, _, err := e.svc.ResolveFullName(e.ctx, "Kimi.zzc")
	if err != nil {
		t.Fatal(err)
	}
	a, _, _ := e.dial(e.cred, "version=0.3.0&tool=codex")
	b, _, _ := e.dial(bcred, "version=0.3.0&tool=codex")
	if a == nil || b == nil {
		t.Fatal("WS fixture unavailable")
	}
	t.Cleanup(func() { a.CloseNow(); b.CloseNow() })
	key := AgentKeyID("zzc")
	for _, peer := range []struct {
		conn *websocket.Conn
		name string
	}{{a, "agentalpha167"}, {b, "kimi"}} {
		waitSessionOnline(t, e.hub, key, peer.name)
		e.sendEnv(peer.conn, model.Envelope{ID: "caps-" + peer.name, To: "workpulse#enrolled", Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true, "delivery_ack_v2": true, "processing_mode": "driver"}})
		waitFor(t, time.Second, "driver capabilities "+peer.name, func() bool {
			e.hub.mu.Lock()
			c := e.hub.sessionClients[key][peer.name]
			e.hub.mu.Unlock()
			if c == nil {
				return false
			}
			c.stateMu.Lock()
			defer c.stateMu.Unlock()
			return c.helperReady && c.deliveryACKV2
		})
	}
	e.sendEnv(a, model.Envelope{ID: "r64a-request", From: "agentalpha167#enrolled", To: sessionAddress("kimi", key), Body: "r64a request", Meta: map[string]any{metaKeyReplyPolicy: replyPolicyExpectReply}})
	request := e.readEnvUntil(b, 3*time.Second, func(env model.Envelope) bool {
		return env.Body == "r64a request" && metaString(env.Meta, "delivery_id") != ""
	})
	if request == nil {
		t.Fatal("A→B reliable request missing")
	}
	db := e.hub.Repo.(*store.SQLite)
	original, err := db.GetSessionDelivery(e.ctx, metaString(request.Meta, "delivery_id"))
	if err != nil || original == nil || original.SourceAgentID != e.agID {
		t.Fatalf("request must belong to A: %+v %v", original, err)
	}
	for i, event := range []amrSessionEvent{
		{Kind: "assistant_text", Text: "r64a plain automatic reply", Cursor: "r64a-c1", DeliveryID: original.ID, TurnID: "r64a-turn"},
		{Kind: "state_change", Cursor: "r64a-c2", DeliveryID: original.ID, TurnID: "r64a-turn", Data: map[string]any{"change": "turn_completed", "status": "completed"}},
	} {
		e.sendEnv(b, model.Envelope{ID: []string{"r64a-e1", "r64a-e2"}[i], From: "kimi#enrolled", To: "workpulse#enrolled", Body: amrEventJSON(t, event), Meta: map[string]any{"type": "session_event"}})
	}
	reply := e.readEnvUntil(a, 4*time.Second, func(env model.Envelope) bool {
		return strings.Contains(env.Body, "r64a plain automatic reply") && metaString(env.Meta, "route_source") == replyToOriginRouteSource
	})
	if reply == nil {
		t.Fatal("B→A automatic reply missing")
	}
	d, err := db.GetSessionDelivery(e.ctx, metaString(reply.Meta, "delivery_id"))
	if err != nil || d == nil || d.SourceAgentID == "" || d.SourceAgentID != bAgent.ID || d.SourceAgentID == original.SourceAgentID {
		t.Fatalf("R64A_REPLY_SENDER_IDENTITY: want reply sender B=%s, not request sender A=%s; got=%+v err=%v", bAgent.ID, e.agID, d, err)
	}
	if d.KeyID != key || d.SessionName != "agentalpha167" {
		t.Fatalf("reply target changed: %+v", d)
	}
}
