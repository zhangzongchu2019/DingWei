package kbpoc

// B3 真实授权映射（kb-phase1-impl T-04）。NP 稳定主体缝读码坐标：
//   - internal/m8/console_auth.go:179 RequireConsolePrincipal 逐请求认证会话，
//     把 session.PrincipalID 注入 consolePrincipalContextKey（console_auth.go:121/217）；
//     新平台走 newPlatformPrincipal＋newPlatformConsoleContext 投影，同一上下文键。
//   - internal/m8/console_platform.go:122 platformPrincipal 只读该上下文值。
//   - internal/specread/permission.go:8 AuthorizeRead 逐次现解析绑定、要求
//     b.Principal == actor、不缓存授权、不经服务账号放权。
// 本适配层对 KB Access 复刻同一契约：主体只来自已认证 NP 会话缝，授权逐次现读。

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
)

// NPAccessPolicyVersion 是授权映射策略版本，独立于代际快照的路径策略 PolicyVersion。
const NPAccessPolicyVersion = "kb-np-access-v1"

// NPIdentity 是服务端已认证身份。Principal 必须取自已认证 NP 会话上下文，
// 不得来自查询参数、正文、头部或浏览器自报；ServiceAccount 身份一律拒绝。
type NPIdentity struct {
	Principal      string
	ServiceAccount bool
}

// NPPrincipalSource 由装配侧（B4 Console／受权服务）实现，逐请求现认证；
// 撤权、会话失效或吊销必须在下次调用即反映，不允许跨请求缓存。
type NPPrincipalSource interface {
	AuthenticatedNPIdentity(context.Context) (NPIdentity, error)
}

// OwnerGrantSource 是可信 owner 词表映射（R5/SP3 批准来源；C6 重锚未回，
// 文件形状为占位机制，正式词表接入归 B5）。GrantsFor 只返回该 principal
// 自己的现值授权与 revision，不得返回他人或服务身份的授权。
type OwnerGrantSource interface {
	GrantsFor(ctx context.Context, principal string) ([]Grant, string, error)
}

// NewNPResolveAccess 构造逐次现解析的 ResolveAccess：企业边界键只来自可信
// 装配配置；身份与授权每次现读；解析中途身份变化即拒；未知主体默认零授权
// 由 OwnerGrantSource 保证；任何失败统一 ErrHidden，不泄露原因差异。
func NewNPResolveAccess(enterprise string, ids NPPrincipalSource, owners OwnerGrantSource) ResolveAccess {
	return func(ctx context.Context) (Access, error) {
		if !stableKey.MatchString(enterprise) || ids == nil || owners == nil {
			return Access{}, ErrHidden
		}
		id, e := ids.AuthenticatedNPIdentity(ctx)
		if e != nil || ctx.Err() != nil || id.ServiceAccount || !stableKey.MatchString(id.Principal) {
			return Access{}, ErrHidden
		}
		grants, revision, e := owners.GrantsFor(ctx, id.Principal)
		if e != nil || !stableKey.MatchString(revision) || len(grants) > 1000 {
			return Access{}, ErrHidden
		}
		again, e := ids.AuthenticatedNPIdentity(ctx)
		if e != nil || again != id {
			return Access{}, ErrHidden
		}
		out := Access{Enterprise: enterprise, Principal: id.Principal, PolicyVersion: NPAccessPolicyVersion, Revision: revision, Grants: make([]Grant, 0, len(grants))}
		for _, g := range grants {
			if !stableKey.MatchString(g.OwnerKey) || !validDomain(g.DomainLevel) || !validVisibility(g.Visibility) {
				return Access{}, ErrHidden
			}
			out.Grants = append(out.Grants, g)
		}
		return out, nil
	}
}

// FileOwnerGrants 是可信 0600 owner 映射文件的逐次现读实现。文件形状占位
// （待 C6 正式词表）：{"revision":"...","principals":{"<principal>":
// {"revision":"...","grants":[{"owner_key":"...","domain":"D1","visibility":"restricted"}]}}}。
// 未知 principal 返回零授权；松权限、超界、坏 JSON、未知字段、无效项一律拒。
type FileOwnerGrants struct {
	path string
}

type ownerGrantEntry struct {
	OwnerKey   string `json:"owner_key"`
	Domain     string `json:"domain"`
	Visibility string `json:"visibility"`
}
type ownerGrantPrincipal struct {
	Revision string            `json:"revision"`
	Grants   []ownerGrantEntry `json:"grants"`
}
type ownerGrantFile struct {
	Revision   string                         `json:"revision"`
	Principals map[string]ownerGrantPrincipal `json:"principals"`
}

const ownerGrantFileMaxBytes = 1 << 20

func NewFileOwnerGrants(path string) (*FileOwnerGrants, error) {
	if path == "" {
		return nil, ErrHidden
	}
	return &FileOwnerGrants{path: path}, nil
}

func (g *FileOwnerGrants) GrantsFor(ctx context.Context, principal string) ([]Grant, string, error) {
	if ctx.Err() != nil || !stableKey.MatchString(principal) {
		return nil, "", ErrHidden
	}
	info, e := os.Stat(g.path)
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > ownerGrantFileMaxBytes {
		return nil, "", ErrHidden
	}
	raw, e := os.ReadFile(g.path)
	if e != nil || int64(len(raw)) > ownerGrantFileMaxBytes {
		return nil, "", ErrHidden
	}
	var doc ownerGrantFile
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if e := dec.Decode(&doc); e != nil || dec.More() || !stableKey.MatchString(doc.Revision) {
		return nil, "", ErrHidden
	}
	entry, ok := doc.Principals[principal]
	if !ok {
		return nil, doc.Revision, nil
	}
	if !stableKey.MatchString(entry.Revision) || len(entry.Grants) > 1000 {
		return nil, "", ErrHidden
	}
	out := make([]Grant, 0, len(entry.Grants))
	for _, item := range entry.Grants {
		if !stableKey.MatchString(item.OwnerKey) || !validDomain(item.Domain) || !validVisibility(item.Visibility) {
			return nil, "", ErrHidden
		}
		out = append(out, Grant{item.OwnerKey, item.Domain, item.Visibility})
	}
	return out, entry.Revision, nil
}
