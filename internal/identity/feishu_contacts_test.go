package identity_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

func contactPG(t *testing.T) (*identity.PGStore, *repo.Pool, repo.AccessCtx, time.Time) {
	t.Helper()
	p, a := pgSchemaFactory(t)(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	ctx := context.Background()
	if _, e := p.Exec(ctx, a, identity.PGSchemaSQL); e != nil {
		t.Fatal(e)
	}
	for _, owner := range []string{"alice", "bob"} {
		if _, e := p.Exec(ctx, a, `INSERT INTO np_user(user_id_lc,user_id,short_name,short_name_lc,type,state,created_at) VALUES($1,$1,$1,$1,'member','active',$2)`, owner, now); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := p.Exec(ctx, a, `INSERT INTO np_agent(id,owner_lc,name,name_lc,origin,state,credential_hash,created_at) VALUES('agent','alice','leader','leader','selfhost','active','cred',$1)`, now); e != nil {
		t.Fatal(e)
	}
	return identity.NewPGStore(p), p, a, now
}
func contactInvite(now time.Time) identity.ContactInvite {
	return identity.ContactInvite{ID: identity.ContactRandom(), Owner: "alice", AgentID: "agent", Digest: identity.ContactDigest("synthetic-code"), Expires: now.Add(identity.ContactInviteTTL), Scope: identity.ContactScope{Bot: "bot", App: "app", Tenant: "tenant", Epoch: "e1"}}
}
func contactHuman(i identity.ContactInvite) identity.ContactPrincipal {
	return identity.ContactPrincipal{ContactScope: i.Scope, OpenID: "ou_FA_KE00000_000000"}
}
func mustContact(t *testing.T, s *identity.PGStore, i identity.ContactInvite, now time.Time) *identity.ContactGrant {
	t.Helper()
	if e := s.CreateContactInvite(context.Background(), i, now); e != nil {
		t.Fatal(e)
	}
	g, e := s.RedeemContactInvite(context.Background(), i.Digest, contactHuman(i), now)
	if e != nil {
		t.Fatal(e)
	}
	return g
}
func TestFPMCodePG(t *testing.T) {
	for _, kind := range []string{"valid", "expired", "expiry-boundary", "replay", "tenant", "app", "epoch", "inactive-agent", "disabled-owner", "wrong-owner", "disabled-pm"} {
		t.Run(kind, func(t *testing.T) {
			s, p, a, now := contactPG(t)
			ctx := context.Background()
			i := contactInvite(now)
			if kind == "wrong-owner" {
				i.Owner = "bob"
				if e := s.CreateContactInvite(ctx, i, now); e == nil {
					t.Fatal("FPM_OWNER_SCOPE: foreign owner generated code")
				}
				return
			}
			if e := s.CreateContactInvite(ctx, i, now); e != nil {
				t.Fatal(e)
			}
			human := contactHuman(i)
			at := now
			switch kind {
			case "expired":
				at = i.Expires.Add(time.Minute)
			case "expiry-boundary":
				at = i.Expires
			case "replay":
				if _, e := s.RedeemContactInvite(ctx, i.Digest, human, at); e != nil {
					t.Fatal(e)
				}
			case "tenant":
				human.Tenant = "other"
			case "app":
				human.App = "other"
			case "epoch":
				human.Epoch = "other"
			case "inactive-agent":
				_, _ = p.Exec(ctx, a, `UPDATE np_agent SET state='suspended' WHERE id='agent'`)
			case "disabled-owner":
				_, _ = p.Exec(ctx, a, `UPDATE np_user SET state='disabled' WHERE user_id_lc='alice'`)
			case "disabled-pm":
				_, _ = p.Exec(ctx, a, `UPDATE np_user SET state='disabled' WHERE user_id_lc='bob'`)
				_, _ = p.Exec(ctx, a, `INSERT INTO np_identity(provider,issuer,subject,user_id_lc) VALUES('feishu','bot',$1,'bob')`, human.OpenID)
			}
			g, e := s.RedeemContactInvite(ctx, i.Digest, human, at)
			if kind == "valid" {
				if e != nil || g == nil || g.AgentID != "agent" {
					t.Fatal("FPM_VALID_BIND", e)
				}
				return
			}
			if e == nil {
				t.Fatal("FPM_CODE_REJECT: unauthorized binding succeeded", kind)
			}
		})
	}
}
func TestFPMConcurrencyAndCodePrivacyPG(t *testing.T) {
	s, p, a, now := contactPG(t)
	ctx := context.Background()
	i := contactInvite(now)
	if e := s.CreateContactInvite(ctx, i, now); e != nil {
		t.Fatal(e)
	}
	var wins atomic.Int32
	var wg sync.WaitGroup
	for n := 0; n < 12; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := s.RedeemContactInvite(ctx, i.Digest, contactHuman(i), now); e == nil {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatal("FPM_SINGLE_USE: winners", wins.Load())
	}
	rows, e := p.Query(ctx, a, `SELECT action,actor_hash,target_id FROM np_feishu_contact_audit`)
	if e != nil {
		t.Fatal(e)
	}
	defer rows.Close()
	for rows.Next() {
		var x, y, z string
		if e = rows.Scan(&x, &y, &z); e != nil {
			t.Fatal(e)
		}
		if strings.Contains(x+y+z, "ou_FX") || strings.Contains(x+y+z, "synthetic-code") {
			t.Fatal("FPM_AUDIT_SECRET: plaintext credential in audit")
		}
	}
}
func TestFPMOutboxRevokeAndRegrantPG(t *testing.T) {
	s, p, a, now := contactPG(t)
	ctx := context.Background()
	i := contactInvite(now)
	g := mustContact(t, s, i, now)
	job := identity.ContactJob{ID: "job", GrantID: g.ID, AgentID: "agent", Credential: "cred", Bot: "bot", Recipient: g.Principal.OpenID, Text: "private_body_canary", Digest: identity.ContactDigest("payload")}
	if e := s.EnqueueContactJob(ctx, job, now); e != nil {
		t.Fatal(e)
	}
	if e := s.EnqueueContactJob(ctx, job, now); e != nil {
		t.Fatal("FPM_IDEMPOTENT", e)
	}
	changed := job
	changed.Digest = "different"
	if e := s.EnqueueContactJob(ctx, changed, now); e == nil {
		t.Fatal("FPM_PAYLOAD_CONFLICT")
	}
	if e := s.RevokeContact(ctx, "bob", g.ID, now); e == nil {
		t.Fatal("FPM_REVOKE_OWNER")
	}
	if e := s.RevokeContact(ctx, "alice", g.ID, now); e != nil {
		t.Fatal(e)
	}
	if e := s.WithContactGrant(ctx, g.ID, now, func(identity.ContactGrant) error { t.Fatal("FPM_REVOKED_INBOUND: delivered"); return nil }); e == nil {
		t.Fatal("FPM_REVOKED_INBOUND")
	}
	i.ID = identity.ContactRandom()
	i.Digest = identity.ContactDigest("another-code")
	newg := mustContact(t, s, i, now)
	if newg.ID == g.ID {
		t.Fatal("FPM_GENERATION")
	}
	j, e := s.BeginContactJob(ctx, now)
	if e != nil || j == nil || j.State != "denied" {
		t.Fatal("FPM_OLD_QUEUED_REVOKE", j, e)
	}
	if e = s.EnqueueContactJob(ctx, job, now); e == nil {
		t.Fatal("FPM_OLD_JOB_REAUTHORIZE")
	}
	var n int
	r, _ := p.QueryRow(ctx, a, `SELECT count(*) FROM np_feishu_contact_audit WHERE action='outbound_denied'`)
	_ = r.Scan(&n)
	if n != 1 {
		t.Fatal("FPM_REJECT_AUDIT", n)
	}
}
func TestFPMOutboxPhysicalFencePG(t *testing.T) {
	s, _, _, now := contactPG(t)
	ctx := context.Background()
	g := mustContact(t, s, contactInvite(now), now)
	j := identity.ContactJob{ID: "once", GrantID: g.ID, AgentID: "agent", Credential: "cred", Bot: "bot", Recipient: g.Principal.OpenID, Text: "message", Digest: identity.ContactDigest("message")}
	if e := s.EnqueueContactJob(ctx, j, now); e != nil {
		t.Fatal(e)
	}
	first, e := s.BeginContactJob(ctx, now)
	if e != nil || first == nil || first.State != "admitted" {
		t.Fatal("FPM_FIRST_ADMISSION", e)
	}
	again, e := s.BeginContactJob(ctx, now)
	if e != nil || again != nil {
		t.Fatal("FPM_NO_RETRY_AFTER_CRASH", e)
	}
	if e = s.CompleteContactJob(ctx, j.ID, "", now); e != nil {
		t.Fatal(e)
	}
	got, _ := s.ContactJob(ctx, j.ID)
	if got.State != "unknown" {
		t.Fatal("FPM_UNKNOWN", got)
	}
	again, e = s.BeginContactJob(ctx, now)
	if e != nil || again != nil {
		t.Fatal("FPM_UNKNOWN_NO_RESEND", e)
	}
}
func TestFPMAuditAtomicPG(t *testing.T) {
	s, p, a, now := contactPG(t)
	ctx := context.Background()
	i := contactInvite(now)
	if _, e := p.Exec(ctx, a, `CREATE FUNCTION fail_contact_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic audit unavailable'; END $$; CREATE TRIGGER fail_contact_audit BEFORE INSERT ON np_feishu_contact_audit FOR EACH ROW EXECUTE FUNCTION fail_contact_audit()`); e != nil {
		t.Fatal(e)
	}
	if e := s.CreateContactInvite(ctx, i, now); e == nil {
		t.Fatal("FPM_AUDIT_FAIL_CLOSED")
	}
	var n int
	r, _ := p.QueryRow(ctx, a, `SELECT count(*) FROM np_feishu_contact_invite`)
	_ = r.Scan(&n)
	if n != 0 {
		t.Fatal("FPM_NO_PARTIAL_INVITE", n)
	}
	_, _ = p.Exec(ctx, a, `DROP TRIGGER fail_contact_audit ON np_feishu_contact_audit`)
	g := mustContact(t, s, i, now)
	if _, e := p.Exec(ctx, a, `CREATE TRIGGER fail_contact_audit BEFORE INSERT ON np_feishu_contact_audit FOR EACH ROW EXECUTE FUNCTION fail_contact_audit()`); e != nil {
		t.Fatal(e)
	}
	if e := s.RevokeContact(ctx, "alice", g.ID, now); e == nil {
		t.Fatal("FPM_REVOKE_AUDIT_FAIL")
	}
	got, e := s.CheckContactGrant(ctx, g.ID)
	if e != nil || got.Revoked {
		t.Fatal("FPM_REVOKE_ATOMIC", e)
	}
	b, _ := json.Marshal(got)
	if !strings.Contains(string(b), "AgentID") {
		t.Fatal(fmt.Sprint(got))
	}
}

func TestFPMThrottleAndSuspendedRevokePG(t *testing.T) {
	s, p, a, now := contactPG(t)
	ctx := context.Background()
	g := mustContact(t, s, contactInvite(now), now)
	for n := 0; n < 20; n++ {
		if e := s.ContactBindingAttempt(ctx, g.PrincipalID, now); e != nil {
			t.Fatal(e)
		}
	}
	if e := s.ContactBindingAttempt(ctx, g.PrincipalID, now); e == nil {
		t.Fatal("FPM_BINDING_RATE_LIMIT")
	}
	if e := s.ContactBindingAttempt(ctx, g.PrincipalID, now.Add(time.Minute)); e != nil {
		t.Fatal("FPM_BINDING_RATE_RECOVERY", e)
	}
	if _, e := p.Exec(ctx, a, `UPDATE np_agent SET state='suspended' WHERE id='agent'`); e != nil {
		t.Fatal(e)
	}
	if e := s.RevokeContact(ctx, "alice", g.ID, now); e != nil {
		t.Fatal("FPM_OWNER_CANNOT_REVOKE_PAUSED", e)
	}
}

// An authorized auditor follows the persisted grant link, not a plaintext
// OpenID audit column or a guess from a digest. Two PMs catch cross-linking.
func TestFPMAuditGrantOpenIDTraceabilityPG(t *testing.T) {
	s, p, a, now := contactPG(t)
	ctx := context.Background()
	want := map[string]identity.ContactPrincipal{}
	for _, openID := range []string{"ou_FAKE0_00_000", "ou_FAKE0_00_001"} {
		invite := contactInvite(now)
		invite.Digest = identity.ContactDigest("synthetic-code-" + openID)
		principal := contactHuman(invite)
		principal.OpenID = openID
		if err := s.CreateContactInvite(ctx, invite, now); err != nil {
			t.Fatal(err)
		}
		grant, err := s.RedeemContactInvite(ctx, invite.Digest, principal, now)
		if err != nil {
			t.Fatal(err)
		}
		want[grant.ID] = principal
	}
	rows, err := p.Query(ctx, a, `SELECT audit.target_id,audit.actor_hash,
		g.body->'Principal'->>'OpenID'
		FROM np_feishu_contact_audit audit
		JOIN np_feishu_contact_grant g ON g.id=audit.target_id
		WHERE audit.action='code_used' ORDER BY audit.id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var grantID, actorHash, recoveredOpenID string
		if err := rows.Scan(&grantID, &actorHash, &recoveredOpenID); err != nil {
			t.Fatal(err)
		}
		principal, ok := want[grantID]
		if !ok || seen[grantID] || recoveredOpenID != principal.OpenID {
			t.Fatal("FPM_AUDIT_GRANT_TRACE: audit must identify its original PM through the grant")
		}
		if actorHash != identity.ContactDigest(principal.ID()) || actorHash == recoveredOpenID {
			t.Fatal("FPM_AUDIT_ACTOR_TRACE: persisted digest must match the linked authenticated principal")
		}
		seen[grantID] = true
	}
	if rows.Err() != nil {
		t.Fatal(rows.Err())
	}
	if len(seen) != len(want) {
		t.Fatal("FPM_AUDIT_GRANT_TRACE: every binding audit must retain a resolvable grant link")
	}
	var plaintextRows int
	row, err := p.QueryRow(ctx, a, `SELECT count(*) FROM np_feishu_contact_audit
		WHERE actor_hash LIKE '%ou_FAKE0_00_%' OR target_id LIKE '%ou_FAKE0_00_%'`)
	if err != nil {
		t.Fatal(err)
	}
	if err := row.Scan(&plaintextRows); err != nil || plaintextRows != 0 {
		t.Fatal("FPM_AUDIT_PRIVACY: OpenID must not be plaintext in audit fields", err)
	}
}
