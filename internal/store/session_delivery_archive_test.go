package store

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

func archiveTestDB(t *testing.T) (*SQLite, context.Context) {
	t.Helper()
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "archive.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	return db, ctx
}

func insertArchiveRow(t *testing.T, db *SQLite, ctx context.Context, id, state string, createdAt time.Time, protocol int) {
	t.Helper()
	stamp := createdAt.UTC().Format(time.RFC3339Nano)
	var protocolValue, modeValue, generationValue any
	if protocol > 0 {
		protocolValue = protocol
		if protocol == 2 {
			modeValue = "driver"
			generationValue = 1
		}
	}
	if _, err := db.db.ExecContext(ctx, `INSERT INTO session_delivery(id,key_id,session_name,envelope_json,source_type,state,attempts,next_attempt_at,created_at,updated_at,ack_protocol,processing_mode,ack_generation)
		VALUES(?,?,?,?,?,?,0,?,?,?,?,?,?)`, id, "u_arch", "seat", `{"from":"seat#u_arch"}`, "session_inbound", state, stamp, stamp, stamp, protocolValue, modeValue, generationValue); err != nil {
		t.Fatal(err)
	}
}

func archiveRowState(t *testing.T, db *SQLite, ctx context.Context, id string) (string, string, string) {
	t.Helper()
	var state, lastError, archivedFrom string
	var archivedAt *string
	if err := db.db.QueryRowContext(ctx, `SELECT state,COALESCE(last_error,''),COALESCE(archived_from,''),archived_at FROM session_delivery WHERE id=?`, id).Scan(&state, &lastError, &archivedFrom, &archivedAt); err != nil {
		t.Fatal(err)
	}
	if archivedAt != nil {
		return state, lastError, archivedFrom + "|archived"
	}
	return state, lastError, archivedFrom
}

// G1/G2/G4/G5：谓词精确范围＋标记列＋archived_from 原态＋边界与范围外零变化。
func TestDeliveryArchivePredicateMarkersAndBoundaries(t *testing.T) {
	db, ctx := archiveTestDB(t)
	cutoff := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	before := cutoff.Add(-time.Hour)
	inScope := map[string]string{"dw-dlv_a1": "admission_unknown", "dw-dlv_a2": "injected", "dw-dlv_a3": "delivered"}
	for id, state := range inScope {
		insertArchiveRow(t, db, ctx, id, state, before, 2)
	}
	insertArchiveRow(t, db, ctx, "dw-dlv_eq", "admission_unknown", cutoff, 2)
	insertArchiveRow(t, db, ctx, "dw-dlv_after", "injected", cutoff.Add(time.Hour), 2)
	outOfScope := []string{"queued", "sent", "processed", "dead", "cancelled", "legacy_received", "capability_pending"}
	for index, state := range outOfScope {
		insertArchiveRow(t, db, ctx, fmt.Sprintf("dw-dlv_out%d", index), state, before, 2)
	}
	candidates, err := db.ListSessionDeliveryArchiveCandidates(ctx, "u_arch", "seat", cutoff)
	if err != nil || len(candidates) != 3 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	affected, err := db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-test", "ops-1", cutoff.Add(2*time.Hour), 500)
	if err != nil || affected != 3 {
		t.Fatalf("affected=%d err=%v", affected, err)
	}
	for id, original := range inScope {
		var state, lastError, from, batch, operator, cutoffText string
		var archivedAt string
		if err := db.db.QueryRowContext(ctx, `SELECT state,last_error,archived_from,archive_batch,archive_operator,archive_cutoff,archived_at FROM session_delivery WHERE id=?`, id).
			Scan(&state, &lastError, &from, &batch, &operator, &cutoffText, &archivedAt); err != nil {
			t.Fatal(err)
		}
		if state != "dead" || lastError != "archived_pre_upgrade" || from != original || batch != "arch-test" || operator != "ops-1" || archivedAt == "" {
			t.Fatalf("id=%s state=%s last_error=%s from=%s batch=%s operator=%s archived_at=%s", id, state, lastError, from, batch, operator, archivedAt)
		}
		if cutoffText != cutoff.Format(time.RFC3339Nano) {
			t.Fatalf("cutoff marker=%s", cutoffText)
		}
	}
	for _, id := range []string{"dw-dlv_eq", "dw-dlv_after", "dw-dlv_out0", "dw-dlv_out1", "dw-dlv_out2", "dw-dlv_out3", "dw-dlv_out4", "dw-dlv_out5", "dw-dlv_out6"} {
		if state, _, marker := archiveRowState(t, db, ctx, id); marker == "|archived" || state == "dead" && id != "dw-dlv_out3" {
			t.Fatalf("out-of-scope row touched: %s state=%s marker=%s", id, state, marker)
		}
	}
	// G3：幂等重跑 0 行；已归档行不再入候选。
	affected, err = db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-test-2", "ops-1", cutoff.Add(3*time.Hour), 500)
	if err != nil || affected != 0 {
		t.Fatalf("rerun affected=%d err=%v", affected, err)
	}
	candidates, err = db.ListSessionDeliveryArchiveCandidates(ctx, "u_arch", "seat", cutoff)
	if err != nil || len(candidates) != 0 {
		t.Fatalf("post-archive candidates=%+v err=%v", candidates, err)
	}
}

