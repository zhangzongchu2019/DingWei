package feishureply

import (
	"context"
	"crypto/hmac"
	"database/sql"
	"errors"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"time"
)

// PG uses the Hub identity pool, never the independent fanout pool.
// Access is platform-wide but every operation checks its complete frozen scope.
type PG struct {
	pool     *repo.Pool
	access   repo.AccessCtx
	capacity int64
	now      func() time.Time
}

func NewPG(pool *repo.Pool, access repo.AccessCtx) *PG {
	return &PG{pool: pool, access: access, capacity: FenceCapacity, now: func() time.Time { return time.Now().UTC() }}
}
func (p *PG) CheckSchema(ctx context.Context) error {
	for _, table := range []string{"np_fr1_guard_state", "np_fr1_send_fence", "np_fr1_outbound_intent", "np_fr1_sent_map", "np_fr1_reply_operation"} {
		r, e := p.pool.QueryRow(ctx, p.access, `SELECT to_regclass($1) IS NOT NULL`, table)
		if e != nil {
			return e
		}
		var ok bool
		if e = r.Scan(&ok); e != nil {
			return e
		}
		if !ok {
			return ErrMissing
		}
	}
	return nil
}

// Clock evidence is monotonic and retained with ever_enabled, not TTL rows.
// Read the process clock only after the row lock, avoiding concurrent-call order
// false positives when an earlier goroutine was descheduled before taking it.
func (p *PG) observeClockTx(ctx context.Context, tx repo.Tx) error {
	var last sql.NullTime
	if e := tx.QueryRow(ctx, `SELECT last_observed_at FROM np_fr1_guard_state WHERE id=1 FOR UPDATE`).Scan(&last); e != nil {
		return e
	}
	now := p.now()
	if last.Valid && now.Before(last.Time) {
		return ErrDenied
	}
	_, e := tx.Exec(ctx, `UPDATE np_fr1_guard_state SET last_observed_at=$1 WHERE id=1`, now)
	return e
}
func (p *PG) observeClock(ctx context.Context) error {
	return p.pool.InTx(ctx, p.access, nil, func(tx repo.Tx) error { return p.observeClockTx(ctx, tx) })
}
func (p *PG) Enable(ctx context.Context) error {
	r, e := p.pool.Exec(ctx, p.access, `UPDATE np_fr1_guard_state SET ever_enabled=true WHERE id=1`)
	return changed(r, e)
}
func changed(r sql.Result, e error) error {
	if e != nil {
		return e
	}
	n, e := r.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 {
		return ErrConflict
	}
	return nil
}
func (p *PG) EverEnabled(ctx context.Context) (bool, error) {
	r, e := p.pool.QueryRow(ctx, p.access, `SELECT ever_enabled FROM np_fr1_guard_state WHERE id=1`)
	if e != nil {
		return false, e
	}
	var b bool
	e = r.Scan(&b)
	return b, e
}
func (p *PG) Fence(ctx context.Context, source string) (bool, error) {
	r, e := p.pool.QueryRow(ctx, p.access, `SELECT EXISTS(SELECT 1 FROM np_fr1_send_fence WHERE source_digest=$1)`, Digest(source))
	if e != nil {
		return false, e
	}
	var b bool
	e = r.Scan(&b)
	return b, e
}

const intentCols = `i.id,i.source_envelope_id,i.sender_agent_id,i.sender_owner_lc,i.sender_credential_hash,i.bot,i.app,i.tenant,i.domain_epoch,i.recipient_subject,i.recipient_user_lc,i.personal_chat_entity_id,i.request_hmac,i.key_version,i.state,i.attempt_id,i.created_at,i.expires_at,COALESCE(m.feishu_message_id,'')`

type scanner interface{ Scan(...any) error }

