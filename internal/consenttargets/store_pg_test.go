package consenttargets

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store/migrate"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

type fixture struct {
	s   *Store
	ctx context.Context
	t   *testing.T
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	p := pgtest.Pool(t)
	ctx := context.Background()
	if _, err := migrate.Migrate(ctx, p, migrate.HubDomains()); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC)
	access, err := repo.NewAccessCtx("test", "live-consent-policy-fixture")
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{&Store{Pool: p, Access: access, Now: func() time.Time { return at }}, ctx, t}
	f.exec(`INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at)
VALUES ('admin','admin','ad','ad','platform_admin','active',$1),('manager','manager','mg','mg','manager','active',$1),('disabled','disabled','ds','ds','platform_admin','disabled',$1),('owner','owner','ow','ow','member','active',$1)`, at)
	for i := 0; i < 65; i++ {
		f.exec(`INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES($1,'owner',$2,$2,'selfhost','active',$3)`, fmt.Sprintf("agent-%02d", i), fmt.Sprintf("agent%d", i), at)
	}
	return f
}
func (f *fixture) exec(query string, args ...any) {
	f.t.Helper()
	if _, err := f.s.Pool.Exec(f.ctx, f.s.Access, query, args...); err != nil {
		f.t.Fatal(err)
	}
}
func (f *fixture) count(query string, args ...any) int {
	f.t.Helper()
	r, err := f.s.Pool.QueryRow(f.ctx, f.s.Access, query, args...)
	if err != nil {
		f.t.Fatal(err)
	}
	var n int
	if err = r.Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}
func (f *fixture) read(tenant string) Policy {
	f.t.Helper()
	p, e := f.s.Read(f.ctx, tenant)
	if e != nil {
		f.t.Fatal(e)
	}
	return p
}
func (f *fixture) replace(tenant string, rev int64, ids ...string) Policy {
	f.t.Helper()
	p, e := f.s.Replace(f.ctx, "admin", tenant, rev, ids, "approved")
	if e != nil {
		f.t.Fatal(e)
	}
	return p
}

func TestLiveTargetsCapacityConstantAndAtomicRejection(t *testing.T) {
	if MaxTargets != 64 {
		t.Fatalf("reviewed tenant cap changed: %d", MaxTargets)
	}
	f := newFixture(t)
	ids := []string{}
	for i := 0; i < 64; i++ {
		ids = append(ids, fmt.Sprintf("agent-%02d", i))
	}
	p := f.replace("tenant-a", 0, ids...)
	if p.Revision != 1 || len(p.Targets) != 64 {
		t.Fatalf("64 targets not accepted: %+v", p)
	}
	_, err := f.s.Replace(f.ctx, "admin", "tenant-a", 1, append(ids, "agent-64"), "over cap")
	if !errors.Is(err, ErrCapacity) {
		t.Fatalf("65th target not rejected with fixed error: %v", err)
	}
	code, hint := PublicError(err)
	if code != "consent_targets_full" || !strings.Contains(hint, "64") {
		t.Fatalf("capacity error not visible: %s %s", code, hint)
	}
	after := f.read("tenant-a")
	if after.Revision != 1 || len(after.Targets) != 64 {
		t.Fatalf("capacity rejection mutated policy: %+v", after)
	}
	if f.count(`SELECT count(*) FROM np_consent_target_audit WHERE tenant_key='FEISHU_ID_FAKE_TEST_80a707af7d' AND operation='denied'`) != 1 {
		t.Fatal("capacity denial audit missing")
	}
	// DDL independently caps 64 rows even if application count protection is lost.
	if _, err = f.s.Pool.Exec(f.ctx, f.s.Access, `INSERT INTO np_consent_target_member(tenant_key,agent_id,position) VALUES('tenant-a','agent-64',65)`); err == nil {
		t.Fatal("database admitted a 65th policy slot")
	}
}

func TestLiveTargetsTenantIsolationRevisionAndEmptyState(t *testing.T) {
	f := newFixture(t)
	if p := f.read("tenant-a"); p.Initialized || p.Revision != 0 || len(p.Targets) != 0 {
		t.Fatalf("missing policy did not preserve manual state: %+v", p)
	}
	f.replace("tenant-a", 0, "agent-00")
	f.replace("tenant-b", 0, "agent-01")
	for tenant, id := range map[string]string{"tenant-a": "agent-00", "tenant-b": "agent-01"} {
		p := f.read(tenant)
		if len(p.Targets) != 1 || p.Targets[0].AgentID != id {
			t.Fatalf("tenant policy leaked: %s %+v", tenant, p)
		}
	}
	if _, err := f.s.Replace(f.ctx, "admin", "tenant-a", 0, []string{"agent-02"}, "stale"); !errors.Is(err, ErrRevision) {
		t.Fatalf("stale revision accepted: %v", err)
	}
	p := f.replace("tenant-a", 1)
	if !p.Initialized || p.Revision != 2 || len(p.Targets) != 0 {
		t.Fatalf("explicit empty confused with uninitialized: %+v", p)
	}
	if len(f.read("tenant-b").Targets) != 1 {
		t.Fatal("tenant replacement deleted another tenant's targets")
	}
	// Duplicates are a visible invalid request, not silently deduplicated.
	if _, err := f.s.Replace(f.ctx, "admin", "tenant-a", 2, []string{"agent-00", "agent-00"}, "duplicate"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("duplicate ID accepted: %v", err)
	}
}

