package store

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/zhangzongchu2019/dingwei/internal/externalsend"
	"github.com/zhangzongchu2019/dingwei/internal/model"
)

const externalSendColumns = `sender_agent_id,owner_domain,source_message_id,job_id,request_digest,semantic_digest,sender_credential_hash,key_version,payload_hmac,bot_channel,app_id,tenant_domain,domain_epoch,recipient,chat_type,fr1_intent_id,state,attempt_token,external_message_id,reason,created_ms,updated_ms,send_started_ms,api_returned_ms,result_committed_ms`

func scanExternalSend(row rowScanner) (*externalsend.Record, error) {
	var r externalsend.Record
	err := row.Scan(&r.Key.Sender, &r.Key.Owner, &r.Key.Source, &r.JobID, &r.RequestDigest, &r.SemanticDigest, &r.CredentialHash, &r.KeyVersion, &r.PayloadHMAC, &r.Bot, &r.App, &r.Tenant, &r.Epoch, &r.Recipient, &r.ChatType, &r.FR1IntentID, &r.State, &r.Attempt, &r.MessageID, &r.Reason, &r.CreatedMS, &r.UpdatedMS, &r.SendStartedMS, &r.APIReturnedMS, &r.CommittedMS)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

// A result commit must survive power loss, not merely a process restart. The
// application's normal connection is synchronous=NORMAL; acquire it exclusively
// and set FULL outside the transaction. No network or caller callback holds it.
func (s *SQLite) externalSendTx(ctx context.Context) (*sql.Tx, func(), error) {
	conn, e := s.db.Conn(ctx)
	if e != nil {
		return nil, nil, e
	}
	var prior int
	if e = conn.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&prior); e != nil {
		conn.Close()
		return nil, nil, e
	}
	if _, e = conn.ExecContext(ctx, "PRAGMA synchronous=FULL"); e != nil {
		conn.Close()
		return nil, nil, e
	}
	closeConn := func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		// Failure leaves the stronger FULL mode in place, never a weaker mode.
		if prior == 1 {
			_, _ = conn.ExecContext(cleanup, "PRAGMA synchronous=NORMAL")
		}
		conn.Close()
	}
	tx, e := conn.BeginTx(ctx, nil)
	if e != nil {
		closeConn()
		return nil, nil, e
	}
	// Take SQLite's writer reservation before checking capacity/idempotency, even
	// when another SQLite handle/process uses the same database.
	if _, e = tx.ExecContext(ctx, "UPDATE external_send_result SET state=state WHERE job_id='' "); e != nil {
		tx.Rollback()
		closeConn()
		return nil, nil, e
	}
	return tx, closeConn, nil
}
func sameExternalDigest(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func (s *SQLite) GetExternalSendResult(ctx context.Context, k externalsend.Key) (*externalsend.Record, error) {
	if !k.Valid() {
		return nil, externalsend.ErrUnavailable
	}
	r, e := scanExternalSend(s.db.QueryRowContext(ctx, `SELECT `+externalSendColumns+` FROM external_send_result WHERE key_hash=?`, k.Hash()))
	if e != nil || r != nil {
		if e == nil && externalSendExpired(r, s.now()) {
			return nil, externalsend.ErrExpired
		}
		return r, e
	}
	var state string
	e = s.db.QueryRowContext(ctx, "SELECT state FROM external_send_tombstone WHERE key_hash=?", k.Hash()).Scan(&state)
	if e == nil {
		return nil, externalsend.ErrExpired
	}
	if errors.Is(e, sql.ErrNoRows) {
		return nil, nil
	}
	return nil, e
}
func (s *SQLite) GetExternalSendJob(ctx context.Context, job string) (*externalsend.Record, error) {
	return scanExternalSend(s.db.QueryRowContext(ctx, `SELECT `+externalSendColumns+` FROM external_send_result WHERE job_id=?`, job))
}
func (s *SQLite) ReserveExternalSend(ctx context.Context, in externalsend.Record, limits externalsend.Limits) (*externalsend.Record, bool, error) {
	if !in.Key.Valid() || !externalsend.ValidDigest(in.RequestDigest) || !externalsend.ValidDigest(in.SemanticDigest) || in.CredentialHash == "" || !limits.Valid() {
		return nil, false, externalsend.ErrUnavailable
	}
	tx, closeConn, e := s.externalSendTx(ctx)
	if e != nil {
		return nil, false, e
	}
	defer closeConn()
	defer tx.Rollback()
	old, e := scanExternalSend(tx.QueryRowContext(ctx, `SELECT `+externalSendColumns+` FROM external_send_result WHERE key_hash=?`, in.Key.Hash()))
	if e != nil {
		return nil, false, e
	}
	if old != nil {
		if externalSendExpired(old, s.now()) {
			return nil, false, externalsend.ErrExpired
		}
		if !sameExternalDigest(old.RequestDigest, in.RequestDigest) || !sameExternalDigest(old.SemanticDigest, in.SemanticDigest) {
			return nil, false, externalsend.ErrConflict
		}
		return old, false, nil
	}
	var n int
	if e = tx.QueryRowContext(ctx, "SELECT count(*) FROM external_send_tombstone WHERE key_hash=?", in.Key.Hash()).Scan(&n); e != nil {
		return nil, false, e
	}
	if n > 0 {
		return nil, false, externalsend.ErrExpired
	}
	if e = tx.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM external_send_result)+(SELECT count(*) FROM external_send_tombstone)").Scan(&n); e != nil {
		return nil, false, e
	}
	if n >= limits.Total {
		return nil, false, externalsend.ErrCapacity
	}
	if e = tx.QueryRowContext(ctx, "SELECT count(*) FROM external_send_result WHERE sender_agent_id=? AND owner_domain=?", in.Key.Sender, in.Key.Owner).Scan(&n); e != nil {
		return nil, false, e
	}
	if n >= limits.PerSender {
		return nil, false, externalsend.ErrCapacity
	}
	if e = tx.QueryRowContext(ctx, "SELECT count(*) FROM external_send_result WHERE sender_agent_id=? AND owner_domain=? AND state IN ('preparing','queued','sending')", in.Key.Sender, in.Key.Owner).Scan(&n); e != nil {
		return nil, false, e
	}
	if n >= limits.Pending {
		return nil, false, externalsend.ErrCapacity
	}
	var job [16]byte
	if _, e = rand.Read(job[:]); e != nil {
		return nil, false, e
	}
	in.JobID = hex.EncodeToString(job[:])
	in.State = externalsend.Preparing
	in.CreatedMS = s.now().UTC().UnixMilli()
	in.UpdatedMS = in.CreatedMS
	_, e = tx.ExecContext(ctx, `INSERT INTO external_send_result(key_hash,sender_agent_id,owner_domain,source_message_id,job_id,request_digest,semantic_digest,sender_credential_hash,key_version,state,created_ms,updated_ms) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, in.Key.Hash(), in.Key.Sender, in.Key.Owner, in.Key.Source, in.JobID, in.RequestDigest, in.SemanticDigest, in.CredentialHash, in.KeyVersion, in.State, in.CreatedMS, in.UpdatedMS)
	if e != nil {
		return nil, false, e
	}
	if e = tx.Commit(); e != nil {
		return nil, false, e
	}
	return &in, true, nil
}

// CommitExternalSendMessage is the only B queue admission. Unlike AsyncDBQueue
// acceptance, both the journal and physical message become durable together.
func (s *SQLite) CommitExternalSendMessage(ctx context.Context, in externalsend.Record, m model.Message) error {
	if in.JobID == "" || m.ID != in.JobID || m.Direction != model.DirectionOut || !externalsend.ValidDigest(in.PayloadHMAC) || in.Bot == "" || in.App == "" || in.Tenant == "" || in.Epoch == "" || in.Recipient == "" {
		return externalsend.ErrState
	}
	m = s.prepareMessageForInsert(m)
	tx, closeConn, e := s.externalSendTx(ctx)
	if e != nil {
		return e
	}
	defer closeConn()
	defer tx.Rollback()
	result, e := tx.ExecContext(ctx, `UPDATE external_send_result SET payload_hmac=?,bot_channel=?,app_id=?,tenant_domain=?,domain_epoch=?,recipient=?,chat_type=?,fr1_intent_id=?,state='queued',updated_ms=? WHERE job_id=? AND key_hash=? AND request_digest=? AND semantic_digest=? AND state='preparing'`, in.PayloadHMAC, in.Bot, in.App, in.Tenant, in.Epoch, in.Recipient, in.ChatType, m.FR1IntentID, s.now().UnixMilli(), in.JobID, in.Key.Hash(), in.RequestDigest, in.SemanticDigest)
	if e != nil {
		return e
	}
	n, e := result.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return externalsend.ErrState
	}
	if e = checkClarificationTransportKeys(ctx, tx, m); e != nil {
		return e
	}
	var msgID any
	if m.FeishuMsgID != "" {
		msgID = m.FeishuMsgID
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO message(id,chat_entity_id,direction,bot_channel_id,feishu_msg_id,chat_type,sender_open_id,ingress_provenance,feishu_reply_json,content_json,status,attempts,error,created_at,processed_at,fr1_intent_id) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,NULL,?)`, m.ID, m.ChatEntityID, string(m.Direction), m.BotChannelID, msgID, string(m.ChatType), m.SenderOpenID, string(m.IngressProvenance), messageReplyJSON(m), m.Content, "queued", 0, "", m.CreatedAt.UTC().Format(time.RFC3339), m.FR1IntentID)
	if e != nil {
		return e
	}
	if e = checkFR1Message(ctx, tx, m); e != nil {
		return e
	}
	return tx.Commit()
}

