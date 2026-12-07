package m8

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

// 真凭据 WS 入站和 ACK；不手工给 delivery 填 SourceAgentID。
func TestReviewN6AMRTurnPinsIdentityBeforeTerminalACK(t *testing.T) {
	for _, beforeTerminal := range []bool{true, false} {
		name := "after_notice_before_projection"
		if beforeTerminal {
			name = "after_enqueue_before_terminal"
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
			source, _, _ := e.dial(cred, "version=0.3.0&tool=codex")
			t.Cleanup(func() { target.CloseNow(); source.CloseNow() })
			reader(source)
			key := AgentKeyID("zzc")
			waitSessionOnline(t, e.hub, key, "kimi")
			e.sendEnv(target, model.Envelope{ID: "review-caps", To: "workpulse#enrolled", Meta: map[string]any{"type": "session_capabilities", "delivery_ack_v1": true, "delivery_ack_v2": true, "processing_mode": "driver"}})
			waitFor(t, time.Second, "driver ACK capability", func() bool {
				e.hub.mu.Lock()
				c := e.hub.sessionClients[key]["agentalpha167"]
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
			// 仅因果对照：把事件接收时已认证的原连接带过后台边界，不按同名现端点重查。
			if os.Getenv("REVIEW_AMR_KEEP_ORIGINAL_CLIENT") == "1" {
				e.hub.mu.Lock()
				originalClient := e.hub.sessionClients[key]["kimi"]
				e.hub.mu.Unlock()
				originalRoute := e.hub.amr.routeEnvelope
				e.hub.amr.routeEnvelope = func(ctx context.Context, env model.Envelope) error {
					return originalRoute(context.WithValue(ctx, subAgentClientKey{}, originalClient), env)
				}
			}
			for i, event := range []amrSessionEvent{
				{Kind: "assistant_text", Text: "@agentalpha167.zzc REVIEW_AMR_PRIVATE", Cursor: "c1", DeliveryID: "review-real-seed", TurnID: "review-real-turn"},
				{Kind: "state_change", Cursor: "c2", DeliveryID: "review-real-seed", TurnID: "review-real-turn", Data: map[string]any{"change": "turn_completed", "status": "completed"}},
			} {
				e.sendEnv(source, model.Envelope{ID: []string{"review-event-1", "review-event-2"}[i], From: "kimi#enrolled", To: "workpulse#enrolled", Body: amrEventJSON(t, event), Meta: map[string]any{"type": "session_event"}})
			}
			wire := e.readEnvUntil(target, 3*time.Second, func(env model.Envelope) bool {
				return strings.Contains(env.Body, "REVIEW_AMR_PRIVATE") && metaString(env.Meta, "type") == "delivery"
			})
			if wire == nil {
				t.Fatal("real ingress did not produce reliable delivery")
			}
			id := metaString(wire.Meta, "delivery_id")
			db := e.hub.Repo.(*store.SQLite)
			d, err := db.GetSessionDelivery(e.ctx, id)
			if err != nil || d == nil {
				t.Fatalf("REVIEW_N6_ID_NOT_CAPTURED_AT_INGRESS: source=%s delivery=%+v err=%v", old.ID, d, err)
			}
			var replacementID string
			reenroll := func() {
				if _, err := e.svc.Revoke(e.ctx, "zzc", old.ID); err != nil {
					t.Fatal(err)
				}
				newCred, newID := e.enroll("review-replacement-source", "Kimi")
				if newID == old.ID {
					t.Fatal("fixture reused identity")
				}
				replacementID = newID
				conn, _, _ := e.dial(newCred, "version=0.3.0&tool=codex")
				t.Cleanup(func() { conn.CloseNow() })
				reader(conn)
				waitSessionOnline(t, e.hub, key, "kimi")
			}
			if beforeTerminal {
				reenroll()
			}
			for _, phase := range []string{"queued", "failed"} {
				meta := map[string]any{"type": "delivery_ack", "delivery_id": id, "ack_protocol": 2, "processing_mode": "driver", "ack_generation": metaInt(wire.Meta, "ack_generation"), "state": phase, "occurred_at": time.Now().UTC().Format(time.RFC3339Nano)}
				if phase == "failed" {
					meta["reason"], meta["retryable"] = "session_unavailable", false
				}
				e.sendEnv(target, model.Envelope{ID: "review-ack-" + phase, To: "workpulse#enrolled", Meta: meta})
				ack := e.readEnvUntil(target, 3*time.Second, func(env model.Envelope) bool {
					return metaString(env.Meta, "type") == "delivery_ack_confirm" && metaString(env.Meta, "state") == phase && metaString(env.Meta, "delivery_id") == id
				})
				if ack == nil {
					t.Fatal("no durable ACK confirmation for", phase)
				}
			}
			if !beforeTerminal {
				reenroll()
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
					t.Fatalf("REVIEW_N6_HISTORY_PRINCIPAL_MISMATCH: id=%s got=%d want=%d err=%v", test.id, count, test.count, err)
				}
			}
		})
	}
}
