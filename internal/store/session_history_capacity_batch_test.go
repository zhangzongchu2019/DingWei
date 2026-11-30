package store

import (
	"context"
	"testing"
	"time"
)

func TestHistoryCapacityBatchDoesNotCrossKnownFailure(t *testing.T) {
	h := newHistoryTest(t)
	ctx := context.Background()
	var gen string
	for _, id := range []string{"a", "b", "c"} {
		c, e := h.Append(ctx, "owner", "agent", "work", id, "state_change", []byte(`{"kind":"state_change"}`), time.UnixMilli(1700000000000))
		if e != nil {
			t.Fatal(e)
		}
		gen = c.Generation
	}
	if _, e := h.db.Exec(`INSERT INTO session_history_gap(gap_id,owner_key,agent_key_id,session_name,generation,after_seq,started_at_ms,reason,lost_event_count) VALUES('true-failure','owner','agent','work',?,1,1700000000000,'persist_error',1)`, gen); e != nil {
		t.Fatal(e)
	}
	tx, e := h.db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	raw, e := tx.QueryContext(ctx, `SELECT owner_key,agent_key_id,session_name,generation,seq,record_bytes,received_at_ms FROM session_history_event ORDER BY seq`)
	if e != nil {
		t.Fatal(e)
	}
	rows, e := scanHistoryRows(raw)
	if e != nil {
		t.Fatal(e)
	}
	if e = deleteHistoryRows(ctx, tx, rows, "agent_capacity"); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	var n, lost int
	if e = h.db.QueryRow(`SELECT count(*),sum(lost_event_count) FROM session_history_gap WHERE reason='agent_capacity'`).Scan(&n, &lost); e != nil {
		t.Fatal(e)
	}
	if n != 2 || lost != 3 {
		t.Fatalf("HCG_BATCH_CAPACITY_CROSSED_PERSIST_ERROR rows=%d lost=%d", n, lost)
	}
	var failures, events, retained int64
	if e = h.db.QueryRow(`SELECT count(*) FROM session_history_gap WHERE reason='persist_error' AND lost_event_count=1`).Scan(&failures); e != nil {
		t.Fatal(e)
	}
	if e = h.db.QueryRow(`SELECT count(*) FROM session_history_event`).Scan(&events); e != nil {
		t.Fatal(e)
	}
	if e = h.db.QueryRow(`SELECT retained_bytes FROM session_history_runtime_state`).Scan(&retained); e != nil {
		t.Fatal(e)
	}
	if failures != 1 || events != 0 || retained != 0 {
		t.Fatalf("HCG_BATCH_FAILURE_COUNT_AND_QUOTA failures=%d events=%d retained=%d", failures, events, retained)
	}
}
