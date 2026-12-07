package extseat

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// F3（移植复核 CHECKPOINT-F3 探针为常驻格）：席位行锁等待期间另一事务提交解散，
// 候选 SELECT 起始的 JOIN AG 快照不随 FOR UPDATE 刷新；锁后必须新语句重读 AG
// 重判，不得复用已解散配对。真实持锁＋pg_stat_activity 观测 Lock 等待，解散步骤
// 重放产品持久写（UPDATE dissolved_at＋DELETE np_group），不冒称走 HTTP 角色/CAS。
func TestDedupDissolvedGroupNotReusedAfterSeatRowLockWait(t *testing.T) {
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
			if e := tx.QueryRow(ctx, `SELECT agent_id FROM np_extseat WHERE agent_id=$1 FOR UPDATE`, old.ID).Scan(&id); e != nil {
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
	reviewWaitForPGQueryLock(t, f, ctx, "SELECT s.agent_id,a.name,u.short_name,s.auth_generation,%")
	if _, e := f.pool.Exec(ctx, f.access, `UPDATE np_temp_group SET dissolved_at=$2,dissolve_reason='owner' WHERE code=$1 AND dissolved_at IS NULL`, ag, f.clock.now()); e != nil {
		t.Fatal(e)
	}
	if _, e := f.pool.Exec(ctx, f.access, `DELETE FROM np_group WHERE code=$1`, ag); e != nil {
		t.Fatal(e)
	}
	var committed bool
	if e := f.queryRow(t, `SELECT dissolved_at IS NOT NULL FROM np_temp_group WHERE code=$1`, ag).Scan(&committed); e != nil || !committed {
		t.Fatalf("dissolve not committed before seat lock release: %v %v", committed, e)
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
		t.Fatal("DEDUP_DISSOLVED_GROUP_REUSED_AFTER_SEAT_ROW_WAIT despite committed owner dissolve")
	}
	if string(r.a.Group) == ag {
		t.Fatalf("DEDUP_DISSOLVED_GROUP_REUSED_AFTER_SEAT_ROW_WAIT new seat still bound to dissolved AG %s", ag)
	}
}
