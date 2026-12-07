package m8

import (
	"testing"
	"time"
)

func TestN6B6RejectedTupleStaysSealed(t *testing.T) {
	p := testAMRProcessor()
	send := func(agent, delivery, turn, kind, text string) {
		p.ingestWithSourceAgentID("key", "source", agent, amrEventJSON(t, amrSessionEvent{
			DeliveryID: delivery,
			TurnID:     turn,
			Kind:       kind,
			Text:       text,
			Data:       map[string]any{"change": "turn_completed", "status": "completed"},
		}))
	}
	old := amrTurnKey{KeyID: "key", Session: "source", DeliveryID: "old-delivery", TurnID: "old-turn"}
	send("A", "old-delivery", "old-turn", "assistant_text", "@target original body")
	send("B", "old-delivery", "old-turn", "assistant_text", "@target replacement body")
	if p.turns[old] != nil || p.completed[old] == (time.Time{}) || p.stats.partialTurnIdentityRejected != 1 {
		t.Fatal("mismatch did not discard and seal exactly the old key")
	}

	// Neither the original principal's completion nor B's later event may reopen the rejected tuple.
	send("A", "old-delivery", "old-turn", "state_change", "")
	send("B", "old-delivery", "old-turn", "assistant_text", "@target must stay sealed")
	if len(p.queue) != 0 || p.turns[old] != nil {
		t.Fatal("sealed key reopened for later identity or original continuation")
	}

	// A changed TurnID or DeliveryID is a new tuple and remains routable for B.
	send("B", "old-delivery", "new-turn", "assistant_text", "@target fresh B one")
	send("B", "old-delivery", "new-turn", "state_change", "")
	send("B", "new-delivery", "old-turn", "assistant_text", "@target fresh B two")
	send("B", "new-delivery", "old-turn", "state_change", "")
	if len(p.queue) != 2 {
		t.Fatalf("fresh keys blocked: queued=%d", len(p.queue))
	}
	for i := 0; i < 2; i++ {
		job := <-p.queue
		if job.sourceAgentID != "B" {
			t.Fatalf("fresh job identity=%q", job.sourceAgentID)
		}
	}

	// A same-identity continuation remains valid.
	send("C", "same-delivery", "same-turn", "assistant_text", "@target same identity")
	send("C", "same-delivery", "same-turn", "state_change", "")
	if len(p.queue) != 1 {
		t.Fatal("same identity continuation blocked")
	}
	job := <-p.queue
	if job.sourceAgentID != "C" {
		t.Fatal("same identity lost")
	}
	if p.stats.opened != uint64(len(p.turns))+p.stats.queued+p.stats.closed+p.stats.incomplete+p.stats.failed {
		t.Fatal("amr accounting invariant broken")
	}
}
