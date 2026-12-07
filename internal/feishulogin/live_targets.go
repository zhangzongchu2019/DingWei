package feishulogin

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/consenttargets"
	"github.com/zhangzongchu2019/dingwei/internal/extshared"
)

// ErrConsentPolicyUnavailable preserves temporary storage classification at
// the HTTP boundary without changing legacy authentication rejection behavior.
var ErrConsentPolicyUnavailable = errors.Join(ErrStateUnavailable, errors.New("feishulogin: consent policy temporarily unavailable"))

// LiveTargets is a request-time PG read boundary. It never reads presence or
// falls back to the startup seed; all error paths retain their errors.
type LiveTargets interface {
	Read(context.Context, string) (consenttargets.Policy, error)
	Resolve(context.Context, string) (string, error)
}

func binding(p consenttargets.Policy) consenttargets.Binding {
	return consenttargets.Binding{Known: true, Tenant: p.Tenant, Initialized: p.Initialized, Revision: p.Revision}
}
func choices(p consenttargets.Policy) []string {
	names := []string{}
	for _, t := range p.Targets {
		if t.Available && validTargetAgentFullName(t.FullName) {
			names = append(names, t.FullName)
		}
	}
	return names
}
func targetIn(p consenttargets.Policy, name string) (string, bool) {
	for _, t := range p.Targets {
		if t.Available && t.FullName == name {
			return t.AgentID, true
		}
	}
	return "", false
}
func samePolicy(b consenttargets.Binding, p consenttargets.Policy) bool {
	return b.Known && b.Tenant == p.Tenant && b.Revision == p.Revision && b.Initialized == p.Initialized
}
func (h *Handler) readLive(ctx context.Context) (consenttargets.Policy, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	p, err := h.live.Read(ctx, h.teamTenantKey)
	if err != nil {
		return consenttargets.Policy{}, ErrConsentPolicyUnavailable
	}
	if p.Tenant != h.teamTenantKey {
		return consenttargets.Policy{}, ErrConsentPolicyUnavailable
	}
	return p, nil
}
func (h *Handler) resolveLive(ctx context.Context, name string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	id, err := h.live.Resolve(ctx, name)
	if err != nil && !errors.Is(err, consenttargets.ErrTarget) {
		return "", ErrConsentPolicyUnavailable
	}
	return id, err
}
func (h *Handler) liveStartBinding(ctx context.Context, req StartRequest) (consenttargets.Binding, error) {
	p, err := h.readLive(ctx)
	if err != nil {
		return consenttargets.Binding{}, err
	}
	if req.Policy.Known && !samePolicy(req.Policy, p) {
		return consenttargets.Binding{}, consenttargets.ErrRevision
	}
	b := binding(p)
	if req.Automatic {
		if req.ShortName != "" || (!p.Initialized && !h.allowUnpaired && !h.allowReauthentication) {
			return b, ErrInvalidStart
		}
		if req.TargetAgent != "" {
			id, ok := targetIn(p, req.TargetAgent)
			if !ok {
				return b, ErrInvalidStart
			}
			b.TargetID = id
		}
		return b, nil
	}
	if p.Initialized {
		return b, consenttargets.ErrRevision
	}
	if !extshared.ValidShortName(req.ShortName) || len(req.ShortName) > 8 || !validTargetAgentFullName(req.TargetAgent) {
		return b, ErrInvalidStart
	}
	b.TargetID, err = h.resolveLive(ctx, req.TargetAgent)
	if err != nil {
		if errors.Is(err, ErrStateUnavailable) {
			return b, err
		}
		return b, ErrInvalidStart
	}
	return b, nil
}
func (h *Handler) liveAfterProfile(ctx context.Context, a LoginAttempt, profile UserInfo) (CallbackResult, error) {
	if a.Request.Automatic {
		a.Request.ShortName = AutomaticShortName(profile, h.now())
	}
	p, err := h.readLive(ctx)
	if err != nil {
		return CallbackResult{}, err
	}
	if !samePolicy(a.Request.Policy, p) {
		return h.prepareLiveSelection(ctx, a, p, true)
	}
	if a.Request.Automatic {
		existing, err := h.existingSeats(ctx, a.Request.Principal)
		if err != nil {
			return CallbackResult{}, ErrStateUnavailable
		}
		if h.allowUnpaired || len(existing) > 0 || len(choices(p)) != 1 || a.Request.TargetAgent == "" {
			return h.prepareLiveSelection(ctx, a, p, false)
		}
	}
	return h.issue(ctx, a)
}
func (h *Handler) prepareLiveSelection(ctx context.Context, a LoginAttempt, p consenttargets.Policy, refresh bool) (CallbackResult, error) {
	a.Request.Policy = binding(p)
	a.Request.Automatic = true
	a.Request.TargetAgent = ""
	a.Request.ExistingSeatID = ""
	a.Request.WithoutPair = false
	result, err := h.prepareSelection(ctx, a, choices(p))
	result.RefreshRequired = refresh
	return result, err
}
func (h *Handler) refreshLive(ctx context.Context, a LoginAttempt) (CallbackResult, error) {
	p, err := h.readLive(ctx)
	if err != nil {
		return CallbackResult{}, err
	}
	return h.prepareLiveSelection(ctx, a, p, true)
}
func (h *Handler) selectLiveTarget(ctx context.Context, a LoginAttempt, req CallbackRequest) (CallbackResult, error) {
	if a.Purpose != StatePurposeSelection || a.AppID != h.appID || a.RedirectURI != h.redirectURI || !a.Request.Automatic || a.Request.Principal.TenantKey != h.teamTenantKey || a.Request.Principal.Subject == "" || !extshared.ValidShortName(a.Request.ShortName) {
		return CallbackResult{}, ErrInvalidStart
	}
	p, err := h.readLive(ctx)
	if err != nil {
		return CallbackResult{}, err
	}
	if !samePolicy(a.Request.Policy, p) {
		return h.prepareLiveSelection(ctx, a, p, true)
	}
	a.Request.Policy = binding(p)
	switch {
	case h.allowUnpaired && req.Target == "__no_pair__":
		a.Request.WithoutPair = true
		a.Request.TargetAgent = ""
	case h.allowReauthentication && strings.HasPrefix(req.Target, "__seat__") && len(req.Target) > 8 && len(req.Target) <= 136:
		a.Request.ExistingSeatID = strings.TrimPrefix(req.Target, "__seat__")
		a.Request.TargetAgent = ""
	default:
		id, ok := targetIn(p, req.Target)
		if !ok {
			return CallbackResult{}, ErrInvalidStart
		}
		a.Request.TargetAgent = req.Target
		a.Request.Policy.TargetID = id
	}
	return h.issue(ctx, a)
}
func (h *Handler) checkLiveIssue(ctx context.Context, a LoginAttempt) error {
	p, err := h.readLive(ctx)
	if err != nil {
		return err
	}
	if !samePolicy(a.Request.Policy, p) {
		return consenttargets.ErrRevision
	}
	if a.Request.ExistingSeatID != "" || a.Request.WithoutPair {
		if a.Request.Policy.TargetID != "" {
			return consenttargets.ErrTarget
		}
		return nil
	}
	if p.Initialized {
		id, ok := targetIn(p, a.Request.TargetAgent)
		if !ok || id != a.Request.Policy.TargetID {
			return consenttargets.ErrTarget
		}
		return nil
	}
	id, err := h.resolveLive(ctx, a.Request.TargetAgent)
	if err != nil {
		return err
	}
	if id != a.Request.Policy.TargetID || a.Request.Automatic {
		return consenttargets.ErrTarget
	}
	return nil
}
