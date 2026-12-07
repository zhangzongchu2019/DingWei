package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func externalFixture(n int) externalsend.Record {
	return externalsend.Record{Key: externalsend.Key{Sender: "stable-agent", Owner: "owner", Source: fmt.Sprintf("%032x", n)}, RequestDigest: strings.Repeat("a", 64), SemanticDigest: strings.Repeat("b", 64), CredentialHash: "credential-hash", KeyVersion: 1}
}
func queueExternalFixture(t *testing.T, s *SQLite, n int) *externalsend.Record {
	t.Helper()
	r, f, e := s.ReserveExternalSend(context.Background(), externalFixture(n), externalsend.DefaultLimits())
	if e != nil || !f {
		t.Fatalf("reserve: %+v %v %v", r, f, e)
	}
	in := *r
	in.PayloadHMAC = strings.Repeat("c", 64)
	in.Bot = "bot"
	in.App = "app"
	in.Tenant = "tenant"
	in.Epoch = "epoch"
	in.Recipient = "ou_FAKE004"
	in.ChatType = "personal"
	e = s.CommitExternalSendMessage(context.Background(), in, model.Message{ID: r.JobID, Direction: model.DirectionOut, ChatEntityID: "bot:personal:ou_FAKE004", BotChannelID: "bot", ChatType: model.ChatPersonal, Content: `{"text":"fixture"}`})
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestExternalSendConcurrentDurableReservationAndActorKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	a := openMigrated(t, path)
	defer a.Close()
	b, e := OpenSQLite(path)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	var wg sync.WaitGroup
	var mu sync.Mutex
	fresh := 0
	var job string
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s := a
			if i%2 == 1 {
				s = b
			}
			r, f, e := s.ReserveExternalSend(context.Background(), externalFixture(1), externalsend.DefaultLimits())
			if e != nil {
				t.Error(e)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if f {
				fresh++
			}
			if job != "" && job != r.JobID {
				t.Error("same K changed physical job")
			}
			job = r.JobID
		}(i)
	}
	wg.Wait()
	if fresh != 1 {
		t.Fatalf("atomic reservation fresh=%d want1", fresh)
	}
	in := externalFixture(1)
	in.SemanticDigest = strings.Repeat("d", 64)
	if _, _, e = a.ReserveExternalSend(context.Background(), in, externalsend.DefaultLimits()); !errors.Is(e, externalsend.ErrConflict) {
		t.Fatalf("client digest cannot hide changed semantic body: %v", e)
	}
	in = externalFixture(1)
	in.Key.Sender = "other-stable-agent"
	other, f, e := a.ReserveExternalSend(context.Background(), in, externalsend.DefaultLimits())
	if e != nil || !f || other.JobID == job {
		t.Fatalf("cross actor source collision: %+v %v %v", other, f, e)
	}
}
func TestExternalSendAtomicQueueRollbackAndOnePhysicalAttempt(t *testing.T) {
	s := openMigrated(t, filepath.Join(t.TempDir(), "app.db"))
	defer s.Close()
	ctx := context.Background()
	r := queueExternalFixture(t, s, 1)
	r1, first, e := s.BeginExternalSend(ctx, r.JobID, "attempt-a")
	if e != nil || !first || r1.State != externalsend.Sending {
		t.Fatalf("first attempt %+v %v %v", r1, first, e)
	}
	_, again, e := s.BeginExternalSend(ctx, r.JobID, "attempt-b")
	if e != nil || again {
		t.Fatalf("sending must fence second API attempt: %v %v", again, e)
	}
	if e = s.CompleteExternalSend(ctx, r.JobID, "attempt-b", "om_FAKE5", time.Now().UnixMilli()); !errors.Is(e, externalsend.ErrState) {
		t.Fatal("wrong attempt settled", e)
	}
	if e = s.CompleteExternalSend(ctx, r.JobID, "attempt-a", "", time.Now().UnixMilli()); !errors.Is(e, externalsend.ErrState) {
		t.Fatal("empty API ID confirmed", e)
	}
	if e = s.CompleteExternalSend(ctx, r.JobID, "attempt-a", "om_FAK_E0000000", time.Now().UnixMilli()); e != nil {
		t.Fatal(e)
	}
	// A failed queue ACK, FailMessage or startup recovery is not another license.
	if e = s.FailMessage(ctx, r.JobID, "fixture"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.RecoverProcessing(ctx); e != nil {
		t.Fatal(e)
	}
	_, again, e = s.BeginExternalSend(ctx, r.JobID, "attempt-after-recovery")
	if e != nil || again {
		t.Fatalf("queue retry bypassed durable fence: %v %v", again, e)
	}
	if e = s.MarkExternalSendUnknown(ctx, r.JobID, "attempt-a"); e != nil {
		t.Fatal(e)
	}
	got, e := s.GetExternalSendResult(ctx, r.Key)
	if e != nil || got.State != externalsend.Sent || got.MessageID != "om_FAK_E0000000" {
		t.Fatalf("terminal fact demoted %+v %v", got, e)
	}
	if e = s.CompleteExternalSend(ctx, r.JobID, "attempt-a", "om_FAKE004", time.Now().UnixMilli()); !errors.Is(e, externalsend.ErrConflict) {
		t.Fatal("settled ID changed", e)
	}
}
func TestExternalSendQueueAdmissionFailureLeavesNoQueuedResult(t *testing.T) {
	s := openMigrated(t, filepath.Join(t.TempDir(), "app.db"))
	defer s.Close()
	ctx := context.Background()
	r, _, e := s.ReserveExternalSend(ctx, externalFixture(1), externalsend.DefaultLimits())
	if e != nil {
		t.Fatal(e)
	}
	// Existing global message ID simulates a queue-side constraint failure.
	if e = s.EnqueueMessage(ctx, model.Message{ID: r.JobID, Direction: model.DirectionOut, Content: `{"text":"old"}`}); e != nil {
		t.Fatal(e)
	}
	in := *r
	in.PayloadHMAC = strings.Repeat("c", 64)
	in.Bot = "bot"
	in.App = "app"
	in.Tenant = "tenant"
	in.Epoch = "epoch"
	in.Recipient = "ou_FAKE004"
	e = s.CommitExternalSendMessage(ctx, in, model.Message{ID: r.JobID, Direction: model.DirectionOut, Content: `{"text":"new"}`})
	if e == nil {
		t.Fatal("queue conflict silently accepted")
	}
	got, e := s.GetExternalSendResult(ctx, r.Key)
	if e != nil || got.State != externalsend.Preparing {
		t.Fatalf("non-atomic queued result %+v %v", got, e)
	}
}
func TestExternalSendUnknownSurvivesRestartAndPermanentTombstone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	s := openMigrated(t, path)
	ctx := context.Background()
	r := queueExternalFixture(t, s, 1)
	if _, ok, e := s.BeginExternalSend(ctx, r.JobID, "attempt"); e != nil || !ok {
		t.Fatal(e)
	}
	if e := s.MarkExternalSendUnknown(ctx, r.JobID, "attempt"); e != nil {
		t.Fatal(e)
	}
	// Once quarantined, a 30-day sweep may remove detail but never anti-replay.
	if _, e := s.db.ExecContext(ctx, "UPDATE message SET status='dead' WHERE id=?", r.JobID); e != nil {
		t.Fatal(e)
	}
	n, e := s.ExpireExternalSendResults(ctx, time.Now().Add(31*24*time.Hour))
	if e != nil || n != 1 {
		t.Fatalf("expire %d %v", n, e)
	}
	s.Close()
	s, e = OpenSQLite(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if _, e = s.GetExternalSendResult(ctx, r.Key); !errors.Is(e, externalsend.ErrExpired) {
		t.Fatalf("tombstone query %v", e)
	}
	if _, _, e = s.ReserveExternalSend(ctx, externalFixture(1), externalsend.DefaultLimits()); !errors.Is(e, externalsend.ErrExpired) {
		t.Fatalf("expired source can replay: %v", e)
	}
	var columns int
	rows, e := s.db.Query("PRAGMA table_info(external_send_tombstone)")
	if e != nil {
		t.Fatal(e)
	}
	for rows.Next() {
		columns++
	}
	rows.Close()
	if columns != 2 {
		t.Fatalf("tombstone retains more than digest/state: columns=%d", columns)
	}
}
func TestExternalSendCapacityPreservesOldAndFULLCommit(t *testing.T) {
	s := openMigrated(t, filepath.Join(t.TempDir(), "app.db"))
	defer s.Close()
	ctx := context.Background()
	limits := externalsend.Limits{Total: 1, PerSender: 1, Pending: 1}
	old, f, e := s.ReserveExternalSend(ctx, externalFixture(1), limits)
	if e != nil || !f {
		t.Fatal(e)
	}
	if _, _, e = s.ReserveExternalSend(ctx, externalFixture(2), limits); !errors.Is(e, externalsend.ErrCapacity) {
		t.Fatalf("capacity %v", e)
	}
	r, f, e := s.ReserveExternalSend(ctx, externalFixture(1), limits)
	if e != nil || f || r.JobID != old.JobID {
		t.Fatal("capacity hid prior intent", e)
	}
	tx, closeConn, e := s.externalSendTx(ctx)
	if e != nil {
		t.Fatal(e)
	}
	var mode int
	if e = tx.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&mode); e != nil {
		t.Fatal(e)
	}
	tx.Rollback()
	closeConn()
	if mode != 2 {
		t.Fatalf("B result transaction synchronous=%d wantFULL(2)", mode)
	}
}
func TestExternalSendStartupQuarantinesCrashAndExactFactMayRecover(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	s := openMigrated(t, path)
	ctx := context.Background()
	r := queueExternalFixture(t, s, 1)
	if _, ok, e := s.BeginExternalSend(ctx, r.JobID, "attempt"); e != nil || !ok {
		t.Fatal(e)
	}
	s.Close()
	s, e := OpenSQLite(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	n, e := s.RecoverExternalSendAttempts(ctx)
	if e != nil || n != 1 {
		t.Fatalf("recover %d %v", n, e)
	}
	var state string
	if e = s.db.QueryRow("SELECT status FROM message WHERE id=?", r.JobID).Scan(&state); e != nil || state != "dead" {
		t.Fatalf("crashed job not quarantined: %s %v", state, e)
	}
	if _, ok, e := s.BeginExternalSend(ctx, r.JobID, "new"); e != nil || ok {
		t.Fatal("restart licensed replay", e)
	}
	// Only a matching, already retained API fact may promote unknown. This method
	// never invokes a gateway and will be called behind FR1 exact scope checks.
	if e = s.CompleteExternalSend(ctx, r.JobID, "attempt", "om_FAKE0000_00_0000", time.Now().UnixMilli()); e != nil {
		t.Fatal(e)
	}
	got, e := s.GetExternalSendResult(ctx, r.Key)
	if e != nil || got.State != externalsend.Sent {
		t.Fatalf("exact fact recovery %+v %v", got, e)
	}
}

func TestExternalSendRollbackIsolatesAllBJobsWithoutErasingFacts(t *testing.T) {
	for _, mode := range []string{"method", "offline-SQL"} {
		t.Run(mode, func(t *testing.T) {
			s := openMigrated(t, filepath.Join(t.TempDir(), "app.db"))
			defer s.Close()
			ctx := context.Background()
			queued := queueExternalFixture(t, s, 1)
			sending := queueExternalFixture(t, s, 2)
			sent := queueExternalFixture(t, s, 3)
			if _, ok, e := s.BeginExternalSend(ctx, sending.JobID, "inflight"); e != nil || !ok {
				t.Fatal(e)
			}
			if _, ok, e := s.BeginExternalSend(ctx, sent.JobID, "accepted"); e != nil || !ok {
				t.Fatal(e)
			}
			if e := s.CompleteExternalSend(ctx, sent.JobID, "accepted", "om_FAKE0003", time.Now().UnixMilli()); e != nil {
				t.Fatal(e)
			}
			if e := s.EnqueueMessage(ctx, model.Message{ID: "legacy-canary", Direction: model.DirectionOut, Content: `{"text":"legacy"}`}); e != nil {
				t.Fatal(e)
			}
			var n int64
			var e error
			if mode == "method" {
				n, e = s.PrepareExternalSendRollback(ctx)
			} else {
				// Keep the synthetic offline-SQL regression executable in a
				// parentless public snapshot without publishing the internal runbook.
				script := []byte(`PRAGMA busy_timeout=5000;
PRAGMA synchronous=FULL;
BEGIN IMMEDIATE;
UPDATE external_send_result SET state='unknown',reason='external_result_unknown',updated_ms=CAST(strftime('%s','now') AS INTEGER)*1000 WHERE state IN ('preparing','queued','sending');
UPDATE message SET status=CASE WHEN (SELECT state FROM external_send_result WHERE job_id=message.id)='external_sent' THEN 'done' ELSE 'dead' END,error='external_result_rollback_isolated' WHERE direction='out' AND status IN ('queued','processing') AND EXISTS(SELECT 1 FROM external_send_result WHERE job_id=message.id);
COMMIT;
SELECT count(*) AS replayable_B_jobs_must_be_zero FROM message WHERE direction='out' AND status IN ('queued','processing') AND EXISTS(SELECT 1 FROM external_send_result WHERE job_id=message.id);`)
				_, e = s.db.ExecContext(ctx, string(script))
				if e == nil {
					e = s.db.QueryRowContext(ctx, "SELECT count(*) FROM message WHERE error='external_result_rollback_isolated'").Scan(&n)
				}
			}
			if e != nil || n != 3 {
				t.Fatalf("rollback quarantine %d %v", n, e)
			}
			if _, e = s.RecoverProcessing(ctx); e != nil {
				t.Fatal(e)
			}
			m, e := s.ClaimNextMessage(ctx, model.DirectionOut)
			if e != nil || m == nil || m.ID != "legacy-canary" {
				t.Fatalf("B job resurrected into old queue: %+v %v", m, e)
			}
			if e = s.AckMessage(ctx, m.ID); e != nil {
				t.Fatal(e)
			}
			if m, e = s.ClaimNextMessage(ctx, model.DirectionOut); e != nil || m != nil {
				t.Fatalf("rollback leftover job %+v %v", m, e)
			}
			for _, r := range []*externalsend.Record{queued, sending} {
				got, e := s.GetExternalSendResult(ctx, r.Key)
				if e != nil || got.State != externalsend.Unknown {
					t.Fatalf("rollback reopened nonterminal %+v %v", got, e)
				}
			}
			got, e := s.GetExternalSendResult(ctx, sent.Key)
			if e != nil || got.State != externalsend.Sent || got.MessageID != "om_FAKE0003" {
				t.Fatalf("rollback erased API fact %+v %v", got, e)
			}
		})
	}
}

func TestExternalSendNoOpUpdateIsNotPersistenceAndExpiryIsReadOnly(t *testing.T) {
	s := openMigrated(t, filepath.Join(t.TempDir(), "app.db"))
	defer s.Close()
	ctx := context.Background()
	r := queueExternalFixture(t, s, 1)
	if _, ok, e := s.BeginExternalSend(ctx, r.JobID, "attempt"); e != nil || !ok {
		t.Fatal(e)
	}
	if _, e := s.db.ExecContext(ctx, `CREATE TRIGGER injected_no_result BEFORE UPDATE OF external_message_id ON external_send_result BEGIN SELECT RAISE(IGNORE); END`); e != nil {
		t.Fatal(e)
	}
	if e := s.CompleteExternalSend(ctx, r.JobID, "attempt", "om_FAKE0002", time.Now().UnixMilli()); !errors.Is(e, externalsend.ErrState) {
		t.Fatalf("no-op write reported persisted: %v", e)
	}
	if _, e := s.db.ExecContext(ctx, `DROP TRIGGER injected_no_result`); e != nil {
		t.Fatal(e)
	}
	if e := s.CompleteExternalSend(ctx, r.JobID, "attempt", "om_FAKE02", time.Now().UnixMilli()); e != nil {
		t.Fatal(e)
	}
	if _, e := s.db.ExecContext(ctx, `UPDATE external_send_result SET updated_ms=0 WHERE job_id=?`, r.JobID); e != nil {
		t.Fatal(e)
	}
	if _, e := s.GetExternalSendResult(ctx, r.Key); !errors.Is(e, externalsend.ErrExpired) {
		t.Fatalf("expired detail disclosed: %v", e)
	}
	var count int
	if e := s.db.QueryRow(`SELECT count(*) FROM external_send_result WHERE job_id=?`, r.JobID).Scan(&count); e != nil || count != 1 {
		t.Fatal("query performed expiry write", e)
	}
	if _, _, e := s.ReserveExternalSend(ctx, externalFixture(1), externalsend.DefaultLimits()); !errors.Is(e, externalsend.ErrExpired) {
		t.Fatalf("expiry reopened source: %v", e)
	}
}

func TestExternalSendCapacityLimitsAreIndependentlyEnforced(t *testing.T) {
	for _, kind := range []string{"global", "sender", "pending"} {
		t.Run(kind, func(t *testing.T) {
			s := openMigrated(t, filepath.Join(t.TempDir(), "app.db"))
			defer s.Close()
			ctx := context.Background()
			limits := externalsend.Limits{Total: 3, PerSender: 3, Pending: 1}
			if kind == "global" {
				limits = externalsend.Limits{Total: 1, PerSender: 1, Pending: 1}
			}
			if kind == "sender" {
				limits.PerSender = 1
			}
			r, _, e := s.ReserveExternalSend(ctx, externalFixture(1), limits)
			if e != nil {
				t.Fatal(e)
			}
			if kind == "sender" {
				in := *r
				in.PayloadHMAC = strings.Repeat("c", 64)
				in.Bot = "bot"
				in.App = "app"
				in.Tenant = "tenant"
				in.Epoch = "epoch"
				in.Recipient = "ou_FAKE004"
				in.ChatType = "personal"
				if e = s.CommitExternalSendMessage(ctx, in, model.Message{ID: r.JobID, Direction: model.DirectionOut, Content: `{"text":"synthetic"}`}); e != nil {
					t.Fatal(e)
				}
				if _, fresh, e := s.BeginExternalSend(ctx, r.JobID, "attempt"); e != nil || !fresh {
					t.Fatal(e)
				}
				if e = s.CompleteExternalSend(ctx, r.JobID, "attempt", "om_FAKE00000", time.Now().UnixMilli()); e != nil {
					t.Fatal(e)
				}
			}
			next := externalFixture(2)
			if kind == "global" {
				next.Key.Sender = "another-stable-actor"
			}
			if _, _, e = s.ReserveExternalSend(ctx, next, limits); !errors.Is(e, externalsend.ErrCapacity) {
				t.Fatalf("independent %s capacity protection missing: %v", kind, e)
			}
		})
	}
}
