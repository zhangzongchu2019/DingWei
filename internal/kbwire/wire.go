// Package kbwire 装配受权 KB 只读检索面（落点甲）进 datad。
// 依赖方向：kbpoc→datad；kbwire→kbpoc＋datad；cmd→kbwire（无环）。
// Console（m8）不 import 本包、不装配 Provider、不读镜像/索引；只经 loopback 调 datad 受权读面。
package kbwire

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/datad"
	"github.com/zhangzongchu2019/dingwei/internal/kbpoc"
)

// ConveyedPrincipalSource 实现 kbpoc.NPPrincipalSource：只读 datad 在 hub-kb-reader
// 凭据校验通过后注入的受信主体（KB-011）。绝不读查询参数/正文/头部/浏览器自报；
// 断言角色已被 datad.convey 显式置空，本适配只取 Principal/ServiceAccount。
// 撤权/会话失效由 Console 边逐请求现认证反映；datad 每请求经 NewNPResolveAccess 现解析。
type ConveyedPrincipalSource struct{}

func (ConveyedPrincipalSource) AuthenticatedNPIdentity(ctx context.Context) (kbpoc.NPIdentity, error) {
	id, ok := datad.ConveyedIdentityFrom(ctx)
	if !ok || id.Principal == "" || id.ServiceAccount {
		return kbpoc.NPIdentity{}, kbpoc.ErrHidden
	}
	return kbpoc.NPIdentity{Principal: id.Principal, ServiceAccount: id.ServiceAccount}, nil
}

// NewResolveAccess 构造逐次现解析授权缝：企业边界键来自可信装配配置；主体来自受信传递；
// 授权来自可信 0600 owner 映射逐次现读。断言里的角色/权限字段一律不被采信（KB-011/KB-004）。
func NewResolveAccess(enterprise, ownersFile string) (kbpoc.ResolveAccess, error) {
	owners, err := kbpoc.NewFileOwnerGrants(ownersFile)
	if err != nil {
		return nil, err
	}
	return kbpoc.NewNPResolveAccess(enterprise, ConveyedPrincipalSource{}, owners), nil
}

// ReadAdapter 实现 datad.KBReadProvider，宿主 per-ref kbpoc.Provider。
// 检索跨四获准 ref 合并取全局 topK（与 K3 演示同口径）；fetch 按命中锚的 ref 路由。
// 任何 kbpoc 失败统一译为 datad.ErrKBHidden（NOT_FOUND_OR_HIDDEN），不泄露原因差异。
type ReadAdapter struct {
	providers map[string]*kbpoc.Provider
	refs      []string
}

var _ datad.KBReadProvider = (*ReadAdapter)(nil)

func coordinate(h kbpoc.SearchHit) string {
	a := h.Anchor
	return a.Ref + "@" + a.Commit + ":" + a.Path + "#" + a.Chunk
}

// refresh 把 provider catalog 对齐到当前已发布整代（采集器换代后读者不串代）。
// 失败（无代/校验不过/suspect）即 fail-closed 跳过该 ref，不泄露存在性。
func refresh(p *kbpoc.Provider) error { return p.RefreshVerifiedLocal() }

func (a *ReadAdapter) QueryPage(ctx context.Context, q string, topK int, cursor string) (any, error) {
	if topK <= 0 {
		topK = 5
	}
	if topK > 20 {
		topK = 20
	}
	hits := []kbpoc.SearchHit{}
	anySuccess := false
	for _, ref := range a.refs {
		p := a.providers[ref]
		if refresh(p) != nil {
			continue
		}
		page, err := p.QueryPage(ctx, q, topK, "")
		if err != nil {
			if errors.Is(err, kbpoc.ErrHidden) {
				continue
			}
			return nil, datad.ErrKBHidden
		}
		anySuccess = true
		hits = append(hits, page.Hits...)
	}
	if !anySuccess {
		return nil, datad.ErrKBHidden
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return coordinate(hits[i]) < coordinate(hits[j])
	})
	if len(hits) > topK {
		hits = hits[:topK]
	}
	return kbpoc.SearchPage{Hits: hits}, nil
}

func (a *ReadAdapter) Fetch(ctx context.Context, ref, reference string) (any, error) {
	p, ok := a.providers[ref]
	if !ok {
		return nil, datad.ErrKBHidden
	}
	if refresh(p) != nil {
		return nil, datad.ErrKBHidden
	}
	doc, err := p.Fetch(ctx, reference)
	if err != nil {
		return nil, datad.ErrKBHidden
	}
	return doc, nil
}

// ReadConfig 是可信装配输入（operator/prodops），绝非查询调用方。
type ReadConfig struct {
	Sandbox    string // 受信私有根（0700），如 /data/dingwei-kb-bare
	IndexRoot  string // sandbox 下的 generation store
	Enterprise string
	Repository string
	OwnersFile string
	Audit      kbpoc.AuditSink // 必须 fail-closed（KB-008）
	Now        func() time.Time
	Budget     kbpoc.Budget
}

// NewReadAdapter 装配受权读者面：Builder over 索引根＋per-ref Provider＋NPResolveAccess＋fail-closed 审计。
// 任一获准 ref 无已发布整代即装配失败（fail-closed 启动；采集先于读者，B6 部署序）。
func NewReadAdapter(cfg ReadConfig) (*ReadAdapter, error) {
	if cfg.Audit == nil || cfg.Now == nil {
		return nil, kbpoc.ErrHidden
	}
	resolve, err := NewResolveAccess(cfg.Enterprise, cfg.OwnersFile)
	if err != nil {
		return nil, err
	}
	builder, err := kbpoc.NewBuilder(cfg.Sandbox, cfg.IndexRoot, cfg.Enterprise, cfg.Repository, cfg.Budget, cfg.Now)
	if err != nil {
		return nil, err
	}
	refs := []string{kbpoc.RefMain, kbpoc.RefPreprod, kbpoc.RefRulings, kbpoc.RefTasks}
	providers := map[string]*kbpoc.Provider{}
	for _, ref := range refs {
		p, err := kbpoc.NewProvider(builder, ref, resolve, cfg.Audit, cfg.Now)
		if err != nil {
			return nil, err
		}
		providers[ref] = p
	}
	return &ReadAdapter{providers: providers, refs: refs}, nil
}
