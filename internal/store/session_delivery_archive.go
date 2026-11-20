package store

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

// S-C5-ARCHIVE（应用库 session_delivery）。归档载体＝既有终态 dead＋
// last_error='archived_pre_upgrade'＋五个标记列；不新增 state 值，旧二进制
// 的全部负向终态排除表天然排除归档行（零覆盖/零通知/零重投/零崩溃）。
// 归档 UPDATE 故意不经 markDead／enqueueDeliveryFailureNoticeTx：归档是运维
// 终态化，不是失败转移，不触发任何通知。
const sessionDeliveryArchiveScopePredicate = `key_id=? AND session_name=? AND state IN ('admission_unknown','injected','delivered') AND archived_at IS NULL`

func sessionDeliveryArchiveCreatedBeforeCutoff(createdText string, cutoff time.Time) (time.Time, bool) {
	created, err := time.Parse(time.RFC3339Nano, createdText)
	if err != nil {
		return time.Time{}, false
	}
	return created, created.Before(cutoff)
}

const deliveryArchiveReason = "archived_pre_upgrade"

// SessionDeliveryArchiveCandidate 是 dry-run 清单行（只含判定所需列）。
type SessionDeliveryArchiveCandidate struct {
	ID        string
	State     string
	CreatedAt time.Time
}

// SessionDeliveryArchiveInfo 是归档标记列（可查面）。
type SessionDeliveryArchiveInfo struct {
	ID              string
	ArchivedAt      time.Time
	ArchivedFrom    string
	ArchiveCutoff   string
	ArchiveBatch    string
	ArchiveOperator string
}

// ListSessionDeliveryArchiveCandidates 逐席谓词：created_at 严格早于 cutoff
// （等于不归档）∧ 三态 ∧ 未归档。SQL 只按席位/状态/未归档取候选（整表
// 取候选，不做任何 TEXT 时间比较），先后由
// sessionDeliveryArchiveCreatedBeforeCutoff 纳秒级精确判定（RFC3339Nano
// 省尾零，TEXT 字典序不等于时间序；不依赖 created_at 文本格式不变量）。
// 按真实 (created_at,id) 时间序稳定排序供批次令牌哈希。
func (s *SQLite) ListSessionDeliveryArchiveCandidates(ctx context.Context, keyID, sessionName string, cutoff time.Time) ([]SessionDeliveryArchiveCandidate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,state,created_at FROM session_delivery WHERE `+sessionDeliveryArchiveScopePredicate,
		keyID, sessionName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SessionDeliveryArchiveCandidate
	for rows.Next() {
		var item SessionDeliveryArchiveCandidate
		var created string
		if err := rows.Scan(&item.ID, &item.State, &created); err != nil {
			return nil, err
		}
		createdAt, before := sessionDeliveryArchiveCreatedBeforeCutoff(created, cutoff)
		if !before {
			continue
		}
		item.CreatedAt = createdAt
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(out, func(left, right int) bool {
		if out[left].CreatedAt.Equal(out[right].CreatedAt) {
			return out[left].ID < out[right].ID
		}
		return out[left].CreatedAt.Before(out[right].CreatedAt)
	})
	return out, rows.Err()
}

// ApplySessionDeliveryArchiveBatch 单批短事务（≤limit 行），幂等守卫
// archived_at IS NULL；返回本批实际归档行数。调用方循环到 0 行为止。
func (s *SQLite) ApplySessionDeliveryArchiveBatch(ctx context.Context, keyID, sessionName string, cutoff time.Time, batch, operator string, now time.Time, limit int) (int64, error) {
	if limit <= 0 || limit > 500 {
		return 0, fmt.Errorf("delivery archive batch limit out of range: %d", limit)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	type archivePick struct {
		id      string
		created time.Time
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,created_at FROM session_delivery WHERE `+sessionDeliveryArchiveScopePredicate,
		keyID, sessionName)
	if err != nil {
		return 0, err
	}
	var picks []archivePick
	for rows.Next() {
		var id, created string
		if err := rows.Scan(&id, &created); err != nil {
			rows.Close()
			return 0, err
		}
		createdAt, before := sessionDeliveryArchiveCreatedBeforeCutoff(created, cutoff)
		if !before {
			continue
		}
		picks = append(picks, archivePick{id: id, created: createdAt})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	sort.Slice(picks, func(left, right int) bool {
		if picks[left].created.Equal(picks[right].created) {
			return picks[left].id < picks[right].id
		}
		return picks[left].created.Before(picks[right].created)
	})
	if len(picks) > limit {
		picks = picks[:limit]
	}
	if len(picks) == 0 {
		return 0, nil
	}
	placeholders := make([]string, len(picks))
	args := make([]any, 0, len(picks)+6)
	nowText := now.UTC().Format(time.RFC3339Nano)
	args = append(args, deliveryArchiveReason, nowText, nowText, cutoff.UTC().Format(time.RFC3339Nano), batch, operator)
	for index, pick := range picks {
		placeholders[index] = "?"
		args = append(args, pick.id)
	}
	result, err := tx.ExecContext(ctx, `UPDATE session_delivery
		SET state='dead',last_error=?,lease_until=NULL,updated_at=?,
		    archived_at=?,archived_from=state,archive_cutoff=?,archive_batch=?,archive_operator=?
		WHERE id IN (`+strings.Join(placeholders, ",")+`) AND state IN ('admission_unknown','injected','delivered') AND archived_at IS NULL`,
		args...)
	if err != nil {
		return 0, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return affected, nil
}

// CountSessionDeliveryArchiveUnparseable 统计该席范围内（三态∧未归档）
// created_at 不可解析为 RFC3339Nano 的行数。此类行一律不归档（fail-closed），
// 计数单列供 dry-run 输出与审计留痕（组长 C5-C1 补点 2）。
func (s *SQLite) CountSessionDeliveryArchiveUnparseable(ctx context.Context, keyID, sessionName string) (int64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT created_at FROM session_delivery WHERE `+sessionDeliveryArchiveScopePredicate,
		keyID, sessionName)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var count int64
	for rows.Next() {
		var created string
		if err := rows.Scan(&created); err != nil {
			return 0, err
		}
		if _, err := time.Parse(time.RFC3339Nano, created); err != nil {
			count++
		}
	}
	return count, rows.Err()
}

// ArchivedSessionDeliveryTimesAmong 返回给定 ID 集中已归档者的归档时刻
// （部分索引命中；入参有界 ≤256，供 inbox_lag 扣减与回放改写）。
func (s *SQLite) ArchivedSessionDeliveryTimesAmong(ctx context.Context, keyID, sessionName string, ids []string) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	if len(ids) == 0 {
		return out, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, 0, len(ids)+2)
	args = append(args, keyID, sessionName)
	for index, id := range ids {
		placeholders[index] = "?"
		args = append(args, id)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,archived_at FROM session_delivery WHERE key_id=? AND session_name=? AND archived_at IS NOT NULL AND id IN (`+strings.Join(placeholders, ",")+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, archived string
		if err := rows.Scan(&id, &archived); err != nil {
			return nil, err
		}
		value, _ := time.Parse(time.RFC3339Nano, archived)
		out[id] = value
	}
	return out, rows.Err()
}

