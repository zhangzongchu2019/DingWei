package extseat

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
)

type ordinaryTestGroups struct{ testGroups }

func (ordinaryTestGroups) CreateTempGroup(ctx context.Context, tx repo.Tx, r CreateGroupRequest) (Group, error) {
	g, e := (testGroups{}).CreateTempGroup(ctx, tx, r)
	if e != nil {
		return g, e
	}
	seq, _ := extshared.ParseAGCode(string(g.Code))
	_, e = tx.Exec(ctx, `INSERT INTO np_temp_group(code,seq,generation,owner_lc,external_agent_id,target_agent_id,created_at,expires_at,created_by,created_by_display) VALUES($1,$2,1,$3,$4,$5,$6,$7,'fixture','fixture')`, string(g.Code), seq, r.OwnerLC, r.ExternalAgentID, r.Target.ID, r.At, g.ExpiresAt)
	if e != nil {
		return g, e
	}
	_, e = tx.Exec(ctx, `INSERT INTO np_temp_group_member(code,agent_id,role,created_at) VALUES($1,$2,'external',$4),($1,$3,'internal',$4)`, string(g.Code), r.ExternalAgentID, r.Target.ID, r.At)
	return g, e
}
func ordinaryFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t, pgtest.DSN(t))
	ddl, e := os.ReadFile("../store/migrate/migrations/0106_tempgroup.sql")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.pool.Exec(f.ctx, f.access, string(ddl)); e != nil {
		t.Fatal(e)
	}
	f.s.ExternalGroups = true
	f.s.Groups = ordinaryTestGroups{}
	return f
}
func (f *fixture) ordinary(t *testing.T, code string, members ...string) {
	t.Helper()
	if _, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_group(code,short_name,creator_lc,leader_agent_id,created_at,updated_at) VALUES($1,$1,'helperowner','helper',$2,$2)`, code, f.clock.now()); e != nil {
		t.Fatal(e)
	}
	for _, id := range members {
		if _, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_group_member(code,agent_id,created_at) VALUES($1,$2,$3)`, code, id, f.clock.now()); e != nil {
			t.Fatal(e)
		}
	}
}
func directContext() context.Context {
	return extshared.WithRouting(context.Background(), extshared.Routing{Mode: "direct"})
}
func TestExternalGroupsOrdinaryAndExplicitIsolationPG(t *testing.T) {
	f := ordinaryFixture(t)
	_, a := f.issue(t)
	ctx := directContext()
	f.ordinary(t, "ordinary-b", "helper", a.AgentID)
	f.ordinary(t, "ordinary-a", "helper", a.AgentID)
	r, e := f.s.Send(ctx, a, "helper.ho", "ordinary", "key", false)
	if e != nil {
		t.Fatal(e)
	}
	var ref string
	row, _ := f.pool.QueryRow(f.ctx, f.access, `SELECT route_ref FROM np_extseat_send_key WHERE delivery_id=$1`, r.DeliveryID)
	if e = row.Scan(&ref); e != nil || ref != "ordinary-a" {
		t.Fatalf("stable ordinary priority ref=%q err=%v", ref, e)
	}
	blocked := extshared.WithRouting(f.ctx, extshared.Routing{Mode: "group", Kind: "ordinary", Ref: "missing"})
	if _, e = f.s.Send(blocked, a, "helper.ho", "escape", "blocked"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("invalid explicit group borrowed another grant: %v", e)
	}
	if _, e = f.pool.Exec(f.ctx, f.access, `DELETE FROM np_group_member WHERE code='ordinary-a' AND agent_id=$1`, a.AgentID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Send(ctx, a, "helper.ho", "ordinary", "key", false); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("replay switched original route: %v", e)
	}
	if _, e = f.s.Send(ctx, a, "helper.ho", "new", "new"); e != nil {
		t.Fatal(e)
	}
}
func TestExternalGroupsNoPairNoGroupAndExternalPeerPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := extshared.Principal{Provider: "feishu", TenantKey: "tenant", Issuer: "app", Subject: "unpaired-subject", DisplayName: "unpaired"}
	raw, a, group, e := f.s.IssueTokenWithoutPair(f.ctx, p, "fresh")
	if e != nil {
		t.Fatal(e)
	}
	if group != "" || !strings.Contains(a.Name, "_EX") || !extshared.IsExternalAgentName(a.Name) {
		t.Fatalf("unpaired identity=%+v group=%q", a, group)
	}
	_ = raw
	ctx := directContext()
	f.ordinary(t, "helper-only", "helper") // 全局有普通组不等于这个无 AG 席已入组。
	if _, e = f.s.Send(ctx, a, "helper.ho", "not yet", "deny"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("ungrouped send escaped: %v", e)
	}
	if _, e = f.s.Check(ctx, a); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("ungrouped check escaped: %v", e)
	}
	_, b := f.issue(t)
	f.ordinary(t, "peers", a.AgentID, b.AgentID)
	receipt, e := f.s.Send(ctx, a, b.FullName, "peer payload", "peer")
	if e != nil {
		t.Fatal(e)
	}
	ds, e := f.s.Wait(ctx, b, 0)
	if e != nil || len(ds) != 1 || ds[0].ID != receipt.DeliveryID || ds[0].Body != "peer payload" {
		t.Fatalf("external peer receive=%+v err=%v", ds, e)
	}
	if e = f.s.Ack(ctx, b, receipt.DeliveryID, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Wait(ctx, b, 0); e != nil {
		t.Fatal(e)
	}
	// 普通组流量不能续临时配对。
	if f.touches(t) != 0 {
		t.Fatal("ordinary traffic touched temporary pair")
	}
}
func TestExternalGroupsCrossGroupAndMirrorFailClosedPG(t *testing.T) {
	f := ordinaryFixture(t)
	_, a := f.issue(t)
	// 标记配对镜像，但使真实配对过期，镜像成员不能独立授权。
	_, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_temp_group SET expires_at=$2 WHERE code=$1`, string(a.Group), f.clock.now())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Send(directContext(), a, "helper.ho", "expired mirror", "mirror"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("expired AG mirror authorized: %v", e)
	}
	// 无共享组的有效身份仍不能通信。
	err := f.pool.InTx(f.ctx, f.access, nil, func(tx repo.Tx) error {
		_, err := identity.AuthorizeCommunicationTx(f.ctx, tx, a.AgentID, "helper", extshared.Routing{Mode: "direct"}, "tenant", f.clock.now().Add(time.Second))
		return err
	})
	if !errors.Is(err, extshared.ErrNotPermitted) {
		t.Fatalf("cross group allowed: %v", err)
	}
}

func TestExternalGroupsControlledMembershipAndRollbackPG(t *testing.T) {
	f := ordinaryFixture(t)
	_, a := f.issue(t)
	_, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at) VALUES('admin','admin','ad','ad','platform_admin','active',$1),('stranger','stranger','st','st','member','active',$1)`, f.clock.now())
	if e != nil {
		t.Fatal(e)
	}
	f.s.Identity.ExternalGroups = true
	f.s.Identity.CommunicationTenantKey = "tenant"
	f.ordinary(t, "controlled", "helper")
	// 外部 Agent 全名不能作为 Console actor 自行入组；认证主体与 Agent 身份不同。
	if e = f.s.Identity.JoinGroup(f.ctx, a.FullName, "controlled", a.AgentID); e == nil {
		t.Fatal("external Agent self-invite granted membership")
	}
	if e = f.s.Identity.JoinGroup(f.ctx, "stranger", "controlled", a.AgentID); e == nil {
		t.Fatal("unrelated member added external Agent")
	}
	if e = f.s.Identity.JoinGroup(f.ctx, "admin", "controlled", a.AgentID); e != nil {
		t.Fatal(e)
	}
	f.s.ExternalGroups = false
	f.s.Identity.ExternalGroups = false
	if _, e = f.s.Send(directContext(), a, "helper.ho", "retained", "retained"); e != nil {
		t.Fatalf("rollback revoked existing membership: %v", e)
	}
	if e = f.s.Identity.JoinGroup(f.ctx, "admin", "controlled", a.AgentID); e == nil {
		t.Fatal("rollback allowed new external join")
	}
	if _, _, _, e = f.s.IssueTokenWithoutPair(f.ctx, a.Principal, "new"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("rollback allowed new unpaired onboarding: %v", e)
	}
	var n int
	row, _ := f.pool.QueryRow(f.ctx, f.access, `SELECT count(*) FROM np_group_member WHERE code='controlled' AND agent_id=$1`, a.AgentID)
	if e = row.Scan(&n); e != nil || n != 1 {
		t.Fatalf("rollback removed membership: %d %v", n, e)
	}
}

