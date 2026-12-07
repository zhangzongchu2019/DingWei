package extseat

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

func dedupPrincipal(subject string) extshared.Principal {
	return extshared.Principal{Provider: "feishu", TenantKey: "tenant", Issuer: "app", Subject: subject, DisplayName: "去重测试"}
}

func (f *fixture) queryRow(t *testing.T, query string, args ...any) *sql.Row {
	t.Helper()
	row, e := f.pool.QueryRow(f.ctx, f.access, query, args...)
	if e != nil {
		t.Fatal(e)
	}
	return row
}

func (f *fixture) pairedIssue(t *testing.T, p extshared.Principal, short, target string) (string, Seat, string) {
	t.Helper()
	raw, seat, group, e := f.s.IssueToken(f.ctx, p, short, target)
	if e != nil {
		t.Fatal(e)
	}
	return raw, seat, group
}

func (f *fixture) liveTokenCount(t *testing.T, seatID string) int {
	t.Helper()
	var n int
	if e := f.queryRow(t, `SELECT count(*) FROM np_extseat_token WHERE seat_id=$1 AND revoked_at IS NULL AND expires_at>$2`, seatID, f.clock.now()).Scan(&n); e != nil {
		t.Fatal(e)
	}
	return n
}

func (f *fixture) seatRows(t *testing.T, p extshared.Principal) int {
	t.Helper()
	ph := digest([]string{p.Provider, p.TenantKey, p.Issuer, p.Subject})
	var n int
	if e := f.queryRow(t, `SELECT count(*) FROM np_extseat WHERE principal_id=$1`, ph).Scan(&n); e != nil {
		t.Fatal(e)
	}
	return n
}

func (f *fixture) auditDetails(t *testing.T, action, target string) []map[string]string {
	t.Helper()
	rows, e := f.pool.Query(f.ctx, f.access, `SELECT after_json FROM audit_log WHERE action=$1 AND target=$2 ORDER BY id`, action, target)
	if e != nil {
		t.Fatal(e)
	}
	defer rows.Close()
	out := []map[string]string{}
	for rows.Next() {
		var raw string
		if e := rows.Scan(&raw); e != nil {
			t.Fatal(e)
		}
		m := map[string]string{}
		for _, kv := range strings.Split(strings.Trim(raw, "{}"), ",") {
			parts := strings.SplitN(kv, ":", 2)
			if len(parts) == 2 {
				m[strings.Trim(parts[0], `"`)] = strings.Trim(parts[1], `"`)
			}
		}
		out = append(out, m)
	}
	return out
}

func (f *fixture) insertLiveToken(t *testing.T, seatID, tokenID string, gen int64) {
	t.Helper()
	now := f.clock.now()
	if _, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_extseat_token(id,token_hash,seat_id,auth_generation,created_at,last_auth_at,expires_at,audience,scopes) VALUES($1,$2,$3,$4,$5,$5,$6,$7,$8)`, tokenID, identity.HashSecret("preinserted-"+tokenID), seatID, gen, now, now.Add(extshared.TokenTTL), f.s.Resource, extshared.ScopeString()); e != nil {
		t.Fatal(e)
	}
}

func (f *fixture) addSecondTarget(t *testing.T) {
	t.Helper()
	if _, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES('helper2','helperowner','helper2','helper2','selfhost','active',$1)`, f.clock.now()); e != nil {
		t.Fatal(e)
	}
}

func TestDedupG1SamePrincipalSameTargetReusesSeatPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g1")
	raw1, a, ag1 := f.pairedIssue(t, p, "aa1", "helper.ho")
	raw2, b, ag2 := f.pairedIssue(t, p, "aa2", "helper.ho")
	if a.ID != b.ID || ag1 != ag2 || a.FullName != b.FullName || raw1 == raw2 {
		t.Fatalf("G1 reuse identity: a=%s b=%s ag=%s/%s", a.ID, b.ID, ag1, ag2)
	}
	if n := f.seatRows(t, p); n != 1 {
		t.Fatalf("G1 seat rows=%d", n)
	}
	var groups, agents int
	if e := f.queryRow(t, `SELECT count(*) FROM np_temp_group`).Scan(&groups); e != nil || groups != 1 {
		t.Fatalf("G1 temp groups=%d err=%v", groups, e)
	}
	if e := f.queryRow(t, `SELECT count(*) FROM np_agent WHERE origin='external'`).Scan(&agents); e != nil || agents != 1 {
		t.Fatalf("G1 external agents=%d err=%v", agents, e)
	}
	if a.AuthGeneration != 1 || b.AuthGeneration != 2 {
		t.Fatalf("G1 alpha generation: %d/%d want 1/2", a.AuthGeneration, b.AuthGeneration)
	}
	if _, e := f.s.Authenticate(f.ctx, raw1); !errors.Is(e, extshared.ErrTokenRevoked) {
		t.Fatalf("G1 old bearer not revoked under alpha: %v", e)
	}
	if _, e := f.s.Authenticate(f.ctx, raw2); e != nil {
		t.Fatalf("G1 new bearer denied: %v", e)
	}
	if d := f.auditDetails(t, "extseat.dedup_reused", a.ID); len(d) != 1 {
		t.Fatalf("G1 dedup_reused audit=%d", len(d))
	}
}

