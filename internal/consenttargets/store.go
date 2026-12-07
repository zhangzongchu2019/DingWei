// Package consenttargets owns the live, tenant-scoped OAuth target policy.
// It does not grant group membership or issue external identities/tokens.
package consenttargets

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// MaxTargets is the reviewed limit, not an environment override.
const MaxTargets = 64

var (
	ErrCapacity    = errors.New("consent_targets_full")
	ErrInvalid     = errors.New("consent_targets_invalid")
	ErrForbidden   = errors.New("consent_targets_forbidden")
	ErrRevision    = errors.New("consent_targets_revision_changed")
	ErrTarget      = errors.New("consent_targets_unavailable")
	ErrUnavailable = errors.New("consent_targets_store_unavailable")
)

// PublicError returns fixed, non-disclosing API codes and Chinese hints.
func PublicError(err error) (string, string) {
	switch {
	case errors.Is(err, ErrCapacity):
		return "consent_targets_full", "每租户最多配置64个可协作目标，请先移除已有目标"
	case errors.Is(err, ErrForbidden):
		return "consent_targets_forbidden", "仅有效的平台管理员可管理可协作目标"
	case errors.Is(err, ErrRevision):
		return "consent_targets_revision_changed", "名单已更新，请刷新后重新选择"
	case errors.Is(err, ErrTarget):
		return "consent_targets_unavailable", "目标当前不可用，请刷新后重新选择"
	case errors.Is(err, ErrInvalid):
		return "consent_targets_invalid", "可协作名单参数无效"
	default:
		return "consent_targets_store_unavailable", "可协作名单暂不可用，请稍后重试"
	}
}

type Target struct {
	AgentID     string `json:"agent_id"`
	FullName    string `json:"full_name"`
	DisplayName string `json:"display_name,omitempty"`
	Available   bool   `json:"available"`
}

type Policy struct {
	Tenant      string   `json:"tenant_key"`
	Initialized bool     `json:"initialized"`
	Revision    int64    `json:"revision"`
	Source      string   `json:"source,omitempty"`
	Targets     []Target `json:"targets"`
}

type Store struct {
	Pool   *repo.Pool
	Access repo.AccessCtx
	Now    func() time.Time
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}
func validText(v string, max int) bool {
	return v != "" && len(v) <= max && utf8.ValidString(v) && strings.TrimSpace(v) == v && !strings.ContainsAny(v, "\x00\r\n")
}
func (s *Store) tx(ctx context.Context, fn func(repo.Tx) error) error {
	if s == nil || s.Pool == nil {
		return ErrUnavailable
	}
	return s.Pool.InTx(ctx, s.Access, nil, fn)
}

// The namespace covers missing rows as well as existing policies. Readers use
// shared xact locks; writers/seed use exclusive locks in sorted tenant order.
// No cross-Hub cache or startup environment fallback participates in reads.
func lock(ctx context.Context, tx repo.Tx, tenant string, write bool) error {
	query := `SELECT pg_advisory_xact_lock_shared(hashtextextended($1,0))`
	if write {
		query = `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`
	}
	_, err := tx.Exec(ctx, query, "dingwei:consent-targets:"+tenant)
	return err
}
func read(ctx context.Context, tx repo.Tx, tenant string) (Policy, error) {
	p := Policy{Tenant: tenant, Targets: []Target{}}
	err := tx.QueryRow(ctx, `SELECT revision,source FROM np_consent_target_policy WHERE tenant_key=$1`, tenant).Scan(&p.Revision, &p.Source)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	p.Initialized = true
	rows, err := tx.Query(ctx, `SELECT m.agent_id,COALESCE(a.name||'.'||u.short_name,''),COALESCE(a.display_name,''),COALESCE(a.state='active' AND u.state='active' AND a.origin<>'external',false)
FROM np_consent_target_member m LEFT JOIN np_agent a ON a.id=m.agent_id LEFT JOIN np_user u ON u.user_id_lc=a.owner_lc
WHERE m.tenant_key=$1 ORDER BY m.position`, tenant)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		var t Target
		if err = rows.Scan(&t.AgentID, &t.FullName, &t.DisplayName, &t.Available); err != nil {
			return p, err
		}
		p.Targets = append(p.Targets, t)
	}
	return p, rows.Err()
}

