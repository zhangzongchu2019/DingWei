package identity

import (
	"context"
	"time"
)

// ConsoleDissolvedTempGroupAgents 是 Store 的可选能力（S-CONSOLE-HIDE-DISSOLVED-20261127）：
// 返回属主名下「仅属于已解散／已到期临时编组、且无任何常规编组成员关系」的外部 Agent 集合。
// Console 左栏列表（GET /api/console/agents）据此隐藏；未实现该能力的存储（如 MemStore）保持原全量行为。
// 判据：np_temp_group.dissolved_at 非空，或 expires_at<=now（到期即隐藏，不等 Expire worker 落 dissolved_at）。
// 常规编组成员关系排除 AG 镜像组（np_temp_group 同码行）：到期未解散时镜像行仍在，不得据此判「仍属有效编组」。
type ConsoleDissolvedTempGroupAgents interface {
	DissolvedTempGroupOnlyAgentIDs(ctx context.Context, ownerLC string, now time.Time) (map[string]bool, error)
}

var _ ConsoleDissolvedTempGroupAgents = (*PGStore)(nil)

func (s *PGStore) DissolvedTempGroupOnlyAgentIDs(ctx context.Context, ownerLC string, now time.Time) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx, s.t, `SELECT m.agent_id FROM np_temp_group_member m
		JOIN np_temp_group g ON g.code=m.code
		JOIN np_agent a ON a.id=m.agent_id
		WHERE m.role='external' AND a.owner_lc=$1 AND a.origin='external'
		  AND (g.dissolved_at IS NOT NULL OR g.expires_at<=$2)
		  AND NOT EXISTS (SELECT 1 FROM np_group_member gm WHERE gm.agent_id=m.agent_id
		      AND NOT EXISTS (SELECT 1 FROM np_temp_group t WHERE t.code=gm.code))`, Lower(ownerLC), now.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}
