package store

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

// SessionDeliveryWithdrawal is the durable, non-body intent needed to resume a
// sender withdrawal. ConnectionSeq fences late ACKs from replaced helpers.
type SessionDeliveryWithdrawal struct {
	DeliveryID    string
	KeyID         string
	SessionName   string
	Nonce         string
	FromState     string
	TargetAgentID string
	ConnectionSeq int
}

var errInvalidDeliveryWithdrawal = errors.New("invalid delivery withdrawal binding")

func validDeliveryWithdrawID(id string) bool {
	if len(id) != len("dw-dlv_")+32 || !strings.HasPrefix(id, "dw-dlv_") {
		return false
	}
	decoded, err := hex.DecodeString(strings.TrimPrefix(id, "dw-dlv_"))
	return err == nil && len(decoded) == 16
}

func validWithdrawalBinding(id, keyID, session, nonce, targetAgentID string, connectionSeq int) bool {
	decoded, err := hex.DecodeString(nonce)
	return id != "" && keyID != "" && session != "" && targetAgentID != "" && len(decoded) == 16 && err == nil && connectionSeq > 0
}

func scanDeliveryWithdrawal(row *sql.Row) (*SessionDeliveryWithdrawal, error) {
	var w SessionDeliveryWithdrawal
	var nonce, from, target sql.NullString
	var seq sql.NullInt64
	if err := row.Scan(&w.DeliveryID, &w.KeyID, &w.SessionName, &nonce, &from, &target, &seq); err != nil {
		return nil, err
	}
	w.Nonce, w.FromState, w.TargetAgentID, w.ConnectionSeq = nonce.String, from.String, target.String, int(seq.Int64)
	return &w, nil
}

const deliveryWithdrawalColumns = `id,key_id,session_name,withdraw_nonce,withdraw_from_state,withdraw_target_agent_id,withdraw_connection_seq`

// RequestSessionDeliveryWithdraw atomically wins against Claim. Queued rows are
// terminal immediately; already handed-off rows persist withdrawing first.
// The returned nonce is the original intent's nonce, not a caller replacement.
func (s *SQLite) RequestSessionDeliveryWithdraw(ctx context.Context, id, keyID, session, targetAgentID, nonce string, connectionSeq int, now time.Time) (*SessionDeliveryWithdrawal, string, error) {
	if !validWithdrawalBinding(id, keyID, session, nonce, targetAgentID, connectionSeq) {
		return nil, "unknown", errInvalidDeliveryWithdrawal
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, "unknown", err
	}
	defer tx.Rollback()
	var state, existingTarget string
	err = tx.QueryRowContext(ctx, `SELECT state,COALESCE(target_agent_id,'') FROM session_delivery WHERE id=? AND key_id=? AND session_name=?`, id, keyID, session).Scan(&state, &existingTarget)
	if err == sql.ErrNoRows {
		return nil, "not_withdrawable", nil
	}
	if err != nil {
		return nil, "unknown", err
	}
	stamp := now.UTC().Format(time.RFC3339Nano)
	result := "not_withdrawable"
	if existingTarget != "" && existingTarget != targetAgentID {
		return nil, result, nil
	}
	switch state {
	case "withdrawn":
		result = "already_withdrawn"
	case "withdrawing":
		result = "withdrawing"
	case "queued", "capability_pending":
		var changed sql.Result
		changed, err = tx.ExecContext(ctx, `UPDATE session_delivery SET state='withdrawn',last_error='withdrawn_by_sender',lease_until=NULL,updated_at=? WHERE id=? AND key_id=? AND session_name=? AND state=? AND injected_at IS NULL AND processed_at IS NULL`, stamp, id, keyID, session, state)
		if err == nil {
			var n int64
			n, err = changed.RowsAffected()
			if n == 1 {
				result = "withdrawn"
			} else if err == nil {
				result = "unknown"
			}
		}
	case "sent", "delivered":
		var changed sql.Result
		changed, err = tx.ExecContext(ctx, `UPDATE session_delivery SET state='withdrawing',withdraw_nonce=?,withdraw_from_state=state,withdraw_requested_at=?,withdraw_target_agent_id=?,withdraw_connection_seq=?,lease_until=NULL,updated_at=? WHERE id=? AND key_id=? AND session_name=? AND state=? AND injected_at IS NULL AND processed_at IS NULL`, nonce, stamp, targetAgentID, connectionSeq, stamp, id, keyID, session, state)
		if err == nil {
			var n int64
			n, err = changed.RowsAffected()
			if n == 1 {
				result = "withdrawing"
			} else if err == nil {
				result = "unknown"
			}
		}
	}
	if err != nil {
		return nil, "unknown", err
	}
	w, err := scanDeliveryWithdrawal(tx.QueryRowContext(ctx, `SELECT `+deliveryWithdrawalColumns+` FROM session_delivery WHERE id=? AND key_id=? AND session_name=?`, id, keyID, session))
	if err != nil {
		return nil, "unknown", err
	}
	if err = tx.Commit(); err != nil {
		return nil, "unknown", err
	}
	return w, result, nil
}

