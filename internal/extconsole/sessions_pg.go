package extconsole

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extseat"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// PG never renews a seat token, group or browser session. Its lock order mirrors
// extseat's token/seat/agent/owner read, then the existing group consumer.
type PG struct {
	Pool      *repo.Pool
	Access    repo.AccessCtx
	Groups    extseat.Groups
	Resource  string
	TenantKey string
	Issuer    string
}

func (p *PG) transaction(ctx context.Context, fn func(context.Context, repo.Tx) error) error {
	if p == nil || p.Pool == nil || p.Resource == "" || p.TenantKey == "" || p.Issuer == "" {
		return ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return p.Pool.InTx(ctx, p.Access, nil, func(tx repo.Tx) error { return fn(ctx, tx) })
}

func (p *PG) principal(ctx context.Context, tx repo.Tx, proof extshared.Principal) (string, error) {
	if proof.Provider != "feishu" || proof.TenantKey != p.TenantKey || proof.Issuer != p.Issuer || proof.Subject == "" {
		return "", ErrDenied
	}
	var id string
	err := tx.QueryRow(ctx, `SELECT id FROM np_external_principal WHERE provider='feishu' AND tenant_key=$1 AND issuer=$2 AND subject=$3`, p.TenantKey, p.Issuer, proof.Subject).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrDenied
	}
	return id, err
}

func (p *PG) live(ctx context.Context, tx repo.Tx, seatID, principalID string, clock func() time.Time) (Snapshot, error) {
	start := clock()
	snapshot := Snapshot{SeatID: seatID, PrincipalID: principalID}
	var tokenExpiry, lastAuth time.Time
	var tokenRevoked, seatRevoked sql.NullTime
	var agentState, ownerState, origin, audience, scopes, group string
	var tokenGeneration int64
	// The principal row is read, not locked: issuance locks it before tokens.
	// Locking it after tokens here would introduce an issuance/login lock cycle.
	err := tx.QueryRow(ctx, `SELECT a.name||'.'||u.short_name,s.auth_generation,COALESCE(s.ag_generation,0),COALESCE(s.ag_code,''),t.auth_generation,t.expires_at,t.last_auth_at,t.revoked_at,s.revoked_at,a.state,u.state,a.origin,t.audience,t.scopes
 FROM np_extseat_token t JOIN np_extseat s ON s.agent_id=t.seat_id
 JOIN np_agent a ON a.id=s.agent_id JOIN np_user u ON u.user_id_lc=a.owner_lc
 JOIN np_external_principal ep ON ep.id=s.principal_id
 WHERE s.agent_id=$1 AND s.principal_id=$2 AND ep.provider='feishu' AND ep.tenant_key=$3 AND ep.issuer=$4
 ORDER BY t.created_at DESC,t.id DESC LIMIT 1 FOR SHARE OF t,s,a,u`, seatID, principalID, p.TenantKey, p.Issuer).Scan(&snapshot.Name, &snapshot.AuthGeneration, &snapshot.AGGeneration, &group, &tokenGeneration, &tokenExpiry, &lastAuth, &tokenRevoked, &seatRevoked, &agentState, &ownerState, &origin, &audience, &scopes)
	if errors.Is(err, sql.ErrNoRows) {
		return Snapshot{}, ErrDenied
	}
	if err != nil {
		return Snapshot{}, err
	}
	now := clock()
	if tokenRevoked.Valid || seatRevoked.Valid || agentState != "active" || ownerState != "active" || origin != "external" || snapshot.AuthGeneration != tokenGeneration || audience != p.Resource || scopes != extshared.ScopeString() || now.Before(start) || now.Before(lastAuth) || !now.Before(tokenExpiry) {
		return Snapshot{}, ErrDenied
	}
	var groupExpiry time.Time
	if group != "" {
		if p.Groups == nil {
			return Snapshot{}, ErrUnavailable
		}
		g, err := p.Groups.RecheckGroup(ctx, tx, extseat.Seat{AgentID: seatID, Group: extshared.AGCode(group), Generation: snapshot.AGGeneration}, now)
		if err != nil || string(g.Code) != group || g.Generation != snapshot.AGGeneration {
			return Snapshot{}, ErrDenied
		}
		groupExpiry = g.ExpiresAt
	} else if snapshot.AGGeneration != 0 {
		return Snapshot{}, ErrDenied
	}
	// Re-sample after the group/target locks as well as the token/seat locks.
	now = clock()
	if now.Before(start) || now.Before(lastAuth) || !now.Before(tokenExpiry) || (!groupExpiry.IsZero() && !now.Before(groupExpiry)) {
		return Snapshot{}, ErrDenied
	}
	snapshot.validUntil = tokenExpiry
	if !groupExpiry.IsZero() && groupExpiry.Before(snapshot.validUntil) {
		snapshot.validUntil = groupExpiry
	}
	snapshot.checkedAt = now
	return snapshot, nil
}

