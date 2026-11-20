package store

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/subagent"
)

func TestN6RootSenderToChildTargetStillGetsNotice(t *testing.T) {
	for _, sourceChild := range []bool{false, true} {
		for _, targetChild := range []bool{false, true} {
			t.Run(fmt.Sprintf("source_child=%t/target_child=%t", sourceChild, targetChild), func(t *testing.T) {
				db, ctx := newTestSQLite(t)
				now := time.Now().UTC()
				route := &subagent.DeliveryRoute{}
				if sourceChild {
					if err := db.BeginSubAgentConnection(ctx, "source-root", 1); err != nil {
						t.Fatal(err)
					}
					if _, err := db.ReportSubAgentTree(ctx, "source-root", subTree()); err != nil {
						t.Fatal(err)
					}
					scope, err := db.ResolveSubAgent(ctx, "source-root", 1, []string{"aa"})
					if err != nil {
						t.Fatal(err)
					}
					scope.FullName = "aa.sender.user"
					route.From = scope
				}
				if targetChild {
					if err := db.BeginSubAgentConnection(ctx, "target-root", 1); err != nil {
						t.Fatal(err)
					}
					if _, err := db.ReportSubAgentTree(ctx, "target-root", subTree()); err != nil {
						t.Fatal(err)
					}
					scope, err := db.ResolveSubAgent(ctx, "target-root", 1, []string{"bb"})
					if err != nil {
						t.Fatal(err)
					}
					scope.FullName = "bb.target.user"
					route.To = scope
				}
				for _, name := range []string{"sender", "aa.sender.user"} {
					if err := db.UpsertSessionEndpoint(ctx, model.SessionEndpoint{KeyID: "source", SessionName: name, Active: false}); err != nil {
						t.Fatal(err)
					}
				}
				from, to := "sender#source", "target#target-key"
				if sourceChild {
					from = "aa.sender.user#source"
				}
				if targetChild {
					to = "bb.target.user#target-key"
				}
				raw, _ := json.Marshal(model.Envelope{ID: "n6-route-matrix", From: from, To: to, Body: "private"})
				sourceType := "session_inbound"
				if targetChild {
					// The legacy source type marks sub-agent traffic at either end;
					// it must not be treated as proof that From is a child.
					sourceType = "session_inbound/subagent/target"
				}
				d := model.SessionDelivery{ID: "n6-route-matrix", KeyID: "target-key", SessionName: "target", Envelope: string(raw), SourceType: sourceType, State: "sent", Attempts: 1, CreatedAt: now}
				if sourceChild || targetChild {
					d.SubRoute = route
				}
				if err := db.EnqueueSessionDelivery(ctx, d); err != nil {
					t.Fatal(err)
				}
				if _, err := db.BindSessionDeliveryACK(ctx, d.ID, d.KeyID, d.SessionName, 2, "driver"); err != nil {
					t.Fatal(err)
				}
				a := model.SessionDeliveryACK{DeliveryID: d.ID, KeyID: d.KeyID, SessionName: d.SessionName, Protocol: 2, ProcessingMode: "driver", Generation: 1, Phase: "queued", OccurredAt: now}
				mustApplyACK(t, db, ctx, a, now)
				a.Phase, a.FailureReason = "failed", "session_unavailable"
				mustApplyACK(t, db, ctx, a, now)
				var notices int
				if err := db.db.QueryRowContext(ctx, `SELECT count(*) FROM hub_failure_notice_outbox WHERE source_delivery_id=?`, d.ID).Scan(&notices); err != nil {
					t.Fatal(err)
				}
				if notices != 1 {
					t.Fatalf("N6_ORIGIN_TARGET_MATRIX: source_child=%t target_child=%t notices=%d want=1", sourceChild, targetChild, notices)
				}
				claimed, err := db.ClaimHubFailureNoticeViews(ctx, now.Add(time.Second), time.Second, 1)
				if err != nil || len(claimed) != 1 || claimed[0].SenderSession != "sender" {
					t.Fatalf("notice claim=%+v err=%v", claimed, err)
				}
				if sourceChild {
					var saved subagent.DeliveryRoute
					if err := json.Unmarshal([]byte(claimed[0].SenderRouteJSON), &saved); err != nil || saved.From == nil || saved.To != nil || saved.From.RootID != "source-root" {
						t.Fatalf("child source binding changed: %+v err=%v", saved, err)
					}
				} else if claimed[0].SenderRouteJSON != "" {
					t.Fatalf("target-only child scope was stored as source route: %s", claimed[0].SenderRouteJSON)
				}
			})
		}
	}
}
