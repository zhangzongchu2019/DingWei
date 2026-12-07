package extconsole_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extconsole"
	"github.com/zhangzongchu2019/dingwei/internal/extconsole/testkit"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.t = c.t.Add(d) }
func fixture(t *testing.T) (*testkit.Fixture, *clock) {
	t.Helper()
	c := &clock{t: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)}
	f, err := testkit.New(context.Background(), pgtest.DSN(t), c.now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.Close)
	return f, c
}
func exec(t *testing.T, f *testkit.Fixture, q string, args ...any) {
	t.Helper()
	if _, err := f.Pool.Exec(context.Background(), f.Access, q, args...); err != nil {
		t.Fatal(err)
	}
}
func issue(t *testing.T, f *testkit.Fixture) string {
	t.Helper()
	_, raw, err := f.Service.Issue(context.Background(), f.Proof, "seat-a")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestL03PGHashAndAbsoluteTTLNoRenewal(t *testing.T) {
	f, c := fixture(t)
	raw := issue(t, f)
	ctx := context.Background()
	snapshot, err := f.Service.Resolve(ctx, raw, "seat-a")
	if err != nil {
		t.Fatal(err)
	}
	var stored string
	var tokenExpiry, groupExpiry time.Time
	row, _ := f.Pool.QueryRow(ctx, f.Access, `SELECT session_hash FROM np_extconsole_session`)
	if err = row.Scan(&stored); err != nil || stored != extconsole.Hash(raw) || stored == raw {
		t.Fatal("L03_PERSIST_HASH_ONLY", err)
	}
	row, _ = f.Pool.QueryRow(ctx, f.Access, `SELECT expires_at FROM np_extseat_token WHERE seat_id='seat-a'`)
	if err = row.Scan(&tokenExpiry); err != nil {
		t.Fatal(err)
	}
	groupExpiry = tokenExpiry
	c.add(12*time.Hour - time.Microsecond)
	if _, err = f.Service.Resolve(ctx, raw, "seat-a"); err != nil {
		t.Fatal("TTL before", err)
	}
	c.add(time.Microsecond)
	if _, err = f.Service.Resolve(ctx, raw, "seat-a"); !errors.Is(err, extconsole.ErrDenied) {
		t.Fatal("L03_SESSION_EXACT_EXPIRY_DENIED", err)
	}
	var final time.Time
	row, _ = f.Pool.QueryRow(ctx, f.Access, `SELECT expires_at FROM np_extseat_token WHERE seat_id='seat-a'`)
	if err = row.Scan(&final); err != nil || !final.Equal(groupExpiry) || !snapshot.ExpiresAt.Equal(snapshot.CreatedAt.Add(12*time.Hour)) {
		t.Fatal("L03_CONSOLE_NEVER_RENEWS_SEAT_OR_SESSION", err)
	}
}

func TestL03PGCrossSeatHasNoSnapshotOrWrite(t *testing.T) {
	f, _ := fixture(t)
	raw := issue(t, f)
	snapshot, err := f.Service.Resolve(context.Background(), raw, "seat-b")
	if err == nil || snapshot.SeatID != "" {
		t.Fatal("L03_CROSS_SEAT_NO_BODY_OR_WRITE")
	}
	if err = f.Service.Revoke(context.Background(), raw, "seat-b"); err == nil {
		t.Fatal("L03_CROSS_SEAT_NO_BODY_OR_WRITE")
	}
	if _, err = f.Service.Resolve(context.Background(), raw, "seat-a"); err != nil {
		t.Fatal("foreign request revoked own session", err)
	}
}

func TestL03PGStaleSessionMatrix(t *testing.T) {
	cases := map[string]string{
		"auth-generation":      `UPDATE np_extconsole_session SET auth_generation=auth_generation+1`,
		"seat-auth-generation": `UPDATE np_extseat SET auth_generation=auth_generation+1 WHERE agent_id='seat-a'`,
		"session-revoked":      `UPDATE np_extconsole_session SET revoked_at=created_at`,
		"seat-revoked":         `UPDATE np_extseat SET revoked_at=created_at WHERE agent_id='seat-a'`,
		"token-revoked":        `UPDATE np_extseat_token SET revoked_at=created_at WHERE seat_id='seat-a'`,
		"token-expired":        `UPDATE np_extseat_token SET expires_at=created_at WHERE seat_id='seat-a'`,
		"agent-suspended":      `UPDATE np_agent SET state='suspended' WHERE id='seat-a'`,
		"owner-disabled":       `UPDATE np_user SET state='disabled' WHERE user_id_lc='owner'`,
		"tenant-changed":       `UPDATE np_external_principal SET tenant_key='FEISHU_ID_FAKE_TEST_d9298a10d1' WHERE id='principal-a'`,
		"issuer-changed":       `UPDATE np_external_principal SET issuer='other' WHERE id='principal-a'`,
		"audience-changed":     `UPDATE np_extseat_token SET audience='https://dw123.ai/mcp' WHERE seat_id='seat-a'`,
		"future-auth-clock":    `UPDATE np_extseat_token SET last_auth_at=last_auth_at+interval '1 hour' WHERE seat_id='seat-a'`,
		"unpaired-generation":  `UPDATE np_extconsole_session SET ag_generation=1`,
	}
	for name, q := range cases {
		t.Run(name, func(t *testing.T) {
			f, _ := fixture(t)
			raw := issue(t, f)
			exec(t, f, q)
			snapshot, err := f.Service.Resolve(context.Background(), raw, "seat-a")
			if err == nil || snapshot.SeatID != "" {
				t.Fatal("L03_STALE_SESSION_DENIED", name)
			}
		})
	}
}

func TestL03PGGroupGenerationExpiryAndDissolution(t *testing.T) {
	for _, name := range []string{"session-generation", "group-generation", "group-expired", "group-dissolved", "target-suspended", "member-removed"} {
		t.Run(name, func(t *testing.T) {
			f, c := fixture(t)
			if err := f.Pair(context.Background(), c.now()); err != nil {
				t.Fatal(err)
			}
			raw := issue(t, f)
			q := map[string]string{"session-generation": `UPDATE np_extconsole_session SET ag_generation=ag_generation+1`, "group-generation": `UPDATE np_extseat SET ag_generation=2 WHERE agent_id='seat-a'`, "group-expired": `UPDATE np_temp_group SET expires_at=created_at`, "group-dissolved": `UPDATE np_temp_group SET dissolved_at=created_at,dissolve_reason='test'`, "target-suspended": `UPDATE np_agent SET state='suspended' WHERE id='target'`, "member-removed": `DELETE FROM np_temp_group_member WHERE role='external'`}[name]
			exec(t, f, q)
			if _, err := f.Service.Resolve(context.Background(), raw, "seat-a"); err == nil {
				t.Fatal("L03_STALE_SESSION_DENIED", name)
			}
		})
	}
}

func TestL03PGNoAutomaticPrincipalAndExplicitSeatOwnership(t *testing.T) {
	f, _ := fixture(t)
	ctx := context.Background()
	proof := f.Proof
	proof.Subject = "unmapped"
	if _, _, err := f.Service.Issue(ctx, proof, "seat-a"); err == nil {
		t.Fatal("L03_NO_INTERNAL_PRINCIPAL_CREATED")
	}
	if _, _, err := f.Service.Issue(ctx, f.Proof, "seat-b"); err == nil {
		t.Fatal("L03_LOGIN_CANNOT_SELECT_FOREIGN_SEAT")
	}
	var users, agents, principals, sessions int
	row, _ := f.Pool.QueryRow(ctx, f.Access, `SELECT (SELECT count(*) FROM np_user),(SELECT count(*) FROM np_agent),(SELECT count(*) FROM np_external_principal),(SELECT count(*) FROM np_extconsole_session)`)
	if err := row.Scan(&users, &agents, &principals, &sessions); err != nil {
		t.Fatal(err)
	}
	if users != 1 || agents != 2 || principals != 2 || sessions != 0 {
		t.Fatal("L03_NO_INTERNAL_PRINCIPAL_CREATED")
	}
}

func TestL03PGCrossTenantLoginDenied(t *testing.T) {
	f, _ := fixture(t)
	proof := f.Proof
	proof.TenantKey = "FEISHU_ID_FAKE_TEST_d9298a10d1"
	_, _, err := f.Service.Issue(context.Background(), proof, "seat-a")
	var sessions int
	row, _ := f.Pool.QueryRow(context.Background(), f.Access, `SELECT count(*) FROM np_extconsole_session`)
	if scanErr := row.Scan(&sessions); scanErr != nil {
		t.Fatal(scanErr)
	}
	if err == nil || sessions != 0 {
		t.Fatal("L03_CROSS_TENANT_LOGIN_DENIED")
	}
}

func TestL03PGRevokeAndRestart(t *testing.T) {
	f, _ := fixture(t)
	raw := issue(t, f)
	copy := *f.Service
	copy.Backend = &extconsole.PG{Pool: f.Pool, Access: f.Access, Groups: f.PG.Groups, Resource: f.PG.Resource, TenantKey: "team", Issuer: "app"}
	if _, err := copy.Resolve(context.Background(), raw, "seat-a"); err != nil {
		t.Fatal(err)
	}
	if err := copy.Revoke(context.Background(), raw, "seat-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Service.Resolve(context.Background(), raw, "seat-a"); err == nil {
		t.Fatal("L03_REVOKED_SESSION_DENIED_AFTER_RESTART")
	}
	if _, err := copy.Resolve(context.Background(), strings.Repeat("a", 32)+"."+strings.Repeat("b", 64), "seat-a"); err == nil {
		t.Fatal("L03_NO_BEARER_COOKIE")
	}
}

func TestL03PGLockWaitMustRecheckDeadline(t *testing.T) {
	f, c := fixture(t)
	raw := issue(t, f)
	ctx := context.Background()
	locked := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- f.Pool.InTx(ctx, f.Access, nil, func(tx repo.Tx) error {
			var id string
			if err := tx.QueryRow(ctx, `SELECT agent_id FROM np_extseat WHERE agent_id='seat-a' FOR UPDATE`).Scan(&id); err != nil {
				return err
			}
			close(locked)
			<-release
			return nil
		})
	}()
	select {
	case <-locked:
	case <-time.After(5 * time.Second):
		t.Fatal("lock not acquired")
	}
	result := make(chan error, 1)
	go func() { _, err := f.Service.Resolve(ctx, raw, "seat-a"); result <- err }()
	// Observe the actual PG lock wait, rather than trusting an arbitrary sleep.
	waiting := false
	until := time.Now().Add(5 * time.Second)
	for time.Now().Before(until) {
		var n int
		row, err := f.Pool.QueryRow(ctx, f.Access, `SELECT count(*) FROM pg_stat_activity WHERE wait_event_type='Lock' AND query LIKE '%FROM np_extseat_token t JOIN np_extseat s%'`)
		if err == nil && row.Scan(&n) == nil && n > 0 {
			waiting = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !waiting {
		close(release)
		<-done
		t.Fatal("real lock wait not observed")
	}
	c.add(12 * time.Hour)
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := <-result; !errors.Is(err, extconsole.ErrDenied) {
		t.Fatal("L03_LOCK_WAIT_EXACT_EXPIRY_DENIED", err)
	}
}
