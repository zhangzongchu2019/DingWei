package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var ErrSessionDeliveryUnknownSnapshotTooLarge = errors.New("unknown delivery snapshot exceeds seat row limit")

// SessionDeliveryUnknownRead is a single read transaction's complete,
// body-free view of one seat's unarchived unknown delivery set.
type SessionDeliveryUnknownRead struct {
	Total       int
	ByState     map[string]int
	Unparseable int
	Rows        []SessionDeliveryUnknownReadRow
}

type SessionDeliveryUnknownReadRow struct {
	ID              string
	SourceMessageID string
	State           string
	CreatedAt       string
	UpdatedAt       string
	AckProtocol     int
	ProcessingMode  string
	AckGeneration   int
	InjectedAt      string
	TurnID          string
	TurnOutcome     string
	SourceAgentID   string
	TargetAgentID   string
	LastError       string
	LeaseUntil      string
	ProcessedAt     string
	RetryDerivative bool
	CreatedTime     time.Time
	TimeValid       bool
}

// ReadSessionDeliveryUnknownSnapshot materializes count and metadata using a
// single read-only transaction. It never selects envelope_json and rejects a
// seat whose exact unarchived three-state count exceeds maxRows.
func (s *SQLite) ReadSessionDeliveryUnknownSnapshot(ctx context.Context, keyID, sessionName string, maxRows int) (*SessionDeliveryUnknownRead, error) {
	if keyID == "" || sessionName == "" || maxRows < 1 {
		return nil, fmt.Errorf("invalid unknown delivery snapshot scope")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	out := &SessionDeliveryUnknownRead{ByState: map[string]int{"admission_unknown": 0, "injected": 0, "delivered": 0}}
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM session_delivery WHERE key_id=? AND session_name=?
		AND archived_at IS NULL AND state IN ('admission_unknown','injected','delivered')`, keyID, sessionName).Scan(&out.Total); err != nil {
		return nil, err
	}
	if out.Total > maxRows {
		return out, ErrSessionDeliveryUnknownSnapshotTooLarge
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,COALESCE(source_message_id,''),state,created_at,updated_at,
		COALESCE(ack_protocol,0),COALESCE(processing_mode,''),COALESCE(ack_generation,0),COALESCE(injected_at,''),
		COALESCE(turn_id,''),COALESCE(turn_outcome,''),COALESCE(source_agent_id,''),COALESCE(target_agent_id,''),
		COALESCE(last_error,''),COALESCE(lease_until,''),COALESCE(processed_at,''),
		(CASE WHEN EXISTS(SELECT 1 FROM unknown_delivery_retry_link l WHERE l.retry_delivery_id=session_delivery.id)
			OR COALESCE(NULLIF(json_extract(CASE WHEN json_valid(envelope_json) THEN envelope_json ELSE '{}' END,'$.meta.r52_retry_of'),''),'')<>''
			THEN 1 ELSE 0 END)
		FROM session_delivery WHERE key_id=? AND session_name=? AND archived_at IS NULL
		AND state IN ('admission_unknown','injected','delivered')`, keyID, sessionName)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var item SessionDeliveryUnknownReadRow
		if err := rows.Scan(&item.ID, &item.SourceMessageID, &item.State, &item.CreatedAt, &item.UpdatedAt,
			&item.AckProtocol, &item.ProcessingMode, &item.AckGeneration, &item.InjectedAt,
			&item.TurnID, &item.TurnOutcome, &item.SourceAgentID, &item.TargetAgentID, &item.LastError, &item.LeaseUntil, &item.ProcessedAt,
			&item.RetryDerivative); err != nil {
			rows.Close()
			return nil, err
		}
		item.CreatedTime, err = time.Parse(time.RFC3339Nano, item.CreatedAt)
		item.TimeValid = err == nil
		if !item.TimeValid {
			out.Unparseable++
		}
		out.ByState[item.State]++
		out.Rows = append(out.Rows, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(out.Rows) != out.Total {
		return nil, fmt.Errorf("unknown delivery snapshot count changed inside read transaction")
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}
