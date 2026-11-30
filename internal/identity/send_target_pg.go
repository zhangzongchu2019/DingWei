package identity

import (
	"context"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"time"
)

func (s *PGStore) SendTargetAllowed(ctx context.Context, source, target string, choice extshared.Routing, tenant string, at time.Time) (bool, error) {
	allowed := false
	err := s.inTx(ctx, func(tx repo.Tx) error {
		_, e := AuthorizeCommunicationTx(ctx, tx, source, target, choice, tenant, at, true)
		if errors.Is(e, extshared.ErrNotPermitted) {
			return nil
		}
		allowed = e == nil
		return e
	})
	return allowed, err
}
func (s *PGStore) SendTargetAGCodes(ctx context.Context, id string, at time.Time) ([]string, error) {
	var present bool
	row, e := s.queryRow(ctx, `SELECT to_regclass('np_temp_group') IS NOT NULL`)
	if e != nil {
		return nil, e
	}
	if e = row.Scan(&present); e != nil {
		return nil, e
	}
	if !present {
		return nil, nil
	}
	rows, e := s.pool.Query(ctx, s.t, `SELECT g.code FROM np_temp_group g JOIN np_temp_group_member m ON m.code=g.code AND m.agent_id=$1 JOIN np_extseat s ON s.agent_id=g.external_agent_id WHERE g.dissolved_at IS NULL AND g.expires_at>$2 AND s.revoked_at IS NULL AND s.ag_code=g.code AND s.ag_generation=g.generation AND $1=g.external_agent_id AND m.role='external' AND EXISTS(SELECT 1 FROM np_temp_group_member internal_member WHERE internal_member.code=g.code AND internal_member.agent_id=g.target_agent_id AND internal_member.role='internal') AND (SELECT count(*) FROM np_temp_group_member x WHERE x.code=g.code)=2 ORDER BY g.code`, id, at)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var code string
		if e = rows.Scan(&code); e != nil {
			return nil, e
		}
		out = append(out, code)
	}
	return out, rows.Err()
}