// ListSessionDeliveryWithdrawing resumes durable intent after reconnect. It is
// bounded and never loads envelopes or message bodies.
func (s *SQLite) ListSessionDeliveryWithdrawing(ctx context.Context, keyID, session, afterID string, limit int) ([]SessionDeliveryWithdrawal, error) {
	if keyID == "" || session == "" || (afterID != "" && !validDeliveryWithdrawID(afterID)) || limit < 1 || limit > 256 {
		return nil, errInvalidDeliveryWithdrawal
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+deliveryWithdrawalColumns+` FROM session_delivery WHERE key_id=? AND session_name=? AND state='withdrawing' AND id>? ORDER BY id LIMIT ?`, keyID, session, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SessionDeliveryWithdrawal
	for rows.Next() {
		var w SessionDeliveryWithdrawal
		var nonce, from, target sql.NullString
		var seq sql.NullInt64
		if err := rows.Scan(&w.DeliveryID, &w.KeyID, &w.SessionName, &nonce, &from, &target, &seq); err != nil {
			return nil, err
		}
		w.Nonce, w.FromState, w.TargetAgentID, w.ConnectionSeq = nonce.String, from.String, target.String, int(seq.Int64)
		out = append(out, w)
	}
	return out, rows.Err()
}

// BindSessionDeliveryWithdrawConnection advances the ACK fence before resend.
func (s *SQLite) BindSessionDeliveryWithdrawConnection(ctx context.Context, id, keyID, session, targetAgentID, nonce string, connectionSeq int) (bool, error) {
	if !validWithdrawalBinding(id, keyID, session, nonce, targetAgentID, connectionSeq) {
		return false, errInvalidDeliveryWithdrawal
	}
	result, err := s.db.ExecContext(ctx, `UPDATE session_delivery SET withdraw_connection_seq=? WHERE id=? AND key_id=? AND session_name=? AND state='withdrawing' AND withdraw_nonce=? AND withdraw_target_agent_id=? AND ?>=COALESCE(withdraw_connection_seq,0)`, connectionSeq, id, keyID, session, nonce, targetAgentID, connectionSeq)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// ConfirmSessionDeliveryWithdraw is committed only after the current target's
// helper has durably cancelled the still-unstarted inbox row.
func (s *SQLite) ConfirmSessionDeliveryWithdraw(ctx context.Context, id, keyID, session, targetAgentID, nonce string, connectionSeq int, now time.Time) (bool, error) {
	if !validWithdrawalBinding(id, keyID, session, nonce, targetAgentID, connectionSeq) {
		return false, errInvalidDeliveryWithdrawal
	}
	result, err := s.db.ExecContext(ctx, `UPDATE session_delivery SET state='withdrawn',last_error='withdrawn_by_sender',lease_until=NULL,updated_at=? WHERE id=? AND key_id=? AND session_name=? AND state='withdrawing' AND withdraw_nonce=? AND withdraw_target_agent_id=? AND withdraw_connection_seq=? AND injected_at IS NULL AND processed_at IS NULL`, now.UTC().Format(time.RFC3339Nano), id, keyID, session, nonce, targetAgentID, connectionSeq)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// AbortSessionDeliveryWithdraw records uncertainty instead of requeueing work
// when the current helper proves that dispatch may already have started.
func (s *SQLite) AbortSessionDeliveryWithdraw(ctx context.Context, id, keyID, session, targetAgentID, nonce string, connectionSeq int, now time.Time) (bool, error) {
	if !validWithdrawalBinding(id, keyID, session, nonce, targetAgentID, connectionSeq) {
		return false, errInvalidDeliveryWithdrawal
	}
	result, err := s.db.ExecContext(ctx, `UPDATE session_delivery SET state='admission_unknown',last_error='model_admission_unknown',withdraw_nonce=NULL,withdraw_from_state=NULL,withdraw_requested_at=NULL,withdraw_target_agent_id=NULL,withdraw_connection_seq=NULL,lease_until=NULL,updated_at=? WHERE id=? AND key_id=? AND session_name=? AND state='withdrawing' AND withdraw_nonce=? AND withdraw_target_agent_id=? AND withdraw_connection_seq=?`, now.UTC().Format(time.RFC3339Nano), id, keyID, session, nonce, targetAgentID, connectionSeq)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