// Read returns an atomic snapshot. Callers rendering an applicant's choices
// must omit unavailable targets rather than expose the administrative rows.
func (s *Store) Read(ctx context.Context, tenant string) (Policy, error) {
	var p Policy
	if !validText(tenant, 256) {
		return p, ErrInvalid
	}
	err := s.tx(ctx, func(tx repo.Tx) error {
		if err := lock(ctx, tx, tenant, false); err != nil {
			return err
		}
		var err error
		p, err = read(ctx, tx, tenant)
		return err
	})
	if err != nil {
		return Policy{}, err
	}
	return p, nil
}

func admin(ctx context.Context, tx repo.Tx, actor string) error {
	var state, kind string
	err := tx.QueryRow(ctx, `SELECT state,type FROM np_user WHERE user_id_lc=$1 FOR SHARE`, actor).Scan(&state, &kind)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrForbidden
	}
	if err != nil {
		return err
	}
	if state != string(identity.UserActive) || kind != string(identity.UserPlatformAdmin) {
		return ErrForbidden
	}
	return nil
}
func audit(ctx context.Context, tx repo.Tx, actor, tenant, op, target string, old, next int64, reason string, at time.Time) error {
	_, err := tx.Exec(ctx, `INSERT INTO np_consent_target_audit(actor_id,tenant_key,operation,target_agent_id,old_revision,new_revision,reason,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, actor, tenant, op, target, old, next, reason, at)
	return err
}
func target(ctx context.Context, tx repo.Tx, id string) error {
	var state, owner, origin string
	err := tx.QueryRow(ctx, `SELECT a.state,u.state,a.origin FROM np_agent a JOIN np_user u ON u.user_id_lc=a.owner_lc WHERE a.id=$1 FOR SHARE OF a,u`, id).Scan(&state, &owner, &origin)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTarget
	}
	if err != nil {
		return err
	}
	if state != "active" || owner != "active" || origin == "external" {
		return ErrTarget
	}
	return nil
}
func normalizedIDs(ids []string) ([]string, error) {
	if len(ids) > MaxTargets {
		return nil, ErrCapacity
	}
	out := append([]string{}, ids...)
	sort.Strings(out)
	for i, id := range out {
		if !validText(id, 128) || (i > 0 && out[i-1] == id) {
			return nil, ErrInvalid
		}
	}
	return out, nil
}
func write(ctx context.Context, tx repo.Tx, old Policy, ids []string, actor, source, reason string, at time.Time) (Policy, error) {
	next := old.Revision + 1
	if next <= 0 {
		return Policy{}, ErrRevision
	}
	if _, err := tx.Exec(ctx, `INSERT INTO np_consent_target_policy(tenant_key,revision,source,updated_at) VALUES($1,$2,$3,$4)
ON CONFLICT(tenant_key) DO UPDATE SET revision=EXCLUDED.revision,source=EXCLUDED.source,updated_at=EXCLUDED.updated_at`, old.Tenant, next, source, at); err != nil {
		return Policy{}, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM np_consent_target_member WHERE tenant_key=$1`, old.Tenant); err != nil {
		return Policy{}, err
	}
	for i, id := range ids {
		if _, err := tx.Exec(ctx, `INSERT INTO np_consent_target_member(tenant_key,agent_id,position) VALUES($1,$2,$3)`, old.Tenant, id, i+1); err != nil {
			return Policy{}, err
		}
	}
	op := "replace"
	if source == "seed" {
		op = "seed"
	}
	if err := audit(ctx, tx, actor, old.Tenant, op, "", old.Revision, next, reason, at); err != nil {
		return Policy{}, err
	}
	before, after := map[string]bool{}, map[string]bool{}
	for _, t := range old.Targets {
		before[t.AgentID] = true
	}
	for _, id := range ids {
		after[id] = true
		if !before[id] {
			if err := audit(ctx, tx, actor, old.Tenant, "add", id, old.Revision, next, reason, at); err != nil {
				return Policy{}, err
			}
		}
	}
	for _, t := range old.Targets {
		if !after[t.AgentID] {
			if err := audit(ctx, tx, actor, old.Tenant, "remove", t.AgentID, old.Revision, next, reason, at); err != nil {
				return Policy{}, err
			}
		}
	}
	return read(ctx, tx, old.Tenant)
}

