package extseat

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/extshared"
	"github.com/zhangzongchu2019/dingwei/internal/identity"
	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

// Service 不拥有数据库生命周期；调用方装配已迁移的身份 PG 与 D 路消费者。
type Service struct {
	// OnBackgroundError 由装配提供；不得记录Bearer或正文。
	OnBackgroundError        func(error)
	OnFeishuCopyEnqueueError func(error)
	// Resource 是本地令牌唯一受保护资源标识，与协议层的metadata保持一致。
	Resource       string
	Pool           *repo.Pool
	Access         repo.AccessCtx
	Identity       *identity.Service
	Groups         Groups
	Helpers        Helpers
	FeishuCopies   FeishuCopyQueue
	Now            func() time.Time
	TenantKey      string
	Rand           io.Reader
	QueueLimit     int
	ExternalGroups bool // 仅控制新开户/新入组；已存关系在回退时保留
	// ConsentGuard is the LIVE-TARGETS final read-only policy gate in this same transaction.
	ConsentGuard func(context.Context, repo.Tx, extshared.Principal, string) error
	// PolicyRecheck 由装配注入只读签发策略复核（LIVE-TARGETS 0117 名单钩子）；nil 时跳过。
	// 位于复用/新建决策与令牌写入之后、事务提交之前；失败整体回滚（含 cap 淘汰）。
	PolicyRecheck func(ctx context.Context, tx repo.Tx, seat Seat, targetAgentID string) error
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}
func (s *Service) random(n int) (string, error) {
	b := make([]byte, n)
	r := s.Rand
	if r == nil {
		r = rand.Reader
	}
	_, e := io.ReadFull(r, b)
	return hex.EncodeToString(b), e
}
func (s *Service) tx(ctx context.Context, fn func(repo.Tx) error) error {
	if s.Pool == nil || s.Identity == nil || s.Groups == nil {
		return extshared.ErrNotPermitted
	}
	return s.Pool.InTx(ctx, s.Access, nil, fn)
}
func (s *Service) limit() int {
	if s.QueueLimit > 0 {
		return s.QueueLimit
	}
	return 1000
}
func digest(v any) string { b, _ := json.Marshal(v); return identity.HashSecret(string(b)) }
func validPrincipal(p extshared.Principal) bool {
	return p.Provider == "feishu" && p.TenantKey != "" && p.Issuer != "" && p.Subject != "" && p.DisplayName != "" &&
		!strings.ContainsAny(p.Provider+p.TenantKey+p.Issuer+p.Subject, "|\x00")
}

// IssueToken 只供已验证飞书/OAuth交换内部调用，不是可公开任意签发端点。
func (s *Service) IssueToken(ctx context.Context, p extshared.Principal, short, target string) (string, Seat, string, error) {
	return s.issueToken(ctx, p, short, target, false, "")
}

// IssueTokenWithClient 携带网关已验证的 OAuth client_id（仅审计 detail，不作安全边界、不去重键）。
func (s *Service) IssueTokenWithClient(ctx context.Context, p extshared.Principal, short, target, clientID string) (string, Seat, string, error) {
	return s.issueToken(ctx, p, short, target, false, clientID)
}

func (s *Service) IssueTokenWithoutPair(ctx context.Context, p extshared.Principal, short string) (string, Seat, string, error) {
	return s.IssueTokenWithoutPairWithClient(ctx, p, short, "")
}

func (s *Service) IssueTokenWithoutPairWithClient(ctx context.Context, p extshared.Principal, short, clientID string) (string, Seat, string, error) {
	if !s.ExternalGroups {
		return "", Seat{}, "", extshared.ErrNotPermitted
	}
	return s.issueToken(ctx, p, short, "", true, clientID)
}

