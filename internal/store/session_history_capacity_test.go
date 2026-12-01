package store

import (
	"context"
	"testing"
	"time"
)

func capacitySpan(t *testing.T, h *SessionHistory, k historyKey, generation string, first, last int64) {
	t.Helper()
	ctx := context.Background()
	tx, e := h.db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if e = mergeCapacityHistoryGapTx(ctx, tx, k, generation, first, last, first*100, last*100, last-first+1); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
}
func TestHistoryCapacityBridgeKeepsIDAndCountsWithoutBackfill(t *testing.T) {
	h := newHistoryTest(t)
	k := historyKey{"owner", "agent", "work"}
	ctx := context.Background()
	capacitySpan(t, h, k, "g", 1, 1)
	var firstID string
	if e := h.db.QueryRow(`SELECT gap_id FROM session_history_gap`).Scan(&firstID); e != nil {
		t.Fatal(e)
	}
	capacitySpan(t, h, k, "g", 3, 3)
	capacitySpan(t, h, k, "g", 2, 2)
	var rows, after, before, lost int64
	var id string
	if e := h.db.QueryRow(`SELECT count(*),gap_id,after_seq,before_seq,lost_event_count FROM session_history_gap`).Scan(&rows, &id, &after, &before, &lost); e != nil {
		t.Fatal(e)
	}
	if rows != 1 || id != firstID || after != 0 || before != 4 || lost != 3 {
		t.Fatalf("HCG_BRIDGE_ID_RANGE_COUNT rows=%d id_stable=%t after=%d before=%d lost=%d", rows, id == firstID, after, before, lost)
	}
	// Old adjacent rows remain an explicit offline-compaction decision. A new
	// tail eviction updates only the closest old row, not the whole old prefix.
	if _, e := h.db.ExecContext(ctx, `DELETE FROM session_history_gap`); e != nil {
		t.Fatal(e)
	}
	for _, r := range []struct {
		id            string
		after, before int64
	}{{"old-1", 0, 2}, {"old-2", 1, 3}} {
		if _, e := h.db.ExecContext(ctx, `INSERT INTO session_history_gap VALUES(?,?,?,?,?,?,?,?,?,?,?)`, r.id, k.owner, k.agent, k.session, "g", r.after, r.before, 100, 200, "agent_capacity", 1); e != nil {
			t.Fatal(e)
		}
	}
	capacitySpan(t, h, k, "g", 3, 3)
	if e := h.db.QueryRow(`SELECT count(*) FROM session_history_gap`).Scan(&rows); e != nil || rows != 2 {
		t.Fatalf("HCG_NO_IMPLICIT_OLD_BACKFILL rows=%d err=%v", rows, e)
	}
}
func TestHistoryCapacityDoesNotCrossFailuresIdentityGenerationOrRetainedSequence(t *testing.T) {
	h := newHistoryTest(t)
	k := historyKey{"owner", "agent", "work"}
	ctx := context.Background()
	capacitySpan(t, h, k, "g", 1, 1)
	if _, e := h.db.ExecContext(ctx, `INSERT INTO session_history_gap(gap_id,owner_key,agent_key_id,session_name,generation,after_seq,started_at_ms,reason,lost_event_count) VALUES('true-failure','owner','agent','work','g',1,150,'persist_error',7)`); e != nil {
		t.Fatal(e)
	}
	capacitySpan(t, h, k, "g", 2, 2)
	capacitySpan(t, h, k, "g", 4, 4)
	for _, other := range []struct {
		k historyKey
		g string
	}{{historyKey{"owner-other", "agent", "work"}, "g"}, {historyKey{"owner", "other-agent", "work"}, "g"}, {historyKey{"owner", "agent", "other-work"}, "g"}, {k, "other-generation"}} {
		capacitySpan(t, h, other.k, other.g, 3, 3)
	}
	var count, failures, lost int
	if e := h.db.QueryRow(`SELECT count(*) FROM session_history_gap WHERE reason='agent_capacity'`).Scan(&count); e != nil {
		t.Fatal(e)
	}
	if e := h.db.QueryRow(`SELECT count(*),sum(lost_event_count) FROM session_history_gap WHERE reason='persist_error'`).Scan(&failures, &lost); e != nil {
		t.Fatal(e)
	}
	if count != 7 || failures != 1 || lost != 7 {
		t.Fatalf("HCG_SCOPE_FAILURE_RETAINED_BOUNDARIES capacity=%d failures=%d lost=%d", count, failures, lost)
	}
}
func TestHistoryCapacityMetadataFailureRollsBackDeletionAndQuota(t *testing.T) {
	h := newHistoryTest(t)
	ctx := context.Background()
	for _, id := range []string{"a", "b", "c"} {
		if _, e := h.Append(ctx, "owner", "agent", "work", id, "assistant_text", []byte(`{"kind":"assistant_text","text":"fixture"}`), time.Now()); e != nil {
			t.Fatal(e)
		}
	}
	evict := func(seq int64) error {
		tx, e := h.db.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		defer tx.Rollback()
		raw, e := tx.QueryContext(ctx, `SELECT owner_key,agent_key_id,session_name,generation,seq,record_bytes,received_at_ms FROM session_history_event WHERE seq=?`, seq)
		if e != nil {
			return e
		}
		rows, e := scanHistoryRows(raw)
		if e != nil {
			return e
		}
		if e = deleteHistoryRows(ctx, tx, rows, "agent_capacity"); e != nil {
			return e
		}
		return tx.Commit()
	}
	if e := evict(1); e != nil {
		t.Fatal(e)
	}
	var quotaBefore int64
	if e := h.db.QueryRow(`SELECT retained_bytes FROM session_history_runtime_state`).Scan(&quotaBefore); e != nil {
		t.Fatal(e)
	}
	if _, e := h.db.Exec(`CREATE TRIGGER capacity_merge_fail BEFORE UPDATE ON session_history_gap BEGIN SELECT RAISE(FAIL,'synthetic capacity merge failure'); END`); e != nil {
		t.Fatal(e)
	}
	if e := evict(2); e == nil {
		t.Fatal("HCG_ATOMIC_METADATA_FAILURE_IGNORED")
	}
	var rows, lost, quotaAfter int64
	if e := h.db.QueryRow(`SELECT count(*) FROM session_history_event WHERE seq=2`).Scan(&rows); e != nil {
		t.Fatal(e)
	}
	if e := h.db.QueryRow(`SELECT lost_event_count FROM session_history_gap`).Scan(&lost); e != nil {
		t.Fatal(e)
	}
	if e := h.db.QueryRow(`SELECT retained_bytes FROM session_history_runtime_state`).Scan(&quotaAfter); e != nil {
		t.Fatal(e)
	}
	if rows != 1 || lost != 1 || quotaAfter != quotaBefore {
		t.Fatalf("HCG_ATOMIC_METADATA_ROLLBACK rows=%d lost=%d quota=%d before=%d", rows, lost, quotaAfter, quotaBefore)
	}
}

