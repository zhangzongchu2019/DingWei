package consenttargets

import (
	"context"
	"database/sql"
	"errors"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// Binding is server-owned, persisted in the encrypted one-use OAuth state.
// A browser-supplied tenant, revision, target ID or display name cannot set it.
type Binding struct {
	Known       bool
	Tenant      string
	Initialized bool
	Revision    int64
	TargetID    string
}
type bindingKey struct{}

func WithBinding(ctx context.Context, b Binding) context.Context {
	return context.WithValue(ctx, bindingKey{}, b)
}

// GuardTx runs inside the caller's *existing* seat/token transaction. Its shared
// policy lock lives until that transaction commits: no outside-check/issue gap,
// nested transaction, or network call while a policy snapshot is held.
func (s *Store) GuardTx(ctx context.Context, tx repo.Tx, principalTenant, targetID string) error {
	b, ok := ctx.Value(bindingKey{}).(Binding)
	if !ok || !b.Known || !validText(b.Tenant, 256) || b.Tenant != principalTenant {
		return ErrRevision
	}
	if err := lock(ctx, tx, b.Tenant, false); err != nil {
		return err
	}
	p, err := read(ctx, tx, b.Tenant)
	if err != nil {
		return err
	}
	if p.Revision != b.Revision || p.Initialized != b.Initialized {
		return ErrRevision
	}
	if targetID == "" {
		if b.TargetID != "" {
			return ErrTarget
		}
		// Restore/no-pair is not a new internal-target selection. GROUPS and
		// verified-principal checks still run in their original owning service.
		return nil
	}
	if b.TargetID != targetID {
		return ErrTarget
	}
	if p.Initialized {
		found := false
		for _, t := range p.Targets {
			if t.AgentID == targetID && t.Available {
				found = true
				break
			}
		}
		if !found {
			return ErrTarget
		}
	}
	return target(ctx, tx, targetID)
}

// Resolve captures a stable identity for the legacy manual (uninitialized)
// flow. A subsequent same-name replacement cannot satisfy GuardTx's ID check.
func (s *Store) Resolve(ctx context.Context, canonical string) (string, error) {
	var id string
	err := s.tx(ctx, func(tx repo.Tx) error {
		err := tx.QueryRow(ctx, `SELECT a.id FROM np_agent a JOIN np_user u ON u.user_id_lc=a.owner_lc
WHERE lower(a.name||'.'||u.short_name)=lower($1) AND a.state='active' AND u.state='active' AND a.origin<>'external'`, canonical).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTarget
		}
		return err
	})
	return id, err
}
