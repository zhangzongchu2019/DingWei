package feishuaccount

import (
	"context"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
	"time"
)

type PG struct {
	Pool   *repo.Pool
	Access repo.AccessCtx
}

// Authority recheck is also applied on EVERY read. No union/name join or identity mutation.
const authority = `EXISTS(SELECT 1 FROM np_user u WHERE u.user_id_lc=o.owner_lc AND u.state='active') AND (
(o.source_kind='bot' AND o.authority_ref=o.source_issuer AND EXISTS(SELECT 1 FROM np_identity i WHERE i.provider='feishu' AND i.issuer=o.source_issuer AND i.subject=o.subject AND i.user_id_lc=o.owner_lc)) OR
(o.source_kind='oauth' AND o.source_issuer=o.app_id AND EXISTS(SELECT 1 FROM np_extseat s JOIN np_external_principal p ON p.id=s.principal_id JOIN np_agent a ON a.id=s.agent_id WHERE s.agent_id=o.authority_ref AND s.revoked_at IS NULL AND a.state='active' AND a.owner_lc=o.owner_lc AND p.owner_lc=o.owner_lc AND p.provider='feishu' AND p.issuer=o.app_id AND p.tenant_key=o.tenant_key AND p.subject=o.subject)))`

func (p *PG) Observe(ctx context.Context, in Proof, now time.Time) error {
	if !valid(in) {
		return ErrDenied
	}
	result := "observed"
	err := p.Pool.InTx(ctx, p.Access, nil, func(tx repo.Tx) error {
		var allowed bool
		r := tx.QueryRow(ctx, `WITH o AS (SELECT $1::text source_kind,$2::text source_issuer,$3::text authority_ref,$4::text owner_lc,$5::text app_id,$6::text tenant_key,$7::text subject) SELECT `+authority+` FROM o`, in.Kind, in.Issuer, in.AuthorityRef, in.Owner, in.App, in.Tenant, in.Subject)
		if e := r.Scan(&allowed); e != nil {
			return e
		}
		if !allowed {
			return ErrDenied
		}
		r2, e := tx.Exec(ctx, `INSERT INTO np_feishu_account_observation AS o(source_kind,source_issuer,authority_ref,owner_lc,app_id,tenant_key,subject,domain_epoch,union_id,verified_at,last_seen_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$10)
ON CONFLICT(source_kind,source_issuer,authority_ref,owner_lc,app_id,tenant_key,subject) DO UPDATE SET union_id=CASE WHEN o.union_id='' THEN excluded.union_id ELSE o.union_id END,domain_epoch=excluded.domain_epoch,last_seen_at=GREATEST(o.last_seen_at,excluded.last_seen_at)
WHERE o.union_id='' OR excluded.union_id='' OR o.union_id=excluded.union_id`, in.Kind, in.Issuer, in.AuthorityRef, in.Owner, in.App, in.Tenant, in.Subject, in.Epoch, in.UnionID, now)
		if e != nil {
			return e
		}
		n, e := r2.RowsAffected()
		if e != nil {
			return e
		}
		if n == 0 {
			result = "conflict"
		}
		_, e = tx.Exec(ctx, `INSERT INTO np_feishu_account_audit(owner_lc,source_kind,result_type,observed_at)VALUES($1,$2,$3,$4)`, in.Owner, in.Kind, result, now)
		return e
	})
	if err == nil && result == "conflict" {
		return ErrConflict
	}
	return err
}
func (p *PG) List(ctx context.Context, owner string, now time.Time) ([]Record, error) {
	rows, e := p.Pool.Query(ctx, p.Access, `SELECT source_kind,source_issuer,authority_ref,owner_lc,app_id,tenant_key,subject,domain_epoch,union_id,verified_at,last_seen_at FROM np_feishu_account_observation o WHERE o.owner_lc=$1 AND o.last_seen_at>$2 AND o.last_seen_at<=$3 AND `+authority+` ORDER BY last_seen_at DESC,source_kind,source_issuer,authority_ref LIMIT 200`, owner, now.Add(-Retention), now)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Record{}
	for rows.Next() {
		var r Record
		if e = rows.Scan(&r.Kind, &r.Issuer, &r.AuthorityRef, &r.Owner, &r.App, &r.Tenant, &r.Subject, &r.Epoch, &r.UnionID, &r.VerifiedAt, &r.LastSeen); e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	// Old authentication bindings remain bindings, not fabricated recent observations.
	fallback, e := p.Pool.Query(ctx, p.Access, `SELECT i.issuer,i.subject FROM np_identity i JOIN np_user u ON u.user_id_lc=i.user_id_lc WHERE i.provider='feishu' AND i.user_id_lc=$1 AND u.state='active' AND NOT EXISTS(SELECT 1 FROM np_feishu_account_observation o WHERE o.owner_lc=i.user_id_lc AND o.source_kind='bot' AND o.source_issuer=i.issuer AND o.subject=i.subject AND o.last_seen_at>$2 AND o.last_seen_at<=$3) ORDER BY i.issuer,i.subject LIMIT 200`, owner, now.Add(-Retention), now)
	if e != nil {
		return nil, e
	}
	defer fallback.Close()
	for fallback.Next() {
		r := Record{Proof: Proof{Kind: "bound", Owner: owner}}
		if e = fallback.Scan(&r.Issuer, &r.Subject); e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	return out, fallback.Err()
}
func (p *PG) Cleanup(ctx context.Context, now time.Time, limit int) error {
	if limit < 1 || limit > 200 {
		limit = 200
	}
	return p.Pool.InTx(ctx, p.Access, nil, func(tx repo.Tx) error {
		r, e := tx.Exec(ctx, `DELETE FROM np_feishu_account_observation WHERE ctid IN(SELECT ctid FROM np_feishu_account_observation WHERE last_seen_at<=$1 ORDER BY last_seen_at LIMIT $2)`, now.Add(-Retention), limit)
		if e != nil {
			return e
		}
		n, e := r.RowsAffected()
		if e != nil {
			return e
		}
		limit -= int(n)
		if limit <= 0 {
			return nil
		}
		_, e = tx.Exec(ctx, `DELETE FROM np_feishu_account_audit WHERE id IN(SELECT id FROM np_feishu_account_audit WHERE observed_at<=$1 ORDER BY observed_at LIMIT $2)`, now.Add(-7*24*time.Hour), limit)
		return e
	})
}
