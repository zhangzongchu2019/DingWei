package m8

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/store"
)

func TestInboxProgressCompletionIsSameIDAndDisplayOnly(t *testing.T) {
	h, c, _ := diskEnv(t)
	a := "dw-dlv_" + strings.Repeat("a", 32)
	b := "dw-dlv_" + strings.Repeat("b", 32)
	raw, _ := json.Marshal(inboxLagSample{Available: true, Schema: "inbox-progress/v2", Instance: strings.Repeat("e", 32), Seq: 1, Unknown: 2, Deliveries: map[string]string{a: "unknown", b: "unknown"}})
	h.handleInboxLagControl(context.Background(), c, model.Envelope{Body: string(raw), Meta: map[string]any{"type": "inbox_progress_v1"}})
	ev := amrSessionEvent{Kind: "state_change", DeliveryID: a, Data: map[string]any{"change": "turn_completed"}}
	eventJSON, _ := json.Marshal(ev)
	h.finishCanonicalSessionEvent(c, string(eventJSON))
	h.finishCanonicalSessionEvent(c, string(eventJSON))
	got := h.inboxLagForClient(context.Background(), c)
	if got["status"] != "ok" || got["disk_not_admitted_count"] != int64(0) || got["dispatch_unknown_count"] != int64(1) || got["projection_seq"] != int64(1) {
		t.Fatal("HPC_SAME_ID_COMPLETION_ONCE", got)
	}
	if c.inboxLag.sample.Unknown != 2 || c.inboxLag.sample.Deliveries[a] != "unknown" {
		t.Fatal("HPC_COMPLETION_MUST_NOT_REWRITE_RECEIPT")
	}
	h.observeInboxCompletion(c, amrSessionEvent{Kind: "text", DeliveryID: b, Data: map[string]any{"change": "turn_completed"}})
	if c.inboxProjectionSeq != 1 {
		t.Fatal("HPC_ONLY_CANONICAL_COMPLETION")
	}
	replacement := &sessionClient{keyID: c.keyID, sessionName: c.sessionName, metricsAgentID: c.metricsAgentID}
	h.sessionClients[c.keyID][c.sessionName] = replacement
	h.observeInboxCompletion(c, amrSessionEvent{Kind: "state_change", DeliveryID: b, Data: map[string]any{"change": "turn_completed"}})
	if len(replacement.inboxCompleted) != 0 || len(c.inboxCompleted) != 1 {
		t.Fatal("HPC_RETIRED_CONNECTION_NO_FACTS")
	}
}

func TestInboxProgressTruncationAndLegacyRemainConservative(t *testing.T) {
	for _, schema := range []string{"inbox-progress/v1", "inbox-progress/v2"} {
		t.Run(schema, func(t *testing.T) {
			h, c, _ := diskEnv(t)
			id := "dw-dlv_" + strings.Repeat("a", 32)
			raw, _ := json.Marshal(inboxLagSample{Available: true, Schema: schema, Instance: strings.Repeat("e", 32), Seq: 1, Unknown: 300, Deliveries: map[string]string{id: "unknown"}})
			h.handleInboxLagControl(context.Background(), c, model.Envelope{Body: string(raw), Meta: map[string]any{"type": "inbox_progress_v1"}})
			h.observeInboxCompletion(c, amrSessionEvent{Kind: "state_change", DeliveryID: id, Data: map[string]any{"change": "turn_completed"}})
			got := h.inboxLagForClient(context.Background(), c)
			if schema == "inbox-progress/v2" {
				if got["status"] != "unknown" || got["dispatch_unknown_count"] != nil {
					t.Fatal("HPC_TRUNCATED_COHORT_NO_GUESSED_COUNT", got)
				}
			} else if got["dispatch_unknown_count"] != int64(300) {
				t.Fatal("HPC_V1_NO_UNPROVEN_SUBTRACTION", got)
			}
		})
	}
}

func TestInboxProgressCompletionBoundAndFreshness(t *testing.T) {
	h, c, _ := diskEnv(t)
	now := time.Now()
	h.NowFunc = func() time.Time { return now }
	activeID := fmt.Sprintf("dw-dlv_%032x", 0)
	activeRaw, _ := json.Marshal(inboxLagSample{Available: true, Schema: "inbox-progress/v2", Instance: strings.Repeat("e", 32), Seq: 1, Unknown: 1, Deliveries: map[string]string{activeID: "unknown"}})
	h.handleInboxLagControl(context.Background(), c, model.Envelope{Body: string(activeRaw), Meta: map[string]any{"type": "inbox_progress_v1"}})
	for i := 0; i < 4100; i++ {
		h.observeInboxCompletion(c, amrSessionEvent{Kind: "state_change", DeliveryID: fmt.Sprintf("dw-dlv_%032x", i), Data: map[string]any{"change": "turn_completed"}})
	}
	if len(c.inboxCompleted) != 4096 || len(c.inboxCompletedOrder) != 4096 {
		t.Fatal("HPC_COMPLETION_MEMORY_BOUND")
	}
	if got := h.inboxLagForClient(context.Background(), c); got["dispatch_unknown_count"] != int64(0) {
		t.Fatal("HPC_ACTIVE_COMPLETION_MUST_NOT_REAPPEAR_AFTER_CACHE_FLOOD", got)
	}
	now = now.Add(10 * time.Second)
	h.observeInboxCompletion(c, amrSessionEvent{Kind: "state_change", DeliveryID: fmt.Sprintf("dw-dlv_%032x", 5000), Data: map[string]any{"change": "turn_completed"}})
	if got := h.inboxLagForClient(context.Background(), c); got["status"] != "stale" {
		t.Fatal("HPC_COMPLETION_NEVER_RENEWS_SAMPLE", got)
	}
}

func TestInboxProgressAuthorizedHistoryMatchesSeatIdentity(t *testing.T) {
	h, c, _ := diskEnv(t)
	id := "dw-dlv_" + strings.Repeat("a", 32)
	raw, _ := json.Marshal(amrSessionEvent{Kind: "state_change", DeliveryID: id, Data: map[string]any{"change": "turn_completed"}})
	events := []store.SessionHistoryEvent{{Event: raw}}
	h.observeInboxHistory(c.keyID, "other-agent", c.sessionName, events)
	h.observeInboxHistory("other-owner", c.metricsAgentID, c.sessionName, events)
	h.observeInboxHistory(c.keyID, c.metricsAgentID, "other-session", events)
	if len(c.inboxCompleted) != 0 {
		t.Fatal("HPC_HISTORY_MUST_NOT_CROSS_SEATS")
	}
	h.observeInboxHistory(c.keyID, c.metricsAgentID, c.sessionName, events)
	if !c.inboxCompleted[id] || c.inboxProjectionSeq != 1 {
		t.Fatal("HPC_AUTHORIZED_HISTORY_REUSES_COMPLETION")
	}
	h.observeInboxHistory(c.keyID, c.metricsAgentID, c.sessionName, events)
	if c.inboxProjectionSeq != 1 {
		t.Fatal("HPC_HISTORY_DEDUP")
	}
}
