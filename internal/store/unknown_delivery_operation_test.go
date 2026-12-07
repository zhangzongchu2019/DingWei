package store

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func seedUnknownOperationAuth(t *testing.T, db *SQLite, ctx context.Context, actor, sessionID, keyID, seat, agentID string, now time.Time) {
	t.Helper()
	if err := db.UpsertConsolePrincipal(ctx, model.ConsolePrincipal{ID: actor, Provider: "test", ProviderIssuer: "unknown-ops", ProviderSubject: actor, DisplayName: "unknown-ops-" + actor, Active: true}); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateConsoleSession(ctx, model.ConsoleSession{ID: sessionID, PrincipalID: actor, TokenHash: "hash-" + sessionID, ExpiresAt: now.Add(time.Hour)}, now); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertConsoleAgent(ctx, model.ConsoleAgent{ID: agentID, KeyID: keyID, SessionName: seat, OwnerPrincipal: actor, Active: true}); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertConsoleAgentGrant(ctx, model.ConsoleAgentGrant{PrincipalID: actor, AgentID: agentID, Permission: "interact", Active: true}); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownDeliveryOperationArchiveIsDurableAndIdempotent(t *testing.T) {
	db, ctx := archiveTestDB(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	seedUnknownOperationAuth(t, db, ctx, "principal-a", "session-a", "owner-a", "seat-a", "agent-a", now)
	stamp := now.Add(-time.Hour).Format(time.RFC3339Nano)
	if _, err := db.db.ExecContext(ctx, `INSERT INTO session_delivery
		(id,key_id,session_name,envelope_json,state,attempts,next_attempt_at,last_error,created_at,updated_at)
		VALUES('unknown-a','owner-a','seat-a','{}','delivered',0,?,?,?,?)`, stamp, "", stamp, stamp); err != nil {
		t.Fatal(err)
	}
	snapshotCutoff := now.Add(-30 * time.Minute).Format(time.RFC3339Nano)
	item := UnknownDeliveryOperationSelection{DeliveryID: "unknown-a", State: "delivered", UpdatedAt: stamp, SnapshotCutoff: snapshotCutoff}
	if err := db.CreateUnknownDeliveryOperation(ctx, UnknownDeliveryOperationPreview{
		OperationID: "op-archive", ActorID: "principal-a", ConsoleSessionID: "session-a", KeyID: "owner-a", SessionName: "seat-a", AgentID: "agent-a",
		Action: "archive", RequestSHA256: "request-sha", Selection: []UnknownDeliveryOperationSelection{item},
		SnapshotSHA256: "snapshot-sha", ConfirmationTokenSHA256: "ticket-sha", ExpiresAt: now.Add(time.Minute), CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := db.CommitUnknownDeliveryOperation(ctx, "op-archive", "principal-a", "ticket-sha", "request-sha", nil, now)
	if err != nil || got.Outcome != "committed" || len(got.DeliveryIDs) != 1 {
		t.Fatalf("result=%+v err=%v", got, err)
	}
	state, reason, marker := archiveRowState(t, db, ctx, "unknown-a")
	if state != "dead" || reason != "archived_by_user" || marker != "delivered|archived" {
		t.Fatalf("archive result state=%s reason=%s marker=%s", state, reason, marker)
	}
	var storedCutoff string
	if err := db.db.QueryRowContext(ctx, `SELECT archive_cutoff FROM session_delivery WHERE id='unknown-a'`).Scan(&storedCutoff); err != nil || storedCutoff != snapshotCutoff {
		t.Fatalf("archive cutoff=%s err=%v want snapshot cutoff %s", storedCutoff, err, snapshotCutoff)
	}
	snapshot, err := db.ReadSessionDeliveryUnknownSnapshot(ctx, "owner-a", "seat-a", 10)
	if err != nil || snapshot.Total != 0 {
		t.Fatalf("archived row still counted unknown: snapshot=%+v err=%v", snapshot, err)
	}
	replayed, err := db.CommitUnknownDeliveryOperation(ctx, "op-archive", "principal-a", "ticket-sha", "request-sha", nil, now.Add(2*time.Minute))
	if err != nil || replayed.OperationID != got.OperationID || len(replayed.DeliveryIDs) != 1 {
		t.Fatalf("idempotent result=%+v err=%v", replayed, err)
	}
	if _, err := db.db.ExecContext(ctx, `UPDATE console_session SET revoked_at=? WHERE id='session-a'`, now.Add(3*time.Minute).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.CommitUnknownDeliveryOperation(ctx, "op-archive", "principal-a", "ticket-sha", "request-sha", nil, now.Add(4*time.Minute)); !errors.Is(err, ErrUnknownDeliveryOperationConflict) {
		t.Fatalf("revoked-session replay error=%v, want conflict", err)
	}
	var audits int
	if err := db.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM unknown_delivery_operation_audit WHERE operation_id='op-archive'`).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("audits=%d err=%v", audits, err)
	}
}

func TestUnknownDeliveryOperationRejectsChainedRetryRoot(t *testing.T) {
	db, ctx := archiveTestDB(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	seedUnknownOperationAuth(t, db, ctx, "principal-a", "session-a", "owner-a", "seat-a", "agent-a", now)
	stamp := now.Add(-time.Hour).Format(time.RFC3339Nano)
	if _, err := db.db.ExecContext(ctx, `INSERT INTO session_delivery
		(id,key_id,session_name,envelope_json,state,attempts,next_attempt_at,last_error,created_at,updated_at,ack_protocol,processing_mode,source_agent_id,target_agent_id)
		VALUES('derivative-b','owner-a','seat-a','{"meta":{"r52_retry_of":"original-a"}}','admission_unknown',0,?,'model_admission_unknown',?,?,2,'driver','source-a','agent-a')`, stamp, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.ExecContext(ctx, `INSERT INTO unknown_delivery_retry_link(original_delivery_id,retry_delivery_id,operation_id,actor_id,created_at) VALUES('original-a','derivative-b','op-prior','principal-a',?)`, stamp); err != nil {
		t.Fatal(err)
	}
	item := UnknownDeliveryOperationSelection{DeliveryID: "derivative-b", State: "admission_unknown", UpdatedAt: stamp,
		SourceAgentID: "source-a", TargetAgentID: "agent-a", AckProtocol: 2, ProcessingMode: "driver", LastError: "model_admission_unknown", RetryDeliveryID: "retry-c"}
	if err := db.CreateUnknownDeliveryOperation(ctx, UnknownDeliveryOperationPreview{OperationID: "op-chain", ActorID: "principal-a", ConsoleSessionID: "session-a", KeyID: "owner-a", SessionName: "seat-a", AgentID: "agent-a", Action: "retry", RequestSHA256: "sha-chain", Selection: []UnknownDeliveryOperationSelection{item}, SnapshotSHA256: "snap-chain", ConfirmationTokenSHA256: "ticket-chain", ExpiresAt: now.Add(time.Minute), CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	retryC := model.SessionDelivery{ID: "retry-c", KeyID: "owner-a", SessionName: "seat-a", Envelope: `{"meta":{"r52_retry_of":"derivative-b"}}`, SourceMessageID: "source-a", SourceType: "session_inbound", SourceAgentID: "source-a", TargetAgentID: "agent-a"}
	if _, err := db.CommitUnknownDeliveryOperation(ctx, "op-chain", "principal-a", "ticket-chain", "sha-chain", map[string]model.SessionDelivery{"derivative-b": retryC}, now); !errors.Is(err, ErrUnknownDeliveryOperationConflict) {
		t.Fatalf("A→B→C retry error=%v, want conflict", err)
	}
	state, reason, marker := archiveRowState(t, db, ctx, "derivative-b")
	if state != "admission_unknown" || reason != "model_admission_unknown" || marker != "" {
		t.Fatalf("derivative B changed after rejected chain: state=%s reason=%s marker=%s", state, reason, marker)
	}
	var count, links, audits int
	if err := db.db.QueryRowContext(ctx, `SELECT count(*) FROM session_delivery WHERE id='retry-c'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("retry C count=%d err=%v", count, err)
	}
	if err := db.db.QueryRowContext(ctx, `SELECT count(*) FROM unknown_delivery_retry_link WHERE original_delivery_id='derivative-b'`).Scan(&links); err != nil || links != 0 {
		t.Fatalf("B retry links=%d err=%v", links, err)
	}
	if err := db.db.QueryRowContext(ctx, `SELECT count(*) FROM unknown_delivery_operation_audit WHERE operation_id='op-chain'`).Scan(&audits); err != nil || audits != 0 {
		t.Fatalf("chain audit count=%d err=%v", audits, err)
	}
}

func TestUnknownDeliveryOperationsConcurrentArchiveCompeteForSameBatch(t *testing.T) {
	db, ctx := archiveTestDB(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	seedUnknownOperationAuth(t, db, ctx, "principal-a", "session-a", "owner-a", "seat-a", "agent-a", now)
	stamp := now.Add(-time.Hour).Format(time.RFC3339Nano)
	for _, id := range []string{"unknown-race-a", "unknown-race-b"} {
		if _, err := db.db.ExecContext(ctx, `INSERT INTO session_delivery
			(id,key_id,session_name,envelope_json,state,attempts,next_attempt_at,last_error,created_at,updated_at)
			VALUES(?,'owner-a','seat-a','{}','delivered',0,?,'',?,?)`, id, stamp, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	items := []UnknownDeliveryOperationSelection{{DeliveryID: "unknown-race-a", State: "delivered", UpdatedAt: stamp}, {DeliveryID: "unknown-race-b", State: "delivered", UpdatedAt: stamp}}
	for i := 1; i <= 2; i++ {
		suffix := fmt.Sprint(i)
		if err := db.CreateUnknownDeliveryOperation(ctx, UnknownDeliveryOperationPreview{OperationID: "op-race-" + suffix, ActorID: "principal-a", ConsoleSessionID: "session-a", KeyID: "owner-a", SessionName: "seat-a", AgentID: "agent-a", Action: "archive", RequestSHA256: "sha-race-" + suffix, Selection: items, SnapshotSHA256: "snap-race-" + suffix, ConfirmationTokenSHA256: "ticket-race-" + suffix, ExpiresAt: now.Add(time.Minute), CreatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	start := make(chan struct{})
	ready := make(chan struct{}, 2)
	type outcome struct {
		id  string
		err error
	}
	results := make(chan outcome, 2)
	var wg sync.WaitGroup
	for i := 1; i <= 2; i++ {
		id, suffix := "op-race-"+fmt.Sprint(i), fmt.Sprint(i)
		wg.Add(1)
		go func() {
			defer wg.Done()
			ready <- struct{}{}
			<-start
			_, err := db.CommitUnknownDeliveryOperation(ctx, id, "principal-a", "ticket-race-"+suffix, "sha-race-"+suffix, nil, now)
			results <- outcome{id: id, err: err}
		}()
	}
	<-ready
	<-ready
	close(start)
	wg.Wait()
	close(results)
	committed, conflicted := 0, 0
	for result := range results {
		if result.err == nil {
			committed++
		} else if errors.Is(result.err, ErrUnknownDeliveryOperationConflict) {
			conflicted++
		} else {
			t.Fatalf("%s returned non-domain error: %v", result.id, result.err)
		}
	}
	if committed != 1 || conflicted != 1 {
		t.Fatalf("concurrent competing commits: committed=%d conflicted=%d, want 1/1", committed, conflicted)
	}
	for _, id := range []string{"unknown-race-a", "unknown-race-b"} {
		state, reason, marker := archiveRowState(t, db, ctx, id)
		if state != "dead" || reason != "archived_by_user" || marker != "delivered|archived" {
			t.Fatalf("row %s state=%s reason=%s marker=%s", id, state, reason, marker)
		}
	}
	var audits int
	if err := db.db.QueryRowContext(ctx, `SELECT count(*) FROM unknown_delivery_operation_audit WHERE operation_id IN ('op-race-1','op-race-2')`).Scan(&audits); err != nil || audits != 2 {
		t.Fatalf("competing batch audit rows=%d err=%v want one per selected delivery", audits, err)
	}
	var committedOps, previewedOps int
	if err := db.db.QueryRowContext(ctx, `SELECT count(*) FROM unknown_delivery_operation WHERE operation_id IN ('op-race-1','op-race-2') AND state='committed'`).Scan(&committedOps); err != nil {
		t.Fatal(err)
	}
	if err := db.db.QueryRowContext(ctx, `SELECT count(*) FROM unknown_delivery_operation WHERE operation_id IN ('op-race-1','op-race-2') AND state='previewed'`).Scan(&previewedOps); err != nil {
		t.Fatal(err)
	}
	if committedOps != 1 || previewedOps != 1 {
		t.Fatalf("competing operation states committed=%d previewed=%d", committedOps, previewedOps)
	}
}

func TestUnknownDeliveryOperationRetryCommitsOriginalLinkAndDurableRowAtomically(t *testing.T) {
	db, ctx := archiveTestDB(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	seedUnknownOperationAuth(t, db, ctx, "principal-a", "session-a", "owner-a", "seat-a", "agent-a", now)
	stamp := now.Add(-time.Hour).Format(time.RFC3339Nano)
	if _, err := db.db.ExecContext(ctx, `INSERT INTO session_delivery
		(id,key_id,session_name,envelope_json,state,attempts,next_attempt_at,last_error,created_at,updated_at,ack_protocol,processing_mode,source_agent_id,target_agent_id)
		VALUES('unknown-retry','owner-a','seat-a','{}','admission_unknown',0,?,'model_admission_unknown',?,?,2,'driver','source-a','agent-a')`, stamp, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	item := UnknownDeliveryOperationSelection{DeliveryID: "unknown-retry", State: "admission_unknown", UpdatedAt: stamp, SourceAgentID: "source-a", TargetAgentID: "agent-a", AckProtocol: 2, ProcessingMode: "driver", LastError: "model_admission_unknown", RetryDeliveryID: "retry-a"}
	if err := db.CreateUnknownDeliveryOperation(ctx, UnknownDeliveryOperationPreview{
		OperationID: "op-retry", ActorID: "principal-a", ConsoleSessionID: "session-a", KeyID: "owner-a", SessionName: "seat-a", AgentID: "agent-a",
		Action: "retry", RequestSHA256: "request-sha", Selection: []UnknownDeliveryOperationSelection{item},
		SnapshotSHA256: "snapshot-sha", ConfirmationTokenSHA256: "ticket-sha", ExpiresAt: now.Add(time.Minute), CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	retry := model.SessionDelivery{ID: "retry-a", KeyID: "owner-a", SessionName: "seat-a", Envelope: `{"meta":{"r52_retry_of":"unknown-retry"}}`,
		SourceMessageID: "source-a", SourceType: "session_inbound", SourceAgentID: "source-a", TargetAgentID: "agent-a"}
	got, err := db.CommitUnknownDeliveryOperation(ctx, "op-retry", "principal-a", "ticket-sha", "request-sha", map[string]model.SessionDelivery{"unknown-retry": retry}, now)
	if err != nil || got.Outcome != "committed" || len(got.RetryIDs) != 1 || got.RetryIDs[0] != "retry-a" {
		t.Fatalf("result=%+v err=%v", got, err)
	}
	state, reason, marker := archiveRowState(t, db, ctx, "unknown-retry")
	if state != "dead" || reason != "reissued_by_user" || marker != "admission_unknown|archived" {
		t.Fatalf("original state=%s reason=%s marker=%s", state, reason, marker)
	}
	var retryState, linked string
	if err := db.db.QueryRowContext(ctx, `SELECT d.state,l.retry_delivery_id FROM session_delivery d JOIN unknown_delivery_retry_link l ON l.retry_delivery_id=d.id WHERE l.original_delivery_id='unknown-retry'`).Scan(&retryState, &linked); err != nil || retryState != "queued" || linked != "retry-a" {
		t.Fatalf("retry state=%s link=%s err=%v", retryState, linked, err)
	}
	// A database failure after retry insertion must roll back every write. A
	// duplicate retry id forces the insert to fail before the original changes.
	if _, err := db.db.ExecContext(ctx, `INSERT INTO session_delivery
		(id,key_id,session_name,envelope_json,state,attempts,next_attempt_at,last_error,created_at,updated_at,ack_protocol,processing_mode,source_agent_id,target_agent_id)
		VALUES('unknown-retry-2','owner-a','seat-a','{}','admission_unknown',0,?,'model_admission_unknown',?,?,2,'driver','source-a','agent-a')`, stamp, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateUnknownDeliveryOperation(ctx, UnknownDeliveryOperationPreview{
		OperationID: "op-retry-rollback", ActorID: "principal-a", ConsoleSessionID: "session-a", KeyID: "owner-a", SessionName: "seat-a", AgentID: "agent-a",
		Action: "retry", RequestSHA256: "request-sha-2", Selection: []UnknownDeliveryOperationSelection{{DeliveryID: "unknown-retry-2", State: "admission_unknown", UpdatedAt: stamp, SourceAgentID: "source-a", TargetAgentID: "agent-a", AckProtocol: 2, ProcessingMode: "driver", LastError: "model_admission_unknown", RetryDeliveryID: "retry-b"}},
		SnapshotSHA256: "snapshot-sha-2", ConfirmationTokenSHA256: "ticket-sha-2", ExpiresAt: now.Add(time.Minute), CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.ExecContext(ctx, `CREATE TRIGGER reject_unknown_delivery_audit BEFORE INSERT ON unknown_delivery_operation_audit
		WHEN NEW.operation_id='op-retry-rollback' BEGIN SELECT RAISE(ABORT,'injected audit failure'); END`); err != nil {
		t.Fatal(err)
	}
	retryB := retry
	retryB.ID = "retry-b"
	_, err = db.CommitUnknownDeliveryOperation(ctx, "op-retry-rollback", "principal-a", "ticket-sha-2", "request-sha-2", map[string]model.SessionDelivery{"unknown-retry-2": retryB}, now)
	if err == nil {
		t.Fatal("injected audit failure unexpectedly committed")
	}
	var rollbackState string
	if err := db.db.QueryRowContext(ctx, `SELECT state FROM session_delivery WHERE id='unknown-retry-2'`).Scan(&rollbackState); err != nil || rollbackState != "admission_unknown" {
		t.Fatalf("original changed after failed operation: state=%s err=%v", rollbackState, err)
	}
	var operationState, resultJSON string
	if err := db.db.QueryRowContext(ctx, `SELECT state,result_json FROM unknown_delivery_operation WHERE operation_id='op-retry-rollback'`).Scan(&operationState, &resultJSON); err != nil {
		t.Fatal(err)
	}
	var retryCount int
	if err := db.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM session_delivery WHERE id='retry-b'`).Scan(&retryCount); err != nil {
		t.Fatal(err)
	}
	if operationState != "previewed" || resultJSON != "" || retryCount != 0 {
		t.Fatalf("failed operation not rolled back: state=%s result=%q err=%v", operationState, resultJSON, err)
	}
}

func TestUnknownDeliveryOperationLinksExistingR52RetryWithoutCreatingAnother(t *testing.T) {
	db, ctx := archiveTestDB(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	seedUnknownOperationAuth(t, db, ctx, "principal-a", "session-a", "owner-a", "seat-a", "agent-a", now)
	stamp := now.Add(-time.Hour).Format(time.RFC3339Nano)
	if err := db.EnqueueSessionDelivery(ctx, model.SessionDelivery{ID: "original-r52", KeyID: "owner-a", SessionName: "seat-a", Envelope: `{}`, SourceType: "session_inbound", State: "admission_unknown", LastError: "model_admission_unknown", SourceAgentID: "source-a", TargetAgentID: "agent-a", CreatedAt: now.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.ExecContext(ctx, `UPDATE session_delivery SET ack_protocol=2,processing_mode='driver' WHERE id='original-r52'`); err != nil {
		t.Fatal(err)
	}
	retry := model.SessionDelivery{ID: "retry-r52", KeyID: "owner-a", SessionName: "seat-a", Envelope: `{"meta":{"r52_retry_of":"original-r52"}}`,
		SourceMessageID: "retry-envelope", SourceType: "session_inbound", SourceAgentID: "source-a", TargetAgentID: "agent-a"}
	if err := db.EnqueueSessionDelivery(ctx, retry); err != nil {
		t.Fatal(err)
	}
	item := UnknownDeliveryOperationSelection{DeliveryID: "original-r52", State: "admission_unknown", UpdatedAt: stamp, SourceAgentID: "source-a", TargetAgentID: "agent-a", AckProtocol: 2, ProcessingMode: "driver", LastError: "model_admission_unknown", RetryDeliveryID: "retry-r52"}
	if err := db.CreateUnknownDeliveryOperation(ctx, UnknownDeliveryOperationPreview{OperationID: "op-r52-link", ActorID: "principal-a", ConsoleSessionID: "session-a", KeyID: "owner-a", SessionName: "seat-a", AgentID: "agent-a", Action: "retry", RequestSHA256: "sha", Selection: []UnknownDeliveryOperationSelection{item}, SnapshotSHA256: "snapshot", ConfirmationTokenSHA256: "ticket", ExpiresAt: now.Add(time.Minute), CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	got, err := db.CommitUnknownDeliveryOperation(ctx, "op-r52-link", "principal-a", "ticket", "sha", map[string]model.SessionDelivery{"original-r52": retry}, now)
	if err != nil || len(got.RetryIDs) != 1 || got.RetryIDs[0] != retry.ID {
		t.Fatalf("result=%+v err=%v", got, err)
	}
	var count int
	if err := db.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM session_delivery WHERE id='retry-r52'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("existing retry count=%d err=%v", count, err)
	}
	var linked string
	if err := db.db.QueryRowContext(ctx, `SELECT retry_delivery_id FROM unknown_delivery_retry_link WHERE original_delivery_id='original-r52'`).Scan(&linked); err != nil || linked != retry.ID {
		t.Fatalf("existing retry relation=%s err=%v", linked, err)
	}
}

func TestUnknownDeliveryOperationRejectsChangedBatchWithoutPartialArchive(t *testing.T) {
	db, ctx := archiveTestDB(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	seedUnknownOperationAuth(t, db, ctx, "principal-a", "session-a", "owner-a", "seat-a", "agent-a", now)
	stamp := now.Add(-time.Hour).Format(time.RFC3339Nano)
	for _, id := range []string{"unknown-stale-a", "unknown-stale-b"} {
		if _, err := db.db.ExecContext(ctx, `INSERT INTO session_delivery
			(id,key_id,session_name,envelope_json,state,attempts,next_attempt_at,last_error,created_at,updated_at)
			VALUES(?, 'owner-a','seat-a','{}','delivered',0,?,'',?,?)`, id, stamp, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	items := []UnknownDeliveryOperationSelection{
		{DeliveryID: "unknown-stale-a", State: "delivered", UpdatedAt: stamp},
		{DeliveryID: "unknown-stale-b", State: "delivered", UpdatedAt: stamp},
	}
	if err := db.CreateUnknownDeliveryOperation(ctx, UnknownDeliveryOperationPreview{
		OperationID: "op-stale", ActorID: "principal-a", ConsoleSessionID: "session-a", KeyID: "owner-a", SessionName: "seat-a", AgentID: "agent-a",
		Action: "archive", RequestSHA256: "request-stale", Selection: items,
		SnapshotSHA256: "snapshot-stale", ConfirmationTokenSHA256: "ticket-stale", ExpiresAt: now.Add(time.Minute), CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.ExecContext(ctx, `UPDATE session_delivery SET updated_at=? WHERE id='unknown-stale-b'`, now.Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.CommitUnknownDeliveryOperation(ctx, "op-stale", "principal-a", "ticket-stale", "request-stale", nil, now); !errors.Is(err, ErrUnknownDeliveryOperationConflict) {
		t.Fatalf("stale batch commit error=%v, want conflict", err)
	}
	for _, id := range []string{"unknown-stale-a", "unknown-stale-b"} {
		state, reason, marker := archiveRowState(t, db, ctx, id)
		if state != "delivered" || reason != "" || marker != "" {
			t.Fatalf("stale batch partially changed %s: state=%s reason=%s marker=%s", id, state, reason, marker)
		}
	}
	var audits int
	if err := db.db.QueryRowContext(ctx, `SELECT count(*) FROM unknown_delivery_operation_audit WHERE operation_id='op-stale'`).Scan(&audits); err != nil || audits != 0 {
		t.Fatalf("stale batch wrote audit count=%d err=%v", audits, err)
	}
}

func TestUnknownDeliveryRetryRejectsTargetIdentityChange(t *testing.T) {
	db, ctx := archiveTestDB(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	seedUnknownOperationAuth(t, db, ctx, "principal-a", "session-a", "owner-a", "seat-a", "agent-original", now)
	stamp := now.Add(-time.Hour).Format(time.RFC3339Nano)
	if _, err := db.db.ExecContext(ctx, `INSERT INTO session_delivery
		(id,key_id,session_name,envelope_json,state,attempts,next_attempt_at,last_error,created_at,updated_at,ack_protocol,processing_mode,source_agent_id,target_agent_id)
		VALUES('unknown-identity','owner-a','seat-a','{}','admission_unknown',0,?,'model_admission_unknown',?,?,2,'driver','source-a','agent-reenrolled')`, stamp, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	item := UnknownDeliveryOperationSelection{DeliveryID: "unknown-identity", State: "admission_unknown", UpdatedAt: stamp,
		SourceAgentID: "source-a", TargetAgentID: "agent-reenrolled", AckProtocol: 2, ProcessingMode: "driver", LastError: "model_admission_unknown", RetryDeliveryID: "retry-identity"}
	if err := db.CreateUnknownDeliveryOperation(ctx, UnknownDeliveryOperationPreview{
		OperationID: "op-identity", ActorID: "principal-a", ConsoleSessionID: "session-a", KeyID: "owner-a", SessionName: "seat-a", AgentID: "agent-original",
		Action: "retry", RequestSHA256: "request-identity", Selection: []UnknownDeliveryOperationSelection{item},
		SnapshotSHA256: "snapshot-identity", ConfirmationTokenSHA256: "ticket-identity", ExpiresAt: now.Add(time.Minute), CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	retry := model.SessionDelivery{ID: "retry-identity", KeyID: "owner-a", SessionName: "seat-a", Envelope: `{}`, SourceMessageID: "source-a", SourceType: "session_inbound", SourceAgentID: "source-a", TargetAgentID: "agent-new"}
	if _, err := db.CommitUnknownDeliveryOperation(ctx, "op-identity", "principal-a", "ticket-identity", "request-identity", map[string]model.SessionDelivery{"unknown-identity": retry}, now); !errors.Is(err, ErrUnknownDeliveryOperationConflict) {
		t.Fatalf("cross-generation retry error=%v, want conflict", err)
	}
	state, _, _ := archiveRowState(t, db, ctx, "unknown-identity")
	if state != "admission_unknown" {
		t.Fatalf("identity mismatch changed original state to %s", state)
	}
}