// 分批短事务：单批 ≤500 行，循环到 0。
func TestDeliveryArchiveBatchLimit(t *testing.T) {
	db, ctx := archiveTestDB(t)
	cutoff := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	for index := 0; index < 501; index++ {
		insertArchiveRow(t, db, ctx, fmt.Sprintf("dw-dlv_b%04d", index), "admission_unknown", cutoff.Add(-time.Hour), 2)
	}
	first, err := db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-batch", "ops-1", time.Now().UTC(), 500)
	if err != nil || first != 500 {
		t.Fatalf("first=%d err=%v", first, err)
	}
	second, err := db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-batch", "ops-1", time.Now().UTC(), 500)
	if err != nil || second != 1 {
		t.Fatalf("second=%d err=%v", second, err)
	}
	third, err := db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-batch", "ops-1", time.Now().UTC(), 500)
	if err != nil || third != 0 {
		t.Fatalf("third=%d err=%v", third, err)
	}
	if _, err := db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-batch", "ops-1", time.Now().UTC(), 501); err == nil {
		t.Fatal("limit above 500 accepted")
	}
}

// G6/G11/G15：归档行对既有 claim/expire/sweep/追溯/ACK/release/cancel 全排除，
// 零通知入队；archived_pre_upgrade 不在失败通知 allowlist（N-6 不通知类钉值）。
func TestDeliveryArchiveZeroNoticeZeroClaimAndLegacySQLCompat(t *testing.T) {
	db, ctx := archiveTestDB(t)
	cutoff := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	now := cutoff.Add(48 * time.Hour)
	insertArchiveRow(t, db, ctx, "dw-dlv_v2", "admission_unknown", cutoff.Add(-time.Hour), 2)
	insertArchiveRow(t, db, ctx, "dw-dlv_legacy", "delivered", cutoff.Add(-time.Hour), 0)
	// 追溯通知扫描的 endpoint 前提（delivery_ack_v1=1＋from 匹配）：使「last_error
	// 误入 allowlist」的刀（K6）能经真实追溯路径咬红，而不是只靠谓词排除。
	if err := db.UpsertSessionEndpoint(ctx, model.SessionEndpoint{KeyID: "u_arch", SessionName: "seat", Active: true}); err != nil {
		t.Fatal(err)
	}
	if err := db.SetSessionEndpointDeliveryACK(ctx, "u_arch", "seat", true); err != nil {
		t.Fatal(err)
	}
	if affected, err := db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-compat", "ops-1", now, 500); err != nil || affected != 2 {
		t.Fatalf("affected=%d err=%v", affected, err)
	}
	if model.DeliveryFailureReasonAllowed("archived_pre_upgrade") {
		t.Fatal("archived_pre_upgrade must stay outside the failure-notice allowlist (N-6 no-notice class)")
	}
	expired, err := db.ExpireSessionDeliveries(ctx, "u_arch", "seat", now)
	if err != nil || len(expired) != 0 {
		t.Fatalf("expire touched archived rows: %+v err=%v", expired, err)
	}
	swept, err := db.SweepSessionDeliveryFailures(ctx, now)
	if err != nil || len(swept) != 0 {
		t.Fatalf("sweep touched archived rows: %+v err=%v", swept, err)
	}
	claimed, err := db.ClaimSessionDelivery(ctx, "u_arch", "seat", now)
	if err != nil || claimed != nil {
		t.Fatalf("claim returned archived row: %+v err=%v", claimed, err)
	}
	released, err := db.ReleaseSessionDeliveryLeases(ctx, "u_arch", "seat", "reconnect", now)
	if err != nil || released != 0 {
		t.Fatalf("released=%d err=%v", released, err)
	}
	if ok, err := db.CancelPendingSessionDelivery(ctx, "msg", "dw-dlv_v2", "u_arch", "seat"); err != nil || ok {
		t.Fatalf("cancel accepted archived row ok=%v err=%v", ok, err)
	}
	if ok, err := db.ConfirmSessionDeliveryCancelled(ctx, "msg", "dw-dlv_v2", "u_arch", "seat"); err != nil || ok {
		t.Fatalf("confirm-cancel accepted archived row ok=%v err=%v", ok, err)
	}
	for _, phase := range []string{"injected", "processed", "failed"} {
		ack := model.SessionDeliveryACK{DeliveryID: "dw-dlv_v2", KeyID: "u_arch", SessionName: "seat", Protocol: 2, ProcessingMode: "driver", Generation: 1, Phase: phase, OccurredAt: now}
		if phase == "failed" {
			ack.FailureReason = "model_admission_unknown"
		}
		if _, ok, err := db.ApplySessionDeliveryACK(ctx, ack, now); ok || err != ErrDeliveryACKTransition {
			t.Fatalf("ACK phase=%s must be rejected by the dead guard ok=%v err=%v", phase, ok, err)
		}
	}
	var notices int
	if err := db.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM session_delivery WHERE source_type='failure_notice'`).Scan(&notices); err != nil || notices != 0 {
		t.Fatalf("failure notices enqueued=%d err=%v", notices, err)
	}
	for _, id := range []string{"dw-dlv_v2", "dw-dlv_legacy"} {
		if state, lastError, marker := archiveRowState(t, db, ctx, id); state != "dead" || lastError != "archived_pre_upgrade" || marker != "admission_unknown|archived" && id == "dw-dlv_v2" || marker != "delivered|archived" && id == "dw-dlv_legacy" {
			t.Fatalf("archived row mutated: %s %s %s %s", id, state, lastError, marker)
		}
	}
	info, err := db.GetSessionDeliveryArchive(ctx, "dw-dlv_v2")
	if err != nil || info == nil || info.ArchivedFrom != "admission_unknown" || info.ArchiveBatch != "arch-compat" || info.ArchiveOperator != "ops-1" {
		t.Fatalf("archive info=%+v err=%v", info, err)
	}
	if info, err := db.GetSessionDeliveryArchive(ctx, "dw-dlv_missing"); err != nil || info != nil {
		t.Fatalf("missing row info=%+v err=%v", info, err)
	}
	times, err := db.ArchivedSessionDeliveryTimesAmong(ctx, "u_arch", "seat", []string{"dw-dlv_v2", "dw-dlv_legacy", "dw-dlv_missing"})
	if err != nil || len(times) != 2 {
		t.Fatalf("times=%+v err=%v", times, err)
	}
}

// G12：迁移幂等＋账本含 0082（应用库）＋数据行零变更。
func TestDeliveryArchiveMigrationLedgerAndIdempotence(t *testing.T) {
	db, ctx := archiveTestDB(t)
	cutoff := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	insertArchiveRow(t, db, ctx, "dw-dlv_mig", "admission_unknown", cutoff.Add(-time.Hour), 2)
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var version string
	var count int
	if err := db.db.QueryRowContext(ctx, `SELECT version FROM schema_migrations WHERE version='0082_c5_delivery_archive.sql'`).Scan(&version); err != nil {
		t.Fatalf("application-library ledger missing 0082: %v", err)
	}
	if err := db.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('session_delivery') WHERE name IN ('archived_at','archived_from','archive_cutoff','archive_batch','archive_operator')`).Scan(&count); err != nil || count != 5 {
		t.Fatalf("marker columns=%d err=%v", count, err)
	}
	if state, _, marker := archiveRowState(t, db, ctx, "dw-dlv_mig"); state != "admission_unknown" || marker != "" {
		t.Fatalf("migration backfilled data: state=%s marker=%s", state, marker)
	}
}

