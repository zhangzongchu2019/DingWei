package defaultrules

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

func seedPeer(t *testing.T, s *Store, admin repo.AccessCtx) repo.AccessCtx {
	t.Helper()
	ctx := context.Background()
	for _, query := range []string{
		`INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES('ag-peer','member','peer','peer','selfhost','active',now())`,
		`INSERT INTO np_group(code,short_name,creator_lc,leader_agent_id,created_at,updated_at) VALUES('alpha','alpha','admin','ag-peer',now(),now()),('beta','beta','admin','ag-peer',now(),now())`,
		`INSERT INTO np_group_member(code,agent_id,created_at) VALUES('alpha','ag-peer',now()),('beta','ag-peer',now())`,
	} {
		if _, err := s.Pool.Exec(ctx, admin, query); err != nil {
			t.Fatal(err)
		}
	}
	peer, err := repo.NewAccessCtx(admin.Org(), "ag-peer")
	if err != nil {
		t.Fatal(err)
	}
	return peer
}
func TestResolverAuthenticatedScopeStablePinAndMembershipChange(t *testing.T) {
	s, admin := pgStore(t)
	peer := seedPeer(t, s, admin)
	ctx := context.Background()
	now := time.Now()
	root := sample(t)
	if _, err := s.Publish(ctx, admin, "platform", root, 0, "批准㊿-补215", now); err != nil {
		t.Fatal(err)
	}
	r, err := NewResolver(s, "https://fixture.invalid", admin.Org(), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	first, err := r.Get(ctx, peer, Selection{})
	if err != nil || first.Overlay != nil || first.CacheScope == "" {
		t.Fatal(first, err)
	}
	wrongTenant, _ := repo.NewAccessCtx("different-tenant", peer.Principal())
	if _, err = r.Get(ctx, wrongTenant, Selection{}); !errors.Is(err, ErrForbidden) {
		t.Fatal("peer crossed resolver tenant", err)
	}
	second, err := Build("rules-new", strings.Repeat("2", 40), root.Documents)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Publish(ctx, admin, "platform", second, 1, "next", now); err != nil {
		t.Fatal(err)
	}
	pinned, err := r.Get(ctx, peer, Selection{Version: root.Manifest.Version, ManifestHash: root.Manifest.SHA256})
	if err != nil || pinned.Manifest.SHA256 != first.Manifest.SHA256 || pinned.CacheScope != first.CacheScope {
		t.Fatal("pinned release mixed with newer content", pinned, err)
	}
	if _, err = s.Pool.Exec(ctx, admin, `DELETE FROM np_group_member WHERE code='alpha' AND agent_id='ag-peer'`); err != nil {
		t.Fatal(err)
	}
	fresh, err := r.Get(ctx, peer, Selection{})
	if err != nil || fresh.CacheScope == first.CacheScope {
		t.Fatal("permission revision did not invalidate cache scope", err)
	}
	if _, err = r.Get(ctx, peer, Selection{ProjectRef: "group:alpha"}); !errors.Is(err, ErrScope) {
		t.Fatal("left group still readable", err)
	}
	if _, err = s.Pool.Exec(ctx, admin, `UPDATE np_user SET state='disabled' WHERE user_id_lc='member'`); err != nil {
		t.Fatal(err)
	}
	if _, err = r.Get(ctx, peer, Selection{}); !errors.Is(err, ErrForbidden) {
		t.Fatal("inactive owner got rule data", err)
	}
}
func TestResolverOverlayConflictExplicitProjectAndExactComposite(t *testing.T) {
	s, admin := pgStore(t)
	peer := seedPeer(t, s, admin)
	ctx := context.Background()
	root := sample(t)
	now := time.Now()
	for _, scope := range []string{"platform", "group:alpha", "group:beta", "project:work"} {
		if _, err := s.Publish(ctx, admin, scope, root, 0, "fixture-approved", now); err != nil {
			t.Fatal(err)
		}
	}
	r, err := NewResolver(s, "https://fixture.invalid", admin.Org(), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.Get(ctx, peer, Selection{}); !errors.Is(err, ErrScope) {
		t.Fatal("multiple overlays arbitrarily selected", err)
	}
	if _, err = r.Get(ctx, peer, Selection{ProjectRef: "project:work"}); !errors.Is(err, ErrScope) {
		t.Fatal("publishing text invented project permission", err)
	}
	if _, err = s.Pool.Exec(ctx, admin, `INSERT INTO np_rules_project_binding(tenant_key,project_scope,group_code,revision,updated_by,updated_at) VALUES($1,'project:work','alpha',1,'admin',now())`, admin.Org()); err != nil {
		t.Fatal(err)
	}
	offered, err := r.Get(ctx, peer, Selection{ProjectRef: "project:work"})
	if err != nil || offered.Overlay == nil || offered.Overlay.Scope != "project:work" {
		t.Fatal("authorized task project did not win", offered, err)
	}
	if _, err = r.Get(ctx, peer, Selection{ProjectRef: "project:work", Version: root.Manifest.Version, ManifestHash: root.Manifest.SHA256}); !errors.Is(err, ErrScope) {
		t.Fatal("incomplete composite pin accepted", err)
	}
	pin := Selection{ProjectRef: "project:work", Version: root.Manifest.Version, ManifestHash: root.Manifest.SHA256, OverlayVersion: root.Manifest.Version, OverlayHash: root.Manifest.SHA256}
	if _, err = r.Get(ctx, peer, pin); err != nil {
		t.Fatal("exact composite failed", err)
	}
	if err = s.Revoke(ctx, admin, "project:work", root.Manifest.Version, "revoke", now); err != nil {
		t.Fatal(err)
	}
	if _, err = r.Get(ctx, peer, pin); !errors.Is(err, ErrRevoked) {
		t.Fatal("revoked overlay leaked", err)
	}
}
