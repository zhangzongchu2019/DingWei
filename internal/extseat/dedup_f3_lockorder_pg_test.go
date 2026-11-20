package extseat

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// F3 锁序格（组长 2026-11-20T07:5xZ 补点一）：两席并发复用、候选集合交叉时，
// 候选 AG 必须按主键 code 升序加锁。夹具直接构造跨 ph 共享 AG 的交叉候选集
//（生产形状里 AG 按主体建、同 ph 签发另有 advisory 锁串行，此格为防御性钉值），
// 函数级直调 pairedReuseCandidate。持锁者锁住 code 较小的 AG；两复用事务都必须
// 先候该 AG（pg_stat_activity 实观测两条 Lock 等待），且不得先持较大 AG
//（FOR UPDATE NOWAIT 探针必须成功）。若按候选优先级加锁，优先较大 AG 的事务
// 会先持有它，探针必红。释放后两事务都按优先级复用成功、无死锁。
func TestDedupCrossingReuseLocksAGsInCanonicalOrder(t *testing.T) {
	f := ordinaryFixture(t)
	p1 := dedupPrincipal("dedup-f3-cross-order-a")
	p2 := dedupPrincipal("dedup-f3-cross-order-b")
	_, s1, agA := f.pairedIssue(t, p1, "crossa", "helper.ho")
	_, s3, agB := f.pairedIssue(t, p2, "crossb", "helper.ho")
	agLow, agHigh := agA, agB
	if agHigh < agLow {
		agLow, agHigh = agHigh, agLow
	}
	var targetID string
	if e := f.queryRow(t, `SELECT target_agent_id FROM np_temp_group WHERE code=$1`, agA).Scan(&targetID); e != nil {
		t.Fatal(e)
	}
	ph1 := digest([]string{p1.Provider, p1.TenantKey, p1.Issuer, p1.Subject})
	ph2 := digest([]string{p2.Provider, p2.TenantKey, p2.Issuer, p2.Subject})
	insertCross := func(id, ph, owner, ag string) {
		t.Helper()
		if _, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_agent(id,owner_lc,name,name_lc,group_code,origin,state,created_at,display_name) VALUES($1,$2,$3,$3,$4,'external','active',$5,'交叉夹具')`, id, owner, id, ag, f.clock.now()); e != nil {
			t.Fatal(e)
		}
		if _, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_extseat(agent_id,principal_id,short_name,ag_code,ag_generation,created_at,last_seen_at,routing_enabled) VALUES($1,$2,'cross',$3,1,$4,$4,true)`, id, ph, ag, f.clock.now()); e != nil {
			t.Fatal(e)
		}
	}
	insertCross("ex_f3crossx1", ph1, s1.OwnerLC, agB)
	insertCross("ex_f3crossx2", ph2, s3.OwnerLC, agA)
	ctx, cancel := context.WithTimeout(f.ctx, 20*time.Second)
	defer cancel()
	held, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(release) })
	holder := make(chan error, 1)
	go func() {
		holder <- f.pool.InTx(ctx, f.access, nil, func(tx repo.Tx) error {
			var code string
			if e := tx.QueryRow(ctx, `SELECT code FROM np_temp_group WHERE code=$1 FOR UPDATE`, agLow).Scan(&code); e != nil {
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
		t.Fatal("holder failed to acquire low AG row lock")
	}
	type result struct {
		c     reuseCandidate
		found bool
		e     error
	}
	run := func(ph string) <-chan result {
		done := make(chan result, 1)
		go func() {
			var r result
			r.e = f.pool.InTx(ctx, f.access, nil, func(tx repo.Tx) error {
				c, found, e := f.s.pairedReuseCandidate(ctx, tx, ph, targetID, f.clock.now())
				r.c, r.found = c, found
				return e
			})
			done <- r
		}()
		return done
	}
	done1, done2 := run(ph1), run(ph2)
	until := time.Now().Add(10 * time.Second)
	for {
		var n int
		if e := f.queryRow(t, `SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock' AND query LIKE 'SELECT dissolved_at,expires_at,generation FROM np_temp_group%'`).Scan(&n); e != nil {
			t.Fatal(e)
		}
		if n >= 2 {
			break
		}
		if time.Now().After(until) {
			t.Fatal("both reuse transactions never observed waiting on the low AG lock")
		}
		time.Sleep(5 * time.Millisecond)
	}
	var probe string
	if e := f.queryRow(t, `SELECT code FROM np_temp_group WHERE code=$1 FOR UPDATE NOWAIT`, agHigh).Scan(&probe); e != nil {
		if strings.Contains(e.Error(), "55P03") || strings.Contains(e.Error(), "could not obtain lock") {
			t.Fatalf("DEDUP_AG_LOCK_ORDER_NOT_CANONICAL high AG %s already held while both wait on low AG %s: candidate-priority lock order", agHigh, agLow)
		}
		t.Fatal(e)
	}
	once.Do(func() { close(release) })
	if e := <-holder; e != nil {
		t.Fatal(e)
	}
	r1, r2 := <-done1, <-done2
	if r1.e != nil || r2.e != nil {
		t.Fatalf("crossing reuse failed (deadlock?): %v %v", r1.e, r2.e)
	}
	if !r1.found || r1.c.agentID != "ex_f3crossx1" {
		t.Fatalf("ph1 priority reuse broken: found=%v cand=%+v", r1.found, r1.c)
	}
	if !r2.found || r2.c.agentID != "ex_f3crossx2" {
		t.Fatalf("ph2 priority reuse broken: found=%v cand=%+v", r2.found, r2.c)
	}
}
