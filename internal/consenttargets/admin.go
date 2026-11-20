package consenttargets

import (
	"context"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// ReadForAdmin repeats role authorization inside the read transaction, just as
// Replace does for edits. An earlier cookie/role check is not a durable grant.
func (s *Store) ReadForAdmin(ctx context.Context, actor, tenant string) (Policy, error) {
	actor = strings.ToLower(actor)
	if !validText(actor, 128) || !validText(tenant, 256) {
		return Policy{}, ErrInvalid
	}
	var p Policy
	err := s.tx(ctx, func(tx repo.Tx) error {
		if err := admin(ctx, tx, actor); err != nil {
			return err
		}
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

// RecordDenied accepts only fixed security categories. Neither a request URI,
// supplied tenant scope, OAuth payload nor credential belongs in this record.
func (s *Store) RecordDenied(ctx context.Context, actor, tenant, category string) error {
	if !validText(tenant, 256) {
		return ErrInvalid
	}
	actor = strings.ToLower(actor)
	if !validText(actor, 128) {
		actor = "unauthenticated"
	}
	switch category {
	case "bearer_forbidden", "unauthenticated", "forbidden", "tenant_scope", "invalid_request", "origin_mismatch":
	default:
		return ErrInvalid
	}
	return s.tx(ctx, func(tx repo.Tx) error {
		return audit(ctx, tx, actor, tenant, "denied", "", 0, 0, category, s.now())
	})
}