func scanIntent(r scanner) (Intent, error) {
	var i Intent
	e := r.Scan(&i.ID, &i.SourceID, &i.SenderAgentID, &i.OwnerLC, &i.SenderCredential, &i.Scope.Bot, &i.Scope.App, &i.Scope.Tenant, &i.Scope.Epoch, &i.Recipient, &i.RecipientUserLC, &i.ChatID, &i.HMAC, &i.KeyVersion, &i.State, &i.AttemptID, &i.CreatedAt, &i.ExpiresAt, &i.MessageID)
	if errors.Is(e, sql.ErrNoRows) {
		e = ErrMissing
	}
	return i, e
}
func sameIntent(a, b Intent) bool {
	return a.SourceID == b.SourceID && a.Scope == b.Scope && a.SenderAgentID == b.SenderAgentID && a.OwnerLC == b.OwnerLC && a.SenderCredential == b.SenderCredential && a.Recipient == b.Recipient && a.RecipientUserLC == b.RecipientUserLC && a.ChatID == b.ChatID && hmac.Equal([]byte(a.HMAC), []byte(b.HMAC)) && a.KeyVersion == b.KeyVersion
}
func (p *PG) Prepare(ctx context.Context, in Intent) (Intent, error) {
	if !in.Scope.Valid() || in.SourceID == "" || in.SenderAgentID == "" || in.OwnerLC == "" || in.SenderCredential == "" || in.Recipient == "" || in.RecipientUserLC != in.OwnerLC || in.ChatID != in.Scope.Bot+":personal:"+in.Recipient || in.HMAC == "" || in.KeyVersion != KeyVersion {
		return Intent{}, ErrDenied
	}
	in.ID = ID()
	in.State = "prepared"
	in.CreatedAt = p.now()
	in.ExpiresAt = in.CreatedAt.Add(24 * time.Hour)
	e := p.pool.InTx(ctx, p.access, nil, func(tx repo.Tx) error {
		// Serialize capacity and duplicate-source decisions, including cleanup races.
		if e := p.observeClockTx(ctx, tx); e != nil {
			return e
		}
		var ever bool
		var count int64
		if e := tx.QueryRow(ctx, `SELECT ever_enabled,fence_count FROM np_fr1_guard_state WHERE id=1 FOR UPDATE`).Scan(&ever, &count); e != nil {
			return e
		}
		if !ever {
			return ErrDenied
		}
		var existing string
		e := tx.QueryRow(ctx, `SELECT intent_id FROM np_fr1_send_fence WHERE source_digest=$1`, Digest(in.SourceID)).Scan(&existing)
		if e == nil {
			old, e := scanIntent(tx.QueryRow(ctx, `SELECT `+intentCols+` FROM np_fr1_outbound_intent i LEFT JOIN np_fr1_sent_map m ON m.intent_id=i.id WHERE i.id=$1`, existing))
			if e != nil {
				return ErrDenied
			}
			if !sameIntent(old, in) {
				return ErrConflict
			}
			in = old
			return nil
		}
		if !errors.Is(e, sql.ErrNoRows) {
			return e
		}
		if count >= p.capacity {
			return ErrCapacity
		}
		_, e = tx.Exec(ctx, `INSERT INTO np_fr1_outbound_intent(id,source_envelope_id,sender_agent_id,sender_owner_lc,bot,app,tenant,domain_epoch,recipient_subject,recipient_user_lc,personal_chat_entity_id,request_hmac,key_version,state,created_at,expires_at,sender_credential_hash) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,'prepared',$14,$15,$16)`, in.ID, in.SourceID, in.SenderAgentID, in.OwnerLC, in.Scope.Bot, in.Scope.App, in.Scope.Tenant, in.Scope.Epoch, in.Recipient, in.RecipientUserLC, in.ChatID, in.HMAC, in.KeyVersion, in.CreatedAt, in.ExpiresAt, in.SenderCredential)
		if e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO np_fr1_send_fence(source_digest,intent_id,state,created_at)VALUES($1,$2,'prepared',$3)`, Digest(in.SourceID), in.ID, in.CreatedAt); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `UPDATE np_fr1_guard_state SET fence_count=fence_count+1 WHERE id=1`)
		return e
	})
	return in, e
}
func (p *PG) Get(ctx context.Context, id string) (Intent, error) {
	r, e := p.pool.QueryRow(ctx, p.access, `SELECT `+intentCols+` FROM np_fr1_outbound_intent i LEFT JOIN np_fr1_sent_map m ON m.intent_id=i.id WHERE i.id=$1`, id)
	if e != nil {
		return Intent{}, e
	}
	return scanIntent(r)
}
func (p *PG) Begin(ctx context.Context, id, attempt string) (Intent, error) {
	var i Intent
	if e := p.observeClock(ctx); e != nil {
		return i, e
	}
	if attempt == "" {
		return i, ErrDenied
	}
	e := p.pool.InTx(ctx, p.access, nil, func(tx repo.Tx) error {
		var e error
		i, e = scanIntent(tx.QueryRow(ctx, `SELECT `+intentCols+` FROM np_fr1_outbound_intent i LEFT JOIN np_fr1_sent_map m ON m.intent_id=i.id WHERE i.id=$1 FOR UPDATE OF i`, id))
		if e != nil {
			return e
		}
		if i.State != "prepared" || !p.now().Before(i.ExpiresAt) {
			return ErrUnknown
		}
		if e = authorizeTx(ctx, tx, i.SenderAgentID, i.OwnerLC, i.SenderCredential); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE np_fr1_outbound_intent SET state='sending',attempt_id=$2,admitted_at=$3,deadline=$4 WHERE id=$1`, id, attempt, p.now(), p.now().Add(10*time.Second)); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `UPDATE np_fr1_send_fence SET state='spent' WHERE intent_id=$1`, id)
		i.State = "sending"
		i.AttemptID = attempt
		return e
	})
	return i, e
}
func (p *PG) Complete(ctx context.Context, id, attempt, messageID string) error {
	if messageID == "" || attempt == "" {
		return ErrDenied
	}
	return p.pool.InTx(ctx, p.access, nil, func(tx repo.Tx) error {
		i, e := scanIntent(tx.QueryRow(ctx, `SELECT `+intentCols+` FROM np_fr1_outbound_intent i LEFT JOIN np_fr1_sent_map m ON m.intent_id=i.id WHERE i.id=$1 FOR UPDATE OF i`, id))
		if e != nil {
			return e
		}
		if i.AttemptID != attempt {
			return ErrDenied
		}
		if i.State == "sent" {
			if i.MessageID != messageID {
				return ErrConflict
			}
			return nil
		}
		if i.State != "sending" && i.State != "unknown" {
			return ErrDenied
		}
		if !p.now().Before(i.ExpiresAt) {
			return ErrDenied
		}
		now := p.now()
		expiry := now.Add(Retention)
		if _, e = tx.Exec(ctx, `INSERT INTO np_fr1_sent_map(intent_id,bot,app,tenant,domain_epoch,feishu_message_id,sent_at,expires_at)VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, id, i.Scope.Bot, i.Scope.App, i.Scope.Tenant, i.Scope.Epoch, messageID, now, expiry); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE np_fr1_outbound_intent SET state='sent',expires_at=$2 WHERE id=$1`, id, expiry); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `UPDATE np_fr1_send_fence SET state='sent' WHERE intent_id=$1`, id)
		return e
	})
}
func (p *PG) Unknown(ctx context.Context, id, attempt string) error {
	return p.pool.InTx(ctx, p.access, nil, func(tx repo.Tx) error {
		r, e := tx.Exec(ctx, `UPDATE np_fr1_outbound_intent SET state='unknown' WHERE id=$1 AND attempt_id=$2 AND state IN('sending','unknown')`, id, attempt)
		if e = changed(r, e); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `UPDATE np_fr1_send_fence SET state='unknown' WHERE intent_id=$1`, id)
		return e
	})
}
func (p *PG) Lookup(ctx context.Context, s Scope, parent string) (Intent, error) {
	if !s.Valid() || parent == "" {
		return Intent{}, ErrDenied
	}
	r, e := p.pool.QueryRow(ctx, p.access, `SELECT `+intentCols+` FROM np_fr1_outbound_intent i JOIN np_fr1_sent_map m ON m.intent_id=i.id WHERE m.bot=$1 AND m.app=$2 AND m.tenant=$3 AND m.domain_epoch=$4 AND m.feishu_message_id=$5 AND i.state='sent' AND m.expires_at>$6`, s.Bot, s.App, s.Tenant, s.Epoch, parent, p.now())
	if e != nil {
		return Intent{}, e
	}
	return scanIntent(r)
}