func (p *PG) Seats(ctx context.Context, proof extshared.Principal, clock func() time.Time) ([]Snapshot, error) {
	var result []Snapshot
	err := p.transaction(ctx, func(ctx context.Context, tx repo.Tx) error {
		id, err := p.principal(ctx, tx, proof)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT agent_id FROM np_extseat WHERE principal_id=$1 AND revoked_at IS NULL ORDER BY agent_id`, id)
		if err != nil {
			return err
		}
		var ids []string
		for rows.Next() {
			var value string
			if err = rows.Scan(&value); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, value)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		for _, seatID := range ids {
			snapshot, err := p.live(ctx, tx, seatID, id, clock)
			if errors.Is(err, ErrDenied) {
				continue
			}
			if err != nil {
				return err
			}
			result = append(result, snapshot)
		}
		return nil
	})
	return result, err
}

func (p *PG) Create(ctx context.Context, proof extshared.Principal, seatID, hash string, ttl time.Duration, clock func() time.Time) (Snapshot, error) {
	var snapshot Snapshot
	if ttl <= 0 || ttl > SessionTTL || !validToken(hash) {
		return snapshot, ErrDenied
	}
	err := p.transaction(ctx, func(ctx context.Context, tx repo.Tx) error {
		id, err := p.principal(ctx, tx, proof)
		if err != nil {
			return err
		}
		snapshot, err = p.live(ctx, tx, seatID, id, clock)
		if err != nil {
			return err
		}
		snapshot.SessionHash = hash
		snapshot.CreatedAt = clock()
		snapshot.ExpiresAt = snapshot.CreatedAt.Add(ttl)
		if snapshot.CreatedAt.Before(snapshot.checkedAt) || !snapshot.CreatedAt.Before(snapshot.validUntil) {
			return ErrDenied
		}
		_, err = tx.Exec(ctx, `INSERT INTO np_extconsole_session(session_hash,principal_id,seat_id,auth_generation,ag_generation,created_at,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, hash, id, seatID, snapshot.AuthGeneration, snapshot.AGGeneration, snapshot.CreatedAt, snapshot.ExpiresAt)
		if err != nil {
			return err
		}
		now := clock()
		if now.Before(snapshot.checkedAt) || !now.Before(snapshot.validUntil) {
			return ErrDenied
		}
		return nil
	})
	if err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

func (p *PG) session(ctx context.Context, tx repo.Tx, hash, target, tenant, issuer string, clock func() time.Time, write bool) (Snapshot, error) {
	var snapshot Snapshot
	var revoked sql.NullTime
	if tenant != p.TenantKey || issuer != p.Issuer {
		return snapshot, ErrDenied
	}
	start := clock()
	lock := " FOR SHARE"
	if write {
		lock = " FOR UPDATE"
	}
	err := tx.QueryRow(ctx, `SELECT session_hash,principal_id,seat_id,auth_generation,ag_generation,created_at,expires_at,revoked_at FROM np_extconsole_session WHERE session_hash=$1`+lock, hash).Scan(&snapshot.SessionHash, &snapshot.PrincipalID, &snapshot.SeatID, &snapshot.AuthGeneration, &snapshot.AGGeneration, &snapshot.CreatedAt, &snapshot.ExpiresAt, &revoked)
	if errors.Is(err, sql.ErrNoRows) {
		return Snapshot{}, ErrDenied
	}
	if err != nil {
		return Snapshot{}, err
	}
	now := clock()
	if snapshot.SeatID != target {
		return Snapshot{}, ErrDenied
	} // L03_CROSS_SEAT_NO_BODY_OR_WRITE
	if revoked.Valid || now.Before(start) || now.Before(snapshot.CreatedAt) || !now.Before(snapshot.ExpiresAt) || snapshot.ExpiresAt.Sub(snapshot.CreatedAt) > SessionTTL {
		return Snapshot{}, ErrDenied
	}
	live, err := p.live(ctx, tx, snapshot.SeatID, snapshot.PrincipalID, clock)
	if err != nil {
		return Snapshot{}, err
	}
	if live.AuthGeneration != snapshot.AuthGeneration || live.AGGeneration != snapshot.AGGeneration {
		return Snapshot{}, ErrDenied
	}
	now = clock()
	if now.Before(start) || now.Before(snapshot.CreatedAt) || now.Before(live.checkedAt) || !now.Before(live.validUntil) || !now.Before(snapshot.ExpiresAt) {
		return Snapshot{}, ErrDenied
	}
	snapshot.Name = live.Name
	return snapshot, nil
}

func (p *PG) Resolve(ctx context.Context, hash, target, tenant, issuer string, clock func() time.Time) (Snapshot, error) {
	var snapshot Snapshot
	err := p.transaction(ctx, func(ctx context.Context, tx repo.Tx) error {
		var err error
		snapshot, err = p.session(ctx, tx, hash, target, tenant, issuer, clock, false)
		return err
	})
	if err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

func (p *PG) Revoke(ctx context.Context, hash, target, tenant, issuer string, clock func() time.Time) error {
	return p.transaction(ctx, func(ctx context.Context, tx repo.Tx) error {
		if _, err := p.session(ctx, tx, hash, target, tenant, issuer, clock, true); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE np_extconsole_session SET revoked_at=$2 WHERE session_hash=$1 AND revoked_at IS NULL`, hash, clock())
		return err
	})
}
