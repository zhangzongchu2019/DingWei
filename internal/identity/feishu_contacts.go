package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// ContactScope is an authenticated bot domain, not a claimed body address.
type ContactScope struct{ Bot, App, Tenant, Epoch string }
type ContactPrincipal struct {
	ContactScope
	OpenID string
}

func (p ContactPrincipal) ID() string {
	return ContactDigest(p.Bot + "\x00" + p.App + "\x00" + p.Tenant + "\x00" + p.Epoch + "\x00" + p.OpenID)
}
func ContactDigest(v string) string { b := sha256.Sum256([]byte(v)); return hex.EncodeToString(b[:]) }
func ContactRandom() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}

var ErrContactDenied = errors.New("feishu_contact_denied")

// ContactInviteTTL is shared by invite generation and the persistence ceiling.
const ContactInviteTTL = 60 * time.Minute

type ContactInvite struct {
	ID, Owner, AgentID, Digest string
	Scope                      ContactScope
	Expires                    time.Time
	Used                       bool
}
type ContactGrant struct {
	ID, Owner, AgentID, PrincipalID string
	Principal                       ContactPrincipal
	Revoked                         bool
	Created                         time.Time
}
type ContactJob struct {
	ID, GrantID, AgentID, Credential, Bot, Recipient, Text, Digest, State, PhysicalID string
	Created                                                                           time.Time
}
type FeishuContactStore interface {
	ContactBindingAttempt(context.Context, string, time.Time) error
	CreateContactInvite(context.Context, ContactInvite, time.Time) error
	RedeemContactInvite(context.Context, string, ContactPrincipal, time.Time) (*ContactGrant, error)
	ContactSubjectKnown(context.Context, string, string) (bool, error)
	ContactGrants(context.Context, string) ([]ContactGrant, error)
	ContactOwnerGrants(context.Context, string, string) ([]ContactGrant, error)
	RevokeContact(context.Context, string, string, time.Time) error
	ContactInboundGrant(context.Context, string) (string, error)
	ReserveContactInbound(context.Context, string, string, string, bool, time.Time) error
	ContactSelection(context.Context, string) (string, error)
	SelectContact(context.Context, string, string, time.Time) error
	CheckContactGrant(context.Context, string) (*ContactGrant, error)
	WithContactGrant(context.Context, string, time.Time, func(ContactGrant) error) error
	EnqueueContactJob(context.Context, ContactJob, time.Time) error
	ContactJob(context.Context, string) (*ContactJob, error)
	BeginContactJob(context.Context, time.Time) (*ContactJob, error)
	CompleteContactJob(context.Context, string, string, time.Time) error
}