func TestExternalGroupsReauthenticationAndLegacySelectionPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := extshared.Principal{Provider: "feishu", TenantKey: "tenant", Issuer: "app", Subject: "same-user", DisplayName: "same"}
	raw, a, _, e := f.s.IssueTokenWithoutPair(f.ctx, p, "stable")
	if e != nil {
		t.Fatal(e)
	}
	raw2, b, _, e := f.s.IssueTokenWithoutPair(f.ctx, p, "stable")
	if e != nil {
		t.Fatal(e)
	}
	if a.AgentID != b.AgentID || a.FullName != b.FullName || raw == raw2 {
		t.Fatal("reauthentication replaced stable identity or reused bearer")
	}
	if _, e = f.s.Authenticate(f.ctx, raw2); e != nil {
		t.Fatalf("ungrouped identity discovery denied: %v", e)
	}
	if _, e = f.s.Send(f.ctx, b, "helper.ho", "implicit", "old"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("missing selector opened generic direct: %v", e)
	}
	f.ordinary(t, "ordinary", "helper", b.AgentID)
	if _, e = f.s.Send(directContext(), b, "helper.ho", "explicit direct", "direct"); e != nil {
		t.Fatal(e)
	}
	f.clock.add(extshared.TokenTTL)
	if _, e = f.s.Authenticate(f.ctx, raw2); !errors.Is(e, extshared.ErrTokenExpired) {
		t.Fatalf("token expiry ignored: %v", e)
	}
}

