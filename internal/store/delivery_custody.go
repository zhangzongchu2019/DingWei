package store

import (
	"context"
	"errors"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// ListUnreceivedSessionDeliveries supplies a bounded keyset page to the Hub's
// custody worker. No envelope/body is loaded during the scan. Legacy rows
// without an immutable target cannot be guessed into the current identity.
func (s *SQLite) ListUnreceivedSessionDeliveries(ctx context.Context, after string, limit int) ([]model.SessionDelivery, error) {
	if limit < 1 || limit > 100 {
		return nil, errors.New("invalid custody page limit")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,key_id,session_name,COALESCE(source_agent_id,''),COALESCE(target_agent_id,''),source_type
 FROM session_delivery WHERE id>? AND target_agent_id IS NOT NULL AND target_agent_id<>''
 AND state IN ('queued','sent','capability_pending') AND delivered_at IS NULL AND injected_at IS NULL AND processed_at IS NULL AND archived_at IS NULL
 ORDER BY id LIMIT ?`, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.SessionDelivery
	for rows.Next() {
		var d model.SessionDelivery
		if err := rows.Scan(&d.ID, &d.KeyID, &d.SessionName, &d.SourceAgentID, &d.TargetAgentID, &d.SourceType); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// TerminateUnreceivedSessionDelivery is the narrow CAS for a verified permanent
// identity/permission failure. It races safely with the real queued ACK: once
// the helper owns the row, a stale scan cannot erase that lifecycle evidence.
func (s *SQLite) TerminateUnreceivedSessionDelivery(ctx context.Context, expected model.SessionDelivery, reason string, now time.Time) (*model.SessionDelivery, bool, error) {
	if expected.ID == "" || expected.TargetAgentID == "" || (reason != "outbound_permission_denied" && reason != "sub_agent_not_found" && reason != "sub_agent_generation_mismatch") {
		return nil, false, errors.New("invalid custody terminal evidence")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()
	d, err := scanSessionDelivery(tx.QueryRowContext(ctx, sessionDeliverySelect+` WHERE id=?`, expected.ID))
	if err != nil {
		return nil, false, err
	}
	if d == nil {
		return nil, false, nil
	}
	if d.KeyID != expected.KeyID || d.SessionName != expected.SessionName || d.SourceAgentID != expected.SourceAgentID || d.TargetAgentID != expected.TargetAgentID || d.DeliveredAt != nil || d.InjectedAt != nil || d.ProcessedAt != nil || (d.State != "queued" && d.State != "sent" && d.State != "capability_pending") {
		return d, false, nil
	}
	stamp := now.UTC().Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx, `UPDATE session_delivery SET state='dead',last_error=?,lease_until=NULL,updated_at=? WHERE id=?`, reason, stamp, d.ID); err != nil {
		return nil, false, err
	}
	d.State = "dead"
	d.LastError = reason
	if _, err := enqueueDeliveryFailureNoticeTx(ctx, tx, *d, reason, now); err != nil {
		return nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return d, true, nil
}
