package extseat

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// 移植自 agentbravo56 评审 17e71384 evidence/PROBE-alpha-legacy_test.go.txt（组长 01:2xZ 切甲裁定）。
// 甲契约：三路复用统一抬代际，六枚旧凭证全失效、仅新枚有效；旧丙源此格业务红。
func TestReviewAlphaReuseInvalidatesSixLegacyCredentials(t *testing.T) {
	for _, mode := range []string{"paired", "unpaired", "manual"} {
		t.Run(mode, func(t *testing.T) {
			f := ordinaryFixture(t)
			p := dedupPrincipal("review-alpha-" + mode)
			var raw string
			var a Seat
			var e error
			if mode == "unpaired" {
				raw, a, _, e = f.s.IssueTokenWithoutPair(f.ctx, p, "alpha")
			} else {
				raw, a, _, e = f.s.IssueToken(f.ctx, p, "alpha", "helper.ho")
			}
			if e != nil {
				t.Fatal(e)
			}
			olds := []string{raw}
			for i := 0; i < 5; i++ {
				f.clock.add(time.Second)
				id := fmt.Sprintf("%032x", i+1000)
				r := id + "." + strings.Repeat("a", 64)
				now := f.clock.now()
				_, e = f.pool.Exec(f.ctx, f.access, `INSERT INTO np_extseat_token(id,token_hash,seat_id,auth_generation,created_at,last_auth_at,expires_at,audience,scopes) VALUES($1,$2,$3,$4,$5,$5,$6,$7,$8)`, id, identity.HashSecret(r), a.ID, a.AuthGeneration, now, now.Add(extshared.TokenTTL), f.s.Resource, extshared.ScopeString())
				if e != nil {
					t.Fatal(e)
				}
				olds = append(olds, r)
			}
			for _, r := range olds {
				if _, e = f.s.Authenticate(f.ctx, r); e != nil {
					t.Fatalf("legacy credential not valid before reauthorization: %v", e)
				}
			}
			var next string
			var b Seat
			switch mode {
			case "paired":
				next, b, _, e = f.s.IssueToken(f.ctx, p, "alphanew", "helper.ho")
			case "unpaired":
				next, b, _, e = f.s.IssueTokenWithoutPair(f.ctx, p, "alphanew")
			case "manual":
				next, b, _, e = f.s.Reauthenticate(f.ctx, p, a.ID)
			}
			if e != nil {
				t.Fatal(e)
			}
			if b.ID != a.ID {
				t.Fatal("alpha silently created a new seat")
			}
			survived := 0
			for _, r := range olds {
				_, e = f.s.Authenticate(f.ctx, r)
				if e == nil {
					survived++
				} else if !errors.Is(e, extshared.ErrTokenRevoked) {
					t.Fatalf("old token wrong rejection: %v", e)
				}
			}
			if _, e = f.s.Authenticate(f.ctx, next); e != nil {
				t.Fatalf("new credential not usable: %v", e)
			}
			if b.AuthGeneration != a.AuthGeneration+1 || survived != 0 {
				t.Fatalf("ALPHA_REAUTH_NOT_EXCLUSIVE mode=%s old_generation=%d new_generation=%d old_survivors=%d want=0", mode, a.AuthGeneration, b.AuthGeneration, survived)
			}
		})
	}
}