func TestDedupG2DifferentTargetNewSeatPG(t *testing.T) {
	f := ordinaryFixture(t)
	f.addSecondTarget(t)
	p := dedupPrincipal("g2")
	_, a, ag1 := f.pairedIssue(t, p, "aa1", "helper.ho")
	_, b, ag2 := f.pairedIssue(t, p, "aa1", "helper2.ho")
	if a.ID == b.ID || ag1 == ag2 {
		t.Fatalf("G2 different target merged: %s/%s", a.ID, b.ID)
	}
}

func TestDedupG3DifferentPrincipalNotMergedPG(t *testing.T) {
	f := ordinaryFixture(t)
	_, a, _ := f.pairedIssue(t, dedupPrincipal("g3-a"), "aa1", "helper.ho")
	_, b, _ := f.pairedIssue(t, dedupPrincipal("g3-b"), "aa1", "helper.ho")
	if a.ID == b.ID {
		t.Fatal("G3 different subject merged")
	}
	p2 := dedupPrincipal("g3-a")
	p2.Issuer = "app2"
	_, c, _ := f.pairedIssue(t, p2, "aa1", "helper.ho")
	if a.ID == c.ID {
		t.Fatal("G3 different issuer merged")
	}
}

func TestDedupG4RevokedSeatNewBuildPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g4")
	_, a, _ := f.pairedIssue(t, p, "aa1", "helper.ho")
	if e := f.s.Revoke(f.ctx, a.ID); e != nil {
		t.Fatal(e)
	}
	_, b, _ := f.pairedIssue(t, p, "aa2", "helper.ho")
	if a.ID == b.ID {
		t.Fatal("G4 revoked seat restored")
	}
	var revoked bool
	if e := f.queryRow(t, `SELECT revoked_at IS NOT NULL FROM np_extseat WHERE agent_id=$1`, a.ID).Scan(&revoked); e != nil || !revoked {
		t.Fatalf("G4 original revoked row changed: %v %v", revoked, e)
	}
}

func TestDedupG5DissolvedNoOrdinaryNewBuildPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g5")
	_, a, ag := f.pairedIssue(t, p, "aa1", "helper.ho")
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_temp_group SET dissolved_at=$2, dissolve_reason='test' WHERE code=$1`, ag, f.clock.now()); e != nil {
		t.Fatal(e)
	}
	_, b, ag2 := f.pairedIssue(t, p, "aa2", "helper.ho")
	if a.ID == b.ID || ag == ag2 {
		t.Fatal("G5 dissolved group revived by reuse")
	}
	var stillDissolved bool
	if e := f.queryRow(t, `SELECT dissolved_at IS NOT NULL FROM np_temp_group WHERE code=$1`, ag).Scan(&stillDissolved); e != nil || !stillDissolved {
		t.Fatalf("G5 original group row modified: %v %v", stillDissolved, e)
	}
}

func TestDedupG6ExpiredNoOrdinaryNewBuildPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g6")
	_, a, ag := f.pairedIssue(t, p, "aa1", "helper.ho")
	past := f.clock.now().Add(-time.Hour)
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_temp_group SET expires_at=$2 WHERE code=$1`, ag, past); e != nil {
		t.Fatal(e)
	}
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE test_groups SET expires_at=$2 WHERE code=$1`, ag, past); e != nil {
		t.Fatal(e)
	}
	_, b, _ := f.pairedIssue(t, p, "aa2", "helper.ho")
	if a.ID == b.ID {
		t.Fatal("G6 expired group revived by reuse")
	}
}

func TestDedupG7DissolvedWithOrdinaryReusesNoTouchPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g7")
	_, a, ag := f.pairedIssue(t, p, "aa1", "helper.ho")
	f.ordinary(t, "ord-g7", "helper", a.AgentID)
	var expiryBefore time.Time
	if e := f.queryRow(t, `SELECT expires_at FROM np_temp_group WHERE code=$1`, ag).Scan(&expiryBefore); e != nil {
		t.Fatal(e)
	}
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_temp_group SET dissolved_at=$2, dissolve_reason='test' WHERE code=$1`, ag, f.clock.now()); e != nil {
		t.Fatal(e)
	}
	raw2, b, ag2 := f.pairedIssue(t, p, "aa2", "helper.ho")
	if a.ID != b.ID || ag != ag2 {
		t.Fatal("G7 ordinary-routed seat not reused")
	}
	var expiryAfter time.Time
	if e := f.queryRow(t, `SELECT expires_at FROM np_temp_group WHERE code=$1`, ag).Scan(&expiryAfter); e != nil || !expiryAfter.Equal(expiryBefore) {
		t.Fatalf("G7 reuse touched group expiry: %v -> %v (%v)", expiryBefore, expiryAfter, e)
	}
	if _, e := f.s.Send(directContext(), b, "helper.ho", "ordinary works", "g7"); e != nil {
		t.Fatalf("G7 ordinary send after reuse: %v", e)
	}
	if _, e := f.s.Authenticate(f.ctx, raw2); e != nil {
		t.Fatal(e)
	}
}

