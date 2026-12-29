// Package binding 是设备绑定与主体授权的**读模型**。
//
// 🔴 这不是把发证提前做了：本包不签发任何凭据、不碰任何 token、不连飞书。
// Upsert 只是一个供测试与将来发证侧写入的登记口。
package binding

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/store"
)

// Record 是一条设备绑定。
type Record struct {
	Principal      string
	DeviceID       string
	PublicKey      ed25519.PublicKey
	AuthGeneration int64
	ExpiresAtMS    int64
	Revoked        bool
}

// Fingerprint 是设备公钥的可读摘要（面板与确认页显示给人看的那个值）。
//
// 🔴 指纹是公开值：它能用来认人，MUST NOT 被当作兑换凭据——只凭指纹就能
// 兑换等于把绑定降级成一个口令。
func (r Record) Fingerprint() string {
	sum := sha256.Sum256(r.PublicKey)
	return hex.EncodeToString(sum[:8])
}

// Principal 是一个主体的当前代际与当前授权范围。
type Principal struct {
	Principal      string
	AuthGeneration int64
	GrantedScopes  []string
}

// 查询与校验的可区分错误。拒收原因必须能分辨，不能只回「失败」。
var (
	// ErrNoBinding 是按「主体 + 设备」查不到绑定。
	ErrNoBinding = errors.New("dw05/binding: 设备绑定不存在")
	// ErrNoPrincipal 是主体不在册。
	ErrNoPrincipal = errors.New("dw05/binding: 主体不在册")
	// ErrRevoked 是绑定已撤销。
	ErrRevoked = errors.New("dw05/binding: 设备绑定已撤销")
	// ErrExpired 是绑定已过期。到期边界左闭右开：服务端时刻严格小于
	// expires_at 才有效。
	ErrExpired = errors.New("dw05/binding: 设备绑定已过期")
	// ErrGenerationStale 是绑定代际早于该主体当前代际。
	ErrGenerationStale = errors.New("dw05/binding: 绑定代际早于主体当前代际")
)

// Registry 是绑定读模型。
type Registry struct {
	db *store.DB
}

// NewRegistry 包一个库句柄。
func NewRegistry(db *store.DB) *Registry { return &Registry{db: db} }

// UpsertPrincipal 登记或更新主体的代际与授权范围。
func (g *Registry) UpsertPrincipal(ctx context.Context, p Principal) error {
	scopes := normalizeScopes(p.GrantedScopes)
	_, err := g.db.Exec(ctx, `
        INSERT INTO dw05_principals(principal, auth_generation, granted_scopes)
        VALUES (?, ?, ?)
        ON CONFLICT(principal) DO UPDATE SET
            auth_generation = excluded.auth_generation,
            granted_scopes  = excluded.granted_scopes`,
		p.Principal, p.AuthGeneration, strings.Join(scopes, ","))
	return err
}

// Upsert 登记或更新一条设备绑定。
func (g *Registry) Upsert(ctx context.Context, r Record) error {
	if r.Principal == "" || r.DeviceID == "" {
		return fmt.Errorf("dw05/binding: 主体与设备都不能为空")
	}
	if len(r.PublicKey) != ed25519.PublicKeySize {
		return fmt.Errorf("dw05/binding: 设备公钥长度 %d，应为 %d",
			len(r.PublicKey), ed25519.PublicKeySize)
	}
	revoked := 0
	if r.Revoked {
		revoked = 1
	}
	_, err := g.db.Exec(ctx, `
        INSERT INTO dw05_device_bindings(
            principal, device_id, public_key, auth_generation, expires_at_ms, revoked)
        VALUES (?, ?, ?, ?, ?, ?)
        ON CONFLICT(principal, device_id) DO UPDATE SET
            public_key      = excluded.public_key,
            auth_generation = excluded.auth_generation,
            expires_at_ms   = excluded.expires_at_ms,
            revoked         = excluded.revoked`,
		r.Principal, r.DeviceID, []byte(r.PublicKey),
		r.AuthGeneration, r.ExpiresAtMS, revoked)
	return err
}

// Revoke 撤销一条设备绑定。
//
// 🔴 它只改绑定本身。「撤销之后该设备上的入队记录怎么办」归 ledger：
// 只失效那一台受影响设备的入队记录，再按全体设备重算三段
// （DW05-DL-003-S08）。本包 MUST NOT 替它决定状态。
func (g *Registry) Revoke(ctx context.Context, principal, device string) error {
	res, err := g.db.Exec(ctx,
		`UPDATE dw05_device_bindings SET revoked = 1
         WHERE principal = ? AND device_id = ?`, principal, device)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNoBinding
	}
	return nil
}

// Get 取一条绑定。
func (g *Registry) Get(ctx context.Context, principal, device string) (Record, error) {
	row, err := g.db.QueryRow(ctx, `
        SELECT principal, device_id, public_key, auth_generation, expires_at_ms, revoked
          FROM dw05_device_bindings WHERE principal = ? AND device_id = ?`,
		principal, device)
	if err != nil {
		return Record{}, err
	}
	var (
		rec     Record
		pub     []byte
		revoked int
	)
	if err := row.Scan(&rec.Principal, &rec.DeviceID, &pub,
		&rec.AuthGeneration, &rec.ExpiresAtMS, &revoked); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Record{}, ErrNoBinding
		}
		return Record{}, err
	}
	rec.PublicKey = ed25519.PublicKey(pub)
	rec.Revoked = revoked != 0
	return rec, nil
}