func (s *Service) issueToken(ctx context.Context, p extshared.Principal, short, target string, unpaired bool, clientID string) (string, Seat, string, error) {
	var seat Seat
	if s.Identity == nil || s.Groups == nil {
		return "", seat, "", extshared.ErrNotPermitted
	}
	if s.Resource == "" {
		return "", seat, "", extshared.ErrNotPermitted
	}
	if err := (extshared.SameTenantAdmission{}).Check(ctx, p, s.TenantKey); err != nil {
		s.auditTenantDeny(ctx, p)
		return "", seat, "", extshared.ErrTenantRejected
	}
	var nameErr error
	p.DisplayName, nameErr = extshared.NormalizeExternalDisplayName(p.DisplayName)
	if nameErr != nil {
		return "", seat, "", extshared.ErrNotPermitted
	}
	if !validPrincipal(p) || !extshared.ValidShortName(short) {
		return "", seat, "", extshared.ErrNotPermitted
	}
	var ag *identity.Agent
	if !unpaired {
		resolved, u, err := s.Identity.ResolveFullName(ctx, target)
		if errors.Is(err, identity.ErrNotFound) {
			return "", seat, "", errors.Join(extshared.ErrTargetNotInAG, extshared.ErrTargetMissing)
		}
		if err != nil || resolved.State != identity.AgentActive || u.State != identity.UserActive || resolved.Origin == identity.OriginExternal {
			return "", seat, "", extshared.ErrTargetNotInAG
		}
		ag = resolved
	}
	id, e := s.random(16)
	if e != nil {
		return "", seat, "", e
	}
	tid, e := s.random(16)
	if e != nil {
		return "", seat, "", e
	}
	secret, e := s.random(32)
	if e != nil {
		return "", seat, "", e
	}
	raw := tid + "." + secret
	now := s.now()
	ph := digest([]string{p.Provider, p.TenantKey, p.Issuer, p.Subject})
	e = s.tx(ctx, func(tx repo.Tx) error {
		// 串行同主体首次开户；不按显示名或union_id跨域合并。
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, ph); e != nil {
			return e
		}
		now = s.now() // F2：主体 advisory 锁等待可能跨 AG 到期，锁后重采样判定钟。
		var owner string
		e := tx.QueryRow(ctx, `SELECT owner_lc FROM np_external_principal WHERE id=$1`, ph).Scan(&owner)
		if errors.Is(e, sql.ErrNoRows) {
			e = tx.QueryRow(ctx, `SELECT i.user_id_lc FROM np_identity i JOIN np_user u ON u.user_id_lc=i.user_id_lc WHERE i.provider=$1 AND i.issuer=$2 AND i.subject=$3 AND u.state='active'`, p.Provider, p.Issuer, p.Subject).Scan(&owner)
			if errors.Is(e, sql.ErrNoRows) {
				owner = "ex" + ph[:24]
				shortOwner := "ex" + ph[:14]
				if _, e = tx.Exec(ctx, `INSERT INTO np_user(user_id,user_id_lc,short_name,short_name_lc,display_name,type,state,password_hash,must_change_password,created_at) VALUES($1,$1,$2,$2,$3,'member','active','',false,$4)`, owner, shortOwner, p.DisplayName, now); e != nil {
					return e
				}
				if _, e = tx.Exec(ctx, `INSERT INTO np_identity(provider,issuer,subject,user_id_lc) VALUES($1,$2,$3,$4)`, p.Provider, p.Issuer, p.Subject, owner); e != nil {
					return e
				}
			} else if e != nil {
				return e
			}
			_, e = tx.Exec(ctx, `INSERT INTO np_external_principal(id,provider,tenant_key,issuer,subject,union_id,display_name,owner_lc,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, ph, p.Provider, p.TenantKey, p.Issuer, p.Subject, p.UnionID, p.DisplayName, owner, now)
			if e != nil {
				return e
			}
		} else if e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE np_external_principal SET display_name=$2 WHERE id=$1`, ph, p.DisplayName); e != nil {
			return e
		}
		seat = Seat{ID: "ex_" + id, AgentID: "ex_" + id, OwnerLC: owner, Principal: p, TokenID: tid, AuthGeneration: 1, ExpiresAt: now.Add(extshared.TokenTTL)}
		if unpaired {
			cand, found, err := s.unpairedReuseCandidate(ctx, tx, ph)
			if err != nil {
				return err
			}
			if found {
				seat.ID, seat.AgentID, seat.Name, seat.FullName, seat.AuthGeneration = cand.agentID, cand.agentID, cand.name, cand.name+"."+cand.ownerShort, cand.authGeneration
				now = s.now() // F4：候选席位行锁已取得；锁后重采样判定钟再签发新枚。
				next, err := s.applyReuseTokenPolicy(ctx, tx, owner, seat.AgentID, cand.authGeneration, tid, raw, now, clientID)
				if err != nil {
					return err
				}
				seat.AuthGeneration = next
				if err := s.audit(ctx, tx, owner, "extseat.reauthenticated", seat.ID, now); err != nil {
					return err
				}
				return s.policyRecheck(ctx, tx, seat, "")
			}
		} else {
			cand, found, err := s.pairedReuseCandidate(ctx, tx, ph, ag.ID, now)
			if err != nil {
				return err
			}
			if found {
				seat.ID, seat.AgentID, seat.Name, seat.FullName, seat.AuthGeneration = cand.agentID, cand.agentID, cand.name, cand.name+"."+cand.ownerShort, cand.authGeneration
				seat.Group, seat.Generation = cand.group, cand.generation
				now = s.now() // F4：候选行锁（含 AG）已取得；锁后重采样判定钟再签发新枚。
				next, err := s.applyReuseTokenPolicy(ctx, tx, owner, seat.AgentID, cand.authGeneration, tid, raw, now, clientID)
				if err != nil {
					return err
				}
				seat.AuthGeneration = next
				if err := s.audit(ctx, tx, owner, "extseat.dedup_reused", seat.ID, now); err != nil {
					return err
				}
				return s.policyRecheck(ctx, tx, seat, ag.ID)
			}
		}
		calls := 0
		create := func(g Group) error {
			calls++
			if calls != 1 || (!unpaired && (g.Generation < 1 || g.Target.ID != ag.ID)) {
				return extshared.ErrNotPermitted
			}
			name, e := extshared.AgentName(short, g.Code)
			if unpaired {
				name, e = extshared.UnpairedAgentName(short, seat.AgentID)
			}
			if e != nil {
				return e
			}
			seat.Name = name
			seat.Group = g.Code
			seat.Generation = g.Generation
			var ownerShort string
			if e = tx.QueryRow(ctx, `SELECT short_name FROM np_user WHERE user_id_lc=$1 AND state='active' FOR UPDATE`, owner).Scan(&ownerShort); e != nil {
				return e
			}
			now = s.now() // F4：属主行锁已取得；锁后重采样判定钟并重算新枚有效期起点。
			seat.ExpiresAt = now.Add(extshared.TokenTTL)
			seat.FullName = name + "." + ownerShort
			if _, e = tx.Exec(ctx, `INSERT INTO np_agent(id,owner_lc,name,name_lc,group_code,origin,state,created_at,display_name) VALUES($1,$2,$3,$4,$5,'external','active',$6,$7)`, seat.AgentID, owner, name, strings.ToLower(name), string(g.Code), now, p.DisplayName); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, `INSERT INTO np_extseat(agent_id,principal_id,short_name,ag_code,ag_generation,created_at,routing_enabled) VALUES($1,$2,$3,$4,$5,$6,$7)`, seat.AgentID, ph, short, optionalAG(g.Code), optionalGeneration(g.Generation), now, s.ExternalGroups || unpaired); e != nil {
				return e
			}
			_, e = tx.Exec(ctx, `INSERT INTO np_extseat_token(id,token_hash,seat_id,auth_generation,created_at,last_auth_at,expires_at,audience,scopes) VALUES($1,$2,$3,1,$4,$4,$5,$6,$7)`, tid, identity.HashSecret(raw), seat.AgentID, now, seat.ExpiresAt, s.Resource, extshared.ScopeString())
			return e
		}
		var g Group
		if unpaired {
			e = create(g)
		} else {
			g, e = s.Groups.CreateTempGroup(ctx, tx, CreateGroupRequest{Principal: p, ExternalAgentID: seat.AgentID, OwnerLC: owner, Target: *ag, At: now, CreateExternal: create})
		}
		if e != nil {
			return e
		}
		if calls != 1 || seat.Group != g.Code || seat.Generation != g.Generation {
			return extshared.ErrNotPermitted
		}
		if e := s.audit(ctx, tx, owner, "extseat.issued", seat.ID, now); e != nil {
			return e
		}
		if e := s.auditTokenDetail(ctx, tx, owner, "extseat.token_issued", seat.ID, now, tid, clientID, 1); e != nil {
			return e
		}
		targetID := ""
		if ag != nil {
			targetID = ag.ID
		}
		return s.policyRecheck(ctx, tx, seat, targetID)
	})
	if e != nil {
		return "", Seat{}, "", e
	}
	seat.proof = identity.HashSecret(raw)
	return raw, seat, string(seat.Group), nil
}