// Replace is a complete-set CAS. Authorization is always re-read under a PG
// lock; a stale role checked by an HTTP handler cannot authorize this write.
// A rejected request leaves policy/revision unchanged, but commits its bounded
// security audit. An audit failure fails closed (no accepted policy change).
func (s *Store) Replace(ctx context.Context, actor, tenant string, expected int64, ids []string, reason string) (Policy, error) {
	var result Policy
	actor = strings.ToLower(actor)
	if !validText(actor, 128) || !validText(tenant, 256) {
		return result, ErrInvalid
	}
	err := s.tx(ctx, func(tx repo.Tx) error {
		deny := func(cause error, revision int64) error {
			code, _ := PublicError(cause)
			if err := audit(ctx, tx, actor, tenant, "denied", "", revision, revision, code, s.now()); err != nil {
				return err
			}
			return &repo.CommitErr{Err: cause}
		}
		if err := admin(ctx, tx, actor); err != nil {
			if errors.Is(err, ErrForbidden) {
				return deny(err, 0)
			}
			return err
		}
		// Identity locks precede the policy lock, matching issuance (identity /
		// dedup work first, read-only policy fence last). Never hold an exclusive
		// policy lock while waiting for a user row that issuance may own.
		ordered, validationErr := normalizedIDs(ids)
		if validationErr == nil {
			for _, id := range ordered {
				if err := target(ctx, tx, id); err != nil {
					if !errors.Is(err, ErrTarget) {
						return err
					}
					validationErr = err
					break
				}
			}
		}
		if err := lock(ctx, tx, tenant, true); err != nil {
			return err
		}
		old, err := read(ctx, tx, tenant)
		if err != nil {
			return err
		}
		if expected < 0 || old.Revision != expected {
			return deny(ErrRevision, old.Revision)
		}
		if len(reason) > 256 || !utf8.ValidString(reason) || strings.ContainsRune(reason, 0) {
			return deny(ErrInvalid, old.Revision)
		}
		if validationErr != nil {
			return deny(validationErr, old.Revision)
		}
		result, err = write(ctx, tx, old, ordered, actor, "admin", reason, s.now())
		return err
	})
	if err != nil {
		return Policy{}, err
	}
	return result, nil
}

// Seed is a trusted startup-only operation. It resolves canonical names under
// current identity locks and seeds all absent tenants in one transaction.
// Existing policy (including explicit empty) is never overwritten. No env is
// consulted by Read, Replace, or the authorization gate.
func (s *Store) Seed(ctx context.Context, seeds map[string][]string) error {
	tenants := make([]string, 0, len(seeds))
	for tenant, names := range seeds {
		if !validText(tenant, 256) {
			return ErrInvalid
		}
		if len(names) > MaxTargets {
			return ErrCapacity
		}
		seen := map[string]bool{}
		for _, name := range names {
			i := strings.LastIndexByte(name, '.')
			if i < 1 || !identity.ValidAgentName(name[:i]) || !identity.ValidShortName(name[i+1:]) || seen[strings.ToLower(name)] {
				return ErrInvalid
			}
			seen[strings.ToLower(name)] = true
		}
		tenants = append(tenants, tenant)
	}
	sort.Strings(tenants)
	return s.tx(ctx, func(tx repo.Tx) error {
		prepared := map[string][]string{}
		// Resolve and lock identities before taking policy locks, like Replace and
		// issuance. A second Hub may already be serving requests while this seeds.
		for _, tenant := range tenants {
			var initialized bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM np_consent_target_policy WHERE tenant_key=$1)`, tenant).Scan(&initialized); err != nil {
				return err
			}
			if initialized {
				continue
			}
			ids := []string{}
			for _, name := range seeds[tenant] {
				var id string
				err := tx.QueryRow(ctx, `SELECT a.id FROM np_agent a JOIN np_user u ON u.user_id_lc=a.owner_lc
WHERE lower(a.name||'.'||u.short_name)=lower($1) AND a.state='active' AND u.state='active' AND a.origin<>'external' FOR SHARE OF a,u`, name).Scan(&id)
				if errors.Is(err, sql.ErrNoRows) {
					return ErrTarget
				}
				if err != nil {
					return err
				}
				ids = append(ids, id)
			}
			normalized, err := normalizedIDs(ids)
			if err != nil {
				return err
			}
			prepared[tenant] = normalized
		}
		for _, tenant := range tenants {
			if err := lock(ctx, tx, tenant, true); err != nil {
				return err
			}
		}
		for _, tenant := range tenants {
			old, err := read(ctx, tx, tenant)
			if err != nil {
				return err
			}
			if old.Initialized {
				continue
			}
			ids, ok := prepared[tenant]
			if !ok {
				return ErrRevision
			} // an out-of-band deletion is not initialization authority
			if _, err = write(ctx, tx, old, ids, "system:consent-seed", "seed", "bootstrap", s.now()); err != nil {
				return err
			}
		}
		return nil
	})
}
