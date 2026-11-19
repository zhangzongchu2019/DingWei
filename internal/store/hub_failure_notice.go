package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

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
	var senderSession string
	if err := tx.QueryRowContext(ctx, `SELECT session_name FROM session_endpoint WHERE key_id=? AND session_name=?`, from[1], from[0]).Scan(&senderSession); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	label := safeFailureNoticeTarget(d.SessionName)
	id := model.FailureNoticeDeliveryID(d.ID)
	stamp := now.UTC().Format(time.RFC3339Nano)
	r, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO hub_failure_notice_outbox
(notice_id,source_delivery_id,sender_key_id,sender_session_name,recipient_address,target_label,reason_code,created_at,state,attempts,next_attempt_at)
VALUES(?,?,?,?,?,?,?,?,'pending',0,?)`, id, d.ID, from[1], senderSession, original.From, label, reason, stamp, stamp)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n > 0, err
}