// load 锁定令牌、席位、Agent与属主；吊销检查在续期前，所有业务入口复用。
func (s *Service) load(ctx context.Context, tx repo.Tx, tokenID, proof string, now time.Time, locking ...bool) (Seat, error) {
	lock := " FOR UPDATE OF t,s,a,u"
	if len(locking) > 0 && !locking[0] {
		lock = ""
	}
	var a Seat
	var hash, astate, ustate, audience, scopes string
	var tr, sr sql.NullTime
	var last time.Time
	var seen sql.NullTime
	e := tx.QueryRow(ctx, `SELECT t.id,t.token_hash,t.expires_at,t.last_auth_at,s.last_seen_at,t.revoked_at,s.revoked_at,s.agent_id,s.auth_generation,t.auth_generation,COALESCE(s.ag_code,''),COALESCE(s.ag_generation,0),s.routing_enabled,a.name,a.owner_lc,a.state,u.short_name,u.state,p.provider,p.tenant_key,p.issuer,p.subject,p.union_id,p.display_name,t.audience,t.scopes FROM np_extseat_token t JOIN np_extseat s ON s.agent_id=t.seat_id JOIN np_agent a ON a.id=s.agent_id JOIN np_user u ON u.user_id_lc=a.owner_lc JOIN np_external_principal p ON p.id=s.principal_id WHERE t.id=$1`+lock, tokenID).Scan(&a.TokenID, &hash, &a.ExpiresAt, &last, &seen, &tr, &sr, &a.AgentID, &a.AuthGeneration, &a.tokenGeneration, &a.Group, &a.Generation, &a.routingIdentity, &a.Name, &a.OwnerLC, &astate, &a.ownerShort, &ustate, &a.Principal.Provider, &a.Principal.TenantKey, &a.Principal.Issuer, &a.Principal.Subject, &a.Principal.UnionID, &a.Principal.DisplayName, &audience, &scopes)
	if errors.Is(e, sql.ErrNoRows) {
		return a, extshared.ErrUnauthenticated
	}
	if e != nil {
		return a, e
	}
	now = s.now() // 锁等待结束后采样，不能用请求排队前的时刻复活已过期令牌。
	a.checkedAt = now
	if subtle.ConstantTimeCompare([]byte(hash), []byte(proof)) != 1 {
		return a, extshared.ErrUnauthenticated
	}
	if tr.Valid || sr.Valid || astate != "active" || ustate != "active" || a.AuthGeneration != a.tokenGeneration {
		return a, extshared.ErrTokenRevoked
	}
	if !now.Before(a.ExpiresAt) {
		return a, extshared.ErrTokenExpired
	}
	if now.Before(last) || (seen.Valid && now.Before(seen.Time)) {
		return a, extshared.ErrNotPermitted
	}
	if s.Resource == "" || audience != s.Resource || scopes != extshared.ScopeString() {
		return a, extshared.ErrNotPermitted
	}
	if err := (extshared.SameTenantAdmission{}).Check(ctx, a.Principal, s.TenantKey); err != nil {
		return a, extshared.ErrTenantRejected
	}
	a.ID = a.AgentID
	a.FullName = a.Name + "." + a.ownerShort
	a.proof = proof
	return a, nil
}
func (s *Service) authTx(ctx context.Context, tx repo.Tx, a Seat, now time.Time) (Seat, Group, error) {
	fresh, e := s.load(ctx, tx, a.TokenID, a.proof, now)
	if e != nil {
		return fresh, Group{}, e
	}
	if a.AgentID != fresh.AgentID || a.Generation != fresh.Generation || a.AuthGeneration != fresh.AuthGeneration {
		return fresh, Group{}, extshared.ErrUnauthenticated
	}
	if fresh.Group == "" {
		return fresh, Group{}, extshared.ErrNotPermitted
	}
	g, e := s.Groups.RecheckGroup(ctx, tx, fresh, fresh.checkedAt)
	if e != nil {
		return fresh, g, e
	}
	if e = s.checkLegacyGrant(ctx, tx, fresh, g, false); e != nil {
		return fresh, g, e
	}
	fresh.checkedAt, e = s.current(fresh, g)
	return fresh, g, e
}
func (s *Service) Authenticate(ctx context.Context, bearer string) (Seat, error) {
	var a Seat
	id, secret, ok := strings.Cut(bearer, ".")
	if !ok || len(id) != 32 || len(secret) != 64 {
		return a, extshared.ErrUnauthenticated
	}
	now := s.now()
	e := s.tx(ctx, func(tx repo.Tx) error {
		var e error
		a, e = s.load(ctx, tx, id, identity.HashSecret(bearer), now)
		if e != nil {
			return e
		}
		upgraded, e := s.hasOrdinaryTx(ctx, tx, a.AgentID)
		if e != nil {
			return e
		}
		var renewalGroup Group
		if a.Group != "" {
			g, err := s.Groups.RecheckGroup(ctx, tx, a, a.checkedAt)
			if err != nil {
				// An upgraded identity may still use ordinary grants after its old AG expires.
				// Preserve that identity boundary; never renew the invalid AG.
				if (!upgraded && !a.routingIdentity) || (!errors.Is(err, extshared.ErrGroupDissolved) && !errors.Is(err, extshared.ErrTargetNotInAG) && !errors.Is(err, extshared.ErrNotPermitted)) {
					return err
				}
			} else {
				if _, err = s.current(a, g); err != nil {
					return err
				}
				renewalGroup = g
			}
		}
		now = s.now() // Re-sample after every possible lock wait, including throttled requests.
		if now.Before(a.checkedAt) {
			return extshared.ErrNotPermitted
		}
		if !now.Before(a.ExpiresAt) {
			return extshared.ErrTokenExpired
		}
		if renewalGroup.Code != "" {
			if e = s.Groups.RenewGroup(ctx, tx, renewalGroup, now); e != nil {
				return e
			}
		}
		// A row lock above serializes concurrent polls; no renewal UPDATE in this window (existing row locks remain).
		// Comparing the stored horizon also upgrades still-live 14-day legacy tokens immediately.
		if a.ExpiresAt.After(now.Add(extshared.TokenTTL - extshared.RenewalWriteInterval)) {
			return nil
		}

		expiry := now.Add(extshared.TokenTTL)
		r, e := tx.Exec(ctx, `UPDATE np_extseat_token SET expires_at=GREATEST(expires_at,$2),last_auth_at=$3 WHERE id=$1 AND revoked_at IS NULL AND expires_at>$3 AND last_auth_at<=$3 AND auth_generation=$4`, id, expiry, now, a.AuthGeneration)
		if e != nil {
			return e
		}
		n, e := r.RowsAffected()
		if e != nil {
			return e
		}
		if n != 1 {
			return extshared.ErrTokenRevoked
		}
		if expiry.After(a.ExpiresAt) {
			a.ExpiresAt = expiry
		}
		return nil
	})
	if e != nil {
		return Seat{}, e
	}
	return a, nil
}
func (s *Service) Recheck(ctx context.Context, a Seat) error {
	return s.tx(ctx, func(tx repo.Tx) error { _, _, e := s.authTx(ctx, tx, a, s.now()); return e })
}
func (s *Service) seen(ctx context.Context, tx repo.Tx, a Seat, now time.Time) error {
	_, e := tx.Exec(ctx, `UPDATE np_extseat SET last_seen_at=$2 WHERE agent_id=$1 AND (last_seen_at IS NULL OR last_seen_at<=$2)`, a.AgentID, now)
	return e
}
func (s *Service) Revoke(ctx context.Context, seatID string) error {
	now := s.now()
	return s.tx(ctx, func(tx repo.Tx) error {
		if _, e := tx.Exec(ctx, `UPDATE np_extseat_token SET revoked_at=$2 WHERE seat_id=$1 AND revoked_at IS NULL`, seatID, now); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, `UPDATE np_extseat SET revoked_at=$2,auth_generation=auth_generation+1 WHERE agent_id=$1 AND revoked_at IS NULL`, seatID, now); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, `UPDATE np_agent SET state='revoked',revoked_at=$2 WHERE id=$1 AND origin='external'`, seatID, now)
		if e != nil {
			return e
		}
		return s.audit(ctx, tx, seatID, "extseat.revoked", seatID, now)
	})
}