func TestExternalGroupsReadOnlyCheckAndBoundClaimPG(t *testing.T) {
	f := ordinaryFixture(t)
	_, a := f.issue(t)
	ctx := directContext()
	f.ordinary(t, "inbound-a", "helper", a.AgentID)
	f.ordinary(t, "inbound-b", "helper", a.AgentID)
	r, e := f.s.EnqueueFromHelper(f.ctx, "helper", a.AgentID, "inbound", "private")
	if e != nil {
		t.Fatal(e)
	}
	before := f.inboxBytes(t)
	got, e := f.s.Check(ctx, a)
	if e != nil || len(got) != 1 || got[0].BodyBytes != 7 || f.inboxBytes(t) != before {
		t.Fatalf("read-only check=%+v %v", got, e)
	}
	if _, e = f.pool.Exec(f.ctx, f.access, `DELETE FROM np_group_member WHERE code='inbound-a' AND agent_id=$1`, a.AgentID); e != nil {
		t.Fatal(e)
	}
	ds, e := f.s.Wait(ctx, a, 0)
	if e != nil || len(ds) != 0 {
		t.Fatalf("bound inbox borrowed other group: %+v %v", ds, e)
	}
	explicit := extshared.WithRouting(f.ctx, extshared.Routing{Mode: "group", Kind: "ordinary", Ref: "inbound-b"})
	if _, e = f.s.Send(explicit, a, "helper.ho", "reply", "reply"); e != nil {
		t.Fatal(e)
	}
	if e = f.s.Ack(ctx, a, r.DeliveryID, 1); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("lost binding ACK authorized: %v", e)
	}
}