func TestDedupG8AutomaticTimestampShortNamesReusePG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g8")
	_, a, _ := f.pairedIssue(t, p, "t0101", "helper.ho")
	_, b, _ := f.pairedIssue(t, p, "t0102", "helper.ho")
	if a.ID != b.ID {
		t.Fatal("G8 timestamp short names created duplicate seat")
	}
}

func TestDedupG9MultiCandidateDeterministicLoserUntouchedPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g9")
	raw1, a, ag1 := f.pairedIssue(t, p, "aa1", "helper.ho")
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_temp_group SET dissolved_at=$2, dissolve_reason='test' WHERE code=$1`, ag1, f.clock.now()); e != nil {
		t.Fatal(e)
	}
	f.clock.add(time.Second)
	_, b, ag2 := f.pairedIssue(t, p, "aa2", "helper.ho")
	if a.ID == b.ID {
		t.Fatal("G9 setup: second seat not created")
	}
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_temp_group SET dissolved_at=NULL, dissolve_reason='', expires_at=$2 WHERE code=$1`, ag1, f.clock.now().Add(extshared.GroupTTL)); e != nil {
		t.Fatal(e)
	}
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_extseat SET last_seen_at=NULL WHERE principal_id=$1`, digest([]string{p.Provider, p.TenantKey, p.Issuer, p.Subject})); e != nil {
		t.Fatal(e)
	}
	_, c, _ := f.pairedIssue(t, p, "aa3", "helper.ho")
	_, d, _ := f.pairedIssue(t, p, "aa4", "helper.ho")
	if c.ID != b.ID || d.ID != b.ID {
		t.Fatalf("G9 deterministic pick unstable: %s %s want %s", c.ID, d.ID, b.ID)
	}
	if _, e := f.s.Authenticate(f.ctx, raw1); e != nil {
		t.Fatalf("G9 loser token disturbed: %v", e)
	}
	var gen int64
	if e := f.queryRow(t, `SELECT auth_generation FROM np_extseat WHERE agent_id=$1`, a.ID).Scan(&gen); e != nil || gen != 1 {
		t.Fatalf("G9 loser generation changed: %d %v", gen, e)
	}
	_ = ag2
}

func TestDedupG10ConcurrentSingleSeatPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g10")
	var wg sync.WaitGroup
	ids := make([]string, 2)
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, seat, _, e := f.s.IssueToken(f.ctx, p, "aa1", "helper.ho")
			ids[i], errs[i] = seat.ID, e
		}(i)
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || ids[0] != ids[1] {
		t.Fatalf("G10 paired concurrent: %v %v %s/%s", errs[0], errs[1], ids[0], ids[1])
	}
	if n := f.seatRows(t, p); n != 1 {
		t.Fatalf("G10 paired seat rows=%d", n)
	}
	pu := dedupPrincipal("g10-u")
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, seat, _, e := f.s.IssueTokenWithoutPair(f.ctx, pu, "aa1")
			ids[i], errs[i] = seat.ID, e
		}(i)
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || ids[0] != ids[1] {
		t.Fatalf("G10 unpaired concurrent: %v %v", errs[0], errs[1])
	}
	if n := f.seatRows(t, pu); n != 1 {
		t.Fatalf("G10 unpaired seat rows=%d", n)
	}
}

func TestDedupG11TargetSameNameNewIDNewSeatPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g11")
	_, a, _ := f.pairedIssue(t, p, "aa1", "helper.ho")
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_agent SET state='revoked' WHERE id='helper'`); e != nil {
		t.Fatal(e)
	}
	if _, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,created_at) VALUES('helper-new','helperowner','helper','helper','selfhost','active',$1)`, f.clock.now()); e != nil {
		t.Fatal(e)
	}
	_, b, _ := f.pairedIssue(t, p, "aa2", "helper.ho")
	if a.ID == b.ID {
		t.Fatal("G11 same-name new-ID target bound to old seat")
	}
}

func TestDedupG12ManualRestoreAndUnpairedMultiLivePG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g12")
	raw1, a, _ := f.pairedIssue(t, p, "aa1", "helper.ho")
	raw2, b, _, e := f.s.Reauthenticate(f.ctx, p, a.ID)
	if e != nil || a.ID != b.ID {
		t.Fatalf("G12 restore: %v", e)
	}
	if b.AuthGeneration != a.AuthGeneration+1 {
		t.Fatalf("G12 restore generation: %d/%d", a.AuthGeneration, b.AuthGeneration)
	}
	if _, e := f.s.Authenticate(f.ctx, raw1); !errors.Is(e, extshared.ErrTokenRevoked) {
		t.Fatalf("G12 restore old bearer not revoked under alpha: %v", e)
	}
	if _, e := f.s.Authenticate(f.ctx, raw2); e != nil {
		t.Fatalf("G12 restore new bearer denied: %v", e)
	}
	pu := dedupPrincipal("g12-u")
	rawu1, u1, _, e := f.s.IssueTokenWithoutPair(f.ctx, pu, "aa1")
	if e != nil {
		t.Fatal(e)
	}
	rawu2, u2, _, e := f.s.IssueTokenWithoutPair(f.ctx, pu, "aa2")
	if e != nil || u1.ID != u2.ID {
		t.Fatalf("G12 unpaired reuse: %v", e)
	}
	if u2.AuthGeneration != u1.AuthGeneration+1 {
		t.Fatalf("G12 unpaired generation: %d/%d", u1.AuthGeneration, u2.AuthGeneration)
	}
	if _, e := f.s.Authenticate(f.ctx, rawu1); !errors.Is(e, extshared.ErrTokenRevoked) {
		t.Fatalf("G12 unpaired old bearer not revoked under alpha: %v", e)
	}
	if _, e := f.s.Authenticate(f.ctx, rawu2); e != nil {
		t.Fatalf("G12 unpaired new bearer denied: %v", e)
	}
}

func TestDedupG13CopyPreferencePreservedPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g13")
	_, a, _ := f.pairedIssue(t, p, "aa1", "helper.ho")
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_agent SET feishu_copy_enabled=false WHERE id=$1`, a.ID); e != nil {
		t.Fatal(e)
	}
	_, b, _ := f.pairedIssue(t, p, "aa2", "helper.ho")
	if a.ID != b.ID {
		t.Fatal("G13 setup reuse failed")
	}
	var enabled bool
	if e := f.queryRow(t, `SELECT feishu_copy_enabled FROM np_agent WHERE id=$1`, a.ID).Scan(&enabled); e != nil || enabled {
		t.Fatalf("G13 copy preference reset: %v %v", enabled, e)
	}
}