// GetSessionDeliveryArchive 逐件归档标记查询；未归档返回 (nil,nil)。
func (s *SQLite) GetSessionDeliveryArchive(ctx context.Context, id string) (*SessionDeliveryArchiveInfo, error) {
	var info SessionDeliveryArchiveInfo
	var archived, cutoff sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT id,archived_at,COALESCE(archived_from,''),COALESCE(archive_cutoff,''),COALESCE(archive_batch,''),COALESCE(archive_operator,'') FROM session_delivery WHERE id=? AND archived_at IS NOT NULL`, id).
		Scan(&info.ID, &archived, &info.ArchivedFrom, &cutoff, &info.ArchiveBatch, &info.ArchiveOperator)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	info.ArchivedAt, _ = time.Parse(time.RFC3339Nano, archived.String)
	info.ArchiveCutoff = cutoff.String
	return &info, nil
}

// GetSessionEndpointVersion 读席位自报 helper 版本（升级资格门用；空串＝未自报）。
func (s *SQLite) GetSessionEndpointVersion(ctx context.Context, keyID, sessionName string) (string, error) {
	var version string
	err := s.db.QueryRowContext(ctx, `SELECT version FROM session_endpoint WHERE key_id=? AND session_name=?`, keyID, sessionName).Scan(&version)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return version, err
}

// ListAuditByActorAction 按 actor＋action 精确读审计（ts 升序；cutoff 来源复核用）。
func (s *SQLite) ListAuditByActorAction(ctx context.Context, actor, action string, limit int) ([]model.AuditLog, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,COALESCE(actor,''),action,COALESCE(target,''),ts FROM audit_log WHERE actor=? AND action=? ORDER BY ts ASC LIMIT ?`, actor, action, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.AuditLog
	for rows.Next() {
		var item model.AuditLog
		var ts string
		if err := rows.Scan(&item.ID, &item.Actor, &item.Action, &item.Target, &ts); err != nil {
			return nil, err
		}
		item.TS, _ = time.Parse(time.RFC3339, ts)
		out = append(out, item)
	}
	return out, rows.Err()
}
