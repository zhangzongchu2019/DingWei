// Package envelope 是信封里**已验证**的那一块，以及它的签署与校验。
//
// 本包只认 Verified 一种数据。调用方自填的那一块不在这里、也不被本包
// import——它只在 wire 与 render 两处出现。这是「不采信自述」的**结构**保证：
// 验签、鉴权、路由、去重、账本这一串包，类型上就拿不到那块文本。
//
// 覆盖面（DW05-AD-002 正文）：签名 MUST 至少覆盖**收件人、消息 ID、
// 内容摘要、回复关联**四项。四项各堵一类改写。
package envelope

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/binding"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dedup"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
)

// BridgeAudience 是 bridge 专用受众。
//
// 🔴 不复用 MCP 那一套：范围固定一套、不做子集。
const BridgeAudience = "dw05-bridge"

// 字段分三组：
//   - 覆盖面四项：Recipient、MessageID、ContentDigest、InReplyTo
//   - 身份与范围：Sender、DeviceID、Audience、Scopes、AuthGeneration
//   - 新鲜度：IssuedAt（客户端自报，只判新鲜度，MUST NOT 延长任何有效期）
type Verified struct {
	Recipient      string
	MessageID      string
	ContentDigest  string
	InReplyTo      string
	Sender         string
	DeviceID       string
	Audience       string
	Scopes         []string
	AuthGeneration int64
	IssuedAt       time.Time
	Signature      []byte
}

// SigningCoverage 列出签名覆盖的字段名，供「覆盖面负测」断言它恰好包含四项。
func SigningCoverage() []string {
	return []string{"recipient", "msg_id", "content_digest", "in_reply_to",
		"sender", "device_id", "audience", "scopes", "auth_generation", "issued_at"}
}

// RequiredCoverage 是规格写死的那四项。少任何一项即为覆盖面缺口。
func RequiredCoverage() []string {
	return []string{"recipient", "msg_id", "content_digest", "in_reply_to"}
}

// signingBytes 是被签名的规范字节串。
//
// 每个字段都带长度前缀，不用可打印分隔符：否则把一个字段尾部的内容挪到下一个
// 字段的头部，就能在不改签名的前提下改掉语义。
func signingBytes(v Verified) []byte {
	var buf bytes.Buffer
	buf.WriteString("dw05.verified.v1\x00")
	write := func(s string) {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(s)))
		buf.Write(n[:])
		buf.WriteString(s)
	}
	// 顺序与 SigningCoverage 一致，改一处要两处一起改。
	write(v.Recipient)
	write(v.MessageID)
	write(v.ContentDigest)
	write(v.InReplyTo)
	write(v.Sender)
	write(v.DeviceID)
	write(v.Audience)
	write(strings.Join(normalize(v.Scopes), ","))
	var gen [8]byte
	binary.BigEndian.PutUint64(gen[:], uint64(v.AuthGeneration))
	buf.Write(gen[:])
	var ts [8]byte
	binary.BigEndian.PutUint64(ts[:], uint64(v.IssuedAt.UTC().UnixMilli()))
	buf.Write(ts[:])
	return buf.Bytes()
}

func Sign(priv ed25519.PrivateKey, v Verified) (Verified, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return Verified{}, fmt.Errorf("dw05/envelope: 私钥长度 %d，应为 %d",
			len(priv), ed25519.PrivateKeySize)
	}
	if v.Audience == "" {
		v.Audience = BridgeAudience
	}
	v.Signature = ed25519.Sign(priv, signingBytes(v))
	return v, nil
}

