package feishuaccount

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"github.com/zhangzongchu2019/dingwei/internal/store/migrate"
	"github.com/zhangzongchu2019/dingwei/internal/store/pgtest"
	"strings"
	"testing"
	"time"
)

func TestFBObservationPG(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.Pool(t)
	ac, err := repo.NewAccessCtx("fb-test", "account-observation")
	if err != nil {
		t.Fatal(err)
	}
	if _, e := migrate.Migrate(ctx, pool, migrate.HubDomains()); e != nil {
		t.Fatal(e)
	}
	pg := &PG{Pool: pool, Access: ac}
	now := time.Now().UTC().Truncate(time.Microsecond)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := pool.Exec(ctx, ac, q, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec(`INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at)VALUES('alice','Alice','al','al','member','active',$1),('bob','Bob','bo','bo','member','active',$1),('exowner','Exowner','ex','ex','member','active',$1)`, now)
	exec(`INSERT INTO np_identity(provider,issuer,subject,user_id_lc)VALUES('feishu','botA','ou_FAKE000_000000_000000000','alice'),('feishu','botB','ou_FAKE000_000000_000000000','alice'),('feishu','botOther','ou_FAK_E000000_000000000','bob')`)
	proof := Proof{Kind: "bot", Issuer: "botA", AuthorityRef: "botA", Owner: "alice", App: "appA", Tenant: "tenant", Subject: "ou_FAKE000_000000_000000000", Epoch: "1"}
	svc := &Service{Store: pg, Enabled: true, Now: func() time.Time { return now }, CheckBot: func(_ context.Context, p Proof) error {
		if (p.Issuer == "botA" && p.App == "appA" || p.Issuer == "botB" && p.App == "appB") && p.Tenant == "tenant" && p.Epoch == "1" {
			return nil
		}
		return ErrDenied
	}}
	t.Run("FR1-009-missing-union-backfill-conflict", func(t *testing.T) {
		svc.ObserveVerifiedAccount(ctx, proof)
		p := proof
		p.UnionID = "on_FAKE0_000000_000000000"
		svc.ObserveVerifiedAccount(ctx, p)
		rows, e := pg.List(ctx, "alice", now)
		if e != nil {
			t.Fatal(e)
		}
		found := false
		for _, r := range rows {
			if r.Kind == "bot" && r.Issuer == "botA" {
				found = r.UnionID == p.UnionID && r.VerifiedAt.Equal(now)
			}
		}
		if !found {
			t.Fatal("FR1-009 verified union backfill missing")
		}
		p.UnionID = "on_FAKE0000000_00000_000000000"
		if e = pg.Observe(ctx, p, now.Add(time.Second)); !errors.Is(e, ErrConflict) {
			t.Fatalf("FR1-009 conflict overwritten: %v", e)
		}
		rows, e = pg.List(ctx, "alice", now.Add(time.Second))
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range rows {
			if r.Kind == "bot" && r.Issuer == "botA" && (r.UnionID == p.UnionID || !r.LastSeen.Equal(now)) {
				t.Fatal("FR1-009 conflict changed old observation")
			}
		}
	})
	t.Run("FR1-009-domain-owner-separation", func(t *testing.T) {
		before := func() int {
			r, e := pool.QueryRow(ctx, ac, `SELECT count(*) FROM np_feishu_account_observation`)
			if e != nil {
				t.Fatal(e)
			}
			var n int
			if e = r.Scan(&n); e != nil {
				t.Fatal(e)
			}
			return n
		}
		n := before()
		for _, mut := range []func(*Proof){func(p *Proof) { p.Owner = "bob" }, func(p *Proof) { p.App = "appB" }, func(p *Proof) { p.Tenant = "another" }, func(p *Proof) { p.Epoch = "old" }, func(p *Proof) { p.AuthorityRef = "botOther" }} {
			p := proof
			mut(&p)
			svc.ObserveVerifiedAccount(ctx, p)
		}
		if before() != n {
			t.Fatal("FR1-009 wrong owner/domain admitted")
		}
		p := proof
		p.Issuer = "botB"
		p.AuthorityRef = "botB"
		p.App = "appB"
		p.UnionID = "on_FAKE0_000000_000000000"
		svc.ObserveVerifiedAccount(ctx, p)
		rows, e := svc.List(ctx, "alice")
		if e != nil {
			t.Fatal(e)
		}
		kinds := map[string]bool{}
		for _, r := range rows {
			if r.Source == "bot" {
				kinds[r.SourceIssuer] = true
			}
		}
		if !kinds["botA"] || !kinds["botB"] {
			t.Fatal("FR1-009 cross-app sources merged or lost")
		}
		rawRows, err := pg.List(ctx, "bob", now)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rawRows {
			if row.Owner != "bob" {
				t.Fatal("FR1-010 SQL owner filter missing")
			}
		}
		rows, e = svc.List(ctx, "bob")
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range rows {
			if r.SourceIssuer == "botA" || r.SourceIssuer == "botB" {
				t.Fatal("FR1-010 cross-owner row leaked")
			}
		}
	})
	t.Run("FR1-009-oauth-ex-owner-exact-authority", func(t *testing.T) {
		exec(`INSERT INTO np_external_principal(id,provider,tenant_key,issuer,subject,union_id,display_name,owner_lc,created_at)VALUES('principal','feishu','tenant','oauthApp','ou_FAKE0_000000_000000002','','sameName','exowner',$1)`, now)
		exec(`INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,credential_hash,created_at)VALUES('oauth-seat','exowner','ext','ext','external','active','oauth-cred',$1)`, now)
		exec(`INSERT INTO np_extseat(agent_id,principal_id,short_name,ag_code,ag_generation,created_at)VALUES('oauth-seat','principal','ext','AG7',1,$1)`, now)
		p := Proof{Kind: "oauth", Issuer: "oauthApp", AuthorityRef: "oauth-seat", Owner: "exowner", App: "oauthApp", Tenant: "tenant", Subject: "ou_FAKE0_000000_000000002", UnionID: "on_FAKE_00000_000000000"}
		if e := pg.Observe(ctx, p, now); e != nil {
			t.Fatal(e)
		}
		for _, mut := range []func(*Proof){func(p *Proof) { p.Owner = "alice" }, func(p *Proof) { p.Issuer = "botA" }, func(p *Proof) { p.App = "another" }, func(p *Proof) { p.Tenant = "FEISHU_ID_FAKE_TEST_d9298a10d1" }, func(p *Proof) { p.Subject = "ou_FAKE000_000000_000000000" }, func(p *Proof) { p.AuthorityRef = "other-seat" }} {
			bad := p
			mut(&bad)
			if e := pg.Observe(ctx, bad, now); !errors.Is(e, ErrDenied) {
				t.Fatalf("FR1-009 OAuth forged authority: %v", e)
			}
		}
		rows, e := svc.List(ctx, "exowner")
		if e != nil || len(rows) != 1 || rows[0].Source != "oauth" || !strings.Contains(rows[0].Status, "未验证") {
			t.Fatalf("OAuth view invalid: %v rows=%d", e, len(rows))
		}
		exec(`UPDATE np_extseat SET revoked_at=$1 WHERE agent_id='oauth-seat'`, now)
		rows, e = svc.List(ctx, "exowner")
		if e != nil || len(rows) != 0 {
			t.Fatal("FR1-010 revoked OAuth authority visible")
		}
	})
	t.Run("FR1-010-recheck-moved-disabled-and-mask", func(t *testing.T) {
		rows, e := svc.List(ctx, "alice")
		if e != nil {
			t.Fatal(e)
		}
		b, _ := json.Marshal(rows)
		for _, canary := range []string{proof.Subject, "on_FAKE0_000000_000000000", "on_FAKE0000000_00000_000000000"} {
			if strings.Contains(string(b), canary) {
				t.Fatal("FR1-010 raw identifier in response")
			}
		}
		exec(`UPDATE np_identity SET user_id_lc='bob' WHERE issuer='botA'`)
		rows, e = svc.List(ctx, "alice")
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range rows {
			if r.SourceIssuer == "botA" {
				t.Fatal("FR1-010 moved authority visible to old owner")
			}
		}
		rows, e = svc.List(ctx, "bob")
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range rows {
			if r.Source == "bot" && r.SourceIssuer == "botA" {
				t.Fatal("FR1-010 old observation moved to new owner")
			}
		}
		exec(`UPDATE np_user SET state='disabled' WHERE user_id_lc='alice'`)
		rows, e = svc.List(ctx, "alice")
		if e != nil || len(rows) != 0 {
			t.Fatal("FR1-010 disabled owner visible")
		}
		exec(`UPDATE np_user SET state='active' WHERE user_id_lc='alice'`)
	})
	t.Run("FR1-010-read-does-not-renew-and-retention", func(t *testing.T) {
		rows, e := pg.List(ctx, "alice", now.Add(31*24*time.Hour))
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range rows {
			if !r.VerifiedAt.IsZero() {
				t.Fatal("FR1-010 expired recent observation visible")
			}
		}
		var old time.Time
		r, e := pool.QueryRow(ctx, ac, `SELECT last_seen_at FROM np_feishu_account_observation WHERE source_issuer='botB'`)
		if e != nil {
			t.Fatal(e)
		}
		if e = r.Scan(&old); e != nil || !old.Equal(now) {
			t.Fatal("FR1-010 GET renewed observation")
		}
		exec(`INSERT INTO np_feishu_account_audit(owner_lc,source_kind,result_type,observed_at)SELECT 'alice','bot','observed',$1 FROM generate_series(1,250)`, now.Add(-8*24*time.Hour))
		count := func() int {
			r, e := pool.QueryRow(ctx, ac, `SELECT (SELECT count(*) FROM np_feishu_account_observation)+(SELECT count(*) FROM np_feishu_account_audit)`)
			if e != nil {
				t.Fatal(e)
			}
			var n int
			if e = r.Scan(&n); e != nil {
				t.Fatal(e)
			}
			return n
		}
		before := count()
		if e = pg.Cleanup(ctx, now.Add(31*24*time.Hour), 200); e != nil {
			t.Fatal(e)
		}
		if before-count() != 200 {
			t.Fatal("FR1-009 cleanup budget not shared across tables")
		}
		for i := 0; i < 3; i++ {
			if e = pg.Cleanup(ctx, now.Add(31*24*time.Hour), 200); e != nil {
				t.Fatal(e)
			}
		}
		r, e = pool.QueryRow(ctx, ac, `SELECT count(*) FROM np_identity`)
		if e != nil {
			t.Fatal(e)
		}
		var n int
		if e = r.Scan(&n); e != nil || n != 3 {
			t.Fatal("FR1-009 cleanup deleted authentication")
		}
	})
}

type failedStore struct{ wait bool }

func (f failedStore) Observe(ctx context.Context, _ Proof, _ time.Time) error {
	if f.wait {
		<-ctx.Done()
		return ctx.Err()
	}
	return errors.New("private_open_id_canary private_union_canary upstream_token_canary")
}
func (f failedStore) List(context.Context, string, time.Time) ([]Record, error) { return nil, nil }
func (f failedStore) Cleanup(context.Context, time.Time, int) error             { return nil }
func TestFBPrivacyFailureAndMask(t *testing.T) {
	for _, wait := range []bool{false, true} {
		var logs []string
		s := &Service{Enabled: true, Store: failedStore{wait: wait}, LogResult: func(v string) { logs = append(logs, v) }}
		p := Proof{Kind: "oauth", Issuer: "app", AuthorityRef: "seat", Owner: "owner", App: "app", Tenant: "tenant", Subject: "ou_FAKE000_000000001", UnionID: "on_FAKE000_000000000"}
		start := time.Now()
		s.ObserveVerifiedAccount(context.Background(), p)
		if time.Since(start) > time.Second {
			t.Fatal("FR1-009 observation not bounded")
		}
		s.ObserveVerifiedAccount(context.Background(), p)
		if len(logs) != 1 || logs[0] != "unavailable" {
			t.Fatal("FR1-009 unsafe or unlimited error log")
		}
		if strings.Contains(fmt.Sprintf("%+v %#v", p, p), p.Subject) {
			t.Fatal("FR1-009 debug proof leaked PII")
		}
	}
	for _, s := range []string{"a", "ou_FF", "短标识"} {
		if Mask(s) != "****" {
			t.Fatal("FR1-010 short identifier exposed")
		}
	}
	if Mask("ou_FAKE000000_000000000") != "ou_****6789" || Mask("") != "未获取" {
		t.Fatal("FR1-010 mask contract")
	}
}

type cleanupStore struct {
	failedStore
	calls  int
	cancel context.CancelFunc
}

func (s *cleanupStore) Cleanup(ctx context.Context, _ time.Time, limit int) error {
	s.calls++
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) > 2*time.Second || limit != 200 {
		panic("FR1-009 cleanup lost deadline/budget")
	}
	s.cancel()
	return nil
}
func TestFBMaintenanceIndependentOfCapture(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	st := &cleanupStore{cancel: cancel}
	s := &Service{Store: st, Enabled: false}
	ticks := make(chan time.Time, 1)
	ticks <- time.Now()
	s.maintainTicks(ctx, ticks)
	if st.calls != 1 {
		t.Fatal("FR1-009 disabled capture stopped observation cleanup")
	}
}

