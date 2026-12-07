package repotree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

type grantFixture struct {
	store *GrantStore
	pool  *repo.Pool
	admin repo.AccessCtx
	now   time.Time
}

func newGrantFixture(t *testing.T) *grantFixture {
	t.Helper()
	ctx := context.Background()
	access, err := repo.NewAccessCtx("tenant-test", "admin")
	if err != nil {
		t.Fatal(err)
	}
	dsn := pgtest.DSN(t)
	bootstrap, err := repo.OpenPG(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bootstrap.Close() })
	schema := fmt.Sprintf("repo_grants_%d", time.Now().UnixNano())
	if _, err = bootstrap.Exec(ctx, access, `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = bootstrap.Exec(context.Background(), access, `DROP SCHEMA `+schema+` CASCADE`) })
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	pool, err := repo.OpenPG(ctx, dsn+sep+"search_path="+schema, repo.MaxOpenConns(16), repo.MaxIdleConns(16))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	for _, path := range []string{
		"../store/migrate/migrations/0100_identity_baseline.sql",
		"../store/migrate/migrations/0105_extseat.sql",
		"../store/migrate/migrations/0106_tempgroup.sql",
		"../store/migrate/migrations/0123_repo_grants.sql",
	} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = pool.Exec(ctx, access, string(raw)); err != nil {
			t.Fatalf("apply %s: %v", path, err)
		}
	}
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	for _, u := range []struct{ id, role string }{{"admin", "platform_admin"}, {"member", "member"}, {"extowner", "member"}} {
		if _, err = pool.Exec(ctx, access, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at) VALUES($1,$1,$1,$1,$2,'active',$3)`, u.id, u.role, now); err != nil {
			t.Fatal(err)
		}
	}
	for _, a := range []struct{ id, owner, origin string }{{"agent-internal", "member", "selfhost"}, {"agent-other", "member", "selfhost"}, {"agent-target", "admin", "selfhost"}, {"agent-external", "extowner", "external"}} {
		if _, err = pool.Exec(ctx, access, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES($1,$2,$1,$1,$3,'active',$4)`, a.id, a.owner, a.origin, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = pool.Exec(ctx, access, `INSERT INTO np_external_principal(id,provider,tenant_key,issuer,subject,display_name,owner_lc,created_at) VALUES('external-principal','feishu','tenant-ext','issuer','subject','External','extowner',$1)`, now); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, access, `INSERT INTO np_extseat(agent_id,principal_id,short_name,ag_code,ag_generation,created_at) VALUES('agent-external','external-principal','ext','AG1',1,$1)`, now); err != nil {
		t.Fatal(err)
	}
	var seq int64
	seqRow, err := pool.QueryRow(ctx, access, `SELECT nextval('np_temp_group_sequence')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = seqRow.Scan(&seq); err != nil {
		t.Fatal(err)
	}
	code := fmt.Sprintf("AG%d", seq)
	if _, err = pool.Exec(ctx, access, `INSERT INTO np_temp_group(code,seq,created_by,created_by_union,created_by_display,owner_lc,external_agent_id,target_agent_id,created_at,expires_at) VALUES($1,$2,'external-principal','','External','extowner','agent-external','agent-target',$3,$4)`, code, seq, now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	for _, m := range []struct{ agent, role string }{{"agent-external", "external"}, {"agent-internal", "internal"}} {
		if _, err = pool.Exec(ctx, access, `INSERT INTO np_temp_group_member(code,agent_id,role,created_at) VALUES($1,$2,$3,$4)`, code, m.agent, m.role, now); err != nil {
			t.Fatal(err)
		}
	}
	return &grantFixture{store: &GrantStore{Pool: pool}, pool: pool, admin: access, now: now}
}

func (f *grantFixture) count(table string, dst *int) error {
	if table != "repo_grants" && table != "repo_grant_audit" {
		return errors.New("invalid fixture table")
	}
	row, err := f.pool.QueryRow(context.Background(), f.admin, `SELECT count(*) FROM `+table)
	if err != nil {
		return err
	}
	return row.Scan(dst)
}

func (f *grantFixture) directGrant() Grant {
	return Grant{RepoID: "dingwei", SubjectKind: "principal", SubjectID: "member", Permission: "read"}
}
func (f *grantFixture) groupGrant() Grant {
	return Grant{RepoID: "dingwei", SubjectKind: "group", SubjectID: "AG1", SubjectGeneration: 1, Permission: "read"}
}
func (f *grantFixture) authorize(actor Actor) error {
	return f.store.Authorize(context.Background(), actor, "dingwei", f.now.Add(time.Minute))
}
func internalActor() Actor { return Actor{PrincipalID: "member", TenantKey: "FEISHU_ID_FAKE_TEST_15b07900ef"} }
func externalActor() Actor {
	return Actor{PrincipalID: "external-principal", TenantKey: "FEISHU_ID_FAKE_TEST_5df9eefd38", AgentID: "agent-external", External: true}
}

func TestPGGrantDefaultZeroAndDirectLifecycle(t *testing.T) {
	f := newGrantFixture(t)
	ctx := context.Background()
	if err := f.authorize(internalActor()); !errors.Is(err, ErrForbidden) {
		t.Fatalf("default grant is not zero: %v", err)
	}
	if _, err := f.store.Grant(ctx, f.admin, f.directGrant(), "grant-1", f.now); err != nil {
		t.Fatal(err)
	}
	if err := f.authorize(internalActor()); err != nil {
		t.Fatal("direct principal grant denied", err)
	}
	if err := f.store.Revoke(ctx, f.admin, f.directGrant(), "revoke-1", f.now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.authorize(internalActor()); !errors.Is(err, ErrForbidden) {
		t.Fatal("revoked direct grant still authorizes", err)
	}
	if _, err := f.store.Grant(ctx, f.admin, f.directGrant(), "grant-2", f.now.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := f.authorize(internalActor()); err != nil {
		t.Fatal("regrant failed", err)
	}
	var audits int
	if err := f.count("repo_grant_audit", &audits); err != nil || audits != 3 {
		t.Fatal("grant/revoke/regrant audit", audits, err)
	}
	if _, err := f.pool.Exec(ctx, f.admin, `UPDATE repo_grant_audit SET request_id='rewrite'`); err == nil {
		t.Fatal("audit UPDATE was accepted")
	}
	if _, err := f.pool.Exec(ctx, f.admin, `DELETE FROM repo_grant_audit`); err == nil {
		t.Fatal("audit DELETE was accepted")
	}
}

func TestPGGrantAdminAndSubjectValidation(t *testing.T) {
	f := newGrantFixture(t)
	member, _ := repo.NewAccessCtx("tenant-test", "member")
	if _, err := f.store.Grant(context.Background(), member, f.directGrant(), "forbidden", f.now); !errors.Is(err, ErrForbidden) {
		t.Fatal("non-admin granted", err)
	}
	missing := f.directGrant()
	missing.SubjectID = "missing"
	if _, err := f.store.Grant(context.Background(), f.admin, missing, "missing", f.now); !errors.Is(err, ErrNotFound) {
		t.Fatal("unknown subject accepted", err)
	}
	bad := f.groupGrant()
	bad.SubjectGeneration = 2
	if _, err := f.store.Grant(context.Background(), f.admin, bad, "wrong-generation", f.now); !errors.Is(err, ErrConflict) {
		t.Fatal("wrong AG generation accepted", err)
	}
}

func TestPGGrantPrincipalValidityAndExternalSeat(t *testing.T) {
	f := newGrantFixture(t)
	ctx := context.Background()
	external := Grant{RepoID: "dingwei", SubjectKind: "principal", SubjectID: "external-principal", Permission: "read"}
	if _, err := f.store.Grant(ctx, f.admin, external, "external-grant", f.now); err != nil {
		t.Fatal(err)
	}
	if err := f.authorize(externalActor()); err != nil {
		t.Fatal("valid external principal denied", err)
	}
	wrongTenant := externalActor()
	wrongTenant.TenantKey = "FEISHU_ID_FAKE_TEST_15b07900ef"
	if err := f.authorize(wrongTenant); !errors.Is(err, ErrForbidden) {
		t.Fatal("tenant mismatch accepted", err)
	}
	wrongSeat := externalActor()
	wrongSeat.AgentID = "agent-target"
	if err := f.authorize(wrongSeat); !errors.Is(err, ErrForbidden) {
		t.Fatal("wrong seat accepted", err)
	}
	if _, err := f.pool.Exec(ctx, f.admin, `UPDATE np_extseat SET revoked_at=$1 WHERE agent_id='agent-external'`, f.now); err != nil {
		t.Fatal(err)
	}
	if err := f.authorize(externalActor()); !errors.Is(err, ErrForbidden) {
		t.Fatal("revoked seat accepted", err)
	}
	if _, err := f.pool.Exec(ctx, f.admin, `UPDATE np_user SET state='disabled' WHERE user_id_lc='member'`); err != nil {
		t.Fatal(err)
	}
	if err := f.authorize(internalActor()); !errors.Is(err, ErrForbidden) {
		t.Fatal("disabled principal accepted", err)
	}
}

func TestPGGrantExternalSeatMustMatchCurrentAGGeneration(t *testing.T) {
	f := newGrantFixture(t)
	if _, err := f.store.Grant(context.Background(), f.admin, f.groupGrant(), "group-grant-seat-binding", f.now); err != nil {
		t.Fatal(err)
	}
	if err := f.authorize(externalActor()); err != nil {
		t.Fatal("valid external AG member denied", err)
	}
	if _, err := f.pool.Exec(context.Background(), f.admin, `UPDATE np_extseat SET ag_code='AG-other',ag_generation=9 WHERE agent_id='agent-external'`); err != nil {
		t.Fatal(err)
	}
	if err := f.authorize(externalActor()); !errors.Is(err, ErrForbidden) {
		t.Fatal("seat rebound to another AG retained the old AG grant", err)
	}
}

func TestPGGrantAGGenerationMembershipExpiryAndDissolution(t *testing.T) {
	f := newGrantFixture(t)
	ctx := context.Background()
	if _, err := f.store.Grant(ctx, f.admin, f.groupGrant(), "group-grant", f.now); err != nil {
		t.Fatal(err)
	}
	for name, actor := range map[string]Actor{"internal": internalActor(), "external": externalActor()} {
		if err := f.authorize(actor); err != nil {
			t.Fatalf("%s AG member denied: %v", name, err)
		}
	}
	narrowed := internalActor()
	narrowed.AgentID = "agent-other"
	if err := f.authorize(narrowed); !errors.Is(err, ErrForbidden) {
		t.Fatal("non-member agent accepted", err)
	}
	for _, tc := range []struct {
		name string
		sql  string
	}{
		{"expired", `UPDATE np_temp_group SET expires_at=$1 WHERE code='AG1'`},
		{"dissolved", `UPDATE np_temp_group SET dissolved_at=$1,dissolve_reason='test' WHERE code='AG1'`},
		{"generation", `UPDATE repo_grants SET subject_generation=2 WHERE subject_kind='group' AND subject_id='AG1'`},
		{"seat_agent_revoked", `UPDATE np_agent SET state='revoked',revoked_at=$1 WHERE id='agent-internal'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []any{}
			if strings.Contains(tc.sql, "$1") {
				args = append(args, f.now)
			}
			if _, err := f.pool.Exec(ctx, f.admin, tc.sql, args...); err != nil {
				t.Fatal(err)
			}
			if err := f.authorize(internalActor()); !errors.Is(err, ErrForbidden) {
				t.Fatal("invalid AG still authorizes internal member", err)
			}
			externalErr := f.authorize(externalActor())
			if tc.name == "seat_agent_revoked" {
				if externalErr != nil {
					t.Fatal("unrelated internal seat revocation affected external member", externalErr)
				}
			} else if !errors.Is(externalErr, ErrForbidden) {
				t.Fatal("invalid AG still authorizes external member", externalErr)
			}
		})
		// Each case gets an independent authoritative state by repairing all fields.
		if _, err := f.pool.Exec(ctx, f.admin, `UPDATE np_temp_group SET expires_at=$1,dissolved_at=NULL,dissolve_reason='' WHERE code='AG1'`, f.now.Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		if _, err := f.pool.Exec(ctx, f.admin, `UPDATE np_agent SET state='active',revoked_at=NULL WHERE id='agent-internal'`); err != nil {
			t.Fatal(err)
		}
		if _, err := f.pool.Exec(ctx, f.admin, `UPDATE repo_grants SET subject_generation=1 WHERE subject_kind='group' AND subject_id='AG1'`); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPGGrantConcurrentIdempotency(t *testing.T) {
	f := newGrantFixture(t)
	const n = 12
	start := make(chan struct{})
	errs := make(chan error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, err := f.store.Grant(context.Background(), f.admin, f.directGrant(), fmt.Sprintf("concurrent-%d", i), f.now)
			errs <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal("concurrent idempotent grant", err)
		}
	}
	var grants, audits int
	if err := f.count("repo_grants", &grants); err != nil {
		t.Fatal(err)
	}
	if err := f.count("repo_grant_audit", &audits); err != nil {
		t.Fatal(err)
	}
	if grants != 1 || audits != 1 {
		t.Fatalf("concurrent grant duplicated state: grants=%d audits=%d", grants, audits)
	}
}
