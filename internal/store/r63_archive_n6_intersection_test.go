package store

import (
	"context"
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"testing"
	"time"
)

// 本格从真实C5归档批次进入N6分类器；正向控制证明不是缺少发件身份导致假绿。
func TestR63C5ArchiveNeverEnqueuesN6Notice(t *testing.T) {
	db, now := noticeFixture(t)
	ctx := context.Background()
	cutoff := now.Add(-time.Hour)
	ids := []string{"r63-archived-unknown", "r63-archived-injected", "r63-archived-delivered"}
	for i, state := range []string{"admission_unknown", "injected", "delivered"} {
		noticeOriginal(t, db, ids[i], state, "", cutoff.Add(-time.Minute))
	}
	n, err := db.ApplySessionDeliveryArchiveBatch(ctx, "other", "target", cutoff, "r63-intersection", "review", now, 500)
	if err != nil || n != 3 {
		t.Fatalf("archive=%d err=%v", n, err)
	}
	for _, id := range ids {
		d, err := db.GetSessionDelivery(ctx, id)
		if err != nil || d == nil {
			t.Fatalf("delivery %s err=%v", id, err)
		}
		if d.State != "dead" || d.LastError != "archived_pre_upgrade" {
			t.Fatalf("real C5 marker missing: %+v", d)
		}
		if model.N6FailureNoticeReasonAllowed(d.LastError) {
			t.Fatal("R63_C5_N6_ARCHIVE_REASON_MUST_NOT_NOTIFY")
		}
		tx, err := db.db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		created, err := enqueueHubFailureNoticeTx(ctx, tx, *d, d.LastError, now)
		if err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if created {
			tx.Rollback()
			t.Fatal("R63_C5_N6_ARCHIVE_ENQUEUED_NOTICE")
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	for _, table := range []string{"hub_failure_notice_outbox", "hub_failure_notice_view_projection"} {
		var count int
		if err = db.db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("%s rows=%d err=%v", table, count, err)
		}
	}
	positive := noticeOriginal(t, db, "r63-n6-positive", "dead", "session_unavailable", now)
	tx, err := db.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	created, err := enqueueHubFailureNoticeTx(ctx, tx, positive, "session_unavailable", now)
	if err != nil || !created {
		tx.Rollback()
		t.Fatalf("N6 positive fixture must notify: created=%v err=%v", created, err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
}