func archiveFullRow(t *testing.T, db *SQLite, ctx context.Context, id string) string {
	t.Helper()
	var state, lastError, createdAt, updatedAt string
	var archivedAt, archivedFrom, archiveCutoff, archiveBatch, archiveOperator, leaseUntil, nextAttemptAt *string
	if err := db.db.QueryRowContext(ctx, `SELECT state,COALESCE(last_error,''),created_at,updated_at,archived_at,archived_from,archive_cutoff,archive_batch,archive_operator,lease_until,next_attempt_at FROM session_delivery WHERE id=?`, id).
		Scan(&state, &lastError, &createdAt, &updatedAt, &archivedAt, &archivedFrom, &archiveCutoff, &archiveBatch, &archiveOperator, &leaseUntil, &nextAttemptAt); err != nil {
		t.Fatal(err)
	}
	deref := func(value *string) string {
		if value == nil {
			return "<nil>"
		}
		return *value
	}
	return strings.Join([]string{state, lastError, createdAt, updatedAt, deref(archivedAt), deref(archivedFrom), deref(archiveCutoff), deref(archiveBatch), deref(archiveOperator), deref(leaseUntil), deref(nextAttemptAt)}, "|")
}

// C5-C1 永久格：RFC3339Nano 省尾零⇒TEXT 字典序≠时间序。候选与 apply 各测
// 整秒/小数秒双向、省尾零、严格相等（等于 cutoff 不归档）、1ns 两侧；
// 不归档行整行不变。断言签名 C5_CUTOFF_LEXICAL_CANDIDATE／C5_CUTOFF_LEXICAL_APPLY。
func TestDeliveryArchiveCutoffNanosecondPrecision(t *testing.T) {
	base := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name       string
		cutoff     time.Time
		row        time.Time
		wantArchive bool
	}{
		{"whole_second_cutoff_later_fractional_row", base, base.Add(500 * time.Millisecond), false},
		{"fractional_cutoff_earlier_whole_second_row", base.Add(500 * time.Millisecond), base, true},
		{"trailing_zero_omission_row_1ns_later", base.Add(100 * time.Millisecond), base.Add(100*time.Millisecond + time.Nanosecond), false},
		{"trailing_zero_omission_row_1ns_earlier", base.Add(100*time.Millisecond + time.Nanosecond), base.Add(100 * time.Millisecond), true},
		{"strict_equality_whole_second", base, base, false},
		{"strict_equality_fractional", base.Add(123456789 * time.Nanosecond), base.Add(123456789 * time.Nanosecond), false},
		{"row_1ns_before_cutoff", base.Add(123456789 * time.Nanosecond), base.Add(123456788 * time.Nanosecond), true},
		{"row_1ns_after_cutoff", base.Add(123456789 * time.Nanosecond), base.Add(123456790 * time.Nanosecond), false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			db, ctx := archiveTestDB(t)
			insertArchiveRow(t, db, ctx, "dw-dlv_target", "delivered", testCase.row, 2)
			insertArchiveRow(t, db, ctx, "dw-dlv_guard_later", "injected", testCase.cutoff.Add(time.Hour), 2)
			insertArchiveRow(t, db, ctx, "dw-dlv_guard_queued", "queued", testCase.cutoff.Add(-time.Hour), 2)
			guardLaterBefore := archiveFullRow(t, db, ctx, "dw-dlv_guard_later")
			guardQueuedBefore := archiveFullRow(t, db, ctx, "dw-dlv_guard_queued")
			targetBefore := archiveFullRow(t, db, ctx, "dw-dlv_target")
			candidates, err := db.ListSessionDeliveryArchiveCandidates(ctx, "u_arch", "seat", testCase.cutoff)
			if err != nil {
				t.Fatal(err)
			}
			wantCount := 0
			if testCase.wantArchive {
				wantCount = 1
			}
			if len(candidates) != wantCount {
				t.Fatalf("C5_CUTOFF_LEXICAL_CANDIDATE %s: candidates=%d want=%d (%+v)", testCase.name, len(candidates), wantCount, candidates)
			}
			affected, err := db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", testCase.cutoff, "arch-c5c1", "ops-1", testCase.cutoff.Add(2*time.Hour), 500)
			if err != nil {
				t.Fatal(err)
			}
			if affected != int64(wantCount) {
				t.Fatalf("C5_CUTOFF_LEXICAL_APPLY %s: affected=%d want=%d", testCase.name, affected, wantCount)
			}
			if testCase.wantArchive {
				if state, lastError, marker := archiveRowState(t, db, ctx, "dw-dlv_target"); state != "dead" || lastError != "archived_pre_upgrade" || marker != "delivered|archived" {
					t.Fatalf("archived row markers: state=%s lastError=%s marker=%s", state, lastError, marker)
				}
			} else if after := archiveFullRow(t, db, ctx, "dw-dlv_target"); after != targetBefore {
				t.Fatalf("C5_CUTOFF_LEXICAL_APPLY %s: out-of-cutoff row changed:\nbefore=%s\nafter =%s", testCase.name, targetBefore, after)
			}
			if after := archiveFullRow(t, db, ctx, "dw-dlv_guard_later"); after != guardLaterBefore {
				t.Fatalf("guard later row changed:\nbefore=%s\nafter =%s", guardLaterBefore, after)
			}
			if after := archiveFullRow(t, db, ctx, "dw-dlv_guard_queued"); after != guardQueuedBefore {
				t.Fatalf("guard queued row changed:\nbefore=%s\nafter =%s", guardQueuedBefore, after)
			}
		})
	}
}

