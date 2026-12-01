package defaultrules

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

func (s *Store) AuthorizePublisher(ctx context.Context, a repo.AccessCtx, scope string) error {
	if checkAccess(a) != nil {
		return ErrForbidden
	}
	if s == nil || s.Pool == nil {
		return ErrUnavailable
	}
	if !scopeRE.MatchString(scope) {
		return ErrIntegrity
	}
	return s.Pool.InTx(ctx, a, nil, func(tx repo.Tx) error { return publisher(ctx, tx, a, scope) })
}

func management(ctx context.Context, tx repo.Tx, a repo.AccessCtx) error {
	var state, role string
	e := tx.QueryRow(ctx, `SELECT state,type FROM np_user WHERE user_id_lc=$1 FOR SHARE`, strings.ToLower(a.Principal())).Scan(&state, &role)
	if errors.Is(e, sql.ErrNoRows) || e == nil && (state != "active" || role != "platform_admin") {
		return ErrForbidden
	}
	return e
}

// Only a current platform administrator may grant/revoke publication authority.
// Existing per-scope publishers cannot recursively delegate their authority.
func (s *Store) SetPublisher(ctx context.Context, a repo.AccessCtx, scope, user string, enabled bool, now time.Time) error {
	if checkAccess(a) != nil {
		return ErrForbidden
	}
	if s == nil || s.Pool == nil {
		return ErrUnavailable
	}
	if !scopeRE.MatchString(scope) || user == "" || len(user) > 256 || user != strings.ToLower(user) || now.IsZero() {
		return ErrIntegrity
	}
	return s.Pool.InTx(ctx, a, nil, func(tx repo.Tx) error {
		if e := management(ctx, tx, a); e != nil {
			return e
		}
		if !enabled {
			_, e := tx.Exec(ctx, `DELETE FROM np_rules_publisher WHERE tenant_key=$1 AND scope=$2 AND user_id_lc=$3`, a.Org(), scope, user)
			return e
		}
		var state string
		e := tx.QueryRow(ctx, `SELECT state FROM np_user WHERE user_id_lc=$1 FOR SHARE`, user).Scan(&state)
		if errors.Is(e, sql.ErrNoRows) || e == nil && state != "active" {
			return ErrForbidden
		}
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO np_rules_publisher(tenant_key,scope,user_id_lc,granted_by,created_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, a.Org(), scope, user, strings.ToLower(a.Principal()), now.UTC())
		return e
	})
}
func (s *Store) BindProject(ctx context.Context, a repo.AccessCtx, scope, group string, expected int64, now time.Time) error {
	if checkAccess(a) != nil {
		return ErrForbidden
	}
	if s == nil || s.Pool == nil {
		return ErrUnavailable
	}
	if !scopeRE.MatchString(scope) || !strings.HasPrefix(scope, "project:") || group == "" || len(group) > 128 || expected < 0 || expected == int64(^uint64(0)>>1) || now.IsZero() {
		return ErrIntegrity
	}
	return s.Pool.InTx(ctx, a, nil, func(tx repo.Tx) error {
		if e := management(ctx, tx, a); e != nil {
			return e
		}
		// Lock an existing group before creating a binding; a rule document cannot
		// create a group, membership or project authority.
		var found string
		e := tx.QueryRow(ctx, `SELECT code FROM np_group WHERE code=$1 FOR SHARE`, group).Scan(&found)
		if errors.Is(e, sql.ErrNoRows) {
			return ErrScope
		}
		if e != nil {
			return e
		}
		if expected == 0 {
			result, e := tx.Exec(ctx, `INSERT INTO np_rules_project_binding(tenant_key,project_scope,group_code,revision,updated_by,updated_at) VALUES($1,$2,$3,1,$4,$5) ON CONFLICT DO NOTHING`, a.Org(), scope, group, strings.ToLower(a.Principal()), now.UTC())
			if e != nil {
				return e
			}
			n, e := result.RowsAffected()
			if e == nil && n != 1 {
				return ErrConflict
			}
			return e
		}
		result, e := tx.Exec(ctx, `UPDATE np_rules_project_binding SET group_code=$3,revision=revision+1,updated_by=$4,updated_at=$5 WHERE tenant_key=$1 AND project_scope=$2 AND revision=$6`, a.Org(), scope, group, strings.ToLower(a.Principal()), now.UTC(), expected)
		if e != nil {
			return e
		}
		n, e := result.RowsAffected()
		if e == nil && n != 1 {
			return ErrConflict
		}
		return e
	})
}