func TestDedupG14MigrationIdempotentIndexPG(t *testing.T) {
	f := ordinaryFixture(t)
	ddl, e := os.ReadFile("../store/migrate/migrations/0116_extseat_dedup.sql")
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		if _, e := f.pool.Exec(f.ctx, f.access, string(ddl)); e != nil {
			t.Fatalf("G14 apply %d: %v", i, e)
		}
	}
	var present bool
	if e := f.queryRow(t, `SELECT to_regclass('np_extseat_paired_principal') IS NOT NULL`).Scan(&present); e != nil || !present {
		t.Fatalf("G14 index missing: %v %v", present, e)
	}
}

func TestDedupG15TwoClientsShareInboxLeasePG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g15")
	raw1, a, _ := f.pairedIssue(t, p, "aa1", "helper.ho")
	// 甲下再授权抬代际即失效旧枚；本格专测单收件箱租约机制，以夹具直插同代际第二枚构造两客户端。
	id2 := fmt.Sprintf("%032x", 777015)
	raw2 := id2 + "." + strings.Repeat("b", 64)
	now := f.clock.now()
	if _, e := f.pool.Exec(f.ctx, f.access, `INSERT INTO np_extseat_token(id,token_hash,seat_id,auth_generation,created_at,last_auth_at,expires_at,audience,scopes) VALUES($1,$2,$3,$4,$5,$5,$6,$7,$8)`, id2, identity.HashSecret(raw2), a.ID, a.AuthGeneration, now, now.Add(extshared.TokenTTL), f.s.Resource, extshared.ScopeString()); e != nil {
		t.Fatal(e)
	}
	if _, e := f.s.Authenticate(f.ctx, raw1); e != nil {
		t.Fatal(e)
	}
	if _, e := f.s.Authenticate(f.ctx, raw2); e != nil {
		t.Fatal(e)
	}
	f.ordinary(t, "ord-g15", "helper", a.AgentID)
	if _, e := f.s.EnqueueFromHelper(f.ctx, "helper", a.AgentID, "g15-msg", "shared inbox"); e != nil {
		t.Fatal(e)
	}
	first, e := f.s.Wait(directContext(), a, 0)
	if e != nil || len(first) != 1 {
		t.Fatalf("G15 first client wait=%d err=%v", len(first), e)
	}
	second, e := f.s.Wait(directContext(), a, 0)
	if e != nil || len(second) != 0 {
		t.Fatalf("G15 lease let second client take same message: %d err=%v", len(second), e)
	}
}

