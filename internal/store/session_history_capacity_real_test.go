package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestHistoryCapacity120WritesCoalesceUnderOriginalQuota(t *testing.T) {
	if SessionHistoryAgentMaxBytes != 64_000_000 {
		t.Fatal("HCG_QUOTA_CHANGED")
	}
	h := newHistoryTest(t)
	ctx := context.Background()
	now := time.Now().UTC()
	raw, e := json.Marshal(map[string]any{"kind": "state_change", "data": map[string]any{"change": "synthetic_tick", "padding": strings.Repeat("x", 600_000)}})
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 120; i++ {
		if _, e = h.Append(ctx, "owner", "agent", "work", fmt.Sprintf("capacity-%d", i), "state_change", raw, now.Add(time.Duration(i)*time.Millisecond)); e != nil {
			t.Fatalf("HCG_APPEND_FAILURE %d %v", i, e)
		}
	}
	var gaps, lost, remaining, retained int64
	if e = h.db.QueryRowContext(ctx, `SELECT count(*),sum(lost_event_count) FROM session_history_gap WHERE reason='agent_capacity'`).Scan(&gaps, &lost); e != nil {
		t.Fatal(e)
	}
	if e = h.db.QueryRowContext(ctx, `SELECT count(*) FROM session_history_event`).Scan(&remaining); e != nil {
		t.Fatal(e)
	}
	if e = h.db.QueryRowContext(ctx, `SELECT retained_bytes FROM session_history_runtime_state WHERE singleton=1`).Scan(&retained); e != nil {
		t.Fatal(e)
	}
	if gaps != 1 || lost != 14 || remaining != 106 || retained > SessionHistoryAgentMaxBytes {
		t.Fatalf("HCG_CONTINUOUS_CAPACITY_GAPS rows=%d lost=%d remaining=%d retained=%d", gaps, lost, remaining, retained)
	}
	t.Logf("HCG_REAL_QUOTA append_success=120 append_failure=0 gaps=%d lost=%d retained_events=%d retained_bytes=%d quota=%d", gaps, lost, remaining, retained, SessionHistoryAgentMaxBytes)
}
