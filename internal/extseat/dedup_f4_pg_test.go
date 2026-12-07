package extseat

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// F4（移植复核 CHECKPOINT-F4 探针为常驻格，断言逐字不变；原探针注释头遗留 F3
// 文案，仅更正注释）：F3 新增的候选 AG FOR UPDATE 可能真实等待行锁，等待期间
// 测试钟跨过 AG 到期整点；全部 AG 锁取得后必须重采样判定钟，不得以等待前的
// now 复用已过期配对。真实持锁事务只锁 AG 不写、正常 IssueToken 进入、
// pg_stat_activity 实观测新 AG SELECT 的 Lock 等待，非睡眠猜锁。
func TestReviewDedupGroupExpiresWhileWaitingForFreshAGLock(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("dedup-f3-dissolve-while-seat-wait")
	_, old, ag := f.pairedIssue(t, p, "before", "helper.ho")
	var expiry time.Time
	if e := f.queryRow(t, `SELECT expires_at FROM np_temp_group WHERE code=$1`, ag).Scan(&expiry); e != nil {
		t.Fatal(e)
	}
	f.clock.add(expiry.Sub(f.clock.now()) - time.Second)
	ctx, cancel := context.WithTimeout(f.ctx, 15*time.Second)
	defer cancel()
	held, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(release) })
	holder := make(chan error, 1)
	go func() {
		holder <- f.pool.InTx(ctx, f.access, nil, func(tx repo.Tx) error {
			var id string
			if e := tx.QueryRow(ctx, `SELECT code FROM np_temp_group WHERE code=$1 FOR UPDATE`, ag).Scan(&id); e != nil {
				return e
			}
			close(held)
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()
	select {
	case <-held:
	case <-ctx.Done():
		t.Fatal("holder failed to acquire seat row lock")
	}
	type result struct {
		a Seat
		e error
	}
	done := make(chan result, 1)
	go func() {
		_, a, _, e := f.s.IssueToken(ctx, p, "after", "helper.ho")
		done <- result{a, e}
	}()
	reviewWaitForPGQueryLock(t, f, ctx, "SELECT dissolved_at,expires_at,generation FROM np_temp_group%")
	f.clock.add(2 * time.Second)
	if !f.clock.now().After(expiry) {
		t.Fatal("fixture failed to cross expiry while AG lock held")
	}

	once.Do(func() { close(release) })
	if e := <-holder; e != nil {
		t.Fatal(e)
	}
	r := <-done
	if r.e != nil {
		t.Fatal(r.e)
	}
	if r.a.ID == old.ID {
		t.Fatal("DEDUP_EXPIRED_GROUP_REUSED_AFTER_FRESH_AG_LOCK_WAIT")
	}
	if string(r.a.Group) == ag {
		t.Fatalf("DEDUP_EXPIRED_GROUP_REUSED_AFTER_FRESH_AG_LOCK_WAIT new seat still bound to expired AG %s", ag)
	}
}
