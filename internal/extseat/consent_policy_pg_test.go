package extseat

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/consenttargets"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

func TestLiveTargetsRealSeatIssuanceTransactionAndRestorePG(t *testing.T) {
	f := ordinaryFixture(t)
	ddl, err := os.ReadFile("../store/migrate/migrations/0117_live_consent_targets.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.pool.Exec(f.ctx, f.access, string(ddl)); err != nil {
		t.Fatal(err)
	}
	if _, err = f.pool.Exec(f.ctx, f.access, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at) VALUES('policyadmin','policyadmin','pa','pa','platform_admin','active',$1)`, f.clock.now()); err != nil {
		t.Fatal(err)
	}
	policy := &consenttargets.Store{Pool: f.pool, Access: f.access, Now: f.clock.now}
	if _, err = policy.Replace(f.ctx, "policyadmin", "tenant", 0, []string{"helper"}, "eligible"); err != nil {
		t.Fatal(err)
	}
	f.s.ConsentGuard = func(ctx context.Context, tx repo.Tx, p extshared.Principal, id string) error {
		return policy.GuardTx(ctx, tx, p.TenantKey, id)
	}
	p := extshared.Principal{Provider: "feishu", TenantKey: "tenant", Issuer: "app", Subject: "policy-subject", DisplayName: "Policy Subject"}
	b := consenttargets.Binding{Known: true, Tenant: "tenant", Initialized: true, Revision: 1, TargetID: "helper"}
	ctx := consenttargets.WithBinding(f.ctx, b)
	_, seat, _, err := f.s.IssueToken(ctx, p, "policy", "helper.ho")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = policy.Replace(f.ctx, "policyadmin", "tenant", 1, nil, "remove before another issue"); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err = f.s.IssueToken(ctx, p, "removed", "helper.ho"); !errors.Is(err, consenttargets.ErrRevision) {
		t.Fatalf("removed policy issued real seat/token: %v", err)
	}
	row, _ := f.pool.QueryRow(f.ctx, f.access, `SELECT count(*) FROM np_extseat`)
	var n int
	if err = row.Scan(&n); err != nil || n != 1 {
		t.Fatalf("failed policy guard leaked a new durable seat: n=%d err=%v", n, err)
	}
	if _, _, _, err = f.s.IssueToken(f.ctx, p, "missing", "helper.ho"); !errors.Is(err, consenttargets.ErrRevision) {
		t.Fatalf("missing policy state bypassed real issue guard: %v", err)
	}
	b.Revision, b.TargetID = 2, ""
	ctx = consenttargets.WithBinding(f.ctx, b)
	_, restored, _, err := f.s.Reauthenticate(ctx, p, seat.AgentID)
	if err != nil || restored.AgentID != seat.AgentID {
		t.Fatalf("empty policy blocked identity restoration: %+v %v", restored, err)
	}
	_, unpaired, group, err := f.s.IssueTokenWithoutPair(ctx, p, "nopair")
	if err != nil || unpaired.Group != "" || group != "" {
		t.Fatalf("empty policy blocked approved no-target path: %+v %s %v", unpaired, group, err)
	}
}