func TestFBPGDomainAndPrivacy(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.Pool(t)
	ac, err := repo.NewAccessCtx("fb-test", "account-observation")
	if err != nil {
		t.Fatal(err)
	}
	if _, e := migrate.Migrate(ctx, pool, migrate.HubDomains()); e != nil {
		t.Fatal(e)
	}
	rows, e := pool.Query(ctx, ac, `SELECT column_name FROM information_schema.columns WHERE table_schema=current_schema() AND table_name IN('np_feishu_account_observation','np_feishu_account_audit')`)
	if e != nil {
		t.Fatal(e)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var col string
		if e = rows.Scan(&col); e != nil {
			t.Fatal(e)
		}
		n++
		for _, forbidden := range []string{"token", "password", "secret", "profile", "body", "name"} {
			if strings.Contains(col, forbidden) {
				t.Fatalf("FR1-009 sensitive persistence column %s", col)
			}
		}
	}
	if e = rows.Err(); e != nil || n == 0 {
		t.Fatal("FR1-009 schema missing")
	}
	// Separate fanout database must never acquire identity account observations.
	fan := pgtest.Pool(t)
	if _, e = migrate.Migrate(ctx, fan, []migrate.Domain{migrate.DomainFanout}); e != nil {
		t.Fatal(e)
	}
	r, e := fan.QueryRow(ctx, ac, `SELECT to_regclass('np_feishu_account_observation') IS NULL`)
	if e != nil {
		t.Fatal(e)
	}
	var absent bool
	if e = r.Scan(&absent); e != nil || !absent {
		t.Fatal("FR1-009 observation escaped identity PG")
	}
}
