package store

import (
	"context"
	"errors"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

var (
	ErrDeliveryACKIdentity   = errors.New("delivery ACK protocol, mode or generation mismatch")
	ErrDeliveryACKTransition = errors.New("delivery ACK lacks a valid lifecycle predecessor")
)

// BindSessionDeliveryACK freezes the protocol on first dispatch. Connection
// replacement never relabels an existing row, including a historical v1 row.
func (s *SQLite) BindSessionDeliveryACK(ctx context.Context, id, keyID, session string, protocol int, mode string) (*model.SessionDelivery, error) {
	if id == "" || keyID == "" || session == "" || (protocol != 1 && protocol != 2) || (protocol == 2 && mode != "driver") || (mode != "driver" && mode != "desktop" && mode != "legacy") {
		return nil, ErrDeliveryACKIdentity
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	d, err := scanSessionDelivery(tx.QueryRowContext(ctx, sessionDeliverySelect+` WHERE id=? AND key_id=? AND session_name=?`, id, keyID, session))
	if err != nil || d == nil {
		return nil, ErrDeliveryACKIdentity
	}
	if d.AckProtocol == 0 {
		if d.State != "sent" && d.State != "queued" {
			return nil, ErrDeliveryACKTransition
		}
		// A previously attempted, untagged delivery belongs to legacy semantics.
		if d.Attempts > 1 {
			protocol, mode = 1, "legacy"
		}
		if _, err := tx.ExecContext(ctx, `UPDATE session_delivery SET ack_protocol=?,processing_mode=?,ack_generation=1 WHERE id=? AND ack_protocol IS NULL`, protocol, mode, id); err != nil {
			return nil, err
		}
		d.AckProtocol, d.ProcessingMode, d.AckGeneration = protocol, mode, 1
	}
	if d.AckGeneration < 1 || d.ProcessingMode == "" {
		return nil, ErrDeliveryACKIdentity
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return d, nil
}

// ApplySessionDeliveryACK commits a phase before the Hub confirms it. Replayed
// observations preserve original helper times and cannot overwrite a turn.
func (s *SQLite) ApplySessionDeliveryACK(ctx context.Context, a model.SessionDeliveryACK, now time.Time) (*model.SessionDelivery, bool, error) {
	if a.Protocol != 2 || a.ProcessingMode != "driver" || a.Generation < 1 || a.OccurredAt.IsZero() {
		return nil, false, ErrDeliveryACKIdentity
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()
	d, err := scanSessionDelivery(tx.QueryRowContext(ctx, sessionDeliverySelect+` WHERE id=?`, a.DeliveryID))
	if err != nil {
		return nil, false, err
	}
	if d == nil || d.KeyID != a.KeyID || d.SessionName != a.SessionName || d.AckProtocol != a.Protocol || d.ProcessingMode != a.ProcessingMode || d.AckGeneration != a.Generation {
		return nil, false, ErrDeliveryACKIdentity
	}
	replayedFailureReason := a.FailureReason
	if replayedFailureReason == "" {
		replayedFailureReason = "session_unavailable"
	}
	if d.State == "withdrawing" || d.State == "withdrawn" {
		// Only the nonce/current-connection withdraw ACK may settle this intent.
		// Late lifecycle frames cannot requeue a helper-cancelled row or rewrite
		// the terminal withdrawn fact.
		return nil, false, ErrDeliveryACKTransition
	}
	if d.State == "cancelled" || d.State == "legacy_received" || (d.State == "dead" && !(a.Phase == "failed" && d.LastError == replayedFailureReason)) {
		return nil, false, ErrDeliveryACKTransition
	}
	changed := false
	stamp := now.UTC().Format(time.RFC3339Nano)
	actual := a.OccurredAt.UTC().Format(time.RFC3339Nano)
	switch a.Phase {
	case "queued":
		if a.TurnID != "" || a.TurnOutcome != "" {
			return nil, false, ErrDeliveryACKIdentity
		}
		if d.State == "sent" || d.State == "queued" {
			if _, err := tx.ExecContext(ctx, `UPDATE session_delivery SET state='delivered',delivered_at=COALESCE(delivered_at,?),lease_until=NULL,last_error='',updated_at=? WHERE id=?`, stamp, stamp, d.ID); err != nil {
				return nil, false, err
			}
			changed = true
		} else if d.DeliveredAt == nil {
			return nil, false, ErrDeliveryACKTransition
		}
	case "injected":
		if a.TurnID == "" || a.TurnOutcome != "" || d.DeliveredAt == nil {
			return nil, false, ErrDeliveryACKTransition
		}
		if d.InjectedAt != nil {
			if d.TurnID != a.TurnID || !d.InjectedAt.Equal(a.OccurredAt) {
				return nil, false, ErrDeliveryACKIdentity
			}
		} else {
			if d.State != "delivered" && d.State != "admission_unknown" {
				return nil, false, ErrDeliveryACKTransition
			}
			if _, err := tx.ExecContext(ctx, `UPDATE session_delivery SET state='injected',injected_at=?,turn_id=?,last_error='',failed_count=0,lease_until=NULL,updated_at=? WHERE id=?`, actual, a.TurnID, stamp, d.ID); err != nil {
				return nil, false, err
			}
			changed = true
		}
	case "processed":
		if d.InjectedAt == nil || a.TurnID == "" || d.TurnID != a.TurnID || a.OccurredAt.Before(*d.InjectedAt) || (a.TurnOutcome != "completed" && a.TurnOutcome != "interrupted" && a.TurnOutcome != "failed") {
			return nil, false, ErrDeliveryACKTransition
		}
		if d.State == "processed" {
			if d.TurnOutcome != a.TurnOutcome || d.ProcessedAt == nil || !d.ProcessedAt.Equal(a.OccurredAt) {
				return nil, false, ErrDeliveryACKIdentity
			}
		} else {
			if d.State != "injected" {
				return nil, false, ErrDeliveryACKTransition
			}
			if _, err := tx.ExecContext(ctx, `UPDATE session_delivery SET state='processed',processed_at=?,turn_outcome=?,lease_until=NULL,last_error='',failed_count=0,updated_at=? WHERE id=?`, actual, a.TurnOutcome, stamp, d.ID); err != nil {
				return nil, false, err
			}
			changed = true
		}
	case "admission_unknown":
		if a.TurnID != "" || a.TurnOutcome != "" || d.DeliveredAt == nil {
			return nil, false, ErrDeliveryACKTransition
		}
		if d.State == "delivered" {
			if _, err := tx.ExecContext(ctx, `UPDATE session_delivery SET state='admission_unknown',last_error='model_admission_unknown',lease_until=NULL,updated_at=? WHERE id=?`, stamp, d.ID); err != nil {
				return nil, false, err
			}
			changed = true
		} else if d.State == "injected" && d.LastError != "turn_terminal_unknown" {
			// Transport watchdogs cannot erase a proven admission or invent a
			// model terminal. Keep the stage and expose only the uncertainty.
			if _, err := tx.ExecContext(ctx, `UPDATE session_delivery SET last_error='turn_terminal_unknown',updated_at=? WHERE id=?`, stamp, d.ID); err != nil {
				return nil, false, err
			}
			changed = true
		} else if d.State != "admission_unknown" && d.InjectedAt == nil {
			return nil, false, ErrDeliveryACKTransition
		}
	case "failed":
		// This is a positively rejected dispatch, never a failed model turn.
		// A turn failure must follow injected and use processed/outcome=failed.
		if d.InjectedAt != nil || a.TurnID != "" || a.TurnOutcome != "" || a.Retryable {
			return nil, false, ErrDeliveryACKTransition
		}
		reason := a.FailureReason
		if reason == "" { // Historical/internal callers predate explicit failure reason.
			reason = "session_unavailable"
		}
		if reason != "session_unavailable" && reason != "queue_full" {
			return nil, false, ErrDeliveryACKTransition
		}
		if reason == "session_unavailable" && d.DeliveredAt == nil {
			return nil, false, ErrDeliveryACKTransition
		}

		if reason == "queue_full" && d.State == "queued" && d.LastError == "queue_full" && d.DeliveredAt == nil && d.InjectedAt == nil {
			// A duplicate pressure receipt cannot renew the persisted retry deadline.
			break
		}
		if reason == "queue_full" && d.State != "dead" && d.State != "sent" && d.State != "delivered" {
			return nil, false, ErrDeliveryACKTransition
		}
		// queue_full is a claim that the helper rejected this delivery before
		// persisting it. Once the Hub has a durable delivery receipt, that claim
		// cannot terminate the delivery. A replay of the already committed
		// queue_full terminal remains idempotent below.
		if reason == "queue_full" && d.State != "dead" && (d.State == "delivered" || d.DeliveredAt != nil || d.InjectedAt != nil) {
			return nil, false, ErrDeliveryACKTransition
		}

		if reason == "queue_full" && d.State == "sent" {
			next := now.Add(model.SessionDeliveryPressureBackoff).UTC().Format(time.RFC3339Nano)
			if _, err := tx.ExecContext(ctx, `UPDATE session_delivery SET state='queued',last_error='queue_full',lease_until=NULL,next_attempt_at=?,updated_at=? WHERE id=?`, next, stamp, d.ID); err != nil {
				return nil, false, err
			}
			changed = true
			break
		}
		if d.State == "sent" || d.State == "delivered" {
			if _, err := tx.ExecContext(ctx, `UPDATE session_delivery SET state='dead',last_error=?,lease_until=NULL,updated_at=? WHERE id=?`, reason, stamp, d.ID); err != nil {
				return nil, false, err
			}
			if reason == "queue_full" {
				dead, err := scanSessionDelivery(tx.QueryRowContext(ctx, sessionDeliverySelect+` WHERE id=?`, d.ID))
				if err != nil {
					return nil, false, err
				}
				if _, err := enqueueDeliveryFailureNoticeTx(ctx, tx, *dead, reason, now); err != nil {
					return nil, false, err
				}
			} else if reason == "session_unavailable" {
				dead, err := scanSessionDelivery(tx.QueryRowContext(ctx, sessionDeliverySelect+` WHERE id=?`, d.ID))
				if err != nil {
					return nil, false, err
				}
				if _, err := enqueueHubFailureNoticeTx(ctx, tx, *dead, reason, now); err != nil {
					return nil, false, err
				}
			}
			changed = true
		} else if d.State != "dead" || d.LastError != reason {
			return nil, false, ErrDeliveryACKTransition
		}
	default:
		return nil, false, ErrDeliveryACKTransition
	}
	result, err := scanSessionDelivery(tx.QueryRowContext(ctx, sessionDeliverySelect+` WHERE id=?`, d.ID))
	if err != nil {
		return nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return result, changed, nil
}