const operationCols = `operation_id,bot,app,tenant,inbound_message_id,domain_epoch,mapped_intent_id,principal_lc,target_agent_id,request_hmac,decision,state,delivery_id,created_at,expires_at`

func scanOperation(r scanner) (Operation, error) {
	var o Operation
	e := r.Scan(&o.ID, &o.Scope.Bot, &o.Scope.App, &o.Scope.Tenant, &o.InboundID, &o.Scope.Epoch, &o.IntentID, &o.PrincipalLC, &o.TargetAgentID, &o.HMAC, &o.Decision, &o.State, &o.DeliveryID, &o.CreatedAt, &o.ExpiresAt)
	if errors.Is(e, sql.ErrNoRows) {
		e = ErrMissing
	}
	return o, e
}
func (p *PG) Decide(ctx context.Context, o Operation) (Operation, error) {
	if !o.Scope.Valid() || o.PrincipalLC == "" || o.InboundID == "" || o.HMAC == "" || !o.ValidTime(p.now()) {
		return o, ErrDenied
	}
	if o.Decision != "hit" && o.Decision != "miss" && o.Decision != "deny" {
		return o, ErrDenied
	}
	o.ID = Digest(o.Scope.Bot + "\x00" + o.Scope.App + "\x00" + o.Scope.Tenant + "\x00" + o.InboundID)
	o.State = "pending"
	o.ExpiresAt = o.CreatedAt.Add(Retention)
	e := p.pool.InTx(ctx, p.access, nil, func(tx repo.Tx) error {
		if e := p.observeClockTx(ctx, tx); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, `INSERT INTO np_fr1_reply_operation(`+operationCols+`)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)ON CONFLICT(bot,app,tenant,inbound_message_id)DO NOTHING`, o.ID, o.Scope.Bot, o.Scope.App, o.Scope.Tenant, o.InboundID, o.Scope.Epoch, o.IntentID, o.PrincipalLC, o.TargetAgentID, o.HMAC, o.Decision, o.State, o.DeliveryID, o.CreatedAt, o.ExpiresAt)
		if e != nil {
			return e
		}
		old, e := scanOperation(tx.QueryRow(ctx, `SELECT `+operationCols+` FROM np_fr1_reply_operation WHERE operation_id=$1 FOR UPDATE`, o.ID))
		if e != nil {
			return e
		}
		if !old.EqualRequest(o) {
			return ErrConflict
		}
		o = old
		return nil
	})
	return o, e
}
func (p *PG) GetOperation(ctx context.Context, id string) (Operation, error) {
	r, e := p.pool.QueryRow(ctx, p.access, `SELECT `+operationCols+` FROM np_fr1_reply_operation WHERE operation_id=$1`, id)
	if e != nil {
		return Operation{}, e
	}
	return scanOperation(r)
}
func (p *PG) Accept(ctx context.Context, id, delivery string) error {
	if delivery == "" {
		return ErrDenied
	}
	r, e := p.pool.Exec(ctx, p.access, `UPDATE np_fr1_reply_operation SET state='accepted',delivery_id=$2 WHERE operation_id=$1 AND decision='hit' AND (state IN('pending','unconfirmed') OR (state='accepted' AND delivery_id=$2))`, id, delivery)
	return changed(r, e)
}

