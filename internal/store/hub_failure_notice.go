package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/subagent"
)

// HubFailureNoticeView is the minimum safe data needed to project a fixed N-6
// notice into one sender's owner-scoped View history.
type HubFailureNoticeView struct {
	NoticeID         string
	SourceDeliveryID string
	SenderKeyID      string
	SenderSession    string
	SenderAgentID    string
	SenderRouteJSON  string
	TargetLabel      string
	ReasonCode       string
	CreatedAt        time.Time
	Attempts         int
}

// ClaimHubFailureNoticeViews leases a bounded batch for history projection.
// A lease makes multi-Hub workers safe; AppendIdempotent covers a crash after
// history commit but before CompleteHubFailureNoticeView.
func (s *SQLite) ClaimHubFailureNoticeViews(ctx context.Context, now time.Time, lease time.Duration, limit int) ([]HubFailureNoticeView, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if lease <= 0 {
		lease = 30 * time.Second
	}
	now = now.UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT n.notice_id,n.source_delivery_id,n.sender_key_id,n.sender_session_name,n.sender_agent_id,COALESCE(r.route_json,''),n.target_label,n.reason_code,n.created_at,p.attempts
		FROM hub_failure_notice_outbox n JOIN hub_failure_notice_view_projection p ON p.notice_id=n.notice_id
		LEFT JOIN hub_failure_notice_sender_route r ON r.notice_id=n.notice_id
		WHERE (p.state='pending' AND p.next_attempt_ms<=?)
		OR (p.state='projecting' AND p.lease_until_ms<=?)
		ORDER BY n.created_at,n.notice_id LIMIT ?`, now.UnixMilli(), now.UnixMilli(), limit)
	if err != nil {
		return nil, err
	}
	var candidates []HubFailureNoticeView
	for rows.Next() {
		var item HubFailureNoticeView
		var created string
		if err := rows.Scan(&item.NoticeID, &item.SourceDeliveryID, &item.SenderKeyID, &item.SenderSession, &item.SenderAgentID, &item.SenderRouteJSON, &item.TargetLabel, &item.ReasonCode, &created, &item.Attempts); err != nil {
			rows.Close()
			return nil, err
		}
		item.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		candidates = append(candidates, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	claimed := make([]HubFailureNoticeView, 0, len(candidates))
	for _, item := range candidates {
		res, err := tx.ExecContext(ctx, `UPDATE hub_failure_notice_view_projection SET state='projecting',attempts=attempts+1,lease_until_ms=?
			WHERE notice_id=? AND ((state='pending' AND next_attempt_ms<=?) OR (state='projecting' AND lease_until_ms<=?))`, now.Add(lease).UnixMilli(), item.NoticeID, now.UnixMilli(), now.UnixMilli())
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n == 1 {
			item.Attempts++
			claimed = append(claimed, item)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return claimed, nil
}

func (s *SQLite) CompleteHubFailureNoticeView(ctx context.Context, noticeID string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE hub_failure_notice_view_projection SET state='projected',projected_at_ms=?,lease_until_ms=0,last_error_class=''
		WHERE notice_id=? AND state='projecting'`, now.UTC().UnixMilli(), noticeID)
	return err
}

func (s *SQLite) RetryHubFailureNoticeView(ctx context.Context, noticeID, errorClass string, now time.Time, delay time.Duration) error {
	if delay < time.Second {
		delay = time.Second
	}
	if delay > 10*time.Minute {
		delay = 10 * time.Minute
	}
	if len(errorClass) > 32 {
		errorClass = errorClass[:32]
	}
	_, err := s.db.ExecContext(ctx, `UPDATE hub_failure_notice_view_projection SET state='pending',next_attempt_ms=?,lease_until_ms=0,last_error_class=?
		WHERE notice_id=? AND state='projecting'`, now.UTC().Add(delay).UnixMilli(), errorClass, noticeID)
	return err
}

func n6FixedFailureText(reason string) string {
	switch reason {
	case "session_unavailable":
		return "投递已作废：目标会话暂不可用。"
	default:
		return "投递已作废。"
	}
}