// TouchGroup 只供受理/首次ACK在其原子事务中调用，不是公开通讯工具。
func (s *Service) TouchGroup(ctx context.Context, tx repo.Tx, g Group, event string, kind extshared.GroupUseKind, at time.Time) error {
	if event == "" || (kind != extshared.UseAcceptedSend && kind != extshared.UseFirstReceivedAck) {
		return extshared.ErrNotPermitted
	}
	return s.Groups.TouchGroup(ctx, tx, g, event, kind, at)
}

// audit只记稳定ID与动作；不记Bearer/hash、消息正文或飞书原始响应。
func (s *Service) audit(ctx context.Context, tx repo.Tx, actor, action, target string, at time.Time) error {
	_, e := tx.Exec(ctx, `INSERT INTO audit_log(actor,action,target,after_json,ts) VALUES($1,$2,$3,'{}',$4)`, actor, action, target, at)
	return e
}

// auditTokenDetail 记令牌签发审计：detail 含令牌 ID、client_id 与代际，不记 bearer。
func (s *Service) auditTokenDetail(ctx context.Context, tx repo.Tx, actor, action, target string, at time.Time, tokenID, clientID string, generation int64) error {
	detail, _ := json.Marshal(map[string]string{"token_id": tokenID, "client_id": clientID, "auth_generation": strconv.FormatInt(generation, 10)})
	_, e := tx.Exec(ctx, `INSERT INTO audit_log(actor,action,target,after_json,ts) VALUES($1,$2,$3,$4,$5)`, actor, action, target, string(detail), at)
	return e
}

