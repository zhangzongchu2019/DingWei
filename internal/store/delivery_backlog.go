package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// ReadDeliveryBacklog uses the existing target/state index. It never leases,
// expires, retries or edits a row. Missing historical identities stay unknown;
// a new Agent occupying the same name cannot inherit an old Agent's queue.
func (s *SQLite) ReadDeliveryBacklog(ctx context.Context, keyID, session, agentID string) (model.DeliveryBacklogCounts, error) {
	var out model.DeliveryBacklogCounts
	if s.backlogReadDSN == "" {
		return out, errors.New("backlog view requires an available file-backed store")
	}
	// WAL reader has its own read-only pool. In particular, a slow observation
	// cannot reserve the sole business connection and stall delivery writes.
	access, err := repo.NewAccessCtx(keyID, agentID)
	if err != nil {
		return out, err
	}
	reader, err := repo.OpenSQLite(ctx, s.backlogReadDSN, repo.MaxOpenConns(1))
	if err != nil {
		return out, err
	}
	defer reader.Close()
	var oldest sql.NullString
	var legacy int64
	// Normalize RFC3339Nano UTC keys to nine fractional digits so a whole
	// second sorts before its fractional successors (raw text MIN would not).
	row, err := reader.QueryRow(ctx, access, `WITH pending AS (
 SELECT d.*,CASE WHEN r.delivery_id IS NULL THEN 0
  WHEN json_valid(r.route_json) THEN json_type(r.route_json,'$.to') IS NOT NULL ELSE 1 END AS child_scope
 FROM session_delivery d LEFT JOIN session_delivery_sub_route r ON r.delivery_id=d.id
 WHERE d.key_id=? AND d.session_name=? AND d.injected_at IS NULL
 AND d.processed_at IS NULL AND d.archived_at IS NULL
 AND d.state IN ('queued','leased','sent','delivered','admission_unknown'))
 SELECT COALESCE(SUM(CASE WHEN target_agent_id=? AND child_scope=0
 AND state IN ('queued','leased','sent') AND delivered_at IS NULL THEN 1 ELSE 0 END),0),
 MIN(CASE WHEN target_agent_id=? AND child_scope=0 AND state IN ('queued','leased','sent') AND delivered_at IS NULL
 THEN substr(created_at,1,19)||'.'||substr(replace(substr(created_at,21),'Z','')||'000000000',1,9)||'Z' END),
 COALESCE(SUM(CASE WHEN (COALESCE(target_agent_id,'')='' AND state IN ('queued','leased','sent') AND delivered_at IS NULL)
 OR (target_agent_id=? AND child_scope=1) THEN 1 ELSE 0 END),0) FROM pending`,
		keyID, session, agentID, agentID, agentID)
	if err != nil {
		return out, err
	}
	err = row.Scan(&out.Queued, &oldest, &legacy)
	if err != nil {
		return out, err
	}
	out.UnknownScope = legacy > 0 || agentID == ""
	if oldest.Valid {
		t, err := time.Parse(time.RFC3339Nano, oldest.String)
		if err != nil {
			return model.DeliveryBacklogCounts{}, err
		}
		out.Oldest = &t
	}
	return out, nil
}