func (n HubFailureNoticeView) EventJSON() ([]byte, error) {
	if n.NoticeID == "" || n.SourceDeliveryID == "" {
		return nil, fmt.Errorf("failure notice identity unavailable")
	}
	event := map[string]any{
		"schema_version": "delivery.v2",
		"kind":           "error",
		"message_id":     n.NoticeID,
		"text":           "目标 " + safeFailureNoticeTargetLabel(n.TargetLabel) + "：" + n6FixedFailureText(n.ReasonCode),
		"data":           map[string]any{"code": "hub_failure_notice", "source_id": n.SourceDeliveryID},
		"updated_at":     n.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	return json.Marshal(event)
}

// enqueueHubFailureNoticeTx writes a N-6 notice to the isolated system queue.
// It is called in the same transaction as the source delivery terminal update.
// The ordinary session_delivery Claim/drain queries can never see this row.
func enqueueHubFailureNoticeTx(ctx context.Context, tx *sql.Tx, d model.SessionDelivery, reason string, now time.Time) (bool, error) {
	if !model.N6FailureNoticeReasonAllowed(reason) || d.Provenance == model.FailureNoticeProvenance {
		return false, nil
	}
	if d.SourceType != "session_inbound" && !strings.HasPrefix(d.SourceType, "session_inbound/subagent/") {
		return false, nil
	}
	var original model.Envelope
	if json.Unmarshal([]byte(d.Envelope), &original) != nil {
		return false, nil
	}
	from := strings.Split(strings.TrimSpace(original.From), "#")
	if len(from) != 2 || from[0] == "" || from[1] == "" || from[0] == "workpulse" {
		return false, nil
	}
	var senderRouteJSON string
	var senderSessionName = from[0]
	var senderRoute subagent.DeliveryRoute
	var routeRaw string
	// SourceType marks either endpoint as sub-agent traffic. It cannot tell
	// whether only the target is a child, so determine source identity from the
	// authenticated From scope/address instead.
	fromIsChild := false
	if parsed, parseErr := subagent.Parse(from[0], ""); parseErr == nil {
		fromIsChild = len(parsed.Path) > 0
	}
	err := tx.QueryRowContext(ctx, `SELECT route_json FROM session_delivery_sub_route WHERE delivery_id=?`, d.ID).Scan(&routeRaw)
	if err == nil {
		if err := json.Unmarshal([]byte(routeRaw), &senderRoute); err != nil {
			return false, err
		}
		if senderRoute.From == nil {
			if fromIsChild {
				// A child-origin delivery must keep its validated sender binding. Do
				// not fall back to an endpoint that happens to use the child name.
				return false, nil
			}
		} else {
			scope := senderRoute.From
			parsed, parseErr := subagent.Parse(scope.FullName, "")
			if parseErr != nil || scope.RootID == "" || scope.NodeID == "" || scope.Generation < 1 || scope.FullName != from[0] || subagent.FullName(parsed.Root+"."+parsed.Owner, parsed.Path) != scope.FullName || !sameSubAgentPath(scope.Path, parsed.Path) || (d.SourceAgentID != "" && d.SourceAgentID != scope.RootID) {
				return false, nil
			}
			senderSessionName = parsed.Root
			rawRoute, marshalErr := json.Marshal(subagent.DeliveryRoute{From: scope})
			if marshalErr != nil {
				return false, marshalErr
			}
			senderRouteJSON = string(rawRoute)
		}
	} else if err != sql.ErrNoRows {
		return false, err
	} else if fromIsChild {
		// A child-origin delivery without its validated route is not safely routable.
		if parsed, parseErr := subagent.Parse(from[0], ""); parseErr != nil || len(parsed.Path) > 0 {
			return false, nil
		}
	}
	var senderSession string
	if err := tx.QueryRowContext(ctx, `SELECT session_name FROM session_endpoint WHERE key_id=? AND session_name=?`, from[1], senderSessionName).Scan(&senderSession); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	label := safeFailureNoticeTarget(d.SessionName)
	id := model.FailureNoticeDeliveryID(d.ID)
	stamp := now.UTC().Format(time.RFC3339Nano)
	r, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO hub_failure_notice_outbox
(notice_id,source_delivery_id,sender_key_id,sender_session_name,sender_agent_id,recipient_address,target_label,reason_code,created_at,state,attempts,next_attempt_at)
VALUES(?,?,?,?,?,?,?,?,?,'pending',0,?)`, id, d.ID, from[1], senderSession, d.SourceAgentID, original.From, label, reason, stamp, stamp)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	if err != nil || n == 0 {
		return false, err
	}
	if senderRouteJSON != "" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO hub_failure_notice_sender_route(notice_id,route_json) VALUES(?,?)`, id, senderRouteJSON); err != nil {
			return false, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO hub_failure_notice_view_projection(notice_id) VALUES(?)`, id); err != nil {
		return false, err
	}
	return true, nil
}

func sameSubAgentPath(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
