package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// SessionDeliveryQueuePosition reports the one-based position among rows that
// ClaimSessionDelivery can currently dispatch for the same target. A nil
// position means that the row is not currently dispatchable (terminal, backed
// off, or behind an active send), or that its queue identity no longer matches.
// The read-only WAL pool keeps this observation off the business connection.
func (s *SQLite) SessionDeliveryQueuePosition(ctx context.Context, id, keyID, sessionName, principalID string, now time.Time) (*int64, error) {
	if s.backlogReadDSN == "" {
		return nil, errors.New("delivery queue position requires an available file-backed store")
	}
	access, err := repo.NewAccessCtx(keyID, principalID)
	if err != nil {
		return nil, err
	}
	reader, err := repo.OpenSQLite(ctx, s.backlogReadDSN, repo.MaxOpenConns(1))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	nowText := now.UTC().Format(time.RFC3339Nano)
	row, err := reader.QueryRow(ctx, access, `WITH eligible AS (
 SELECT d.id,d.created_at,d.attempts,d.state,
 CASE WHEN d.state='queued' AND d.attempts=0 THEN 0 ELSE 1 END AS queue_class
 FROM session_delivery d
 WHERE d.key_id=? AND d.session_name=? AND d.state IN ('queued','sent','delivered')
 AND (d.state<>'delivered' OR COALESCE(d.ack_protocol,0)<>2) AND d.next_attempt_at<=?
 AND NOT EXISTS (SELECT 1 FROM session_delivery active
  WHERE active.key_id=d.key_id AND active.session_name=d.session_name
  AND active.state IN ('sent','delivered')
  AND (active.state<>'delivered' OR COALESCE(active.ack_protocol,0)<>2)
  AND active.next_attempt_at>?)
), target AS (SELECT * FROM eligible WHERE id=?)
SELECT (SELECT COUNT(e.id) FROM eligible e WHERE
 e.queue_class<t.queue_class OR
 (e.queue_class=t.queue_class AND (e.created_at<t.created_at OR
 (e.created_at=t.created_at AND e.id<t.id))))+1 FROM target t`,
		keyID, sessionName, nowText, nowText, id)
	if err != nil {
		return nil, err
	}
	var position int64
	if err := row.Scan(&position); errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &position, nil
}