// policyRecheck 只读策略复核钩子（LIVE-TARGETS 0117）；nil 跳过。失败整体回滚。
func (s *Service) policyRecheck(ctx context.Context, tx repo.Tx, seat Seat, targetAgentID string) error {
	if s.PolicyRecheck != nil {
		if err := s.PolicyRecheck(ctx, tx, seat, targetAgentID); err != nil {
			return err
		}
	}
	return s.finishConsent(ctx, tx, seat.Principal, targetAgentID)
}

func (s *Service) finishConsent(ctx context.Context, tx repo.Tx, p extshared.Principal, targetID string) error {
	if s.ConsentGuard == nil {
		return nil
	}
	return s.ConsentGuard(ctx, tx, p, targetID)
}

type reuseCandidate struct {
	agentID, name, ownerShort string
	authGeneration            int64
	group                     extshared.AGCode
	generation                int64
	routingEnabled            bool
	dissolved                 sql.NullTime
	groupExpires              time.Time
	groupGeneration           int64
}

// unpairedReuseCandidate 无配对复用键＝ph（不含短名）；确定性排序取首，落选不动。
func (s *Service) unpairedReuseCandidate(ctx context.Context, tx repo.Tx, ph string) (reuseCandidate, bool, error) {
	var c reuseCandidate
	e := tx.QueryRow(ctx, `SELECT s.agent_id,a.name,u.short_name,s.auth_generation FROM np_extseat s JOIN np_agent a ON a.id=s.agent_id JOIN np_user u ON u.user_id_lc=a.owner_lc WHERE s.principal_id=$1 AND s.ag_code IS NULL AND s.revoked_at IS NULL AND a.state='active' AND u.state='active' ORDER BY s.last_seen_at DESC NULLS LAST, s.created_at DESC, s.agent_id DESC LIMIT 1 FOR UPDATE OF s,a,u`, ph).Scan(&c.agentID, &c.name, &c.ownerShort, &c.authGeneration)
	if errors.Is(e, sql.ErrNoRows) {
		return c, false, nil
	}
	if e != nil {
		return c, false, e
	}
	return c, true, nil
}

