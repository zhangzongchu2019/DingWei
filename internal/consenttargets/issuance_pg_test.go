package consenttargets

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

func TestLiveTargetsIssuanceHookOnlyNeeds0117ReadPermissionsPG(t *testing.T) {
	f := newFixture(t)
	f.replace("tenant-a", 0, "agent-00")
	role := fmt.Sprintf("consent_hook_%d", time.Now().UnixNano())
	f.exec(`CREATE ROLE ` + role + ` NOLOGIN`)
	f.exec(`GRANT USAGE ON SCHEMA public TO ` + role)
	f.exec(`GRANT SELECT ON np_consent_target_policy,np_consent_target_member TO ` + role)
	t.Cleanup(func() { f.exec(`DROP OWNED BY ` + role); f.exec(`DROP ROLE ` + role) })
	ctx := WithBinding(f.ctx, Binding{Known: true, Tenant: "tenant-a", Initialized: true, Revision: 1, TargetID: "agent-00"})
	err := f.s.Pool.InTx(ctx, f.s.Access, nil, func(tx repo.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL ROLE `+role); err != nil {
			return err
		}
		return f.s.GuardTx(ctx, tx, "tenant-a", "agent-00")
	})
	if err != nil {
		t.Fatalf("read-only 0117 hook accessed identity/dedup/credential tables or wrote policy: %v", err)
	}
}

func guard(f *fixture, b Binding, tenant, target string) error {
	ctx := WithBinding(f.ctx, b)
	return f.s.Pool.InTx(ctx, f.s.Access, nil, func(tx repo.Tx) error { return f.s.GuardTx(ctx, tx, tenant, target) })
}

func TestLiveTargetsWritersLockIdentityBeforePolicyPG(t *testing.T) {
	for _, mode := range []string{"replace", "seed"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			b := Binding{Known: true, Tenant: "tenant-a", TargetID: "agent-00"}
			if mode == "replace" {
				f.replace("tenant-a", 0, "agent-00")
				b.Initialized, b.Revision = true, 1
			}
			ctx, cancel := context.WithTimeout(WithBinding(f.ctx, b), 5*time.Second)
			defer cancel()
			ownerLocked, finish := make(chan struct{}), make(chan struct{})
			defer func() {
				select {
				case <-finish:
				default:
					close(finish)
				}
			}()
			issuerDone := make(chan error, 1)
			go func() {
				issuerDone <- f.s.Pool.InTx(ctx, f.s.Access, nil, func(tx repo.Tx) error {
					if _, err := tx.Exec(ctx, `SELECT state FROM np_user WHERE user_id_lc='owner' FOR UPDATE`); err != nil {
						return err
					}
					close(ownerLocked)
					select {
					case <-finish:
					case <-ctx.Done():
						return ctx.Err()
					}
					return f.s.GuardTx(ctx, tx, "tenant-a", "agent-00")
				})
			}()
			select {
			case <-ownerLocked:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			writerDone := make(chan error, 1)
			go func() {
				if mode == "seed" {
					writerDone <- f.s.Seed(ctx, map[string][]string{"tenant-a": {"agent0.ow"}})
					return
				}
				_, err := f.s.Replace(ctx, "admin", "tenant-a", 1, []string{"agent-00"}, "same identity")
				writerDone <- err
			}()
			deadline := time.Now().Add(2 * time.Second)
			for f.count(`SELECT count(*) FROM pg_locks WHERE locktype='transactionid' AND NOT granted`) == 0 {
				select {
				case err := <-writerDone:
					t.Fatalf("writer did not validate/lock active target identity: %v", err)
				default:
				}
				if time.Now().After(deadline) {
					t.Fatal("did not observe writer waiting for issuance owner row")
				}
				time.Sleep(5 * time.Millisecond)
			}
			close(finish)
			if err := <-issuerDone; err != nil {
				t.Fatalf("policy/identity lock inversion blocked final issuance fence: %v", err)
			}
			if err := <-writerDone; err != nil {
				t.Fatalf("policy writer failed after ordered issuance commit: %v", err)
			}
		})
	}
}
func TestLiveTargetsIssuanceBindingAndEmptyManualBoundariesPG(t *testing.T) {
	f := newFixture(t)
	manual := Binding{Known: true, Tenant: "tenant-a", TargetID: "agent-00"}
	if err := guard(f, manual, "tenant-a", "agent-00"); err != nil {
		t.Fatalf("uninitialized manual flow lost: %v", err)
	}
	f.replace("tenant-a", 0, "agent-00", "agent-01")
	if err := guard(f, manual, "tenant-a", "agent-00"); !errors.Is(err, ErrRevision) {
		t.Fatalf("policy initialized after manual form but old form issued: %v", err)
	}
	b := Binding{Known: true, Tenant: "tenant-a", Initialized: true, Revision: 1, TargetID: "agent-00"}
	if err := guard(f, b, "tenant-a", "agent-00"); err != nil {
		t.Fatal(err)
	}
	if err := guard(f, b, "tenant-a", "agent-01"); !errors.Is(err, ErrTarget) {
		t.Fatalf("different approved stable target replaced bound selection: %v", err)
	}
	if err := guard(f, b, "tenant-b", "agent-00"); !errors.Is(err, ErrRevision) {
		t.Fatalf("principal tenant bypass: %v", err)
	}
	if err := guard(f, Binding{}, "tenant-a", "agent-00"); !errors.Is(err, ErrRevision) {
		t.Fatalf("missing server policy binding issued: %v", err)
	}
	f.replace("tenant-a", 1)
	if err := guard(f, b, "tenant-a", "agent-00"); !errors.Is(err, ErrRevision) {
		t.Fatalf("removed target old revision issued: %v", err)
	}
	b.Revision = 2
	if err := guard(f, b, "tenant-a", "agent-00"); !errors.Is(err, ErrTarget) {
		t.Fatalf("explicit empty accepted internal target: %v", err)
	}
	b.TargetID = ""
	if err := guard(f, b, "tenant-a", ""); err != nil {
		t.Fatalf("explicit empty blocked no-target/restore path: %v", err)
	}
}

func TestLiveTargetsIssuanceHoldsPolicyUntilCommitPG(t *testing.T) {
	f := newFixture(t)
	f.replace("tenant-a", 0, "agent-00")
	b := Binding{Known: true, Tenant: "tenant-a", Initialized: true, Revision: 1, TargetID: "agent-00"}
	ctx, cancel := context.WithTimeout(WithBinding(f.ctx, b), 5*time.Second)
	defer cancel()
	entered, release := make(chan struct{}), make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	guardDone := make(chan error, 1)
	go func() {
		guardDone <- f.s.Pool.InTx(ctx, f.s.Access, nil, func(tx repo.Tx) error {
			if err := f.s.GuardTx(ctx, tx, "tenant-a", "agent-00"); err != nil {
				return err
			}
			close(entered)
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()
	select {
	case <-entered:
	case err := <-guardDone:
		t.Fatalf("issuance guard did not enter: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	updated := make(chan error, 1)
	go func() {
		_, err := f.s.Replace(ctx, "admin", "tenant-a", 1, nil, "remove while issuing")
		updated <- err
	}()
	// Observe an actual blocked advisory lock, not a scheduling sleep claiming
	// that two database transactions overlapped.
	deadline := time.Now().Add(2 * time.Second)
	for f.count(`SELECT count(*) FROM pg_locks WHERE locktype='advisory' AND NOT granted`) == 0 {
		select {
		case err := <-updated:
			t.Fatalf("policy changed before issuance transaction committed: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("did not observe writer waiting on live issuance policy")
		}
		time.Sleep(5 * time.Millisecond)
	}
	select {
	case err := <-updated:
		t.Fatalf("writer passed shared issuance fence: %v", err)
	default:
	}
	close(release)
	if err := <-guardDone; err != nil {
		t.Fatal(err)
	}
	if err := <-updated; err != nil {
		t.Fatal(err)
	}
	if p := f.read("tenant-a"); p.Revision != 2 || len(p.Targets) != 0 {
		t.Fatalf("writer did not commit after issuance: %+v", p)
	}
	if err := guard(f, b, "tenant-a", "agent-00"); !errors.Is(err, ErrRevision) {
		t.Fatalf("later issuance ignored committed removal: %v", err)
	}
}

func TestLiveTargetsIssuanceStorageFaultHasUnavailableClassPG(t *testing.T) {
	f := newFixture(t)
	f.replace("tenant-a", 0, "agent-00")
	b := Binding{Known: true, Tenant: "tenant-a", Initialized: true, Revision: 1, TargetID: "agent-00"}
	f.exec(`ALTER TABLE np_consent_target_member RENAME TO policy_member_offline`)
	if err := guard(f, b, "tenant-a", "agent-00"); !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrTarget) {
		t.Fatalf("policy transaction storage fault became target rejection: %v", err)
	}
}