func TestLiveTargetsRoleRecheckAndAuditFailClosed(t *testing.T) {
	f := newFixture(t)
	for _, actor := range []string{"manager", "disabled", "missing"} {
		if _, err := f.s.Replace(f.ctx, actor, "tenant-a", 0, []string{"agent-00"}, "attempt"); !errors.Is(err, ErrForbidden) {
			t.Fatalf("non active platform_admin changed policy: %s %v", actor, err)
		}
	}
	if f.read("tenant-a").Initialized {
		t.Fatal("denied actor initialized policy")
	}
	if f.count(`SELECT count(*) FROM np_consent_target_audit WHERE operation='denied'`) != 3 {
		t.Fatal("role denials not security-audited")
	}
	// Simulate an earlier successful HTTP authorization followed by role demotion.
	f.exec(`UPDATE np_user SET type='manager' WHERE user_id_lc='admin'`)
	if _, err := f.s.Replace(f.ctx, "admin", "tenant-a", 0, nil, "stale HTTP role"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("transaction trusted stale HTTP role: %v", err)
	}
	f.exec(`UPDATE np_user SET type='platform_admin' WHERE user_id_lc='admin'`)
	f.replace("tenant-a", 0, "agent-00")
	f.exec(`ALTER TABLE np_consent_target_audit ADD CONSTRAINT reject_policy_audit CHECK(operation<>'replace') NOT VALID`)
	if _, err := f.s.Replace(f.ctx, "admin", "tenant-a", 1, []string{"agent-01"}, "audit unavailable"); err == nil {
		t.Fatal("policy committed without audit")
	}
	p := f.read("tenant-a")
	if p.Revision != 1 || len(p.Targets) != 1 || p.Targets[0].AgentID != "agent-00" {
		t.Fatalf("audit failure did not roll back policy and revision: %+v", p)
	}
	for _, q := range []string{`UPDATE np_consent_target_audit SET reason='rewritten'`, `DELETE FROM np_consent_target_audit`, `TRUNCATE np_consent_target_audit`} {
		if _, err := f.s.Pool.Exec(f.ctx, f.s.Access, q); err == nil {
			t.Fatalf("audit not append-only: %s", q)
		}
	}
}

func TestLiveTargetsSeedAtomicIdempotentAndDoesNotOverwriteAdmin(t *testing.T) {
	f := newFixture(t)
	// Sorted a-valid is tentatively written before z-invalid; all must roll back.
	err := f.s.Seed(f.ctx, map[string][]string{"a-valid": {"agent0.ow"}, "z-invalid": {"absent.ow"}})
	if !errors.Is(err, ErrTarget) || f.read("a-valid").Initialized || f.count(`SELECT count(*) FROM np_consent_target_audit`) != 0 {
		t.Fatalf("partial seed committed: %v", err)
	}
	seeds := map[string][]string{"tenant-a": {"agent0.ow"}, "tenant-empty": {}}
	if err = f.s.Seed(f.ctx, seeds); err != nil {
		t.Fatal(err)
	}
	n := f.count(`SELECT count(*) FROM np_consent_target_audit`)
	if err = f.s.Seed(f.ctx, seeds); err != nil {
		t.Fatal(err)
	}
	if f.count(`SELECT count(*) FROM np_consent_target_audit`) != n || f.read("tenant-a").Revision != 1 {
		t.Fatal("seed replay changed revision or duplicated audit")
	}
	p := f.replace("tenant-a", 1)
	if err = f.s.Seed(f.ctx, seeds); err != nil {
		t.Fatal(err)
	}
	after := f.read("tenant-a")
	if after.Revision != p.Revision || len(after.Targets) != 0 || after.Source != "admin" {
		t.Fatalf("seed overwrote explicit admin empty policy: %+v", after)
	}
	if !f.read("tenant-empty").Initialized {
		t.Fatal("empty seed confused with absent seed")
	}
	if err = f.s.Seed(f.ctx, map[string][]string{"tenant-dup": {"agent0.ow", "AGENT0.OW"}}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("duplicate canonical seed accepted: %v", err)
	}
}

