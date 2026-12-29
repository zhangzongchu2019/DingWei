// 🔴 本包存在的唯一理由:让裸库句柄【只在这里】被创建与持有。
//
//	包外不直接建库,本包自己也不把句柄导出去。
package repo

import "errors"

// ErrNoAccess 缺双轴访问上下文。企业或主体任一缺失均默认拒绝。
var ErrNoAccess = errors.New("repo: 缺企业/主体访问上下文,拒绝执行(fail-closed)")

// AccessCtx 双轴访问上下文：Org 决定企业库，Principal 决定 owner/RLS。
// 零值不可用:任何入口拿到它一律返回 ErrNoAccess。
type AccessCtx struct {
	org       string
	principal string
	ok        bool
	// sys 标记显式的系统上下文(建表/迁移/健康检查)。它必须【显式取】,
	// 不能由零值滑进来 —— 否则「缺上下文」和「系统调用」就分不开了。
	sys     bool
	pending bool
	domain  string // 归属领域
	ownerSP string // 由哪一批补上
	reason  string
}

// NewAccessCtx 构造双轴上下文。企业或主体任一为空均拒绝。
func NewAccessCtx(orgID, principalID string) (AccessCtx, error) {
	if orgID == "" || principalID == "" {
		return AccessCtx{}, ErrNoAccess
	}
	return AccessCtx{org: orgID, principal: principalID, ok: true}, nil
}

// SystemCtx 系统上下文:仅用于建表、迁移、健康检查这类【本就无租户语义】的操作。
//
// 故意做成必须显式写出来的样子,便于清点。
func SystemCtx() AccessCtx { return AccessCtx{ok: true, sys: true} }

// Org 返回企业边界；Principal 返回人层 owner/actor。系统上下文均返回空串。
func (t AccessCtx) Org() string       { return t.org }
func (t AccessCtx) Principal() string { return t.principal }

// IsSystem 是否为系统上下文。
func (t AccessCtx) IsSystem() bool { return t.sys }

// check 是所有入口的统一闸口:零值一律拒。
func (t AccessCtx) check() error {
	if !t.ok {
		return ErrNoAccess
	}
	if !t.sys && !t.pending && (t.org == "" || t.principal == "") {
		return ErrNoAccess
	}
	return nil
}

// PendingCtx 是【尚未双轴化】的调用点标记,不是方便入口。
//
// 它与 SystemCtx 分开:「还没做租户隔离」不能写成「与租户无关」。
//
// domain / ownerSP / reason 三者必填。
//
// 缺任一项返回【不可用】的零值:于是它在入口处 fail-closed,而不是悄悄放行。
// 这里不返回 error 是为了不让调用点被迫改签名 —— 代价是必须靠零值兜底,故三项都校验。
func PendingCtx(domain, ownerSP, reason string) AccessCtx {
	if domain == "" || ownerSP == "" || reason == "" {
		return AccessCtx{}
	}
	return AccessCtx{ok: true, pending: true, domain: domain, ownerSP: ownerSP, reason: reason}
}

// Domain 归属领域(仅 pending 时非空)。
func (t AccessCtx) Domain() string { return t.domain }

// OwnerSP 由哪一批补上(仅 pending 时非空)。
func (t AccessCtx) OwnerSP() string { return t.ownerSP }

// IsPending 该上下文是否为尚未租户化的占位。
func (t AccessCtx) IsPending() bool { return t.pending }

// Reason 占位理由(仅 pending 时非空)。
func (t AccessCtx) Reason() string { return t.reason }