// 拒收原因。每一类都要可区分地记下来（DW05-AD-002-S03）。
var (
	// ErrNoSignature 是签名缺失。
	ErrNoSignature = errors.New("dw05/envelope: 签名缺失")
	// ErrBadSignature 是签名验不过。
	ErrBadSignature = errors.New("dw05/envelope: 签名验不过")
	// ErrAudience 是受众不是 bridge 专用 audience。
	ErrAudience = errors.New("dw05/envelope: 受众不符")
	// ErrGenerationClaim 是信封自报代际与绑定代际不符。
	ErrGenerationClaim = errors.New("dw05/envelope: 自报代际与绑定不符")
	// ErrClockSkew 是自报时刻落在服务端允许的偏移窗口之外。
	ErrClockSkew = errors.New("dw05/envelope: 自报时刻超出服务端偏移窗口")
	// ErrScopeExceedsGrant 是签名所断言的范围超出该主体当前授权。
	ErrScopeExceedsGrant = errors.New("dw05/envelope: 断言范围超出当前授权")
	// ErrReplay 是重放。
	ErrReplay = dedup.ErrReplay
	// ErrCoverage 是覆盖面缺口（只在自检里用）。
	ErrCoverage = errors.New("dw05/envelope: 签名覆盖面缺项")
)

// DefaultSkewWindow 是服务端允许的自报时刻偏移窗口初值。
const DefaultSkewWindow = 5 * time.Minute

// Verifier 把「四者一致 + 受众 + 服务端计时 + 重放去重 + 范围不越权」
// 五道检查收在一处。
type Verifier struct {
	reg        *binding.Registry
	seen       *dedup.Store
	clk        dwtime.Clock
	skewWindow time.Duration
}

// NewVerifier 造一个校验器。skew <= 0 时用 DefaultSkewWindow。
func NewVerifier(reg *binding.Registry, seen *dedup.Store, clk dwtime.Clock, skew time.Duration) *Verifier {
	if skew <= 0 {
		skew = DefaultSkewWindow
	}
	return &Verifier{reg: reg, seen: seen, clk: clk, skewWindow: skew}
}

// Result 是一次成功校验的产物。
type Result struct {
	// Binding 是签名所用公钥对应的那条设备绑定。
	Binding binding.Record
	// ServerNow 是做出这次判定时的服务端时刻。一切有效期与新鲜度都以它为准。
	ServerNow time.Time
	// SignatureKey 是这条签名在重放去重表里的键。
	SignatureKey string
	// Principal 是**这一次**读到的主体快照（代际与授权范围）。
	//
	// 🔴 下游判定一律用它，不得再去库里读第二遍：两次读取之间的撤销或代际
	// 推进会让「验签放行」与「授权判定拒绝」各说各话，而受理照样成功。
	Principal binding.Principal
	// ClaimedScopes 是规范化之后的自报范围。
	ClaimedScopes []string
}