func TestExternalGroupsProjectionRechecksOriginalRoutePG(t *testing.T) {
	f := ordinaryFixture(t)
	_, a := f.issue(t)
	f.ordinary(t, "route-a", "helper", a.AgentID)
	f.ordinary(t, "route-b", "helper", a.AgentID)
	ctx := directContext()
	r, e := f.s.Send(ctx, a, "helper.ho", "queued", "queued")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.pool.Exec(f.ctx, f.access, `DELETE FROM np_group_member WHERE code='route-a' AND agent_id=$1`, a.AgentID); e != nil {
		t.Fatal(e)
	}
	projector := &recordingProjector{}
	did, e := f.s.ProjectOne(f.ctx, projector)
	if e != nil || !did || len(projector.ids) != 0 {
		t.Fatalf("projection borrowed another route did=%v ids=%v err=%v", did, projector.ids, e)
	}
	var state, reason string
	row, _ := f.pool.QueryRow(f.ctx, f.access, `SELECT state,dead_reason FROM np_extseat_outbox WHERE delivery_id=$1`, r.DeliveryID)
	if e = row.Scan(&state, &reason); e != nil || state != "dead" || reason != "group_unavailable" {
		t.Fatalf("lost route not settled: %q %q %v", state, reason, e)
	}
	r, e = f.s.Send(ctx, a, "helper.ho", "live", "live")
	if e != nil {
		t.Fatal(e)
	}
	did, e = f.s.ProjectOne(f.ctx, projector)
	if e != nil || !did || len(projector.ids) != 1 || projector.ids[0] != r.DeliveryID {
		t.Fatalf("ordinary projection id lost: %v %v %v", did, projector.ids, e)
	}
}
func TestExternalGroupsTenantAndLeaderOnlyRemainHardBoundariesPG(t *testing.T) {
	f := ordinaryFixture(t)
	_, a := f.issue(t)
	raw, peer, _, e := f.s.IssueTokenWithoutPair(f.ctx, extshared.Principal{Provider: "feishu", TenantKey: "tenant", Issuer: "app", Subject: "peer-two", DisplayName: "peer"}, "peer")
	if e != nil {
		t.Fatal(e)
	}
	_ = raw
	f.ordinary(t, "shared", a.AgentID, peer.AgentID)
	if _, e = f.pool.Exec(f.ctx, f.access, `UPDATE np_group SET leader_only=true WHERE code='shared'`); e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Send(directContext(), a, peer.FullName, "no member to member", "leader-only"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("leader-only restriction bypassed: %v", e)
	}
	if _, e = f.pool.Exec(f.ctx, f.access, `UPDATE np_group SET leader_only=false WHERE code='shared'`); e != nil {
		t.Fatal(e)
	}
	if _, e = f.pool.Exec(f.ctx, f.access, `UPDATE np_external_principal SET tenant_key='FEISHU_ID_FAKE_TEST_656771905e' WHERE subject='peer-two'`); e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.Send(directContext(), a, peer.FullName, "group is not tenant admission", "tenant"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("ordinary group admitted foreign tenant: %v", e)
	}
}
func TestExternalGroupsPGEnvironment(t *testing.T) {
	f := ordinaryFixture(t)
	var version string
	row, e := f.pool.QueryRow(f.ctx, f.access, `SHOW server_version`)
	if e != nil {
		t.Fatal(e)
	}
	if e = row.Scan(&version); e != nil {
		t.Fatal(e)
	}
	t.Logf("REAL_PG_SERVER_VERSION=%s", version)
}

func TestExternalGroupsConcurrentSameIDRecoversOriginalReceiptPG(t *testing.T) {
	f := ordinaryFixture(t)
	_, a := f.issue(t)
	f.ordinary(t, "stable", "helper", a.AgentID)
	var wg sync.WaitGroup
	results := make(chan SendReceipt, 8)
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, e := f.s.Send(directContext(), a, "helper.ho", "same", "concurrent")
			results <- r
			errs <- e
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	id := ""
	for r := range results {
		if id == "" {
			id = r.DeliveryID
		}
		if id != r.DeliveryID {
			t.Fatal("same ID generated another delivery")
		}
	}
	var n int
	row, _ := f.pool.QueryRow(f.ctx, f.access, `SELECT count(*) FROM np_extseat_outbox WHERE seat_id=$1`, a.AgentID)
	if e := row.Scan(&n); e != nil || n != 1 {
		t.Fatalf("duplicate outbox %d %v", n, e)
	}
}

