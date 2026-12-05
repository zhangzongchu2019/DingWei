// Package repotree implements the independent, read-only repository content
// capability. It deliberately shares neither specread bindings nor terminal or
// group-communication authorization.
package repotree

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

var (
	ErrForbidden   = errors.New("repotree: forbidden")
	ErrNotFound    = errors.New("repotree: not found")
	ErrConflict    = errors.New("repotree: conflict")
	ErrInvalid     = errors.New("repotree: invalid input")
	ErrUnavailable = errors.New("repotree: unavailable")
)

var repoIDRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// Actor is established by the Console authentication layer. External is an
// explicit identity-domain assertion, never inferred from a group membership.
type Actor struct {
	PrincipalID string
	TenantKey   string
	AgentID     string // required for an external seat; optional narrowing for internal AG membership
	External    bool
}

func (a Actor) access() (repo.AccessCtx, error) {
	if a.TenantKey == "" || a.PrincipalID == "" || a.External && a.AgentID == "" {
		return repo.AccessCtx{}, ErrForbidden
	}
	ac, err := repo.NewAccessCtx(a.TenantKey, a.PrincipalID)
	if err != nil {
		return repo.AccessCtx{}, ErrForbidden
	}
	return ac, nil
}

type Grant struct {
	RepoID            string     `json:"repo_id"`
	SubjectKind       string     `json:"subject_kind"`
	SubjectID         string     `json:"subject_id"`
	SubjectGeneration int64      `json:"subject_generation"`
	Permission        string     `json:"permission"`
	GrantedBy         string     `json:"granted_by"`
	GrantedAt         time.Time  `json:"granted_at"`
	RevokedBy         string     `json:"revoked_by,omitempty"`
	RevokedAt         *time.Time `json:"revoked_at,omitempty"`
}

type GrantStore struct{ Pool *repo.Pool }

