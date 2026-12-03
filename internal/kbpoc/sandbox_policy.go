package kbpoc

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"sync"
)

// SandboxPolicy只供明确合成的测试身份使用。Bind是可信测试harness入口，不能
// 根据HTTP请求或模型自报principal调用；当前没有生产身份/授权绑定接线。
type SandboxPolicy struct {
	mu                  sync.Mutex
	enterprise, version string
	revision            uint64
	members             map[string][]Grant
	nonce               map[string]string
}
type sandboxKey struct{}
type sandboxBinding struct {
	policy           *SandboxPolicy
	principal, nonce string
}

func NewSandboxPolicy(enterprise, version string, members map[string][]Grant) (*SandboxPolicy, error) {
	if len(members) > 1000 || !stableKey.MatchString(enterprise) || !stableKey.MatchString(version) {
		return nil, ErrHidden
	}
	p := &SandboxPolicy{enterprise: enterprise, version: version, members: map[string][]Grant{}, nonce: map[string]string{}}
	for id, grants := range members {
		if p.Replace(id, grants) != nil {
			return nil, ErrHidden
		}
	}
	return p, nil
}
func (p *SandboxPolicy) Replace(principal string, grants []Grant) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !stableKey.MatchString(principal) || len(grants) > 1000 {
		return ErrHidden
	}
	for _, g := range grants {
		if !stableKey.MatchString(g.OwnerKey) || !validDomain(g.DomainLevel) || !validVisibility(g.Visibility) {
			return ErrHidden
		}
	}
	// 改授权保留已有绑定，但revision改变，旧cursor/source失效。
	if p.nonce[principal] == "" {
		var b [24]byte
		if _, e := rand.Read(b[:]); e != nil {
			return ErrHidden
		}
		p.nonce[principal] = hex.EncodeToString(b[:])
	}
	p.members[principal] = append([]Grant(nil), grants...)
	p.revision++
	return nil
}
func (p *SandboxPolicy) Revoke(principal string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.members, principal)
	delete(p.nonce, principal)
	p.revision++
}
func (p *SandboxPolicy) Bind(ctx context.Context, principal string) (context.Context, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.members[principal]; !ok {
		return nil, ErrHidden
	}
	return context.WithValue(ctx, sandboxKey{}, sandboxBinding{p, principal, p.nonce[principal]}), nil
}
func (p *SandboxPolicy) Resolve(ctx context.Context) (Access, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	b, ok := ctx.Value(sandboxKey{}).(sandboxBinding)
	grants, member := p.members[b.principal]
	if !ok || b.policy != p || !member || b.nonce != p.nonce[b.principal] || ctx.Err() != nil {
		return Access{}, ErrHidden
	}
	return Access{p.enterprise, b.principal, p.version, "revision-" + strconv.FormatUint(p.revision, 10), append([]Grant(nil), grants...)}, nil
}