func TestDedupG16AlphaReauthSingleValidCredentialPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g16")
	raws := []string{}
	var seat Seat
	for i := 0; i < 5; i++ {
		raw, s, _, e := f.s.IssueTokenWithClient(f.ctx, p, "aa1", "helper.ho", "client-a")
		if e != nil {
			t.Fatal(e)
		}
		raws, seat = append(raws, raw), s
		f.clock.add(time.Second)
	}
	if seat.AuthGeneration != 5 {
		t.Fatalf("G16 alpha generation=%d want 5", seat.AuthGeneration)
	}
	for _, raw := range raws[:4] {
		if _, e := f.s.Authenticate(f.ctx, raw); !errors.Is(e, extshared.ErrTokenRevoked) {
			t.Fatalf("G16 older bearer not revoked under alpha: %v", e)
		}
	}
	if _, e := f.s.Authenticate(f.ctx, raws[4]); e != nil {
		t.Fatalf("G16 latest bearer denied: %v", e)
	}
	if d := f.auditDetails(t, "extseat.token_evicted", seat.ID); len(d) != 0 {
		t.Fatalf("G16 alpha must not evict rows: %+v", d)
	}
	issued := f.auditDetails(t, "extseat.token_issued", seat.ID)
	if len(issued) != 5 {
		t.Fatalf("G16 issued audit=%d", len(issued))
	}
	gens := map[string]bool{}
	for _, m := range issued {
		if gens[m["auth_generation"]] {
			t.Fatalf("G16 duplicate generation audit: %+v", m)
		}
		gens[m["auth_generation"]] = true
		if m["client_id"] != "client-a" || m["token_id"] == "" {
			t.Fatalf("G16 issued audit detail: %+v", m)
		}
	}
	for _, m := range issued {
		for _, v := range m {
			if strings.Contains(v, ".") && len(v) > 40 {
				t.Fatalf("G16 audit leaks bearer-like value: %q", v)
			}
		}
	}
}

func TestDedupG17RevokeAllLiveTokensPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g17")
	raws := []string{}
	var seat Seat
	for i := 0; i < 3; i++ {
		raw, s, _, e := f.s.IssueToken(f.ctx, p, "aa1", "helper.ho")
		if e != nil {
			t.Fatal(e)
		}
		raws, seat = append(raws, raw), s
	}
	if e := f.s.Revoke(f.ctx, seat.ID); e != nil {
		t.Fatal(e)
	}
	for _, raw := range raws {
		if _, e := f.s.Authenticate(f.ctx, raw); !errors.Is(e, extshared.ErrTokenRevoked) {
			t.Fatalf("G17 token survived Revoke: %v", e)
		}
	}
}

func TestDedupG18ConcurrentAlphaGenerationsSerialPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g18")
	raw0, seat, _, e := f.s.IssueToken(f.ctx, p, "aa1", "helper.ho")
	if e != nil {
		t.Fatal(e)
	}
	var mu sync.Mutex
	raws := []string{raw0}
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			raw, _, _, e := f.s.IssueToken(f.ctx, p, "aa1", "helper.ho")
			if e != nil {
				t.Error(e)
				return
			}
			mu.Lock()
			raws = append(raws, raw)
			mu.Unlock()
		}()
	}
	wg.Wait()
	var gen int64
	if e := f.queryRow(t, `SELECT auth_generation FROM np_extseat WHERE agent_id=$1`, seat.ID).Scan(&gen); e != nil || gen != 7 {
		t.Fatalf("G18 final generation=%d err=%v want 7", gen, e)
	}
	valid := 0
	for _, raw := range raws {
		if _, e := f.s.Authenticate(f.ctx, raw); e == nil {
			valid++
		} else if !errors.Is(e, extshared.ErrTokenRevoked) {
			t.Fatalf("G18 wrong rejection: %v", e)
		}
	}
	if valid != 1 {
		t.Fatalf("G18 alpha concurrent valid=%d want 1", valid)
	}
	if d := f.auditDetails(t, "extseat.token_evicted", seat.ID); len(d) != 0 {
		t.Fatalf("G18 alpha must not evict rows: %+v", d)
	}
	issued := f.auditDetails(t, "extseat.token_issued", seat.ID)
	gens := map[string]bool{}
	for _, m := range issued {
		if gens[m["auth_generation"]] {
			t.Fatalf("G18 duplicate generation audit: %+v", m)
		}
		gens[m["auth_generation"]] = true
	}
	if len(issued) != 7 || len(gens) != 7 {
		t.Fatalf("G18 issued=%d unique gens=%d want 7/7", len(issued), len(gens))
	}
}