func TestHistoryCapacityPageStableIDAndOnlyRelevantBoundary(t *testing.T) {
	h := newHistoryTest(t)
	ctx := context.Background()
	var generation string
	for i := int64(1); i <= 105; i++ {
		c, e := h.Append(ctx, "owner", "agent", "work", string(rune(1000+i)), "state_change", []byte(`{"kind":"state_change"}`), time.Now())
		if e != nil {
			t.Fatal(e)
		}
		generation = c.Generation
	}
	capacitySpan(t, h, historyKey{"owner", "agent", "work"}, generation, 1, 1)
	// Fixture the deleted first event consistently with the marker; this test is
	// about pagination bounds, independent from the real 64MB test above.
	if _, e := h.db.Exec(`DELETE FROM session_history_event WHERE seq=1`); e != nil {
		t.Fatal(e)
	}
	first, e := h.Page(ctx, "owner", "agent", "work", generation, nil)
	if e != nil || len(first.Gaps) != 0 {
		t.Fatalf("HCG_CAPACITY_ONLY_AT_PAGE_BOUNDARY gaps=%+v err=%v", first.Gaps, e)
	}
	before := int64(6)
	last, e := h.Page(ctx, "owner", "agent", "work", generation, &before)
	if e != nil || len(last.Gaps) != 1 || last.Gaps[0].ID == "" {
		t.Fatalf("HCG_STABLE_GAP_ID gaps=%+v err=%v", last.Gaps, e)
	}
	var original string
	if e = h.db.QueryRow(`SELECT gap_id FROM session_history_gap`).Scan(&original); e != nil || original != last.Gaps[0].ID {
		t.Fatal("gap ID changed during read", e)
	}
}