// All contact authority changes serialize on one advisory lock, including
// revocation and physical-send admission. Low-volume PM traffic, not a global
// Agent message lock. No API call is made inside this transaction.
func (s *PGStore) contactTx(ctx context.Context, fn func(repo.Tx) error) error {
	return s.inTx(ctx, func(tx repo.Tx) error {
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(22133)`); e != nil {
			return e
		}
		return fn(tx)
	})
}
func contactAudit(ctx context.Context, tx repo.Tx, action, actor, target string, now time.Time) error {
	_, e := tx.Exec(ctx, `INSERT INTO np_feishu_contact_audit(action,actor_hash,target_id,at) VALUES($1,$2,$3,$4)`, action, ContactDigest(actor), target, now)
	return e
}
func contactJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
func contactRead(row rowScanner, v any) error {
	var b []byte
	if e := row.Scan(&b); e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}
func contactAgent(ctx context.Context, tx repo.Tx, id, owner string) error {
	var actual, agentState, userState string
	e := tx.QueryRow(ctx, `SELECT a.owner_lc,a.state,u.state FROM np_agent a JOIN np_user u ON u.user_id_lc=a.owner_lc WHERE a.id=$1 FOR SHARE OF a,u`, id).Scan(&actual, &agentState, &userState)
	if e != nil {
		return e
	}
	if actual != owner || agentState != "active" || userState != "active" {
		return ErrContactDenied
	}
	return nil
}
func contactGrant(ctx context.Context, tx repo.Tx, id string) (ContactGrant, error) {
	var g ContactGrant
	if e := contactRead(tx.QueryRow(ctx, `SELECT body FROM np_feishu_contact_grant WHERE id=$1 FOR UPDATE`, id), &g); e != nil {
		return g, e
	}
	if g.Revoked {
		return g, ErrContactDenied
	}
	if e := contactAgent(ctx, tx, g.AgentID, g.Owner); e != nil {
		return g, e
	}
	// A linked disabled member cannot evade platform suspension as an unbound PM.
	var active bool
	e := tx.QueryRow(ctx, `SELECT NOT EXISTS(SELECT 1 FROM np_identity i JOIN np_user u ON u.user_id_lc=i.user_id_lc WHERE i.provider='feishu' AND i.issuer=$1 AND i.subject=$2 AND u.state<>'active')`, g.Principal.Bot, g.Principal.OpenID).Scan(&active)
	if e != nil {
		return g, e
	}
	if !active {
		return g, ErrContactDenied
	}
	return g, nil
}
func (s *PGStore) CreateContactInvite(ctx context.Context, in ContactInvite, now time.Time) error {
	return s.contactTx(ctx, func(tx repo.Tx) error {
		if in.ID == "" || len(in.Digest) != 64 || in.Scope.Bot == "" || in.Scope.App == "" || in.Scope.Tenant == "" || in.Scope.Epoch == "" || !in.Expires.After(now) || in.Expires.After(now.Add(ContactInviteTTL)) {
			return ErrContactDenied
		}
		if e := contactAgent(ctx, tx, in.AgentID, in.Owner); e != nil {
			return e
		}
		var count int
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM np_feishu_contact_invite WHERE owner_lc=$1 AND expires_at>$2`, in.Owner, now).Scan(&count); e != nil {
			return e
		}
		if count >= 20 {
			return ErrContactDenied
		}
		_, e := tx.Exec(ctx, `INSERT INTO np_feishu_contact_invite(id,owner_lc,digest,expires_at,body) VALUES($1,$2,$3,$4,$5)`, in.ID, in.Owner, in.Digest, in.Expires, contactJSON(in))
		if e != nil {
			return e
		}
		return contactAudit(ctx, tx, "code_generated", in.Owner, in.ID, now)
	})
}
func (s *PGStore) RedeemContactInvite(ctx context.Context, digest string, p ContactPrincipal, now time.Time) (*ContactGrant, error) {
	var out ContactGrant
	err := s.contactTx(ctx, func(tx repo.Tx) error {
		var i ContactInvite
		if e := contactRead(tx.QueryRow(ctx, `SELECT body FROM np_feishu_contact_invite WHERE digest=$1 FOR UPDATE`, digest), &i); e != nil {
			if noRows(e) {
				return ErrContactDenied
			}
			return e
		}
		if i.Used || !now.Before(i.Expires) || i.Scope != p.ContactScope || p.OpenID == "" {
			return ErrContactDenied
		}
		if e := contactAgent(ctx, tx, i.AgentID, i.Owner); e != nil {
			return e
		}
		// Rebinding creates a fresh grant; old queued jobs remain bound to the old ID.
		rows, e := tx.Query(ctx, `SELECT body FROM np_feishu_contact_grant WHERE principal_id=$1 AND agent_id=$2`, p.ID(), i.AgentID)
		if e != nil {
			return e
		}
		var prior []ContactGrant
		for rows.Next() {
			var g ContactGrant
			if e = contactRead(rows, &g); e != nil {
				rows.Close()
				return e
			}
			prior = append(prior, g)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return e
		}
		for _, g := range prior {
			g.Revoked = true
			if _, e = tx.Exec(ctx, `UPDATE np_feishu_contact_grant SET body=$2 WHERE id=$1`, g.ID, contactJSON(g)); e != nil {
				return e
			}
		}
		out = ContactGrant{ID: ContactRandom(), Owner: i.Owner, AgentID: i.AgentID, PrincipalID: p.ID(), Principal: p, Created: now}
		if _, e = tx.Exec(ctx, `INSERT INTO np_feishu_contact_grant(id,principal_id,agent_id,owner_lc,body) VALUES($1,$2,$3,$4,$5)`, out.ID, out.PrincipalID, out.AgentID, out.Owner, contactJSON(out)); e != nil {
			return e
		}
		// This validation also rejects a linked disabled PM before consuming the code.
		if _, e = contactGrant(ctx, tx, out.ID); e != nil {
			return e
		}
		i.Used = true
		if _, e = tx.Exec(ctx, `UPDATE np_feishu_contact_invite SET body=$2 WHERE id=$1`, i.ID, contactJSON(i)); e != nil {
			return e
		}
		if e = contactAudit(ctx, tx, "code_used", p.ID(), out.ID, now); e != nil {
			return e
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}
func (s *PGStore) contactList(ctx context.Context, query string, args ...any) ([]ContactGrant, error) {
	rows, e := s.pool.Query(ctx, s.t, query, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []ContactGrant
	for rows.Next() {
		var g ContactGrant
		if e = contactRead(rows, &g); e != nil {
			return nil, e
		}
		out = append(out, g)
	}
	return out, rows.Err()
}
func (s *PGStore) ContactGrants(ctx context.Context, id string) ([]ContactGrant, error) {
	return s.contactList(ctx, `SELECT body FROM np_feishu_contact_grant WHERE principal_id=$1 ORDER BY id`, id)
}
func (s *PGStore) ContactOwnerGrants(ctx context.Context, owner, agent string) ([]ContactGrant, error) {
	return s.contactList(ctx, `SELECT body FROM np_feishu_contact_grant WHERE owner_lc=$1 AND agent_id=$2 ORDER BY id`, owner, agent)
}
func (s *PGStore) RevokeContact(ctx context.Context, owner, id string, now time.Time) error {
	return s.contactTx(ctx, func(tx repo.Tx) error {
		var g ContactGrant
		if e := contactRead(tx.QueryRow(ctx, `SELECT body FROM np_feishu_contact_grant WHERE id=$1 FOR UPDATE`, id), &g); e != nil {
			return e
		}
		if g.Owner != owner {
			return ErrContactDenied
		}
		var actual, userState string
		if e := tx.QueryRow(ctx, `SELECT a.owner_lc,u.state FROM np_agent a JOIN np_user u ON u.user_id_lc=a.owner_lc WHERE a.id=$1 FOR SHARE OF a,u`, g.AgentID).Scan(&actual, &userState); e != nil {
			return e
		}
		if actual != owner || userState != "active" {
			return ErrContactDenied
		}
		g.Revoked = true
		if _, e := tx.Exec(ctx, `UPDATE np_feishu_contact_grant SET body=$2 WHERE id=$1`, id, contactJSON(g)); e != nil {
			return e
		}
		return contactAudit(ctx, tx, "revoked", owner, id, now)
	})
}
func (s *PGStore) ContactSelection(ctx context.Context, principal string) (string, error) {
	r, e := s.queryRow(ctx, `SELECT grant_id FROM np_feishu_contact_selection WHERE principal_id=$1`, principal)
	if e != nil {
		return "", e
	}
	var id string
	e = r.Scan(&id)
	if noRows(e) {
		return "", nil
	}
	return id, e
}
func (s *PGStore) SelectContact(ctx context.Context, principal, grant string, now time.Time) error {
	return s.contactTx(ctx, func(tx repo.Tx) error {
		if grant != "" {
			g, e := contactGrant(ctx, tx, grant)
			if e != nil {
				return e
			}
			if g.PrincipalID != principal {
				return ErrContactDenied
			}
		}
		_, e := tx.Exec(ctx, `INSERT INTO np_feishu_contact_selection(principal_id,grant_id) VALUES($1,$2) ON CONFLICT(principal_id) DO UPDATE SET grant_id=excluded.grant_id`, principal, grant)
		return e
	})
}

// Commit admission/audit before any cross-store enqueue or physical write.
// Revocation serializes with this admission; an already admitted in-flight
// operation may finish, but a later physical-delivery admission checks again.
func (s *PGStore) WithContactGrant(ctx context.Context, id string, now time.Time, fn func(ContactGrant) error) error {
	var admitted ContactGrant
	e := s.contactTx(ctx, func(tx repo.Tx) error {
		g, e := contactGrant(ctx, tx, id)
		if e != nil {
			return e
		}
		if e = contactAudit(ctx, tx, "inbound_admitted", g.PrincipalID, g.ID, now); e != nil {
			return e
		}
		admitted = g
		return nil
	})
	if e != nil {
		return e
	}
	return fn(admitted)
}

func (s *PGStore) EnqueueContactJob(ctx context.Context, j ContactJob, now time.Time) error {
	return s.contactTx(ctx, func(tx repo.Tx) error {
		g, e := contactGrant(ctx, tx, j.GrantID)
		if e != nil {
			return e
		}
		if g.AgentID != j.AgentID || g.Principal.Bot != j.Bot || g.Principal.OpenID != j.Recipient || j.Text == "" || len(j.Text) > 1<<20 {
			return ErrContactDenied
		}
		var cred string
		if e = tx.QueryRow(ctx, `SELECT credential_hash FROM np_agent WHERE id=$1`, j.AgentID).Scan(&cred); e != nil {
			return e
		}
		if cred == "" || cred != j.Credential {
			return ErrContactDenied
		}
		var old ContactJob
		e = contactRead(tx.QueryRow(ctx, `SELECT body FROM np_feishu_contact_outbox WHERE id=$1`, j.ID), &old)
		if e == nil {
			if old.GrantID != j.GrantID || old.Digest != j.Digest || old.AgentID != j.AgentID {
				return ErrConflict
			}
			return nil
		}
		if !noRows(e) {
			return e
		}
		j.State = "queued"
		j.Created = now
		_, e = tx.Exec(ctx, `INSERT INTO np_feishu_contact_outbox(id,state,created_at,body) VALUES($1,'queued',$2,$3)`, j.ID, now, contactJSON(j))
		if e != nil {
			return e
		}
		return contactAudit(ctx, tx, "outbound_queued", j.AgentID, g.ID, now)
	})
}
func (s *PGStore) ContactJob(ctx context.Context, id string) (*ContactJob, error) {
	r, e := s.queryRow(ctx, `SELECT body FROM np_feishu_contact_outbox WHERE id=$1`, id)
	if e != nil {
		return nil, e
	}
	var j ContactJob
	e = contactRead(r, &j)
	if noRows(e) {
		return nil, nil
	}
	return &j, e
}
func (s *PGStore) BeginContactJob(ctx context.Context, now time.Time) (*ContactJob, error) {
	var out *ContactJob
	e := s.contactTx(ctx, func(tx repo.Tx) error {
		var j ContactJob
		e := contactRead(tx.QueryRow(ctx, `SELECT body FROM np_feishu_contact_outbox WHERE state='queued' ORDER BY created_at,id LIMIT 1 FOR UPDATE`), &j)
		if noRows(e) {
			return nil
		}
		if e != nil {
			return e
		}
		g, check := contactGrant(ctx, tx, j.GrantID)
		var credential string
		if check == nil {
			check = tx.QueryRow(ctx, `SELECT credential_hash FROM np_agent WHERE id=$1`, j.AgentID).Scan(&credential)
			if check == nil && (credential != j.Credential || g.AgentID != j.AgentID || g.Principal.Bot != j.Bot || g.Principal.OpenID != j.Recipient) {
				check = ErrContactDenied
			}
		}
		j.State = "admitted"
		if check != nil || !now.Before(j.Created.Add(7*24*time.Hour)) {
			j.State = "denied"
		}
		if e = contactAudit(ctx, tx, "outbound_"+j.State, j.AgentID, j.GrantID, now); e != nil {
			return e
		}
		persisted := j
		persisted.Text = "" // Payload exists only in this admitted worker after commit.
		if _, e = tx.Exec(ctx, `UPDATE np_feishu_contact_outbox SET state=$2,body=$3 WHERE id=$1`, j.ID, j.State, contactJSON(persisted)); e != nil {
			return e
		}
		out = &j
		return nil
	})
	return out, e
}
func (s *PGStore) CompleteContactJob(ctx context.Context, id, physical string, now time.Time) error {
	return s.contactTx(ctx, func(tx repo.Tx) error {
		var j ContactJob
		if e := contactRead(tx.QueryRow(ctx, `SELECT body FROM np_feishu_contact_outbox WHERE id=$1 FOR UPDATE`, id), &j); e != nil {
			return e
		}
		if j.State != "admitted" {
			if j.PhysicalID == physical && j.State == "sent" {
				return nil
			}
			return ErrConflict
		}
		j.State = "unknown"
		if physical != "" {
			j.State = "sent"
		}
		j.PhysicalID = physical
		if _, e := tx.Exec(ctx, `UPDATE np_feishu_contact_outbox SET state=$2,body=$3 WHERE id=$1`, id, j.State, contactJSON(j)); e != nil {
			return e
		}
		return contactAudit(ctx, tx, "outbound_"+j.State, j.AgentID, j.GrantID, now)
	})
}
func (j ContactJob) String() string { return fmt.Sprintf("[contact-job state=%s]", j.State) }

func (s *PGStore) CheckContactGrant(ctx context.Context, id string) (*ContactGrant, error) {
	var out ContactGrant
	e := s.contactTx(ctx, func(tx repo.Tx) error { g, e := contactGrant(ctx, tx, id); out = g; return e })
	return &out, e
}

func (s *PGStore) ContactSubjectKnown(ctx context.Context, bot, subject string) (bool, error) {
	r, e := s.queryRow(ctx, `SELECT EXISTS(SELECT 1 FROM np_feishu_contact_grant WHERE body->'Principal'->>'Bot'=$1 AND body->'Principal'->>'OpenID'=$2)`, bot, subject)
	if e != nil {
		return false, e
	}
	var yes bool
	e = r.Scan(&yes)
	return yes, e
}

//go:embed feishu_contacts.sql
var FeishuContactSchemaSQL string

func (s *PGStore) ContactInboundGrant(ctx context.Context, id string) (string, error) {
	r, e := s.queryRow(ctx, `SELECT grant_id FROM np_feishu_contact_inbound WHERE id=$1`, id)
	if e != nil {
		return "", e
	}
	var grant string
	e = r.Scan(&grant)
	if noRows(e) {
		return "", nil
	}
	return grant, e
}

// Freeze target before crossing into SQLite. Replay cannot select a newly sticky
// Agent, revive a revoked grant, or replace content under the same source ID.
func (s *PGStore) ReserveContactInbound(ctx context.Context, id, grant, digest string, choose bool, now time.Time) error {
	return s.contactTx(ctx, func(tx repo.Tx) error {
		g, e := contactGrant(ctx, tx, grant)
		if e != nil {
			return e
		}
		var oldGrant, oldDigest string
		e = tx.QueryRow(ctx, `SELECT grant_id,digest FROM np_feishu_contact_inbound WHERE id=$1`, id).Scan(&oldGrant, &oldDigest)
		if e == nil {
			if oldGrant != grant || oldDigest != digest {
				return ErrConflict
			}
			return nil
		}
		if !noRows(e) {
			return e
		}
		if !choose {
			var selected string
			e = tx.QueryRow(ctx, `SELECT grant_id FROM np_feishu_contact_selection WHERE principal_id=$1`, g.PrincipalID).Scan(&selected)
			if e != nil && !noRows(e) {
				return e
			}
			if selected != "" && selected != grant {
				return ErrConflict
			}
		}
		if _, e = tx.Exec(ctx, `INSERT INTO np_feishu_contact_inbound(id,grant_id,digest)VALUES($1,$2,$3)`, id, grant, digest); e != nil {
			return e
		}
		if choose {
			if _, e = tx.Exec(ctx, `INSERT INTO np_feishu_contact_selection(principal_id,grant_id)VALUES($1,$2)ON CONFLICT(principal_id)DO UPDATE SET grant_id=excluded.grant_id`, g.PrincipalID, grant); e != nil {
				return e
			}
		}
		return contactAudit(ctx, tx, "inbound_reserved", g.PrincipalID, grant, now)
	})
}

func (s *PGStore) ContactBindingAttempt(ctx context.Context, principal string, now time.Time) error {
	return s.contactTx(ctx, func(tx repo.Tx) error {
		var count int
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM np_feishu_contact_audit WHERE action='binding_attempt' AND actor_hash=$1 AND at>$2`, ContactDigest(principal), now.Add(-time.Minute)).Scan(&count); e != nil {
			return e
		}
		if count >= 20 {
			return ErrContactDenied
		}
		return contactAudit(ctx, tx, "binding_attempt", principal, "confirmation", now)
	})
}

func (ContactInvite) String() string      { return "[contact-invite]" }
func (ContactInvite) GoString() string    { return "[contact-invite]" }
func (ContactPrincipal) String() string   { return "[contact-principal]" }
func (ContactPrincipal) GoString() string { return "[contact-principal]" }
func (ContactGrant) String() string       { return "[contact-grant]" }
func (ContactGrant) GoString() string     { return "[contact-grant]" }
func (j ContactJob) GoString() string     { return j.String() }
