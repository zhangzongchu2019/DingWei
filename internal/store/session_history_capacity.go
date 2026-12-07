package store

import (
	"context"
	"database/sql"
	"errors"
	"math"
)

type capacityHistoryGap struct {
	id                                  string
	after, before, started, ended, lost int64
}

// Only the direct neighbors of this newly evicted span are touched. Existing
// historical runs are not scanned or compacted as an implicit data migration.
func mergeCapacityHistoryGapTx(ctx context.Context, tx *sql.Tx, k historyKey, generation string, first, last, started, ended, lost int64) error {
	if first < 1 || last < first || last == math.MaxInt64 || lost < 1 {
		return errors.New("invalid capacity history span")
	}
	current := capacityHistoryGap{after: first - 1, before: last + 1, started: started, ended: ended, lost: lost}
	if current.started > current.ended {
		current.started, current.ended = current.ended, current.started
	}
	// A true failed append has no sequence of its own. Its after_seq marks a
	// boundary between retained sequence numbers and must remain a merge barrier.
	boundaryClear := func(after int64) (bool, error) {
		var blocked int
		e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM session_history_gap WHERE owner_key=? AND agent_key_id=? AND session_name=? AND generation=? AND after_seq=? AND reason<>'agent_capacity')`, k.owner, k.agent, k.session, generation, after).Scan(&blocked)
		return blocked == 0, e
	}
	read := func(left bool) (capacityHistoryGap, bool, error) {
		var out capacityHistoryGap
		var before, end sql.NullInt64
		query := `SELECT gap_id,after_seq,before_seq,started_at_ms,ended_at_ms,lost_event_count FROM session_history_gap WHERE owner_key=? AND agent_key_id=? AND session_name=? AND generation=? AND reason='agent_capacity' AND after_seq=? LIMIT 1`
		point := current.before - 1
		if left {
			query = `SELECT gap_id,after_seq,before_seq,started_at_ms,ended_at_ms,lost_event_count FROM session_history_gap WHERE owner_key=? AND agent_key_id=? AND session_name=? AND generation=? AND reason='agent_capacity' AND after_seq<? ORDER BY after_seq DESC LIMIT 1`
			point = current.after
		}
		e := tx.QueryRowContext(ctx, query, k.owner, k.agent, k.session, generation, point).Scan(&out.id, &out.after, &before, &out.started, &end, &out.lost)
		if errors.Is(e, sql.ErrNoRows) {
			return out, false, nil
		}
		if e != nil {
			return out, false, e
		}
		if !before.Valid || !end.Valid || out.lost < 1 || out.after < 0 || before.Int64 <= out.after+1 {
			return out, false, nil
		}
		out.before, out.ended = before.Int64, end.Int64
		if left && out.before != current.after+1 {
			return out, false, nil
		}
		clear, e := boundaryClear(point)
		return out, clear, e
	}
	left, hasLeft, e := read(true)
	if e != nil {
		return e
	}
	right, hasRight, e := read(false)
	if e != nil {
		return e
	}
	join := func(other capacityHistoryGap) error {
		if current.lost > math.MaxInt64-other.lost {
			return errors.New("capacity history count overflow")
		}
		current.lost += other.lost
		if other.after < current.after {
			current.after = other.after
		}
		if other.before > current.before {
			current.before = other.before
		}
		if other.started < current.started {
			current.started = other.started
		}
		if other.ended > current.ended {
			current.ended = other.ended
		}
		return nil
	}
	if hasLeft {
		current.id = left.id
		if e = join(left); e != nil {
			return e
		}
	}
	if hasRight {
		if current.id == "" {
			current.id = right.id
		}
		if e = join(right); e != nil {
			return e
		}
	}
	if current.id == "" {
		_, e = tx.ExecContext(ctx, `INSERT INTO session_history_gap(gap_id,owner_key,agent_key_id,session_name,generation,after_seq,before_seq,started_at_ms,ended_at_ms,reason,lost_event_count) VALUES(?,?,?,?,?,?,?,?,?,'agent_capacity',?)`, randomHistoryID(), k.owner, k.agent, k.session, generation, current.after, current.before, current.started, current.ended, current.lost)
		return e
	}
	result, e := tx.ExecContext(ctx, `UPDATE session_history_gap SET after_seq=?,before_seq=?,started_at_ms=?,ended_at_ms=?,lost_event_count=? WHERE gap_id=? AND owner_key=? AND agent_key_id=? AND session_name=? AND generation=? AND reason='agent_capacity'`, current.after, current.before, current.started, current.ended, current.lost, current.id, k.owner, k.agent, k.session, generation)
	if e != nil {
		return e
	}
	n, e := result.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return errors.New("capacity history neighbor changed")
	}
	if hasLeft && hasRight && left.id != right.id {
		result, e = tx.ExecContext(ctx, `DELETE FROM session_history_gap WHERE gap_id=? AND owner_key=? AND agent_key_id=? AND session_name=? AND generation=? AND reason='agent_capacity'`, right.id, k.owner, k.agent, k.session, generation)
		if e != nil {
			return e
		}
		n, e = result.RowsAffected()
		if e != nil {
			return e
		}
		if n != 1 {
			return errors.New("capacity history neighbor changed")
		}
	}
	return nil
}

// Failed appends do not consume a sequence number. Split a newly evicted batch
// at their after_seq points, not only at joins to previously stored capacity rows.
func capacityHistoryBatchBreaksTx(ctx context.Context, tx *sql.Tx, k historyKey, generation string, first, last int64) (map[int64]bool, error) {
	if first >= last {
		return nil, nil
	}
	rows, e := tx.QueryContext(ctx, `SELECT after_seq FROM session_history_gap WHERE owner_key=? AND agent_key_id=? AND session_name=? AND generation=? AND after_seq>=? AND after_seq<? AND reason<>'agent_capacity'`, k.owner, k.agent, k.session, generation, first, last)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	result := map[int64]bool{}
	for rows.Next() {
		var after int64
		if e = rows.Scan(&after); e != nil {
			return nil, e
		}
		result[after] = true
	}
	return result, rows.Err()
}