// pairedReuseCandidate 配对复用键＝（ph，目标稳定 ID）；Reusable＝活配对或普通组路由。
func (s *Service) pairedReuseCandidate(ctx context.Context, tx repo.Tx, ph, targetID string, now time.Time) (reuseCandidate, bool, error) {
	var present bool
	if e := tx.QueryRow(ctx, `SELECT to_regclass('np_temp_group') IS NOT NULL`).Scan(&present); e != nil {
		return reuseCandidate{}, false, e
	}
	if !present {
		return reuseCandidate{}, false, nil
	}
	rows, e := tx.Query(ctx, `SELECT s.agent_id,a.name,u.short_name,s.auth_generation,COALESCE(s.ag_code,''),COALESCE(s.ag_generation,0),s.routing_enabled,g.dissolved_at,g.expires_at,g.generation FROM np_extseat s JOIN np_agent a ON a.id=s.agent_id JOIN np_user u ON u.user_id_lc=a.owner_lc JOIN np_temp_group g ON g.code=s.ag_code WHERE s.principal_id=$1 AND s.ag_code IS NOT NULL AND g.target_agent_id=$2 AND s.revoked_at IS NULL AND a.state='active' AND u.state='active' ORDER BY s.last_seen_at DESC NULLS LAST, s.created_at DESC, s.agent_id DESC FOR UPDATE OF s,a,u`, ph, targetID)
	if e != nil {
		return reuseCandidate{}, false, e
	}
	var candidates []reuseCandidate
	for rows.Next() {
		var c reuseCandidate
		if e := rows.Scan(&c.agentID, &c.name, &c.ownerShort, &c.authGeneration, &c.group, &c.generation, &c.routingEnabled, &c.dissolved, &c.groupExpires, &c.groupGeneration); e != nil {
			rows.Close()
			return reuseCandidate{}, false, e
		}
		candidates = append(candidates, c)
	}
	if e := rows.Err(); e != nil {
		rows.Close()
		return reuseCandidate{}, false, e
	}
	rows.Close()
	now = s.now() // F2：候选 seat 行锁（FOR UPDATE）已取得，等待可能恰跨 AG 到期整点；锁后重采样判定钟，过期即不复用、走新建。
	// F3：席位锁等待期间另一事务可能已提交解散；READ COMMITTED 的 FOR UPDATE 只重取
	// 被锁行（s/a/u），候选 SELECT 起始的 JOIN g 快照不随之刷新。锁后以新语句
	// FOR UPDATE 重读并锁定 AG，用新鲜值重判；锁序 seat→AG（解散/延期/清扫只锁 AG
	// 不触 np_extseat，无环）。AG 行不存在则配对分支不成立，普通组分支另判。
	// 固定锁序：候选 AG 去重后按主键 code 升序逐一加锁，再按候选优先级重判；
	// 候选集合交叉的两个复用事务加锁次序全局一致，不成环。
	codes := make([]string, 0, len(candidates))
	seen := make(map[string]bool, len(candidates))
	for _, c := range candidates {
		if !seen[string(c.group)] {
			seen[string(c.group)] = true
			codes = append(codes, string(c.group))
		}
	}
	sort.Strings(codes)
	states := make(map[string]lockedGroupState, len(codes))
	for _, code := range codes {
		st, e := s.lockedGroupStateTx(ctx, tx, code)
		if e != nil {
			return reuseCandidate{}, false, e
		}
		states[code] = st
	}
	now = s.now() // F4：全部候选 AG 锁已取得；锁等待可能跨到期整点，锁后重采样判定钟再重判复用谓词。
	for _, c := range candidates {
		st := states[string(c.group)]
		if st.found && !st.dissolved.Valid && now.Before(st.expires) && c.generation == st.generation {
			return c, true, nil
		}
		if c.routingEnabled {
			ordinary, e := s.hasOrdinaryTx(ctx, tx, c.agentID)
			if e != nil {
				return reuseCandidate{}, false, e
			}
			if ordinary {
				return c, true, nil
			}
		}
	}
	return reuseCandidate{}, false, nil
}