func TestLiveTargetsStableIDAndCurrentIdentity(t *testing.T) {
	f := newFixture(t)
	f.replace("tenant-a", 0, "agent-00")
	f.exec(`UPDATE np_agent SET state='revoked' WHERE id='agent-00'`)
	f.exec(`INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES('replacement','owner','agent0','agent0','selfhost','active',$1)`, f.s.now())
	p := f.read("tenant-a")
	if len(p.Targets) != 1 || p.Targets[0].AgentID != "agent-00" || p.Targets[0].Available {
		t.Fatalf("same-name replacement inherited eligibility: %+v", p)
	}
	if _, err := f.s.Replace(f.ctx, "admin", "tenant-b", 0, []string{"agent-00"}, "revoked"); !errors.Is(err, ErrTarget) {
		t.Fatalf("revoked target accepted: %v", err)
	}
	f.exec(`UPDATE np_agent SET state='suspended' WHERE id='agent-01'`)
	if _, err := f.s.Replace(f.ctx, "admin", "tenant-b", 0, []string{"agent-01"}, "suspended"); !errors.Is(err, ErrTarget) {
		t.Fatalf("inactive target accepted: %v", err)
	}
	f.exec(`INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES('external','owner','ext','ext','external','active',$1)`, f.s.now())
	if _, err := f.s.Replace(f.ctx, "admin", "tenant-b", 0, []string{"external"}, "external"); !errors.Is(err, ErrTarget) {
		t.Fatalf("external target accepted: %v", err)
	}
	f.exec(`UPDATE np_user SET state='disabled' WHERE user_id_lc='owner'`)
	if _, err := f.s.Replace(f.ctx, "admin", "tenant-b", 0, []string{"agent-02"}, "disabled owner"); !errors.Is(err, ErrTarget) {
		t.Fatalf("inactive owner target accepted: %v", err)
	}
}

func TestLiveTargetsConcurrentCASAndCrossHubFreshness(t *testing.T) {
	f := newFixture(t)
	other := &Store{Pool: f.s.Pool, Access: f.s.Access, Now: f.s.Now}
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for i, store := range []*Store{f.s, other} {
		wg.Add(1)
		go func(i int, s *Store) {
			defer wg.Done()
			<-start
			_, err := s.Replace(f.ctx, "admin", "tenant-a", 0, []string{fmt.Sprintf("agent-%02d", i)}, "concurrent")
			results <- err
		}(i, store)
	}
	close(start)
	wg.Wait()
	close(results)
	ok, stale := 0, 0
	for err := range results {
		if err == nil {
			ok++
		} else if errors.Is(err, ErrRevision) {
			stale++
		} else {
			t.Fatal(err)
		}
	}
	if ok != 1 || stale != 1 {
		t.Fatalf("concurrent CAS lost update: ok=%d stale=%d", ok, stale)
	}
	p, err := other.Read(f.ctx, "tenant-a")
	if err != nil || p.Revision != 1 || len(p.Targets) != 1 {
		t.Fatalf("second Hub stale after commit: %+v %v", p, err)
	}
	if _, err = f.s.Replace(f.ctx, "admin", "tenant-a", 1, []string{"agent-02"}, "next"); err != nil {
		t.Fatal(err)
	}
	p, err = other.Read(f.ctx, "tenant-a")
	if err != nil || p.Revision != 2 || p.Targets[0].AgentID != "agent-02" {
		t.Fatalf("second Hub retained startup cache: %+v %v", p, err)
	}
}

func TestLiveTargetsPGFailureDoesNotBecomeManualOrEmpty(t *testing.T) {
	f := newFixture(t)
	f.replace("tenant-a", 0, "agent-00")
	f.exec(`ALTER TABLE np_consent_target_policy RENAME TO unavailable_policy`)
	p, err := f.s.Read(f.ctx, "tenant-a")
	if err == nil || p.Initialized || p.Tenant != "" || len(p.Targets) != 0 {
		t.Fatalf("PG failure became a valid manual/empty policy: %+v %v", p, err)
	}
	code, _ := PublicError(err)
	if code != "consent_targets_store_unavailable" {
		t.Fatalf("raw PG error leaked to public code: %s", code)
	}
}

func TestLiveTargetsAdminReadRechecksCurrentRolePG(t *testing.T) {
	f := newFixture(t)
	f.replace("tenant-a", 0, "agent-00")
	if p, err := f.s.ReadForAdmin(f.ctx, "admin", "tenant-a"); err != nil || len(p.Targets) != 1 {
		t.Fatalf("active administrator read denied: %v", err)
	}
	for _, actor := range []string{"manager", "disabled", "missing"} {
		if _, err := f.s.ReadForAdmin(f.ctx, actor, "tenant-a"); !errors.Is(err, ErrForbidden) {
			t.Fatalf("nonadmin read policy inside PG: actor=%s err=%v", actor, err)
		}
	}
	f.exec(`UPDATE np_user SET type='manager' WHERE user_id_lc='admin'`)
	if _, err := f.s.ReadForAdmin(f.ctx, "admin", "tenant-a"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("read transaction trusted stale role: %v", err)
	}
}