func validRepoID(id string) bool { return repoIDRE.MatchString(id) }
func validSubject(s string) bool {
	return len(s) > 0 && len(s) <= 256 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func validRequest(s string) bool { return validSubject(s) && len(s) <= 128 }

func (g Grant) validate() error {
	if !validRepoID(g.RepoID) || g.Permission != "read" || !validSubject(g.SubjectID) {
		return ErrInvalid
	}
	switch g.SubjectKind {
	case "principal":
		if g.SubjectGeneration != 0 {
			return ErrInvalid
		}
	case "group":
		if g.SubjectGeneration <= 0 {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	return nil
}

func lockGrant(ctx context.Context, tx repo.Tx, g Grant) error {
	key, err := json.Marshal([]any{g.RepoID, g.SubjectKind, g.SubjectID, g.SubjectGeneration, g.Permission})
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, string(key))
	return err
}

func requirePlatformAdmin(ctx context.Context, tx repo.Tx, principal string) error {
	var ok bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM np_user WHERE user_id_lc=$1 AND type='platform_admin' AND state='active')`, principal).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return ErrForbidden
	}
	return nil
}

// Grant creates or reactivates one exact grant. AG generation is read from the
// authoritative group row; the caller cannot supply a different generation.
func (s *GrantStore) Grant(ctx context.Context, admin repo.AccessCtx, g Grant, requestID string, now time.Time) (Grant, error) {
	if s == nil || s.Pool == nil {
		return Grant{}, ErrUnavailable
	}
	if admin.IsSystem() || admin.IsPending() || admin.Principal() == "" || !validRequest(requestID) || now.IsZero() {
		return Grant{}, ErrInvalid
	}
	if err := g.validate(); err != nil {
		return Grant{}, err
	}
	g.GrantedBy = admin.Principal()
	g.GrantedAt = now.UTC()
	g.RevokedBy = ""
	g.RevokedAt = nil
	err := s.Pool.InTx(ctx, admin, nil, func(tx repo.Tx) error {
		if err := requirePlatformAdmin(ctx, tx, admin.Principal()); err != nil {
			return err
		}
		if err := lockGrant(ctx, tx, g); err != nil {
			return err
		}
		if g.SubjectKind == "principal" {
			var one bool
			if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM np_user WHERE user_id_lc=$1)+(SELECT count(*) FROM np_external_principal WHERE id=$1)=1`, g.SubjectID).Scan(&one); err != nil {
				return err
			}
			if !one {
				return ErrNotFound
			}
		} else {
			var generation int64
			var expires time.Time
			var dissolved *time.Time
			err := tx.QueryRow(ctx, `SELECT generation,expires_at,dissolved_at FROM np_temp_group WHERE code=$1 FOR SHARE`, g.SubjectID).Scan(&generation, &expires, &dissolved)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			if err != nil {
				return err
			}
			if generation != g.SubjectGeneration || dissolved != nil || !now.Before(expires) {
				return ErrConflict
			}
		}
		var oldRevoked *time.Time
		err := tx.QueryRow(ctx, `SELECT revoked_at FROM repo_grants WHERE repo_id=$1 AND subject_kind=$2 AND subject_id=$3 AND subject_generation=$4 AND permission='read' FOR UPDATE`, g.RepoID, g.SubjectKind, g.SubjectID, g.SubjectGeneration).Scan(&oldRevoked)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil && oldRevoked == nil {
			return nil // idempotent: no duplicate grant or audit event
		}
		operation := "grant"
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.Exec(ctx, `INSERT INTO repo_grants(repo_id,subject_kind,subject_id,subject_generation,permission,granted_by,granted_at,request_id) VALUES($1,$2,$3,$4,'read',$5,$6,$7)`, g.RepoID, g.SubjectKind, g.SubjectID, g.SubjectGeneration, g.GrantedBy, g.GrantedAt, requestID)
		} else {
			_, err = tx.Exec(ctx, `UPDATE repo_grants SET granted_by=$5,granted_at=$6,revoked_by='',revoked_at=NULL,request_id=$7 WHERE repo_id=$1 AND subject_kind=$2 AND subject_id=$3 AND subject_generation=$4 AND permission='read'`, g.RepoID, g.SubjectKind, g.SubjectID, g.SubjectGeneration, g.GrantedBy, g.GrantedAt, requestID)
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO repo_grant_audit(operation,repo_id,subject_kind,subject_id,subject_generation,permission,actor_id,request_id,occurred_at) VALUES($1,$2,$3,$4,$5,'read',$6,$7,$8)`, operation, g.RepoID, g.SubjectKind, g.SubjectID, g.SubjectGeneration, g.GrantedBy, requestID, g.GrantedAt)
		return err
	})
	if err != nil {
		return Grant{}, err
	}
	return g, nil
}

func (s *GrantStore) Revoke(ctx context.Context, admin repo.AccessCtx, g Grant, requestID string, now time.Time) error {
	if s == nil || s.Pool == nil {
		return ErrUnavailable
	}
	if admin.IsSystem() || admin.IsPending() || admin.Principal() == "" || !validRequest(requestID) || now.IsZero() {
		return ErrInvalid
	}
	if err := g.validate(); err != nil {
		return err
	}
	return s.Pool.InTx(ctx, admin, nil, func(tx repo.Tx) error {
		if err := requirePlatformAdmin(ctx, tx, admin.Principal()); err != nil {
			return err
		}
		if err := lockGrant(ctx, tx, g); err != nil {
			return err
		}
		result, err := tx.Exec(ctx, `UPDATE repo_grants SET revoked_by=$6,revoked_at=$7,request_id=$8 WHERE repo_id=$1 AND subject_kind=$2 AND subject_id=$3 AND subject_generation=$4 AND permission=$5 AND revoked_at IS NULL`, g.RepoID, g.SubjectKind, g.SubjectID, g.SubjectGeneration, g.Permission, admin.Principal(), now.UTC(), requestID)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return nil // idempotent; no fabricated revocation event
		}
		_, err = tx.Exec(ctx, `INSERT INTO repo_grant_audit(operation,repo_id,subject_kind,subject_id,subject_generation,permission,actor_id,request_id,occurred_at) VALUES('revoke',$1,$2,$3,$4,$5,$6,$7,$8)`, g.RepoID, g.SubjectKind, g.SubjectID, g.SubjectGeneration, g.Permission, admin.Principal(), requestID, now.UTC())
		return err
	})
}

// Authorize performs the complete current authorization chain on every call.
// No result is cached. Direct grants and AG grants are independent alternatives.
func (s *GrantStore) Authorize(ctx context.Context, actor Actor, repoID string, now time.Time) error {
	if s == nil || s.Pool == nil || !validRepoID(repoID) || now.IsZero() {
		return ErrForbidden
	}
	ac, err := actor.access()
	if err != nil {
		return err
	}
	var query string
	var args []any
	if actor.External {
		query = `SELECT EXISTS(
 SELECT 1 FROM np_external_principal p
 JOIN np_user owner ON owner.user_id_lc=p.owner_lc AND owner.state='active'
 JOIN np_extseat seat ON seat.principal_id=p.id AND seat.agent_id=$2 AND seat.revoked_at IS NULL
 JOIN np_agent sa ON sa.id=seat.agent_id AND sa.state='active'
 WHERE p.id=$1 AND p.tenant_key=$3 AND (
   EXISTS(SELECT 1 FROM repo_grants g WHERE g.repo_id=$4 AND g.permission='read' AND g.revoked_at IS NULL AND g.subject_kind='principal' AND g.subject_id=p.id AND g.subject_generation=0)
   OR EXISTS(SELECT 1 FROM repo_grants g
     JOIN np_temp_group ag ON ag.code=g.subject_id AND ag.generation=g.subject_generation AND ag.dissolved_at IS NULL AND ag.expires_at>$5
     JOIN np_temp_group_member m ON m.code=ag.code AND m.agent_id=seat.agent_id AND m.role='external' AND seat.ag_code=ag.code AND seat.ag_generation=ag.generation
     WHERE g.repo_id=$4 AND g.permission='read' AND g.revoked_at IS NULL AND g.subject_kind='group' AND g.subject_generation>0)
 ))`
		args = []any{actor.PrincipalID, actor.AgentID, actor.TenantKey, repoID, now.UTC()}
	} else {
		query = `SELECT EXISTS(
 SELECT 1 FROM np_user u
 WHERE u.user_id_lc=$1 AND u.state='active' AND (
   EXISTS(SELECT 1 FROM repo_grants g WHERE g.repo_id=$2 AND g.permission='read' AND g.revoked_at IS NULL AND g.subject_kind='principal' AND g.subject_id=u.user_id_lc AND g.subject_generation=0)
   OR EXISTS(SELECT 1 FROM repo_grants g
     JOIN np_temp_group ag ON ag.code=g.subject_id AND ag.generation=g.subject_generation AND ag.dissolved_at IS NULL AND ag.expires_at>$3
     JOIN np_temp_group_member m ON m.code=ag.code AND m.role='internal'
     JOIN np_agent a ON a.id=m.agent_id AND a.owner_lc=u.user_id_lc AND a.state='active' AND ($4='' OR a.id=$4)
     WHERE g.repo_id=$2 AND g.permission='read' AND g.revoked_at IS NULL AND g.subject_kind='group' AND g.subject_generation>0)
 ))`
		args = []any{actor.PrincipalID, repoID, now.UTC(), actor.AgentID}
	}
	row, err := s.Pool.QueryRow(ctx, ac, query, args...)
	if err != nil {
		return err
	}
	var allowed bool
	if err := row.Scan(&allowed); err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}

func (s *GrantStore) List(ctx context.Context, admin repo.AccessCtx, repoID string) ([]Grant, error) {
	if s == nil || s.Pool == nil {
		return nil, ErrUnavailable
	}
	if admin.IsSystem() || admin.IsPending() || admin.Principal() == "" || repoID != "" && !validRepoID(repoID) {
		return nil, ErrInvalid
	}
	var out []Grant
	err := s.Pool.InTx(ctx, admin, &sql.TxOptions{ReadOnly: true}, func(tx repo.Tx) error {
		if err := requirePlatformAdmin(ctx, tx, admin.Principal()); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT repo_id,subject_kind,subject_id,subject_generation,permission,granted_by,granted_at,revoked_by,revoked_at FROM repo_grants WHERE ($1='' OR repo_id=$1) ORDER BY repo_id,subject_kind,subject_id,subject_generation`, repoID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var g Grant
			if err := rows.Scan(&g.RepoID, &g.SubjectKind, &g.SubjectID, &g.SubjectGeneration, &g.Permission, &g.GrantedBy, &g.GrantedAt, &g.RevokedBy, &g.RevokedAt); err != nil {
				return err
			}
			out = append(out, g)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list repo grants: %w", err)
	}
	return out, nil
}