// 移植自评审 PROBE-boundaries（F1 存量可达性），断言按甲改写：收敛＝旧枚全失效仅新有效，
// 不再引用丙的 MaxLiveTokensPerSeat（该常量本轮退役）。
func TestReviewDedupLegacyAboveCapConvergesOnReauthorization(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("review-legacy-cap")
	raw, seat, _ := f.pairedIssue(t, p, "legacy", "helper.ho")
	credentials := []string{raw}
	for i := 0; i < 5; i++ {
		f.clock.add(time.Second)
		id := fmt.Sprintf("%032x", i+5000)
		r := id + "." + strings.Repeat("a", 64)
		now := f.clock.now()
		_, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_extseat_token(id,token_hash,seat_id,auth_generation,created_at,last_auth_at,expires_at,audience,scopes) VALUES($1,$2,$3,$4,$5,$5,$6,$7,$8)`, id, identity.HashSecret(r), seat.ID, seat.AuthGeneration, now, now.Add(extshared.TokenTTL), f.s.Resource, extshared.ScopeString())
		if e != nil {
			t.Fatal(e)
		}
		credentials = append(credentials, r)
	}
	for _, r := range credentials {
		if _, e := f.s.Authenticate(f.ctx, r); e != nil {
			t.Fatalf("legacy credential invalid before issue: %v", e)
		}
	}
	if n := f.liveTokenCount(t, seat.ID); n != 6 {
		t.Fatalf("fixture live=%d want6", n)
	}
	next, b, _, err := f.s.Reauthenticate(f.ctx, p, seat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if b.AuthGeneration != seat.AuthGeneration+1 {
		t.Fatalf("DEDUP_LEGACY_ALPHA_GENERATION_NOT_ADVANCED old=%d new=%d", seat.AuthGeneration, b.AuthGeneration)
	}
	for _, r := range credentials {
		if _, e := f.s.Authenticate(f.ctx, r); !errors.Is(e, extshared.ErrTokenRevoked) {
			t.Fatalf("DEDUP_LEGACY_CAP_NOT_ENFORCED legacy credential still usable after alpha reauthorization: %v", e)
		}
	}
	if _, e := f.s.Authenticate(f.ctx, next); e != nil {
		t.Fatalf("new credential not usable: %v", e)
	}
}

// 移植自评审 PROBE-boundaries（F2-a）：真实主体 advisory 锁等待跨 AG 到期，不得复用过期席。
func TestReviewDedupGroupExpiryWhileWaitingForPrincipalLock(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("review-expiry-lock")
	_, old, group := f.pairedIssue(t, p, "before", "helper.ho")
	var expiry time.Time
	if err := f.queryRow(t, `SELECT expires_at FROM np_temp_group WHERE code=$1`, group).Scan(&expiry); err != nil {
		t.Fatal(err)
	}
	f.clock.add(expiry.Sub(f.clock.now()) - time.Second)
	ctx, cancel := context.WithTimeout(f.ctx, 20*time.Second)
	defer cancel()
	held, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(release) })
	holderDone := make(chan error, 1)
	ph := digest([]string{p.Provider, p.TenantKey, p.Issuer, p.Subject})
	go func() {
		holderDone <- f.pool.InTx(ctx, f.access, nil, func(tx repo.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, ph); err != nil {
				return err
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
		t.Fatal("holder did not acquire")
	}
	type result struct {
		seat Seat
		err  error
	}
	done := make(chan result, 1)
	go func() {
		_, seat, _, err := f.s.IssueToken(ctx, p, "after", "helper.ho")
		done <- result{seat, err}
	}()
	waiting := false
	until := time.Now().Add(5 * time.Second)
	for time.Now().Before(until) {
		var n int
		row, err := f.pool.QueryRow(ctx, f.access, `SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock' AND query LIKE 'SELECT pg_advisory_xact_lock(hashtextextended%'`)
		if err != nil {
			t.Fatal(err)
		}
		if err = row.Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			waiting = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !waiting {
		t.Fatal("issuance did not enter real PG advisory-lock wait")
	}
	f.clock.add(2 * time.Second)
	once.Do(func() { close(release) })
	if err := <-holderDone; err != nil {
		t.Fatal(err)
	}
	r := <-done
	if r.err != nil {
		t.Fatal(r.err)
	}
	if r.seat.ID == old.ID {
		t.Fatalf("DEDUP_EXPIRED_GROUP_REUSED_AFTER_REAL_LOCK_WAIT old=%s returned=%s expiry=%s now=%s", old.ID, r.seat.ID, expiry.Format(time.RFC3339), f.clock.now().Format(time.RFC3339))
	}
}

// 移植自评审 PROBE-fresh-locks：真正观测 PG Lock 等待，而非以睡眠代替执行已到锁的证明。
func reviewWaitForPGQueryLock(t *testing.T, f *fixture, ctx context.Context, pattern string) {
	t.Helper()
	until := time.Now().Add(5 * time.Second)
	for time.Now().Before(until) {
		var n int
		row, e := f.pool.QueryRow(ctx, f.access, `SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock' AND query LIKE $1`, pattern)
		if e != nil {
			t.Fatal(e)
		}
		if e = row.Scan(&n); e != nil {
			t.Fatal(e)
		}
		if n > 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("request never observed waiting for real PG lock")
}

// 移植自评审 PROBE-fresh-locks（P1）：token 行锁等待后吊销／到期，fresh 时钟不得复活旧令牌。
func TestReviewDedupFreshTokenAfterActualRowLock(t *testing.T) {
	for _, kind := range []string{"revoked", "expired"} {
		t.Run(kind, func(t *testing.T) {
			f := ordinaryFixture(t)
			raw, a, _ := f.pairedIssue(t, dedupPrincipal("review-lock-"+kind), "fresh", "helper.ho")
			ctx, cancel := context.WithTimeout(f.ctx, 15*time.Second)
			defer cancel()
			held, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			defer once.Do(func() { close(release) })
			holder := make(chan error, 1)
			go func() {
				holder <- f.pool.InTx(ctx, f.access, nil, func(tx repo.Tx) error {
					var id string
					if e := tx.QueryRow(ctx, `SELECT id FROM np_extseat_token WHERE id=$1 FOR UPDATE`, a.TokenID).Scan(&id); e != nil {
						return e
					}
					close(held)
					select {
					case <-release:
					case <-ctx.Done():
						return ctx.Err()
					}
					if kind == "revoked" {
						_, e := tx.Exec(ctx, `UPDATE np_extseat_token SET revoked_at=$2 WHERE id=$1`, a.TokenID, f.clock.now())
						return e
					}
					return nil
				})
			}()
			select {
			case <-held:
			case <-ctx.Done():
				t.Fatal("holder failed")
			}
			done := make(chan error, 1)
			go func() {
				_, e := f.s.Authenticate(ctx, raw)
				done <- e
			}()
			reviewWaitForPGQueryLock(t, f, ctx, "SELECT t.id,t.token_hash%")
			want := extshared.ErrTokenRevoked
			if kind == "expired" {
				f.clock.add(a.ExpiresAt.Sub(f.clock.now()))
				want = extshared.ErrTokenExpired
			}
			once.Do(func() { close(release) })
			if e := <-holder; e != nil {
				t.Fatal(e)
			}
			if e := <-done; !errors.Is(e, want) {
				t.Fatalf("FRESH_AFTER_LOCK_%s got=%v want=%v", kind, e, want)
			}
		})
	}
}

// 移植自评审 PROBE-fresh-locks（F2-b）：候选 seat 行锁等待恰跨 AG 到期整点，不得复用。
func TestReviewDedupGroupExpiryWhileWaitingForSeatRow(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("review-seat-row-expiry")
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
		t.Fatal("holder failed")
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
	f.clock.add(time.Second)
	once.Do(func() { close(release) })
	if e := <-holder; e != nil {
		t.Fatal(e)
	}
	r := <-done
	if r.e != nil {
		t.Fatal(r.e)
	}
	if r.a.ID == old.ID {
		t.Fatal("DEDUP_EXPIRED_GROUP_REUSED_AFTER_SEAT_ROW_WAIT at exact expiry")
	}
}

// 移植自评审 PROBE-fresh-locks（P2），甲版改写：甲下再授权不再产生两枚并存有效令牌，
// 本格以夹具直插同代际第二枚构造「两个分别认证的客户端」，专测单收件箱租约机制本身。
func TestReviewDedupDistinctAuthenticatedClientsShareSingleLease(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("review-distinct-clients")
	raw1, a, _ := f.pairedIssue(t, p, "first", "helper.ho")
	id2 := fmt.Sprintf("%032x", 777001)
	raw2 := id2 + "." + strings.Repeat("b", 64)
	now := f.clock.now()
	if _, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_extseat_token(id,token_hash,seat_id,auth_generation,created_at,last_auth_at,expires_at,audience,scopes) VALUES($1,$2,$3,$4,$5,$5,$6,$7,$8)`, id2, identity.HashSecret(raw2), a.ID, a.AuthGeneration, now, now.Add(extshared.TokenTTL), f.s.Resource, extshared.ScopeString()); e != nil {
		t.Fatal(e)
	}
	c1, e := f.s.Authenticate(f.ctx, raw1)
	if e != nil {
		t.Fatal(e)
	}
	c2, e := f.s.Authenticate(f.ctx, raw2)
	if e != nil {
		t.Fatal(e)
	}
	if c1.ID != c2.ID || c1.TokenID == c2.TokenID {
		t.Fatal("fixture clients not distinct authenticated tokens on same seat")
	}
	f.ordinary(t, "review-two-clients", "helper", a.AgentID)
	if _, e := f.s.EnqueueFromHelper(f.ctx, "helper", a.AgentID, "review-shared-one", "private synthetic body"); e != nil {
		t.Fatal(e)
	}
	first, e := f.s.Wait(directContext(), c1, 0)
	if e != nil || len(first) != 1 {
		t.Fatalf("first actual client got %d %v", len(first), e)
	}
	second, e := f.s.Wait(directContext(), c2, 0)
	if e != nil || len(second) != 0 {
		t.Fatalf("second actual client bypassed lease %d %v", len(second), e)
	}
}
