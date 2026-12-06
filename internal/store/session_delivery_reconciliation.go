package store

import (
	"context"
	"time"
)

// SessionDeliveryReconciliationRow is a body-free read model for admitted
// deliveries. It deliberately contains only IDs, lifecycle timestamps and
// evidence fields; callers must not use it to infer that a task was executed.
type SessionDeliveryReconciliationRow struct {
	DeliveryID      string
	SourceMessageID string
	KeyID           string
	SessionName     string
	State           string
	SourceAgentID   string
	CreatedAt       *time.Time
	AdmittedAt      *time.Time
	LastProgressAt  *time.Time
	TurnID          string
	TurnOutcome     string
	AckProtocol     int
	ProcessingMode  string
	MissingEvidence []string
}

// ListSessionDeliveryReconciliation returns persisted admitted lifecycle
// evidence for exactly one already-authorized seat. It performs a read only
// query, excludes archived rows, and never selects envelope_json.
func (s *SQLite) ListSessionDeliveryReconciliation(ctx context.Context, keyID, sessionName string) ([]SessionDeliveryReconciliationRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,COALESCE(source_message_id,''),key_id,session_name,state,
		COALESCE(source_agent_id,''),created_at,updated_at,injected_at,COALESCE(turn_id,''),
		COALESCE(turn_outcome,''),COALESCE(ack_protocol,0),COALESCE(processing_mode,'')
		FROM session_delivery WHERE key_id=? AND session_name=? AND archived_at IS NULL
		AND (injected_at IS NOT NULL OR state='injected')
		ORDER BY updated_at ASC,id ASC`, keyID, sessionName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []SessionDeliveryReconciliationRow
	for rows.Next() {
		var item SessionDeliveryReconciliationRow
		var created, updated string
		var admitted *string
		var protocol int
		var mode string
		if err := rows.Scan(&item.DeliveryID, &item.SourceMessageID, &item.KeyID, &item.SessionName,
			&item.State, &item.SourceAgentID, &created, &updated, &admitted, &item.TurnID,
			&item.TurnOutcome, &protocol, &mode); err != nil {
			return nil, err
		}
		item.CreatedAt = parseDeliveryEvidenceTime(created)
		item.LastProgressAt = parseDeliveryEvidenceTime(updated)
		item.AckProtocol = protocol
		item.ProcessingMode = mode
		if admitted != nil {
			item.AdmittedAt = parseDeliveryEvidenceTime(*admitted)
		}
		if item.CreatedAt == nil {
			item.MissingEvidence = append(item.MissingEvidence, "created_at")
		}
		if item.LastProgressAt == nil {
			item.MissingEvidence = append(item.MissingEvidence, "updated_at")
		}
		if item.AdmittedAt == nil {
			item.MissingEvidence = append(item.MissingEvidence, "injected_at")
		}
		if protocol != 2 {
			item.MissingEvidence = append(item.MissingEvidence, "ack_protocol_v2")
		}
		if mode != "driver" {
			item.MissingEvidence = append(item.MissingEvidence, "driver_processing_mode")
		}
		if item.TurnID == "" {
			item.MissingEvidence = append(item.MissingEvidence, "turn_id")
		}
		if item.State == "injected" && item.TurnOutcome == "" {
			item.MissingEvidence = append(item.MissingEvidence, "terminal_turn_outcome")
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func parseDeliveryEvidenceTime(raw string) *time.Time {
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return nil
	}
	t = t.UTC()
	return &t
}