func TestExternalGroupsOwnGroupDoesNotAuthorizeDifferentTargetPG(t *testing.T) {
	f := ordinaryFixture(t)
	_, a, _, err := f.s.IssueTokenWithoutPair(f.ctx, extshared.Principal{Provider: "feishu", TenantKey: "tenant", Issuer: "app", Subject: "cross-group", DisplayName: "cross"}, "cross")
	if err != nil {
		t.Fatal(err)
	}
	f.ordinary(t, "source-only", a.AgentID)
	if _, e := f.s.Send(directContext(), a, "helper.ho", "cross-group", "cross"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("own group authorized a nonmember target: %v", e)
	}
}

func TestExternalGroupsExpiredTokenReauthPreservesIdentityAndPairDeadlinePG(t *testing.T) {
	f := ordinaryFixture(t)
	old, a := f.issue(t)
	f.ordinary(t, "retained", "helper", a.AgentID)
	var expiry time.Time
	row, _ := f.pool.QueryRow(f.ctx, f.access, `SELECT expires_at FROM np_temp_group WHERE code=$1`, string(a.Group))
	if e := row.Scan(&expiry); e != nil {
		t.Fatal(e)
	}
	f.clock.add(extshared.TokenTTL)
	if _, e := f.s.Authenticate(f.ctx, old); !errors.Is(e, extshared.ErrTokenExpired) {
		t.Fatalf("expired original token accepted: %v", e)
	}
	f.s.ExternalGroups = false // 回退只停新开户，不停既有身份的飞书重新验证。
	raw, b, group, e := f.s.Reauthenticate(f.ctx, a.Principal, a.AgentID)
	if e != nil {
		t.Fatal(e)
	}
	if b.AgentID != a.AgentID || b.FullName != a.FullName || group != string(a.Group) || raw == old {
		t.Fatal("reauthentication replaced stable identity, address, pair or bearer")
	}
	if _, e = f.s.Authenticate(f.ctx, raw); e != nil {
		t.Fatalf("identity recovery still depends on expired AG: %v", e)
	}
	var after time.Time
	row, _ = f.pool.QueryRow(f.ctx, f.access, `SELECT expires_at FROM np_temp_group WHERE code=$1`, string(a.Group))
	if e = row.Scan(&after); e != nil || !after.Equal(expiry) {
		t.Fatalf("reauthentication renewed expired pair: %v", e)
	}
	if _, e = f.s.Send(directContext(), b, "helper.ho", "membership survived", "reauth"); e != nil {
		t.Fatalf("reauthentication lost ordinary membership: %v", e)
	}
	other := a.Principal
	other.Subject = "not-the-original-subject"
	if _, _, _, e = f.s.Reauthenticate(f.ctx, other, a.AgentID); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("another verified subject recovered this seat: %v", e)
	}
	choices, e := f.s.ExistingSeats(f.ctx, other)
	if e != nil || len(choices) != 0 {
		t.Fatalf("existing-seat picker leaked another identity: %v %v", choices, e)
	}
	if e = f.s.Revoke(f.ctx, a.AgentID); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e = f.s.Reauthenticate(f.ctx, a.Principal, a.AgentID); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("reauthentication revived a revoked identity: %v", e)
	}
}