// Verify 校验一条入站的 Verified 块。
//
// 检查顺序是有意安排的：先验签名本身（最便宜且最硬），再查绑定与撤销状态
// （每次入站都查、不缓存判定结果），然后服务端计时，再核范围，最后才登记
// 重放去重——🔴 去重登记必须放在最后：先登记再拒绝，等于让一条非法消息把
// 合法重试的键占掉。
func (vf *Verifier) Verify(ctx context.Context, v Verified) (Result, error) {
	if len(v.Signature) == 0 {
		return Result{}, ErrNoSignature
	}
	now := vf.clk.Now()
	nowMS := dwtime.Millis(now)

	if v.Audience != BridgeAudience {
		return Result{}, fmt.Errorf("%w: %q", ErrAudience, v.Audience)
	}

	// 四者一致之二至四：绑定属于声明的发送主体、代际不早于当前、未过期未撤销。
	rec, err := vf.reg.CheckUsable(ctx, v.Sender, v.DeviceID, nowMS)
	if err != nil {
		return Result{}, err
	}
	// 四者一致之一：签名必须能用**这条绑定登记的那把公钥**验过。
	// 🔴 「能用某把已登记公钥验过」是不够的——那把钥匙可能属于别人。
	if !ed25519.Verify(rec.PublicKey, signingBytes(v), v.Signature) {
		return Result{}, ErrBadSignature
	}
	if v.AuthGeneration != rec.AuthGeneration {
		return Result{}, fmt.Errorf("%w: 自报 %d，绑定 %d",
			ErrGenerationClaim, v.AuthGeneration, rec.AuthGeneration)
	}

	// 服务端计时：自报时刻只判新鲜度，且必须落在偏移窗口内。
	delta := now.Sub(v.IssuedAt.UTC())
	if delta < 0 {
		delta = -delta
	}
	if delta > vf.skewWindow {
		return Result{}, fmt.Errorf("%w: 偏移 %s，窗口 %s",
			ErrClockSkew, delta, vf.skewWindow)
	}

	// 🔴 **一次读取**取齐主体代际与授权范围，后面所有判定都用这一份快照。
	// 原先验签读一次、授权判定再读一次：两次之间若发生撤销或代际推进，
	// 就会出现「验签放行、授权判定拒绝」而受理照样成功的夹缝。
	p, err := vf.reg.GetPrincipal(ctx, v.Sender)
	if err != nil {
		return Result{}, err
	}
	if !scopesWithin(p.GrantedScopes, v.Scopes) {
		return Result{}, fmt.Errorf("%w: %v", ErrScopeExceedsGrant, v.Scopes)
	}

	sigKey := dedup.SignatureKey(v.Signature)
	replayed, err := vf.seen.Seen(ctx, sigKey)
	if err != nil {
		return Result{}, err
	}
	if replayed {
		return Result{}, ErrReplay
	}
	// 🔴 这里**只检查、不登记**。登记要与受理同一个原子提交：
	// 先单独提交去重记录会留下一个窗口——去重已登记而受理失败，这条消息
	// 此后既投不出去、也再投不进来。那一步在 ledger.AdmitAtomic 里。
	return Result{
		Binding: rec, ServerNow: now, SignatureKey: sigKey,
		Principal: p, ClaimedScopes: normalize(v.Scopes),
	}, nil
}

// SelfCheckCoverage 断言 signingBytes 真的覆盖了规格写死的那四项。
//
// 做法是逐项改动一个字段、重算签名字节串，若与原串相同即说明该项没进签名。
// 🔴 这是「覆盖面」这条判据可被机器检查的形态，不是一句注释。
func SelfCheckCoverage() error {
	base := Verified{
		Recipient: "ou_recipient", MessageID: "m-1",
		ContentDigest: "d-1", InReplyTo: "m-0",
		Sender: "ou_sender", DeviceID: "dev-1",
		Audience: BridgeAudience, Scopes: []string{"dm:peer"},
		AuthGeneration: 1, IssuedAt: time.UnixMilli(0).UTC(),
	}
	mutate := map[string]func(Verified) Verified{
		"recipient":      func(v Verified) Verified { v.Recipient = "ou_other"; return v },
		"msg_id":         func(v Verified) Verified { v.MessageID = "m-2"; return v },
		"content_digest": func(v Verified) Verified { v.ContentDigest = "d-2"; return v },
		"in_reply_to":    func(v Verified) Verified { v.InReplyTo = "m-9"; return v },
	}
	orig := signingBytes(base)
	var missing []string
	for name, f := range mutate {
		if bytes.Equal(orig, signingBytes(f(base))) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("%w: %s", ErrCoverage, strings.Join(missing, ", "))
	}
	return nil
}

// DecisionInputs 返回验签这一处判定的输入清单，供 DW05-AD-002-S18 比对。
func DecisionInputs() []string {
	out := SigningCoverage()
	return append(out, "signature", "device_binding", "principal_generation",
		"granted_scopes", "server_now_ms")
}

func normalize(in []string) []string {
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

// scopesWithin 报 claimed 是不是 granted 的子集。
//
// 🔴 它只看传进来的这两份切片，不碰库——这正是「一次读取、一份快照」的落点。
func scopesWithin(granted, claimed []string) bool {
	index := make(map[string]struct{}, len(granted))
	for _, g := range granted {
		index[g] = struct{}{}
	}
	for _, c := range normalize(claimed) {
		if _, ok := index[c]; !ok {
			return false
		}
	}
	return true
}