// C5-C1 永久格：真实时间序（非字典序）排序＋分批限额按时间序取首＋同刻 id 平局。
func TestDeliveryArchiveCutoffTimeOrderingAndBatchLimit(t *testing.T) {
	db, ctx := archiveTestDB(t)
	cutoff := time.Date(2026, 11, 19, 12, 0, 0, 250000000, time.UTC)
	insertArchiveRow(t, db, ctx, "dw-dlv_r1", "delivered", time.Date(2026, 11, 19, 12, 0, 0, 500000000, time.UTC), 2)
	insertArchiveRow(t, db, ctx, "dw-dlv_r2", "delivered", time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC), 2)
	insertArchiveRow(t, db, ctx, "dw-dlv_r3", "delivered", time.Date(2026, 11, 19, 11, 59, 59, 999999999, time.UTC), 2)
	insertArchiveRow(t, db, ctx, "dw-dlv_r4", "delivered", time.Date(2026, 11, 19, 12, 0, 0, 1, time.UTC), 2)
	insertArchiveRow(t, db, ctx, "dw-dlv_tie_b", "delivered", time.Date(2026, 11, 19, 11, 0, 0, 0, time.UTC), 2)
	insertArchiveRow(t, db, ctx, "dw-dlv_tie_a", "delivered", time.Date(2026, 11, 19, 11, 0, 0, 0, time.UTC), 2)
	r1Before := archiveFullRow(t, db, ctx, "dw-dlv_r1")
	candidates, err := db.ListSessionDeliveryArchiveCandidates(ctx, "u_arch", "seat", cutoff)
	if err != nil {
		t.Fatal(err)
	}
	var gotOrder []string
	for _, item := range candidates {
		gotOrder = append(gotOrder, item.ID)
	}
	wantOrder := []string{"dw-dlv_tie_a", "dw-dlv_tie_b", "dw-dlv_r3", "dw-dlv_r2", "dw-dlv_r4"}
	if strings.Join(gotOrder, ",") != strings.Join(wantOrder, ",") {
		t.Fatalf("C5_CUTOFF_LEXICAL_CANDIDATE ordering: got=%v want=%v", gotOrder, wantOrder)
	}
	affected, err := db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-c5c1-order", "ops-1", cutoff.Add(time.Hour), 2)
	if err != nil || affected != 2 {
		t.Fatalf("batch1 affected=%d err=%v", affected, err)
	}
	for _, id := range []string{"dw-dlv_tie_a", "dw-dlv_tie_b"} {
		if state, _, _ := archiveRowState(t, db, ctx, id); state != "dead" {
			t.Fatalf("batch1 should archive time-first rows, %s state=%s", id, state)
		}
	}
	affected, err = db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-c5c1-order", "ops-1", cutoff.Add(time.Hour), 2)
	if err != nil || affected != 2 {
		t.Fatalf("batch2 affected=%d err=%v", affected, err)
	}
	affected, err = db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-c5c1-order", "ops-1", cutoff.Add(time.Hour), 2)
	if err != nil || affected != 1 {
		t.Fatalf("batch3 affected=%d err=%v", affected, err)
	}
	affected, err = db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-c5c1-order", "ops-1", cutoff.Add(time.Hour), 2)
	if err != nil || affected != 0 {
		t.Fatalf("batch4 affected=%d err=%v", affected, err)
	}
	if state, _, _ := archiveRowState(t, db, ctx, "dw-dlv_r4"); state != "dead" {
		t.Fatalf("r4 state=%s", state)
	}
	if after := archiveFullRow(t, db, ctx, "dw-dlv_r1"); after != r1Before {
		t.Fatalf("C5_CUTOFF_LEXICAL_APPLY: later row r1 changed:\nbefore=%s\nafter =%s", r1Before, after)
	}
}