func TestExternalGroupsLegacyAndDirectShareLeaderOnlyGuardPG(t *testing.T) {
	f := ordinaryFixture(t)
	_, a := f.issue(t)
	// 先按原 AG 受理，之后共同前置权限发生变化。
	if _, e := f.s.Send(f.ctx, a, "helper.ho", "pending legacy", "legacy"); e != nil {
		t.Fatal(e)
	}
	if _, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES('third','helperowner','third','third','selfhost','active',$1)`, f.clock.now()); e != nil {
		t.Fatal(e)
	}
	f.ordinary(t, "restricted", a.AgentID, "helper", "third")
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_group SET leader_only=true,leader_agent_id='third' WHERE code='restricted'`); e != nil {
		t.Fatal(e)
	}
	// S-GROUP-COMM-ANY-ALLOW：leader_only 只约束经由 restricted 的通信；AG 配对仍有效，
	// 旧协议、direct、helper 入站都经 AG 放行，路由归属是 AG 而不是 restricted。
	for _, route := range []struct {
		ctx context.Context
		key string
	}{{f.ctx, "any-allow-legacy"}, {directContext(), "any-allow-direct"}} {
		if _, e := f.s.Send(route.ctx, a, "helper.ho", "via ag", route.key); e != nil {
			t.Fatalf("leader-only ordinary group suppressed valid AG path: %v", e)
		}
	}
	var kind, ref string
	row, _ := f.pool.QueryRow(f.ctx, f.access, `SELECT route_kind,route_ref FROM np_extseat_send_key WHERE seat_id=$1 AND client_message_id='any-allow-direct'`, a.AgentID)
	if e := row.Scan(&kind, &ref); e != nil || kind != "temporary" || ref != string(a.Group) {
		t.Fatalf("any-allow direct route did not attribute to AG: kind=%q ref=%q err=%v", kind, ref, e)
	}
	if _, e := f.s.EnqueueFromHelper(f.ctx, "helper", a.AgentID, "incoming-any-allow", "via ag"); e != nil {
		t.Fatalf("helper route suppressed by unrelated leader-only group: %v", e)
	}
	blockedRef := extshared.WithRouting(f.ctx, extshared.Routing{Mode: "group", Kind: "ordinary", Ref: "restricted"})
	if _, e := f.s.Send(blockedRef, a, "helper.ho", "via restricted", "restricted-ref"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("explicit leader-only Ref borrowed another grant: %v", e)
	}
	// AG 解散后唯一共同组是 leader_only 的 restricted（双方均非组长）⇒ 无允许组，各路径回到硬拒。
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_temp_group SET dissolved_at=$1,dissolve_reason='fixture-dissolve' WHERE code=$2`, f.clock.now(), string(a.Group)); e != nil {
		t.Fatal(e)
	}
	for _, ctx := range []context.Context{f.ctx, directContext()} {
		if _, e := f.s.Send(ctx, a, "helper.ho", "bypass", "blocked"); !errors.Is(e, extshared.ErrNotPermitted) {
			t.Fatalf("legacy/direct policy disagreed: %v", e)
		}
	}
	if _, e := f.s.EnqueueFromHelper(f.ctx, "helper", a.AgentID, "incoming", "bypass"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("helper route bypassed common policy: %v", e)
	}
	p := &recordingProjector{}
	if did, e := f.s.ProjectOne(f.ctx, p); e != nil || !did || len(p.ids) != 0 {
		t.Fatalf("projection bypassed common guard: %v %v %v", did, e, p.ids)
	}
}

// S-GROUP-COMM-ANY-ALLOW：外部路径按组生效——任一共同组允许直连即放行并以该组为 Ref；
// 指定 leader_only 组且双方非组长仍拒；重核钉死原 Ref，不随语义放宽漂移。
func TestExternalGroupsAnyAllowPerGroupPG(t *testing.T) {
	f := ordinaryFixture(t)
	_, a := f.issue(t)
	raw, peer, _, e := f.s.IssueTokenWithoutPair(f.ctx, extshared.Principal{Provider: "feishu", TenantKey: "tenant", Issuer: "app", Subject: "any-allow-peer", DisplayName: "peer"}, "peer")
	if e != nil {
		t.Fatal(e)
	}
	_ = raw
	pg := f.s.Identity.Store.(*identity.PGStore)
	visible := func(want bool) {
		t.Helper()
		got, err := pg.ExternalAgentsCanCommunicate(f.ctx, a.AgentID, peer.AgentID, "tenant", f.clock.now())
		if err != nil || got != want {
			t.Fatalf("external visibility=%v err=%v want %v", got, err, want)
		}
	}
	f.ordinary(t, "aa-restricted", a.AgentID, peer.AgentID)
	if _, e = f.pool.Exec(f.ctx, f.access, `UPDATE np_group SET leader_only=true WHERE code='aa-restricted'`); e != nil {
		t.Fatal(e)
	}
	// 只同在 leader_only 组（组长 helper，双方均非组长）⇒ 拒。
	if _, e = f.s.Send(directContext(), a, peer.FullName, "only leader-only", "aa-deny"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("only leader-only shared group allowed: %v", e)
	}
	visible(false)
	// 加入开放组 ⇒ 任一允许组即放行，direct 的 Ref＝开放组。
	f.ordinary(t, "aa-open", a.AgentID, peer.AgentID)
	r, e := f.s.Send(directContext(), a, peer.FullName, "any allow", "aa-direct")
	if e != nil {
		t.Fatalf("any-allow direct send refused: %v", e)
	}
	var kind, ref string
	row, _ := f.pool.QueryRow(f.ctx, f.access, `SELECT route_kind,route_ref FROM np_extseat_send_key WHERE delivery_id=$1`, r.DeliveryID)
	if e = row.Scan(&kind, &ref); e != nil || kind != "ordinary" || ref != "aa-open" {
		t.Fatalf("any-allow Ref=%q kind=%q err=%v want aa-open/ordinary", ref, kind, e)
	}
	ds, e := f.s.Wait(directContext(), peer, 0)
	if e != nil || len(ds) != 1 || ds[0].ID != r.DeliveryID || ds[0].Body != "any allow" {
		t.Fatalf("peer receive=%+v err=%v", ds, e)
	}
	visible(true)
	// 指定 Ref＝开放组 ⇒ 放行；指定 Ref＝leader_only 组 ⇒ 仍拒（不借另一组的授权）。
	openRef := extshared.WithRouting(f.ctx, extshared.Routing{Mode: "group", Kind: "ordinary", Ref: "aa-open"})
	if _, e = f.s.Send(openRef, a, peer.FullName, "explicit open", "aa-open-ref"); e != nil {
		t.Fatalf("explicit allowing Ref refused: %v", e)
	}
	restrictedRef := extshared.WithRouting(f.ctx, extshared.Routing{Mode: "group", Kind: "ordinary", Ref: "aa-restricted"})
	if _, e = f.s.Send(restrictedRef, a, peer.FullName, "explicit restricted", "aa-restricted-ref"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("explicit leader-only Ref borrowed another grant: %v", e)
	}
	// 一方为组长 ⇒ leader_only 组也允许：aa-open 转 leader_only（组长 helper），
	// aa-restricted 组长改 peer ⇒ direct 选 aa-restricted。
	if _, e = f.pool.Exec(f.ctx, f.access, `UPDATE np_group SET leader_only=true WHERE code='aa-open'`); e != nil {
		t.Fatal(e)
	}
	if _, e = f.pool.Exec(f.ctx, f.access, `UPDATE np_group SET leader_agent_id=$1 WHERE code='aa-restricted'`, peer.AgentID); e != nil {
		t.Fatal(e)
	}
	r, e = f.s.Send(directContext(), a, peer.FullName, "leader allow", "aa-leader")
	if e != nil {
		t.Fatalf("leader-side leader-only group refused: %v", e)
	}
	row, _ = f.pool.QueryRow(f.ctx, f.access, `SELECT route_ref FROM np_extseat_send_key WHERE delivery_id=$1`, r.DeliveryID)
	if e = row.Scan(&ref); e != nil || ref != "aa-restricted" {
		t.Fatalf("leader-allow Ref=%q err=%v want aa-restricted", ref, e)
	}
	if _, e = f.s.Send(directContext(), peer, a.FullName, "reverse leader allow", "aa-reverse"); e != nil {
		t.Fatalf("reverse direction of leader-allow refused: %v", e)
	}
	visible(true)
	// 重核钉死原 Ref：aa-direct 原授权 Ref＝aa-open（现已 leader_only 且双方非组长），
	// 同 ID 重放不得改选 aa-restricted，必须拒。
	if _, e = f.s.Send(directContext(), a, peer.FullName, "any allow", "aa-direct"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("replay drifted from pinned leader-only Ref: %v", e)
	}
}
