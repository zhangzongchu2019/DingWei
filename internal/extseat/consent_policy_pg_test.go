package extseat

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/consenttargets"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

type tentativeEvictionGroups struct {
	Groups
	oldSeat, oldToken string
	touched           bool
}

func (g *tentativeEvictionGroups) CreateTempGroup(ctx context.Context, tx repo.Tx, r CreateGroupRequest) (Group, error) {
	g.touched = true
	// A test-only predecessor operation models dedup's tentative generation /
	// oldest-token eviction in the same transaction. The policy hook stays
	// strictly read-only; the final integrated 0116 algorithm is not claimed here.
	if _, err := tx.Exec(ctx, `UPDATE np_extseat SET auth_generation=auth_generation+1 WHERE agent_id=$1`, g.oldSeat); err != nil {
		return Group{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE np_extseat_token SET revoked_at=$2 WHERE id=$1`, g.oldToken, r.At); err != nil {
		return Group{}, err
	}
	return g.Groups.CreateTempGroup(ctx, tx, r)
}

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
	oldBearer, seat, _, err := f.s.IssueToken(ctx, p, "policy", "helper.ho")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = policy.Replace(f.ctx, "policyadmin", "tenant", 1, nil, "remove before another issue"); err != nil {
		t.Fatal(err)
	}
	predecessor := &tentativeEvictionGroups{Groups: f.s.Groups, oldSeat: seat.AgentID, oldToken: strings.SplitN(oldBearer, ".", 2)[0]}
	f.s.Groups = predecessor
	if _, _, _, err = f.s.IssueToken(ctx, p, "removed", "helper.ho"); !errors.Is(err, consenttargets.ErrRevision) {
		t.Fatalf("removed policy issued real seat/token: %v", err)
	}
	if !predecessor.touched {
		t.Fatal("policy check ran before tentative dedup/issuance work")
	}
	if _, err = f.s.Authenticate(f.ctx, oldBearer); err != nil {
		t.Fatalf("policy rejection revoked an existing token or generation: %v", err)
	}
	row, _ := f.pool.QueryRow(f.ctx, f.access, `SELECT count(*) FROM np_extseat_token`)
	var tokenCount int
	if err = row.Scan(&tokenCount); err != nil || tokenCount != 1 {
		t.Fatalf("policy rejection leaked new token: %d err=%v", tokenCount, err)
	}
	row, _ = f.pool.QueryRow(f.ctx, f.access, `SELECT count(*) FROM np_extseat`)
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
