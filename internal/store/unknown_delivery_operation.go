package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

var ErrUnknownDeliveryOperationConflict = errors.New("unknown delivery operation conflict")

// IsUnknownDeliveryRetryDerivative returns true if a delivery is recorded as
// a retry child or carries the retry-origin marker. Both witnesses are kept:
// relation rows survive envelope rewrites, while the marker covers historical
// or externally-created retry deliveries without a relation row.
func (s *SQLite) IsUnknownDeliveryRetryDerivative(ctx context.Context, deliveryID string) (bool, error) {
	if deliveryID == "" {
		return false, errors.New("delivery id is required")
	}
	var envelope string
	var linked int
	if err := s.db.QueryRowContext(ctx, `SELECT envelope_json,EXISTS(SELECT 1 FROM unknown_delivery_retry_link WHERE retry_delivery_id=session_delivery.id)
		FROM session_delivery WHERE id=?`, deliveryID).Scan(&envelope, &linked); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	var source struct {
		Meta map[string]json.RawMessage `json:"meta"`
	}
	if json.Unmarshal([]byte(envelope), &source) != nil {
		return linked != 0, nil
	}
	var parent string
	_ = json.Unmarshal(source.Meta["r52_retry_of"], &parent)
	return linked != 0 || parent != "", nil
}

type UnknownDeliveryOperationSelection struct {
	DeliveryID      string `json:"delivery_id"`
	State           string `json:"state"`
	UpdatedAt       string `json:"updated_at"`
	SourceAgentID   string `json:"source_agent_id"`
	TargetAgentID   string `json:"target_agent_id"`
	AckProtocol     int    `json:"ack_protocol"`
	ProcessingMode  string `json:"processing_mode"`
	AckGeneration   int    `json:"ack_generation"`
	LastError       string `json:"last_error"`
	LeaseUntil      string `json:"lease_until"`
	ProcessedAt     string `json:"processed_at"`
	SnapshotCutoff  string `json:"snapshot_cutoff"`
	RetryDeliveryID string `json:"retry_delivery_id,omitempty"`
}

type UnknownDeliveryOperationPreview struct {
	OperationID             string
	ActorID                 string
	ConsoleSessionID        string
	KeyID                   string
	SessionName             string
	AgentID                 string
	Action                  string
	RequestSHA256           string
	Selection               []UnknownDeliveryOperationSelection
	SnapshotSHA256          string
	ConfirmationTokenSHA256 string
	ExpiresAt               time.Time
	CreatedAt               time.Time
}

type UnknownDeliveryOperationResult struct {
	OperationID string   `json:"operation_id"`
	Action      string   `json:"action"`
	DeliveryIDs []string `json:"delivery_ids"`
	RetryIDs    []string `json:"retry_ids,omitempty"`
	Outcome     string   `json:"outcome"`
}

func (s *SQLite) GetUnknownDeliveryOperation(ctx context.Context, operationID, actorID string) (UnknownDeliveryOperationPreview, string, string, error) {
	var p UnknownDeliveryOperationPreview
	var selectionJSON, expires, created, result string
	var state string
	err := s.db.QueryRowContext(ctx, `SELECT operation_id,actor_id,console_session_id,key_id,session_name,agent_id,action,request_sha256,
		selection_json,snapshot_sha256,confirmation_token_sha256,expires_at,state,created_at,result_json
		FROM unknown_delivery_operation WHERE operation_id=? AND actor_id=?`, operationID, actorID).Scan(
		&p.OperationID, &p.ActorID, &p.ConsoleSessionID, &p.KeyID, &p.SessionName, &p.AgentID, &p.Action, &p.RequestSHA256,
		&selectionJSON, &p.SnapshotSHA256, &p.ConfirmationTokenSHA256, &expires, &state, &created, &result)
	if err != nil {
		return p, "", "", err
	}
	p.ExpiresAt, _ = time.Parse(time.RFC3339Nano, expires)
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	if err := json.Unmarshal([]byte(selectionJSON), &p.Selection); err != nil {
		return p, "", "", err
	}
	return p, state, result, nil
}