// C5-C1 永久格：不可解析 created_at 保守不归档（fail-closed），候选与 apply 均排除。
func TestDeliveryArchiveCutoffMalformedTimestampFailClosed(t *testing.T) {
	db, ctx := archiveTestDB(t)
	cutoff := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	if count, err := db.CountSessionDeliveryArchiveUnparseable(ctx, "u_arch", "seat"); err != nil || count != 0 {
		t.Fatalf("clean seat unparseable=%d err=%v", count, err)
	}
	if _, err := db.db.ExecContext(ctx, `INSERT INTO session_delivery(id,key_id,session_name,envelope_json,source_type,state,attempts,next_attempt_at,created_at,updated_at)
		VALUES('dw-dlv_bad','u_arch','seat','{"from":"seat#u_arch"}','session_inbound','delivered',0,?,?,?)`,
		"2026-11-19T12:00:00BAD", "2026-11-19T12:00:00BAD", "2026-11-19T12:00:00BAD"); err != nil {
		t.Fatal(err)
	}
	if count, err := db.CountSessionDeliveryArchiveUnparseable(ctx, "u_arch", "seat"); err != nil || count != 1 {
		t.Fatalf("C5_CUTOFF_UNPARSEABLE_COUNT: unparseable=%d want=1 err=%v", count, err)
	}
	badBefore := archiveFullRow(t, db, ctx, "dw-dlv_bad")
	candidates, err := db.ListSessionDeliveryArchiveCandidates(ctx, "u_arch", "seat", cutoff)
	if err != nil || len(candidates) != 0 {
		t.Fatalf("C5_CUTOFF_LEXICAL_CANDIDATE malformed: candidates=%+v err=%v", candidates, err)
	}
	affected, err := db.ApplySessionDeliveryArchiveBatch(ctx, "u_arch", "seat", cutoff, "arch-c5c1-bad", "ops-1", cutoff.Add(time.Hour), 500)
	if err != nil || affected != 0 {
		t.Fatalf("C5_CUTOFF_LEXICAL_APPLY malformed: affected=%d err=%v", affected, err)
	}
	if after := archiveFullRow(t, db, ctx, "dw-dlv_bad"); after != badBefore {
		t.Fatalf("malformed row changed:\nbefore=%s\nafter =%s", badBefore, after)
	}
	insertArchiveRow(t, db, ctx, "dw-dlv_good", "delivered", cutoff.Add(-time.Hour), 2)
	if count, err := db.CountSessionDeliveryArchiveUnparseable(ctx, "u_arch", "seat"); err != nil || count != 1 {
		t.Fatalf("valid row must not change unparseable count: %d err=%v", count, err)
	}
}