type lockedGroupState struct {
	dissolved  sql.NullTime
	expires    time.Time
	generation int64
	found      bool
}

// lockedGroupStateTx F3：新语句重读 AG 状态并加行锁（快照新鲜＋与解散写串行）。
// 选 FOR UPDATE 而非 FOR SHARE：复用路径现不写 AG 行，FOR SHARE 亦挡解散；但全部
// AG 写方（解散/延期/清扫）均 FOR UPDATE，统一锁型避免同事务后续若写 AG 时的
// SHARE→UPDATE 升级死锁面；同 ph 签发已被 advisory 锁串行，跨 ph 不共享 AG，
// FOR SHARE 的并发收益在生产形状下为零，取更强且可单序陈述的 FOR UPDATE。
func (s *Service) lockedGroupStateTx(ctx context.Context, tx repo.Tx, code string) (lockedGroupState, error) {
	var st lockedGroupState
	e := tx.QueryRow(ctx, `SELECT dissolved_at,expires_at,generation FROM np_temp_group WHERE code=$1 FOR UPDATE`, code).Scan(&st.dissolved, &st.expires, &st.generation)
	if errors.Is(e, sql.ErrNoRows) {
		return lockedGroupState{}, nil
	}
	if e != nil {
		return lockedGroupState{}, e
	}
	st.found = true
	return st, nil
}