// CreateUnknownDeliveryOperation stores an immutable, short-lived confirmation
// preview. The client cannot widen the selected ID list at commit time.
func (s *SQLite) CreateUnknownDeliveryOperation(ctx context.Context, p UnknownDeliveryOperationPreview) error {
	if p.OperationID == "" || p.ActorID == "" || p.ConsoleSessionID == "" || p.KeyID == "" || p.SessionName == "" || p.AgentID == "" ||
		(p.Action != "archive" && p.Action != "retry") || len(p.Selection) == 0 || len(p.Selection) > 100 ||
		p.RequestSHA256 == "" || p.SnapshotSHA256 == "" || p.ConfirmationTokenSHA256 == "" || p.ExpiresAt.IsZero() || p.CreatedAt.IsZero() {
		return errors.New("invalid unknown delivery preview")
	}
	selectionRows := append([]UnknownDeliveryOperationSelection(nil), p.Selection...)
	defaultCutoff := p.CreatedAt.UTC().Format(time.RFC3339Nano)
	for i := range selectionRows {
		if selectionRows[i].SnapshotCutoff == "" {
			selectionRows[i].SnapshotCutoff = defaultCutoff
		}
	}
	selection, err := json.Marshal(selectionRows)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO unknown_delivery_operation
		(operation_id,actor_id,console_session_id,key_id,session_name,agent_id,action,request_sha256,selection_json,snapshot_sha256,confirmation_token_sha256,expires_at,state,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,'previewed',?)`, p.OperationID, p.ActorID, p.ConsoleSessionID, p.KeyID, p.SessionName, p.AgentID,
		p.Action, p.RequestSHA256, string(selection), p.SnapshotSHA256, p.ConfirmationTokenSHA256,
		p.ExpiresAt.UTC().Format(time.RFC3339Nano), p.CreatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

// CommitUnknownDeliveryOperation atomically records all user disposition
// writes. For retry, retryRows are inserted as durable queued rows in the same
// transaction as the original terminal state, relation, operation result and
// audit. No network operation is performed here.
func (s *SQLite) CommitUnknownDeliveryOperation(ctx context.Context, operationID, actorID, confirmationTokenSHA256, requestSHA256 string, retryRows map[string]model.SessionDelivery, now time.Time) (UnknownDeliveryOperationResult, error) {
	var zero UnknownDeliveryOperationResult
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return zero, err
	}
	defer tx.Rollback()
	var p UnknownDeliveryOperationPreview
	var selectionJSON, state, expires, created, resultJSON string
	err = tx.QueryRowContext(ctx, `SELECT actor_id,console_session_id,key_id,session_name,agent_id,action,request_sha256,selection_json,snapshot_sha256,
		confirmation_token_sha256,expires_at,state,created_at,result_json
		FROM unknown_delivery_operation WHERE operation_id=?`, operationID).Scan(
		&p.ActorID, &p.ConsoleSessionID, &p.KeyID, &p.SessionName, &p.AgentID, &p.Action, &p.RequestSHA256, &selectionJSON,
		&p.SnapshotSHA256, &p.ConfirmationTokenSHA256, &expires, &state, &created, &resultJSON)
	if err != nil {
		if err == sql.ErrNoRows {
			return zero, ErrUnknownDeliveryOperationConflict
		}
		return zero, err
	}
	p.OperationID = operationID
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	if p.ActorID != actorID || p.ConfirmationTokenSHA256 != confirmationTokenSHA256 || p.RequestSHA256 != requestSHA256 {
		return zero, ErrUnknownDeliveryOperationConflict
	}
	nowText := now.UTC().Format(time.RFC3339Nano)
	var authorized int
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(
		SELECT 1 FROM console_session s
		JOIN console_principal p ON p.id=s.principal_id
		JOIN console_agent a ON a.id=? AND a.owner_principal=s.principal_id
		JOIN console_agent_grant g ON g.principal_id=s.principal_id AND g.agent_id=a.id AND g.permission='interact'
		WHERE s.id=? AND s.principal_id=? AND s.revoked_at IS NULL AND s.expires_at>?
		AND p.active=1 AND a.active=1 AND a.key_id=? AND a.session_name=? AND g.active=1)`,
		p.AgentID, p.ConsoleSessionID, p.ActorID, nowText, p.KeyID, p.SessionName).Scan(&authorized); err != nil || authorized != 1 {
		return zero, ErrUnknownDeliveryOperationConflict
	}
	if state == "committed" {
		if err := json.Unmarshal([]byte(resultJSON), &zero); err != nil {
			return zero, err
		}
		return zero, tx.Commit()
	}
	if state != "previewed" {
		return zero, ErrUnknownDeliveryOperationConflict
	}
	p.ExpiresAt, err = time.Parse(time.RFC3339Nano, expires)
	if err != nil || !now.Before(p.ExpiresAt) {
		return zero, ErrUnknownDeliveryOperationConflict
	}
	if err := json.Unmarshal([]byte(selectionJSON), &p.Selection); err != nil || len(p.Selection) == 0 || len(p.Selection) > 100 {
		return zero, ErrUnknownDeliveryOperationConflict
	}
	if (p.Action == "archive" && len(retryRows) != 0) || (p.Action == "retry" && len(retryRows) != len(p.Selection)) {
		return zero, ErrUnknownDeliveryOperationConflict
	}
	result := UnknownDeliveryOperationResult{OperationID: operationID, Action: p.Action, Outcome: "committed"}
	for _, item := range p.Selection {
		cutoff, cutoffErr := time.Parse(time.RFC3339Nano, item.SnapshotCutoff)
		if cutoffErr != nil || cutoff.After(p.CreatedAt) {
			return zero, ErrUnknownDeliveryOperationConflict
		}
		cutoffText := cutoff.UTC().Format(time.RFC3339Nano)
		var state, updated, sourceAgent, targetAgent, lastError, envelopeJSON string
		var archived sql.NullString
		var lease, processed sql.NullString
		var ack, generation int
		var mode string
		err := tx.QueryRowContext(ctx, `SELECT state,updated_at,COALESCE(source_agent_id,''),COALESCE(target_agent_id,''),archived_at,lease_until,processed_at,envelope_json,
			COALESCE(ack_protocol,0),COALESCE(processing_mode,''),COALESCE(ack_generation,0),COALESCE(last_error,'')
			FROM session_delivery WHERE id=? AND key_id=? AND session_name=?`, item.DeliveryID, p.KeyID, p.SessionName).
			Scan(&state, &updated, &sourceAgent, &targetAgent, &archived, &lease, &processed, &envelopeJSON, &ack, &mode, &generation, &lastError)
		leaseText, processedText := "", ""
		if lease.Valid {
			leaseText = lease.String
		}
		if processed.Valid {
			processedText = processed.String
		}
		if err != nil || state != item.State || updated != item.UpdatedAt || sourceAgent != item.SourceAgentID || targetAgent != item.TargetAgentID ||
			ack != item.AckProtocol || mode != item.ProcessingMode || generation != item.AckGeneration || lastError != item.LastError || leaseText != item.LeaseUntil || processedText != item.ProcessedAt || archived.Valid {
			return zero, ErrUnknownDeliveryOperationConflict
		}
		if targetAgent != "" && targetAgent != p.AgentID || p.Action == "retry" && targetAgent != p.AgentID {
			return zero, ErrUnknownDeliveryOperationConflict
		}
		if state != "admission_unknown" && state != "injected" && state != "delivered" {
			return zero, ErrUnknownDeliveryOperationConflict
		}
		if lease.Valid {
			until, parseErr := time.Parse(time.RFC3339Nano, lease.String)
			if parseErr != nil || now.Before(until) {
				return zero, ErrUnknownDeliveryOperationConflict
			}
		}
		if p.Action == "retry" {
			var alreadyDerived int
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM unknown_delivery_retry_link WHERE retry_delivery_id=?)`, item.DeliveryID).Scan(&alreadyDerived); err != nil {
				return zero, err
			}
			var sourceEnvelope struct {
				Meta map[string]json.RawMessage `json:"meta"`
			}
			if json.Unmarshal([]byte(envelopeJSON), &sourceEnvelope) != nil {
				return zero, ErrUnknownDeliveryOperationConflict
			}
			var retryParent string
			_ = json.Unmarshal(sourceEnvelope.Meta["r52_retry_of"], &retryParent)
			if alreadyDerived != 0 || retryParent != "" {
				return zero, ErrUnknownDeliveryOperationConflict
			}
			row, ok := retryRows[item.DeliveryID]
			if !ok || item.RetryDeliveryID == "" || row.ID != item.RetryDeliveryID || row.ID == item.DeliveryID ||
				item.TargetAgentID == "" || item.TargetAgentID != p.AgentID {
				return zero, ErrUnknownDeliveryOperationConflict
			}
			if state != "admission_unknown" || lastError != "model_admission_unknown" || ack != 2 || mode != "driver" {
				return zero, ErrUnknownDeliveryOperationConflict
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO session_delivery
				(id,key_id,session_name,envelope_json,source_message_id,source_type,provenance,state,attempts,next_attempt_at,last_error,created_at,updated_at,source_agent_id,target_agent_id)
				VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, row.ID, row.KeyID, row.SessionName, row.Envelope, row.SourceMessageID,
				row.SourceType, nullString(row.Provenance), "queued", 0, nowText, "", nowText, nowText, row.SourceAgentID, row.TargetAgentID); err != nil {
				var oldKey, oldSession, oldEnvelope, oldSourceMessage, oldSourceType, oldProvenance, oldSourceAgent, oldTargetAgent string
				lookupErr := tx.QueryRowContext(ctx, `SELECT key_id,session_name,envelope_json,COALESCE(source_message_id,''),source_type,COALESCE(provenance,''),COALESCE(source_agent_id,''),COALESCE(target_agent_id,'') FROM session_delivery WHERE id=?`, row.ID).
					Scan(&oldKey, &oldSession, &oldEnvelope, &oldSourceMessage, &oldSourceType, &oldProvenance, &oldSourceAgent, &oldTargetAgent)
				if lookupErr != nil || oldKey != row.KeyID || oldSession != row.SessionName || oldEnvelope != row.Envelope || oldSourceMessage != row.SourceMessageID || oldSourceType != row.SourceType || oldProvenance != row.Provenance || oldSourceAgent != row.SourceAgentID || oldTargetAgent != row.TargetAgentID {
					return zero, ErrUnknownDeliveryOperationConflict
				}
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO unknown_delivery_retry_link(original_delivery_id,retry_delivery_id,operation_id,actor_id,created_at) VALUES(?,?,?,?,?)`, item.DeliveryID, row.ID, operationID, actorID, nowText); err != nil {
				return zero, err
			}
			result.RetryIDs = append(result.RetryIDs, row.ID)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE session_delivery SET state='dead',last_error=?,lease_until=NULL,updated_at=?,
			archived_at=?,archived_from=state,archive_cutoff=?,archive_batch=?,archive_operator=?
			WHERE id=? AND key_id=? AND session_name=? AND state=? AND updated_at=? AND archived_at IS NULL`,
			map[bool]string{true: "reissued_by_user", false: "archived_by_user"}[p.Action == "retry"], nowText, nowText, cutoffText,
			operationID, actorID, item.DeliveryID, p.KeyID, p.SessionName, state, updated); err != nil {
			return zero, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO unknown_delivery_operation_audit
			(audit_id,operation_id,actor_id,key_id,session_name,action,original_delivery_id,retry_delivery_id,outcome,created_at)
			VALUES(?,?,?,?,?,?,?,?,?,?)`, newID(), operationID, actorID, p.KeyID, p.SessionName, p.Action,
			item.DeliveryID, item.RetryDeliveryID, "committed", nowText); err != nil {
			return zero, err
		}
		result.DeliveryIDs = append(result.DeliveryIDs, item.DeliveryID)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return zero, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE unknown_delivery_operation SET state='committed',result_json=?,committed_at=? WHERE operation_id=? AND actor_id=? AND state='previewed'`, string(encoded), nowText, operationID, actorID)
	if err != nil {
		return zero, err
	}
	changed, err := res.RowsAffected()
	if err != nil || changed != 1 {
		return zero, fmt.Errorf("%w: operation state changed", ErrUnknownDeliveryOperationConflict)
	}
	if err := tx.Commit(); err != nil {
		return zero, err
	}
	return result, nil
}