func (s *SQLite) BeginExternalSend(ctx context.Context, job, attempt string) (*externalsend.Record, bool, error) {
	if job == "" || attempt == "" || len(attempt) > 128 {
		return nil, false, externalsend.ErrState
	}
	tx, closeConn, e := s.externalSendTx(ctx)
	if e != nil {
		return nil, false, e
	}
	defer closeConn()
	defer tx.Rollback()
	result, e := tx.ExecContext(ctx, `UPDATE external_send_result SET state='sending',attempt_token=?,send_started_ms=?,updated_ms=? WHERE job_id=? AND state='queued' AND attempt_token=''`, attempt, s.now().UnixMilli(), s.now().UnixMilli(), job)
	if e != nil {
		return nil, false, e
	}
	n, e := result.RowsAffected()
	if e != nil {
		return nil, false, e
	}
	r, e := scanExternalSend(tx.QueryRowContext(ctx, `SELECT `+externalSendColumns+` FROM external_send_result WHERE job_id=?`, job))
	if e != nil {
		return nil, false, e
	}
	if e = tx.Commit(); e != nil {
		return nil, false, e
	}
	return r, n == 1, nil
}
func validExternalMessageID(id string) bool {
	if id == "" || len(id) > 256 || !utf8.ValidString(id) {
		return false
	}
	for _, r := range id {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
func (s *SQLite) CompleteExternalSend(ctx context.Context, job, attempt, msgID string, apiReturnedMS int64) error {
	if !validExternalMessageID(msgID) || attempt == "" || apiReturnedMS <= 0 {
		return externalsend.ErrState
	}
	tx, closeConn, e := s.externalSendTx(ctx)
	if e != nil {
		return e
	}
	defer closeConn()
	defer tx.Rollback()
	r, e := scanExternalSend(tx.QueryRowContext(ctx, `SELECT `+externalSendColumns+` FROM external_send_result WHERE job_id=?`, job))
	if e != nil {
		return e
	}
	if r == nil {
		return externalsend.ErrState
	}
	if r.State == externalsend.Sent {
		if r.Attempt != attempt || r.MessageID != msgID {
			return externalsend.ErrConflict
		}
		return nil
	}
	if (r.State != externalsend.Sending && r.State != externalsend.Unknown) || r.Attempt != attempt {
		return externalsend.ErrState
	}
	now := s.now().UnixMilli()
	result, e := tx.ExecContext(ctx, `UPDATE external_send_result SET state='external_sent',external_message_id=?,reason='external_api_accepted',api_returned_ms=?,result_committed_ms=?,updated_ms=? WHERE job_id=? AND state IN ('sending','unknown') AND attempt_token=?`, msgID, apiReturnedMS, now, now, job, attempt)
	if e != nil {
		return e
	}
	n, e := result.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return externalsend.ErrState
	}
	return tx.Commit()
}

// Unknown never grants another attempt. A terminal API fact cannot be demoted.
func (s *SQLite) MarkExternalSendUnknown(ctx context.Context, job, attempt string) error {
	tx, closeConn, e := s.externalSendTx(ctx)
	if e != nil {
		return e
	}
	defer closeConn()
	defer tx.Rollback()
	_, e = tx.ExecContext(ctx, `UPDATE external_send_result SET state='unknown',reason='external_result_unknown',updated_ms=? WHERE job_id=? AND ((state='sending' AND attempt_token=?) OR (state='preparing' AND ?=''))`, s.now().UnixMilli(), job, attempt, attempt)
	if e != nil {
		return e
	}
	return tx.Commit()
}

// ExpireExternalSendResults erases personal detail after 30 days while retaining
// only digest+terminal state permanently. In-flight work is never swept away.
func (s *SQLite) ExpireExternalSendResults(ctx context.Context, now time.Time) (int64, error) {
	tx, closeConn, e := s.externalSendTx(ctx)
	if e != nil {
		return 0, e
	}
	defer closeConn()
	defer tx.Rollback()
	cutoff := now.Add(-externalsend.Retention).UnixMilli()
	rows, e := tx.QueryContext(ctx, `SELECT key_hash,state,job_id FROM external_send_result WHERE updated_ms<? AND state IN ('external_sent','rejected','unknown') AND NOT EXISTS(SELECT 1 FROM message WHERE message.id=external_send_result.job_id AND message.status IN ('queued','processing')) LIMIT 256`, cutoff)
	if e != nil {
		return 0, e
	}
	type item struct {
		k          []byte
		state, job string
	}
	var items []item
	for rows.Next() {
		var i item
		if e = rows.Scan(&i.k, &i.state, &i.job); e != nil {
			rows.Close()
			return 0, e
		}
		items = append(items, i)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return 0, e
	}
	for _, i := range items {
		if _, e = tx.ExecContext(ctx, "INSERT INTO external_send_tombstone(key_hash,state) VALUES(?,?)", i.k, i.state); e != nil {
			return 0, e
		}
		if _, e = tx.ExecContext(ctx, "DELETE FROM external_send_result WHERE key_hash=?", i.k); e != nil {
			return 0, e
		}
	}
	if e = tx.Commit(); e != nil {
		return 0, e
	}
	return int64(len(items)), nil
}

// RecoverExternalSendAttempts runs once under exclusive Hub process ownership,
// before opening session admission or starting the outbound worker. A crashed
// preparing/sending stage is not evidence of a safe second API call.
func (s *SQLite) RecoverExternalSendAttempts(ctx context.Context) (int64, error) {
	tx, closeConn, e := s.externalSendTx(ctx)
	if e != nil {
		return 0, e
	}
	defer closeConn()
	defer tx.Rollback()
	result, e := tx.ExecContext(ctx, `UPDATE external_send_result SET state='unknown',reason='external_result_unknown',updated_ms=? WHERE state IN ('preparing','sending')`, s.now().UnixMilli())
	if e != nil {
		return 0, e
	}
	n, e := result.RowsAffected()
	if e != nil {
		return 0, e
	}
	_, e = tx.ExecContext(ctx, `UPDATE message SET status='dead',error='external_result_unknown' WHERE id IN (SELECT job_id FROM external_send_result WHERE state='unknown') AND direction='out' AND status IN ('queued','processing')`)
	if e != nil {
		return 0, e
	}
	if e = tx.Commit(); e != nil {
		return 0, e
	}
	return n, nil
}

func (s *SQLite) QuarantineExternalSendJob(ctx context.Context, job string) error {
	tx, closeConn, e := s.externalSendTx(ctx)
	if e != nil {
		return e
	}
	defer closeConn()
	defer tx.Rollback()
	_, e = tx.ExecContext(ctx, `UPDATE message SET status='dead',error='external_result_unknown' WHERE id=? AND EXISTS(SELECT 1 FROM external_send_result WHERE job_id=? AND state IN ('preparing','sending','unknown','rejected'))`, job, job)
	if e != nil {
		return e
	}
	return tx.Commit()
}

// GetExternalSendPayload is an internal proof read, never a status response.
func (s *SQLite) GetExternalSendPayload(ctx context.Context, job string) (*model.Message, error) {
	m, e := scanMessageRow(s.db.QueryRowContext(ctx, `SELECT id,chat_entity_id,direction,bot_channel_id,feishu_msg_id,chat_type,sender_open_id,ingress_provenance,feishu_reply_json,content_json,status,attempts,error,created_at,processed_at,fr1_intent_id FROM message WHERE id=?`, job))
	if errors.Is(e, sql.ErrNoRows) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	return m, nil
}

func externalSendExpired(r *externalsend.Record, now time.Time) bool {
	return (r.State == externalsend.Sent || r.State == externalsend.Rejected || r.State == externalsend.Unknown) && r.UpdatedMS < now.Add(-externalsend.Retention).UnixMilli()
}

// PrepareExternalSendRollback is an offline, exclusive-owner operation. Callers
// must stop new Hub/worker admission first, preserve snapshots and independently
// authorize the rollback. It does not drop additive schema or anti-replay rows.
func (s *SQLite) PrepareExternalSendRollback(ctx context.Context) (int64, error) {
	tx, closeConn, e := s.externalSendTx(ctx)
	if e != nil {
		return 0, e
	}
	defer closeConn()
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `UPDATE external_send_result SET state='unknown',reason='external_result_unknown',updated_ms=? WHERE state IN ('preparing','queued','sending')`, s.now().UnixMilli()); e != nil {
		return 0, e
	}
	result, e := tx.ExecContext(ctx, `UPDATE message SET status=CASE WHEN (SELECT state FROM external_send_result WHERE job_id=message.id)='external_sent' THEN 'done' ELSE 'dead' END,error='external_result_rollback_isolated' WHERE direction='out' AND status IN ('queued','processing') AND EXISTS(SELECT 1 FROM external_send_result WHERE job_id=message.id)`)
	if e != nil {
		return 0, e
	}
	n, e := result.RowsAffected()
	if e != nil {
		return 0, e
	}
	if e = tx.Commit(); e != nil {
		return 0, e
	}
	return n, nil
}
