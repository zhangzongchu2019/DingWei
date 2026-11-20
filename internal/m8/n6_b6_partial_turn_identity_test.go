package m8

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

// 真凭据 WS 入站和 ACK；不手工给 delivery 填 SourceAgentID。
func TestN6B6PartialTurnIdentityChangeBeforeQueueDoesNotRebind(t *testing.T) {
	for _, beforeTerminal := range []bool{true} {
		name := "after_notice_before_projection"
		if beforeTerminal {
			name = "identity_change_between_text_and_terminal"
		}
		t.Run(name, func(t *testing.T) {
			e := newAgentEnv(t)
			e.hub.Onboarding = identity.NewOnboarding(e.svc)
			groups, err := e.svc.Store.ListAgentGroups(e.ctx, e.agID)
			if err != nil || len(groups) == 0 {
				t.Fatal("missing fixture group", err)
			}
			cred := e.enrollInGroup("review-original-source", "Kimi", groups[0])
			old, _, err := e.svc.ResolveFullName(e.ctx, "Kimi.zzc")
			if err != nil || old == nil {
				t.Fatal("missing original identity", err)
			}
			target, _, _ := e.dial(e.cred, "version=0.3.0&tool=codex")
			// Keep the WS reader alive across an expected no-delivery timeout.
			targetEvents := make(chan model.Envelope, 128)
			go func() {
				defer close(targetEvents)
				for {
					_, data, err := target.Read(e.ctx)
					if err != nil {
						return
					}
					var env model.Envelope
					if json.Unmarshal(data, &env) != nil {
						continue
					}
					select {
					case targetEvents <- env:
					case <-e.ctx.Done():
						return
					}
				}
			}()
			readTarget := func(within time.Duration, match func(model.Envelope) bool) *model.Envelope {
				timer := time.NewTimer(within)
				defer timer.Stop()
				for {
					select {
					case env, ok := <-targetEvents:
						if !ok {
							return nil
						}
						if match(env) {
							return &env
						}
					case <-timer.C:
						return nil
					}
				}
			}
			source, _, _ := e.dial(cred, "version=0.3.0&tool=codex")
			t.Cleanup(func() { target.CloseNow(); source.CloseNow() })
			reader(source)
			key := AgentKeyID("zzc")
			waitSessionOnline(t, e.hub, key, "kimi")
			e.sendEnv(target, model.Envelope{ID: "review-caps", To: "workpulse#enrolled", Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true, "delivery_ack_v2": true, "processing_mode": "driver"}})
			waitFor(t, time.Second, "driver ACK capability", func() bool {
				e.hub.mu.Lock()
				c := e.hub.sessionClients[key]["opus50ts"]
				e.hub.mu.Unlock()
				if c == nil {
					return false
				}
				c.stateMu.Lock()
				defer c.stateMu.Unlock()
				return c.helperReady && c.deliveryACKV2
			})
			history, err := store.OpenSessionHistory(filepath.Join(t.TempDir(), "history.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = history.Close() })
			now := time.Now().UTC()
			if err := history.SetEnabled(e.ctx, true, now); err != nil {
				t.Fatal(err)
			}
			e.hub.SessionHistory, e.hub.SessionHistoryEnabled = history, true

			var replacementID string
			reenroll := func() {
				if _, err := e.svc.Revoke(e.ctx, "zzc", old.ID); err != nil {
					t.Fatal(err)
				}
				newCred := e.enrollInGroup("review-replacement-source", "Kimi", groups[0])
				replacement, _, resolveErr := e.svc.ResolveFullName(e.ctx, "Kimi.zzc")
				if resolveErr != nil || replacement == nil {
					t.Fatal("replacement missing", resolveErr)
				}
				newID := replacement.ID
				if newID == old.ID {
					t.Fatal("fixture reused identity")
				}
				replacementID = newID
				conn, _, _ := e.dial(newCred, "version=0.3.0&tool=codex")
				t.Cleanup(func() { conn.CloseNow() })
				source = conn
				reader(conn)
				waitSessionOnline(t, e.hub, key, "kimi")
			}
			for i, event := range []amrSessionEvent{
				{Kind: "assistant_text", Text: "@Opus50TS.zzc REVIEW_AMR_PRIVATE", Cursor: "c1", DeliveryID: "review-real-seed", TurnID: "review-real-turn"},
				{Kind: "state_change", Cursor: "c2", DeliveryID: "review-real-seed", TurnID: "review-real-turn", Data: map[string]any{"change": "turn_completed", "status": "completed"}},
			} {
				if i == 1 {
					waitFor(t, time.Second, "old principal partial turn accepted before revoke", func() bool {
						p := e.hub.amr
						p.mu.Lock()
						defer p.mu.Unlock()
						for k, turn := range p.turns {
							if k.KeyID == key && k.Session == "kimi" && k.DeliveryID == "review-real-seed" && strings.Contains(turn.text, "REVIEW_AMR_PRIVATE") {
								return true
							}
						}
						return false
					})
					reenroll()
				}
				e.sendEnv(source, model.Envelope{ID: []string{"review-event-1", "review-event-2"}[i], From: "kimi#enrolled", To: "workpulse#enrolled", Body: amrEventJSON(t, event), Meta: map[string]any{"type": "session_event"}})
			}
			wire := readTarget(3*time.Second, func(env model.Envelope) bool {
				return strings.Contains(env.Body, "REVIEW_AMR_PRIVATE") && metaString(env.Meta, "type") == "delivery"
			})
			if wire == nil {
				// Rejecting the old partial turn on identity change is safe. Prove new principal can still originate a fresh turn.
				p := e.hub.amr
				p.mu.Lock()
				oldKey := amrTurnKey{KeyID: key, Session: "kimi", DeliveryID: "review-real-seed", TurnID: "review-real-turn"}
				rejected := p.stats.partialTurnIdentityRejected
				oldTurnOpen := p.turns[oldKey] != nil
				oldTurnClosed := p.completed[oldKey] != (time.Time{})
				p.mu.Unlock()
				if rejected != 1 || oldTurnOpen || !oldTurnClosed {
					t.Fatalf("cross-identity turn disposition rejected=%d open=%t completed=%t", rejected, oldTurnOpen, oldTurnClosed)
				}
				for i, event := range []amrSessionEvent{
					{Kind: "assistant_text", Text: "@Opus50TS.zzc REVIEW_FRESH_B_CONTROL", Cursor: "c3", DeliveryID: "fresh-b-seed", TurnID: "fresh-b-turn"},
					{Kind: "state_change", Cursor: "c4", DeliveryID: "fresh-b-seed", TurnID: "fresh-b-turn", Data: map[string]any{"change": "turn_completed", "status": "completed"}},
				} {
					e.sendEnv(source, model.Envelope{ID: []string{"fresh-b-1", "fresh-b-2"}[i], From: "kimi#enrolled", To: "workpulse#enrolled", Body: amrEventJSON(t, event), Meta: map[string]any{"type": "session_event"}})
				}
				fresh := readTarget(3*time.Second, func(env model.Envelope) bool {
					return strings.Contains(env.Body, "REVIEW_FRESH_B_CONTROL") && metaString(env.Meta, "type") == "delivery"
				})
				if fresh == nil {
					t.Fatal("new principal control did not route; cannot count old-turn rejection as proven")
				}
				d, err := e.hub.Repo.(*store.SQLite).GetSessionDelivery(e.ctx, metaString(fresh.Meta, "delivery_id"))
				if err != nil || d == nil || d.SourceAgentID != replacementID {
					t.Fatalf("fresh B identity wrong: %+v %v", d, err)
				}
				page, err := history.Page(e.ctx, key, replacementID, "kimi", "", nil)
				if err != nil {
					t.Fatal("read replacement history:", err)
				}
				for _, event := range page.Events {
					var payload map[string]any
					if json.Unmarshal(event.Event, &payload) == nil && payload["kind"] == "error" {
						t.Fatal("rejected old partial turn created a History event for replacement B")
					}
				}
				return
			}
			id := metaString(wire.Meta, "delivery_id")
			db := e.hub.Repo.(*store.SQLite)
			d, err := db.GetSessionDelivery(e.ctx, id)
			if err != nil || d == nil {
				t.Fatalf("REVIEW_N6_ID_NOT_CAPTURED_AT_INGRESS: source=%s delivery=%+v err=%v", old.ID, d, err)
			}
			t.Logf("B5_PARTIAL_TURN_TRACE original=%s replacement=%s captured=%s", old.ID, replacementID, d.SourceAgentID)
			for _, phase := range []string{"queued", "failed"} {
				meta := map[string]any{"type": "delivery_ack", "delivery_id": id, "ack_protocol": 2, "processing_mode": "driver", "ack_generation": metaInt(wire.Meta, "ack_generation"), "state": phase, "occurred_at": time.Now().UTC().Format(time.RFC3339Nano)}
				if phase == "failed" {
					meta["reason"], meta["retryable"] = "session_unavailable", false
				}
				e.sendEnv(target, model.Envelope{ID: "review-ack-" + phase, To: "workpulse#enrolled", Meta: meta})
				ack := readTarget(3*time.Second, func(env model.Envelope) bool {
					return metaString(env.Meta, "type") == "delivery_ack_confirm" && metaString(env.Meta, "state") == phase && metaString(env.Meta, "delivery_id") == id
				})
				if ack == nil {
					t.Fatal("no durable ACK confirmation for", phase)
				}
			}
			items, err := db.ClaimHubFailureNoticeViews(e.ctx, time.Now().UTC().Add(time.Second), time.Second, 1)
			if err != nil || len(items) != 1 {
				t.Fatalf("REVIEW_N6_NOTICE_REBOUND_AT_TERMINAL: old=%s new=%s items=%+v err=%v", old.ID, replacementID, items, err)
			}
			if err := e.hub.projectFailureNoticeHistoryOne(e.ctx, items[0]); err != nil {
				t.Fatalf("N6_B_AMR_ROOT_IDENTITY_LOST: captured=%q notice_sender=%q projection=%v", d.SourceAgentID, items[0].SenderAgentID, err)
			}
			for _, test := range []struct {
				id    string
				count int
			}{{replacementID, 0}, {old.ID, 1}} {
				page, err := history.Page(e.ctx, key, test.id, "kimi", "", nil)
				count := 0
				for _, event := range page.Events {
					if event.EventID == model.FailureNoticeDeliveryID(id) {
						count++
					}
				}
				if err != nil || count != test.count {
					t.Fatalf("N6_B5_PREQUEUE_TURN_REBOUND_HISTORY: id=%s got=%d want=%d err=%v", test.id, count, test.count, err)
				}
			}
		})
	}
}

func TestN6B6PartialTurnSameAgentReconnectContinues(t *testing.T) {
	e := newAgentEnv(t)
	e.hub.Onboarding = identity.NewOnboarding(e.svc)
	groups, err := e.svc.Store.ListAgentGroups(e.ctx, e.agID)
	if err != nil || len(groups) == 0 {
		t.Fatal("missing fixture group", err)
	}
	cred := e.enrollInGroup("same-agent-reconnect", "Kimi", groups[0])
	original, _, err := e.svc.ResolveFullName(e.ctx, "Kimi.zzc")
	if err != nil || original == nil {
		t.Fatal("missing source identity", err)
	}
	target, _, _ := e.dial(e.cred, "version=0.3.0&tool=codex")
	source, _, _ := e.dial(cred, "version=0.3.0&tool=codex")
	t.Cleanup(func() { target.CloseNow(); source.CloseNow() })
	reader(source)
	key := AgentKeyID("zzc")
	waitSessionOnline(t, e.hub, key, "opus50ts")
	waitSessionOnline(t, e.hub, key, "kimi")
	e.sendEnv(target, model.Envelope{ID: "same-agent-target-caps", To: "workpulse#enrolled", Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true, "delivery_ack_v2": true, "processing_mode": "driver"}})
	waitFor(t, time.Second, "target delivery capability", func() bool {
		e.hub.mu.Lock()
		c := e.hub.sessionClients[key]["opus50ts"]
		e.hub.mu.Unlock()
		if c == nil {
			return false
		}
		c.stateMu.Lock()
		defer c.stateMu.Unlock()
		return c.helperReady && c.deliveryACKV2
	})
	e.sendEnv(source, model.Envelope{ID: "same-agent-partial", From: "kimi#enrolled", To: "workpulse#enrolled", Body: amrEventJSON(t, amrSessionEvent{
		Kind: "assistant_text", Text: "@Opus50TS.zzc SAME_AGENT_RECONNECT_CONTROL", DeliveryID: "same-agent-reconnect-delivery", TurnID: "same-agent-reconnect-turn",
	}), Meta: map[string]any{"type": "session_event"}})
	waitFor(t, time.Second, "same-agent partial turn accepted", func() bool {
		p := e.hub.amr
		p.mu.Lock()
		defer p.mu.Unlock()
		turn := p.turns[amrTurnKey{KeyID: key, Session: "kimi", DeliveryID: "same-agent-reconnect-delivery", TurnID: "same-agent-reconnect-turn"}]
		return turn != nil && strings.Contains(turn.text, "SAME_AGENT_RECONNECT_CONTROL") && turn.sourceAgentID == original.ID
	})
	source.CloseNow()
	waitFor(t, time.Second, "original connection removed", func() bool { return !e.hub.sessionOnline(key, "kimi") })
	reconnected, _, _ := e.dial(cred, "version=0.3.0&tool=codex")
	t.Cleanup(func() { reconnected.CloseNow() })
	reader(reconnected)
	waitSessionOnline(t, e.hub, key, "kimi")
	e.sendEnv(reconnected, model.Envelope{ID: "same-agent-terminal", From: "kimi#enrolled", To: "workpulse#enrolled", Body: amrEventJSON(t, amrSessionEvent{
		Kind: "state_change", DeliveryID: "same-agent-reconnect-delivery", TurnID: "same-agent-reconnect-turn", Data: map[string]any{"change": "turn_completed", "status": "completed"},
	}), Meta: map[string]any{"type": "session_event"}})
	wire := e.readEnvUntil(target, 3*time.Second, func(env model.Envelope) bool {
		return strings.Contains(env.Body, "SAME_AGENT_RECONNECT_CONTROL") && metaString(env.Meta, "type") == "delivery"
	})
	if wire == nil {
		t.Fatal("same stable AgentID reconnect did not complete and route its partial turn")
	}
	delivery, err := e.hub.Repo.(*store.SQLite).GetSessionDelivery(e.ctx, metaString(wire.Meta, "delivery_id"))
	if err != nil || delivery == nil || delivery.SourceAgentID != original.ID {
		t.Fatalf("reconnected route identity=%+v err=%v want=%s", delivery, err, original.ID)
	}
}
