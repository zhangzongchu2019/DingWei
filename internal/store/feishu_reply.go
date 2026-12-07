package store

import (
	"context"
	"database/sql"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

var ErrFR1Conflict = errors.New("fr1_queue_reference_conflict")

func checkFR1Message(ctx context.Context, tx *sql.Tx, m model.Message) error {
	var id, marker, entity, channel, content string
	e := tx.QueryRowContext(ctx, `SELECT id,fr1_intent_id,chat_entity_id,bot_channel_id,content_json FROM message WHERE id=? OR (bot_channel_id=? AND feishu_msg_id=?) ORDER BY CASE WHEN id=? THEN 0 ELSE 1 END LIMIT 1`, m.ID, m.BotChannelID, m.FeishuMsgID, m.ID).Scan(&id, &marker, &entity, &channel, &content)
	if e != nil {
		return e
	}
	if marker == "" && m.FR1IntentID == "" {
		return nil
	}
	if id != m.ID || marker != m.FR1IntentID || entity != m.ChatEntityID || channel != m.BotChannelID || content != m.Content {
		return ErrFR1Conflict
	}
	return nil
}
func checkFR1Delivery(ctx context.Context, tx *sql.Tx, d model.SessionDelivery) error {
	var id, marker, key, session, envelope string
	e := tx.QueryRowContext(ctx, `SELECT id,fr1_operation_id,key_id,session_name,envelope_json FROM session_delivery WHERE id=? OR (fr1_operation_id<>'' AND fr1_operation_id=?)`, d.ID, d.FR1OperationID).Scan(&id, &marker, &key, &session, &envelope)
	if e != nil {
		return e
	}
	if marker == "" && d.FR1OperationID == "" {
		return nil
	}
	if id != d.ID || marker != d.FR1OperationID || key != d.KeyID || session != d.SessionName || envelope != d.Envelope {
		return ErrFR1Conflict
	}
	return nil
}

// RequireFR1Guard is a monotonic SQLite latch. It commits BEFORE the first PG
// prepare. Disabling reply capture or migrating/cleaning the journal cannot undo it.
func (s *SQLite) RequireFR1Guard(ctx context.Context) error {
	_, e := s.db.ExecContext(ctx, `INSERT INTO app_config(key,value_json)VALUES('fr1_guard_required','true') ON CONFLICT(key) DO UPDATE SET value_json='true'`)
	return e
}
func (s *SQLite) FR1GuardRequired(ctx context.Context) (bool, error) {
	var value string
	e := s.db.QueryRowContext(ctx, `SELECT value_json FROM app_config WHERE key='fr1_guard_required'`).Scan(&value)
	if errors.Is(e, sql.ErrNoRows) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	if value != "true" {
		return true, ErrFR1Conflict
	}
	return true, nil
}
func (s *SQLite) GetFR1Message(ctx context.Context, id string) (*model.Message, error) {
	m, e := scanMessageRow(s.db.QueryRowContext(ctx, `SELECT id,chat_entity_id,direction,bot_channel_id,feishu_msg_id,chat_type,sender_open_id,ingress_provenance,feishu_reply_json,content_json,status,attempts,error,created_at,processed_at,fr1_intent_id FROM message WHERE id=?`, id))
	if errors.Is(e, sql.ErrNoRows) {
		return nil, nil
	}
	return m, e
}
func (s *SQLite) GetFR1Delivery(ctx context.Context, operation string) (*model.SessionDelivery, error) {
	return scanSessionDelivery(s.db.QueryRowContext(ctx, sessionDeliverySelect+` WHERE fr1_operation_id=?`, operation))
}

// Quarantine uses a terminal message state, never the ordinary retry policy.
func (s *SQLite) QuarantineFR1Message(ctx context.Context, id string) error {
	_, e := s.db.ExecContext(ctx, `UPDATE message SET status='dead',error='fr1_unknown' WHERE id=?`, id)
	return e
}

// FR1QueuedDeliveries enumerates retained evidence, not authority or a routing
// decision. Cursoring prevents an unconfirmed first page starving later rows.
func (s *SQLite) FR1QueuedDeliveries(ctx context.Context, after string, limit int) ([]model.SessionDelivery, error) {
	if limit < 1 || limit > 200 {
		return nil, ErrFR1Conflict
	}
	rows, e := s.db.QueryContext(ctx, sessionDeliverySelect+` WHERE fr1_operation_id<>'' AND id>? AND state IN('queued','sent','delivered') ORDER BY id LIMIT ?`, after, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []model.SessionDelivery
	for rows.Next() {
		d, e := scanSessionDelivery(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, *d)
	}
	return out, rows.Err()
}
