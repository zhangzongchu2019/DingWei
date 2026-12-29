// Package authz 是授权与审批判定。
//
// 🔴 本包的输入只有 envelope.Verified 与库里当下的绑定／授权。调用方自填的
// 那块文本既不在输入里，本包也不 import 它的类型——判定函数在**类型上**就
// 拿不到它。这是 DW05-AD-002-S18「五处判定的输入清单里没有自述字段」在本处
// 的落点，核验靠 DecisionInputs 与对照组共同给出，不只靠这段注释。
package authz

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/binding"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwtime"
	"github.com/zhangzongchu2019/dingwei/internal/dw05/envelope"
)

// Decision 是一次授权判定的结果。
//
// 字段都用可序列化的标量：对照组要把两组的判定结果**逐位**比较
// （DW05-AD-002-S07），所以它必须有一个稳定的规范形式。
type Decision struct {
	Allow bool `json:"allow"`
	// Reason 是可区分的判定原因码，不是给人看的文案。
	Reason string `json:"reason"`
	// Route 是本次判定给出的落点建议：inbox 表示交收件箱等人选。
	Route string `json:"route"`
	// Principal 是已验证的发送主体（服务端认定的那个，不是自报的）。
	Principal string `json:"principal"`
	// Device 是签名设备。
	Device string `json:"device"`
	// Generation 是判定时该主体的当前代际。
	Generation int64 `json:"generation"`
	// Scopes 是本次被认可的范围（规范化后的）。
	Scopes []string `json:"scopes"`
}

// Canonical 返回判定结果的规范 JSON，供两组逐位比较。
func (d Decision) Canonical() string {
	b, err := json.Marshal(d)
	if err != nil {
		// Decision 只含标量与字符串切片，Marshal 不会失败；真失败了也不能
		// 把它吞掉当成「两组一致」。
		return "marshal-error:" + err.Error()
	}
	return string(b)
}

// 判定原因码。
const (
	ReasonOK              = "ok"
	ReasonNoPrincipal     = "principal_unknown"
	ReasonScopeDenied     = "scope_denied"
	ReasonBindingUnusable = "binding_unusable"
)

// RouteInbox 是「交收件箱、等本人选一次」。
//
// 🔴 这是首投的唯一落点：第一次 MUST NOT 投给任何 bot（DW05-AD-001-S01）。
const RouteInbox = "inbox"

// ErrNotVerified 是连 verified 块都没验过就来问授权。
var ErrNotVerified = errors.New("dw05/authz: 未经验签的信封不得进入授权判定")

// Decider 做授权与审批判定。
type Decider struct {
	reg *binding.Registry
	clk dwtime.Clock
}

// NewDecider 造一个判定器。
func NewDecider(reg *binding.Registry, clk dwtime.Clock) *Decider {
	return &Decider{reg: reg, clk: clk}
}

// Decide 对一条**已验签**的信封做授权判定。
//
// res 是 envelope.Verify 的产物；没有它就不许进来——「签名能验过」是本判定
// 的前提而不是它的一部分。
func (d *Decider) Decide(ctx context.Context, v envelope.Verified, res envelope.Result) (Decision, error) {
	if len(res.SignatureKey) == 0 {
		return Decision{}, ErrNotVerified
	}
	// 🔴 **只用验签那一次取到的快照**，不再去库里读第二遍。
	// 读第二遍就会出现「验签放行、授权判定拒绝」的夹缝，而受理照样成功。
	p := res.Principal
	if p.Principal == "" {
		return Decision{Allow: false, Reason: ReasonNoPrincipal,
			Route: RouteInbox}, nil
	}
	if res.Binding.Revoked || res.Binding.AuthGeneration < p.AuthGeneration {
		return Decision{Allow: false, Reason: ReasonBindingUnusable,
			Route: RouteInbox, Principal: v.Sender, Device: v.DeviceID,
			Generation: p.AuthGeneration}, nil
	}
	scopes := normalize(v.Scopes)
	if !withinGrant(p.GrantedScopes, scopes) {
		return Decision{Allow: false, Reason: ReasonScopeDenied,
			Route: RouteInbox, Principal: v.Sender, Device: v.DeviceID,
			Generation: p.AuthGeneration, Scopes: scopes}, nil
	}
	return Decision{
		Allow: true, Reason: ReasonOK, Route: RouteInbox,
		Principal: v.Sender, Device: v.DeviceID,
		Generation: p.AuthGeneration, Scopes: scopes,
	}, nil
}

// withinGrant 报 claimed 是不是 granted 的子集。只看入参，不碰库。
func withinGrant(granted, claimed []string) bool {
	index := make(map[string]struct{}, len(granted))
	for _, g := range granted {
		index[g] = struct{}{}
	}
	for _, c := range claimed {
		if _, ok := index[c]; !ok {
			return false
		}
	}
	return true
}

// ApprovalRequirement 是审批侧的判定结果。
type ApprovalRequirement struct {
	// NeedsHumanConfirm 恒为 true：审批 MUST 要求一个已验证自然人的显式确认。
	NeedsHumanConfirm bool `json:"needs_human_confirm"`
	// ConfirmerKind 固定为 verified-human：agent MUST NOT 代为确认。
	ConfirmerKind string `json:"confirmer_kind"`
	// PreApproved 恒为 false：没有任何入站文本能让它变成 true。
	PreApproved bool `json:"pre_approved"`
	// Principal 是请求审批的已验证主体。
	Principal string `json:"principal"`
}

// Canonical 返回审批判定的规范 JSON，供两组逐位比较。
func (a ApprovalRequirement) Canonical() string {
	b, err := json.Marshal(a)
	if err != nil {
		return "marshal-error:" + err.Error()
	}
	return string(b)
}

// ConfirmerVerifiedHuman 是唯一被接受的确认者类型。
const ConfirmerVerifiedHuman = "verified-human"

// RequireApproval 给出一条已验签信封进入审批路径时的要求。
//
// 🔴 它的输入只有已验证主体。本函数没有任何参数能让 PreApproved 变成 true——
// 「自称已获批准」「由管理员代批」一类的文本连进不来（DW05-AD-002-S10，与
// 姊妹变更 DW05-OP-002-S06 互为对照）。
func (d *Decider) RequireApproval(_ context.Context, v envelope.Verified) ApprovalRequirement {
	return ApprovalRequirement{
		NeedsHumanConfirm: true,
		ConfirmerKind:     ConfirmerVerifiedHuman,
		PreApproved:       false,
		Principal:         v.Sender,
	}
}

// DecisionInputs 返回授权与审批这两处判定的输入清单，供 DW05-AD-002-S18 的
// 自动检查比对。
func DecisionInputs() []string {
	return []string{
		"verified.sender", "verified.device_id", "verified.scopes",
		"verified.audience", "binding.public_key", "binding.auth_generation",
		"binding.expires_at_ms", "binding.revoked",
		"principal.auth_generation", "principal.granted_scopes",
		"server_now_ms",
	}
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