// Devices 列出某主体名下的全部设备（含已撤销的）。
func (g *Registry) Devices(ctx context.Context, principal string) ([]Record, error) {
	var out []Record
	err := g.db.InReadTx(ctx, func(q store.Queryer) error {
		var e error
		out, e = g.DevicesWith(ctx, q, principal)
		return e
	})
	return out, err
}

// DevicesWith 是 Devices 的**唯一实现**，查询面由调用方给。
//
// 🔴 本包只加这一个接受查询面的函数，不顺带重构别的面。
func (g *Registry) DevicesWith(ctx context.Context, q store.Queryer, principal string) ([]Record, error) {
	rows, err := q.Query(ctx, `
        SELECT principal, device_id, public_key, auth_generation, expires_at_ms, revoked
          FROM dw05_device_bindings WHERE principal = ? ORDER BY device_id`, principal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		var (
			rec     Record
			pub     []byte
			revoked int
		)
		if err := rows.Scan(&rec.Principal, &rec.DeviceID, &pub,
			&rec.AuthGeneration, &rec.ExpiresAtMS, &revoked); err != nil {
			return nil, err
		}
		rec.PublicKey = ed25519.PublicKey(pub)
		rec.Revoked = revoked != 0
		out = append(out, rec)
	}
	return out, rows.Err()
}

// GetPrincipal 取主体的当前代际与授权范围。
func (g *Registry) GetPrincipal(ctx context.Context, principal string) (Principal, error) {
	row, err := g.db.QueryRow(ctx,
		`SELECT principal, auth_generation, granted_scopes
           FROM dw05_principals WHERE principal = ?`, principal)
	if err != nil {
		return Principal{}, err
	}
	var (
		p      Principal
		scopes string
	)
	if err := row.Scan(&p.Principal, &p.AuthGeneration, &scopes); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Principal{}, ErrNoPrincipal
		}
		return Principal{}, err
	}
	if scopes != "" {
		p.GrantedScopes = strings.Split(scopes, ",")
	}
	return p, nil
}

// CheckUsable 把「签名设备、当前发送主体、授权代际、有效期」里的后三项查齐。
//
// 第一项（签名本身能不能用这把公钥验过）归 envelope——它才拿得到签名。
// 本函数返回可区分的错误，调用方据此记下拒收原因。
//
// 🔴 四者是「与」不是「或」：少了后三项，一枚被撤销设备的历史签名仍能长期
// 通行（DW05-AD-002-S01）。
func (g *Registry) CheckUsable(ctx context.Context, principal, device string, nowMS int64) (Record, error) {
	rec, err := g.Get(ctx, principal, device)
	if err != nil {
		return Record{}, err
	}
	if rec.Revoked {
		return rec, ErrRevoked
	}
	// 左闭右开：服务端时刻严格小于 expires_at 才有效。
	if nowMS >= rec.ExpiresAtMS {
		return rec, ErrExpired
	}
	p, err := g.GetPrincipal(ctx, principal)
	if err != nil {
		return rec, err
	}
	if rec.AuthGeneration < p.AuthGeneration {
		return rec, fmt.Errorf("%w: 绑定 %d < 当前 %d",
			ErrGenerationStale, rec.AuthGeneration, p.AuthGeneration)
	}
	return rec, nil
}

// ScopesWithinGrant 报 claimed 是不是该主体当前授权的子集。
//
// 签名证明的是「这台设备这么说」，不是「这么说就有权这么做」：范围仍以库里
// 当下的 grant 为准。
func (g *Registry) ScopesWithinGrant(ctx context.Context, principal string, claimed []string) (bool, error) {
	p, err := g.GetPrincipal(ctx, principal)
	if err != nil {
		return false, err
	}
	granted := make(map[string]struct{}, len(p.GrantedScopes))
	for _, s := range p.GrantedScopes {
		granted[s] = struct{}{}
	}
	for _, s := range normalizeScopes(claimed) {
		if _, ok := granted[s]; !ok {
			return false, nil
		}
	}
	return true, nil
}

// SetLoginState 记一台设备当前是登录还是注销。
//
// 🔴 注销只动这里。它 MUST NOT 去碰任何入队记录——常驻体停了队列还在，
// 那份记录仍然算作可用入队记录。
func (g *Registry) SetLoginState(ctx context.Context, principal, device string, loggedIn bool, clk dwtime.Clock) error {
	v := 0
	if loggedIn {
		v = 1
	}
	_, err := g.db.Exec(ctx, `
        INSERT INTO dw05_device_sessions(principal, device_id, logged_in, changed_ms)
        VALUES (?, ?, ?, ?)
        ON CONFLICT(principal, device_id) DO UPDATE SET
            logged_in  = excluded.logged_in,
            changed_ms = excluded.changed_ms`,
		principal, device, v, dwtime.Millis(clk.Now()))
	return err
}

// LoggedIn 报一台设备当前在不在线。没有记录按「在线」处理（还没注销过）。
//
// 🔴 这个读数只给展示与运维用。三段判定 MUST NOT 读它
// （DW05-DL-001-S08：不因设备在线与否改变归属）。
func (g *Registry) LoggedIn(ctx context.Context, principal, device string) (bool, error) {
	row, err := g.db.QueryRow(ctx,
		`SELECT logged_in FROM dw05_device_sessions WHERE principal = ? AND device_id = ?`,
		principal, device)
	if err != nil {
		return false, err
	}
	var v int
	if err := row.Scan(&v); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return true, nil
		}
		return false, err
	}
	return v != 0, nil
}

func normalizeScopes(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, dup := seen[s]; dup {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