func TestDedupG19UnpairedReusePreservesOrdinaryAndPreferencePG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g19")
	_, a, _, e := f.s.IssueTokenWithoutPair(f.ctx, p, "aa1")
	if e != nil {
		t.Fatal(e)
	}
	f.ordinary(t, "ord-g19", "helper", a.AgentID)
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_agent SET feishu_copy_enabled=false WHERE id=$1`, a.ID); e != nil {
		t.Fatal(e)
	}
	var shortBefore string
	if e := f.queryRow(t, `SELECT short_name FROM np_extseat WHERE agent_id=$1`, a.ID).Scan(&shortBefore); e != nil {
		t.Fatal(e)
	}
	_, b, _, e := f.s.IssueTokenWithoutPair(f.ctx, p, "aa2")
	if e != nil || a.ID != b.ID || a.Name != b.Name {
		t.Fatalf("G19 unpaired reuse identity: %v %s/%s", e, a.ID, b.ID)
	}
	if n := f.seatRows(t, p); n != 1 {
		t.Fatalf("G19 seat rows=%d", n)
	}
	var shortAfter string
	var member bool
	var enabled bool
	if e := f.queryRow(t, `SELECT short_name FROM np_extseat WHERE agent_id=$1`, a.ID).Scan(&shortAfter); e != nil || shortAfter != shortBefore {
		t.Fatalf("G19 short name written back: %q -> %q (%v)", shortBefore, shortAfter, e)
	}
	if e := f.queryRow(t, `SELECT EXISTS(SELECT 1 FROM np_group_member WHERE code='ord-g19' AND agent_id=$1)`, a.ID).Scan(&member); e != nil || !member {
		t.Fatalf("G19 ordinary membership cleared: %v %v", member, e)
	}
	if e := f.queryRow(t, `SELECT feishu_copy_enabled FROM np_agent WHERE id=$1`, a.ID).Scan(&enabled); e != nil || enabled {
		t.Fatalf("G19 copy preference reset: %v %v", enabled, e)
	}
}

func TestDedupG20ReuseKeepsAcceptedBindingNoBorrowPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g20")
	_, a, ag := f.pairedIssue(t, p, "aa1", "helper.ho")
	f.ordinary(t, "ord-g20", "helper", a.AgentID)
	receipt, e := f.s.Send(directContext(), a, "helper.ho", "accepted", "g20-key")
	if e != nil {
		t.Fatal(e)
	}
	var ref, target string
	var gen int64
	if e := f.queryRow(t, `SELECT route_ref,route_generation,target_agent_id FROM np_extseat_send_key WHERE delivery_id=$1`, receipt.DeliveryID).Scan(&ref, &gen, &target); e != nil {
		t.Fatal(e)
	}
	if _, e := f.pool.Exec(f.ctx, f.access, `UPDATE np_temp_group SET dissolved_at=$2, dissolve_reason='test' WHERE code=$1`, ag, f.clock.now()); e != nil {
		t.Fatal(e)
	}
	_, b, _, e := f.s.IssueToken(f.ctx, p, "aa2", "helper.ho")
	if e != nil || a.ID != b.ID {
		t.Fatalf("G20 reuse after dissolve: %v", e)
	}
	var ref2, target2 string
	var gen2 int64
	if e := f.queryRow(t, `SELECT route_ref,route_generation,target_agent_id FROM np_extseat_send_key WHERE delivery_id=$1`, receipt.DeliveryID).Scan(&ref2, &gen2, &target2); e != nil || ref2 != ref || gen2 != gen || target2 != target {
		t.Fatalf("G20 accepted binding changed: %s/%d/%s -> %s/%d/%s (%v)", ref, gen, target, ref2, gen2, target2, e)
	}
	borrow := extshared.WithRouting(f.ctx, extshared.Routing{Mode: "group", Kind: "temporary", Ref: ag})
	if _, e := f.s.Send(borrow, b, "helper.ho", "borrow", "g20-borrow"); e == nil {
		t.Fatal("G20 dissolved explicit group borrowed grant")
	}
	if _, e := f.s.Send(directContext(), b, "helper.ho", "ordinary still works", "g20-ok"); e != nil {
		t.Fatalf("G20 ordinary direct after reuse: %v", e)
	}
}

func TestDedupG21TransactionFailureZeroRevocationPG(t *testing.T) {
	f := ordinaryFixture(t)
	stream := make([]byte, 64)
	for i := range stream {
		stream[i] = byte(i + 1)
	}
	predictedIssueTID := hex.EncodeToString(stream[16:32])
	predictedRestoreID := hex.EncodeToString(stream[0:16])
	cases := []struct {
		name      string
		issue     func() (string, Seat, error)
		predicted string
	}{
		{"paired", func() (string, Seat, error) {
			raw, seat, _, e := f.s.IssueToken(f.ctx, dedupPrincipal("g21-p"), "aa1", "helper.ho")
			return raw, seat, e
		}, predictedIssueTID},
		{"unpaired", func() (string, Seat, error) {
			raw, seat, _, e := f.s.IssueTokenWithoutPair(f.ctx, dedupPrincipal("g21-u"), "aa1")
			return raw, seat, e
		}, predictedIssueTID},
		{"restore", func() (string, Seat, error) {
			raw, seat, _, e := f.s.IssueToken(f.ctx, dedupPrincipal("g21-r"), "aa1", "helper.ho")
			return raw, seat, e
		}, predictedRestoreID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw1, seat, e := tc.issue()
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 2; i++ {
				if tc.name == "restore" {
					if _, _, _, e := f.s.Reauthenticate(f.ctx, seat.Principal, seat.ID); e != nil {
						t.Fatal(e)
					}
				} else if _, _, e := tc.issue(); e != nil {
					t.Fatal(e)
				}
			}
			var curGen int64
			if e := f.queryRow(t, `SELECT auth_generation FROM np_extseat WHERE agent_id=$1`, seat.ID).Scan(&curGen); e != nil {
				t.Fatal(e)
			}
			latest, _, _, e := f.s.Reauthenticate(f.ctx, seat.Principal, seat.ID)
			if e != nil {
				t.Fatal(e)
			}
			curGen++
			f.insertLiveToken(t, seat.ID, tc.predicted, curGen)
			if n := f.liveTokenCount(t, seat.ID); n != 5 {
				t.Fatalf("G21 setup live=%d", n)
			}
			f.s.Rand = bytes.NewReader(stream)
			var failErr error
			if tc.name == "restore" {
				_, _, _, failErr = f.s.Reauthenticate(f.ctx, seat.Principal, seat.ID)
			} else {
				_, _, failErr = tc.issue()
			}
			f.s.Rand = nil
			if failErr == nil {
				t.Fatal("G21 conflicting insert did not fail")
			}
			if n := f.liveTokenCount(t, seat.ID); n != 5 {
				t.Fatalf("G21 failure deleted existing token rows: live=%d", n)
			}
			var afterGen int64
			if e := f.queryRow(t, `SELECT auth_generation FROM np_extseat WHERE agent_id=$1`, seat.ID).Scan(&afterGen); e != nil || afterGen != curGen {
				t.Fatalf("G21 failed txn advanced generation: %d want %d err=%v", afterGen, curGen, e)
			}
			if _, e := f.s.Authenticate(f.ctx, latest); e != nil {
				t.Fatalf("G21 latest setup bearer revoked by failed txn: %v", e)
			}
			if _, e := f.s.Authenticate(f.ctx, raw1); !errors.Is(e, extshared.ErrTokenRevoked) {
				t.Fatalf("G21 original bearer should be revoked by setup alpha reauths: %v", e)
			}
			if _, e := f.pool.Exec(f.ctx, f.access, `DELETE FROM np_extseat_token WHERE id=$1`, tc.predicted); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestDedupG22RecheckRevocationFreshRejectsPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g22")
	raw1, seat, _, e := f.s.IssueToken(f.ctx, p, "aa1", "helper.ho")
	if e != nil {
		t.Fatal(e)
	}
	f.s.PolicyRecheck = func(ctx context.Context, tx repo.Tx, s Seat, target string) error {
		_, e := tx.Exec(ctx, `UPDATE np_extseat_token SET revoked_at=$2 WHERE id=$1`, s.TokenID, f.clock.now())
		return e
	}
	raw2, _, _, e := f.s.IssueToken(f.ctx, p, "aa2", "helper.ho")
	f.s.PolicyRecheck = nil
	if e != nil {
		t.Fatal(e)
	}
	if _, e := f.s.Authenticate(f.ctx, raw2); !errors.Is(e, extshared.ErrTokenRevoked) {
		t.Fatalf("G22 revoked-during-wait token accepted: %v", e)
	}
	if _, e := f.s.Authenticate(f.ctx, raw1); !errors.Is(e, extshared.ErrTokenRevoked) {
		t.Fatalf("G22 alpha old token not revoked by generation bump: %v", e)
	}
	var gen int64
	if e := f.queryRow(t, `SELECT auth_generation FROM np_extseat WHERE agent_id=$1`, seat.ID).Scan(&gen); e != nil || gen != 2 {
		t.Fatalf("G22 generation=%d err=%v want 2", gen, e)
	}
}

func TestDedupG23NoGroupDenyAndCrossClientReusePG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g23")
	_, a, _, e := f.s.IssueTokenWithoutPair(f.ctx, p, "aa1")
	if e != nil {
		t.Fatal(e)
	}
	if _, e := f.s.Send(f.ctx, a, "helper.ho", "secret body", "g23"); !errors.Is(e, extshared.ErrNotPermitted) {
		t.Fatalf("G23 ungrouped send escaped: %v", e)
	}
	_, b, _, e := f.s.IssueTokenWithClient(f.ctx, p, "aa2", "helper.ho", "client-a")
	if e != nil {
		t.Fatal(e)
	}
	_, c, _, e := f.s.IssueTokenWithClient(f.ctx, p, "aa3", "helper.ho", "client-b")
	if e != nil || b.ID != c.ID {
		t.Fatalf("G23 cross-client reuse: %v", e)
	}
	issued := f.auditDetails(t, "extseat.token_issued", b.ID)
	clients := map[string]bool{}
	for _, m := range issued {
		clients[m["client_id"]] = true
	}
	if !clients["client-a"] || !clients["client-b"] {
		t.Fatalf("G23 client_id audit detail missing: %+v", issued)
	}
	_ = a
}

func TestDedupG24PolicyFailureRollsBackGenerationPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g24")
	raws := []string{}
	var seat Seat
	for i := 0; i < 4; i++ {
		raw, s, _, e := f.s.IssueToken(f.ctx, p, "aa1", "helper.ho")
		if e != nil {
			t.Fatal(e)
		}
		raws, seat = append(raws, raw), s
		f.clock.add(time.Second)
	}
	f.s.PolicyRecheck = func(ctx context.Context, tx repo.Tx, s Seat, target string) error {
		return extshared.ErrNotPermitted
	}
	if _, _, _, e := f.s.IssueToken(f.ctx, p, "aa2", "helper.ho"); e == nil {
		t.Fatal("G24 fail-closed policy stub accepted")
	}
	if n := f.liveTokenCount(t, seat.ID); n != 4 {
		t.Fatalf("G24 policy failure deleted token rows: live=%d", n)
	}
	var gen int64
	if e := f.queryRow(t, `SELECT auth_generation FROM np_extseat WHERE agent_id=$1`, seat.ID).Scan(&gen); e != nil || gen != 4 {
		t.Fatalf("G24 failed policy advanced generation: %d want 4 err=%v", gen, e)
	}
	for _, raw := range raws[:3] {
		if _, e := f.s.Authenticate(f.ctx, raw); !errors.Is(e, extshared.ErrTokenRevoked) {
			t.Fatalf("G24 older bearer not revoked under alpha: %v", e)
		}
	}
	if _, e := f.s.Authenticate(f.ctx, raws[3]); e != nil {
		t.Fatalf("G24 latest bearer revoked by rolled-back policy failure: %v", e)
	}
	if d := f.auditDetails(t, "extseat.token_evicted", seat.ID); len(d) != 0 {
		t.Fatalf("G24 alpha must not evict rows: %+v", d)
	}
	f.s.PolicyRecheck = nil
	f.clock.add(time.Second)
	raw5, _, _, e := f.s.IssueToken(f.ctx, p, "aa3", "helper.ho")
	if e != nil {
		t.Fatal(e)
	}
	if _, e := f.s.Authenticate(f.ctx, raws[3]); !errors.Is(e, extshared.ErrTokenRevoked) {
		t.Fatalf("G24 recovery generation bump missing: %v", e)
	}
	if _, e := f.s.Authenticate(f.ctx, raw5); e != nil {
		t.Fatal(e)
	}
	if n := f.liveTokenCount(t, seat.ID); n != 5 {
		t.Fatalf("G24 recovery live=%d", n)
	}
}
func TestDedupG25ManualRestoreTargetlessPolicyContractPG(t *testing.T) {
	f := ordinaryFixture(t)
	p := dedupPrincipal("g25")
	raw1, a, _ := f.pairedIssue(t, p, "aa1", "helper.ho")
	var groupTarget string
	if e := f.queryRow(t, `SELECT COALESCE(g.target_agent_id,'') FROM np_extseat s JOIN np_temp_group g ON g.code=s.ag_code WHERE s.agent_id=$1`, a.ID).Scan(&groupTarget); e != nil || groupTarget == "" {
		t.Fatalf("G25 fixture group target empty: %q err=%v", groupTarget, e)
	}
	calls := 0
	f.s.PolicyRecheck = func(ctx context.Context, tx repo.Tx, s Seat, target string) error {
		calls++
		if target != "" {
			return extshared.ErrNotPermitted
		}
		return nil
	}
	raw2, b, _, e := f.s.Reauthenticate(f.ctx, p, a.ID)
	f.s.PolicyRecheck = nil
	if e != nil {
		t.Fatalf("G25 targetless restore rejected by LT-contract stub: %v", e)
	}
	if calls != 1 {
		t.Fatalf("G25 policy recheck calls=%d want 1", calls)
	}
	if b.AuthGeneration != a.AuthGeneration+1 {
		t.Fatalf("G25 restore generation: %d/%d", a.AuthGeneration, b.AuthGeneration)
	}
	if _, e := f.s.Authenticate(f.ctx, raw1); !errors.Is(e, extshared.ErrTokenRevoked) {
		t.Fatalf("G25 old bearer not revoked under alpha: %v", e)
	}
	if _, e := f.s.Authenticate(f.ctx, raw2); e != nil {
		t.Fatalf("G25 new bearer denied: %v", e)
	}
}
