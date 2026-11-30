package defaultrules

import (
	"context"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"testing"
	"time"
)

func TestManagementDelegationCannotCreateAuthorizationOrRecursivelyDelegate(t *testing.T) {
	s, admin := pgStore(t)
	peer := seedPeer(t, s, admin)
	ctx := context.Background()
	now := time.Now()
	member, _ := repo.NewAccessCtx(admin.Org(), "member")
	if e := s.SetPublisher(ctx, member, "platform", "member", true, now); !errors.Is(e, ErrForbidden) {
		t.Fatal("ordinary user granted itself publication authority", e)
	}
	if e := s.SetPublisher(ctx, admin, "project:work", "member", true, now); e != nil {
		t.Fatal(e)
	}
	if e := s.AuthorizePublisher(ctx, member, "project:work"); e != nil {
		t.Fatal(e)
	}
	if e := s.AuthorizePublisher(ctx, member, "platform"); !errors.Is(e, ErrForbidden) {
		t.Fatal("delegation escaped its scope", e)
	}
	if e := s.SetPublisher(ctx, member, "project:work", "member", true, now); !errors.Is(e, ErrForbidden) {
		t.Fatal("delegated publisher recursively delegated", e)
	}
	if e := s.SetPublisher(ctx, admin, "project:work", "member", false, now); e != nil {
		t.Fatal(e)
	}
	if e := s.AuthorizePublisher(ctx, member, "project:work"); !errors.Is(e, ErrForbidden) {
		t.Fatal("revoked publication authority remained", e)
	}
	if e := s.BindProject(ctx, member, "project:work", "alpha", 0, now); !errors.Is(e, ErrForbidden) {
		t.Fatal("text publisher bound project authorization", e)
	}
	if e := s.BindProject(ctx, admin, "project:work", "nonexistent", 0, now); !errors.Is(e, ErrScope) {
		t.Fatal("binding created a group", e)
	}
	if e := s.BindProject(ctx, admin, "project:work", "alpha", 0, now); e != nil {
		t.Fatal(e)
	}
	if e := s.BindProject(ctx, admin, "project:work", "beta", 0, now); !errors.Is(e, ErrConflict) {
		t.Fatal("binding overwrite ignored CAS", e)
	}
	if e := s.BindProject(ctx, admin, "project:work", "beta", 1, now); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Pool.Exec(ctx, admin, `DELETE FROM np_group_member WHERE agent_id=$1 AND code='beta'`, peer.Principal()); e != nil {
		t.Fatal(e)
	}
	r, _ := NewResolver(s, "https://fixture.invalid", admin.Org(), nil)
	if _, e := r.Get(ctx, peer, Selection{ProjectRef: "project:work"}); !errors.Is(e, ErrScope) {
		t.Fatal("project binding invented membership", e)
	}
}