// applyReuseTokenPolicy 三路复用共用单一决策点（甲，业主㊿-补143、组长 2026-11-20T01:2xZ 切甲）：
// 同事务抬代际 auth_generation+1、按新代际插新枚；旧枚经 load 的代际比对即 ErrTokenRevoked，
// 不物理删除、不改写 revoked_at。失败整体回滚（含代际与新枚）。返回新代际供调用方同步 Seat。
// 丙的每席四枚 cap／最旧淘汰随切甲退役（MaxLiveTokensPerSeat 常量移除）；每人四席归 PM05A 另片。
func (s *Service) applyReuseTokenPolicy(ctx context.Context, tx repo.Tx, actor, seatID string, generation int64, tid, raw string, now time.Time, clientID string) (int64, error) {
	next := generation + 1
	if _, e := tx.Exec(ctx, `UPDATE np_extseat SET auth_generation=$2 WHERE agent_id=$1`, seatID, next); e != nil {
		return 0, e
	}
	if _, e := tx.Exec(ctx, `INSERT INTO np_extseat_token(id,token_hash,seat_id,auth_generation,created_at,last_auth_at,expires_at,audience,scopes) VALUES($1,$2,$3,$4,$5,$5,$6,$7,$8)`, tid, identity.HashSecret(raw), seatID, next, now, now.Add(extshared.TokenTTL), s.Resource, extshared.ScopeString()); e != nil {
		return 0, e
	}
	if e := s.auditTokenDetail(ctx, tx, actor, "extseat.token_issued", seatID, now, tid, clientID, next); e != nil {
		return 0, e
	}
	return next, nil
}

// current 在锁/消费者调用之后重取时钟，expiry整点先拒绝，再允许副作用。
func (s *Service) current(a Seat, g Group) (time.Time, error) {
	now := s.now()
	if now.Before(a.checkedAt) {
		return now, extshared.ErrNotPermitted
	}
	if !now.Before(a.ExpiresAt) {
		return now, extshared.ErrTokenExpired
	}
	if g.Code != a.Group || g.Generation != a.Generation || !now.Before(g.ExpiresAt) {
		return now, extshared.ErrGroupDissolved
	}
	return now, nil
}

// auditTenantDeny reuses the identity audit store (the same audit_log as seat
// issuance). No resource lookup, target name, supplied tenant or token is logged.
func (s *Service) auditTenantDeny(ctx context.Context, p extshared.Principal) {
	if s.Identity.Store == nil {
		log.Print("extseat: deny audit store unavailable")
		return
	}
	detail, _ := json.Marshal(map[string]string{"tenant": s.TenantKey, "op": "extseat.issue_token", "decision": "deny"})
	event := identity.AuditEvent{Actor: digest([]string{p.Provider, p.Issuer, p.Subject}), Action: "extseat.issue_denied", Detail: string(detail), At: s.now()}
	if err := s.Identity.Store.AppendAudit(ctx, event); err != nil {
		log.Print("extseat: deny audit write failed")
	}
}

func optionalAG(v extshared.AGCode) any {
	if v == "" {
		return nil
	}
	return string(v)
}
func optionalGeneration(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}
