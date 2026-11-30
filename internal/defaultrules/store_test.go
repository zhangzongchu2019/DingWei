package defaultrules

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

func pgStore(t *testing.T) (*Store, repo.AccessCtx) {
	t.Helper()
	ctx := context.Background()
	dsn := pgtest.DSN(t)
	admin, err := repo.OpenPG(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	schema := fmt.Sprintf("drd_%d", time.Now().UnixNano())
	if _, err = admin.Exec(ctx, repo.SystemCtx(), `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Exec(ctx, repo.SystemCtx(), `DROP SCHEMA `+schema+` CASCADE`) })
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	pool, err := repo.OpenPG(ctx, dsn+sep+"search_path="+schema, repo.MaxOpenConns(8), repo.MaxIdleConns(8))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	for _, path := range []string{"../store/migrate/migrations/0100_identity_baseline.sql", "../store/migrate/migrations/0106_tempgroup.sql", "../store/migrate/migrations/0120_default_rules_distribution.sql"} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = pool.Exec(ctx, repo.SystemCtx(), string(raw)); err != nil {
			t.Fatal(err)
		}
	}
	for _, u := range []struct{ id, role string }{{"admin", "platform_admin"}, {"member", "member"}} {
		if _, err = pool.Exec(ctx, repo.SystemCtx(), `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at) VALUES($1,$1,$1,$1,$2,'active',now())`, u.id, u.role); err != nil {
			t.Fatal(err)
		}
	}
	access, err := repo.NewAccessCtx("tenant-test", "admin")
	if err != nil {
		t.Fatal(err)
	}
	return &Store{Pool: pool}, access
}
func TestPGImmutableActivationCASRollbackAndPinnedRead(t *testing.T) {
	s, a := pgStore(t)
	ctx := context.Background()
	now := time.Now()
	first := sample(t)
	pin, err := s.Publish(ctx, a, "platform", first, 0, "approval-A", now)
	if err != nil || pin.ActivationSeq != "1" {
		t.Fatal(pin, err)
	}
	second, err := Build("rules-test.2", strings.Repeat("2", 40), first.Documents)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Publish(ctx, a, "platform", second, 0, "stale-cas", now); !errors.Is(err, ErrConflict) {
		t.Fatal("stale CAS accepted", err)
	}
	if _, err = s.Publish(ctx, a, "platform", second, 1, "approval-B", now); err != nil {
		t.Fatal(err)
	}
	exact, err := s.Read(ctx, a, "platform", first.Manifest.Version, first.Manifest.SHA256)
	if err != nil || exact.ActivationSeq != "1" || exact.Release.Manifest.SHA256 != first.Manifest.SHA256 {
		t.Fatal("introduced A must remain exact A", exact, err)
	}
	if _, err = s.Publish(ctx, a, "platform", first, 2, "approval-rollback", now); err != nil {
		t.Fatal(err)
	}
	current, err := s.Read(ctx, a, "platform", "", "")
	if err != nil || current.ActivationSeq != "3" || current.Release.Manifest.Version != first.Manifest.Version {
		t.Fatal("rollback must advance sequence", current, err)
	}
	bad := first
	bad.Documents = map[string][]byte{"TEAM_COLLABORATION.md": []byte("different"), "DINGWEI-COLLABORATION-RULES.md": []byte("Full rules\n")}
	bad, err = Build(first.Manifest.Version, first.Manifest.SourceCommit, bad.Documents)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Publish(ctx, a, "platform", bad, 3, "version-reuse", now); !errors.Is(err, ErrConflict) {
		t.Fatal("same version changed bytes", err)
	}
	if _, err = s.Pool.Exec(ctx, a, `UPDATE np_rules_release SET approval_ref='rewrite'`); err == nil {
		t.Fatal("immutable release was rewritten")
	}
	if _, err = s.Pool.Exec(ctx, a, `DELETE FROM np_rules_activation`); err == nil {
		t.Fatal("activation audit was deleted")
	}
}
func TestPGScopesCurrentRolesAndRevocation(t *testing.T) {
	s, a := pgStore(t)
	ctx := context.Background()
	member, _ := repo.NewAccessCtx(a.Org(), "member")
	r := sample(t)
	if _, err := s.Publish(ctx, member, "platform", r, 0, "unprivileged", time.Now()); !errors.Is(err, ErrForbidden) {
		t.Fatal("member published", err)
	}
	if _, err := s.Pool.Exec(ctx, a, `INSERT INTO np_rules_publisher(tenant_key,scope,user_id_lc,granted_by,created_at) VALUES($1,'project:alpha','member','admin',now())`, a.Org()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, member, "project:alpha", r, 0, "delegated", time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, member, "project:other", r, 0, "wrong-project", time.Now()); !errors.Is(err, ErrForbidden) {
		t.Fatal("delegation escaped scope", err)
	}
	other, _ := repo.NewAccessCtx("tenant-other", "member")
	if _, err := s.Publish(ctx, other, "project:alpha", r, 0, "wrong-tenant", time.Now()); !errors.Is(err, ErrForbidden) {
		t.Fatal("delegation escaped tenant", err)
	}
	if err := s.Revoke(ctx, a, "project:alpha", r.Manifest.Version, "approval-revoke", time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Read(ctx, member, "project:alpha", r.Manifest.Version, r.Manifest.SHA256); !errors.Is(err, ErrRevoked) {
		t.Fatal("revoked snapshot leaked", err)
	}
	if _, err := s.Publish(ctx, a, "project:alpha", r, 1, "reuse-revoked", time.Now()); !errors.Is(err, ErrRevoked) {
		t.Fatal("revoked snapshot reactivated", err)
	}
	if _, err := s.Pool.Exec(ctx, a, `UPDATE np_user SET state='disabled' WHERE user_id_lc='admin'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, a, "platform", r, 0, "disabled-role", time.Now()); !errors.Is(err, ErrForbidden) {
		t.Fatal("disabled publisher accepted", err)
	}
	if _, err := s.Read(ctx, repo.SystemCtx(), "platform", "", ""); !errors.Is(err, ErrForbidden) {
		t.Fatal("system context used as client", err)
	}
}
func TestPGConcurrentActivationHasOneWinner(t *testing.T) {
	s, a := pgStore(t)
	ctx := context.Background()
	r := sample(t)
	if _, err := s.Publish(ctx, a, "platform", r, 0, "initial", time.Now()); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := s.Publish(ctx, a, "platform", r, 1, "competing", time.Now())
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	good, conflict := 0, 0
	for err := range errs {
		if err == nil {
			good++
		} else if errors.Is(err, ErrConflict) {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	if good != 1 || conflict != 1 {
		t.Fatal("CAS lost concurrency guard", good, conflict)
	}
}