// User then Agent is the global authorization lock order. No network/SQLite work
// is executed while these row locks are held. Call only AFTER connection write gate.
func authorizeTx(ctx context.Context, tx repo.Tx, id, owner, credential string) error {
	var state string
	if e := tx.QueryRow(ctx, `SELECT state FROM np_user WHERE user_id_lc=$1 FOR SHARE`, owner).Scan(&state); e != nil {
		return e
	}
	if state != "active" {
		return ErrDenied
	}
	var gotOwner, hash string
	if e := tx.QueryRow(ctx, `SELECT owner_lc,state,COALESCE(credential_hash,'') FROM np_agent WHERE id=$1 FOR SHARE`, id).Scan(&gotOwner, &state, &hash); e != nil {
		return e
	}
	if gotOwner != owner || state != "active" || hash == "" || (credential != "" && hash != credential) {
		return ErrDenied
	}
	return nil
}
func (p *PG) Authorize(ctx context.Context, id, owner, credential string) error {
	if e := p.observeClock(ctx); e != nil {
		return e
	}
	return p.pool.InTx(ctx, p.access, nil, func(tx repo.Tx) error { return authorizeTx(ctx, tx, id, owner, credential) })
}

// Cleanup never touches fences or the irreversible enable evidence. Expired
// SQLite references remain guarded: a missing authority is denial, not legacy.
func (p *PG) Cleanup(ctx context.Context, now time.Time, limit int) error {
	if limit < 1 || limit > 200 {
		return ErrDenied
	}
	return p.pool.InTx(ctx, p.access, nil, func(tx repo.Tx) error {
		if e := p.observeClockTx(ctx, tx); e != nil {
			return e
		}

		remaining := limit
		result, e := tx.Exec(ctx, `DELETE FROM np_fr1_reply_operation WHERE operation_id IN(SELECT operation_id FROM np_fr1_reply_operation WHERE expires_at<=$1 ORDER BY expires_at,operation_id LIMIT $2)`, now, remaining)
		if e != nil {
			return e
		}
		n, e := result.RowsAffected()
		if e != nil {
			return e
		}
		remaining -= int(n)
		result, e = tx.Exec(ctx, `DELETE FROM np_fr1_sent_map WHERE intent_id IN(SELECT intent_id FROM np_fr1_sent_map WHERE expires_at<=$1 ORDER BY expires_at,intent_id LIMIT $2)`, now, remaining)
		if e != nil {
			return e
		}
		n, e = result.RowsAffected()
		if e != nil {
			return e
		}
		remaining -= int(n)
		_, e = tx.Exec(ctx, `DELETE FROM np_fr1_outbound_intent WHERE id IN(SELECT i.id FROM np_fr1_outbound_intent i WHERE expires_at<=$1 AND NOT EXISTS(SELECT 1 FROM np_fr1_sent_map m WHERE m.intent_id=i.id) ORDER BY expires_at,id LIMIT $2)`, now, remaining)
		return e
	})
}
