package tempgroup

import (
	"errors"
	"fmt"
	"github.com/zhangzongchu2019/dingwei/internal/extseat"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"sync"
	"testing"
	"time"
)

func renewalWriteProbe(t *testing.T, f *fixture) {
	t.Helper()
	_, err := f.p.Exec(f.ctx, f.s.Access, `CREATE TABLE renewal_write_probe(kind text);
 CREATE FUNCTION count_renewal_write() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN INSERT INTO renewal_write_probe VALUES(TG_TABLE_NAME); RETURN NEW; END $$;
 CREATE TRIGGER renewal_token AFTER UPDATE ON np_extseat_token FOR EACH ROW EXECUTE FUNCTION count_renewal_write();
 CREATE TRIGGER renewal_group AFTER UPDATE ON np_temp_group FOR EACH ROW EXECUTE FUNCTION count_renewal_write();`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRenew15AuthenticationWriteThrottlePG(t *testing.T) {
	f := newFixture(t)
	raw, a := lifetimeIssue(t, f)
	start := f.now
	lifetimeWant(t, a.ExpiresAt, start.Add(360*time.Hour), "RENEW15_TOKEN")
	lifetimeWant(t, lifetimeGroup(t, f, a), start.Add(360*time.Hour), "RENEW15_GROUP")
	renewalWriteProbe(t, f)
	for _, delta := range []time.Duration{time.Minute, 59 * time.Minute, time.Hour - time.Microsecond} {
		f.now = start.Add(delta)
		if _, err := f.seats.Authenticate(f.ctx, raw); err != nil {
			t.Fatal(err)
		}
	}
	if n := f.scalar(`SELECT count(*) FROM renewal_write_probe`); n != 0 {
		t.Fatalf("RENEW15_THROTTLE early writes=%d", n)
	}
	if n := f.scalar(`SELECT count(*) FROM np_temp_group_use`); n != 0 {
		t.Fatalf("RENEW15_THROTTLE poll event keys=%d", n)
	}
	f.now = start.Add(time.Hour)
	restarted := *f.seats
	restarted.Groups = &Service{Pool: f.p, Access: f.s.Access, Now: func() time.Time { return f.now }}
	f.seats = &restarted
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := f.seats.Authenticate(f.ctx, raw); errs <- err }()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, table := range []string{"np_extseat_token", "np_temp_group"} {
		if n := f.scalar(`SELECT count(*) FROM renewal_write_probe WHERE kind=$1`, table); n != 1 {
			t.Fatalf("RENEW15_THROTTLE %s writes=%d want1", table, n)
		}
	}
	lifetimeWant(t, lifetimeGroup(t, f, a), f.now.Add(360*time.Hour), "RENEW15_AUTH_GROUP")
	lifetimeWant(t, lifetimeTime(t, f, `SELECT expires_at FROM np_extseat_token WHERE id=$1`, a.TokenID), f.now.Add(360*time.Hour), "RENEW15_AUTH_TOKEN")
	fmt.Printf("RENEW15_WRITES polls=19 token=1 group=1 use_keys=0\n")
}

func TestRenew15InternalAcceptedSendAndMessageTTLPG(t *testing.T) {
	f := newFixture(t)
	_, a := lifetimeIssue(t, f)
	start := f.now
	first := lifetimeIncoming(t, f, a, "before-renew")
	f.now = start.Add(2 * time.Hour)
	renewalWriteProbe(t, f)
	second := lifetimeIncoming(t, f, a, "internal-accepted")
	lifetimeWant(t, lifetimeGroup(t, f, a), f.now.Add(360*time.Hour), "RENEW15_INTERNAL")
	lifetimeWant(t, lifetimeTime(t, f, `SELECT expires_at FROM np_extseat_token WHERE id=$1`, a.TokenID), start.Add(360*time.Hour), "internal send does not renew bearer")
	lifetimeWant(t, first.ExpiresAt, start.Add(168*time.Hour), "RENEW15_MESSAGE")
	lifetimeWant(t, second.ExpiresAt, f.now.Add(168*time.Hour), "RENEW15_MESSAGE")
	lifetimeWant(t, lifetimeTime(t, f, `SELECT expires_at FROM np_extseat_inbox WHERE id=$1`, first.DeliveryID), first.ExpiresAt, "RENEW15_MESSAGE stored original")
	f.now = f.now.Add(time.Minute)
	third := lifetimeIncoming(t, f, a, "internal-second")
	if third.DeliveryID == second.DeliveryID {
		t.Fatal("new accepted send deduplicated incorrectly")
	}
	if n := f.scalar(`SELECT count(*) FROM renewal_write_probe WHERE kind='np_temp_group'`); n != 1 {
		t.Fatalf("RENEW15_INTERNAL_THROTTLE writes=%d", n)
	}
	retry := lifetimeIncoming(t, f, a, "internal-accepted")
	if retry.DeliveryID != second.DeliveryID {
		t.Fatal("accepted replay changed delivery")
	}
	if n := f.scalar(`SELECT count(*) FROM np_temp_group_use`); n != 3 {
		t.Fatalf("accepted use keys must remain durable: %d", n)
	}
}

func TestRenew15ExpiredGroupAndReauthenticationDoNotReopenPG(t *testing.T) {
	f := newFixture(t)
	raw, a := lifetimeIssue(t, f)
	start := f.now
	expiry := start.Add(7 * 24 * time.Hour) // Already-persisted pre-upgrade group deadline.
	if _, err := f.p.Exec(f.ctx, f.s.Access, `UPDATE np_temp_group SET expires_at=$1 WHERE code=$2`, expiry, string(a.Group)); err != nil {
		t.Fatal(err)
	}
	f.now = expiry
	if _, err := f.seats.Authenticate(f.ctx, raw); !errors.Is(err, extshared.ErrGroupDissolved) {
		t.Fatalf("RENEW15_EXPIRED auth=%v", err)
	}
	if _, err := f.seats.EnqueueFromHelper(f.ctx, "ha", a.AgentID, "late-internal", "synthetic"); !errors.Is(err, extshared.ErrGroupDissolved) {
		t.Fatalf("RENEW15_EXPIRED incoming=%v", err)
	}
	if _, err := f.seats.Send(f.ctx, a, "ha.alice", "synthetic", "late-external"); !errors.Is(err, extshared.ErrGroupDissolved) {
		t.Fatalf("RENEW15_EXPIRED outgoing=%v", err)
	}
	lifetimeWant(t, lifetimeGroup(t, f, a), expiry, "RENEW15_EXPIRED no revival before scan")
	freshRaw, fresh, _, err := f.seats.Reauthenticate(f.ctx, a.Principal, a.AgentID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.seats.Authenticate(f.ctx, freshRaw); err != nil {
		t.Fatalf("existing routing identity authentication must remain usable: %v", err)
	}
	if _, err = f.seats.Send(f.ctx, fresh, "ha.alice", "synthetic", "after-reauth"); !errors.Is(err, extshared.ErrGroupDissolved) {
		t.Fatalf("RENEW15_EXPIRED reauth restored AG: %v", err)
	}
	lifetimeWant(t, lifetimeGroup(t, f, a), expiry, "RENEW15_EXPIRED reauth does not restore grant")
	if n := f.scalar(`SELECT count(*) FROM np_extseat_inbox`); n != 0 {
		t.Fatalf("expired group accepted messages: %d", n)
	}
}

func TestRenew15DirectRenewalRejectsExpiredDissolvedAndWrongGenerationPG(t *testing.T) {
	for _, kind := range []string{"expired", "dissolved", "generation"} {
		t.Run(kind, func(t *testing.T) {
			f := newFixture(t)
			_, a := lifetimeIssue(t, f)
			g := extseat.Group{Code: a.Group, Generation: a.Generation}
			expiry := lifetimeGroup(t, f, a)
			switch kind {
			case "expired":
				f.now = expiry
			case "dissolved":
				if _, err := f.p.Exec(f.ctx, f.s.Access, `UPDATE np_temp_group SET dissolved_at=$1,dissolve_reason='owner' WHERE code=$2`, f.now, string(a.Group)); err != nil {
					t.Fatal(err)
				}
			case "generation":
				g.Generation++
			}
			err := f.p.InTx(f.ctx, f.s.Access, nil, func(tx repo.Tx) error { return f.s.RenewGroup(f.ctx, tx, g, f.now) })
			if !errors.Is(err, extshared.ErrGroupDissolved) {
				t.Fatalf("RENEW15_NO_REOPEN %s err=%v", kind, err)
			}
			lifetimeWant(t, lifetimeGroup(t, f, a), expiry, "RENEW15_NO_REOPEN unchanged expiry")
		})
	}
}

func TestRenew15LiveLegacyHorizonUpgradesWithoutBulkRewritePG(t *testing.T) {
	f := newFixture(t)
	raw, a := lifetimeIssue(t, f)
	start := f.now
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`UPDATE np_extseat_token SET expires_at=$1 WHERE id=$2`, []any{start.Add(336 * time.Hour), a.TokenID}},
		{`UPDATE np_temp_group SET expires_at=$1 WHERE code=$2`, []any{start.Add(168 * time.Hour), string(a.Group)}},
	} {
		if _, err := f.p.Exec(f.ctx, f.s.Access, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	f.now = start.Add(time.Minute)
	fresh, err := f.seats.Authenticate(f.ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	lifetimeWant(t, fresh.ExpiresAt, f.now.Add(360*time.Hour), "RENEW15_LEGACY token")
	lifetimeWant(t, lifetimeGroup(t, f, a), f.now.Add(360*time.Hour), "RENEW15_LEGACY group")
}

func TestRenew15RoutingIdentityAuthenticationPG(t *testing.T) {
	f := newFixture(t)
	f.seats.ExternalGroups = true
	raw, a := lifetimeIssue(t, f)
	start := f.now
	f.now = start.Add(2 * time.Hour)
	fresh, err := f.seats.Authenticate(f.ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	lifetimeWant(t, fresh.ExpiresAt, f.now.Add(360*time.Hour), "RENEW15_ROUTED_AUTH token")
	lifetimeWant(t, lifetimeGroup(t, f, a), f.now.Add(360*time.Hour), "RENEW15_ROUTED_AUTH group")
}
func TestRenew15RoutedInternalAcceptedSendPG(t *testing.T) {
	f := newFixture(t)
	f.seats.ExternalGroups = true
	_, a := lifetimeIssue(t, f)
	start := f.now
	f.now = start.Add(2 * time.Hour)
	receipt := lifetimeIncoming(t, f, a, "routed-internal")
	lifetimeWant(t, lifetimeGroup(t, f, a), f.now.Add(360*time.Hour), "RENEW15_ROUTED_INTERNAL")
	lifetimeWant(t, receipt.ExpiresAt, f.now.Add(168*time.Hour), "RENEW15_ROUTED_MESSAGE")
	lifetimeWant(t, lifetimeTime(t, f, `SELECT expires_at FROM np_extseat_token WHERE id=$1`, a.TokenID), start.Add(360*time.Hour), "routed internal does not renew bearer")
}

func TestRenew15AuthenticationFailureRollsBackGroupRenewalPG(t *testing.T) {
	f := newFixture(t)
	raw, a := lifetimeIssue(t, f)
	start := f.now
	f.now = start.Add(2 * time.Hour)
	if _, err := f.p.Exec(f.ctx, f.s.Access, `CREATE FUNCTION reject_renewal_token() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic token renewal failure'; END $$; CREATE TRIGGER reject_renewal_token BEFORE UPDATE ON np_extseat_token FOR EACH ROW EXECUTE FUNCTION reject_renewal_token();`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.seats.Authenticate(f.ctx, raw); err == nil {
		t.Fatal("RENEW15_ATOMIC accepted failed token renewal")
	}
	lifetimeWant(t, lifetimeGroup(t, f, a), start.Add(360*time.Hour), "RENEW15_ATOMIC group rollback")
	lifetimeWant(t, lifetimeTime(t, f, `SELECT expires_at FROM np_extseat_token WHERE id=$1`, a.TokenID), start.Add(360*time.Hour), "RENEW15_ATOMIC token rollback")
}
