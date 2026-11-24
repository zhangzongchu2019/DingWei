package store

import (
	"testing"
	"time"
)

func TestSessionDeliveryReconciliationReadModelIsSeatScopedAndBodyFree(t *testing.T) {
	db, ctx := newTestSQLite(t)
	stamp := time.Date(2026, 11, 24, 5, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	_, err := db.db.ExecContext(ctx, `INSERT INTO session_delivery
		(id,key_id,session_name,envelope_json,source_message_id,source_agent_id,source_type,state,attempts,next_attempt_at,created_at,updated_at,ack_protocol,processing_mode,ack_generation,injected_at,turn_id,turn_outcome)
		VALUES('recon-live','owner-a','seat-a','TOP_SECRET_BODY','source-a','agent-a','session_inbound','injected',0,?,?,?,2,'driver',1,?,'turn-a',NULL)`, stamp, stamp, stamp, stamp)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.db.ExecContext(ctx, `INSERT INTO session_delivery
		(id,key_id,session_name,envelope_json,source_message_id,source_type,state,attempts,next_attempt_at,created_at,updated_at,ack_protocol,processing_mode,ack_generation,injected_at,turn_id,turn_outcome,archived_at)
		VALUES('recon-archived','owner-a','seat-a','{}','source-archived','session_inbound','injected',0,?,?,?,2,'driver',1,?,'turn-archived',NULL,?)`, stamp, stamp, stamp, stamp, stamp)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.db.ExecContext(ctx, `INSERT INTO session_delivery
		(id,key_id,session_name,envelope_json,source_type,state,attempts,next_attempt_at,created_at,updated_at)
		VALUES('recon-other','owner-b','seat-b','{}','session_inbound','injected',0,?,?,?)`, stamp, stamp, stamp)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := db.ListSessionDeliveryReconciliation(ctx, "owner-a", "seat-a")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].DeliveryID != "recon-live" {
		t.Fatalf("rows=%+v", rows)
	}
	got := rows[0]
	if got.TurnID != "turn-a" || got.AdmittedAt == nil || got.LastProgressAt == nil {
		t.Fatalf("missing admitted progress: %+v", got)
	}
	if len(got.MissingEvidence) != 1 || got.MissingEvidence[0] != "terminal_turn_outcome" {
		t.Fatalf("missing=%v", got.MissingEvidence)
	}
	if got.SourceAgentID != "agent-a" || got.SourceMessageID != "source-a" {
		t.Fatalf("identity/provenance=%+v", got)
	}
}
