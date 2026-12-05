package store

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func withdrawTestDelivery(t *testing.T, db *SQLite, ctx context.Context, id, state string) {
	t.Helper()
	d := model.SessionDelivery{ID: id, KeyID: "owner", SessionName: "target", SourceMessageID: "src-" + id, SourceType: "agent_route", State: state, CreatedAt: time.Now().UTC(), NextAttemptAt: time.Now().UTC(), TargetAgentID: "target-agent"}
	if err := db.EnqueueSessionDelivery(ctx, d); err != nil {
		t.Fatal(err)
	}
	if state != "queued" {
		if _, err := db.db.ExecContext(ctx, `UPDATE session_delivery SET state=? WHERE id=?`, state, id); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDeliveryWithdrawMigrationAdditiveAndOldRows(t *testing.T) {
	db, ctx := newTestSQLite(t)
	var ledger int
	if err := db.db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations WHERE version='0086_delivery_withdraw.sql'`).Scan(&ledger); err != nil || ledger != 1 {
		t.Fatalf("WITHDRAW_MIGRATION_LEDGER %d %v", ledger, err)
	}
	withdrawTestDelivery(t, db, ctx, "old-queued", "queued")
	for _, terminal := range []string{"processed", "dead", "cancelled", "admission_unknown"} {
		withdrawTestDelivery(t, db, ctx, terminal, terminal)
	}
	rows, err := db.db.QueryContext(ctx, `SELECT id,withdraw_nonce,withdraw_from_state,withdraw_requested_at,withdraw_target_agent_id,withdraw_connection_seq FROM session_delivery`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var values [5]any
		if err := rows.Scan(&id, &values[0], &values[1], &values[2], &values[3], &values[4]); err != nil {
			t.Fatal(err)
		}
		for _, value := range values {
			if value != nil {
				t.Fatalf("OLD_ROW_WITHDRAW_INTENT %s %#v", id, values)
			}
		}
	}
	// The pre-0086 explicit projection still scans every row: additive columns
	// do not change old Hub readers, and terminal states were not backfilled.
	oldRows, err := db.db.QueryContext(ctx, `SELECT id,key_id,session_name,envelope_json,COALESCE(source_message_id,''),source_type,provenance,state,attempts,next_attempt_at,lease_until,COALESCE(last_error,''),created_at,delivered_at,processed_at,ack_protocol,processing_mode,ack_generation,injected_at,turn_id,turn_outcome,source_agent_id,fr1_operation_id,target_agent_id FROM session_delivery`)
	if err != nil {
		t.Fatal(err)
	}
	defer oldRows.Close()
	for oldRows.Next() {
		values := make([]any, 24)
		for i := range values {
			values[i] = new(any)
		}
		if err := oldRows.Scan(values...); err != nil {
			t.Fatalf("OLD_HUB_SCAN %v", err)
		}
	}
	if err := oldRows.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestDeliveryWithdrawStateMatrixAndNonceFence(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	nonce := strings.Repeat("a", 32)
	for _, state := range []string{"processed", "dead", "cancelled", "admission_unknown", "failed", "legacy_received"} {
		t.Run(state, func(t *testing.T) {
			withdrawTestDelivery(t, db, ctx, state, state)
			_, result, err := db.RequestSessionDeliveryWithdraw(ctx, state, "owner", "target", "target-agent", nonce, 1, now)
			if err != nil || result != "not_withdrawable" {
				t.Fatalf("TERMINAL_NOT_RESURRECTED %s %s %v", state, result, err)
			}
			got, _ := db.GetSessionDelivery(ctx, state)
			if got.State != state {
				t.Fatalf("TERMINAL_CHANGED %s %s", state, got.State)
			}
		})
	}
	withdrawTestDelivery(t, db, ctx, "queued", "queued")
	_, result, err := db.RequestSessionDeliveryWithdraw(ctx, "queued", "owner", "target", "target-agent", nonce, 1, now)
	if err != nil || result != "withdrawn" {
		t.Fatalf("QUEUED_WITHDRAW %s %v", result, err)
	}
	claimed, err := db.ClaimSessionDelivery(ctx, "owner", "target", now.Add(time.Second))
	if err != nil || claimed != nil {
		t.Fatalf("WITHDRAWN_CLAIMED %+v %v", claimed, err)
	}
	_, result, err = db.RequestSessionDeliveryWithdraw(ctx, "queued", "owner", "target", "target-agent", strings.Repeat("b", 32), 2, now)
	if err != nil || result != "already_withdrawn" {
		t.Fatalf("WITHDRAWN_IDEMPOTENT %s %v", result, err)
	}

	withdrawTestDelivery(t, db, ctx, "sent", "sent")
	w, result, err := db.RequestSessionDeliveryWithdraw(ctx, "sent", "owner", "target", "target-agent", nonce, 7, now)
	if err != nil || result != "withdrawing" || w.Nonce != nonce || w.FromState != "sent" {
		t.Fatalf("SENT_INTENT %+v %s %v", w, result, err)
	}
	if claimed, err = db.ClaimSessionDelivery(ctx, "owner", "target", now.Add(time.Second)); err != nil || claimed != nil {
		t.Fatalf("WITHDRAWING_CLAIMED %+v %v", claimed, err)
	}
	confirmed, err := db.ConfirmSessionDeliveryWithdraw(ctx, "sent", "owner", "target", "target-agent", nonce, 6, now)
	if err != nil || confirmed {
		t.Fatalf("STALE_CONNECTION_CONFIRMED %v %v", confirmed, err)
	}
	confirmed, err = db.ConfirmSessionDeliveryWithdraw(ctx, "sent", "owner", "target", "target-agent", strings.Repeat("c", 32), 7, now)
	if err != nil || confirmed {
		t.Fatalf("WRONG_NONCE_CONFIRMED %v %v", confirmed, err)
	}
	confirmed, err = db.ConfirmSessionDeliveryWithdraw(ctx, "sent", "owner", "target", "target-agent", nonce, 7, now)
	if err != nil || !confirmed {
		t.Fatalf("CURRENT_CONFIRM %v %v", confirmed, err)
	}
	got, _ := db.GetSessionDelivery(ctx, "sent")
	if got.State != "withdrawn" || got.LastError != "withdrawn_by_sender" {
		t.Fatalf("WITHDRAWN_STATE %+v", got)
	}
}

func TestDeliveryWithdrawResumeAndAbortNeverRequeue(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	withdrawTestDelivery(t, db, ctx, "resume", "delivered")
	nonce := strings.Repeat("d", 32)
	_, result, err := db.RequestSessionDeliveryWithdraw(ctx, "resume", "owner", "target", "target-agent", nonce, 1, now)
	if err != nil || result != "withdrawing" {
		t.Fatal(result, err)
	}
	list, err := db.ListSessionDeliveryWithdrawing(ctx, "owner", "target", "", 10)
	if err != nil || len(list) != 1 || list[0].Nonce != nonce {
		t.Fatalf("RESUME_LIST %+v %v", list, err)
	}
	bound, err := db.BindSessionDeliveryWithdrawConnection(ctx, "resume", "owner", "target", "target-agent", nonce, 9)
	if err != nil || !bound {
		t.Fatalf("RESUME_BIND %v %v", bound, err)
	}
	bound, err = db.BindSessionDeliveryWithdrawConnection(ctx, "resume", "owner", "target", "target-agent", nonce, 8)
	if err != nil || bound {
		t.Fatalf("RESUME_REGRESS_FENCE %v %v", bound, err)
	}
	aborted, err := db.AbortSessionDeliveryWithdraw(ctx, "resume", "owner", "target", "target-agent", nonce, 8, now)
	if err != nil || aborted {
		t.Fatalf("ABORT_STALE %v %v", aborted, err)
	}
	aborted, err = db.AbortSessionDeliveryWithdraw(ctx, "resume", "owner", "target", "target-agent", nonce, 9, now)
	if err != nil || !aborted {
		t.Fatalf("ABORT_CURRENT %v %v", aborted, err)
	}
	got, _ := db.GetSessionDelivery(ctx, "resume")
	if got.State != "admission_unknown" {
		t.Fatalf("ABORT_STATE %+v", got)
	}
	claimed, err := db.ClaimSessionDelivery(ctx, "owner", "target", now.Add(time.Hour))
	if err != nil || claimed != nil {
		t.Fatalf("ABORT_REQUEUED %+v %v", claimed, err)
	}
	var intent int
	if err := db.db.QueryRowContext(ctx, `SELECT count(*) FROM session_delivery WHERE id='resume' AND (withdraw_nonce IS NOT NULL OR withdraw_from_state IS NOT NULL OR withdraw_target_agent_id IS NOT NULL OR withdraw_connection_seq IS NOT NULL)`).Scan(&intent); err != nil || intent != 0 {
		t.Fatalf("ABORT_INTENT_LEFT %d %v", intent, err)
	}
}

func TestDeliveryWithdrawClaimRaceExactlyOneSafeWinner(t *testing.T) {
	for i := 0; i < 12; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			db, ctx := newTestSQLite(t)
			now := time.Now().UTC()
			withdrawTestDelivery(t, db, ctx, "race", "queued")
			start := make(chan struct{})
			type answer struct {
				result  string
				claimed *model.SessionDelivery
				err     error
			}
			answers := make(chan answer, 2)
			go func() {
				<-start
				_, result, err := db.RequestSessionDeliveryWithdraw(ctx, "race", "owner", "target", "target-agent", strings.Repeat("e", 32), 1, now)
				answers <- answer{result: result, err: err}
			}()
			go func() {
				<-start
				claimed, err := db.ClaimSessionDelivery(ctx, "owner", "target", now)
				answers <- answer{claimed: claimed, err: err}
			}()
			close(start)
			a, b := <-answers, <-answers
			if a.err != nil || b.err != nil {
				t.Fatalf("RACE_ERROR %+v %+v", a, b)
			}
			got, _ := db.GetSessionDelivery(ctx, "race")
			if got.State == "withdrawn" {
				if a.claimed != nil || b.claimed != nil {
					t.Fatalf("WITHDRAWN_AND_CLAIMED %+v %+v", a, b)
				}
			} else if got.State == "sent" || got.State == "withdrawing" {
				// If Claim won first, withdrawal persists intent rather than
				// pretending the already handed-off body was locally deleted.
				if got.State == "withdrawing" && a.result != "withdrawing" && b.result != "withdrawing" {
					t.Fatalf("BAD_RACE_RESULT %+v %+v", a, b)
				}
			} else {
				t.Fatalf("RACE_STATE %s", got.State)
			}
		})
	}
}

func TestDeliveryWithdrawRejectsInvalidBinding(t *testing.T) {
	db, ctx := newTestSQLite(t)
	withdrawTestDelivery(t, db, ctx, "bound", "sent")
	for i, tc := range []struct {
		id, key, session, target, nonce string
		seq                             int
	}{
		{"other", "owner", "target", "target-agent", strings.Repeat("a", 32), 1},
		{"bound", "other", "target", "target-agent", strings.Repeat("a", 32), 1},
		{"bound", "owner", "other", "target-agent", strings.Repeat("a", 32), 1},
		{"bound", "owner", "target", "other-agent", strings.Repeat("a", 32), 1},
		{"bound", "owner", "target", "target-agent", "bad", 1},
		{"bound", "owner", "target", "target-agent", strings.Repeat("a", 32), 0},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			_, result, err := db.RequestSessionDeliveryWithdraw(context.Background(), tc.id, tc.key, tc.session, tc.target, tc.nonce, tc.seq, time.Now())
			if tc.id != "bound" || tc.key != "owner" || tc.session != "target" || tc.target != "target-agent" {
				if err != nil || result != "not_withdrawable" {
					t.Fatalf("WRONG_ADDRESS %s %v", result, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("INVALID_BINDING_ACCEPTED %+v", tc)
			}
		})
	}
}

func TestDeliveryWithdrawRejectsLateLifecycleACK(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	withdrawTestDelivery(t, db, ctx, "acked", "sent")
	if _, err := db.db.ExecContext(ctx, `UPDATE session_delivery SET ack_protocol=2,processing_mode='driver',ack_generation=1 WHERE id='acked'`); err != nil {
		t.Fatal(err)
	}
	_, result, err := db.RequestSessionDeliveryWithdraw(ctx, "acked", "owner", "target", "target-agent", strings.Repeat("f", 32), 3, now)
	if err != nil || result != "withdrawing" {
		t.Fatal(result, err)
	}
	ack := model.SessionDeliveryACK{DeliveryID: "acked", KeyID: "owner", SessionName: "target", Protocol: 2, ProcessingMode: "driver", Generation: 1, Phase: "queued", OccurredAt: now}
	if _, _, err := db.ApplySessionDeliveryACK(ctx, ack, now); err != ErrDeliveryACKTransition {
		t.Fatalf("WITHDRAWING_LATE_ACK %v", err)
	}
	got, _ := db.GetSessionDelivery(ctx, "acked")
	if got.State != "withdrawing" {
		t.Fatalf("LATE_ACK_REQUEUED %+v", got)
	}
	confirmed, err := db.ConfirmSessionDeliveryWithdraw(ctx, "acked", "owner", "target", "target-agent", strings.Repeat("f", 32), 3, now)
	if err != nil || !confirmed {
		t.Fatal(confirmed, err)
	}
	if _, _, err := db.ApplySessionDeliveryACK(ctx, ack, now); err != ErrDeliveryACKTransition {
		t.Fatalf("WITHDRAWN_LATE_ACK %v", err)
	}
	got, _ = db.GetSessionDelivery(ctx, "acked")
	if got.State != "withdrawn" {
		t.Fatalf("TERMINAL_OVERWRITTEN %+v", got)
	}
}

func TestDeliveryWithdrawRejectsLegacyDeadDuringIntent(t *testing.T) {
	db, ctx := newTestSQLite(t)
	now := time.Now().UTC()
	withdrawTestDelivery(t, db, ctx, "legacy-dead", "sent")
	_, result, err := db.RequestSessionDeliveryWithdraw(ctx, "legacy-dead", "owner", "target", "target-agent", strings.Repeat("a", 32), 3, now)
	if err != nil || result != "withdrawing" {
		t.Fatal(result, err)
	}
	if err := db.UpdateSessionDelivery(ctx, "legacy-dead", "dead", "outbound_permission_denied", now); err != nil {
		t.Fatal(err)
	}
	got, _ := db.GetSessionDelivery(ctx, "legacy-dead")
	if got.State != "withdrawing" {
		t.Fatalf("WITHDRAWING_LEGACY_DEAD %+v", got)
	}
}
