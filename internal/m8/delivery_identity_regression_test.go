package m8

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestReviewP2dRebuiltIdentityCannotReadNewState(t *testing.T) {
	h, target, _ := diskEnv(t)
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
		if err = h.Identity.JoinGroup(ctx, "zzc", group.Code, id); err != nil {
			t.Fatal(err)
		}
	}
	body, _ := json.Marshal(model.Envelope{From: sessionAddress(source.sessionName, source.keyID), Body: "review synthetic private body"})
	for i, tc := range []struct{ name, from, to string }{
		{"valid", sourceID, target.metricsAgentID},
		{"previous-source-same-address", "retired-source-agent-id", target.metricsAgentID},
		{"previous-target-same-address", sourceID, "retired-target-agent-id"},
		{"partial-provenance", sourceID, ""},
		{"legacy-no-provenance", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := "dw-dlv_" + strings.Repeat(string(rune('a'+i)), 32)
			if err := h.Repo.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: id, KeyID: target.keyID, SessionName: target.sessionName, Envelope: string(body), SourceMessageID: "review-source-" + tc.name, SourceType: "agent_route", SourceAgentID: tc.from, TargetAgentID: tc.to}); err != nil {
				t.Fatal(err)
			}
			got := h.deliveryStatusForSender(ctx, source, id, true)
			if tc.name == "valid" {
				if got["ok"] != true {
					t.Fatalf("P2D_VALID_ORIGINAL_SENDER_CONTROL %+v", got)
				}
				for _, field := range []string{"delivery_state", "queue_position", "terminal_reason", "withdrawn"} {
					if _, present := got[field]; !present {
						t.Fatalf("P2D_VALID_ORIGINAL_SENDER_FIELDS field=%s got=%+v", field, got)
					}
				}
				return
			}
			if tc.name == "legacy-no-provenance" {
				if got["ok"] != true {
					t.Fatalf("P2D_LEGACY_OBSERVATION_COMPATIBILITY %+v", got)
				}
				for _, field := range []string{"delivery_state", "queue_position", "terminal_reason", "withdrawn"} {
					if _, leaked := got[field]; leaked {
						t.Fatalf("P2D_LEGACY_NEW_STATE_MUST_NOT_LEAK field=%s got=%+v", field, got)
					}
				}
				return
			}
			if len(got) != 2 || got["ok"] != false || got["status"] != "denied" {
				t.Fatalf("P2D_REBUILT_IDENTITY_MUST_MATCH_UNKNOWN case=%s got=%+v", tc.name, got)
			}
			for _, field := range []string{"delivery_state", "queue_position", "terminal_reason", "withdrawn"} {
				if _, leaked := got[field]; leaked {
					t.Fatalf("P2D_REBUILT_IDENTITY_NEW_STATE_MUST_NOT_LEAK case=%s field=%s got=%+v", tc.name, field, got)
				}
			}
		})
	}
}
